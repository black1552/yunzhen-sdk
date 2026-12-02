# 数据结构

## 1. 内核（`yunzhen`）

~~~go
type Config struct {
    BaseURL          string
    DevID            string
    DevSecret        string
    DevRSAPrivateKey string
    RSAPublicKey     string
    AESKey           string
    HTTPClient       *http.Client
    Timeout          time.Duration
    UserAgent        string
}

type Result struct {
    Code int             `json:"code"`
    Msg  string          `json:"msg"`
    Data json.RawMessage `json:"data"`
}

type APIError struct {
    Code       int
    Msg        string
    StatusCode int
    Raw        string
}

type AccessTokenData struct {
    AccessToken  string `json:"access_token"`
    TokenType    string `json:"token_type"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`
    Scope        string `json:"scope"`
    JTI          string `json:"jti"`
}

type Callback struct {
    OutID       string
    Signature   string
    EncryptData string
}

type UploadFile struct {
    Filename string
    Data     []byte
}
~~~

## 2. 通用模型（`yunzhen`）

~~~go
type IllProbability struct {
    Scope            float64
    Tip              string
    Explanation      string
    IllProbabilities []IllProbabilityItem
}

type IllProbabilityItem struct {
    Name        string
    Probability int
    Tip         string
    Level       string
}

type TreatPlan struct {
    DiagnosticResults       string
    SportsHealthCare        []TreatPlanSection
    DietRehabilitation      []TreatPlanSection
    DietRehabilitationV2022 map[string]any
    Recuperates             []TreatPlanSection
    DrugHealthCare          []TreatPlanSection
    MassageHealthCare       []TreatPlanMassage
    OccurReason             []TreatPlanSection
    MainPerformance         []TreatPlanSection
    Predisposition          []TreatPlanSection
}
~~~

## 3. 体质辨识（`physique`）

~~~go
type PrejudgeRequest struct {
    OutID        string
    Signature    string
    ImageType    int
    Images       *yunzhen.UploadFile
    BackImages   *yunzhen.UploadFile
    ImageURL     string
    BackImageURL string
    ReturnURL    string
}

type DetectRequest struct {
    OutID       string
    Signature   string
    EncryptData string
    Age         *int
    Sex         *int
    DiseaseCode string
}

type Result struct {
    ConstitutionCodes     string
    ConstitutionNames     string
    ConstitutionCurveSort int
    ConstitutionDescribe  string
    SingleConfig          string
    SingleConfigName      string
    TreatPlanJSON         string
    Feature               string
    IllProbability        *yunzhen.IllProbability
}

type CallbackPayload struct {
    OutID      string
    ReturnType int
    Result     *Result
    Error      *yunzhen.CallbackError
}
~~~

## 4. 其他业务包

| 包 | 关键类型 |
| --- | --- |
| `health` | `PrejudgeRequest` / `DiagnoseRequest` / `InquiryRequest` / `Answer` / `Question` / `Result`（含 `SymptomName`）/ `CallbackPayload` |
| `composite` | `PrejudgeRequest` / `ConfirmRequest` / `InquiryRequest` / `Question` / `DiseaseRisk` / `Result`（含 `HealthIndex`、`DiseaseRisks`） |
| `audio` | `TaskRequest` / `Feature` / `Result{Kesheng,Yusheng}` / `CallbackPayload` |
| `hand` | `PrejudgeRequest` / `DetectRequest` / `ComResult{Risk}` / `CallbackError`（按部位）/ `CallbackPayload` |
| `device` | `Report` / `QueryOptions` |
| `diagnosis` | `LoginRequest` / `LoginResult` / `CreateRecordRequest` / `CreateRecordResult` / `RecordDetail` / `Prescription` / `Medicine` |
| `his` | `HosRequest` / `DeptRequest` / `EmpRequest` / `MedicineRequest` / `StockRequest` / `Hos` / `Dept` / `Emp` / `Medicine` / `Stock` / `Response[T]` |
| `research` | `Callback` / `TongueResult` / `FaceResult` |

## 5. 健康指导方案（treatPlanJson）

| 字段 | JSON key | 类型 | 说明 |
| --- | --- | --- | --- |
| `DiagnosticResults` | `diagnostic_results` | String | 诊断结果 |
| `SportsHealthCare` | `sports_health_care` | Array | 运动保健 |
| `DietRehabilitation` | `diet_rehabilitation` | Array | 饮食调养 |
| `DietRehabilitationV2022` | `diet_rehabilitation_v2022` | Object | 2022 新增 |
| `Recuperates` | `recuperates` | Array | 情志起居 |
| `DrugHealthCare` | `drug_health_care` | Array | 药物调养 |
| `MassageHealthCare` | `massage_health_care` | Array | 穴位保健 |
| `OccurReason` | `occur_reason` | Array | 形成原因 |
| `MainPerformance` | `main_performance` | Array | 主要表现 |
| `Predisposition` | `predisposition` | Array | 易感疾病 |

~~~go
plan, err := payload.Result.TreatPlan()
if err != nil {
    return err
}
for _, s := range plan.SportsHealthCare {
    log.Println(s.Message)
    for _, it := range s.Items {
        log.Println(" -", it.Name, it.Photo)
    }
}
~~~
