package physique

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/black1552/yunzhen-sdk/yunzhen"
)

// 接口路径。
const (
	PathPrejudge = "/backend/interfacesvc/i/tongue/secret/task/pre"
	PathDetect   = "/backend/interfacesvc/i/tongue/secret/task/do/simple"
)

// Service 是体质辨识 API 客户端。
type Service struct{ c *yunzhen.Client }

// New 创建体质辨识服务。
//
// 示例：
//
//	core, _ := yunzhen.NewClient(cfg)
//	svc := physique.New(core)
func New(c *yunzhen.Client) *Service { return &Service{c: c} }

// Prejudge 调用舌象预判接口。
//
// 计费：不计费（建议预判合格后再提交检测）。
//
// 示例：
//
//	img, _ := yunzhen.FileFromPath("./tongue.png")
//	err := svc.Prejudge(ctx, physique.PrejudgeRequest{
//	    OutID:     "10001",
//	    Images:    img,
//	    ReturnURL: "https://your-domain.com/callback",
//	})
func (s *Service) Prejudge(ctx context.Context, req PrejudgeRequest) error {
	if req.OutID == "" {
		return errors.New("physique: Prejudge 需要 OutID")
	}
	if req.ReturnURL == "" {
		return errors.New("physique: Prejudge 需要 ReturnURL")
	}
	imageType := req.ImageType
	if imageType == 0 {
		if req.Images != nil {
			imageType = 1
		} else {
			imageType = 2
		}
	}
	if imageType == 1 && req.Images == nil {
		return errors.New("physique: ImageType=1 时 Images 必传")
	}
	if imageType == 2 && req.ImageURL == "" {
		return errors.New("physique: ImageType=2 时 ImageURL 必传")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return err
	}
	fields := map[string]string{
		"outId":     req.OutID,
		"signature": signature,
		"returnUrl": req.ReturnURL,
		"imageType": strconv.Itoa(imageType),
	}
	files := map[string]*yunzhen.UploadFile{}
	if imageType == 1 {
		files["images"] = req.Images
		files["backImages"] = req.BackImages
	} else {
		fields["imageUrl"] = req.ImageURL
		fields["backImageUrl"] = req.BackImageURL
	}
	return s.c.PostMultipart(ctx, PathPrejudge, fields, files, nil)
}

// Detect 提交体质检测，返回预计完成秒数。
//
// 计费：成功即计费，重复提交返回 2609002 不重复计费。
//
// 示例：
//
//	seconds, err := svc.Detect(ctx, physique.DetectRequest{
//	    OutID:       "10001",
//	    Age:         yunzhen.IntPtr(30),
//	    Sex:         yunzhen.IntPtr(1),
//	    DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
//	})
func (s *Service) Detect(ctx context.Context, req DetectRequest) (int, error) {
	if req.OutID == "" {
		return 0, errors.New("physique: Detect 需要 OutID")
	}
	signature, err := s.c.SignOrUse(req.OutID, req.Signature)
	if err != nil {
		return 0, err
	}
	encryptData := req.EncryptData
	if encryptData == "" {
		encryptData, err = BuildEncryptData(s.c.Config().AESKey, req.Age, req.Sex, req.DiseaseCode)
		if err != nil {
			return 0, err
		}
	}
	fields := map[string]string{
		"outId":       req.OutID,
		"signature":   signature,
		"encryptData": encryptData,
	}
	var seconds int
	if err := s.c.PostMultipart(ctx, PathDetect, fields, nil, &seconds); err != nil {
		return 0, err
	}
	return seconds, nil
}

// BuildEncryptData 生成提交检测所需的 encryptData。
//
// 计费：本地工具函数，不计费。
//
// 示例：
//
//	data, err := physique.BuildEncryptData(aesKey, yunzhen.IntPtr(30), yunzhen.IntPtr(2), "C00.D00")
func BuildEncryptData(aesKey string, age, sex *int, diseaseCode string) (string, error) {
	payload := map[string]any{}
	if age != nil {
		payload["age"] = *age
	}
	if sex != nil {
		payload["sex"] = *sex
	}
	if diseaseCode != "" {
		payload["diseaseCode"] = diseaseCode
	}
	plain, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("physique: 序列化 encryptData 原始数据失败: %w", err)
	}
	return yunzhen.AESEncrypt(string(plain), aesKey)
}

// ParseCallback 验签解密并解析回调。
//
// 计费：回调解析，不计费。
//
// 示例：
//
//	cb, _ := yunzhen.CallbackFromRequest(r)
//	payload, err := svc.ParseCallback(cb)
//	if payload.IsSuccess() {
//	    log.Println(payload.Result.ConstitutionNames)
//	}
func (s *Service) ParseCallback(cb yunzhen.Callback) (*CallbackPayload, error) {
	plain, err := s.c.ParseCallback(cb)
	if err != nil {
		return nil, err
	}
	var payload CallbackPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, fmt.Errorf("physique: 解析回调原文失败: %w", err)
	}
	switch payload.ReturnType {
	case ReturnTypeResult, ReturnTypeError, ReturnTypePrejudgeOK, ReturnTypePrejudgeNG:
	default:
		return &payload, fmt.Errorf("%w: %d", yunzhen.ErrUnknownReturnType, payload.ReturnType)
	}
	return &payload, nil
}

// CallbackHandler 返回可直接注册到 http.HandleFunc 的回调处理器。
//
// 计费：回调处理，不计费。
//
// 示例：
//
//	http.Handle("/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
//	    log.Println(p.ReturnType, p.OutID)
//	    return nil
//	}))
func (s *Service) CallbackHandler(fn func(ctx context.Context, p *CallbackPayload) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cb, err := yunzhen.CallbackFromRequest(r)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		payload, err := s.ParseCallback(cb)
		if err != nil {
			http.Error(w, "error: "+err.Error(), http.StatusBadRequest)
			return
		}
		if fn != nil {
			if err := fn(r.Context(), payload); err != nil {
				http.Error(w, "error: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		yunzhen.WriteCallbackSuccess(w)
	}
}
