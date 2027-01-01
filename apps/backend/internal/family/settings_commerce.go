package family

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

var remindTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type inboxMessageDTO struct {
	ID        string    `json:"id"`
	Category  string    `json:"category"`
	Summary   string    `json:"summary"`
	Status    string    `json:"status"`
	TargetRef string    `json:"targetRef,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type reminderSettingsDTO struct {
	PlanFollowupEnabled bool   `json:"planFollowupEnabled"`
	WeeklyReviewEnabled bool   `json:"weeklyReviewEnabled"`
	RemindTime          string `json:"remindTime"`
	Timezone            string `json:"timezone"`
	QuietRange          string `json:"quietRange"`
}

type subscriptionDTO struct {
	PlanCode             string     `json:"planCode"`
	PlanName             string     `json:"planName"`
	Status               string     `json:"status"`
	AutoRenew            bool       `json:"autoRenew"`
	Channel              string     `json:"channel,omitempty"`
	ExpiresAt            *time.Time `json:"expiresAt,omitempty"`
	BasicRightsAlwaysFree bool      `json:"basicRightsAlwaysFree"`
}

type orderRecordDTO struct {
	ID          string    `json:"id"`
	PlanCode    string    `json:"planCode"`
	PlanName    string    `json:"planName"`
	AmountLabel string    `json:"amountLabel"`
	Channel     string    `json:"channel"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type userPreferencesDTO struct {
	Language     string `json:"language"`
	FontScale    string `json:"fontScale"`
	ReduceMotion bool   `json:"reduceMotion"`
}

func listInboxMessages(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	rows, err := tx.QueryContext(ctx, `
		SELECT id, category, summary, status, target_ref, created_at
		FROM familyup.inbox_messages
		WHERE family_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT 50
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()

	items := make([]inboxMessageDTO, 0)
	for rows.Next() {
		var m inboxMessageDTO
		if err := rows.Scan(&m.ID, &m.Category, &m.Summary, &m.Status, &m.TargetRef, &m.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		items = append(items, m)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{"messages": items})
}

func markInboxMessageRead(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	msgID := pathvar.Vars(r)["id"]
	if !sourceID.MatchString(msgID) {
		profileError(w, r, http.StatusNotFound, "message_not_found")
		return
	}
	ctx := r.Context()
	var status string
	err := tx.QueryRowContext(ctx, `
		SELECT status FROM familyup.inbox_messages WHERE family_id = $1 AND id = $2 FOR UPDATE
	`, familyID, msgID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusNotFound, "message_not_found")
		return
	}
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if status == "invalidated" {
		profileError(w, r, http.StatusGone, "target_invalidated")
		return
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE familyup.inbox_messages SET status = 'read' WHERE family_id = $1 AND id = $2
	`, familyID, msgID); err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]string{"id": msgID, "status": "read"})
}

func readReminderSettings(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	s := reminderSettingsDTO{
		PlanFollowupEnabled: false,
		WeeklyReviewEnabled: false,
		RemindTime:          "20:00",
		Timezone:            "Asia/Shanghai",
		QuietRange:          "21:30-08:00",
	}
	err := tx.QueryRowContext(ctx, `
		SELECT plan_followup_enabled, weekly_review_enabled, remind_time, timezone, quiet_range
		FROM familyup.reminder_settings WHERE family_id = $1
	`, familyID).Scan(&s.PlanFollowupEnabled, &s.WeeklyReviewEnabled, &s.RemindTime, &s.Timezone, &s.QuietRange)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, s)
}

