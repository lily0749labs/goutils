package dbexpr

import "gorm.io/gen"

// Opt 在 v 不是零值时用 build 生成条件，否则返回 nil（不筛选）。
// 构造函数只在有值时才被调用。零值（空字符串、0、false）都表示"没传"；
// 要区分"没传"和"传了零值"，字段用指针并改用 OptPtr。
func Opt[T comparable, C gen.Condition](v T, build func(T) C) gen.Condition {
	var zero T
	if v == zero {
		return nil
	}
	return build(v)
}

// OptPtr 在指针非空时用 *p 生成条件，指针为空时不筛选。
func OptPtr[T any, C gen.Condition](p *T, build func(T) C) gen.Condition {
	if p == nil {
		return nil
	}
	return build(*p)
}

// Conds 去掉 nil 条件，结果可直接传给 Where(...)；列表和计数共用同一份条件时只构造一次。
func Conds(conds ...gen.Condition) []gen.Condition {
	out := make([]gen.Condition, 0, len(conds))
	for _, c := range conds {
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}
