# AI Skills

TOPF ships **skills** for AI coding agents such as Claude Code or opencode, in the [`skills/`](https://github.com/postfinance/topf/tree/main/skills) directory. A skill is a Markdown file (`SKILL.md`) with steps and references that the agent reads before a task. It doesn't run any code itself.

| Skill | Purpose |
| ----- | ------- |
| [`migrate-talhelper-to-topf`](https://github.com/postfinance/topf/tree/main/skills/migrate-talhelper-to-topf) | Migrate a cluster from talhelper (archived) to TOPF, see [Coming from talhelper](migration-from-talhelper.md) |
| [`talos-v114-migration`](https://github.com/postfinance/topf/tree/main/skills/talos-v114-migration) | Convert patches from the single-document format of Talos 1.13 and older to the [multi-document format](https://docs.siderolabs.com/talos/v1.14/reference/configuration/overview) of Talos 1.14, e.g. to `KubeletConfig` or `VolumeConfig` |

## Use a Skill

- **opencode** finds the skills in `skills/` by itself.
- **Claude Code**: copy the skill folders to `~/.claude/skills/` or to `.claude/skills/` in your project.

The steps are also written for humans, so you can follow a `SKILL.md` yourself.

!!! warning "AI-generated"
    Unlike the TOPF code, the skills are written by AI and not fully reviewed. They may contain errors or outdated mappings. Check the result against the [TOPF](configuration.md) and [Talos](https://docs.siderolabs.com/talos/v1.14/reference/configuration/overview) documentation, and run `topf apply --dry-run` before applying it. If you find an error, open an [issue](https://github.com/postfinance/topf/issues).
