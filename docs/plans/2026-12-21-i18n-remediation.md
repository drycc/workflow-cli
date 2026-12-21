# workflow-cli i18n 全面审计与整改方案

**日期：** 2026-12-21
**Status:** Implemented
**范围：** 本仓库非 vendor、非测试的 Go 代码与 `pkg/i18n` 翻译目录。

## 1. 审计方法与基线

- 用 Go AST 扫描全部非测试源码（91 个文件），识别用户可见输出点：
  - cobra `Short`/`Long`/`Flag` 描述、`Use`/`Example`
  - `fmt.Print*/Fprint*/Sprintf*`、`DryccCmd.Print*/PrintErr*`
  - `fmt.Errorf`、`errors.New`
  - `getDefaultFormatTable` 表头与 `table.Append` 行标签
- 统计 `pkg/i18n/translations/drycc/*/LC_MESSAGES/cli.po` 的翻译覆盖。
- 现有 `i18n.T` 调用点 510 处，全部集中在 `internal/parser`（及少量 `cmd/root.go`、`internal/commands`、`pkg/settings`）。

## 2. 现状结论

### 2.1 已做好的部分

| 范围 | 结果 |
| --- | --- |
| cobra `Short` / `Long` / flag 描述 | 0 处遗漏，已全部 `i18n.T` 包裹 |
| 命令/参数语法 `Use`（162 处） | 未翻译，属正确做法（命令必须是英文） |
| `Example`（`cobra-Example` 12 处 + `CustomExample` 61 处） | 未翻译，命令语法保留英文；`CustomExample` 的占位符说明已翻译，可接受 |
| `cmd/root.go` 根命令说明 | 已翻译 |
| 运行环境 | `LANG`/`LC_ALL`/`LC_MESSAGES` 支持 en_US、zh_CN；缺失时回退 msgid（英文），可增量改造 |

### 2.2 主要问题

| # | 问题 | 规模（未包裹的 user-facing 字面量） |
| --- | --- | --- |
| P0-1 | **`internal/commands` 运行期输出基本没有 i18n**：所有表格数据、为空提示、错误、警告、交互提示均为硬编码英文 | 错误 59 处、直接 `Print*` 10 处、`Sprintf` 文案 29 处（去重约 110+ 条文案）；`table.Append` 详情行标签 101 处 / 59 个不同标签（`App:`、`Created:`、`Container:`…）；表头 109 处 / 61 个不同表头（`NAME`、`VALUE`、`UPDATED`…）。合计约 300 个调用点 |
| P0-2 | **`internal/parser` 参数校验错误未翻译** | 20 处 `fmt.Errorf`（如 healthchecks/lifecycles 类型错误、格式校验、`parse.go` 头部解析错误） |
| P0-3 | **基础包错误未翻译** | `pkg/settings` 6 处（配置文件不存在、环境变量校验、只读限制）；`internal/loader` 2 处（同一条 workspace 提示重复）；`pkg/git` 3 处；`pkg/ssh` 2 处 |
| P0-4 | **zh_CN 翻译目录有 20 条未翻译** | 全部在 `internal/parser`：`gateways.go`、`routes.go`、`healthchecks.go`、`lifecycles.go`（共 390 条，已译 370 条，5.1% 未译） |
| P0-5 | **无自动化门禁**：新增字符串不包裹、翻译留空都不会被发现 | 目前只能靠人工 review；`scripts/update-translations.sh` 默认提取范围此前仅 `cmd` + `internal/parser`，连已包裹的 3 条命令层文案也是本次才纳入 |
| P1-1 | 提取范围未覆盖所有可能放字符串的包 | 已加入 `internal/commands`、`pkg/settings`；尚缺 `internal/loader`、`internal/plugins`、`internal/completion`、`pkg/git`、`pkg/ssh`、`pkg/coder` 等 |
| P1-2 | 文案重复 | 例如 `internal/loader` 两处 "no workspace specified…"（同一含义重复）；`commands/config.go` 两处 "Only one of ptype and group…"；重复会增加翻译与维护成本 |
| P2-1 | 表格在中文下的列宽/对齐风险 | 61 个表头 + 59 个行标签若翻译为中文，`tablewriter` 自定义 renderer 需要验证 CJK 双宽字符对齐 |
| P2-2 | 标签与表头是否翻译未约定 | 目前完全英文，需要明确产品口径 |

