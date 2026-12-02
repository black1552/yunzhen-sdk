package yunzhen

import yptr "github.com/black1552/go-utils/util/ptr"

// IntPtr 返回 int 指针，便于构造可选数值字段。
//
// 示例：
//
//	req := physique.DetectRequest{OutID: "1", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1)}
func IntPtr(v int) *int { return yptr.IntPtr(v) }

// Float64Ptr 返回 float64 指针，便于构造身高、体重等可选字段。
//
// 示例：
//
//	h := yunzhen.Float64Ptr(180.0)
func Float64Ptr(v float64) *float64 { return yptr.Float64Ptr(v) }

// BoolPtr 返回 bool 指针，便于构造可选开关字段。
//
// 示例：
//
//	yes := yunzhen.BoolPtr(true)
func BoolPtr(v bool) *bool { return yptr.BoolPtr(v) }
