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
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    []T    `json:"data,omitempty"`
}

// HosRequest 是机构同步请求原文。
type HosRequest struct {
	HosCode   string `json:"hosCode"`
	Timestamp int64  `json:"timestamp"`
}

// DeptRequest 是科室同步请求原文。
type DeptRequest struct {
	HosCode   string `json:"hosCode"`
	Timestamp int64  `json:"timestamp"`
}

// EmpRequest 是人员同步请求原文。
type EmpRequest struct {
	HosCode   string `json:"hosCode"`
	Timestamp int64  `json:"timestamp"`
}

// MedicineRequest 是药材同步请求原文。
type MedicineRequest struct {
	HosCode   string `json:"hosCode"`
	MediType  string `json:"mediType"`
	Timestamp int64  `json:"timestamp"`
}

// StockRequest 是药材库存查询请求原文。
type StockRequest struct {
	HosCode   string `json:"hosCode"`
	DeptCode  string `json:"deptCode"`
	MediCode  string `json:"mediCode"`
	Timestamp int64  `json:"timestamp"`
}

// Hos 是机构数据。
type Hos struct {
	HosName string `json:"hosName"`
	HosCode string `json:"hosCode"`
	State   int    `json:"state"`
}

// Dept 是科室数据。
type Dept struct {
	HosCode  string `json:"hosCode"`
	DeptName string `json:"deptName"`
	DeptCode string `json:"deptCode"`
	State    int    `json:"state"`
}

// Emp 是人员数据。
type Emp struct {
	HosCode  string `json:"hosCode"`
	DeptCode string `json:"deptCode"`
	EmpName  string `json:"empName"`
	EmpCode  string `json:"empCode"`
	Sex      string `json:"sex"`
	Phone    string `json:"phone"`
	State    int    `json:"state"`
}

// Medicine 是药材数据。
type Medicine struct {
	HosCode       string  `json:"hosCode"`
	DeptCode      string  `json:"deptCode"`
	MediName      string  `json:"mediName"`
	MediCode      string  `json:"mediCode"`
	Pinyin        string  `json:"pinyin"`
	Specification string  `json:"specification"`
	Unit          string  `json:"unit"`
	Origin        string  `json:"origin"`
	TypeName      string  `json:"typeName"`
	Price         float64 `json:"price"`
	Store         float64 `json:"store"`
	State         int     `json:"state"`
}

// Stock 是药材库存数据。
type Stock struct {
	Price float64 `json:"price"`
	Store float64 `json:"store"`
}

// Server 帮助对接方实现 HIS 基础数据接口。
type Server struct {
	aesKey string
}

// NewServer 创建 HIS 服务端助手，aesKey 由云诊科技提供。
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
// 示例：
//
//	cipher, err := srv.Encode(his.Response[his.Dept]{Success: true, Msg: "成功", Data: list})
//	io.WriteString(w, cipher)
func (s *Server) Encode(v any) (string, error) {
	return yunzhen.EncryptJSON(s.aesKey, v)
}

// Handler 返回通用处理器：解密请求、回调业务、加密响应。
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