### 2.3 明确的非目标（不应翻译）

- cobra `Use` 命令/参数语法。
- `Example` 中的命令行本身（占位符说明可翻译）。
- 机器可读格式：`key=value`、`type=#unit` 示例、环境变量名、JSON/YAML 字段、API 路径。
- 控制面返回的数据值（域名、镜像、状态枚举、`http_get`/`tcp_socket` 等类型标识）。
- `controller-sdk-go` 返回的英文错误（库层不感知 locale）。

## 3. 整改方案

### 3.1 统一约定

1. 所有面向用户的**运行期文案**（错误、警告、提示、成功消息、空列表提示、表头、详情标签）都用 `i18n.T()` 包裹。
2. 格式化保持 Go 习惯，不拼接已翻译片段：
   - 输出：`d.Printf(i18n.T("No addons found in %s app.")+"\n", app)`
   - 错误：`fmt.Errorf(i18n.T("failed to write Procfile: %w"), err)` 或 `errors.New(i18n.T("..."))`
   - 表头/标签：`[]string{i18n.T("NAME"), i18n.T("KIND")}`、`[]string{i18n.T("App:"), build.App}`
3. 每条文案只保留一个完整句子/格式串（包含 `%s`、`%w` 顺序），不要分段拼接；nested error 的 `%w` 必须保留以保持 `errors.Is/As`。
4. 同一文案在多处使用时抽成包内常量/辅助函数（如 workspace 提示），避免重复 msgid。
5. 技术标识（`http_get`、`post_start`、`key=value` 格式示例）在译文中保持原样。
6. `en_US` 目录的 `msgstr` 必须与 `msgid` 完全一致（测试以 `en_US` 断言输出）。
7. 保留 `--ssl-verify`、`--ca-cert` 等 flag 名称不译。

### 3.2 工具链整改

1. **扩大提取范围**：`scripts/update-translations.sh` 的 `WORFLOW_CLI_DEFAULT_LOCATIONS` 覆盖 `cmd`、`internal`、`pkg`，显式排除 `pkg/i18n`、`pkg/testutil`（或维护一个明确目录清单，含 `internal/loader`、`internal/plugins`、`internal/completion`、`pkg/git`、`pkg/ssh`、`pkg/coder`）。
2. **新增 i18n 门禁脚本**（建议 `scripts/check-i18n.sh`，CI 执行）：
   - 用 Go AST 复刻本次审计规则，发现未包裹的用户可见字面量即失败；白名单覆盖：`Use`、`Example`、格式化占位纯技术串（如 `%s=%v`）、flag 名、API 路径、环境变量赋值。
   - 校验 zh_CN `.po`：不允许 `msgstr ""` 或 `msgstr == msgid`（`template.pot` 头部除外）；`msgfmt --check-format` 校验占位符。
   - 校验 `en_US`：`msgstr == msgid`。
3. **翻译更新流程**：新增/改文案后一律执行 `scripts/update-translations.sh -xkg`，补 zh_CN 后执行 `-g`；禁止手改 `.mo`。

### 3.3 分任务实施

按独立可提交的批次拆分：

**批次 1：补齐存量与门禁（小）**
- 补齐 zh_CN 缺失的 20 条（gateways/routes/healthchecks/lifecycles）。
- 扩大提取范围，加入提案 3.2 的门禁脚本与 CI 调用（可先对白名单放行存量问题，再逐批清零）。
- 去重 `internal/loader` 的重复 workspace 错误。

