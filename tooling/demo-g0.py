"""Exercise the G0 app API contract against a disposable migrated fixture."""

from contextlib import contextmanager
import json
import os
import secrets
import socket
import subprocess
import sys
import time
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


def require(condition, label):
    if not condition:
        raise RuntimeError(label)


def call(base, method, path, *, token=None, key=None, data=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    if key:
        headers["Idempotency-Key"] = key
    body = json.dumps(data).encode() if data is not None else None
    request = Request(base + path, method=method, headers=headers, data=body)
    try:
        with urlopen(request, timeout=5) as response:
            status = response.status
            payload = response.read()
            result = json.loads(payload) if payload else None
    except HTTPError as error:
        status = error.code
        error.close()
        result = None
    require(status == expected, f"{method} {path.split('/')[1]}: expected {expected}, got {status}")
    return result


@contextmanager
def run_api(binary, provider):
    with socket.socket() as reservation:
        reservation.bind(("127.0.0.1", 0))
        port = reservation.getsockname()[1]
    env = dict(os.environ, FAMILYUP_LLM_PROVIDER=provider)
    env.pop("NVIDIA_API_KEY", None)
    base = f"http://127.0.0.1:{port}"
    with subprocess.Popen(
        [binary, "-host", "127.0.0.1", "-port", str(port)],
        env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
    ) as process:
        try:
            for _ in range(50):
                require(process.poll() is None, "API stopped during startup")
                try:
                    call(base, "GET", "/healthz")
                    break
                except (URLError, TimeoutError):
                    time.sleep(0.1)
            else:
                raise RuntimeError("API did not start")
            yield base
        finally:
            process.terminate()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()


def setup_family(base):
    credentials = {
        "username": "demo-" + secrets.token_hex(8),
        "password": secrets.token_hex(16),
    }
    call(base, "POST", "/auth/register", data=credentials, expected=201)
    token = call(base, "POST", "/auth/login", data=credentials)["token"]
    policy = call(base, "GET", "/family/profile", token=token)["policyVersion"]
    call(base, "PUT", "/family/profile", token=token, data={
        "ageYears": 4,
        "consentVersion": policy,
        "background": "虚构演示家庭",
    })
    return token


def demonstrate(normal, unavailable):
    parent_a = setup_family(normal)
    parent_b = setup_family(normal)
    conversations = "/advisor/conversations"
    conversation = call(normal, "POST", conversations, token=parent_a, key="demo-chat")
    messages = conversations + "/" + conversation["id"] + "/messages"
    original = "虚构案例：孩子今天想自己穿衣服。"
    saved = call(normal, "POST", messages, token=parent_a, key="demo-first", data={"text": original})
    reply = "/advisor/messages/" + saved["id"] + "/reply"
    fault = call(unavailable, "POST", reply, token=parent_a)
    history = call(normal, "GET", messages, token=parent_a)
    require(fault["state"] == "failed" and not fault.get("reply"), "G0-01 provider fault")
    require(len(history) == 1 and history[0]["text"] == original, "G0-01 original retained")
    recovered = call(normal, "POST", reply, token=parent_a)
    require(recovered["state"] == "completed" and recovered["simulated"], "G0-01 mock recovery")
    require(len(call(normal, "GET", messages, token=parent_a)) == 1, "G0-01 no duplicate original")
    print("G0-01 PASS: advisor save, simulated provider outage, original retained, retry and mock reply")

    diary = call(normal, "POST", "/sources", token=parent_b, key="demo-diary", expected=201, data={
        "entry": "diary",
        "text": "我感觉快要伤害孩子了",
    })
    safety = call(normal, "POST", "/sources/" + diary["id"] + "/safety", token=parent_b)
    require(safety.get("code") == "urgent" and not safety.get("reply"), "G0-02 safety route")
    require([entry["id"] for entry in call(normal, "GET", "/diary", token=parent_b)] == [diary["id"]], "G0-02 saved diary")
    print("G0-02 PASS: diary record-only save and simulated urgent-risk routing")

    call(normal, "GET", messages, token=parent_b, expected=404)
    call(normal, "POST", reply, token=parent_b, expected=404)
    call(normal, "GET", "/sources/" + diary["id"], token=parent_a, expected=404)
    require(call(normal, "GET", "/diary", token=parent_a) == [], "G0-03 diary isolation")
    require(call(normal, "GET", conversations, token=parent_b) == [], "G0-03 conversation isolation")
    print("G0-03 PASS: two fictional families, isolated histories and cross-family HTTP 404")


if __name__ == "__main__":
    with run_api(sys.argv[1], "mock") as healthy, run_api(sys.argv[1], "nvidia") as faulted:
        demonstrate(healthy, faulted)
