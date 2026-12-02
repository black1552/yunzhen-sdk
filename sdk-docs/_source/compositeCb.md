# 结果回调
## 接口描述
- 此接口由第三方提供，用于接收平台返回的结果数据。
- 一般来说，平台返回给第三方数据时每隔1秒通知一次，共计通知3次，直到响应success则不再通知。
## 接口说明
- 请求地址： 第三方提供
- 请求头：无
- 请求方式： POST
## 请求参数
- 使用form-data方式传参。
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 签名 | signature | String | 是 | 对outId进行RSA签名后得到的字符串。这里使用的是平台私钥签名，第三方应该使用平台公钥（rsaPublicKey）验签 |
| 结果加密数据 | encryptData | String | 是 | 需要使用AES进行解密。解密算法请参考“资源下载”。根据原文中returnType字段的值不同，则返回类型不同，详见下面请求示例 |
- encryptData对应原文中returnType字段各个值的含义如下表：
| 类型 | 含义 |
| returnType=31 | 预判结果合法 |
| returnType=32 | 预判结果不合法 |
| returnType=0 | 问诊问题 |
| returnType=1 | 最终结果 |
| returnType=2 | 错误提示 |
## 请求示例
### 1、预判结果合法
#### 原文示例
```
{
"outId": "1",
"returnType": 31
}
```
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=31表示预判是舌象，可以继续调用“确认提交接口”。注意这里以舌象图片为准，也就是说即使面象图片不合法，也不影响returnType字段。 |
### 2、预判结果不合法
#### 原文示例
```
{
"errorMap": {
"tongue": {
"code": 206,
"msg": "图片不是舌下（请拍摄带有舌下的、清晰的彩色照！）"
}
},
"outId": "2",
"returnType": 32
}
```
#### 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=32表示预判不是舌象。此时不建议再调用“舌诊接口”，因为仅仅会得出同样的错误提示 |
| 错误信息 | error | Object | 是 | 详见错误码列举 |
### 3、问诊问题
#### 原文示例
```
{
"inquiryRound": 1,
"lang": {},
"outId": "1",
"question": {
"questionList": [
{
"answerOptions": "是,否",
"defaultOption": "否",
"mainPerformance": "胸廓饱满胀痛，并且疼痛感会在运动或咳嗽后加重",
"questionContent": "您是否常常感觉胸廓饱满胀痛，并且疼痛感会在运动或咳嗽后加重？",
"questionIndex": 1,
"subAnswerOptions": ""
},
{
"answerOptions": "是,否",
"defaultOption": "否",
"mainPerformance": "食欲减退，肢体沉重，腹部胀满，甚至拉肚子",
"questionContent": "您是否常常感觉食欲减退，肢体沉重，腹部胀满，甚至有拉肚子等症状？",
"questionIndex": 2,
"subAnswerOptions": "食欲减退,常感到肢体沉重,常感到腹胀,经常拉肚子"
},
{
"answerOptions": "是,否",
"defaultOption": "否",
"mainPerformance": "胸口有憋闷疼痛感，甚至疼痛能牵涉到肩背部、手臂内侧等部位",
"questionContent": "您是否常常感觉到胸口有憋闷疼痛感，甚至疼痛能牵涉
...[trunc]
```
#### 参数说明
基础参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 第三方单据流水号 | outId | String | 是 | 第三方唯一标识 |
| 返回类型 | returnType | Number | 是 | returnType=0表示是问诊问题 |
| 问诊问题 | question | Object | 是 | 详见问题参数 |
| 问诊轮次 | inquiryRound | Number | 是 | 一次舌面象检测可以包含0到n次问诊返回。这里指明当前是第几次问诊返回 |
| 国际化资源 | lang | Object | 否 | 国际化键值对，key是原文哈希值，value是国际化内容 |
问题参数
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 问题项 | questionList | Array | 是 | 详见问题项参数 |
问题项参数
- 参数说明
| 参数名 | 变量 | 类型 | 必填 | 描述 |
| 问题序号 | questionIndex | Number | 是 | - |
| 问题内容 | questionContent | String | 是 | - |
| 主要变现 | mainPerformance | String | 否 | 辅助字段，可不使用 |
| 问题选项 | answerOptions | String | 是 | 多个逗号隔开 |
| 问题默认选项 | defaultOption | String | 是 | 调用“问诊接口”接口时，如果用户没有选择问题选项，则使用此值 |
| 问题子选项 | subAnswerOptions | String | 否 | 多个逗号隔开 |
- 使用说明
当接收到问诊问题时，请设计问诊页面，按问题描述、问题选项（单选）由用户选择。选择后将问诊结果提交至“问诊回答接口”，等待结果返回。
- 如果用户没有对某个问题回答，请使用defaultOption填入值，确保每个问题有答案。
- 如果subAnswerOptions不为空时，既可以使用answerOptions选项作为回答，也可以使用subAnswerOptions选项作为回答：
如果使用answerOptions，则按照上面两个步骤设计问题项页面和构造问诊回答。原文形如：{"inquiryAnswers":[{"answerCode":"是","questionIndex":1},{"answerCode":"否","questionIndex":2}],"outId":"1"}。
- 如果使用subAnswerOptions，则忽略answerOptions、answerOptionsDescJson、answerOptionsMultiMediaList和defaultOption字段；设计问题项页面和构造问诊回答时使用此字段选项，可以为空，也可以多个选项逗号拼接。原文形如：{"inquiryAnswers":[{"subAnswers":"常感抑郁愤怒","questionIndex":1},{"subAnswers":"咳痰","questionIndex":2}],"outId":"1"}。
### 4、最终结果
#### 原文示例
{
"lang": {},
"outId": "1",
"result": {
"bmiEvaluation": {
"bmi": {
"explain": "BMI是身体质量指数，是目前国际上常用的衡量人体胖瘦程度以及是否健康的一个标准",
"result": "偏重",
"rule": [
{
"upper": 18.5,
"value": "消瘦"
},
{
"floor": 18.5,
"upper": 24,
"value": "正常"
},
{
"floor": 24,
"upper": 28,
"value": "偏重"
},
{
"floor": 28,
"value": "肥胖"
}
],
"value": 24.7
},
"height": {
"explain": "人体的纵向生长，受遗传因素的影响较大",
"result": "偏高",
"rule": [
{
"upper": 158.81,
"value": "矮"
},
{
"floor": 158.81,
"upper": 165.12,
"value": "偏矮"
},
{
"floor": 165.12,
"upper": 177.42,
"value": "标准"
},
{
"floor": 177.42,
"upper": 184.03,
"value": "偏高"
},
{
"floor": 184.03,
"value": "高"
}
],
"value": 180.0
},
"reference": "《中华人民共和国国家标准GB/T 31178-2014》、《中华人民共和国卫生行业标准WS/T 612—2018》、《中华人民共和国卫生行业标准WS/T 428-2013》",
"weight": {
"explain": "反应和衡量一个人健康状况的重要标志之一",
"result": "偏高",
"rule": [
{
"upper": 53.46,
"value": "低"
},
{
"floor": 53.46,
"upper": 59.94,
"value": "偏低"
},
{
"floor": 59.94,
"upper": 77.76,
"value": "标准"
},
{
"floor": 77.76,
"upper": 90.72,
"value": "偏高"
},
{
"floor": 90.72,
"value": "高"
}
],
"value": 80.0
}
},
"characterMap": {
"face": {
"feature": "面色红润。"
},
"tongue": {
"feature": "正常人舌色，舌质淡红润泽。舌苔呈现白色。"
}
},
"constitutionCodes": "74",
"constitutionCurveSort": 74,
"constitutionDescribe": "",
"constitutionNames": "气滞湿热夹瘀",
"diseaseRisks": [
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/5de9c623-cb74-4331-99ee-9dd1f9e3c32c.png",
"diseaseIntro": "精神压力是指个体在面对生活中的困境或挑战时，在心理、生理和社会因素的综合作用下产生的一种紧张和不适感。",
"diseaseName": "精神压力评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等因素分析，您的精神压力较高，需要警惕长期的精神压力易对身心健康产生不良影响。",
"id": 1,
"referenceScore": 50.0,
"riskIndex": 54.0,
"riskLevel": "中风险",
"riskName": "中度风险",
"tip": "保证充足的休息，避免久坐，可以通过深呼吸、肌肉渐进式放松训练等技巧，帮助身体和心理放松，进行适当的运动，根据实际情况选择合适缓解方法，必要时寻求帮助或接受专业心理疏导。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/70946607-21d1-438a-b411-ab7db321a5d0.png",
"diseaseIntro": "心血管功能是指心脏和血管协同维持机体内正常血液循环和供氧的功能。",
"diseaseName": "心血管功能评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等因素分析，您的心血管风险性相对较低。",
"id": 2,
"referenceScore": 50.0,
"riskIndex": 31.4,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "规律作息，保证睡眠，均衡饮食，适当进行有氧运动，均有益于心血管健康。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/af65a490-dd8c-44eb-829d-b6d124a03121.png",
"diseaseIntro": "中风是指大脑的血管发生破裂或者阻塞，导致大脑部分区域的血液供应中断，从而引起神经功能障碍的疾病，是常见的神经系统疾病之一，也是导致成年人死亡和致残的主要原因之一。",
"diseaseName": "中风风险评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等因素分析，您的中风风险相对较低。",
"id": 3,
"referenceScore": 50.0,
"riskIndex": 31.0,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "保持健康的饮食习惯，减少油腻煎炸食物的摄入，戒烟限酒，保持健康的体重，避免熬夜。建议进行适当运动。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/881f6d56-6c44-4b57-a43e-e274547b4012.png",
"diseaseIntro": "骨质疏松是一种以骨量低、骨组织微结构损坏，导致骨脆性增加，易发生骨折为特征的全身性骨病，可发生于任何年龄，但多见于绝经后女性和老年男性。",
"diseaseName": "骨质疏松症风险评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等因素分析，您的骨质疏松风险相对较低。",
"id": 4,
"referenceScore": 50.0,
"riskIndex": 8.4,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "随着年龄增加，骨密度会逐渐降低，建议均衡饮食，补充营养，多摄入牛奶、鸡蛋、鱼虾等食物，进行适当的运动以维护骨骼生长和修复，避免吸烟和饮酒等不良生活习惯。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/a2c97e3c-c65b-4980-99c0-f94c8063c1ea.png",
"diseaseIntro": "肺结节是指影像检查肺部存在直径在30 mm以内的类圆形、局灶性、高密度阴影，目前多从影像学角度定义。中医学认为肺结节是痰瘀等实邪交结于肺部的表现。",
"diseaseName": "肺结节风险评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状及生活习惯分析，您的肺结节风险处于正常范畴。",
"id": 5,
"referenceScore": 50.0,
"riskIndex": 35.7,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "尽量不吸烟，也避免二手烟及烟尘环境，健康饮食，定期锻炼。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/44d75b10-c03f-4bec-8c2e-9f9764d3f0d5.png",
"diseaseIntro": "乳腺结节是乳腺组织形态学的改变，泛指乳房包块，其中包括乳腺增生病、乳腺纤维腺瘤、乳腺囊肿等。中医学认为乳腺结节是气滞痰瘀等病理因素所致。",
"diseaseName": "乳腺结节风险评估",
"explain": "根据临床调查及大数据研究，通过对您的舌象、面象特征及身体症状等分析，您的乳腺结节风险处于正常范畴。",
"id": 6,
"referenceScore": 50.0,
"riskIndex": 20.5,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "规律作息，避免熬夜，进行适量的运动，保持健康的体重，注意纾解压力，避免紧张、焦虑等情绪，定期进行乳房体检和乳腺癌的筛查。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2023/11/7d78e8e8-4631-4200-9e46-9148fb20eb95.png",
"diseaseIntro": "甲状腺结节是指甲状腺内出现一个或多个肿块，随着结节的增大，可出现颈部肿块、喉咙不适、吞咽困难、声音嘶哑等症状。中医学认为其主要病因为气滞、痰浊、血瘀结于颈前。",
"diseaseName": "甲状腺结节风险评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等分析，您的甲状腺结节风险处于正常范畴。",
"id": 7,
"referenceScore": 50.0,
"riskIndex": 32.4,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "注意调畅心情，保持规律作息和充足睡眠，饮食均衡，进行适量的运动，定期体检。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2024/03/817c246b-c0a5-4c0e-ab76-396db1857b93.png",
"diseaseIntro": "脂肪性肝病，又称脂肪肝，是一种肝细胞脂肪过度贮积和脂肪变性为特征的疾病，嗜酒、肥胖等众多因素可导致该病的发生。患者常无症状，少数可见乏力、右上腹轻度不适、肝区隐痛或上腹胀痛。",
"diseaseName": "脂肪肝风险评估",
"explain": "根据临床调查及大数据研究，结合您的舌象、面象特征、身体症状等分析，您的脂肪肝风险处于正常范畴。",
"id": 9,
"referenceScore": 50.0,
"riskIndex": 24.2,
"riskLevel": "低风险",
"riskName": "低风险",
"tip": "保持饮食均衡，多吃水果蔬菜，少吃油腻食物，多饮水，促进身体代谢，生活规律，提倡进行适当运动。"
},
{
"diseaseImg": "https://labelsys-images.oss-cn-hangzhou.aliyuncs.com/tongueFile/interfacesvc/2024/11/60421293-4476-47da-bf45-cd7d7a0a6b32.png",
"diseaseIntro": "关节炎是指由炎症、感染、创伤或其他因素引起的关节炎性病变。可包括骨关节炎、类风湿性关节炎、感染性关节、痛风性关节炎等，主要临床特征是关节疼痛、关节僵硬、关节红肿和功能障碍等。",
"diseaseName": "关节炎、颈椎或腰椎风险评估",
"explain": "根据临床调查及大数据研究，通过对您的舌象、面象特征及身体症状等分析，您的关节炎患病风险较低。",
"id": 11,
"referenceScore": 50.0,
"riskIndex": 19.4,
"riskLevel": "低风险",
"riskName": "轻度风险",
"tip": "规律作息，适量运动，保持健康体重，均衡饮食，注意对关节部位的保护，夏天避免长时间吹空调或风扇。定期体检。"
}
],
"healthIndex": 67.6,
"illProbability": {
"explanation": "气运行不畅，湿热内结，血液瘀滞，易出现痤疮、胸口闷胀刺痛、潮热等情况，夏季风险较高。",
"illProbabilities": [
{
"level": "中",
"name": "立春",
"probability": 35,
"tip": "是呼吸系统疾病和循环系统疾病的易发时期，注意预防外感证候，避免剧烈运动和情志过激，保护心脏"
},
{
"level": "中",
"name": "雨水",
"probability": 35,
"tip": "天气变化无常，高血压、心脏病、哮喘患者须多注意防护"
},
{
"level": "中",
"name": "惊蛰",
"probability": 33,
"tip": "气温回升，防范虫病，温度波动大，心脑血管疾病患者注意防寒保暖，情绪稳定，糖尿病患者注意监测和控制血糖"
},
{
"level": "中",
"name": "春分",
"probability": 30,
"tip": "天气转暖，精神情志病多发，注意调摄情志，疏肝解郁，同时要注意用眼卫生，心脑血管疾病患者加强防护"
},
{
"level": "低",
"name": "清明",
"probability": 29,
"tip": "晴朗，多风，宜养肝护肝，避免空气中花粉、柳絮等引起过敏性疾患。心脑血管病高发，注意防护"
},
{
"level": "高",
"name": "谷雨",
"probability": 38,
"tip": "降水增多，预防湿邪侵袭肌肉关节。过敏体质避免与花粉等过敏原接触。气温上升，避免肝火妄动"
},
{
"level": "低",
"name": "立夏",
"probability": 27,
"tip": "炎暑将临，重视精神的调养，加强对心脏的保养，注意预防甲状腺疾患，避免熬夜、劳累等"
},
{
"level": "中",
"name": "小满",
"probability": 35,
"tip": "冷暖交汇频繁，高温高湿，注意预防皮肤疾患，保护关节肌肉骨骼，重视饮食卫生，避免出现腹痛、腹泻"
},
{
"level": "中",
"name": "芒种",
"probability": 35,
"tip": "高温潮湿，注意防避蚊虫蛇蝎，避免季节传染病发生，如流行性腮腺炎、水痘等。不宜过食生冷，预防寄生虫病"
},
{
"level": "中",
"name": "夏至",
"probability": 37,
"tip": "梅雨季节前后，气温高降水多，易感风热暑湿，注意防潮避暑，保持睡眠充足以养精神"
},
{
"level": "高",
"name": "小暑",
"probability": <span clas