**批次 2：错误与校验文案（中）**
- `internal/parser` 20 处校验错误 + `parse.go`。
- `pkg/settings` 6 处、`internal/loader`、`pkg/git` 3 处、`pkg/ssh` 2 处。
- `internal/commands` 错误 59 处（可按 domain 分多个 commit：addons/config/builds/keys/token/…）。

**批次 3：运行期输出与交互（中大）**
- `internal/commands` 的 `Print*`/`Sprintf` 文案 39 处（空列表提示、WARNING 确认提示、keys 交互、等待/成功消息等）。
- 注意 WARNING 多行模板与 `fmt.Scanln` 前的 prompt 保持整句翻译。

**批次 4：表格表头与详情标签（中大，需先做对齐验证）**
- 表头 61 个、详情行标签 59 个全部包裹 `i18n.T`。
- 在 `LANG=zh_CN.UTF-8` 下实测 `ps list`、`apps info`、`apps list`、`certs list` 等表格对齐；若 `tablewriter` 对 CJK 宽度计算有偏差，调整 `getDefaultFormatTable`/renderer 或 cell padding 计算。
- 如产品决定表头/标签保持英文，则在门禁白名单中明确豁免并在 AGENTS.md 记录。

**批次 5：翻译与回归**
- 对新增的全部 zh_CN 条目翻译（预计新增 ~200 条，去重后约 180-220 条）。
- 文档：更新 `AGENTS.md` 的 i18n 小节（明确运行期输出/错误/表格也在范围内、提取范围、门禁命令）。
- 抽样测试：在 zh_CN 下跑 `--help`、错误路径、空列表、表格命令各至少一个用例；避免与 `main_test.go` 的 en_US 全局设置冲突（需要时在单独测试中显式加载 zh 目录，或直接校验 `.po`/`i18n.T` 映射）。

### 3.4 验收标准

1. 门禁 AST 扫描：范围内未包裹的用户可见字符串为 0（白名单除外）。
2. `zh_CN` `.po`：`msgstr` 空/等于 msgid 的条目为 0；`msgfmt --check` 通过。
3. `LANG=zh_CN.UTF-8` 快速验证：`--help`、`login` 报错、`apps list` 空列表、`ps list` 表格、`keys add` 交互提示均为中文且对齐正常。
4. `go vet ./... && go test ./...` 全绿（en_US 路径输出不变）。
5. `scripts/update-translations.sh -xkg` 重复执行无 diff（除时间戳/行号），无新增未译条目。

### 3.5 风险与注意事项

- **测试依赖 en_US**：`internal/commands/main_test.go` 固定 `LANG=LC_ALL=LC_MESSAGES=en_US.UTF-8`，`en_US` 的 `msgstr` 必须与 msgid 一致，批量提取后需检查 `en_US` 是否被误改。
- **CJK 表格宽度**：中文双宽字符可能破坏列对齐，批次 4 必须先验证再铺开。
- **占位符与语序**：中文译文不得漏掉 `%s`/`%d`/`%w` 或改变 `%w` 包装；`msgfmt --check-format` 纳入门禁。
- **提取器局限**：`go-xgettext` 对多行拼接、变量拼接识别有限；改文案时保持单一完整字面量，避免 `i18n.T("a") + i18n.T("b")` 式拼接。
- **误翻技术串**：`http_get`、`tcp_socket`、`post_start`、`key=value` 示例、命令名等保持原文。
- **范围边界**：`controller-sdk-go` 的错误文案不在本次整改范围。

## 4. 规模估算

| 区域 | 未包裹调用点 | 不同文案（约） | 涉及文件 |
| --- | ---: | ---: | ---: |
| `internal/commands` 错误/输出/提示 | 98 | 110+ | ~40 |
| `internal/parser` 校验错误 | 20 | 20 | 6 |
| 基础包（settings/loader/git/ssh） | 13 | 12 | 4 |
| 表头 + 详情标签 | 210 | 120（61+59） | ~25 |
| zh_CN 存量未译 | — | 20 | 4 |
| **合计** | **~340** | **~280** | **~59** |
