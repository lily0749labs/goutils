# Changelog

本项目的重要变更都会记录在此文件中。版本号遵循 [Semantic Versioning](https://semver.org/)。

## [Unreleased]

## [0.4.0] - 2026-11-30

### Added

- 时间门面导出为 `time.Helper`，并新增时区时间、无溢出月份计算、显式错误和半开时间区间 API。
- 新增时间戳转换、闭区间运算与拆分、自然日和工作日计算，支持自定义节假日。
- 新增 `Float`、`JSON`、`Sync` 门面及 `floatutil`、`jsonutil`、`syncutil` 子包，提供十进制浮点运算、JSON 字符串编码和 `sync.Map` 计数。
- 新增 `AnyTo` 严格布尔值、字符串和切片转换，转换错误可通过哨兵错误和 `ElementError` 检查。
- 新增 `Crypto.SHA512`、`String.EscapeSpecial`、`slice.DeleteFirst`、`slice.UniqueSorted`、`maps.ContainsKeys` 和 `maps.MissingKeys`。
- 新增 `pbtime` 子包：`pbtime.Format(ts, loc)` 把 protobuf 时间戳按指定时区格式化为 `YYYY-MM-DD HH:mm:ss`，未设置（nil）时返回空字符串；`pbtime.FromCarbon(t)` 把 carbon 时间转成 protobuf 时间戳，nil 和零时间返回 nil。单独成包，只有用到它的项目才会链接 `google.golang.org/protobuf`。
- 新增 `dbtypes` 子包：泛型 `dbtypes.Array[T]` 对应 PostgreSQL 一维数组列（`text[]`、`smallint[]`、`integer[]`、`bigint[]`、`boolean[]`、`real[]`、`double precision[]`，`uint64` 用 `numeric(20,0)[]` 保存完整范围）。实现 `sql.Scanner` 和 `driver.Valuer`，按 PostgreSQL 数组文本格式读写，nil 切片写成 NULL、空切片写成 `{}`；只支持一维数组，元素不能为 NULL；只依赖标准库。
- 新增 `dbexpr` 子包：`Opt` 跳过零值条件，`OptPtr` 区分未传值和显式零值，`Conds` 过滤 nil 条件，供 GORM Gen 的 `Where` 使用。

### Changed

- **不兼容变更**：字符串子包由 `stringutil` 更名为 `stringx`；根包 `goutils.String` 入口保持可用。
- **不兼容变更**：移除 `anyto.AnyToInt` 等旧包级转换函数，改用 `anyto.AnyTo` 或 `goutils.AnyTo` 的对应方法。
- **不兼容变更**：时间解析和格式化方法使用新的明确命名，例如 `ParseE` → `Parse`、`ParseLayoutE` → `ParseLayout`、`NowFormatTime` → `FormatNow`、`CarbonToDateTime` → `FormatDateTime`；`YdayRange` 和 `PreMonthRange` 分别改为 `YesterdayRange` 和 `PreviousMonthRange`。
- `StrTo` 规范方法使用 `ParseXxx`、`XxxOrZero` 和 `BoolOrFalse` 命名，旧名称保留为已弃用兼容入口。

### Fixed

- 修复在月末计算上月范围时可能返回当月的问题。
- `NowTime` 保留 Go 单调时钟，相对时间解析遵循 `WithNow` 注入时钟。
- 修复 `dbexpr` 测试中对不存在的表达式构造函数的引用。

## [0.3.0] - 2026-08-26

### Added

- 新增 `Money.FormatCents` 金额格式化门面。
- 新增泛型 `slice`、`maps` 和 `queue` 子包。
- 新增 Unicode 安全的 `String` 字符串门面。
- 新增安全随机、严格解析和现代加密入口。

### Changed

- 强化雪花 ID、时间处理和现有门面 API。

[Unreleased]: https://github.com/lily0749labs/goutils/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/lily0749labs/goutils/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/lily0749labs/goutils/releases/tag/v0.3.0
