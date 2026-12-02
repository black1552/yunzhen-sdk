# 完整示例

## 1. 6.1 体质辨识：预判 + 检测 + 回调

~~~go
package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/yunzhen/yunzhen-sdk/physique"
    "github.com/yunzhen/yunzhen-sdk/yunzhen"
)

func main() {
    core, err := yunzhen.NewClientFromEnv()
    if err != nil {
        log.Fatal(err)
    }
    svc := physique.New(core)

    img, err := yunzhen.FileFromPath("./tongue.png")
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := svc.Prejudge(ctx, physique.PrejudgeRequest{
        OutID:     "10001",
        Images:    img,
        ReturnURL: "https://your-domain.com/api/callback",
    }); err != nil {
        log.Fatal(err)
    }

    seconds, err := svc.Detect(ctx, physique.DetectRequest{
        OutID:       "10001",
        Age:         yunzhen.IntPtr(30),
        Sex:         yunzhen.IntPtr(yunzhen.SexMale),
        DiseaseCode: string(yunzhen.DiseaseCodeConstitution),
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Println("预计秒数:", seconds)

    http.Handle("/api/callback", svc.CallbackHandler(func(ctx context.Context, p *physique.CallbackPayload) error {
        if p.IsSuccess() {
            plan, err := p.Result.TreatPlan()
            if err != nil {
                return err
            }
            log.Println(p.Result.ConstitutionNames, plan.DiagnosticResults)
        }
        return nil
    }))
    log.Fatal(http.ListenAndServe(":8080", nil))
}
~~~

## 2. 6.2 中医辨识 v1：舌诊 + 问诊

~~~go
svc := health.New(core)

// 预判同 6.1
_ = svc.Prejudge(ctx, health.PrejudgeRequest{OutID: "10002", Images: img, ReturnURL: cb})

// 提交舌诊
sec, _ := svc.Diagnose(ctx, health.DiagnoseRequest{
    OutID: "10002", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1),
})
log.Println(sec)

// 回调 returnType=0 时提交问诊回答
_, _ = svc.Inquiry(ctx, health.InquiryRequest{
    OutID:   "10002",
    Answers: []health.Answer{{QuestionIndex: 1, AnswerCode: "是"}},
})
~~~

## 3. 6.3 中医辨识 v2：舌面象 + 问诊

~~~go
cs := composite.New(core)

err := cs.Prejudge(ctx, composite.PrejudgeRequest{
    OutID:    "10003",
    ReturnURL: cb,
    TongueImg: tongue,
    FaceImg:   face,
    StrictLevel: composite.StrictNormal2Img,
})

yes := true
sec, err := cs.Confirm(ctx, composite.ConfirmRequest{
    OutID: "10003", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1),
    Height: yunzhen.Float64Ptr(175), Weight: yunzhen.Float64Ptr(70),
    RequireInquiry: &yes,
})
~~~

## 4. 6.4 闻诊

~~~go
as := audio.New(core)
kesou, _ := yunzhen.FileFromPath("./kesou.wav")
langdu1, _ := yunzhen.FileFromPath("./langdu1.wav")
langdu2, _ := yunzhen.FileFromPath("./langdu2.wav")

sec, err := as.Task(ctx, audio.TaskRequest{
    OutID: "10004", ReturnURL: cb,
    Kesou: kesou, Langdu1: langdu1, Langdu2: langdu2,
})
~~~

## 5. 6.5 手诊

~~~go
hs := hand.New(core)
left, _ := yunzhen.FileFromPath("./left_zhang.png")
right, _ := yunzhen.FileFromPath("./right_zhang.png")

err := hs.Prejudge(ctx, hand.PrejudgeRequest{
    OutID: "10005", ReturnURL: cb,
    LeftZhangImg: left, RightZhangImg: right,
})
sec, err := hs.Detect(ctx, hand.DetectRequest{OutID: "10005", Age: yunzhen.IntPtr(30), Sex: yunzhen.IntPtr(1)})
~~~

## 6. 7.x 设备报告检索

~~~go
ds := device.New(core)
if err := ds.Login(ctx, "13800000000", md5Hex("123456")); err != nil {
    log.Fatal(err)
}
pdfs, err := ds.PDFReports(ctx, "13800000000", 5)
reports, err := ds.Query(ctx, device.QueryOptions{Phone: "13800000000", Size: 10})
for _, r := range reports {
    log.Println(r.Name, r.ConstitutionNames, r.PDF)
}
~~~

## 7. 9.1 辅诊系统

~~~go
ds := diagnosis.New(core, "TENANT001")
ticket, _ := yunzhen.EncryptJSON(aesKey, map[string]any{"uid": "D001", "timestamp": time.Now().UnixMilli()})
_, err := ds.Login(ctx, diagnosis.LoginRequest{ClientID: "id", ClientSecret: "secret", Ticket: ticket})

rec, err := ds.CreateRecord(ctx, diagnosis.CreateRecordRequest{Name: "张三", Phone: "13800000000", Age: 30, Gender: 1})
log.Println(rec.PageURL)

detail, err := ds.GetRecord(ctx, rec.RecordNumber)
log.Println(detail.Conclusion, detail.ICDName)
~~~

## 8. 9.2 HIS 基础数据对接（对接方实现）

~~~go
srv := his.NewServer(aesKey)
http.Handle("/his/hos", srv.Handler(func(ctx context.Context, req his.HosRequest) (any, error) {
    return his.Response[his.Hos]{
        Success: true, Msg: "成功",
        Data: []his.Hos{{HosName: "测试机构", HosCode: req.HosCode, State: 1}},
    }, nil
}))
~~~

## 9. 10.x 研究系统回调

~~~go
rs := research.New(core)
http.Handle("/research/tongue", rs.TongueHandler(func(ctx context.Context, r *research.TongueResult) error {
    log.Println(r.PersonName, r.ConstitutionNames)
    return nil
}))
~~~

## 10. 枚举与工具

~~~go
names := yunzhen.ConstitutionNamesOf("3,7") // ["气虚" "痰湿"]
for _, c := range yunzhen.ParseConstitutionCodes("33") {
    log.Println(c, c.String(), c.IsComposite())
}
~~~
