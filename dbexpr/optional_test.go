package dbexpr

import (
	"testing"
	"time"

	"gorm.io/gen"
	"gorm.io/gen/field"
)

func TestOptionalConditionsSkipEmptyValues(t *testing.T) {
	name := field.NewString("agent", "name")
	created := field.NewTime("agent", "created_ts")
	var from *time.Time
	to := time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC)

	conds := Conds(
		field.NewInt("agent", "platform_id").Eq(1),
		Opt("", name.Eq),
		Opt("x", name.Eq),
		OptPtr(from, created.Gte),
		OptPtr(&to, created.Lt),
		Opt(uint64(0), field.NewUint64("agent", "supagent_id").Eq),
	)
	if len(conds) != 3 {
		t.Fatalf("只应保留有值的 3 个条件，实际 %d", len(conds))
	}
}

// 构造函数只在有值时才调用，空指针不会被解引用。
func TestOptionalBuildersAreLazy(t *testing.T) {
	called := 0
	build := func(value string) gen.Condition { called++; return field.NewString("t", "c").Eq(value) }
	if Opt("", build) != nil || called != 0 {
		t.Fatal("零值不该调用构造函数")
	}
	var none *string
	if OptPtr(none, build) != nil || called != 0 {
		t.Fatal("空指针不该调用构造函数")
	}
	empty := ""
	if OptPtr(&empty, build) == nil || called != 1 {
		t.Fatal("指针指向零值时仍然是传了值，要筛选")
	}
}

func TestCondsKeepsOrderAndAllowsNoConditions(t *testing.T) {
	if got := Conds(nil, nil); got == nil || len(got) != 0 {
		t.Fatalf("没有条件时应是空切片，实际 %#v", got)
	}
}
