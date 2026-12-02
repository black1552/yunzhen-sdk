// Package his 实现 9.2 HIS 基础数据 API（由对接方提供接口，平台来调用）。
//
// 平台以 POST 表单提交 data（AES 密文），对接方返回 AES 密文的 {success,msg,data}。
// 文档：https://www.ai-tongue.com/doc_n4t9r9w8/ai-diagnosis/his-preface.html
package his

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// Response 是对接方返回的统一结构（加密前）。
type Response[T any] struct {
	// Success 是否成功
	Success bool `json:"success"`
	// Msg 返回消息
	Msg string `json:"msg"`
	// Data 数据列表
	Data []T `json:"data,omitempty"`
}

// HosRequest 是机构同步请求原文。
type HosRequest struct {
	// HosCode 机构编码，为空表示获取全部机构
	HosCode string `json:"hosCode"`
	// Timestamp 请求时间戳
	Timestamp int64 `json:"timestamp"`
}

// DeptRequest 是科室同步请求原文。
type DeptRequest struct {
	// HosCode 机构编码
	HosCode string `json:"hosCode"`
	// Timestamp 请求时间戳
	Timestamp int64 `json:"timestamp"`
}

// EmpRequest 是人员同步请求原文。
type EmpRequest struct {
	// HosCode 机构编码
	HosCode string `json:"hosCode"`
	// Timestamp 请求时间戳
	Timestamp int64 `json:"timestamp"`
}

// MedicineRequest 是药材同步请求原文。
type MedicineRequest struct {
	// HosCode 机构编码
	HosCode string `json:"hosCode"`
	// MediType 药材类型编码
	MediType string `json:"mediType"`
	// Timestamp 请求时间戳
	Timestamp int64 `json:"timestamp"`
}

// StockRequest 是药材库存查询请求原文。
type StockRequest struct {
	// HosCode 机构编码
	HosCode string `json:"hosCode"`
	// DeptCode 科室编码
	DeptCode string `json:"deptCode"`
	// MediCode 药材编码
	MediCode string `json:"mediCode"`
	// Timestamp 请求时间戳
	Timestamp int64 `json:"timestamp"`
}

// Hos 是机构数据。
type Hos struct {
	// HosName 机构名称
	HosName string `json:"hosName"`
	// HosCode 机构编码
	HosCode string `json:"hosCode"`
	// State 状态：0=停用，1=启用
	State int `json:"state"`
}

// Dept 是科室数据。
type Dept struct {
	// HosCode 所属机构编码
	HosCode string `json:"hosCode"`
	// DeptName 科室名称
	DeptName string `json:"deptName"`
	// DeptCode 科室编码
	DeptCode string `json:"deptCode"`
	// State 状态：0=停用，1=启用
	State int `json:"state"`
}

// Emp 是人员数据。
type Emp struct {
	// HosCode 所属机构编码
	HosCode string `json:"hosCode"`
	// DeptCode 所属科室编码
	DeptCode string `json:"deptCode"`
	// EmpName 人员姓名
	EmpName string `json:"empName"`
	// EmpCode 人员编码
	EmpCode string `json:"empCode"`
	// Sex 人员性别：0=未知，1=男，2=女
	Sex string `json:"sex"`
	// Phone 人员手机号
	Phone string `json:"phone"`
	// State 状态：0=停用，1=启用
	State int `json:"state"`
}

// Medicine 是药材数据。
type Medicine struct {
	// HosCode 所属机构编码
	HosCode string `json:"hosCode"`
	// DeptCode 所属科室编码
	DeptCode string `json:"deptCode"`
	// MediName 药材名称
	MediName string `json:"mediName"`
	// MediCode 药材编码
	MediCode string `json:"mediCode"`
	// Pinyin 汉语拼音
	Pinyin string `json:"pinyin"`
	// Specification 规格
	Specification string `json:"specification"`
	// Unit 单位
	Unit string `json:"unit"`
	// Origin 产地
	Origin string `json:"origin"`
	// TypeName 类型名称
	TypeName string `json:"typeName"`
	// Price 单价
	Price float64 `json:"price"`
	// Store 库存量
	Store float64 `json:"store"`
	// State 状态：0=停用，1=启用
	State int `json:"state"`
}

// Stock 是药材库存数据。
type Stock struct {
	// Price 单价
	Price float64 `json:"price"`
	// Store 库存量
	Store float64 `json:"store"`
}

// Server 帮助对接方实现 HIS 基础数据接口。
type Server struct {
	aesKey string
}

// NewServer 创建 HIS 服务端助手，aesKey 由云诊科技提供。
//
// 计费：本地构造，不计费。
//
// 示例：
//
//	srv := his.NewServer(aesKey)
//	http.HandleFunc("/his/hos", srv.Handler(func(ctx context.Context, req his.HosRequest) (any, error) {
//	    return his.Response[his.Hos]{Success: true, Msg: "成功", Data: hosList}, nil
//	}))
func NewServer(aesKey string) *Server { return &Server{aesKey: aesKey} }

// Decode 解密平台请求中的 data 字段。
//
// 计费：对接方本地处理，不计费。
//
// 示例：
//
//	var req his.DeptRequest
//	err := srv.Decode(r, &req)
func (s *Server) Decode(r *http.Request, out any) error {
	if r == nil {
		return errors.New("his: 请求为空")
	}
	if err := r.ParseForm(); err != nil {
		return fmt.Errorf("his: 解析表单失败: %w", err)
	}
	data := r.FormValue("data")
	if data == "" {
		return errors.New("his: 缺少 data 参数")
	}
	return yunzhen.DecryptJSON(s.aesKey, data, out)
}

// Encode 把响应结构加密为平台要求的密文。
//
// 计费：对接方本地处理，不计费。
//
// 示例：
//
//	cipher, err := srv.Encode(his.Response[his.Dept]{Success: true, Msg: "成功", Data: list})
//	io.WriteString(w, cipher)
func (s *Server) Encode(v any) (string, error) {
	return yunzhen.EncryptJSON(s.aesKey, v)
}

// Handler 返回通用处理器：解密请求、回调业务、加密响应。
//
// 计费：对接方本地处理，不计费。
//
// 示例：
//
//	http.Handle("/his/medicine", srv.Handler(func(ctx context.Context, req his.MedicineRequest) (any, error) {
//	    return his.Response[his.Medicine]{Success: true, Msg: "成功", Data: list}, nil
//	}))
func (s *Server) Handler[T any](fn func(ctx context.Context, req T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req T
		if err := s.Decode(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := fn(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cipher, err := s.Encode(resp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, cipher)
	}
}

// EncryptResponse 是 Encode 的包级快捷方式。
//
// 计费：本地工具函数，不计费。
//
// 示例：
//
//	cipher, _ := his.EncryptResponse(aesKey, his.Response[his.Hos]{Success: true})
func EncryptResponse(aesKey string, v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return yunzhen.AESEncrypt(string(data), aesKey)
}
