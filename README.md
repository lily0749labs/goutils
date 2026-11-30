# goutils

Go 常用工具库。

需要 Go 1.25.0 或更高版本。

## 安装

```bash
go get github.com/lily0749labs/goutils@latest
```

## 模块

- `AnyTo`：任意值转换
- `StrTo`：字符串转换
- `Valid`：常见格式校验
- `Crypto`：哈希、AES、RSA 和 bcrypt
- `Float`：十进制浮点运算、截断和四舍五入
- `Rand`：随机数、随机字符串和英文名
- `ID`：UUID 和雪花 ID
- `JSON`：JSON 字符串编码和 HTML 转义控制
- `Money`：整数最小货币单位格式化
- `Time`：日期、时间戳和时间范围
- `String`：Unicode 字符串、脱敏和命名转换
- `Sync`：`sync.Map` 计数
- `slice`：类型安全的泛型切片函数
- `maps`：类型安全的泛型 Map 函数
- `queue`：支持 Context 取消和并发关闭的泛型队列
- `dbtypes`：数据库列的通用 Go 类型，泛型 `Array[T]` 对应 PostgreSQL 一维数组列（`text[]`、`integer[]`、`bigint[]` 等），只依赖标准库
- `dbexpr`：GORM Gen 可选查询条件与 nil 条件过滤
- `pbtime`：protobuf 时间戳格式化和 Carbon 转换

## 使用门面

```go
package main

import (
	"fmt"

	"github.com/lily0749labs/goutils"
)

func main() {
	value, err := goutils.AnyTo.Int("123")
	if err != nil {
		panic(err)
	}

	fmt.Println(value)
	number, err := goutils.StrTo.ParseInt("456")
	if err != nil {
		panic(err)
	}

	ciphertext, err := goutils.Crypto.EncryptGCM("1234567890abcdef", "hello")
	if err != nil {
		panic(err)
	}
	plaintext, err := goutils.Crypto.DecryptGCM("1234567890abcdef", ciphertext)
	if err != nil {
		panic(err)
	}

	fmt.Println(number)
	fmt.Println(goutils.Valid.Email("user@example.com"))
	fmt.Println(goutils.Crypto.MD5("hello"))
	fmt.Println(string(plaintext))
	secureText, err := goutils.Rand.SecureString(16)
	if err != nil {
		panic(err)
	}
	fmt.Println(secureText)
	fmt.Println(goutils.ID.Token())
	fmt.Println(goutils.Money.FormatCents(12345))
	fmt.Println(goutils.Time.NowTime())
	fmt.Println(goutils.String.Mask("13800138000", 3, 4))
}
```

结构体方法承载实际实现，推荐通过根包门面调用，例如 `goutils.AnyTo.Int("123")`。

字符串转整数或布尔值时，如果需要识别非法输入，使用返回错误的解析方法，
例如 `StrTo.ParseInt`、`StrTo.ParseUint64` 和 `StrTo.ParseBool`。
允许解析失败时返回零值的场景可使用 `StrTo.IntOrZero`、`StrTo.Uint64OrZero` 和 `StrTo.BoolOrFalse`。

新代码中的对称加密推荐使用 `Crypto.EncryptGCM` 和 `Crypto.DecryptGCM`。
GCM 会为每次加密生成随机 Nonce，并校验密文完整性。

RSA 加密推荐使用 `Crypto.EncryptRSAOAEP` / `DecryptRSAOAEP`，签名验签使用
`Crypto.SignRSAPSS` / `VerifyRSAPSS`。安全令牌或密码材料推荐使用
`Rand.SecureString`、`Rand.SecureInt`，这些方法会返回随机源错误。

严格切片转换使用 `StrTo.ParseInts`、`StrTo.ParseUints`、`StrTo.ParseBools` 等方法，
失败时 `ElementError` 会提供元素下标和原始值。时间解析使用 `Time.Parse`
或 `Time.ParseLayout`；测试中可通过 `Time.WithNow` 注入固定时钟，
`now`、`yesterday` 和 `tomorrow` 也会使用该时钟。

`Time.NowTime()` 保留 Go 单调时钟，适合计算进程内持续时间；如需转换到
配置时区，使用 `Time.NowInTimezone()`。数据库范围查询推荐使用
`TodayHalfOpenRange()`、`YesterdayHalfOpenRange()` 和 `PreviousMonthHalfOpenRange()`
返回的 `[start, end)` 半开区间。

## 从 v0.3.0 升级

v0.4.0 包含接口调整。直接导入字符串子包时，将 `stringutil` 改为 `stringx`；
使用 `goutils.String` 的代码无需调整。旧 `anyto` 包级函数（如 `AnyToInt`）改为
`goutils.AnyTo.Int` 等方法。时间解析方法 `ParseE`、`ParseLayoutE` 分别改为
`Parse`、`ParseLayout`，其他命名调整见 [CHANGELOG.md](CHANGELOG.md)。
`StrTo` 的旧名称保留兼容，新代码推荐采用 `ParseXxx` 和 `XxxOrZero` 命名，
详见 [strto/README.md](strto/README.md)。

## 开发与验证

```bash
go test ./...
go test -race ./...
go vet ./...
```
