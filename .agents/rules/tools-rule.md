# Git 与 GitHub

先用 git status -sb、git remote -v 核实工作区和目标仓库，保护已有修改。前期直接在 main 开发，无强制 PR 或 worktree。避免混入其他任务，提交前检查暂存差异。提交示例为 feat(wbs-2.1): implement session login (#12)。
使用 gh issue view 查看正文、评论、标签与依赖。仅按已授权范围提交、推送、评论、改标签、关闭或发布。写入前核对仓库、编号和已有记录，写后回读。失败先查实际状态再重试，避免重复操作。离线时交付草稿并注明未同步。禁止在输出中暴露令牌。

用户要求完整执行 FamilyUp Issue 时，按 [通过验证后交付](../workflows/issue-lifecycle.md#通过验证后交付) 执行当前 Issue 的提交、推送、交付评论及待审标签更新。仅澄清、规划、审查、验证或用户指定只做本地时，以请求的边界为准。关闭 Issue、发布版本及变更其他 Issue 仍按各自授权处理。