func updateReminderSettings(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in reminderSettingsDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.RemindTime == "" {
		in.RemindTime = "20:00"
	}
	if in.Timezone == "" {
		in.Timezone = "Asia/Shanghai"
	}
	if in.QuietRange == "" {
		in.QuietRange = "21:30-08:00"
	}
	if (in.PlanFollowupEnabled || in.WeeklyReviewEnabled) &&
		(!remindTimePattern.MatchString(in.RemindTime) || !validTimezone(in.Timezone)) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO familyup.reminder_settings (
			family_id, plan_followup_enabled, weekly_review_enabled, remind_time, timezone, quiet_range, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (family_id) DO UPDATE SET
			plan_followup_enabled = EXCLUDED.plan_followup_enabled,
			weekly_review_enabled = EXCLUDED.weekly_review_enabled,
			remind_time = EXCLUDED.remind_time,
			timezone = EXCLUDED.timezone,
			quiet_range = EXCLUDED.quiet_range,
			updated_at = now()
	`, familyID, in.PlanFollowupEnabled, in.WeeklyReviewEnabled, in.RemindTime, in.Timezone, strings.TrimSpace(in.QuietRange)); err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, in)
}

func readCommerceSubscription(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	sub := subscriptionDTO{
		PlanCode:              "free",
		PlanName:              "免费基础版",
		Status:                "free",
		AutoRenew:             false,
		BasicRightsAlwaysFree: true,
	}
	var exp sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT plan_code, plan_name, status, auto_renew, channel, expires_at
		FROM familyup.subscriptions WHERE family_id = $1
	`, familyID).Scan(&sub.PlanCode, &sub.PlanName, &sub.Status, &sub.AutoRenew, &sub.Channel, &exp)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if exp.Valid {
		t := exp.Time
		sub.ExpiresAt = &t
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, plan_code, plan_name, amount_label, channel, status, created_at
		FROM familyup.order_records WHERE family_id = $1
		ORDER BY created_at DESC LIMIT 50
	`, familyID)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	defer rows.Close()
	orders := make([]orderRecordDTO, 0)
	for rows.Next() {
		var o orderRecordDTO
		if err := rows.Scan(&o.ID, &o.PlanCode, &o.PlanName, &o.AmountLabel, &o.Channel, &o.Status, &o.CreatedAt); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		orders = append(orders, o)
	}
	if rows.Err() != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, map[string]any{
		"subscription": sub,
		"orders":       orders,
		"notice":       "基础安全响应与数据查看/导出/撤权/删除权利永不收费；具体高级方案价格与额度待商业验证。",
	})
}

func submitCommerceOrder(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	key := r.Header.Get("Idempotency-Key")
	if !sourceKey.MatchString(key) {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	var in struct {
		PlanCode        string `json:"planCode"`
		Channel         string `json:"channel"`
		SimulateOutcome string `json:"simulateOutcome"` // confirmed | failed
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.PlanCode != "family_plus_monthly" && in.PlanCode != "family_plus_yearly" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.Channel == "" {
		in.Channel = "store_channel"
	}
	if in.SimulateOutcome == "" {
		in.SimulateOutcome = "confirmed"
	}
	if in.SimulateOutcome != "confirmed" && in.SimulateOutcome != "failed" {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}

	ctx := r.Context()
	reqKey := fmt.Sprintf("ord:%x", sha256.Sum256([]byte(familyID+":"+key)))

	// Idempotent receipt replay (AT-12 / AT-27)
	var existing orderRecordDTO
	err := tx.QueryRowContext(ctx, `
		SELECT id, plan_code, plan_name, amount_label, channel, status, created_at
		FROM familyup.order_records WHERE family_id = $1 AND request_key = $2
	`, familyID, reqKey).Scan(&existing.ID, &existing.PlanCode, &existing.PlanName, &existing.AmountLabel, &existing.Channel, &existing.Status, &existing.CreatedAt)
	if err == nil {
		if tx.Commit() != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		httpx.WriteJsonCtx(ctx, w, http.StatusOK, existing)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	planName := "高级家庭版（月度候选）"
	duration := 30 * 24 * time.Hour
	if in.PlanCode == "family_plus_yearly" {
		planName = "高级家庭版（年度候选）"
		duration = 365 * 24 * time.Hour
	}

	var created orderRecordDTO
	err = tx.QueryRowContext(ctx, `
		INSERT INTO familyup.order_records (family_id, plan_code, plan_name, amount_label, channel, status, request_key)
		VALUES ($1, $2, $3, '待商业验证定价', $4, $5, $6)
		RETURNING id, plan_code, plan_name, amount_label, channel, status, created_at
	`, familyID, in.PlanCode, planName, strings.TrimSpace(in.Channel), in.SimulateOutcome, reqKey).Scan(
		&created.ID, &created.PlanCode, &created.PlanName, &created.AmountLabel, &created.Channel, &created.Status, &created.CreatedAt,
	)
	if err != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}

	// Only unlock subscription when payment channel confirmed (AT-12: failed payment NEVER unlocks)
	if in.SimulateOutcome == "confirmed" {
		exp := time.Now().UTC().Add(duration)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO familyup.subscriptions (family_id, plan_code, plan_name, status, auto_renew, channel, expires_at, updated_at)
			VALUES ($1, $2, $3, 'active', true, $4, $5, now())
			ON CONFLICT (family_id) DO UPDATE SET
				plan_code = EXCLUDED.plan_code,
				plan_name = EXCLUDED.plan_name,
				status = 'active',
				auto_renew = true,
				channel = EXCLUDED.channel,
				expires_at = EXCLUDED.expires_at,
				updated_at = now()
		`, familyID, in.PlanCode, planName, strings.TrimSpace(in.Channel), exp); err != nil {
			profileError(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
	}

	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusCreated, created)
}

func cancelSubscriptionAutoRenew(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	// AT-12: cancelling auto_renew ONLY toggles auto_renew=false; status remains 'active' until expires_at
	var sub subscriptionDTO
	var exp sql.NullTime
	err := tx.QueryRowContext(ctx, `
		UPDATE familyup.subscriptions
		SET auto_renew = false, updated_at = now()
		WHERE family_id = $1 AND status = 'active'
		RETURNING plan_code, plan_name, status, auto_renew, channel, expires_at
	`, familyID).Scan(&sub.PlanCode, &sub.PlanName, &sub.Status, &sub.AutoRenew, &sub.Channel, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusConflict, "no_active_subscription")
		return
	}
	if err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	sub.BasicRightsAlwaysFree = true
	if exp.Valid {
		t := exp.Time
		sub.ExpiresAt = &t
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, sub)
}

func readUserPreferences(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	ctx := r.Context()
	p := userPreferencesDTO{Language: "zh-CN", FontScale: "standard", ReduceMotion: false}
	err := tx.QueryRowContext(ctx, `
		SELECT language, font_scale, reduce_motion FROM familyup.user_preferences WHERE family_id = $1
	`, familyID).Scan(&p.Language, &p.FontScale, &p.ReduceMotion)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, p)
}

func updateUserPreferences(w http.ResponseWriter, r *http.Request, tx *sql.Tx, familyID, _ string) {
	var in userPreferencesDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	if in.Language == "" {
		in.Language = "zh-CN"
	}
	if in.Language != "zh-CN" || (in.FontScale != "standard" && in.FontScale != "large") {
		profileError(w, r, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO familyup.user_preferences (family_id, language, font_scale, reduce_motion, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (family_id) DO UPDATE SET
			language = EXCLUDED.language,
			font_scale = EXCLUDED.font_scale,
			reduce_motion = EXCLUDED.reduce_motion,
			updated_at = now()
	`, familyID, in.Language, in.FontScale, in.ReduceMotion); err != nil || tx.Commit() != nil {
		profileError(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	httpx.WriteJsonCtx(ctx, w, http.StatusOK, in)
}
