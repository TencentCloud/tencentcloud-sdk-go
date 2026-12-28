// Copyright (c) 2017-2025 Tencent. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v20181119

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type AdvertiseOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type AdvertiseOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *AdvertiseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AdvertiseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AdvertiseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AdvertiseOCRResponseParams struct {
	// 检测到的文本信息，包括文本行内容、置信度、文本行坐标以及文本行旋转纠正后的坐标，具体内容请点击左侧链接。
	TextDetections []*AdvertiseTextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 图片分辨率信息，单位 px
	ImageSize *ImageSize `json:"ImageSize,omitnil,omitempty" name:"ImageSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AdvertiseOCRResponse struct {
	*tchttp.BaseResponse
	Response *AdvertiseOCRResponseParams `json:"Response"`
}

func (r *AdvertiseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AdvertiseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AdvertiseTextDetection struct {
	// 识别出的文本行内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 置信度 0 ~100
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 文本行坐标，以四个顶点坐标表示
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 此字段为扩展字段。
	// GeneralBasicOcr接口返回段落信息Parag，包含ParagNo。
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`
}

type AirTicketInfo struct {
	// 旅客姓名
	PassengerName *string `json:"PassengerName,omitnil,omitempty" name:"PassengerName"`

	// 有效身份证件号码
	ValidIdNumber *string `json:"ValidIdNumber,omitnil,omitempty" name:"ValidIdNumber"`

	// 签注
	Endorsement *string `json:"Endorsement,omitnil,omitempty" name:"Endorsement"`

	// GP单号
	NumberOfGPOrder *string `json:"NumberOfGPOrder,omitnil,omitempty" name:"NumberOfGPOrder"`

	// 发票号码
	ElectronicInvoiceAirTransportReceiptNumber *string `json:"ElectronicInvoiceAirTransportReceiptNumber,omitnil,omitempty" name:"ElectronicInvoiceAirTransportReceiptNumber"`

	// 机票详细信息元组
	DetailInformationOfAirTicketTuple []*DetailInformationOfAirTicketTupleList `json:"DetailInformationOfAirTicketTuple,omitnil,omitempty" name:"DetailInformationOfAirTicketTuple"`

	// 票价
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// 燃油附加费
	FuelSurcharge *string `json:"FuelSurcharge,omitnil,omitempty" name:"FuelSurcharge"`

	// 增值税税率
	VatRate *string `json:"VatRate,omitnil,omitempty" name:"VatRate"`

	// 增值税税额
	VatTaxAmount *string `json:"VatTaxAmount,omitnil,omitempty" name:"VatTaxAmount"`

	// 民航发展基金
	CivilAviationDevelopmentFund *string `json:"CivilAviationDevelopmentFund,omitnil,omitempty" name:"CivilAviationDevelopmentFund"`

	// 其他税费
	OtherTaxes *string `json:"OtherTaxes,omitnil,omitempty" name:"OtherTaxes"`

	// 合计
	TotalAmount *string `json:"TotalAmount,omitnil,omitempty" name:"TotalAmount"`

	// 电子客票号码
	ElectronicTicketNum *string `json:"ElectronicTicketNum,omitnil,omitempty" name:"ElectronicTicketNum"`

	// 验证码
	VerificationCode *string `json:"VerificationCode,omitnil,omitempty" name:"VerificationCode"`

	// 提示信息
	PromptInformation *string `json:"PromptInformation,omitnil,omitempty" name:"PromptInformation"`

	// 保险费
	Insurance *string `json:"Insurance,omitnil,omitempty" name:"Insurance"`

	// 销售网点代号
	AgentCode *string `json:"AgentCode,omitnil,omitempty" name:"AgentCode"`

	// 填开单位
	IssueParty *string `json:"IssueParty,omitnil,omitempty" name:"IssueParty"`

	// 填开时间
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// 开具状态
	IssuingStatus *string `json:"IssuingStatus,omitnil,omitempty" name:"IssuingStatus"`

	// 国内国际标识
	MarkingOfDomesticOrInternational *string `json:"MarkingOfDomesticOrInternational,omitnil,omitempty" name:"MarkingOfDomesticOrInternational"`

	// 购买方名称
	NameOfPurchaser *string `json:"NameOfPurchaser,omitnil,omitempty" name:"NameOfPurchaser"`

	// 销售方名称
	NameOfSeller *string `json:"NameOfSeller,omitnil,omitempty" name:"NameOfSeller"`

	// 统一社会信用代码
	UnifiedSocialCreditCodeOfPurchaser *string `json:"UnifiedSocialCreditCodeOfPurchaser,omitnil,omitempty" name:"UnifiedSocialCreditCodeOfPurchaser"`
}

type AirTransport struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 电子客票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 校验码
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 印刷序号
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 销售单位代号
	AgentCode *string `json:"AgentCode,omitnil,omitempty" name:"AgentCode"`

	// 销售单位代号第一行
	AgentCodeFirst *string `json:"AgentCodeFirst,omitnil,omitempty" name:"AgentCodeFirst"`

	// 销售单位代号第二行
	AgentCodeSecond *string `json:"AgentCodeSecond,omitnil,omitempty" name:"AgentCodeSecond"`

	// 姓名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 身份证号
	UserID *string `json:"UserID,omitnil,omitempty" name:"UserID"`

	// 填开单位
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 票价
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// 合计税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 燃油附加费
	FuelSurcharge *string `json:"FuelSurcharge,omitnil,omitempty" name:"FuelSurcharge"`

	// 民航发展基金
	AirDevelopmentFund *string `json:"AirDevelopmentFund,omitnil,omitempty" name:"AirDevelopmentFund"`

	// 保险费
	Insurance *string `json:"Insurance,omitnil,omitempty" name:"Insurance"`

	// 合计金额（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 国内国际标签
	DomesticInternationalTag *string `json:"DomesticInternationalTag,omitnil,omitempty" name:"DomesticInternationalTag"`

	// 客票生效日期
	DateStart *string `json:"DateStart,omitnil,omitempty" name:"DateStart"`

	// 有效截止日期
	DateEnd *string `json:"DateEnd,omitnil,omitempty" name:"DateEnd"`

	// 签注
	Endorsement *string `json:"Endorsement,omitnil,omitempty" name:"Endorsement"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 条目
	FlightItems []*FlightItem `json:"FlightItems,omitnil,omitempty" name:"FlightItems"`

	// 提示信息
	PromptInformation *string `json:"PromptInformation,omitnil,omitempty" name:"PromptInformation"`

	// 统一社会信用代码/纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 发票号码
	ReceiptNumber *string `json:"ReceiptNumber,omitnil,omitempty" name:"ReceiptNumber"`

	// 开票状态
	InvoiceStatus *string `json:"InvoiceStatus,omitnil,omitempty" name:"InvoiceStatus"`

	// 增值税税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 增值税税额
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`
}

type AnswerElement struct {
	// <p>答案是否正确</p>
	IsCorrect *bool `json:"IsCorrect,omitnil,omitempty" name:"IsCorrect"`

	// <p>【批改 API 专属特性】<br>当ModelType= yuanbao_correction_model，该字段返回空。通过ResultList. AnswerAnalysis返回题目维度答案解析<br>当ModelType= youtu_correction_model，返回答案维度答案解析</p>
	AnswerAnalysis *string `json:"AnswerAnalysis,omitnil,omitempty" name:"AnswerAnalysis"`

	// <p>返回正确答案内容。为提升速度算式批改场景默认不输出正确答案</p>
	RightAnswer *string `json:"RightAnswer,omitnil,omitempty" name:"RightAnswer"`
}

type AnswerInfo struct {
	// 手写答案内容，比如选择题的手写的选项、填空题的手写内容
	HandwriteInfo *string `json:"HandwriteInfo,omitnil,omitempty" name:"HandwriteInfo"`

	// 答案是否正确
	IsCorrect *bool `json:"IsCorrect,omitnil,omitempty" name:"IsCorrect"`

	// 答案分析结果
	AnswerAnalysis *string `json:"AnswerAnalysis,omitnil,omitempty" name:"AnswerAnalysis"`

	// 答案区域的4个角点坐标, 是个长度为8的数组
	// 
	// [0,1,2,3,4,5,6,7]
	// 
	// (0,1) 左上角坐标
	// (2,3) 右上角坐标
	// (4,5) 右下角坐标
	// (6,7) 左下角坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	HandwriteInfoPositions []*int64 `json:"HandwriteInfoPositions,omitnil,omitempty" name:"HandwriteInfoPositions"`

	// 返回正确答案内容
	// 
	// QuestionConfigMap配置了（“TrueAnswer”：1）才生效返回
	RightAnswer *string `json:"RightAnswer,omitnil,omitempty" name:"RightAnswer"`

	// 返回题目的知识点内容
	// 
	// QuestionConfigMap配置了（“KnowledgePoints”：1）才生效返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	KnowledgePoints []*string `json:"KnowledgePoints,omitnil,omitempty" name:"KnowledgePoints"`
}

// Predefined struct for user
type ArithmeticOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 用于选择是否支持横屏拍摄。打开则支持横屏拍摄图片角度判断，角度信息在返回参数的angle中，默认值为true
	SupportHorizontalImage *bool `json:"SupportHorizontalImage,omitnil,omitempty" name:"SupportHorizontalImage"`

	// 是否拒绝非速算图，打开则拒绝非速算图(注：非速算图是指风景人物等明显不是速算图片的图片)，默认值为false
	RejectNonArithmeticPic *bool `json:"RejectNonArithmeticPic,omitnil,omitempty" name:"RejectNonArithmeticPic"`

	// 是否展开耦合算式中的竖式计算，默认值为false
	EnableDispRelatedVertical *bool `json:"EnableDispRelatedVertical,omitnil,omitempty" name:"EnableDispRelatedVertical"`

	// 是否展示竖式算式的中间结果和格式控制字符，默认值为false
	EnableDispMidResult *bool `json:"EnableDispMidResult,omitnil,omitempty" name:"EnableDispMidResult"`

	// 是否开启pdf识别，默认值为true
	EnablePdfRecognize *bool `json:"EnablePdfRecognize,omitnil,omitempty" name:"EnablePdfRecognize"`

	// pdf页码，从0开始，默认为0
	PdfPageIndex *int64 `json:"PdfPageIndex,omitnil,omitempty" name:"PdfPageIndex"`
}

type ArithmeticOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 用于选择是否支持横屏拍摄。打开则支持横屏拍摄图片角度判断，角度信息在返回参数的angle中，默认值为true
	SupportHorizontalImage *bool `json:"SupportHorizontalImage,omitnil,omitempty" name:"SupportHorizontalImage"`

	// 是否拒绝非速算图，打开则拒绝非速算图(注：非速算图是指风景人物等明显不是速算图片的图片)，默认值为false
	RejectNonArithmeticPic *bool `json:"RejectNonArithmeticPic,omitnil,omitempty" name:"RejectNonArithmeticPic"`

	// 是否展开耦合算式中的竖式计算，默认值为false
	EnableDispRelatedVertical *bool `json:"EnableDispRelatedVertical,omitnil,omitempty" name:"EnableDispRelatedVertical"`

	// 是否展示竖式算式的中间结果和格式控制字符，默认值为false
	EnableDispMidResult *bool `json:"EnableDispMidResult,omitnil,omitempty" name:"EnableDispMidResult"`

	// 是否开启pdf识别，默认值为true
	EnablePdfRecognize *bool `json:"EnablePdfRecognize,omitnil,omitempty" name:"EnablePdfRecognize"`

	// pdf页码，从0开始，默认为0
	PdfPageIndex *int64 `json:"PdfPageIndex,omitnil,omitempty" name:"PdfPageIndex"`
}

func (r *ArithmeticOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ArithmeticOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "SupportHorizontalImage")
	delete(f, "RejectNonArithmeticPic")
	delete(f, "EnableDispRelatedVertical")
	delete(f, "EnableDispMidResult")
	delete(f, "EnablePdfRecognize")
	delete(f, "PdfPageIndex")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ArithmeticOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ArithmeticOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TextDetections []*TextArithmetic `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 图片横屏的角度(90度或270度)
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ArithmeticOCRResponse struct {
	*tchttp.BaseResponse
	Response *ArithmeticOCRResponseParams `json:"Response"`
}

func (r *ArithmeticOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ArithmeticOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AuditMaterialAgentRequestParams struct {
	// <p>资料审核Agent类型，不同类型包含不同的输入、输出参数，提供不同的审核能力。</p><p>枚举值：</p><ul><li>StorePicAudit： 商户照片审核</li></ul>
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>商户照片分类是否输出具体场景标签。注：开启后耗时会增加。 支持该入参的资料审核Agent类型：StorePicAudit</p>
	NeedSceneType *bool `json:"NeedSceneType,omitnil,omitempty" name:"NeedSceneType"`

	// <p>商户名称信息，辅助判断具体场景标签。注：仅SceneType配置为true时支持。  支持该出参的资料审核Agent类型：StorePicAudit</p>
	StoreInfoHint *string `json:"StoreInfoHint,omitnil,omitempty" name:"StoreInfoHint"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。<br>PhoneCam：手机相机水印<br>WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

type AuditMaterialAgentRequest struct {
	*tchttp.BaseRequest
	
	// <p>资料审核Agent类型，不同类型包含不同的输入、输出参数，提供不同的审核能力。</p><p>枚举值：</p><ul><li>StorePicAudit： 商户照片审核</li></ul>
	AgentType *string `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>商户照片分类是否输出具体场景标签。注：开启后耗时会增加。 支持该入参的资料审核Agent类型：StorePicAudit</p>
	NeedSceneType *bool `json:"NeedSceneType,omitnil,omitempty" name:"NeedSceneType"`

	// <p>商户名称信息，辅助判断具体场景标签。注：仅SceneType配置为true时支持。  支持该出参的资料审核Agent类型：StorePicAudit</p>
	StoreInfoHint *string `json:"StoreInfoHint,omitnil,omitempty" name:"StoreInfoHint"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。<br>PhoneCam：手机相机水印<br>WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

func (r *AuditMaterialAgentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AuditMaterialAgentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AgentType")
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "NeedSceneType")
	delete(f, "StoreInfoHint")
	delete(f, "IgnoreWatermarkCategories")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AuditMaterialAgentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AuditMaterialAgentResponseParams struct {
	// <p>商户照片类型  支持该出参的资料审核Agent类型：StorePicAudit</p>
	StoreLabel []*string `json:"StoreLabel,omitnil,omitempty" name:"StoreLabel"`

	// <p>商户照片分类具体场景标签，输出3个最匹配的场景， 注：仅SceneType配置为true时支持。  支持该出参的资料审核Agent类型：StorePicAudit</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>商户门头名称  支持该出参的资料审核Agent类型：StorePicAudit</p>
	StoreInfo []*StoreInfo `json:"StoreInfo,omitnil,omitempty" name:"StoreInfo"`

	// <p>图片旋转角度（角度制），文本的水平方向为0°，顺时针为正，逆时针为负  支持该出参的资料审核Agent类型：StorePicAudit</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>区域篡改提示</p>
	Tamper *SceneWarnInfo `json:"Tamper,omitnil,omitempty" name:"Tamper"`

	// <p>AIGC合成提示</p>
	Synthesis *SceneWarnInfo `json:"Synthesis,omitnil,omitempty" name:"Synthesis"`

	// <p>屏幕翻拍提示</p>
	RemakeScreen *SceneWarnInfo `json:"RemakeScreen,omitnil,omitempty" name:"RemakeScreen"`

	// <p>截图提示</p>
	Screenshot *SceneWarnInfo `json:"Screenshot,omitnil,omitempty" name:"Screenshot"`

	// <p>文字水印提示</p>
	TextWatermark *SceneWarnInfo `json:"TextWatermark,omitnil,omitempty" name:"TextWatermark"`

	// <p>水印内容，当未检测到文字水印时不返回，返回多组水印时以 | 分隔。</p>
	WatermarkContent *string `json:"WatermarkContent,omitnil,omitempty" name:"WatermarkContent"`

	// <p>模板图片提示</p>
	Template *SceneWarnInfo `json:"Template,omitnil,omitempty" name:"Template"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AuditMaterialAgentResponse struct {
	*tchttp.BaseResponse
	Response *AuditMaterialAgentResponseParams `json:"Response"`
}

func (r *AuditMaterialAgentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AuditMaterialAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCardOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否返回预处理（精确剪裁对齐）后的银行卡图片数据，默认false。
	RetBorderCutImage *bool `json:"RetBorderCutImage,omitnil,omitempty" name:"RetBorderCutImage"`

	// 是否返回卡号的切图图片数据，默认false。
	RetCardNoImage *bool `json:"RetCardNoImage,omitnil,omitempty" name:"RetCardNoImage"`

	// 复印件检测开关，如果输入的图片是银行卡复印件图片则返回告警，默认false。
	EnableCopyCheck *bool `json:"EnableCopyCheck,omitnil,omitempty" name:"EnableCopyCheck"`

	// 翻拍检测开关，如果输入的图片是银行卡翻拍图片则返回告警，默认false。
	EnableReshootCheck *bool `json:"EnableReshootCheck,omitnil,omitempty" name:"EnableReshootCheck"`

	// 边框遮挡检测开关，如果输入的图片是银行卡边框被遮挡则返回告警，默认false。
	EnableBorderCheck *bool `json:"EnableBorderCheck,omitnil,omitempty" name:"EnableBorderCheck"`

	// 是否返回图片质量分数（图片质量分数是评价一个图片的模糊程度的标准），默认false。
	EnableQualityValue *bool `json:"EnableQualityValue,omitnil,omitempty" name:"EnableQualityValue"`
}

type BankCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否返回预处理（精确剪裁对齐）后的银行卡图片数据，默认false。
	RetBorderCutImage *bool `json:"RetBorderCutImage,omitnil,omitempty" name:"RetBorderCutImage"`

	// 是否返回卡号的切图图片数据，默认false。
	RetCardNoImage *bool `json:"RetCardNoImage,omitnil,omitempty" name:"RetCardNoImage"`

	// 复印件检测开关，如果输入的图片是银行卡复印件图片则返回告警，默认false。
	EnableCopyCheck *bool `json:"EnableCopyCheck,omitnil,omitempty" name:"EnableCopyCheck"`

	// 翻拍检测开关，如果输入的图片是银行卡翻拍图片则返回告警，默认false。
	EnableReshootCheck *bool `json:"EnableReshootCheck,omitnil,omitempty" name:"EnableReshootCheck"`

	// 边框遮挡检测开关，如果输入的图片是银行卡边框被遮挡则返回告警，默认false。
	EnableBorderCheck *bool `json:"EnableBorderCheck,omitnil,omitempty" name:"EnableBorderCheck"`

	// 是否返回图片质量分数（图片质量分数是评价一个图片的模糊程度的标准），默认false。
	EnableQualityValue *bool `json:"EnableQualityValue,omitnil,omitempty" name:"EnableQualityValue"`
}

func (r *BankCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "RetBorderCutImage")
	delete(f, "RetCardNoImage")
	delete(f, "EnableCopyCheck")
	delete(f, "EnableReshootCheck")
	delete(f, "EnableBorderCheck")
	delete(f, "EnableQualityValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BankCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCardOCRResponseParams struct {
	// 卡号
	CardNo *string `json:"CardNo,omitnil,omitempty" name:"CardNo"`

	// 银行信息
	BankInfo *string `json:"BankInfo,omitnil,omitempty" name:"BankInfo"`

	// 有效期，格式如：07/2023
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// 卡类型
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// 卡名字
	CardName *string `json:"CardName,omitnil,omitempty" name:"CardName"`

	// 切片图片数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	BorderCutImage *string `json:"BorderCutImage,omitnil,omitempty" name:"BorderCutImage"`

	// 卡号图片数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	CardNoImage *string `json:"CardNoImage,omitnil,omitempty" name:"CardNoImage"`

	// WarningCode 告警码列表和释义：
	// -9110:银行卡日期无效; 
	// -9111:银行卡边框不完整; 
	// -9112:银行卡图片反光;
	// -9113:银行卡复印件;
	// -9114:银行卡翻拍件
	// （告警码可以同时存在多个）
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarningCode []*int64 `json:"WarningCode,omitnil,omitempty" name:"WarningCode"`

	// 图片质量分数，请求EnableQualityValue时返回（取值范围：0-100，分数越低越模糊，建议阈值≥50）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	QualityValue *int64 `json:"QualityValue,omitnil,omitempty" name:"QualityValue"`

	// 卡类别， 如： 标准实体银行卡、电子银行卡信息截图
	CardCategory *string `json:"CardCategory,omitnil,omitempty" name:"CardCategory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BankCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *BankCardOCRResponseParams `json:"Response"`
}

func (r *BankCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BankSlip struct {
	// 银行回单信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	BankSlipInfos []*BankSlipInfo `json:"BankSlipInfos,omitnil,omitempty" name:"BankSlipInfos"`

	// 银行回单信息常用字段
	CommonBankSlipInfos []*BankSlipInfo `json:"CommonBankSlipInfos,omitnil,omitempty" name:"CommonBankSlipInfos"`
}

type BankSlipInfo struct {
	// 识别出的字段名称(关键字)，支持以下字段：
	// 付款开户行、收款开户行、付款账号、收款账号、回单类型、回单编号、币种、流水号、凭证号码、交易机构、交易金额、手续费、日期等字段信息。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段Name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 文本行在旋转纠正之后的图像中的像素坐标。
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`
}

// Predefined struct for user
type BankSlipOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type BankSlipOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *BankSlipOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankSlipOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BankSlipOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankSlipOCRResponseParams struct {
	// 银行回单识别结果，具体内容请点击左侧链接。
	BankSlipInfos []*BankSlipInfo `json:"BankSlipInfos,omitnil,omitempty" name:"BankSlipInfos"`

	// 图片旋转角度（角度制），文本的水平方向为0°，顺时针为正，逆时针为负。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BankSlipOCRResponse struct {
	*tchttp.BaseResponse
	Response *BankSlipOCRResponseParams `json:"Response"`
}

func (r *BankSlipOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankSlipOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BizLicenseOCRRequestParams struct {
	// <p>图片的 Base64 值。<br>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。<br>支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。<br>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。<br>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。<br>支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。<br>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。<br>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回告警码，默认为false</p>
	EnableCopyWarn *bool `json:"EnableCopyWarn,omitnil,omitempty" name:"EnableCopyWarn"`

	// <p>是否返回自动拼接的有效期，默认为true</p>
	EnablePeriodComplete *bool `json:"EnablePeriodComplete,omitnil,omitempty" name:"EnablePeriodComplete"`

	// <p>是否支持营业类证件识别（包括营业执照和非营业执照的其他证件），默认为false</p>
	EnableBusinessCertificate *bool `json:"EnableBusinessCertificate,omitnil,omitempty" name:"EnableBusinessCertificate"`
}

type BizLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。<br>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。<br>支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。<br>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。<br>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。<br>支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。<br>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。<br>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回告警码，默认为false</p>
	EnableCopyWarn *bool `json:"EnableCopyWarn,omitnil,omitempty" name:"EnableCopyWarn"`

	// <p>是否返回自动拼接的有效期，默认为true</p>
	EnablePeriodComplete *bool `json:"EnablePeriodComplete,omitnil,omitempty" name:"EnablePeriodComplete"`

	// <p>是否支持营业类证件识别（包括营业执照和非营业执照的其他证件），默认为false</p>
	EnableBusinessCertificate *bool `json:"EnableBusinessCertificate,omitnil,omitempty" name:"EnableBusinessCertificate"`
}

func (r *BizLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BizLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "EnableCopyWarn")
	delete(f, "EnablePeriodComplete")
	delete(f, "EnableBusinessCertificate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BizLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BizLicenseOCRResponseParams struct {
	// <p>统一社会信用代码（三合一之前为注册号）</p>
	RegNum *string `json:"RegNum,omitnil,omitempty" name:"RegNum"`

	// <p>公司名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>注册资本</p>
	Capital *string `json:"Capital,omitnil,omitempty" name:"Capital"`

	// <p>法定代表人</p>
	Person *string `json:"Person,omitnil,omitempty" name:"Person"`

	// <p>地址</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>经营范围</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>主体类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>营业期限</p>
	Period *string `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>组成形式</p>
	ComposingForm *string `json:"ComposingForm,omitnil,omitempty" name:"ComposingForm"`

	// <p>成立日期</p>
	SetDate *string `json:"SetDate,omitnil,omitempty" name:"SetDate"`

	// <p>Code 告警码列表和释义：<br>-9102 黑白复印件告警<br>-9104 翻拍件告警<br>-9108 经营范围识别异常告警（由于文字过小、模糊、反光、遮挡或明显倾斜等情况导致未能正常识别）</p>
	RecognizeWarnCode []*int64 `json:"RecognizeWarnCode,omitnil,omitempty" name:"RecognizeWarnCode"`

	// <p>告警码说明：<br>WARN_COPY_CARD 黑白复印件告警<br>WARN_RESHOOT_CARD翻拍件告警<br>WARN_EARLY_STOP 经营范围识别异常告警</p>
	RecognizeWarnMsg []*string `json:"RecognizeWarnMsg,omitnil,omitempty" name:"RecognizeWarnMsg"`

	// <p>是否为副本。1为是，-1为不是。</p>
	IsDuplication *int64 `json:"IsDuplication,omitnil,omitempty" name:"IsDuplication"`

	// <p>登记日期</p>
	RegistrationDate *string `json:"RegistrationDate,omitnil,omitempty" name:"RegistrationDate"`

	// <p>图片旋转角度(角度制)，文本的水平方向为0度；顺时针为正，角度范围是0-360度</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>是否有国徽。false为没有，true为有。</p>
	NationalEmblem *bool `json:"NationalEmblem,omitnil,omitempty" name:"NationalEmblem"`

	// <p>是否有二维码。false为没有，true为有。</p>
	QRCode *bool `json:"QRCode,omitnil,omitempty" name:"QRCode"`

	// <p>是否有印章。false为没有，true为有。</p>
	Seal *bool `json:"Seal,omitnil,omitempty" name:"Seal"`

	// <p>标题</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>编号</p>
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// <p>登记机关</p>
	RegistrationAuthority *string `json:"RegistrationAuthority,omitnil,omitempty" name:"RegistrationAuthority"`

	// <p>是否是电子营业执照。false为没有，true为有。</p>
	Electronic *bool `json:"Electronic,omitnil,omitempty" name:"Electronic"`

	// <p>非营业执照的营业类证件识别结果，将以结构化形式呈现。</p>
	BusinessCertificate []*BusinessCertificateInfo `json:"BusinessCertificate,omitnil,omitempty" name:"BusinessCertificate"`

	// <p>重要提示字段</p>
	Important *string `json:"Important,omitnil,omitempty" name:"Important"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BizLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *BizLicenseOCRResponseParams `json:"Response"`
}

func (r *BizLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BizLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BusInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 乘车时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 乘车日期
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// 出发车站
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// 到达车站
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// 票价
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 姓名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 身份证号
	UserID *string `json:"UserID,omitnil,omitempty" name:"UserID"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 乘车地点
	PlaceGetOn *string `json:"PlaceGetOn,omitnil,omitempty" name:"PlaceGetOn"`

	// 检票口
	GateNumber *string `json:"GateNumber,omitnil,omitempty" name:"GateNumber"`

	// 客票类型
	TicketType *string `json:"TicketType,omitnil,omitempty" name:"TicketType"`

	// 车型
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 座位号
	SeatNumber *string `json:"SeatNumber,omitnil,omitempty" name:"SeatNumber"`

	// 车次
	TrainNumber *string `json:"TrainNumber,omitnil,omitempty" name:"TrainNumber"`
}

type BusinessCardInfo struct {
	// 识别出的字段名称（关键字，可能重复，比如多个手机），能识别的字段名为：
	// 姓名、英文姓名、英文地址、公司、英文公司、职位、英文职位、部门、英文部门、手机、电话、传真、社交账号、QQ、MSN、微信、微博、邮箱、邮编、网址、公司账号、其他。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 文本行在旋转纠正之后的图像中的像素坐标，表示为（左上角x, 左上角y，宽width，高height）
	ItemCoord *ItemCoord `json:"ItemCoord,omitnil,omitempty" name:"ItemCoord"`
}

// Predefined struct for user
type BusinessCardOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 可选字段，根据需要选择是否请求对应字段。
	// 目前支持的字段为：
	// RetImageType-“PROPROCESS” 图像预处理，string 类型。
	// 图像预处理功能为，检测图片倾斜的角度，将原本倾斜的图片围绕中心点转正，最终输出一张正的名片抠图。
	// 
	// SDK 设置方式参考：
	// Config = Json.stringify({"RetImageType":"PROPROCESS"})
	// API 3.0 Explorer 设置方式参考：
	// Config = {"RetImageType":"PROPROCESS"}
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`
}

type BusinessCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 可选字段，根据需要选择是否请求对应字段。
	// 目前支持的字段为：
	// RetImageType-“PROPROCESS” 图像预处理，string 类型。
	// 图像预处理功能为，检测图片倾斜的角度，将原本倾斜的图片围绕中心点转正，最终输出一张正的名片抠图。
	// 
	// SDK 设置方式参考：
	// Config = Json.stringify({"RetImageType":"PROPROCESS"})
	// API 3.0 Explorer 设置方式参考：
	// Config = {"RetImageType":"PROPROCESS"}
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`
}

func (r *BusinessCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BusinessCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Config")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BusinessCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BusinessCardOCRResponseParams struct {
	// 名片识别结果，具体内容请点击左侧链接。
	BusinessCardInfos []*BusinessCardInfo `json:"BusinessCardInfos,omitnil,omitempty" name:"BusinessCardInfos"`

	// 返回图像预处理后的图片，图像预处理未开启时返回内容为空。
	RetImageBase64 *string `json:"RetImageBase64,omitnil,omitempty" name:"RetImageBase64"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BusinessCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *BusinessCardOCRResponseParams `json:"Response"`
}

func (r *BusinessCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BusinessCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BusinessCertificateInfo struct {
	// 识别出的名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 坐标
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`
}

type CandWord struct {
	// 候选字符集的单词信息（包括单词Character和单词置信度confidence）
	CandWords []*Words `json:"CandWords,omitnil,omitempty" name:"CandWords"`
}

type CarInvoiceInfo struct {
	// 识别出的字段名称(关键字)，支持以下字段：
	// 发票代码、 机打代码、 发票号码、 发动机号码、 合格证号、 机打号码、 价税合计(小写)、 销货单位名称、 身份证号码/组织机构代码、 购买方名称、 销售方纳税人识别号、 购买方纳税人识别号、主管税务机关、 主管税务机关代码、 开票日期、 不含税价(小写)、 吨位、增值税税率或征收率、 车辆识别代号/车架号码、 增值税税额、 厂牌型号、 省、 市、 发票消费类型、 销售方电话、 销售方账号、 产地、 进口证明书号、 车辆类型、 机器编号、备注、开票人、限乘人数、商检单号、销售方地址、销售方开户银行、价税合计、发票类型。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 字段在旋转纠正之后的图像中的像素坐标。
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`

	// 字段在原图中的四点坐标。
	// 注意：此字段可能返回 null，表示取不到有效值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Polygon *Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`
}

// Predefined struct for user
type CarInvoiceOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type CarInvoiceOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *CarInvoiceOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CarInvoiceOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CarInvoiceOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CarInvoiceOCRResponseParams struct {
	// 购车发票识别结果，具体内容请点击左侧链接。
	CarInvoiceInfos []*CarInvoiceInfo `json:"CarInvoiceInfos,omitnil,omitempty" name:"CarInvoiceInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CarInvoiceOCRResponse struct {
	*tchttp.BaseResponse
	Response *CarInvoiceOCRResponseParams `json:"Response"`
}

func (r *CarInvoiceOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CarInvoiceOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CardWarnInfo struct {
	// <p>证件边缘是否完整<br>0：正常<br>1：边缘不完整</p>
	BorderCheck *int64 `json:"BorderCheck,omitnil,omitempty" name:"BorderCheck"`

	// <p>证件是否被遮挡<br>0：正常<br>1：有遮挡</p>
	OcclusionCheck *int64 `json:"OcclusionCheck,omitnil,omitempty" name:"OcclusionCheck"`

	// <p>是否复印<br>0:正常<br>1:复印件</p>
	CopyCheck *int64 `json:"CopyCheck,omitnil,omitempty" name:"CopyCheck"`

	// <p>是否屏幕翻拍<br>0:正常<br>1:翻拍</p>
	ReshootCheck *int64 `json:"ReshootCheck,omitnil,omitempty" name:"ReshootCheck"`

	// <p>证件是否有PS<br>0：正常<br>1：有PS</p>
	PSCheck *int64 `json:"PSCheck,omitnil,omitempty" name:"PSCheck"`

	// <p>是否模糊：<br>0:正常<br>1:模糊</p>
	BlurCheck *int64 `json:"BlurCheck,omitnil,omitempty" name:"BlurCheck"`

	// <p>模糊分数， 范围：0.0-1.0，分数越高越模糊，建议阈值为0.5</p>
	BlurScore *float64 `json:"BlurScore,omitnil,omitempty" name:"BlurScore"`

	// <p>是否电子身份证<br>0：否<br>1：是电子身份证</p>
	ElectronCheck *int64 `json:"ElectronCheck,omitnil,omitempty" name:"ElectronCheck"`

	// <p>是否存在反光</p><p>枚举值：</p><ul><li>0： 正常</li><li>1： 反光</li></ul><p>默认值：0</p>
	ReflectCheck *int64 `json:"ReflectCheck,omitnil,omitempty" name:"ReflectCheck"`
}

type CellContent struct {
	// 段落编号
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParagNo *int64 `json:"ParagNo,omitnil,omitempty" name:"ParagNo"`

	// 字体大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	WordSize *int64 `json:"WordSize,omitnil,omitempty" name:"WordSize"`
}

// Predefined struct for user
type ChatMultimodalOCRRequestParams struct {
	// <p>模型名称，当前仅支持 youtu-vl-ocr。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>对话消息数组。至少包含一条 Role=user 的消息，且 user 消息中必须包含一张图片（通过 Contents 中 Type=image_url 的元素传入）。</p>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>是否以流式 SSE 返回。</p><p>- false（默认）：同步返回 JSON；</p><p>- true：返回 text/event-stream 流，服务端每 15 秒发送一次心跳帧，核心计算完成后一次性下发结果帧与终止帧。</p><p>当 OCR 整链路耗时可能超过云网关同步超时（30 秒）时建议开启。</p>
	Stream *bool `json:"Stream,omitnil,omitempty" name:"Stream"`

	// <p>采样温度，可选，默认 0。</p>
	Temperature *float64 `json:"Temperature,omitnil,omitempty" name:"Temperature"`

	// <p>最大输出 Token 数，可选，默认 4096。</p>
	MaxTokens *int64 `json:"MaxTokens,omitnil,omitempty" name:"MaxTokens"`
}

type ChatMultimodalOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>模型名称，当前仅支持 youtu-vl-ocr。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>对话消息数组。至少包含一条 Role=user 的消息，且 user 消息中必须包含一张图片（通过 Contents 中 Type=image_url 的元素传入）。</p>
	Messages []*Message `json:"Messages,omitnil,omitempty" name:"Messages"`

	// <p>是否以流式 SSE 返回。</p><p>- false（默认）：同步返回 JSON；</p><p>- true：返回 text/event-stream 流，服务端每 15 秒发送一次心跳帧，核心计算完成后一次性下发结果帧与终止帧。</p><p>当 OCR 整链路耗时可能超过云网关同步超时（30 秒）时建议开启。</p>
	Stream *bool `json:"Stream,omitnil,omitempty" name:"Stream"`

	// <p>采样温度，可选，默认 0。</p>
	Temperature *float64 `json:"Temperature,omitnil,omitempty" name:"Temperature"`

	// <p>最大输出 Token 数，可选，默认 4096。</p>
	MaxTokens *int64 `json:"MaxTokens,omitnil,omitempty" name:"MaxTokens"`
}

func (r *ChatMultimodalOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatMultimodalOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Messages")
	delete(f, "Stream")
	delete(f, "Temperature")
	delete(f, "MaxTokens")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ChatMultimodalOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ChatMultimodalOCRResponseParams struct {
	// <p>响应生成时间，Unix 秒级时间戳。</p>
	Created *int64 `json:"Created,omitnil,omitempty" name:"Created"`

	// <p>响应 ID，与 RequestId 一致。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>实际使用的模型名称。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>推理结果列表。当前固定返回 1 条。</p>
	Choices []*Choice `json:"Choices,omitnil,omitempty" name:"Choices"`

	// <p>Token 使用统计，用于计费对账。</p>
	Usage *Usage `json:"Usage,omitnil,omitempty" name:"Usage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。本接口为流式响应接口，当请求成功时，RequestId 会被放在 HTTP 响应的 Header "X-TC-RequestId" 中。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ChatMultimodalOCRResponse struct {
	tchttp.BaseSSEResponse `json:"-"`
	Response *ChatMultimodalOCRResponseParams `json:"Response"`
}

func (r *ChatMultimodalOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChatMultimodalOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Choice struct {
	// <p>结果序号，从 0 开始。</p>
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>结束原因，正常完成时为 stop。</p>
	FinishReason *string `json:"FinishReason,omitnil,omitempty" name:"FinishReason"`

	// <p>完整结果消息，同步模式返回。Content 字段为 OCRContent 的 JSON 字符串，客户端需要再做一次 JSON 反序列化。</p>
	Message *ChoiceMessage `json:"Message,omitnil,omitempty" name:"Message"`
}

type ChoiceMessage struct {
	// <p>固定为 assistant。</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>OCRContent 的 JSON 字符串。顶层字段 type 为 general / structured / parsing / deepthink 之一，对应填充 lines / fields / document / answer 字段。详见响应参数示例。</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type ClassifyDetectInfo struct {
	// 分类名称，包括：身份证、护照、名片、银行卡、行驶证、驾驶证、港澳台通行证、户口本、港澳台来往内地通行证、港澳台居住证、不动产证、营业执照
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分类类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 位置坐标
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`
}

// Predefined struct for user
type ClassifyDetectOCRRequestParams struct {
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>可以指定要识别的票证类型,指定后不出现在此列表的票证将不返回类型。不指定时默认返回所有支持类别票证的识别信息。</p><p>以下是当前支持的类型：<br>IDCardFront: 身份证正面识别<br>IDCardBack: 身份证背面识别<br>Passport: 护照<br>BusinessCard: 名片识别<br>BankCard: 银行卡识别<br>VehicleLicenseFront: 行驶证主页识别<br>VehicleLicenseBack: 行驶证副页识别<br>DriverLicenseFront: 驾驶证主页识别<br>DriverLicenseBack: 驾驶证副页识别<br>PermitFront: 港澳台通行证正面<br>ResidenceBooklet: 户口本资料页<br>MainlandPermitFront: 港澳台来往内地通行证正面<br>HmtResidentPermitFront: 港澳台居住证正面<br>HmtResidentPermitBack: 港澳台居住证背面<br>EstateCert: 不动产证<br>BizLicense: 营业执照<br>ForeignPermanentResidentFront: 外国人永居证正面识别<br>ForeignPermanentResidentBack: 外国人永居证背面识别<br>RoadTransportQualificationCert: 道路运输从业资格证识别<br>RoadTransportPermit: 道路运输证识别<br>BirthCert 出生证明<br>MarriageCert 结婚证</p>
	DiscernType []*string `json:"DiscernType,omitnil,omitempty" name:"DiscernType"`
}

type ClassifyDetectOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>可以指定要识别的票证类型,指定后不出现在此列表的票证将不返回类型。不指定时默认返回所有支持类别票证的识别信息。</p><p>以下是当前支持的类型：<br>IDCardFront: 身份证正面识别<br>IDCardBack: 身份证背面识别<br>Passport: 护照<br>BusinessCard: 名片识别<br>BankCard: 银行卡识别<br>VehicleLicenseFront: 行驶证主页识别<br>VehicleLicenseBack: 行驶证副页识别<br>DriverLicenseFront: 驾驶证主页识别<br>DriverLicenseBack: 驾驶证副页识别<br>PermitFront: 港澳台通行证正面<br>ResidenceBooklet: 户口本资料页<br>MainlandPermitFront: 港澳台来往内地通行证正面<br>HmtResidentPermitFront: 港澳台居住证正面<br>HmtResidentPermitBack: 港澳台居住证背面<br>EstateCert: 不动产证<br>BizLicense: 营业执照<br>ForeignPermanentResidentFront: 外国人永居证正面识别<br>ForeignPermanentResidentBack: 外国人永居证背面识别<br>RoadTransportQualificationCert: 道路运输从业资格证识别<br>RoadTransportPermit: 道路运输证识别<br>BirthCert 出生证明<br>MarriageCert 结婚证</p>
	DiscernType []*string `json:"DiscernType,omitnil,omitempty" name:"DiscernType"`
}

func (r *ClassifyDetectOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ClassifyDetectOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "DiscernType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ClassifyDetectOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ClassifyDetectOCRResponseParams struct {
	// <p>智能卡证分类结果。当图片类型不支持分类识别或者识别出的类型不在请求参数DiscernType指定的范围内时，返回结果中的Type字段将为空字符串，Name字段将返回&quot;其它&quot;</p>
	ClassifyDetectInfos []*ClassifyDetectInfo `json:"ClassifyDetectInfos,omitnil,omitempty" name:"ClassifyDetectInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ClassifyDetectOCRResponse struct {
	*tchttp.BaseResponse
	Response *ClassifyDetectOCRResponseParams `json:"Response"`
}

func (r *ClassifyDetectOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ClassifyDetectOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ClassifyStoreNameRequestParams struct {
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否输出具体场景标签。注：开启后耗时会增加。</p>
	SceneType *bool `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>输入商户名称，辅助判断具体场景标签。注：仅SceneType配置为true时支持。</p>
	StoreInfo *string `json:"StoreInfo,omitnil,omitempty" name:"StoreInfo"`
}

type ClassifyStoreNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否输出具体场景标签。注：开启后耗时会增加。</p>
	SceneType *bool `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>输入商户名称，辅助判断具体场景标签。注：仅SceneType配置为true时支持。</p>
	StoreInfo *string `json:"StoreInfo,omitnil,omitempty" name:"StoreInfo"`
}

func (r *ClassifyStoreNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ClassifyStoreNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "SceneType")
	delete(f, "StoreInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ClassifyStoreNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ClassifyStoreNameResponseParams struct {
	// <p>门头照标签</p>
	StoreLabel []*string `json:"StoreLabel,omitnil,omitempty" name:"StoreLabel"`

	// <p>具体场景标签，输出3个最匹配的场景， 注：仅SceneType配置为true时支持。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ClassifyStoreNameResponse struct {
	*tchttp.BaseResponse
	Response *ClassifyStoreNameResponseParams `json:"Response"`
}

func (r *ClassifyStoreNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ClassifyStoreNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ConfigAdvanced struct {
	// 模版的单个属性配置
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`
}

type ContentInfo struct {
	// 字段内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 结果置信度
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 字段是否不完整（value内容）
	// 0 字段正常
	// 1 字段不完整
	IsInComplete *int64 `json:"IsInComplete,omitnil,omitempty" name:"IsInComplete"`

	// 字段反光（value内容）
	// 0 字段正常
	// 1 字段有反光
	IsReflect *int64 `json:"IsReflect,omitnil,omitempty" name:"IsReflect"`

	// 字段是否不完整（key内容）
	// 0 字段正常
	// 1 字段不完整
	IsKeyInComplete *int64 `json:"IsKeyInComplete,omitnil,omitempty" name:"IsKeyInComplete"`

	// 字段反光（key内容）
	// 0 字段正常
	// 1 字段有反光
	IsKeyReflect *int64 `json:"IsKeyReflect,omitnil,omitempty" name:"IsKeyReflect"`
}

type Coord struct {
	// <p>横坐标。</p>
	X *int64 `json:"X,omitnil,omitempty" name:"X"`

	// <p>纵坐标。</p>
	Y *int64 `json:"Y,omitnil,omitempty" name:"Y"`
}

type CoordList struct {
	// <p>左上角坐标。</p>
	TopLeft *Coord `json:"TopLeft,omitnil,omitempty" name:"TopLeft"`

	// <p>右上角坐标。</p>
	TopRight *Coord `json:"TopRight,omitnil,omitempty" name:"TopRight"`

	// <p>左下角坐标。</p>
	BottomLeft *Coord `json:"BottomLeft,omitnil,omitempty" name:"BottomLeft"`

	// <p>右下角坐标。</p>
	BottomRight *Coord `json:"BottomRight,omitnil,omitempty" name:"BottomRight"`
}

// Predefined struct for user
type CropEnhanceImageOCRRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>0表示关闭切边<br>1表示开启切边，默认为1</p>
	Crop *int64 `json:"Crop,omitnil,omitempty" name:"Crop"`

	// <p>0表示关闭弯曲矫正<br>1表示开启弯曲矫正，默认为1</p>
	Deskew *int64 `json:"Deskew,omitnil,omitempty" name:"Deskew"`

	// <p>0表示返回处理后的图和坐标，默认为0<br>1表示只返回坐标，不返回图片</p>
	OnlyPosition *int64 `json:"OnlyPosition,omitnil,omitempty" name:"OnlyPosition"`

	// <p>默认-1</p><ul><li>-1 不处理增强</li><li>1 增亮</li><li>2 增强并锐化</li><li>3 黑白</li><li>4 灰度</li><li>5 去阴影增强</li><li>6 点阵图</li></ul>
	EnhanceType *int64 `json:"EnhanceType,omitnil,omitempty" name:"EnhanceType"`

	// <p>0表示不矫正图像方向，默认为0  1表示矫正图像方向</p>
	AdjustOrientation *int64 `json:"AdjustOrientation,omitnil,omitempty" name:"AdjustOrientation"`
}

type CropEnhanceImageOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>0表示关闭切边<br>1表示开启切边，默认为1</p>
	Crop *int64 `json:"Crop,omitnil,omitempty" name:"Crop"`

	// <p>0表示关闭弯曲矫正<br>1表示开启弯曲矫正，默认为1</p>
	Deskew *int64 `json:"Deskew,omitnil,omitempty" name:"Deskew"`

	// <p>0表示返回处理后的图和坐标，默认为0<br>1表示只返回坐标，不返回图片</p>
	OnlyPosition *int64 `json:"OnlyPosition,omitnil,omitempty" name:"OnlyPosition"`

	// <p>默认-1</p><ul><li>-1 不处理增强</li><li>1 增亮</li><li>2 增强并锐化</li><li>3 黑白</li><li>4 灰度</li><li>5 去阴影增强</li><li>6 点阵图</li></ul>
	EnhanceType *int64 `json:"EnhanceType,omitnil,omitempty" name:"EnhanceType"`

	// <p>0表示不矫正图像方向，默认为0  1表示矫正图像方向</p>
	AdjustOrientation *int64 `json:"AdjustOrientation,omitnil,omitempty" name:"AdjustOrientation"`
}

func (r *CropEnhanceImageOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CropEnhanceImageOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "PdfPageNumber")
	delete(f, "Crop")
	delete(f, "Deskew")
	delete(f, "OnlyPosition")
	delete(f, "EnhanceType")
	delete(f, "AdjustOrientation")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CropEnhanceImageOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CropEnhanceImageOCRResponseParams struct {
	// <p>处理后图的宽</p>
	CroppedWidth *int64 `json:"CroppedWidth,omitnil,omitempty" name:"CroppedWidth"`

	// <p>处理后图的高</p>
	CroppedHeight *int64 `json:"CroppedHeight,omitnil,omitempty" name:"CroppedHeight"`

	// <p>图像处理后的jpg图片，base64格式</p><p><strong><p><code>该字段后续不返回内容，请使用CroppedImageUrl</code></p></strong></p>
	CroppedImage *string `json:"CroppedImage,omitnil,omitempty" name:"CroppedImage"`

	// <p>图像处理后的jpg图片</p><p>参数格式：url格式</p>
	CroppedImageUrl *string `json:"CroppedImageUrl,omitnil,omitempty" name:"CroppedImageUrl"`

	// <p>切图区域的4个角点坐标, 是个长度为8的数组<br>[0,1,2,3,4,5,6,7]</p><p>(0,1) 左上角坐标<br>(2,3) 右上角坐标<br>(4,5) 右下角坐标<br>(6,7) 左下角坐标</p>
	Position []*int64 `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>图像角度，AdjustOrientation =1时生效, 返回值如下  -1: 失败  0、90、180、270</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Angle *int64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CropEnhanceImageOCRResponse struct {
	*tchttp.BaseResponse
	Response *CropEnhanceImageOCRResponseParams `json:"Response"`
}

func (r *CropEnhanceImageOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CropEnhanceImageOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomsDeclaration struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`
}

type CustomsPaymentReceipt struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)，支持以下字段： 税号 、纳税人识别号 、纳税人名称 、金额合计大写 、金额合计小写 、填发日期 、税务机关 、填票人。 示例值：纳税人识别号
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`

	// 海关缴款书常用字段
	CommonContent []*OtherInvoiceItem `json:"CommonContent,omitnil,omitempty" name:"CommonContent"`
}

// Predefined struct for user
type DescribeExtractDocAgentJobRequestParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

type DescribeExtractDocAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

func (r *DescribeExtractDocAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExtractDocAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "JobId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeExtractDocAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExtractDocAgentJobResponseParams struct {
	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负。</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>配置结构化文本信息。AgentType为0按照这个结构返回</p>
	StructuralList []*GroupInfo `json:"StructuralList,omitnil,omitempty" name:"StructuralList"`

	// <p>任务执行错误码。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>任务状态。WAIT：等待中，RUN：执行中，FAIL：任务失败，DONE：任务成功</p>
	JobStatus *string `json:"JobStatus,omitnil,omitempty" name:"JobStatus"`

	// <p>思考过程</p>
	ThoughtContent *string `json:"ThoughtContent,omitnil,omitempty" name:"ThoughtContent"`

	// <p>定制的json结构字符串，主要用于快速定制输出的agent输出结构。推荐用于POC场景</p>
	AgentResultJson *string `json:"AgentResultJson,omitnil,omitempty" name:"AgentResultJson"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeExtractDocAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *DescribeExtractDocAgentJobResponseParams `json:"Response"`
}

func (r *DescribeExtractDocAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExtractDocAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMarkEssayAgentJobRequestParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

type DescribeMarkEssayAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

func (r *DescribeMarkEssayAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMarkEssayAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "JobId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMarkEssayAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMarkEssayAgentJobResponseParams struct {
	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负。</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>配置结构化文本信息。</p>
	SentenceSuggests []*MarkEssaySuggestions `json:"SentenceSuggests,omitnil,omitempty" name:"SentenceSuggests"`

	// <p>任务执行错误码。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>任务状态。WAIT：等待中，RUN：执行中，FAIL：任务失败，DONE：任务成功</p>
	JobStatus *string `json:"JobStatus,omitnil,omitempty" name:"JobStatus"`

	// <p>支持题目结构化、批改场景的结构。AgentType为1、2都按照这个结构返回</p>
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// <p>定制的json结构字符串，主要用于快速定制输出的agent输出结构。推荐用于POC场景</p>
	AgentResultJson *string `json:"AgentResultJson,omitnil,omitempty" name:"AgentResultJson"`

	// <p>扩展字段</p>
	ThoughtContent *string `json:"ThoughtContent,omitnil,omitempty" name:"ThoughtContent"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMarkEssayAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMarkEssayAgentJobResponseParams `json:"Response"`
}

func (r *DescribeMarkEssayAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMarkEssayAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMultimodalDocParseJobRequestParams struct {
	// <p>解析任务ID。由创建任务接口返回。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeMultimodalDocParseJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>解析任务ID。由创建任务接口返回。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeMultimodalDocParseJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMultimodalDocParseJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMultimodalDocParseJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMultimodalDocParseJobResponseParams struct {
	// <p>任务状态。取值：</p><ul><li>Created：已创建，等待处理</li><li>Processing：处理中</li><li>Success：成功</li><li>Failed：失败</li><li>Unknown：未知</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>任务执行错误码。当任务状态不为 Failed 时，该值为“”。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 Failed 时，该值为“”。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>结果的临时下载地址。文件类型为 zip 压缩包，下载链接有效期 30 分钟。压缩包内包含 <em>.md、</em>.json 以及 images 文件夹。仅当任务状态为 Success 时返回该字段。</p>
	ResultUrl *string `json:"ResultUrl,omitnil,omitempty" name:"ResultUrl"`

	// <p>解析失败的页码列表。仅当任务状态为 Success 时返回该字段。</p>
	FailedPages []*ReconstructDocumentFailedPage `json:"FailedPages,omitnil,omitempty" name:"FailedPages"`

	// <p>解析成功页数。</p>
	SuccessPageNum *int64 `json:"SuccessPageNum,omitnil,omitempty" name:"SuccessPageNum"`

	// <p>解析失败页数。</p>
	FailPageNum *int64 `json:"FailPageNum,omitnil,omitempty" name:"FailPageNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMultimodalDocParseJobResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMultimodalDocParseJobResponseParams `json:"Response"`
}

func (r *DescribeMultimodalDocParseJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMultimodalDocParseJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuestionMarkAgentJobRequestParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

type DescribeQuestionMarkAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

func (r *DescribeQuestionMarkAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuestionMarkAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "JobId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeQuestionMarkAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuestionMarkAgentJobResponseParams struct {
	// <p>任务执行错误码。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>任务状态。WAIT：等待中，RUN：执行中，FAIL：任务失败，DONE：任务成功</p>
	JobStatus *string `json:"JobStatus,omitnil,omitempty" name:"JobStatus"`

	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负。</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>试题批改信息  （该字段后续废弃，使用QuestionInfo兼容多页批改场景）</p>
	//
	// Deprecated: MarkInfos is deprecated.
	MarkInfos []*MarkInfo `json:"MarkInfos,omitnil,omitempty" name:"MarkInfos"`

	// <p>试题批改信息。</p>
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeQuestionMarkAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *DescribeQuestionMarkAgentJobResponseParams `json:"Response"`
}

func (r *DescribeQuestionMarkAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuestionMarkAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuestionSplitJobRequestParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

type DescribeQuestionSplitJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`
}

func (r *DescribeQuestionSplitJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuestionSplitJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "JobId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeQuestionSplitJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQuestionSplitJobResponseParams struct {
	// <p>切题详情</p>
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// <p>任务执行错误码。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>任务状态。</p><p>枚举值：</p><ul><li>WAIT： 等待中</li><li>RUN： 执行中</li><li>FAIL： 任务失败</li><li>DONE： 任务成功</li></ul>
	JobStatus *string `json:"JobStatus,omitnil,omitempty" name:"JobStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeQuestionSplitJobResponse struct {
	*tchttp.BaseResponse
	Response *DescribeQuestionSplitJobResponseParams `json:"Response"`
}

func (r *DescribeQuestionSplitJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQuestionSplitJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetailInformationOfAirTicketTupleList struct {
	// 出发站（自）
	DepartureStation *string `json:"DepartureStation,omitnil,omitempty" name:"DepartureStation"`

	// 目的地（至）
	DestinationStation *string `json:"DestinationStation,omitnil,omitempty" name:"DestinationStation"`

	// 航班
	FlightSegment *string `json:"FlightSegment,omitnil,omitempty" name:"FlightSegment"`

	// 航班
	Carrier *string `json:"Carrier,omitnil,omitempty" name:"Carrier"`

	// 航班号
	Flight *string `json:"Flight,omitnil,omitempty" name:"Flight"`

	// 座位等级
	SeatClass *string `json:"SeatClass,omitnil,omitempty" name:"SeatClass"`

	// 日期
	CarrierDate *string `json:"CarrierDate,omitnil,omitempty" name:"CarrierDate"`

	// 时间
	DepartureTime *string `json:"DepartureTime,omitnil,omitempty" name:"DepartureTime"`

	// 客票级别/客票类别
	FareBasis *string `json:"FareBasis,omitnil,omitempty" name:"FareBasis"`

	// 客票生效日期
	EffectiveDate *string `json:"EffectiveDate,omitnil,omitempty" name:"EffectiveDate"`

	// 有效截止日期
	ExpirationDate *string `json:"ExpirationDate,omitnil,omitempty" name:"ExpirationDate"`

	// 免费行李
	FreeBaggageAllowance *string `json:"FreeBaggageAllowance,omitnil,omitempty" name:"FreeBaggageAllowance"`
}

type DetectedWordCoordPoint struct {
	// 单字在原图中的坐标，以四个顶点坐标表示，以左上角为起点，顺时针返回。
	WordCoordinate []*Coord `json:"WordCoordinate,omitnil,omitempty" name:"WordCoordinate"`
}

type DetectedWords struct {
	// <p>置信度 0 ~100。</p>
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// <p>候选字Character。</p>
	Character *string `json:"Character,omitnil,omitempty" name:"Character"`
}

// Predefined struct for user
type DriverLicenseOCRRequestParams struct {
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT 为驾驶证主页正面（有红色印章的一面），<br>BACK 为驾驶证副页正面（有档案编号的一面）。<br>DOUBLE 支持自动识别驾驶证正副页单面，和正副双面同框识别<br>默认值为：FRONT。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`
}

type DriverLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT 为驾驶证主页正面（有红色印章的一面），<br>BACK 为驾驶证副页正面（有档案编号的一面）。<br>DOUBLE 支持自动识别驾驶证正副页单面，和正副双面同框识别<br>默认值为：FRONT。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`
}

func (r *DriverLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DriverLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CardSide")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DriverLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DriverLicenseOCRResponseParams struct {
	// <p>驾驶证正页姓名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>性别</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>国籍</p>
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// <p>住址</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>出生日期（YYYY-MM-DD）</p>
	DateOfBirth *string `json:"DateOfBirth,omitnil,omitempty" name:"DateOfBirth"`

	// <p>初次领证日期（YYYY-MM-DD）</p>
	DateOfFirstIssue *string `json:"DateOfFirstIssue,omitnil,omitempty" name:"DateOfFirstIssue"`

	// <p>准驾车型</p>
	Class *string `json:"Class,omitnil,omitempty" name:"Class"`

	// <p>有效期开始时间（YYYY-MM-DD）</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>有效期截止时间（新版驾驶证返回 YYYY-MM-DD，老版驾驶证返回有效期限 X年；若驾驶证有效期为长期，则返回&quot;长期&quot;）</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>驾驶证正页证号</p>
	CardCode *string `json:"CardCode,omitnil,omitempty" name:"CardCode"`

	// <p>档案编号</p>
	ArchivesCode *string `json:"ArchivesCode,omitnil,omitempty" name:"ArchivesCode"`

	// <p>记录</p>
	Record *string `json:"Record,omitnil,omitempty" name:"Record"`

	// <p>Code 告警码列表和释义：<br>-9102  复印件告警<br>-9103  翻拍件告警<br>-9104  反光告警<br>-9105  模糊告警<br>-9106  边框不完整告警<br>注：告警码可以同时存在多个</p>
	RecognizeWarnCode []*int64 `json:"RecognizeWarnCode,omitnil,omitempty" name:"RecognizeWarnCode"`

	// <p>告警码说明：<br>WARN_DRIVER_LICENSE_COPY_CARD 复印件告警<br>WARN_DRIVER_LICENSE_SCREENED_CARD 翻拍件告警<br>WARN_DRIVER_LICENSE_REFLECTION 反光告警<br>WARN_DRIVER_LICENSE_BLUR 模糊告警<br>WARN_DRIVER_LICENSE_BORDER_INCOMPLETE 边框不完整告警<br>注：告警信息可以同时存在多个</p>
	RecognizeWarnMsg []*string `json:"RecognizeWarnMsg,omitnil,omitempty" name:"RecognizeWarnMsg"`

	// <p>发证单位</p>
	IssuingAuthority *string `json:"IssuingAuthority,omitnil,omitempty" name:"IssuingAuthority"`

	// <p>状态（仅电子驾驶证支持返回该字段）</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>累积记分（仅电子驾驶证支持返回该字段）</p>
	CumulativeScore *string `json:"CumulativeScore,omitnil,omitempty" name:"CumulativeScore"`

	// <p>当前时间（仅电子驾驶证支持返回该字段）</p>
	CurrentTime *string `json:"CurrentTime,omitnil,omitempty" name:"CurrentTime"`

	// <p>生成时间（仅电子驾驶证支持返回该字段）</p>
	GenerateTime *string `json:"GenerateTime,omitnil,omitempty" name:"GenerateTime"`

	// <p>驾驶证副页姓名</p>
	BackPageName *string `json:"BackPageName,omitnil,omitempty" name:"BackPageName"`

	// <p>驾驶证副页证号</p>
	BackPageCardCode *string `json:"BackPageCardCode,omitnil,omitempty" name:"BackPageCardCode"`

	// <p>驾驶证类型<br>电子驾驶证：Electronic<br>普通驾驶证：Normal</p>
	DriverLicenseType *string `json:"DriverLicenseType,omitnil,omitempty" name:"DriverLicenseType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DriverLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *DriverLicenseOCRResponseParams `json:"Response"`
}

func (r *DriverLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DriverLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ElectronicAirTransport struct {
	// <p>发票代码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>发票号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>开票日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>金额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Amount *string `json:"Amount,omitnil,omitempty" name:"Amount"`

	// <p>校验码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// <p>价税合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>抵扣标志</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeductionMark *string `json:"DeductionMark,omitnil,omitempty" name:"DeductionMark"`

	// <p>发票状态代码，0正常 1 未更新  2作废 3已红冲</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StateCode *string `json:"StateCode,omitnil,omitempty" name:"StateCode"`

	// <p>购方识别号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuyerTaxCode *string `json:"BuyerTaxCode,omitnil,omitempty" name:"BuyerTaxCode"`

	// <p>购方名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuyerName *string `json:"BuyerName,omitnil,omitempty" name:"BuyerName"`

	// <p>合计税额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// <p>国内国际标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DomesticInternationalMark *string `json:"DomesticInternationalMark,omitnil,omitempty" name:"DomesticInternationalMark"`

	// <p>旅客姓名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PassengerName *string `json:"PassengerName,omitnil,omitempty" name:"PassengerName"`

	// <p>有效身份证件号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PassengerNo *string `json:"PassengerNo,omitnil,omitempty" name:"PassengerNo"`

	// <p>电子客票号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicNumber *string `json:"ElectronicNumber,omitnil,omitempty" name:"ElectronicNumber"`

	// <p>全电发票（航空运输电子客票行程单）详细信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicAirTransportDetails []*ElectronicAirTransportDetail `json:"ElectronicAirTransportDetails,omitnil,omitempty" name:"ElectronicAirTransportDetails"`

	// <p>票价</p>
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// <p>燃油附加费</p>
	FuelSurcharge *string `json:"FuelSurcharge,omitnil,omitempty" name:"FuelSurcharge"`

	// <p>增值税税额</p>
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`

	// <p>民航发展基金</p>
	DevelopmentFund *string `json:"DevelopmentFund,omitnil,omitempty" name:"DevelopmentFund"`
}

type ElectronicAirTransportDetail struct {
	// <p>航段序号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FlightSegment *string `json:"FlightSegment,omitnil,omitempty" name:"FlightSegment"`

	// <p>始发站</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// <p>目的站</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// <p>承运人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Carrier *string `json:"Carrier,omitnil,omitempty" name:"Carrier"`

	// <p>航班号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FlightNumber *string `json:"FlightNumber,omitnil,omitempty" name:"FlightNumber"`

	// <p>座位等级</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SeatLevel *string `json:"SeatLevel,omitnil,omitempty" name:"SeatLevel"`

	// <p>承运日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FlightDate *string `json:"FlightDate,omitnil,omitempty" name:"FlightDate"`

	// <p>起飞时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DepartureTime *string `json:"DepartureTime,omitnil,omitempty" name:"DepartureTime"`

	// <p>客票级别/客票类别</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FareBasis *string `json:"FareBasis,omitnil,omitempty" name:"FareBasis"`
}

type ElectronicFlightTicketFull struct {
	// 旅客姓名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 有效身份证件号码
	UserID *string `json:"UserID,omitnil,omitempty" name:"UserID"`

	// 签注
	Endorsement *string `json:"Endorsement,omitnil,omitempty" name:"Endorsement"`

	// GP单号
	GPOrder *string `json:"GPOrder,omitnil,omitempty" name:"GPOrder"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 票价
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// 燃油附加费
	FuelSurcharge *string `json:"FuelSurcharge,omitnil,omitempty" name:"FuelSurcharge"`

	// 增值税税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 增值税税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 民航发展基金
	DevelopmentFund *string `json:"DevelopmentFund,omitnil,omitempty" name:"DevelopmentFund"`

	// 其他税费
	OtherTax *string `json:"OtherTax,omitnil,omitempty" name:"OtherTax"`

	// 合计
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 电子客票号码
	ElectronicTicketNum *string `json:"ElectronicTicketNum,omitnil,omitempty" name:"ElectronicTicketNum"`

	// 验证码
	VerificationCode *string `json:"VerificationCode,omitnil,omitempty" name:"VerificationCode"`

	// 提示信息
	PromptInformation *string `json:"PromptInformation,omitnil,omitempty" name:"PromptInformation"`

	// 保险费
	Insurance *string `json:"Insurance,omitnil,omitempty" name:"Insurance"`

	// 填开单位
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 填开时间
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 国内国际标识
	DomesticInternationalTag *string `json:"DomesticInternationalTag,omitnil,omitempty" name:"DomesticInternationalTag"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 统一社会信用代码
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 机票详细信息元组
	FlightItems []*FlightItemInfo `json:"FlightItems,omitnil,omitempty" name:"FlightItems"`

	// 机票开具状态
	InvoiceStatus *string `json:"InvoiceStatus,omitnil,omitempty" name:"InvoiceStatus"`
}

type ElectronicTollSummary struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 列表
	Items []*ElectronicTollSummaryItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 表格
	TableItems []*ElectronicTollSummaryList `json:"TableItems,omitnil,omitempty" name:"TableItems"`

	// 发票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

type ElectronicTollSummaryItem struct {
	// 票面key值
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 票面value值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 字段所在行，下标从0开始，非行字段或未能识别行号的返回-1
	Row *int64 `json:"Row,omitnil,omitempty" name:"Row"`
}

type ElectronicTollSummaryList struct {
	// 列表
	Items []*ElectronicTollSummaryItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type ElectronicTrainTicket struct {
	// <p>购方名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuyerName *string `json:"BuyerName,omitnil,omitempty" name:"BuyerName"`

	// <p>购方识别号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuyerTaxCode *string `json:"BuyerTaxCode,omitnil,omitempty" name:"BuyerTaxCode"`

	// <p>发票号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>开票日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>价税合计（中文大写）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCN *string `json:"TotalCN,omitnil,omitempty" name:"TotalCN"`

	// <p>税额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// <p>业务类型，0：退票，1:售票</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>出发时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// <p>车次</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainNumber *string `json:"TrainNumber,omitnil,omitempty" name:"TrainNumber"`

	// <p>发票代码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>席别</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SeatType *string `json:"SeatType,omitnil,omitempty" name:"SeatType"`

	// <p>乘车日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// <p>车厢</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainCabin *string `json:"TrainCabin,omitnil,omitempty" name:"TrainCabin"`

	// <p>出发站</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// <p>电子客票号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicNumber *string `json:"ElectronicNumber,omitnil,omitempty" name:"ElectronicNumber"`

	// <p>姓名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PassengerName *string `json:"PassengerName,omitnil,omitempty" name:"PassengerName"`

	// <p>证件号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PassengerNo *string `json:"PassengerNo,omitnil,omitempty" name:"PassengerNo"`

	// <p>金额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Amount *string `json:"Amount,omitnil,omitempty" name:"Amount"`

	// <p>到达站</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// <p>税率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// <p>席位</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// <p>价税合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>校验码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// <p>发票状态代码，0正常 1 未更新  2作废 3已红冲</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StateCode *string `json:"StateCode,omitnil,omitempty" name:"StateCode"`

	// <p>发票类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>空调特征</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AirConditionerFeature *string `json:"AirConditionerFeature,omitnil,omitempty" name:"AirConditionerFeature"`

	// <p>票种，不替代 VatInvoice.Type。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TicketType *string `json:"TicketType,omitnil,omitempty" name:"TicketType"`

	// <p>原始税率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OriginalTaxRate *string `json:"OriginalTaxRate,omitnil,omitempty" name:"OriginalTaxRate"`

	// <p>全电发票号码，映射源字段 qdfphm。</p>
	FullElectronicNumber *string `json:"FullElectronicNumber,omitnil,omitempty" name:"FullElectronicNumber"`
}

type ElectronicTrainTicketFull struct {
	// 电子发票类型
	TypeOfVoucher *string `json:"TypeOfVoucher,omitnil,omitempty" name:"TypeOfVoucher"`

	// 电子客票号
	ElectronicTicketNum *string `json:"ElectronicTicketNum,omitnil,omitempty" name:"ElectronicTicketNum"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 始发站
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// 到达站
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// 火车号
	TrainNumber *string `json:"TrainNumber,omitnil,omitempty" name:"TrainNumber"`

	// 乘车日期
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// 始发时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 座位类型
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 座位号
	SeatNumber *string `json:"SeatNumber,omitnil,omitempty" name:"SeatNumber"`

	// 票价
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 身份证号
	UserID *string `json:"UserID,omitnil,omitempty" name:"UserID"`

	// 乘车人姓名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 统一社会信用代码
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 原发票号码
	OriginalNumber *string `json:"OriginalNumber,omitnil,omitempty" name:"OriginalNumber"`

	// 标识信息
	IDInfo *string `json:"IDInfo,omitnil,omitempty" name:"IDInfo"`
}

type Element struct {
	// <p>元素内容，当type为figure时该字段内容为图片的位置</p>
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// <p>元素坐标</p>
	Coord *Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`

	// <p>元素group类型，包括multiple-choice(选择题)、fill-in-the-blank(填空题)、problem-solving(解答题)、arithmetic(算术题)</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>结果列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultList []*ResultList `json:"ResultList,omitnil,omitempty" name:"ResultList"`

	// <p>元素索引</p>
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>元素所在页</p><p>单位：页</p><p>默认值：1</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>批改时答案的额外数据</p>
	AnswerElement *AnswerElement `json:"AnswerElement,omitnil,omitempty" name:"AnswerElement"`
}

type EmbeddingObject struct {
	// 输入文本在 Inputs 列表中的索引，从 0 开始。
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 向量化结果，维度由所选模型决定。
	Embedding []*float64 `json:"Embedding,omitnil,omitempty" name:"Embedding"`
}

type Encryption struct {
	// 有加密需求的用户，接入传入kms的CiphertextBlob（Base64编码），关于数据加密可查阅[敏感数据加密指引](https://cloud.tencent.com/document/product/866/106048)文档。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CiphertextBlob *string `json:"CiphertextBlob,omitnil,omitempty" name:"CiphertextBlob"`

	// 有加密需求的用户，传入CBC加密的初始向量（客户自定义字符串，长度16字符，Base64编码）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Iv *string `json:"Iv,omitnil,omitempty" name:"Iv"`

	// 加密使用的算法（支持'AES-256-CBC'、'SM4-GCM'），不传默认为'AES-256-CBC'
	// 注意：此字段可能返回 null，表示取不到有效值。
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// SM4-GCM算法生成的消息摘要（校验消息完整性时使用）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagList []*string `json:"TagList,omitnil,omitempty" name:"TagList"`

	// 在使用加密服务时，指定要被加密的字段。本接口默认为EncryptedBody
	// 注意：此字段可能返回 null，表示取不到有效值。
	EncryptList []*string `json:"EncryptList,omitnil,omitempty" name:"EncryptList"`
}

// Predefined struct for user
type EnglishOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。像素须介于20-10000px之间。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。像素须介于20-10000px之间。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 单词四点坐标开关，开启可返回图片中单词的四点坐标。
	// 该参数默认值为false。
	EnableCoordPoint *bool `json:"EnableCoordPoint,omitnil,omitempty" name:"EnableCoordPoint"`

	// 候选字开关，开启可返回识别时多个可能的候选字（每个候选字对应其置信度）。
	// 该参数默认值为false。
	EnableCandWord *bool `json:"EnableCandWord,omitnil,omitempty" name:"EnableCandWord"`

	// 预处理开关，功能是检测图片倾斜的角度，将原本倾斜的图片矫正。该参数默认值为true。
	Preprocess *bool `json:"Preprocess,omitnil,omitempty" name:"Preprocess"`
}

type EnglishOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。像素须介于20-10000px之间。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。像素须介于20-10000px之间。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 单词四点坐标开关，开启可返回图片中单词的四点坐标。
	// 该参数默认值为false。
	EnableCoordPoint *bool `json:"EnableCoordPoint,omitnil,omitempty" name:"EnableCoordPoint"`

	// 候选字开关，开启可返回识别时多个可能的候选字（每个候选字对应其置信度）。
	// 该参数默认值为false。
	EnableCandWord *bool `json:"EnableCandWord,omitnil,omitempty" name:"EnableCandWord"`

	// 预处理开关，功能是检测图片倾斜的角度，将原本倾斜的图片矫正。该参数默认值为true。
	Preprocess *bool `json:"Preprocess,omitnil,omitempty" name:"Preprocess"`
}

func (r *EnglishOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnglishOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "EnableCoordPoint")
	delete(f, "EnableCandWord")
	delete(f, "Preprocess")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnglishOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnglishOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TextDetections []*TextDetectionEn `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnglishOCRResponse struct {
	*tchttp.BaseResponse
	Response *EnglishOCRResponseParams `json:"Response"`
}

func (r *EnglishOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnglishOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnterpriseLicenseInfo struct {
	// 识别出的字段名称（关键字），不同证件类型可能不同，证件类型包含企业登记证书、许可证书、企业执照、三证合一类证书；
	// 支持以下字段：统一社会信用代码、法定代表人、公司名称、公司地址、注册资金、企业类型、经营范围、成立日期、有效期、开办资金、经费来源、举办单位等；
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段Name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type EnterpriseLicenseOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type EnterpriseLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *EnterpriseLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnterpriseLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnterpriseLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnterpriseLicenseOCRResponseParams struct {
	// 企业证照识别结果，具体内容请点击左侧链接。
	EnterpriseLicenseInfos []*EnterpriseLicenseInfo `json:"EnterpriseLicenseInfos,omitnil,omitempty" name:"EnterpriseLicenseInfos"`

	// 图片旋转角度（角度制），文本的水平方向为0°，顺时针为正，逆时针为负。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnterpriseLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *EnterpriseLicenseOCRResponseParams `json:"Response"`
}

func (r *EnterpriseLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnterpriseLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EraseHandwrittenImageOCRRequestParams struct {
	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 0表示关闭切边，默认为0
	// 1表示开启切边
	Crop *int64 `json:"Crop,omitnil,omitempty" name:"Crop"`

	// 0表示关闭弯曲矫正，默认为0
	// 1表示开启弯曲矫正
	Deskew *int64 `json:"Deskew,omitnil,omitempty" name:"Deskew"`

	// 0表示关闭增强锐化，默认为0
	// 1表示开启增强锐化
	Sharpen *int64 `json:"Sharpen,omitnil,omitempty" name:"Sharpen"`

	// 0表示返回黑白图像
	// 1表示返回彩色图像，默认为1
	Grayscale *int64 `json:"Grayscale,omitnil,omitempty" name:"Grayscale"`
}

type EraseHandwrittenImageOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 0表示关闭切边，默认为0
	// 1表示开启切边
	Crop *int64 `json:"Crop,omitnil,omitempty" name:"Crop"`

	// 0表示关闭弯曲矫正，默认为0
	// 1表示开启弯曲矫正
	Deskew *int64 `json:"Deskew,omitnil,omitempty" name:"Deskew"`

	// 0表示关闭增强锐化，默认为0
	// 1表示开启增强锐化
	Sharpen *int64 `json:"Sharpen,omitnil,omitempty" name:"Sharpen"`

	// 0表示返回黑白图像
	// 1表示返回彩色图像，默认为1
	Grayscale *int64 `json:"Grayscale,omitnil,omitempty" name:"Grayscale"`
}

func (r *EraseHandwrittenImageOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EraseHandwrittenImageOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "PdfPageNumber")
	delete(f, "Crop")
	delete(f, "Deskew")
	delete(f, "Sharpen")
	delete(f, "Grayscale")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EraseHandwrittenImageOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EraseHandwrittenImageOCRResponseParams struct {
	// 图像处理后的jpg图片，base64格式
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EraseHandwrittenImageOCRResponse struct {
	*tchttp.BaseResponse
	Response *EraseHandwrittenImageOCRResponseParams `json:"Response"`
}

func (r *EraseHandwrittenImageOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EraseHandwrittenImageOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EstateCertOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type EstateCertOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *EstateCertOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EstateCertOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EstateCertOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EstateCertOCRResponseParams struct {
	// 权利人
	Obligee *string `json:"Obligee,omitnil,omitempty" name:"Obligee"`

	// 共有情况
	Ownership *string `json:"Ownership,omitnil,omitempty" name:"Ownership"`

	// 坐落
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// 不动产单元号
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 权利类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 权利性质
	Property *string `json:"Property,omitnil,omitempty" name:"Property"`

	// 用途
	Usage *string `json:"Usage,omitnil,omitempty" name:"Usage"`

	// 面积
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// 使用期限
	Term *string `json:"Term,omitnil,omitempty" name:"Term"`

	// 权利其他状况，多行会用换行符\n连接。
	Other *string `json:"Other,omitnil,omitempty" name:"Other"`

	// 图片旋转角度
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 不动产权号
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EstateCertOCRResponse struct {
	*tchttp.BaseResponse
	Response *EstateCertOCRResponseParams `json:"Response"`
}

func (r *EstateCertOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EstateCertOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocAgentRequestParams struct {
	// <p>图片/PDF的 Base64 值。 要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。 图片支持的像素范围：需介于20-10000px之间。 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。 要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。 图片支持的像素范围：需介于20-10000px之间。 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词。</p>
	ItemNames []*ItemNames `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF时有效。</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否需要返回坐标</p><p>默认值：false</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>是否需要开启审核逻辑(支持对字段配置比对内容和比对的语意规则)</p><p>默认值：false</p>
	EnableAudit *bool `json:"EnableAudit,omitnil,omitempty" name:"EnableAudit"`
}

type ExtractDocAgentRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。 要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。 图片支持的像素范围：需介于20-10000px之间。 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。 要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。 图片支持的像素范围：需介于20-10000px之间。 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词。</p>
	ItemNames []*ItemNames `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF时有效。</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否需要返回坐标</p><p>默认值：false</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>是否需要开启审核逻辑(支持对字段配置比对内容和比对的语意规则)</p><p>默认值：false</p>
	EnableAudit *bool `json:"EnableAudit,omitnil,omitempty" name:"EnableAudit"`
}

func (r *ExtractDocAgentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocAgentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "ItemNames")
	delete(f, "PdfPageNumber")
	delete(f, "EnableCoord")
	delete(f, "EnableAudit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExtractDocAgentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocAgentResponseParams struct {
	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负。</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>配置结构化文本信息。</p>
	StructuralList []*GroupInfo `json:"StructuralList,omitnil,omitempty" name:"StructuralList"`

	// <p>任务执行错误码。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>任务执行错误信息。当任务状态不为 FAIL 时，该值为&quot;&quot;。</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExtractDocAgentResponse struct {
	*tchttp.BaseResponse
	Response *ExtractDocAgentResponseParams `json:"Response"`
}

func (r *ExtractDocAgentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocBasicRequestParams struct {
	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 自定义结构化功能需返回的字段名称，例：
	// 若客户只想返回姓名、性别两个字段的识别结果，则输入
	// ItemNames=["姓名","性别"]
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// 是否开启全文字段识别
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`

	// 配置id支持：
	// General -- 通用场景
	// GeneralNoDate -- 无后处理日期格式模版
	// OnlineTaxiItinerary -- 网约车行程单
	// RideHailingDriverLicense -- 网约车驾驶证
	// RideHailingTransportLicense -- 网约车运输证
	// WayBill -- 快递运单
	// AccountOpeningPermit -- 银行开户许可证
	// InvoiceEng -- 国际发票模板
	// Coin --钱币识别模板
	// OnboardingDocuments -- 入职材料识别
	// PropertyOwnershipCertificate -- 房产证识别
	// RealEstateCertificate --不动产权证识别
	// HouseEncumbranceCertificate -- 他权证识别
	// CarInsurance -- 车险保单
	// MultiRealEstateCertificate -- 房产证、不动产证、产权证等材料合一模板
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 是否打开印章识别
	EnableSealRecognize *bool `json:"EnableSealRecognize,omitnil,omitempty" name:"EnableSealRecognize"`
}

type ExtractDocBasicRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 自定义结构化功能需返回的字段名称，例：
	// 若客户只想返回姓名、性别两个字段的识别结果，则输入
	// ItemNames=["姓名","性别"]
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// 是否开启全文字段识别
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`

	// 配置id支持：
	// General -- 通用场景
	// GeneralNoDate -- 无后处理日期格式模版
	// OnlineTaxiItinerary -- 网约车行程单
	// RideHailingDriverLicense -- 网约车驾驶证
	// RideHailingTransportLicense -- 网约车运输证
	// WayBill -- 快递运单
	// AccountOpeningPermit -- 银行开户许可证
	// InvoiceEng -- 国际发票模板
	// Coin --钱币识别模板
	// OnboardingDocuments -- 入职材料识别
	// PropertyOwnershipCertificate -- 房产证识别
	// RealEstateCertificate --不动产权证识别
	// HouseEncumbranceCertificate -- 他权证识别
	// CarInsurance -- 车险保单
	// MultiRealEstateCertificate -- 房产证、不动产证、产权证等材料合一模板
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 是否打开印章识别
	EnableSealRecognize *bool `json:"EnableSealRecognize,omitnil,omitempty" name:"EnableSealRecognize"`
}

func (r *ExtractDocBasicRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocBasicRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "ItemNames")
	delete(f, "ReturnFullText")
	delete(f, "ConfigId")
	delete(f, "EnableSealRecognize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExtractDocBasicRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocBasicResponseParams struct {
	// 图片旋转角度(角度制)，文本的水平方向
	// 为 0；顺时针为正，逆时针为负
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 配置结构化文本信息
	StructuralList []*GroupInfo `json:"StructuralList,omitnil,omitempty" name:"StructuralList"`

	// 还原文本信息
	WordList []*WordItem `json:"WordList,omitnil,omitempty" name:"WordList"`

	// 全部印章信息
	SealInfos []*SealInfo `json:"SealInfos,omitnil,omitempty" name:"SealInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExtractDocBasicResponse struct {
	*tchttp.BaseResponse
	Response *ExtractDocBasicResponseParams `json:"Response"`
}

func (r *ExtractDocBasicResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocBasicResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocMultiRequestParams struct {
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>自定义结构化功能需返回的字段名称，例：若客户想新增返回姓名、性别两个字段的识别结果，则输入ItemNames=[&quot;姓名&quot;,&quot;性别&quot;]</p>
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>true：仅输出自定义字段<br>false：输出默认字段+自定义字段<br>默认true</p>
	ItemNamesShowMode *bool `json:"ItemNamesShowMode,omitnil,omitempty" name:"ItemNamesShowMode"`

	// <p>是否开启全文字段识别</p>
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`

	// <p>配置id支持：<br>General -- 通用场景<br>InvoiceEng -- 国际invoice模板<br>WayBillEng --海运订单模板<br>CustomsDeclaration -- 进出口报关单<br>WeightNote -- 磅单<br>MedicalMeter -- 血压仪表识别<br>BillOfLading -- 海运提单<br>EntrustmentBook -- 海运托书<br>Statement -- 对账单识别模板<br>BookingConfirmation -- 配舱通知书识别模板<br>AirWayBill -- 航空运单识别模板<br>Table -- 表格模板<br>SteelLabel -- 实物标签识别模板<br>CarInsurance -- 车辆保险单识别模板<br>MultiRealEstateCertificate -- 房产材料识别模板<br>MultiRealEstateMaterial -- 房产证明识别模板<br>HongKongUtilityBill -- 中国香港水电煤单识别模板<br>OverseasCheques -- 海外支票<br>RegistrationCertificate -- 备案证<br>u200bGridPhoto -- 电网系统照片<br>u200bSignaturePage -- 签署页<br>u200bSalesDeliveryNote -- 销售发货单</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>是否开启全文字段坐标值的识别</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>是否开启父子key识别，默认是</p>
	OutputParentKey *bool `json:"OutputParentKey,omitnil,omitempty" name:"OutputParentKey"`

	// <p>模板的单个属性配置</p>
	ConfigAdvanced *ConfigAdvanced `json:"ConfigAdvanced,omitnil,omitempty" name:"ConfigAdvanced"`

	// <p>cn时，添加的key为中文<br>en时，添加的key为英语</p>
	OutputLanguage *string `json:"OutputLanguage,omitnil,omitempty" name:"OutputLanguage"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词</p>
	NewItemNames []*ItemNames `json:"NewItemNames,omitnil,omitempty" name:"NewItemNames"`

	// <p>文档抽取（多模态）识别服务所用的算法模型版本<br>-目前入参支持“1.0”和“2.0“两个输入。</p><ul><li>2026年7月20日开始，默认为“2.0”，之前使用过本接口的账号若未填写本参数默认为“1.0”。</li><li>2026年7月20日后开通服务的账号仅支持输入“2.0”。</li><li>不同算法模型版本对应的文档抽取识别算法不同，新版本的整体效果会优于旧版本，建议使用“2.0”版本。<br>示例值：2.0</li></ul>
	MultiModelVersion *string `json:"MultiModelVersion,omitnil,omitempty" name:"MultiModelVersion"`
}

type ExtractDocMultiRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>自定义结构化功能需返回的字段名称，例：若客户想新增返回姓名、性别两个字段的识别结果，则输入ItemNames=[&quot;姓名&quot;,&quot;性别&quot;]</p>
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>true：仅输出自定义字段<br>false：输出默认字段+自定义字段<br>默认true</p>
	ItemNamesShowMode *bool `json:"ItemNamesShowMode,omitnil,omitempty" name:"ItemNamesShowMode"`

	// <p>是否开启全文字段识别</p>
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`

	// <p>配置id支持：<br>General -- 通用场景<br>InvoiceEng -- 国际invoice模板<br>WayBillEng --海运订单模板<br>CustomsDeclaration -- 进出口报关单<br>WeightNote -- 磅单<br>MedicalMeter -- 血压仪表识别<br>BillOfLading -- 海运提单<br>EntrustmentBook -- 海运托书<br>Statement -- 对账单识别模板<br>BookingConfirmation -- 配舱通知书识别模板<br>AirWayBill -- 航空运单识别模板<br>Table -- 表格模板<br>SteelLabel -- 实物标签识别模板<br>CarInsurance -- 车辆保险单识别模板<br>MultiRealEstateCertificate -- 房产材料识别模板<br>MultiRealEstateMaterial -- 房产证明识别模板<br>HongKongUtilityBill -- 中国香港水电煤单识别模板<br>OverseasCheques -- 海外支票<br>RegistrationCertificate -- 备案证<br>u200bGridPhoto -- 电网系统照片<br>u200bSignaturePage -- 签署页<br>u200bSalesDeliveryNote -- 销售发货单</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>是否开启全文字段坐标值的识别</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>是否开启父子key识别，默认是</p>
	OutputParentKey *bool `json:"OutputParentKey,omitnil,omitempty" name:"OutputParentKey"`

	// <p>模板的单个属性配置</p>
	ConfigAdvanced *ConfigAdvanced `json:"ConfigAdvanced,omitnil,omitempty" name:"ConfigAdvanced"`

	// <p>cn时，添加的key为中文<br>en时，添加的key为英语</p>
	OutputLanguage *string `json:"OutputLanguage,omitnil,omitempty" name:"OutputLanguage"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词</p>
	NewItemNames []*ItemNames `json:"NewItemNames,omitnil,omitempty" name:"NewItemNames"`

	// <p>文档抽取（多模态）识别服务所用的算法模型版本<br>-目前入参支持“1.0”和“2.0“两个输入。</p><ul><li>2026年7月20日开始，默认为“2.0”，之前使用过本接口的账号若未填写本参数默认为“1.0”。</li><li>2026年7月20日后开通服务的账号仅支持输入“2.0”。</li><li>不同算法模型版本对应的文档抽取识别算法不同，新版本的整体效果会优于旧版本，建议使用“2.0”版本。<br>示例值：2.0</li></ul>
	MultiModelVersion *string `json:"MultiModelVersion,omitnil,omitempty" name:"MultiModelVersion"`
}

func (r *ExtractDocMultiRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocMultiRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "PdfPageNumber")
	delete(f, "ItemNames")
	delete(f, "ItemNamesShowMode")
	delete(f, "ReturnFullText")
	delete(f, "ConfigId")
	delete(f, "EnableCoord")
	delete(f, "OutputParentKey")
	delete(f, "ConfigAdvanced")
	delete(f, "OutputLanguage")
	delete(f, "NewItemNames")
	delete(f, "MultiModelVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExtractDocMultiRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExtractDocMultiResponseParams struct {
	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>配置结构化文本信息</p>
	StructuralList []*GroupInfo `json:"StructuralList,omitnil,omitempty" name:"StructuralList"`

	// <p>还原文本信息</p>
	WordList []*WordItem `json:"WordList,omitnil,omitempty" name:"WordList"`

	// <p>样本识别字段数</p>
	TokenNum *int64 `json:"TokenNum,omitnil,omitempty" name:"TokenNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExtractDocMultiResponse struct {
	*tchttp.BaseResponse
	Response *ExtractDocMultiResponseParams `json:"Response"`
}

func (r *ExtractDocMultiResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExtractDocMultiResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FieldsInfo struct {
	// <p>用户自定义的提取字段名。</p>
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// <p>用户自定义的提取字段名的提示词。</p>
	KeyPrompt *string `json:"KeyPrompt,omitnil,omitempty" name:"KeyPrompt"`

	// <p>出参字段对应的值。</p><p>注意：此字段可能返回 null，表示取不到有效值。</p>
	KeyValue *string `json:"KeyValue,omitnil,omitempty" name:"KeyValue"`

	// <p>出参类型。</p><p>注：与入参对应同个值。</p>
	KeyType *int64 `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// <p>文本行坐标，以四个顶点坐标表示。</p><p>注：仅当入参EnableCoord不为null时生效，默认是false。</p>
	Polygon *CoordList `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// <p>嵌套FieldsInfo结构，仅当KeyType=1时有效。</p>
	SubItems []*SubItemGroup `json:"SubItems,omitnil,omitempty" name:"SubItems"`
}

type FinancialBill struct {
	// 票据代码
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 票据号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 缴款人纳税识别号
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 校验码
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 缴款人
	// 注意：此字段可能返回 null，表示取不到有效值。
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 开票日期
	// 注意：此字段可能返回 null，表示取不到有效值。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 收款单位
	// 注意：此字段可能返回 null，表示取不到有效值。
	SellerCompany *string `json:"SellerCompany,omitnil,omitempty" name:"SellerCompany"`

	// 复核人
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reviewer *string `json:"Reviewer,omitnil,omitempty" name:"Reviewer"`

	// 收款人
	// 注意：此字段可能返回 null，表示取不到有效值。
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 票据名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 金额合计
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 金额合计中文大写
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 冲红
	// 注意：此字段可能返回 null，表示取不到有效值。
	RushRedStateCode *string `json:"RushRedStateCode,omitnil,omitempty" name:"RushRedStateCode"`

	// 冲红日期
	// 注意：此字段可能返回 null，表示取不到有效值。
	RushRedDate *string `json:"RushRedDate,omitnil,omitempty" name:"RushRedDate"`

	// 冲红时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	RushRedTime *string `json:"RushRedTime,omitnil,omitempty" name:"RushRedTime"`

	// 冲红原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	RushRedReason *string `json:"RushRedReason,omitnil,omitempty" name:"RushRedReason"`

	// 项目明细
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinancialBillItems []*FinancialBillItem `json:"FinancialBillItems,omitnil,omitempty" name:"FinancialBillItems"`

	// 项目清单
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinancialBillItemDetails []*FinancialBillItemDetails `json:"FinancialBillItemDetails,omitnil,omitempty" name:"FinancialBillItemDetails"`
}

type FinancialBillItem struct {
	// 项目编号
	// 注意：此字段可能返回 null，表示取不到有效值。
	ItemID *string `json:"ItemID,omitnil,omitempty" name:"ItemID"`

	// 项目名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 单位
	// 注意：此字段可能返回 null，表示取不到有效值。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 规格标准
	// 注意：此字段可能返回 null，表示取不到有效值。
	Standard *string `json:"Standard,omitnil,omitempty" name:"Standard"`

	// 金额
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 项目序号
	// 注意：此字段可能返回 null，表示取不到有效值。
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// 备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type FinancialBillItemDetails struct {
	// 项目编号
	// 注意：此字段可能返回 null，表示取不到有效值。
	ItemID *string `json:"ItemID,omitnil,omitempty" name:"ItemID"`

	// 项目名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 单位
	// 注意：此字段可能返回 null，表示取不到有效值。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 规格标准
	// 注意：此字段可能返回 null，表示取不到有效值。
	Standard *string `json:"Standard,omitnil,omitempty" name:"Standard"`

	// 金额
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 项目序号
	// 注意：此字段可能返回 null，表示取不到有效值。
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// 备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type FlightItem struct {
	// 出发航站楼
	TerminalGetOn *string `json:"TerminalGetOn,omitnil,omitempty" name:"TerminalGetOn"`

	// 到达航站楼
	TerminalGetOff *string `json:"TerminalGetOff,omitnil,omitempty" name:"TerminalGetOff"`

	// 承运人
	Carrier *string `json:"Carrier,omitnil,omitempty" name:"Carrier"`

	// 航班号
	FlightNumber *string `json:"FlightNumber,omitnil,omitempty" name:"FlightNumber"`

	// 座位等级
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 乘机日期
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// 乘机时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 出发站
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// 到达站
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// 免费行李
	Allow *string `json:"Allow,omitnil,omitempty" name:"Allow"`

	// 客票级别/客票类别
	FareBasis *string `json:"FareBasis,omitnil,omitempty" name:"FareBasis"`
}

type FlightItemInfo struct {
	// 出发站
	TerminalGetOn *string `json:"TerminalGetOn,omitnil,omitempty" name:"TerminalGetOn"`

	// 到达站
	TerminalGetOff *string `json:"TerminalGetOff,omitnil,omitempty" name:"TerminalGetOff"`

	// 承运人
	Carrier *string `json:"Carrier,omitnil,omitempty" name:"Carrier"`

	// 航班号
	FlightNumber *string `json:"FlightNumber,omitnil,omitempty" name:"FlightNumber"`

	// 座位等级
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 乘机日期
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// 乘机时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 客票级别/客票类别
	FareBasis *string `json:"FareBasis,omitnil,omitempty" name:"FareBasis"`

	// 免费行李额
	Allow *string `json:"Allow,omitnil,omitempty" name:"Allow"`

	// 客票生效日期
	DateStart *string `json:"DateStart,omitnil,omitempty" name:"DateStart"`

	// 有效截止日期
	DateEnd *string `json:"DateEnd,omitnil,omitempty" name:"DateEnd"`
}

// Predefined struct for user
type GeneralAccurateOCRRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回单字信息，默认值为false，注：仅ConfigID配置为OCR时支持。</p>
	IsWords *bool `json:"IsWords,omitnil,omitempty" name:"IsWords"`

	// <p>是否开启原图切图检测功能，开启后可提升“整图面积大，但单字符占比面积小”（例如：试卷）场景下的识别效果，默认关，注：仅ConfigID配置为OCR时支持。</p>
	EnableDetectSplit *bool `json:"EnableDetectSplit,omitnil,omitempty" name:"EnableDetectSplit"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>文本检测开关，默认为true。设置为false可直接进行单行识别，适用于仅包含正向单行文本的图片场景。</p>
	EnableDetectText *bool `json:"EnableDetectText,omitnil,omitempty" name:"EnableDetectText"`

	// <p>配置ID支持： OCR -- 通用场景 MulOCR--多语种场景，默认值为OCR</p>
	ConfigID *string `json:"ConfigID,omitnil,omitempty" name:"ConfigID"`

	// <p>需要识别的文字类型，默认识别全部类型的文字。 0：自动识别全部类型文字 1：仅识别手写体文字 2：仅识别印刷体文字</p><p>当config id=OCR 且 iswords 是false 时 才生效</p>
	WordsType *string `json:"WordsType,omitnil,omitempty" name:"WordsType"`
}

type GeneralAccurateOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回单字信息，默认值为false，注：仅ConfigID配置为OCR时支持。</p>
	IsWords *bool `json:"IsWords,omitnil,omitempty" name:"IsWords"`

	// <p>是否开启原图切图检测功能，开启后可提升“整图面积大，但单字符占比面积小”（例如：试卷）场景下的识别效果，默认关，注：仅ConfigID配置为OCR时支持。</p>
	EnableDetectSplit *bool `json:"EnableDetectSplit,omitnil,omitempty" name:"EnableDetectSplit"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>文本检测开关，默认为true。设置为false可直接进行单行识别，适用于仅包含正向单行文本的图片场景。</p>
	EnableDetectText *bool `json:"EnableDetectText,omitnil,omitempty" name:"EnableDetectText"`

	// <p>配置ID支持： OCR -- 通用场景 MulOCR--多语种场景，默认值为OCR</p>
	ConfigID *string `json:"ConfigID,omitnil,omitempty" name:"ConfigID"`

	// <p>需要识别的文字类型，默认识别全部类型的文字。 0：自动识别全部类型文字 1：仅识别手写体文字 2：仅识别印刷体文字</p><p>当config id=OCR 且 iswords 是false 时 才生效</p>
	WordsType *string `json:"WordsType,omitnil,omitempty" name:"WordsType"`
}

func (r *GeneralAccurateOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralAccurateOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsWords")
	delete(f, "EnableDetectSplit")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "EnableDetectText")
	delete(f, "ConfigID")
	delete(f, "WordsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GeneralAccurateOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralAccurateOCRResponseParams struct {
	// <p>检测到的文本信息，包括文本行内容、置信度、文本行坐标以及文本行旋转纠正后的坐标，具体内容请点击左侧链接。</p>
	TextDetections []*TextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// <p>图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a></p>
	//
	// Deprecated: Angel is deprecated.
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// <p>图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a></p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GeneralAccurateOCRResponse struct {
	*tchttp.BaseResponse
	Response *GeneralAccurateOCRResponseParams `json:"Response"`
}

func (r *GeneralAccurateOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralAccurateOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralBasicOCRRequestParams struct {
	// 图片/PDF的 Base64 值。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 保留字段。
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 识别语言类型。
	// 支持自动识别语言类型，同时支持自选语言种类，默认中英文混合(zh)，各种语言均支持与英文混合的文字识别。
	// 可选值：
	// zh：中英混合
	// zh_rare：支持英文、数字、中文生僻字、繁体字，特殊符号等
	// auto：自动
	// mix：多语言混排场景中,自动识别混合语言的文本
	// jap：日语
	// kor：韩语
	// spa：西班牙语
	// fre：法语
	// ger：德语
	// por：葡萄牙语
	// vie：越语
	// may：马来语
	// rus：俄语
	// ita：意大利语
	// hol：荷兰语
	// swe：瑞典语
	// fin：芬兰语
	// dan：丹麦语
	// nor：挪威语
	// hun：匈牙利语
	// tha：泰语
	// hi：印地语
	// ara：阿拉伯语
	LanguageType *string `json:"LanguageType,omitnil,omitempty" name:"LanguageType"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否返回单字信息，默认关
	IsWords *bool `json:"IsWords,omitnil,omitempty" name:"IsWords"`
}

type GeneralBasicOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Base64 值。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 保留字段。
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 识别语言类型。
	// 支持自动识别语言类型，同时支持自选语言种类，默认中英文混合(zh)，各种语言均支持与英文混合的文字识别。
	// 可选值：
	// zh：中英混合
	// zh_rare：支持英文、数字、中文生僻字、繁体字，特殊符号等
	// auto：自动
	// mix：多语言混排场景中,自动识别混合语言的文本
	// jap：日语
	// kor：韩语
	// spa：西班牙语
	// fre：法语
	// ger：德语
	// por：葡萄牙语
	// vie：越语
	// may：马来语
	// rus：俄语
	// ita：意大利语
	// hol：荷兰语
	// swe：瑞典语
	// fin：芬兰语
	// dan：丹麦语
	// nor：挪威语
	// hun：匈牙利语
	// tha：泰语
	// hi：印地语
	// ara：阿拉伯语
	LanguageType *string `json:"LanguageType,omitnil,omitempty" name:"LanguageType"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否返回单字信息，默认关
	IsWords *bool `json:"IsWords,omitnil,omitempty" name:"IsWords"`
}

func (r *GeneralBasicOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralBasicOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Scene")
	delete(f, "LanguageType")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "IsWords")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GeneralBasicOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralBasicOCRResponseParams struct {
	// 检测到的文本信息，包括文本行内容、置信度、文本行坐标以及文本行旋转纠正后的坐标，具体内容请点击左侧链接。
	TextDetections []*TextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 检测到的语言类型，目前支持的语言类型参考入参LanguageType说明。
	Language *string `json:"Language,omitnil,omitempty" name:"Language"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	//
	// Deprecated: Angel is deprecated.
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// 图片为PDF时，返回PDF的总页数，默认为0
	PdfPageSize *int64 `json:"PdfPageSize,omitnil,omitempty" name:"PdfPageSize"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GeneralBasicOCRResponse struct {
	*tchttp.BaseResponse
	Response *GeneralBasicOCRResponseParams `json:"Response"`
}

func (r *GeneralBasicOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralBasicOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GeneralCardWarnInfo struct {
	// 是否存在该告警
	IsWarn *bool `json:"IsWarn,omitnil,omitempty" name:"IsWarn"`

	// 风险程度
	RiskConfidence *float64 `json:"RiskConfidence,omitnil,omitempty" name:"RiskConfidence"`

	// 告警位置四点坐标
	Polygon []*Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`
}

// Predefined struct for user
type GeneralEfficientOCRRequestParams struct {
	// 图片的 Base64 值。
	// 要求图片经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 要求图片经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type GeneralEfficientOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 要求图片经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 要求图片经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *GeneralEfficientOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralEfficientOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GeneralEfficientOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralEfficientOCRResponseParams struct {
	// 检测到的文本信息，包括文本行内容、置信度、文本行坐标以及文本行旋转纠正后的坐标，具体内容请点击左侧链接。
	TextDetections []*TextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	//
	// Deprecated: Angel is deprecated.
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GeneralEfficientOCRResponse struct {
	*tchttp.BaseResponse
	Response *GeneralEfficientOCRResponseParams `json:"Response"`
}

func (r *GeneralEfficientOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralEfficientOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralFastOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type GeneralFastOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *GeneralFastOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralFastOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GeneralFastOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralFastOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TextDetections []*TextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 检测到的语言，目前支持的语种范围为：简体中文、繁体中文、英文、日文、韩文。未来将陆续新增对更多语种的支持。
	// 返回结果含义为：zh - 中英混合，jap - 日文，kor - 韩文。
	Language *string `json:"Language,omitnil,omitempty" name:"Language"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// 图片为PDF时，返回PDF的总页数，默认为0
	PdfPageSize *int64 `json:"PdfPageSize,omitnil,omitempty" name:"PdfPageSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GeneralFastOCRResponse struct {
	*tchttp.BaseResponse
	Response *GeneralFastOCRResponseParams `json:"Response"`
}

func (r *GeneralFastOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralFastOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralHandwritingOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 场景字段，默认不用填写。
	// 可选值:only_hw  表示只输出手写体识别结果，过滤印刷体。
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 是否开启单字的四点定位坐标输出，默认值为false。
	EnableWordPolygon *bool `json:"EnableWordPolygon,omitnil,omitempty" name:"EnableWordPolygon"`

	// 文本检测开关，默认值为true。
	// 设置为false表示直接进行单行识别，可适用于识别单行手写体签名场景。
	EnableDetectText *bool `json:"EnableDetectText,omitnil,omitempty" name:"EnableDetectText"`
}

type GeneralHandwritingOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 场景字段，默认不用填写。
	// 可选值:only_hw  表示只输出手写体识别结果，过滤印刷体。
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 是否开启单字的四点定位坐标输出，默认值为false。
	EnableWordPolygon *bool `json:"EnableWordPolygon,omitnil,omitempty" name:"EnableWordPolygon"`

	// 文本检测开关，默认值为true。
	// 设置为false表示直接进行单行识别，可适用于识别单行手写体签名场景。
	EnableDetectText *bool `json:"EnableDetectText,omitnil,omitempty" name:"EnableDetectText"`
}

func (r *GeneralHandwritingOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralHandwritingOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Scene")
	delete(f, "EnableWordPolygon")
	delete(f, "EnableDetectText")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GeneralHandwritingOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GeneralHandwritingOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TextDetections []*TextGeneralHandwriting `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	//
	// Deprecated: Angel is deprecated.
	Angel *float64 `json:"Angel,omitnil,omitempty" name:"Angel"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GeneralHandwritingOCRResponse struct {
	*tchttp.BaseResponse
	Response *GeneralHandwritingOCRResponseParams `json:"Response"`
}

func (r *GeneralHandwritingOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GeneralHandwritingOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GeneralMachineItem struct {
	// 项目名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规格型号
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// 单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 数量
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 单价
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`
}

// Predefined struct for user
type GenerateTextEmbeddingRequestParams struct {
	// <p>选择生成向量的模型（不同模型计费单价不同）。取值：</p><ul><li>0：text-embedding-flash</li><li>1：text-embedding</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>输入文本列表。单次最多 7 条，单条不超过 2000 字符。</p>
	Inputs []*string `json:"Inputs,omitnil,omitempty" name:"Inputs"`

	// <p>文本向量化类型。取值：</p><ul><li>query：查询文本，用于检索场景的查询侧</li><li>document：文档文本，用于检索场景的文档侧</li></ul><p>默认值：document</p>
	TextType *string `json:"TextType,omitnil,omitempty" name:"TextType"`

	// <p>自定义任务指令词，用于指定向量化任务。最大 2000 字符。不传时按 TextType 使用系统默认指令词。</p>
	Instruction *string `json:"Instruction,omitnil,omitempty" name:"Instruction"`
}

type GenerateTextEmbeddingRequest struct {
	*tchttp.BaseRequest
	
	// <p>选择生成向量的模型（不同模型计费单价不同）。取值：</p><ul><li>0：text-embedding-flash</li><li>1：text-embedding</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>输入文本列表。单次最多 7 条，单条不超过 2000 字符。</p>
	Inputs []*string `json:"Inputs,omitnil,omitempty" name:"Inputs"`

	// <p>文本向量化类型。取值：</p><ul><li>query：查询文本，用于检索场景的查询侧</li><li>document：文档文本，用于检索场景的文档侧</li></ul><p>默认值：document</p>
	TextType *string `json:"TextType,omitnil,omitempty" name:"TextType"`

	// <p>自定义任务指令词，用于指定向量化任务。最大 2000 字符。不传时按 TextType 使用系统默认指令词。</p>
	Instruction *string `json:"Instruction,omitnil,omitempty" name:"Instruction"`
}

func (r *GenerateTextEmbeddingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateTextEmbeddingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Inputs")
	delete(f, "TextType")
	delete(f, "Instruction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GenerateTextEmbeddingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateTextEmbeddingResponseParams struct {
	// <p>向量化结果列表。顺序与输入 Inputs 列表一一对应。</p>
	Data []*EmbeddingObject `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>输入 Token 数。</p>
	InputTokens *int64 `json:"InputTokens,omitnil,omitempty" name:"InputTokens"`

	// <p>总 Token 数。</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GenerateTextEmbeddingResponse struct {
	*tchttp.BaseResponse
	Response *GenerateTextEmbeddingResponseParams `json:"Response"`
}

func (r *GenerateTextEmbeddingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateTextEmbeddingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateVLEmbeddingRequestParams struct {
	// <p>选择生成向量的模型。取值：</p><ul><li>0：vl-embedding-4b</li><li>1：vl-embedding-8b</li><li>2：vl-embedding-flash</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>内容类型标识。取值：</p><ul><li>1：文本</li><li>2：图像 URL</li><li>3：视频 URL</li><li>4：图文混合</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>文本内容。仅当 Type 为 1 或 4 时必填，单条文本不超过 2000 字符。</p>
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// <p>图像地址，支持公网 http/https 链接或 base64 内容。仅当 Type 为 2 或 4 时必填。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>视频地址，支持公网 http/https 链接或 base64 内容。仅当 Type 为 3 时必填。</p>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>检索场景，未传入该参数时将自动匹配。取值：</p><ul><li>0：自动匹配</li><li>1：图搜图（找同款、相似图），仅 Type 为 2 或 4 时可用</li><li>2：图文搜图（图 + 问题），仅 Type 为 4 时可用</li><li>3：文搜图（纯文本搜图），仅 Type 为 1 或 4 时可用</li><li>4：文搜视频（纯文本搜视频），仅 Type 为 1 或 4 时可用</li><li>5：图搜视频、图文搜视频，仅 Type 为 2 或 4 时可用</li></ul>
	SearchMode *string `json:"SearchMode,omitnil,omitempty" name:"SearchMode"`
}

type GenerateVLEmbeddingRequest struct {
	*tchttp.BaseRequest
	
	// <p>选择生成向量的模型。取值：</p><ul><li>0：vl-embedding-4b</li><li>1：vl-embedding-8b</li><li>2：vl-embedding-flash</li></ul>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>内容类型标识。取值：</p><ul><li>1：文本</li><li>2：图像 URL</li><li>3：视频 URL</li><li>4：图文混合</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>文本内容。仅当 Type 为 1 或 4 时必填，单条文本不超过 2000 字符。</p>
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// <p>图像地址，支持公网 http/https 链接或 base64 内容。仅当 Type 为 2 或 4 时必填。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>视频地址，支持公网 http/https 链接或 base64 内容。仅当 Type 为 3 时必填。</p>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>检索场景，未传入该参数时将自动匹配。取值：</p><ul><li>0：自动匹配</li><li>1：图搜图（找同款、相似图），仅 Type 为 2 或 4 时可用</li><li>2：图文搜图（图 + 问题），仅 Type 为 4 时可用</li><li>3：文搜图（纯文本搜图），仅 Type 为 1 或 4 时可用</li><li>4：文搜视频（纯文本搜视频），仅 Type 为 1 或 4 时可用</li><li>5：图搜视频、图文搜视频，仅 Type 为 2 或 4 时可用</li></ul>
	SearchMode *string `json:"SearchMode,omitnil,omitempty" name:"SearchMode"`
}

func (r *GenerateVLEmbeddingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateVLEmbeddingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Type")
	delete(f, "Text")
	delete(f, "ImageUrl")
	delete(f, "VideoUrl")
	delete(f, "SearchMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GenerateVLEmbeddingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateVLEmbeddingResponseParams struct {
	// <p>向量化结果列表。单条图文混合输入可能返回多个向量。</p>
	Data []*EmbeddingObject `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>输入 Token 数，多模态场景含图像、视频折算的 Token。</p>
	InputTokens *int64 `json:"InputTokens,omitnil,omitempty" name:"InputTokens"`

	// <p>总 Token 数。</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// <p>输入 token 用量明细，按输入模态拆分，某模态无输入时对应字段为 0。</p>
	InputTokensDetails *InputTokensDetailsObject `json:"InputTokensDetails,omitnil,omitempty" name:"InputTokensDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GenerateVLEmbeddingResponse struct {
	*tchttp.BaseResponse
	Response *GenerateVLEmbeddingResponseParams `json:"Response"`
}

func (r *GenerateVLEmbeddingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateVLEmbeddingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOCRResultRequestParams struct {
	// token值
	OCRToken *string `json:"OCRToken,omitnil,omitempty" name:"OCRToken"`
}

type GetOCRResultRequest struct {
	*tchttp.BaseRequest
	
	// token值
	OCRToken *string `json:"OCRToken,omitnil,omitempty" name:"OCRToken"`
}

func (r *GetOCRResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOCRResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OCRToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetOCRResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOCRResultResponseParams struct {
	// ocr业务类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// ocr结果
	OCRResult *OCRResult `json:"OCRResult,omitnil,omitempty" name:"OCRResult"`

	// requestid 信息
	RequestIdInfos []*RequestIdInfo `json:"RequestIdInfos,omitnil,omitempty" name:"RequestIdInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetOCRResultResponse struct {
	*tchttp.BaseResponse
	Response *GetOCRResultResponseParams `json:"Response"`
}

func (r *GetOCRResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOCRResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOCRTokenRequestParams struct {
	// 业务类型，如身份证识别为IDCardOCR
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 身份证配置信息
	IDCardConfig *IDCardConfig `json:"IDCardConfig,omitnil,omitempty" name:"IDCardConfig"`
}

type GetOCRTokenRequest struct {
	*tchttp.BaseRequest
	
	// 业务类型，如身份证识别为IDCardOCR
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 身份证配置信息
	IDCardConfig *IDCardConfig `json:"IDCardConfig,omitnil,omitempty" name:"IDCardConfig"`
}

func (r *GetOCRTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOCRTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "IDCardConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetOCRTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOCRTokenResponseParams struct {
	// token值
	OCRToken *string `json:"OCRToken,omitnil,omitempty" name:"OCRToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetOCRTokenResponse struct {
	*tchttp.BaseResponse
	Response *GetOCRTokenResponseParams `json:"Response"`
}

func (r *GetOCRTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOCRTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GroupInfo struct {
	// 每一行的元素
	Groups []*LineInfo `json:"Groups,omitnil,omitempty" name:"Groups"`
}

// Predefined struct for user
type HKIDCardOCRRequestParams struct {
	// <p>是否返回人像照片。</p>
	ReturnHeadImage *bool `json:"ReturnHeadImage,omitnil,omitempty" name:"ReturnHeadImage"`

	// <p>是否鉴伪。</p>
	//
	// Deprecated: DetectFake is deprecated.
	DetectFake *bool `json:"DetectFake,omitnil,omitempty" name:"DetectFake"`

	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type HKIDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否返回人像照片。</p>
	ReturnHeadImage *bool `json:"ReturnHeadImage,omitnil,omitempty" name:"ReturnHeadImage"`

	// <p>是否鉴伪。</p>
	DetectFake *bool `json:"DetectFake,omitnil,omitempty" name:"DetectFake"`

	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *HKIDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *HKIDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReturnHeadImage")
	delete(f, "DetectFake")
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "HKIDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type HKIDCardOCRResponseParams struct {
	// <p>中文姓名</p>
	CnName *string `json:"CnName,omitnil,omitempty" name:"CnName"`

	// <p>英文姓名</p>
	EnName *string `json:"EnName,omitnil,omitempty" name:"EnName"`

	// <p>中文姓名对应电码</p>
	TelexCode *string `json:"TelexCode,omitnil,omitempty" name:"TelexCode"`

	// <p>性别 ：“男M”或“女F”</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>出生日期</p>
	Birthday *string `json:"Birthday,omitnil,omitempty" name:"Birthday"`

	// <p>永久性居民身份证。<br>0：非永久；<br>1：永久；<br>-1：未知。</p>
	Permanent *int64 `json:"Permanent,omitnil,omitempty" name:"Permanent"`

	// <p>身份证号码</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>证件符号，出生日期下的符号，例如&quot;***AZ&quot;</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>首次签发日期</p>
	FirstIssueDate *string `json:"FirstIssueDate,omitnil,omitempty" name:"FirstIssueDate"`

	// <p>最近领用日期</p>
	CurrentIssueDate *string `json:"CurrentIssueDate,omitnil,omitempty" name:"CurrentIssueDate"`

	// <p>真假判断。<br>0：无法判断（图像模糊、不完整、反光、过暗等导致无法判断）；<br>1：假；<br>2：真。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: FakeDetectResult is deprecated.
	FakeDetectResult *int64 `json:"FakeDetectResult,omitnil,omitempty" name:"FakeDetectResult"`

	// <p>Base64编码的证件左侧人像大图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HeadImage *string `json:"HeadImage,omitnil,omitempty" name:"HeadImage"`

	// <p>Base64编码的证件右侧人像小图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SmallHeadImage *string `json:"SmallHeadImage,omitnil,omitempty" name:"SmallHeadImage"`

	// <p>该字段已废弃， 将固定返回空数组，不建议使用。</p>
	//
	// Deprecated: WarningCode is deprecated.
	WarningCode []*int64 `json:"WarningCode,omitnil,omitempty" name:"WarningCode"`

	// <p>该字段仅对国际站请求起作用，国内站该字段将固定返回空数组。国际站告警码如下：    告警码-9101 证件边框不完整告警-9102 证件复印件告警-9103 证件翻拍告警-9104 证件PS告警-9107 证件反光告警-9108 证件模糊告警-9109 告警能力未开通</p>
	WarnCardInfos []*int64 `json:"WarnCardInfos,omitnil,omitempty" name:"WarnCardInfos"`

	// <p>证件透明视窗内的文本信息</p>
	WindowEmbeddedText *string `json:"WindowEmbeddedText,omitnil,omitempty" name:"WindowEmbeddedText"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type HKIDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *HKIDCardOCRResponseParams `json:"Response"`
}

func (r *HKIDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *HKIDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type HandwritingEssayOCRRequestParams struct {
	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为前3页。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 配置id支持：
	// ArticleRecognize -- 手写中文作文模板
	// ArticleRecognizeEng -- 手写英文作文模板
	// 默认：ArticleRecognize
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 模板的单个属性配置
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`
}

type HandwritingEssayOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为前3页。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 配置id支持：
	// ArticleRecognize -- 手写中文作文模板
	// ArticleRecognizeEng -- 手写英文作文模板
	// 默认：ArticleRecognize
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// 模板的单个属性配置
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`
}

func (r *HandwritingEssayOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *HandwritingEssayOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "PdfPageNumber")
	delete(f, "ConfigId")
	delete(f, "Scene")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "HandwritingEssayOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type HandwritingEssayOCRResponseParams struct {
	// 图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 还原文本信息
	WordList []*WordItem `json:"WordList,omitnil,omitempty" name:"WordList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type HandwritingEssayOCRResponse struct {
	*tchttp.BaseResponse
	Response *HandwritingEssayOCRResponseParams `json:"Response"`
}

func (r *HandwritingEssayOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *HandwritingEssayOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type IDCardConfig struct {
	// 复印件告警，默认为false
	CopyWarn *bool `json:"CopyWarn,omitnil,omitempty" name:"CopyWarn"`

	// 边框和框内遮挡告警，默认为false
	BorderCheckWarn *bool `json:"BorderCheckWarn,omitnil,omitempty" name:"BorderCheckWarn"`

	// 翻拍告警，默认为false
	ReshootWarn *bool `json:"ReshootWarn,omitnil,omitempty" name:"ReshootWarn"`

	// 疑似存在PS痕迹告警，默认为false
	DetectPsWarn *bool `json:"DetectPsWarn,omitnil,omitempty" name:"DetectPsWarn"`

	// 临时身份证告警，默认为false
	TempIdWarn *bool `json:"TempIdWarn,omitnil,omitempty" name:"TempIdWarn"`

	// 身份证有效日期不合法告警，默认为false
	InvalidDateWarn *bool `json:"InvalidDateWarn,omitnil,omitempty" name:"InvalidDateWarn"`

	// 是否开启反光检测，默认为false
	ReflectWarn *bool `json:"ReflectWarn,omitnil,omitempty" name:"ReflectWarn"`

	// 是否开启头像剪切
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

type IDCardInfo struct {
	// 姓名（人像面）
	Name *ContentInfo `json:"Name,omitnil,omitempty" name:"Name"`

	// 性别（人像面）
	Sex *ContentInfo `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 民族（人像面）
	Nation *ContentInfo `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 出生日期（人像面）
	Birth *ContentInfo `json:"Birth,omitnil,omitempty" name:"Birth"`

	// 地址（人像面）
	Address *ContentInfo `json:"Address,omitnil,omitempty" name:"Address"`

	// 公民身份号码（人像面）
	IdNum *ContentInfo `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 发证机关（国徽面）
	Authority *ContentInfo `json:"Authority,omitnil,omitempty" name:"Authority"`

	// 证件有效期（国徽面）
	ValidDate *ContentInfo `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// WarnInfos，告警信息
	WarnInfos *CardWarnInfo `json:"WarnInfos,omitnil,omitempty" name:"WarnInfos"`

	// IdCard，裁剪后身份证照片的base64编码，请求 EnableCropImage 时返回；
	CardImage *ContentInfo `json:"CardImage,omitnil,omitempty" name:"CardImage"`

	// Portrait，身份证头像照片的base64编码，请求 EnablePortrait 时返回；
	PortraitImage *ContentInfo `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`
}

type IDCardInfoResult struct {
	// 警告代码
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarnCodes []*int64 `json:"WarnCodes,omitnil,omitempty" name:"WarnCodes"`

	// 地址（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 发证机关（国徽面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Authority *string `json:"Authority,omitnil,omitempty" name:"Authority"`

	// 出生日期（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Birth *string `json:"Birth,omitnil,omitempty" name:"Birth"`

	// 身份证号（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 名字（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 民族（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 性别（人像面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 证件有效期（国徽面）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// 请求的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// 错误码
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// 错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 原图地址
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 身份证头像照片的地址（人像面）
	PortraitUrl *string `json:"PortraitUrl,omitnil,omitempty" name:"PortraitUrl"`

	// 整型错误码
	IntErrorCode *int64 `json:"IntErrorCode,omitnil,omitempty" name:"IntErrorCode"`
}

// Predefined struct for user
type IDCardOCRRequestParams struct {
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT：身份证有照片的一面（人像面），<br>BACK：身份证有国徽的一面（国徽面），<br>该参数如果不填，将为您自动判断身份证正反面。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// <p>以下可选字段均为bool 类型，默认false：<br>CropIdCard，身份证照片裁剪（去掉证件外多余的边缘、自动矫正拍摄角度）<br>CropPortrait，人像照片裁剪（自动抠取身份证头像区域）<br>CopyWarn，复印件告警<br>BorderCheckWarn，边框不完整和框内遮挡告警<br>ReshootWarn，屏幕翻拍告警<br>DetectPsWarn，疑似存在PS痕迹告警（CardWarnType参数为 Advanced时同时开启电子身份证、水印告警）<br>TempIdWarn，临时身份证告警<br>InvalidDateWarn，身份证有效日期不合法告警<br>Quality，图片质量分数（评价图片的模糊程度）<br>MultiCardDetect，是否开启正反面同框识别（仅支持二代身份证正反页同框识别或临时身份证正反页同框识别）<br>ReflectWarn，是否开启反光检测<br>KeyCheck，是否开启字段名称（Key）的完整性及反光检测<br>ValueCheck，是否开启字段值（Value）的完整性及反光检测<br>SDK 设置方式参考：Config = Json.stringify({&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true})<br>API 3.0 Explorer 设置方式参考：Config = {&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true}</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>默认值为true，打开识别结果纠正开关。开关开启后，身份证号、出生日期、性别，三个字段会进行矫正补齐，统一结果输出；若关闭此开关，以上三个字段不会进行矫正补齐，保持原始识别结果输出，若原图出现篡改情况，这三个字段的识别结果可能会不统一。</p>
	EnableRecognitionRectify *bool `json:"EnableRecognitionRectify,omitnil,omitempty" name:"EnableRecognitionRectify"`

	// <p>默认值为false。</p><p>此开关需要在反光检测开关开启下才会生效（即此开关生效的前提是config入参里的&quot;ReflectWarn&quot;:true），若EnableReflectDetail设置为true，则会返回反光点覆盖区域详情。反光点覆盖区域详情分为四部分：人像照片位置、国徽位置、识别字段位置、其他位置。一个反光点允许覆盖多个区域，且一张图片可能存在多个反光点。</p>
	EnableReflectDetail *bool `json:"EnableReflectDetail,omitnil,omitempty" name:"EnableReflectDetail"`

	// <p>用于控制是否开启日期校验，默认值为true，打开会进行日期校验。</p>
	//
	// Deprecated: EnableDateVerify is deprecated.
	EnableDateVerify *bool `json:"EnableDateVerify,omitnil,omitempty" name:"EnableDateVerify"`

	// <p>告警类型</p><p>枚举值：</p><ul><li>Basic： 使用基础卡证告警能力（含基础PS告警）</li><li>Advanced： 开启进阶PS告警能力，PS告警效果更佳但需要更长耗时</li></ul><p>默认值：Basic</p>
	CardWarnType *string `json:"CardWarnType,omitnil,omitempty" name:"CardWarnType"`
}

type IDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT：身份证有照片的一面（人像面），<br>BACK：身份证有国徽的一面（国徽面），<br>该参数如果不填，将为您自动判断身份证正反面。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// <p>以下可选字段均为bool 类型，默认false：<br>CropIdCard，身份证照片裁剪（去掉证件外多余的边缘、自动矫正拍摄角度）<br>CropPortrait，人像照片裁剪（自动抠取身份证头像区域）<br>CopyWarn，复印件告警<br>BorderCheckWarn，边框不完整和框内遮挡告警<br>ReshootWarn，屏幕翻拍告警<br>DetectPsWarn，疑似存在PS痕迹告警（CardWarnType参数为 Advanced时同时开启电子身份证、水印告警）<br>TempIdWarn，临时身份证告警<br>InvalidDateWarn，身份证有效日期不合法告警<br>Quality，图片质量分数（评价图片的模糊程度）<br>MultiCardDetect，是否开启正反面同框识别（仅支持二代身份证正反页同框识别或临时身份证正反页同框识别）<br>ReflectWarn，是否开启反光检测<br>KeyCheck，是否开启字段名称（Key）的完整性及反光检测<br>ValueCheck，是否开启字段值（Value）的完整性及反光检测<br>SDK 设置方式参考：Config = Json.stringify({&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true})<br>API 3.0 Explorer 设置方式参考：Config = {&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true}</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>默认值为true，打开识别结果纠正开关。开关开启后，身份证号、出生日期、性别，三个字段会进行矫正补齐，统一结果输出；若关闭此开关，以上三个字段不会进行矫正补齐，保持原始识别结果输出，若原图出现篡改情况，这三个字段的识别结果可能会不统一。</p>
	EnableRecognitionRectify *bool `json:"EnableRecognitionRectify,omitnil,omitempty" name:"EnableRecognitionRectify"`

	// <p>默认值为false。</p><p>此开关需要在反光检测开关开启下才会生效（即此开关生效的前提是config入参里的&quot;ReflectWarn&quot;:true），若EnableReflectDetail设置为true，则会返回反光点覆盖区域详情。反光点覆盖区域详情分为四部分：人像照片位置、国徽位置、识别字段位置、其他位置。一个反光点允许覆盖多个区域，且一张图片可能存在多个反光点。</p>
	EnableReflectDetail *bool `json:"EnableReflectDetail,omitnil,omitempty" name:"EnableReflectDetail"`

	// <p>用于控制是否开启日期校验，默认值为true，打开会进行日期校验。</p>
	EnableDateVerify *bool `json:"EnableDateVerify,omitnil,omitempty" name:"EnableDateVerify"`

	// <p>告警类型</p><p>枚举值：</p><ul><li>Basic： 使用基础卡证告警能力（含基础PS告警）</li><li>Advanced： 开启进阶PS告警能力，PS告警效果更佳但需要更长耗时</li></ul><p>默认值：Basic</p>
	CardWarnType *string `json:"CardWarnType,omitnil,omitempty" name:"CardWarnType"`
}

func (r *IDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CardSide")
	delete(f, "Config")
	delete(f, "EnableRecognitionRectify")
	delete(f, "EnableReflectDetail")
	delete(f, "EnableDateVerify")
	delete(f, "CardWarnType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IDCardOCRResponseParams struct {
	// <p>姓名（人像面）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>性别（人像面）</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>民族（人像面）</p>
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// <p>出生日期（人像面）</p>
	Birth *string `json:"Birth,omitnil,omitempty" name:"Birth"`

	// <p>地址（人像面）</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>身份证号（人像面）</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>发证机关（国徽面）</p>
	Authority *string `json:"Authority,omitnil,omitempty" name:"Authority"`

	// <p>证件有效期（国徽面）</p>
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// <p>扩展信息，不请求则不返回，具体输入参考示例3和示例4。<br>IdCard，裁剪后身份证照片的base64编码，请求 Config.CropIdCard 时返回；<br>Portrait，身份证头像照片的base64编码，请求 Config.CropPortrait 时返回；<br>Quality，图片质量分数，请求 Config.Quality 时返回（取值范围：0 ~ 100，分数越低越模糊，建议阈值≥50）;<br>BorderCodeValue，身份证边框不完整告警阈值分数，请求 Config.BorderCheckWarn时返回（取值范围：0 ~ 100，分数越低边框遮挡可能性越低，建议阈值≤50）;<br>IsKeyValid， 字段名称（Key）的聚合检测结果，请求 Config.KeyCheck 时返回，所有字段名称均完整且无反光时返回true，否则返回false；<br>IsValueValid，字段值（Value）的聚合检测结果，请求 Config.ValueCheck 时返回，所有字段值均完整且无反光时返回true，否则返回false；<br>WarnInfos，告警信息，Code 告警码列表和释义：<br>-9109 身份证有效日期不合法告警，<br>-9101 身份证边框不完整告警，<br>-9102 身份证复印件告警（黑白及彩色复印件）,<br>-9108 身份证复印件告警（仅黑白复印件），<br>-9103 身份证翻拍告警，<br>-9105 身份证框内遮挡告警，<br>-9104 临时身份证告警，<br>-9106 身份证疑似存在PS痕迹告警，<br>-9107 身份证反光告警，<br>-9110 电子身份证告警（仅CardWarnType参数为Advanced时），<br>-9111 水印告警</p>
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// <p>反光点覆盖区域详情结果，具体内容请点击左侧链接</p>
	ReflectDetailInfos []*ReflectDetailInfo `json:"ReflectDetailInfos,omitnil,omitempty" name:"ReflectDetailInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *IDCardOCRResponseParams `json:"Response"`
}

func (r *IDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type IDCardResult struct {
	// 正面结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Front *IDCardInfoResult `json:"Front,omitnil,omitempty" name:"Front"`

	// 反面结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Back *IDCardInfoResult `json:"Back,omitnil,omitempty" name:"Back"`
}

type ImageCoordinates struct {
	// <p>头像左上角横坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	X *int64 `json:"X,omitnil,omitempty" name:"X"`

	// <p>头像左上角纵坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Y *int64 `json:"Y,omitnil,omitempty" name:"Y"`

	// <p>头像框宽度</p><p>单位：px</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>头像框高度</p><p>单位：px</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`
}

// Predefined struct for user
type ImageEnhancementRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 默认为空，ReturnImage的取值以及含义如下：
	// “preprocess”: 返回预处理后的图片数据
	// “origin”：返回原图片数据
	// " ":不返回图片数据
	ReturnImage *string `json:"ReturnImage,omitnil,omitempty" name:"ReturnImage"`

	// 默认值为1，指定图像增强方法：
	// 1：切边增强
	// 2：弯曲矫正
	// 202：黑白模式
	// 204：提亮模式
	// 205：灰度模式
	// 207：省墨模式
	// 208：文字锐化（适合非彩色图片）
	// 300:自动增强（自动从301～304选择任务类型）
	// 301：去摩尔纹
	// 302：去除阴影
	// 303：去除模糊 
	// 304：去除过曝
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`
}

type ImageEnhancementRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 默认为空，ReturnImage的取值以及含义如下：
	// “preprocess”: 返回预处理后的图片数据
	// “origin”：返回原图片数据
	// " ":不返回图片数据
	ReturnImage *string `json:"ReturnImage,omitnil,omitempty" name:"ReturnImage"`

	// 默认值为1，指定图像增强方法：
	// 1：切边增强
	// 2：弯曲矫正
	// 202：黑白模式
	// 204：提亮模式
	// 205：灰度模式
	// 207：省墨模式
	// 208：文字锐化（适合非彩色图片）
	// 300:自动增强（自动从301～304选择任务类型）
	// 301：去摩尔纹
	// 302：去除阴影
	// 303：去除模糊 
	// 304：去除过曝
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`
}

func (r *ImageEnhancementRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImageEnhancementRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "ReturnImage")
	delete(f, "TaskType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImageEnhancementRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImageEnhancementResponseParams struct {
	// 图片数据标识：
	// “origin”：原图
	// “preprocess”:预处理后的图
	ImageTag *string `json:"ImageTag,omitnil,omitempty" name:"ImageTag"`

	// 图片数据，返回预处理后图像或原图像base64字符
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImageEnhancementResponse struct {
	*tchttp.BaseResponse
	Response *ImageEnhancementResponseParams `json:"Response"`
}

func (r *ImageEnhancementResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImageEnhancementResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ImageSize struct {
	// 图片的宽，单位像素
	// 注意：此字段可能返回 null，表示取不到有效值。
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// 图片的高，单位像素
	// 注意：此字段可能返回 null，表示取不到有效值。
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`
}

type InputTokensDetailsObject struct {
	// <p>文本输入消耗的 token 数。</p>
	TextTokens *int64 `json:"TextTokens,omitnil,omitempty" name:"TextTokens"`

	// <p>图片输入消耗的 token 数。</p>
	ImageTokens *int64 `json:"ImageTokens,omitnil,omitempty" name:"ImageTokens"`

	// <p>视频输入消耗的 token 数。</p>
	VideoTokens *int64 `json:"VideoTokens,omitnil,omitempty" name:"VideoTokens"`
}

type InvoiceDetectInfo struct {
	// 识别出的图片在混贴票据图片中的旋转角度。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 识别出的图片所属的票据类型。
	// -1：未知类型
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 4：客运限额发票
	// 5：机票行程单
	// 6：酒店账单
	// 7：完税证明
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票 ）
	// 12：购车发票
	// 13：过路过桥费发票
	// 14：购物小票
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 识别出的图片在混贴票据图片中的位置信息。与Angel结合可以得出原图位置，组成RotatedRect((X+0.5\*Width,Y+0.5\*Height), (Width, Height), Angle)，详情可参考OpenCV文档。
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`

	// 入参 ReturnImage 为 True 时返回 Base64 编码后的图片。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`
}

type InvoiceItem struct {
	// 识别结果。
	// OK：表示识别成功；FailedOperation.UnsupportedInvoice：表示不支持识别；
	// FailedOperation.UnKnowError：表示识别失败；
	// 其它错误码见各个票据接口的定义。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 识别出的图片所属的票据类型。
	// -1：未知类型
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	// 17：医疗发票
	// 18：完税凭证
	// 19：海关缴款书
	// 20：银行回单
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 该发票在原图片中的四点坐标。
	Polygon *Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 识别出切图后各图片的旋转角度。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 识别到的内容。
	SingleInvoiceInfos *SingleInvoiceItem `json:"SingleInvoiceInfos,omitnil,omitempty" name:"SingleInvoiceInfos"`

	// 发票处于识别图片或PDF文件中的页码，默认从1开始。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 发票详细类型，详见票据识别（高级版）接口文档说明中 SubType 返回值说明
	SubType *string `json:"SubType,omitnil,omitempty" name:"SubType"`

	// 发票类型描述，详见票据识别（高级版）接口文档说明中 TypeDescription  返回值说明
	TypeDescription *string `json:"TypeDescription,omitnil,omitempty" name:"TypeDescription"`

	// 切割单图文件，Base64编码后的切图后的图片文件，开启 EnableCutImage 后进行返回
	CutImage *string `json:"CutImage,omitnil,omitempty" name:"CutImage"`

	// 发票详细类型描述，详见上方 SubType 返回值说明
	SubTypeDescription *string `json:"SubTypeDescription,omitnil,omitempty" name:"SubTypeDescription"`

	// 该发票中所有字段坐标信息。包括字段英文名称、字段值所在位置四点坐标、字段所属行号，具体内容请点击左侧链接。
	// 字段在原始图的坐标可以根据Polygon转换得出。
	ItemPolygon []*ItemPolygonInfo `json:"ItemPolygon,omitnil,omitempty" name:"ItemPolygon"`

	// 二维码数据。
	QRCode *string `json:"QRCode,omitnil,omitempty" name:"QRCode"`

	// 印章信息
	InvoiceSealInfo *InvoiceSealInfo `json:"InvoiceSealInfo,omitnil,omitempty" name:"InvoiceSealInfo"`
}

type InvoiceSealInfo struct {
	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *string `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 是否有监制印章（0：没有，1：有）
	SupervisionSealMark *string `json:"SupervisionSealMark,omitnil,omitempty" name:"SupervisionSealMark"`

	// 公司印章信息
	CompanySealMarkInfo []*string `json:"CompanySealMarkInfo,omitnil,omitempty" name:"CompanySealMarkInfo"`

	// 监制印章信息
	SupervisionSealMarkInfo []*string `json:"SupervisionSealMarkInfo,omitnil,omitempty" name:"SupervisionSealMarkInfo"`
}

type ItemCoord struct {
	// <p>左上角x。</p>
	X *int64 `json:"X,omitnil,omitempty" name:"X"`

	// <p>左上角y。</p>
	Y *int64 `json:"Y,omitnil,omitempty" name:"Y"`

	// <p>宽width。</p><p>单位：px</p>
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>高height。</p><p>单位：px</p>
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`
}

type ItemInfo struct {
	// <p>key信息组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *Key `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Value信息组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *Value `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>返回这个字段是否比对审核通过</p><p>默认值：false</p>
	AuditResult *bool `json:"AuditResult,omitnil,omitempty" name:"AuditResult"`
}

type ItemNames struct {
	// <p>自定义抽取功能需返回的字段名称。</p>
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// <p>默认 0；0表示kv对  1表示 表格字段。</p>
	KeyType *int64 `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// <p>抽取字段的描述内容。</p>
	KeyPrompt *string `json:"KeyPrompt,omitnil,omitempty" name:"KeyPrompt"`

	// <p>自定义字段对应期望的值内容（这个一般需要对字段审核比对才需要输入）。</p>
	KeyExpectedValue *string `json:"KeyExpectedValue,omitnil,omitempty" name:"KeyExpectedValue"`

	// <p>自定义字段审核比对的规则prompt。</p><p>比如keyname是姓名，KeyExpectedValue 张三，KeyAuditPrompt设置为“字符需要完全匹配则审核返回正确”/“字符匹配90%就审核返回正确”</p>
	KeyAuditPrompt *string `json:"KeyAuditPrompt,omitnil,omitempty" name:"KeyAuditPrompt"`
}

type ItemPolygonInfo struct {
	// 发票的英文字段名称（如Title）
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 字段值所在位置的四点坐标
	Polygon *Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 字段属于第几行，用于相同字段的排版，如发票明细表格项目，普通字段使用默认值为-1，表示无列排版。
	Row *int64 `json:"Row,omitnil,omitempty" name:"Row"`
}

type Key struct {
	// 自动识别的字段名称
	AutoName *string `json:"AutoName,omitnil,omitempty" name:"AutoName"`

	// 定义的字段名称（传key的名称）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`
}

type LicensePlateInfo struct {
	// <p>识别出的车牌号码。</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>置信度，0 - 100 之间。</p>
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// <p>文本行在原图片中的像素坐标框。</p>
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`

	// <p>识别出的车牌颜色，目前支持颜色包括 “白”、“黑”、“蓝”、“绿“、“黄”、“黄绿”、“临牌”、“喷漆”、“其它”。</p>
	Color *string `json:"Color,omitnil,omitempty" name:"Color"`

	// <p>车牌类别， 如： 标准实体车牌、非标准实体车牌、临牌、喷漆车牌</p>
	LicensePlateCategory *string `json:"LicensePlateCategory,omitnil,omitempty" name:"LicensePlateCategory"`
}

// Predefined struct for user
type LicensePlateOCRRequestParams struct {
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type LicensePlateOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *LicensePlateOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LicensePlateOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "LicensePlateOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type LicensePlateOCRResponseParams struct {
	// <p>识别出的车牌号码。</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>置信度，0 - 100 之间。</p>
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// <p>文本行在原图片中的像素坐标框。</p>
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`

	// <p>识别出的车牌颜色，目前支持颜色包括 “白”、“黑”、“蓝”、“绿”、“黄”、“黄绿”、“临牌”、“喷漆”、“其它”。</p>
	Color *string `json:"Color,omitnil,omitempty" name:"Color"`

	// <p>全部车牌信息。</p>
	LicensePlateInfos []*LicensePlateInfo `json:"LicensePlateInfos,omitnil,omitempty" name:"LicensePlateInfos"`

	// <p>车牌类别， 如： 标准实体车牌、非标准实体车牌、临牌，喷漆车牌  示例值：实体车牌</p>
	LicensePlateCategory *string `json:"LicensePlateCategory,omitnil,omitempty" name:"LicensePlateCategory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type LicensePlateOCRResponse struct {
	*tchttp.BaseResponse
	Response *LicensePlateOCRResponseParams `json:"Response"`
}

func (r *LicensePlateOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LicensePlateOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type LineInfo struct {
	// 每行的一个元素
	Lines []*ItemInfo `json:"Lines,omitnil,omitempty" name:"Lines"`
}

type ListInfo struct {
	// <p>推理任务的完整提示词。注：仅当QueryType=1/2/3时有效，否则返回为null。</p>
	QueryInfo *string `json:"QueryInfo,omitnil,omitempty" name:"QueryInfo"`

	// <p>根据QueryType对应任务的返回内容。注：仅当QueryType=1/2/3时有效，其他情况为null。</p>
	Answer *string `json:"Answer,omitnil,omitempty" name:"Answer"`

	// <p>结构化提取结果。注：仅当QueryType=4时有效，否则返回null。</p>
	ExtractFields []*FieldsInfo `json:"ExtractFields,omitnil,omitempty" name:"ExtractFields"`

	// <p>检测到的文本信息，包括内容、坐标以及旋转纠正后的坐标等，具体内容请参见 TextDetection。注：仅当QueryType=0时TextDetections不为空，否则返回null。</p>
	TextDetections []*TextDetection `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`
}

// Predefined struct for user
type MLIDCardOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 卡证背面图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	BackImageBase64 *string `json:"BackImageBase64,omitnil,omitempty" name:"BackImageBase64"`

	// 图片的 Url 地址。( 中国地区之外不支持这个字段 )支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 卡证背面图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	BackImageUrl *string `json:"BackImageUrl,omitnil,omitempty" name:"BackImageUrl"`

	// 是否返回图片，默认false
	RetImage *bool `json:"RetImage,omitnil,omitempty" name:"RetImage"`
}

type MLIDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 卡证背面图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	BackImageBase64 *string `json:"BackImageBase64,omitnil,omitempty" name:"BackImageBase64"`

	// 图片的 Url 地址。( 中国地区之外不支持这个字段 )支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 卡证背面图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	BackImageUrl *string `json:"BackImageUrl,omitnil,omitempty" name:"BackImageUrl"`

	// 是否返回图片，默认false
	RetImage *bool `json:"RetImage,omitnil,omitempty" name:"RetImage"`
}

func (r *MLIDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MLIDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "BackImageBase64")
	delete(f, "ImageUrl")
	delete(f, "BackImageUrl")
	delete(f, "RetImage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MLIDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MLIDCardOCRResponseParams struct {
	// 身份证号
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 地址
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 性别
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 该字段已废弃， 将固定返回空数组，不建议使用。
	//
	// Deprecated: Warn is deprecated.
	Warn []*int64 `json:"Warn,omitnil,omitempty" name:"Warn"`

	// 证件图片
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// 该字段已废弃， 将固定返回"1"，不建议使用。
	//
	// Deprecated: AdvancedInfo is deprecated.
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 证件类型
	// MyKad  身份证
	// MyPR    永居证
	// MyTentera   军官证
	// MyKAS    临时身份证
	// POLIS  警察证
	// IKAD   劳工证
	// MyKid 儿童卡
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 出生日期（目前该字段仅支持IKAD劳工证、MyKad 身份证）
	Birthday *string `json:"Birthday,omitnil,omitempty" name:"Birthday"`

	// 马来身份证背面号码
	MyKadNumber *string `json:"MyKadNumber,omitnil,omitempty" name:"MyKadNumber"`

	// 告警码
	// -9101 证件边框不完整告警
	// -9102 证件复印件告警
	// -9103 证件翻拍告警
	// -9104 证件PS告警
	// -9107 证件反光告警
	// -9108 证件模糊告警
	// -9109 告警能力未开通
	WarnCardInfos []*int64 `json:"WarnCardInfos,omitnil,omitempty" name:"WarnCardInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MLIDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *MLIDCardOCRResponseParams `json:"Response"`
}

func (r *MLIDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MLIDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MLIDPassportOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否返回图片，默认false
	RetImage *bool `json:"RetImage,omitnil,omitempty" name:"RetImage"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type MLIDPassportOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否返回图片，默认false
	RetImage *bool `json:"RetImage,omitnil,omitempty" name:"RetImage"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *MLIDPassportOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MLIDPassportOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "RetImage")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MLIDPassportOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MLIDPassportOCRResponseParams struct {
	// 护照ID（机读码区的解析结果）
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 姓名（机读码区的解析结果）
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 出生日期（机读码区的解析结果）
	DateOfBirth *string `json:"DateOfBirth,omitnil,omitempty" name:"DateOfBirth"`

	// 性别（F女，M男）（机读码区的解析结果）
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 有效期（机读码区的解析结果）
	DateOfExpiration *string `json:"DateOfExpiration,omitnil,omitempty" name:"DateOfExpiration"`

	// 发行国（机读码区的解析结果）
	IssuingCountry *string `json:"IssuingCountry,omitnil,omitempty" name:"IssuingCountry"`

	// 国家地区代码（机读码区的解析结果）
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// 该字段已废弃， 将固定返回空数组，不建议使用。
	//
	// Deprecated: Warn is deprecated.
	Warn []*int64 `json:"Warn,omitnil,omitempty" name:"Warn"`

	// 证件中的人像图片base64
	Image *string `json:"Image,omitnil,omitempty" name:"Image"`

	// 该字段已废弃， 将固定返回"1"，不建议使用。
	//
	// Deprecated: AdvancedInfo is deprecated.
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 最下方第一行 MRZ Code 序列
	CodeSet *string `json:"CodeSet,omitnil,omitempty" name:"CodeSet"`

	// 最下方第二行 MRZ Code 序列
	CodeCrc *string `json:"CodeCrc,omitnil,omitempty" name:"CodeCrc"`

	// 姓（机读码区的解析结果）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Surname *string `json:"Surname,omitnil,omitempty" name:"Surname"`

	// 名（机读码区的解析结果）
	// 注意：此字段可能返回 null，表示取不到有效值。
	GivenName *string `json:"GivenName,omitnil,omitempty" name:"GivenName"`

	// 类型（机读码区的解析结果）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 信息区证件内容
	PassportRecognizeInfos *PassportRecognizeInfos `json:"PassportRecognizeInfos,omitnil,omitempty" name:"PassportRecognizeInfos"`

	// 该字段仅对国际站请求起作用，国内站该字段将固定返回空数组。国际站告警码如下：  告警码-9101 证件边框不完整告警-9102 证件复印件告警-9103 证件翻拍告警-9104 证件PS告警-9107 证件反光告警-9108 证件模糊告警-9109 告警能力未开通
	WarnCardInfos []*int64 `json:"WarnCardInfos,omitnil,omitempty" name:"WarnCardInfos"`

	// 输入图片中的卡证数量（仅请求曼谷地域[ap-bangkok]返回）
	CardCount *int64 `json:"CardCount,omitnil,omitempty" name:"CardCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MLIDPassportOCRResponse struct {
	*tchttp.BaseResponse
	Response *MLIDPassportOCRResponseParams `json:"Response"`
}

func (r *MLIDPassportOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MLIDPassportOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MachinePrintedInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 校验码
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 密码区
	Ciphertext *string `json:"Ciphertext,omitnil,omitempty" name:"Ciphertext"`

	// 种类
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 税前金额
	PretaxAmount *string `json:"PretaxAmount,omitnil,omitempty" name:"PretaxAmount"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 合计税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 行业分类
	IndustryClass *string `json:"IndustryClass,omitnil,omitempty" name:"IndustryClass"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方纳税人识别号
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 销售方地址电话
	SellerAddrTel *string `json:"SellerAddrTel,omitnil,omitempty" name:"SellerAddrTel"`

	// 销售方银行账号
	SellerBankAccount *string `json:"SellerBankAccount,omitnil,omitempty" name:"SellerBankAccount"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 购买方地址电话
	BuyerAddrTel *string `json:"BuyerAddrTel,omitnil,omitempty" name:"BuyerAddrTel"`

	// 购买方银行账号
	BuyerBankAccount *string `json:"BuyerBankAccount,omitnil,omitempty" name:"BuyerBankAccount"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 是否为浙江/广东通用机打发票（0：没有，1：有）
	ElectronicMark *int64 `json:"ElectronicMark,omitnil,omitempty" name:"ElectronicMark"`

	// 开票人
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 收款人
	Receiptor *string `json:"Receiptor,omitnil,omitempty" name:"Receiptor"`

	// 复核人
	Reviewer *string `json:"Reviewer,omitnil,omitempty" name:"Reviewer"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 经办人支付信息
	PaymentInfo *string `json:"PaymentInfo,omitnil,omitempty" name:"PaymentInfo"`

	// 经办人取票用户
	TicketPickupUser *string `json:"TicketPickupUser,omitnil,omitempty" name:"TicketPickupUser"`

	// 经办人商户号
	MerchantNumber *string `json:"MerchantNumber,omitnil,omitempty" name:"MerchantNumber"`

	// 经办人订单号
	OrderNumber *string `json:"OrderNumber,omitnil,omitempty" name:"OrderNumber"`

	// 条目
	GeneralMachineItems []*GeneralMachineItem `json:"GeneralMachineItems,omitnil,omitempty" name:"GeneralMachineItems"`
}

// Predefined struct for user
type MainlandPermitOCRRequestParams struct {
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回头像。默认不返回。</p>
	RetProfile *bool `json:"RetProfile,omitnil,omitempty" name:"RetProfile"`

	// <p>图片正反面<br>FRONT：正面<br>BACK：反面 （仅支持来往内地通行证反面识别，不支持港澳台通行证反面识别）<br>默认为FRONT</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`
}

type MainlandPermitOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回头像。默认不返回。</p>
	RetProfile *bool `json:"RetProfile,omitnil,omitempty" name:"RetProfile"`

	// <p>图片正反面<br>FRONT：正面<br>BACK：反面 （仅支持来往内地通行证反面识别，不支持港澳台通行证反面识别）<br>默认为FRONT</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`
}

func (r *MainlandPermitOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MainlandPermitOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "RetProfile")
	delete(f, "CardSide")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MainlandPermitOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MainlandPermitOCRResponseParams struct {
	// <p>中文姓名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>英文姓名</p>
	EnglishName *string `json:"EnglishName,omitnil,omitempty" name:"EnglishName"`

	// <p>性别</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>出生日期</p>
	Birthday *string `json:"Birthday,omitnil,omitempty" name:"Birthday"`

	// <p>签发机关</p>
	IssueAuthority *string `json:"IssueAuthority,omitnil,omitempty" name:"IssueAuthority"`

	// <p>有效期限</p>
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// <p>证件号</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>签发地点</p>
	IssueAddress *string `json:"IssueAddress,omitnil,omitempty" name:"IssueAddress"`

	// <p>签发次数</p>
	IssueNumber *string `json:"IssueNumber,omitnil,omitempty" name:"IssueNumber"`

	// <p>证件类别， 如：台湾居民来往大陆通行证、港澳居民来往内地通行证、往来港澳通行证。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>RetProfile为True时返回头像字段， Base64编码</p>
	Profile *string `json:"Profile,omitnil,omitempty" name:"Profile"`

	// <p>国籍</p>
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// <p>背面字段信息</p>
	MainlandTravelPermitBackInfos *MainlandTravelPermitBackInfos `json:"MainlandTravelPermitBackInfos,omitnil,omitempty" name:"MainlandTravelPermitBackInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MainlandPermitOCRResponse struct {
	*tchttp.BaseResponse
	Response *MainlandPermitOCRResponseParams `json:"Response"`
}

func (r *MainlandPermitOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MainlandPermitOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MainlandTravelPermitBackInfos struct {
	// String	证件类别， 如：台湾居民来往大陆通行证、港澳居民来往内地通行证。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 卡证背面的中文姓名	
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 卡证背面的身份证号码	
	// 注意：此字段可能返回 null，表示取不到有效值。
	IDNumber *string `json:"IDNumber,omitnil,omitempty" name:"IDNumber"`

	// 历史通行证号码	
	// 注意：此字段可能返回 null，表示取不到有效值。
	HistoryNumber *string `json:"HistoryNumber,omitnil,omitempty" name:"HistoryNumber"`
}

type MarkEssaySuggestions struct {
	// 作文批改序号
	ID *int64 `json:"ID,omitnil,omitempty" name:"ID"`

	// 批改类型：主要包括：词汇、语句
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 子类型，基于Type返回二级类型
	// 
	// 词汇： 错别字、使用拼音、词语误用、词语冗余、词汇贫乏、多字/漏字
	// 
	// 语句：语法硬伤、逻辑问题、表达不佳、标点误用、优美句子
	SubType *string `json:"SubType,omitnil,omitempty" name:"SubType"`

	// 原文内容
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// 批改后的内容
	Replace *string `json:"Replace,omitnil,omitempty" name:"Replace"`

	// 点评内容
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// array[][]二维数组，原文内容可能存在跨行的句子，会有多组坐标返回
	// 
	// 切图区域的4个角点坐标, 是个长度为8的数组
	// 
	// [0,1,2,3,4,5,6,7]
	// 
	// (0,1) 左上角坐标
	// (2,3) 右上角坐标
	// (4,5) 右下角坐标
	// (6,7) 左下角坐标
	Positions []*Positions `json:"Positions,omitnil,omitempty" name:"Positions"`
}

type MarkInfo struct {
	// <p>题目的题干信息</p>
	MarkItemTitle *string `json:"MarkItemTitle,omitnil,omitempty" name:"MarkItemTitle"`

	// <p>批改答案列表（每个小题存在多个答案，比如多个填空区域答案，循序按照从左到右，从上到下排列）</p>
	AnswerInfos []*AnswerInfo `json:"AnswerInfos,omitnil,omitempty" name:"AnswerInfos"`

	// <p>嵌套题目结构（如果有多层嵌套则会返回子题信息，如果没有嵌套题目则返回空）</p>
	MarkInfos []*MarkInfo `json:"MarkInfos,omitnil,omitempty" name:"MarkInfos"`

	// <p>题干坐标</p><p>单位：px</p>
	QuestionPositions []*int64 `json:"QuestionPositions,omitnil,omitempty" name:"QuestionPositions"`

	// <p>题干插图坐标列表，每个元素包含一张插图的4个角点坐标</p>
	QuestionImagePositions []*Positions `json:"QuestionImagePositions,omitnil,omitempty" name:"QuestionImagePositions"`

	// <p>题目级正确答案（步骤批改时使用，包含完整解题步骤）</p>
	RightAnswer *string `json:"RightAnswer,omitnil,omitempty" name:"RightAnswer"`

	// <p>学科（如语文、数学、英语）</p>
	Subject *string `json:"Subject,omitnil,omitempty" name:"Subject"`

	// <p>题型（如选择题、填空题、计算题、应用题、判断题、作文题）</p>
	QuestionType *string `json:"QuestionType,omitnil,omitempty" name:"QuestionType"`
}

type MedicalInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 校验码
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 发票属地
	Place *string `json:"Place,omitnil,omitempty" name:"Place"`

	// 复核人
	Reviewer *string `json:"Reviewer,omitnil,omitempty" name:"Reviewer"`
}

type MedicalInvoiceInfo struct {
	// 医疗发票识别结果条目
	MedicalInvoiceItems []*MedicalInvoiceItem `json:"MedicalInvoiceItems,omitnil,omitempty" name:"MedicalInvoiceItems"`
}

type MedicalInvoiceItem struct {
	// 识别出的字段名称
	// <table><tr><td>分类</td><td>name</td></tr><tr><td>票据基本信息</td><td>发票名称</td></tr><tr><td></td><td>票据代码</td></tr><tr><td></td><td>票据号码</td></tr><tr><td></td><td>电子票据代码</td></tr><tr><td></td><td>电子票据号码</td></tr><tr><td></td><td>交款人统一社会信用代码</td></tr><tr><td></td><td>校验码</td></tr><tr><td></td><td>交款人</td></tr><tr><td></td><td>开票日期</td></tr><tr><td></td><td>收款单位</td></tr><tr><td></td><td>复核人</td></tr><tr><td></td><td>收款人</td></tr><tr><td></td><td>业务流水号</td></tr><tr><td></td><td>门诊号</td></tr><tr><td></td><td>就诊日期</td></tr><tr><td></td><td>医疗机构类型</td></tr><tr><td></td><td>医保类型</td></tr><tr><td></td><td>医保编号</td></tr><tr><td></td><td>性别</td></tr><tr><td></td><td>医保统筹基金支付</td></tr><tr><td></td><td>其他支付</td></tr><tr><td></td><td>个人账户支付</td></tr><tr><td></td><td>个人现金支付</td></tr><tr><td></td><td>个人自付</td></tr><tr><td></td><td>个人自费</td></tr><tr><td></td><td>病历号</td></tr><tr><td></td><td>住院号</td></tr><tr><td></td><td>住院科别</td></tr><tr><td></td><td>住院时间</td></tr><tr><td></td><td>预缴金额</td></tr><tr><td></td><td>补缴金额</td></tr><tr><td></td><td>退费金额</td></tr><tr><td></td><td>发票属地</td></tr><tr><td></td><td>发票类型</td></tr><tr><td>总金额</td><td>总金额大写</td></tr><tr><td></td><td>总金额小写</td></tr><tr><td>收费大项</td><td>大项名称</td></tr><tr><td></td><td>大项金额</td></tr><tr><td>收费细项</td><td>项目名称</td></tr><tr><td></td><td>数量</td></tr><tr><td></td><td>单位</td></tr><tr><td></td><td>金额</td></tr><tr><td></td><td>备注</td></tr><tr><td>票据其他信息</td><td>入院时间</td></tr><tr><td></td><td>出院时间</td></tr><tr><td></td><td>住院天数</td></tr><tr><td></td><td>自付二</td></tr><tr><td></td><td>自付一</td></tr><tr><td></td><td>起付金额</td></tr><tr><td></td><td>超封顶金额</td></tr><tr><td></td><td>自费</td></tr><tr><td></td><td>本次医保范围内金额</td></tr><tr><td></td><td>累计医保内范围金额</td></tr><tr><td></td><td>门诊大额支付</td></tr><tr><td></td><td>残军补助支付</td></tr><tr><td></td><td>年度门诊大额累计支付</td></tr><tr><td></td><td>单位补充险[原公疗]支付</td></tr><tr><td></td><td>社会保障卡号</td></tr><tr><td></td><td>姓名</td></tr><tr><td></td><td>交易流水号</td></tr><tr><td></td><td>本次支付后个人账户余额</td></tr><tr><td></td><td>基金支付</td></tr><tr><td></td><td>现金支付</td></tr><tr><td></td><td>复核</td></tr><tr><td></td><td>自负</td></tr><tr><td></td><td>结算方式</td></tr><tr><td></td><td>医保统筹/公医记账</td></tr><tr><td></td><td>其他</td></tr><tr><td></td><td>个人支付金额</td></tr><tr><td></td><td>欠费</td></tr><tr><td></td><td>退休补充支付</td></tr><tr><td></td><td>医院类型</td></tr><tr><td></td><td>退款</td></tr><tr><td></td><td>补收</td></tr><tr><td></td><td>附加支付</td></tr><tr><td></td><td>分类自负</td></tr><tr><td></td><td>其它</td></tr><tr><td></td><td>预交款</td></tr><tr><td></td><td>个人缴费</td></tr></table>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段name对应的字符串结果
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 识别出的文本行四点坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Vertex *Polygon `json:"Vertex,omitnil,omitempty" name:"Vertex"`

	// 识别出的文本行在旋转纠正之后的图像中的像素坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Coord *Rect `json:"Coord,omitnil,omitempty" name:"Coord"`
}

type Message struct {
	// <p>角色，支持：system、user、assistant。</p><p>- system：系统提示词；</p><p>- user：用户提示词+图片输入；</p><p>- assistant：预留给未来多轮对话，当前请求中会被忽略。</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>纯文本内容。与 Contents 二选一；若同时传递，Contents 优先。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>多模态内容数组，支持文本+图片组合。与 Content 二选一；若同时传递，Contents 优先。推荐使用。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Contents []*MessageContent `json:"Contents,omitnil,omitempty" name:"Contents"`
}

type MessageContent struct {
	// <p>元素类型，支持：text、image_url。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>文本内容，当 Type=text 时必填。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// <p>图片引用，当 Type=image_url 时必填。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageUrl *MessageImageUrl `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type MessageImageUrl struct {
	// <p>图片 URL 或 Base64 Data URI。</p><p>- HTTP(S) URL：如 https://host/path/image.jpg，不允许内网地址；</p><p>- Base64 Data URI：如 data:image/png;base64,iVBORw0KGgo...；</p><p>- 支持格式：PNG、JPG、JPEG、BMP、WEBP、TIFF；</p><p>- 文件大小：≤ 10 MB；</p><p>- 单边分辨率：20 ~ 10000 px；</p><p>- 单次请求图片数：≤ 1 张。</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

// Predefined struct for user
type MixedInvoiceDetectRequestParams struct {
	// 是否需要返回裁剪后的图片。
	ReturnImage *bool `json:"ReturnImage,omitnil,omitempty" name:"ReturnImage"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type MixedInvoiceDetectRequest struct {
	*tchttp.BaseRequest
	
	// 是否需要返回裁剪后的图片。
	ReturnImage *bool `json:"ReturnImage,omitnil,omitempty" name:"ReturnImage"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *MixedInvoiceDetectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MixedInvoiceDetectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReturnImage")
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MixedInvoiceDetectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MixedInvoiceDetectResponseParams struct {
	// 检测出的票据类型列表，具体内容请点击左侧链接。
	InvoiceDetectInfos []*InvoiceDetectInfo `json:"InvoiceDetectInfos,omitnil,omitempty" name:"InvoiceDetectInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MixedInvoiceDetectResponse struct {
	*tchttp.BaseResponse
	Response *MixedInvoiceDetectResponseParams `json:"Response"`
}

func (r *MixedInvoiceDetectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MixedInvoiceDetectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MixedInvoiceItem struct {
	// 识别结果。
	// OK：表示识别成功；FailedOperation.UnsupportedInvioce：表示不支持识别；
	// FailedOperation.UnKnowError：表示识别失败；
	// 其它错误码见各个票据接口的定义。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 识别出的图片所属的票据类型。
	// -1：未知类型
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 识别出的图片在混贴票据图片中的位置信息。与Angel结合可以得出原图位置，组成RotatedRect((X+0.5\*Width,Y+0.5\*Height), (Width, Height), Angle)，详情可参考OpenCV文档。
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`

	// 识别出的图片在混贴票据图片中的旋转角度。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 识别到的内容。
	SingleInvoiceInfos []*SingleInvoiceInfo `json:"SingleInvoiceInfos,omitnil,omitempty" name:"SingleInvoiceInfos"`

	// 发票处于识别图片或PDF文件中的页教，默认从1开始。
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`
}

// Predefined struct for user
type MixedInvoiceOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的票据类型列表，为空或不填表示识别全部类型。
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票 ）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	// ----------------------
	// -1：其他发票,（只传入此类型时，图片均采用其他票类型进行识别）
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// 是否识别其他类型发票，默认为Yes
	// Yes：识别其他类型发票
	// No：不识别其他类型发票
	ReturnOther *string `json:"ReturnOther,omitnil,omitempty" name:"ReturnOther"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启PDF多页识别，默认值为false，开启后可同时支持多页PDF的识别返回，仅支持返回文件前30页。开启后IsPDF和PdfPageNumber入参不进行控制。
	ReturnMultiplePage *bool `json:"ReturnMultiplePage,omitnil,omitempty" name:"ReturnMultiplePage"`
}

type MixedInvoiceOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的票据类型列表，为空或不填表示识别全部类型。
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票 ）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	// ----------------------
	// -1：其他发票,（只传入此类型时，图片均采用其他票类型进行识别）
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// 是否识别其他类型发票，默认为Yes
	// Yes：识别其他类型发票
	// No：不识别其他类型发票
	ReturnOther *string `json:"ReturnOther,omitnil,omitempty" name:"ReturnOther"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启PDF多页识别，默认值为false，开启后可同时支持多页PDF的识别返回，仅支持返回文件前30页。开启后IsPDF和PdfPageNumber入参不进行控制。
	ReturnMultiplePage *bool `json:"ReturnMultiplePage,omitnil,omitempty" name:"ReturnMultiplePage"`
}

func (r *MixedInvoiceOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MixedInvoiceOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Types")
	delete(f, "ReturnOther")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "ReturnMultiplePage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MixedInvoiceOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MixedInvoiceOCRResponseParams struct {
	// 混贴票据识别结果，具体内容请点击左侧链接。
	MixedInvoiceItems []*MixedInvoiceItem `json:"MixedInvoiceItems,omitnil,omitempty" name:"MixedInvoiceItems"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MixedInvoiceOCRResponse struct {
	*tchttp.BaseResponse
	Response *MixedInvoiceOCRResponseParams `json:"Response"`
}

func (r *MixedInvoiceOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MixedInvoiceOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MotorVehicleSaleInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 税前金额
	PretaxAmount *string `json:"PretaxAmount,omitnil,omitempty" name:"PretaxAmount"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方单位代码
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 销售方电话
	SellerTel *string `json:"SellerTel,omitnil,omitempty" name:"SellerTel"`

	// 销售方地址
	SellerAddress *string `json:"SellerAddress,omitnil,omitempty" name:"SellerAddress"`

	// 销售方开户行
	SellerBank *string `json:"SellerBank,omitnil,omitempty" name:"SellerBank"`

	// 销售方银行账号
	SellerBankAccount *string `json:"SellerBankAccount,omitnil,omitempty" name:"SellerBankAccount"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 购买方身份证号码/组织机构代码
	BuyerID *string `json:"BuyerID,omitnil,omitempty" name:"BuyerID"`

	// 主管税务机关
	TaxAuthorities *string `json:"TaxAuthorities,omitnil,omitempty" name:"TaxAuthorities"`

	// 主管税务机关代码
	TaxAuthoritiesCode *string `json:"TaxAuthoritiesCode,omitnil,omitempty" name:"TaxAuthoritiesCode"`

	// 车辆识别代码
	VIN *string `json:"VIN,omitnil,omitempty" name:"VIN"`

	// 厂牌型号
	VehicleModel *string `json:"VehicleModel,omitnil,omitempty" name:"VehicleModel"`

	// 发动机号码
	VehicleEngineCode *string `json:"VehicleEngineCode,omitnil,omitempty" name:"VehicleEngineCode"`

	// 合格证号
	CertificateNumber *string `json:"CertificateNumber,omitnil,omitempty" name:"CertificateNumber"`

	// 商检单号
	InspectionNumber *string `json:"InspectionNumber,omitnil,omitempty" name:"InspectionNumber"`

	// 机器编号
	MachineID *string `json:"MachineID,omitnil,omitempty" name:"MachineID"`

	// 车辆类型
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 合计税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 吨位
	Tonnage *string `json:"Tonnage,omitnil,omitempty" name:"Tonnage"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 发票联次
	FormType *string `json:"FormType,omitnil,omitempty" name:"FormType"`

	// 发票联名
	FormName *string `json:"FormName,omitnil,omitempty" name:"FormName"`

	// 开票人
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 进口证明书号
	TaxNum *string `json:"TaxNum,omitnil,omitempty" name:"TaxNum"`

	// 完税凭证号码
	TaxPayNum *string `json:"TaxPayNum,omitnil,omitempty" name:"TaxPayNum"`

	// 税控码
	TaxCode *string `json:"TaxCode,omitnil,omitempty" name:"TaxCode"`

	// 限乘人数
	MaxPeopleNum *string `json:"MaxPeopleNum,omitnil,omitempty" name:"MaxPeopleNum"`

	// 产地
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// 机打发票代码
	MachineCode *string `json:"MachineCode,omitnil,omitempty" name:"MachineCode"`

	// 机打发票号码
	MachineNumber *string `json:"MachineNumber,omitnil,omitempty" name:"MachineNumber"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`
}

// Predefined struct for user
type MultimodalDocParseRequestParams struct {
	// <p>文件的 Url 地址，支持FileType参数对应的文件格式及大小。文件下载时间不超过3秒。文件存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议文件存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>支持解析的文件类型。</p><p>1：PDF 文档；</p><p>2：Word 文档（.doc / .docx）；</p><p>3：PPT 演示文稿（.ppt / .pptx）；</p><p>4：Excel 表格（.xls / .xlsx）；</p><p>5：Markdown 文档（.md）；</p><p>6：纯文本文件（.txt）；</p><p>7：图片文件（.png / .jpg / .jpeg 等）；</p><p>8：WPS 文档；</p><p>支持的文件大小：</p><p>PDF/WORD/PPT支持150M且300页以内、EXCEL支持10M以内、TXT支持10M以内、图片文件支持30M以内。</p><p></p><p>默认值：1</p>
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>输出格式。</p><p>1：json格式</p><p>2：markdown格式</p><p>3：xml格式</p><p>9：json+markdown+xml格式</p><p></p><p>默认值：9</p>
	ResultType *int64 `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// <p>是否支持子图解析。仅输入格式为 Markdown 时生效，且子图需使用 Markdown 图片语法传入。</p><p></p><p>默认值：false</p>
	EnableSubImg *bool `json:"EnableSubImg,omitnil,omitempty" name:"EnableSubImg"`

	// <p>需要识别的页码范围，单次调用最多支持300页。</p><p>参数格式：1-10</p>
	PageRange *string `json:"PageRange,omitnil,omitempty" name:"PageRange"`

	// <p>任务类型</p><p>枚举值：</p><ul><li>0： 文档解析</li><li>1： 图片OCR识别</li><li>2： 切片文字识别</li><li>3： 切片表格识别</li><li>4： 切片代码识别</li></ul><p>默认值：0</p>
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否输出单元格坐标。开启后，耗时会稍有增加。<br>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`
}

type MultimodalDocParseRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件的 Url 地址，支持FileType参数对应的文件格式及大小。文件下载时间不超过3秒。文件存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议文件存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>支持解析的文件类型。</p><p>1：PDF 文档；</p><p>2：Word 文档（.doc / .docx）；</p><p>3：PPT 演示文稿（.ppt / .pptx）；</p><p>4：Excel 表格（.xls / .xlsx）；</p><p>5：Markdown 文档（.md）；</p><p>6：纯文本文件（.txt）；</p><p>7：图片文件（.png / .jpg / .jpeg 等）；</p><p>8：WPS 文档；</p><p>支持的文件大小：</p><p>PDF/WORD/PPT支持150M且300页以内、EXCEL支持10M以内、TXT支持10M以内、图片文件支持30M以内。</p><p></p><p>默认值：1</p>
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>输出格式。</p><p>1：json格式</p><p>2：markdown格式</p><p>3：xml格式</p><p>9：json+markdown+xml格式</p><p></p><p>默认值：9</p>
	ResultType *int64 `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// <p>是否支持子图解析。仅输入格式为 Markdown 时生效，且子图需使用 Markdown 图片语法传入。</p><p></p><p>默认值：false</p>
	EnableSubImg *bool `json:"EnableSubImg,omitnil,omitempty" name:"EnableSubImg"`

	// <p>需要识别的页码范围，单次调用最多支持300页。</p><p>参数格式：1-10</p>
	PageRange *string `json:"PageRange,omitnil,omitempty" name:"PageRange"`

	// <p>任务类型</p><p>枚举值：</p><ul><li>0： 文档解析</li><li>1： 图片OCR识别</li><li>2： 切片文字识别</li><li>3： 切片表格识别</li><li>4： 切片代码识别</li></ul><p>默认值：0</p>
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否输出单元格坐标。开启后，耗时会稍有增加。<br>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`
}

func (r *MultimodalDocParseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MultimodalDocParseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileUrl")
	delete(f, "FileType")
	delete(f, "ResultType")
	delete(f, "EnableSubImg")
	delete(f, "PageRange")
	delete(f, "TaskType")
	delete(f, "EnableTableCellCoord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MultimodalDocParseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MultimodalDocParseResponseParams struct {
	// <p>结果的临时下载地址。文件类型为zip压缩包，下载链接有效期30分钟。压缩包内包含*.md、*.json以及images文件夹。</p>
	ResultUrl *string `json:"ResultUrl,omitnil,omitempty" name:"ResultUrl"`

	// <p>解析失败的页码列表。</p>
	FailedPages []*ReconstructDocumentFailedPage `json:"FailedPages,omitnil,omitempty" name:"FailedPages"`

	// <p>解析成功页数。</p>
	SuccessPageNum *int64 `json:"SuccessPageNum,omitnil,omitempty" name:"SuccessPageNum"`

	// <p>解析失败页数。</p>
	FailPageNum *int64 `json:"FailPageNum,omitnil,omitempty" name:"FailPageNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MultimodalDocParseResponse struct {
	*tchttp.BaseResponse
	Response *MultimodalDocParseResponseParams `json:"Response"`
}

func (r *MultimodalDocParseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MultimodalDocParseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NonTaxIncomeBill struct {
	// <p>发票名称</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>发票号码</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>发票代码</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>校验码</p>
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// <p>开票日期</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>价税合计（小写）</p>
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>价税合计（大写）</p>
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// <p>交款人名称</p>
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// <p>交款人纳税人识别号</p>
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// <p>收款人名称</p>
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// <p>收款单位名称</p>
	SellerCompany *string `json:"SellerCompany,omitnil,omitempty" name:"SellerCompany"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>币种</p>
	CurrencyCode *string `json:"CurrencyCode,omitnil,omitempty" name:"CurrencyCode"`

	// <p>复核人</p>
	Reviewer *string `json:"Reviewer,omitnil,omitempty" name:"Reviewer"`

	// <p>是否存在二维码（1：有，0：无）</p>
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// <p>其他信息</p>
	OtherInfo *string `json:"OtherInfo,omitnil,omitempty" name:"OtherInfo"`

	// <p>缴款码</p>
	PaymentCode *string `json:"PaymentCode,omitnil,omitempty" name:"PaymentCode"`

	// <p>执收单位编码</p>
	ReceiveUnitCode *string `json:"ReceiveUnitCode,omitnil,omitempty" name:"ReceiveUnitCode"`

	// <p>执收单位名称</p>
	Receiver *string `json:"Receiver,omitnil,omitempty" name:"Receiver"`

	// <p>经办人</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>付款人账号</p>
	PayerAccount *string `json:"PayerAccount,omitnil,omitempty" name:"PayerAccount"`

	// <p>付款人开户银行</p>
	PayerBank *string `json:"PayerBank,omitnil,omitempty" name:"PayerBank"`

	// <p>收款人账号</p>
	ReceiverAccount *string `json:"ReceiverAccount,omitnil,omitempty" name:"ReceiverAccount"`

	// <p>收款人开户银行</p>
	ReceiverBank *string `json:"ReceiverBank,omitnil,omitempty" name:"ReceiverBank"`

	// <p>条目</p>
	NonTaxItems []*NonTaxItem `json:"NonTaxItems,omitnil,omitempty" name:"NonTaxItems"`

	// <p>票据名称</p>
	BillName *string `json:"BillName,omitnil,omitempty" name:"BillName"`
}

type NonTaxItem struct {
	// 项目编码
	ItemID *string `json:"ItemID,omitnil,omitempty" name:"ItemID"`

	// 项目名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 数量
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 标准
	Standard *string `json:"Standard,omitnil,omitempty" name:"Standard"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`
}

type OCRResult struct {
	// 身份证结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	IDCardResult *IDCardResult `json:"IDCardResult,omitnil,omitempty" name:"IDCardResult"`
}

type OnlineTaxiItinerary struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称
	Content []*OnlineTaxiItineraryInfo `json:"Content,omitnil,omitempty" name:"Content"`
}

type OnlineTaxiItineraryInfo struct {
	// 识别出的字段名称(关键字)，支持以下字段：
	// 发票代码、 机打代码、 发票号码、 发动机号码、 合格证号、 机打号码、 价税合计(小写)、 销货单位名称、 身份证号码/组织机构代码、 购买方名称、 销售方纳税人识别号、 购买方纳税人识别号、主管税务机关、 主管税务机关代码、 开票日期、 不含税价(小写)、 吨位、增值税税率或征收率、 车辆识别代号/车架号码、 增值税税额、 厂牌型号、 省、 市、 发票消费类型、 销售方电话、 销售方账号、 产地、 进口证明书号、 车辆类型、 机器编号、备注、开票人、限乘人数、商检单号、销售方地址、销售方开户银行、价税合计、发票类型。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 字段所在行，下标从0开始，非行字段或未能识别行号的返回-1
	Row *int64 `json:"Row,omitnil,omitempty" name:"Row"`
}

type OtherInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 列表
	OtherInvoiceListItems []*OtherInvoiceItem `json:"OtherInvoiceListItems,omitnil,omitempty" name:"OtherInvoiceListItems"`

	// 表格
	OtherInvoiceTableItems []*OtherInvoiceList `json:"OtherInvoiceTableItems,omitnil,omitempty" name:"OtherInvoiceTableItems"`

	// 发票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

type OtherInvoiceItem struct {
	// 票面key值
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 票面value值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type OtherInvoiceList struct {
	// 列表
	OtherInvoiceItemList []*OtherInvoiceItem `json:"OtherInvoiceItemList,omitnil,omitempty" name:"OtherInvoiceItemList"`
}

type OverseasInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`
}

type PassInvoiceInfo struct {
	// <p>通行费车牌号；数电通行费源字段 cph 写入该字段。</p>
	NumberPlate *string `json:"NumberPlate,omitnil,omitempty" name:"NumberPlate"`

	// <p>通行费类型；数电通行费源字段 cllx 写入该字</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>通行日期起</p>
	PassDateBegin *string `json:"PassDateBegin,omitnil,omitempty" name:"PassDateBegin"`

	// <p>通行日期止</p>
	PassDateEnd *string `json:"PassDateEnd,omitnil,omitempty" name:"PassDateEnd"`

	// <p>税收分类编码</p>
	TaxClassifyCode *string `json:"TaxClassifyCode,omitnil,omitempty" name:"TaxClassifyCode"`
}

// Predefined struct for user
type PassportOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 默认填写CN
	// 支持中国大陆地区护照。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 是否返回头像和位置坐标
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

type PassportOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 默认填写CN
	// 支持中国大陆地区护照。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 是否返回头像和位置坐标
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

func (r *PassportOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PassportOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Type")
	delete(f, "CropPortrait")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PassportOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PassportOCRResponseParams struct {
	// 国家码
	Country *string `json:"Country,omitnil,omitempty" name:"Country"`

	// 护照号
	PassportNo *string `json:"PassportNo,omitnil,omitempty" name:"PassportNo"`

	// 性别
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 国籍
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// 出生日期
	BirthDate *string `json:"BirthDate,omitnil,omitempty" name:"BirthDate"`

	// 出生地点
	BirthPlace *string `json:"BirthPlace,omitnil,omitempty" name:"BirthPlace"`

	// 签发日期
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// 签发地点
	IssuePlace *string `json:"IssuePlace,omitnil,omitempty" name:"IssuePlace"`

	// 有效期
	ExpiryDate *string `json:"ExpiryDate,omitnil,omitempty" name:"ExpiryDate"`

	// 持证人签名
	Signature *string `json:"Signature,omitnil,omitempty" name:"Signature"`

	// 最下方第一行 MRZ Code 序列
	CodeSet *string `json:"CodeSet,omitnil,omitempty" name:"CodeSet"`

	// 最下方第二行 MRZ Code 序列
	CodeCrc *string `json:"CodeCrc,omitnil,omitempty" name:"CodeCrc"`

	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 姓
	FamilyName *string `json:"FamilyName,omitnil,omitempty" name:"FamilyName"`

	// 名
	FirstName *string `json:"FirstName,omitnil,omitempty" name:"FirstName"`

	// 头像和坐标信息
	PortraitImageInfo *PortraitImageInfo `json:"PortraitImageInfo,omitnil,omitempty" name:"PortraitImageInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PassportOCRResponse struct {
	*tchttp.BaseResponse
	Response *PassportOCRResponseParams `json:"Response"`
}

func (r *PassportOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PassportOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PassportRecognizeInfos struct {
	// <p>证件类型（护照信息页识别结果）</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>发行国家（护照信息页识别结果）</p>
	IssuingCountry *string `json:"IssuingCountry,omitnil,omitempty" name:"IssuingCountry"`

	// <p>护照号码（护照信息页识别结果）</p>
	PassportID *string `json:"PassportID,omitnil,omitempty" name:"PassportID"`

	// <p>姓（护照信息页识别结果）</p>
	Surname *string `json:"Surname,omitnil,omitempty" name:"Surname"`

	// <p>名（护照信息页识别结果）</p>
	GivenName *string `json:"GivenName,omitnil,omitempty" name:"GivenName"`

	// <p>姓名（护照信息页识别结果）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>国籍信息（护照信息页识别结果）</p>
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// <p>出生日期（护照信息页识别结果）</p>
	DateOfBirth *string `json:"DateOfBirth,omitnil,omitempty" name:"DateOfBirth"`

	// <p>性别（护照信息页识别结果）</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>发行日期（护照信息页识别结果）</p>
	DateOfIssuance *string `json:"DateOfIssuance,omitnil,omitempty" name:"DateOfIssuance"`

	// <p>截止日期（护照信息页识别结果）</p>
	DateOfExpiration *string `json:"DateOfExpiration,omitnil,omitempty" name:"DateOfExpiration"`

	// <p>持证人签名（护照信息页识别结果）</p><p>仅中国大陆护照支持返回此字段，港澳台及境外护照不支持</p>
	Signature *string `json:"Signature,omitnil,omitempty" name:"Signature"`

	// <p>签发地点（护照信息页识别结果）</p><p>仅中国大陆护照支持返回此字段，港澳台及境外护照不支持</p>
	IssuePlace *string `json:"IssuePlace,omitnil,omitempty" name:"IssuePlace"`

	// <p>签发机关（护照信息页识别结果）</p><p>仅中国大陆护照支持返回此字段，港澳台及境外护照不支持</p>
	IssuingAuthority *string `json:"IssuingAuthority,omitnil,omitempty" name:"IssuingAuthority"`

	// <p>出生地（护照信息页识别结果）</p>
	BirthPlace *string `json:"BirthPlace,omitnil,omitempty" name:"BirthPlace"`
}

type PermanentResidencePermitInfo struct {
	// 姓名（人像面）
	Name *ContentInfo `json:"Name,omitnil,omitempty" name:"Name"`

	// 性别（人像面）
	Sex *ContentInfo `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 民族（人像面）
	Nation *ContentInfo `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 出生日期（人像面）
	Birth *ContentInfo `json:"Birth,omitnil,omitempty" name:"Birth"`

	// 地址（人像面）
	Address *ContentInfo `json:"Address,omitnil,omitempty" name:"Address"`

	// 公民身份号码（人像面）
	IdNum *ContentInfo `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 发证机关（国徽面）
	Authority *ContentInfo `json:"Authority,omitnil,omitempty" name:"Authority"`

	// 证件有效期（国徽面）
	ValidDate *ContentInfo `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// WarnInfos，告警信息
	WarnInfos *CardWarnInfo `json:"WarnInfos,omitnil,omitempty" name:"WarnInfos"`

	// IdCard，裁剪后身份证照片的base64编码，请求 EnableCropImage 时返回；
	CardImage *ContentInfo `json:"CardImage,omitnil,omitempty" name:"CardImage"`

	// Portrait，身份证头像照片的base64编码，请求 EnablePortrait 时返回；
	PortraitImage *ContentInfo `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`

	// 持证人持有号码，外国人永久居留证 返回该字段
	HolderNum *ContentInfo `json:"HolderNum,omitnil,omitempty" name:"HolderNum"`

	// 国籍，外国人永久居留证 返回该字段
	Nationality *ContentInfo `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// 英文名
	// 示例值：Ming Li
	EnName *ContentInfo `json:"EnName,omitnil,omitempty" name:"EnName"`
}

// Predefined struct for user
type PermitOCRRequestParams struct {
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回头像照片，默认为 false</p>
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

type PermitOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否返回头像照片，默认为 false</p>
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

func (r *PermitOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PermitOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CropPortrait")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PermitOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PermitOCRResponseParams struct {
	// <p>姓名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>英文姓名</p>
	EnglishName *string `json:"EnglishName,omitnil,omitempty" name:"EnglishName"`

	// <p>证件号</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>性别</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>有效期限</p>
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// <p>签发机关</p>
	IssueAuthority *string `json:"IssueAuthority,omitnil,omitempty" name:"IssueAuthority"`

	// <p>签发地点</p>
	IssueAddress *string `json:"IssueAddress,omitnil,omitempty" name:"IssueAddress"`

	// <p>出生日期</p>
	Birthday *string `json:"Birthday,omitnil,omitempty" name:"Birthday"`

	// <p>头像照片的base64</p>
	PortraitImage *string `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`

	// <p>返回类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PermitOCRResponse struct {
	*tchttp.BaseResponse
	Response *PermitOCRResponseParams `json:"Response"`
}

func (r *PermitOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PermitOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Polygon struct {
	// <p>左上顶点坐标</p>
	LeftTop *Coord `json:"LeftTop,omitnil,omitempty" name:"LeftTop"`

	// <p>右上顶点坐标</p>
	RightTop *Coord `json:"RightTop,omitnil,omitempty" name:"RightTop"`

	// <p>右下顶点坐标</p>
	RightBottom *Coord `json:"RightBottom,omitnil,omitempty" name:"RightBottom"`

	// <p>左下顶点坐标</p>
	LeftBottom *Coord `json:"LeftBottom,omitnil,omitempty" name:"LeftBottom"`
}

type PortraitImageInfo struct {
	// <p>头像</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PortraitImage *string `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`

	// <p>头像坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageCoordinates *ImageCoordinates `json:"ImageCoordinates,omitnil,omitempty" name:"ImageCoordinates"`
}

type Positions struct {
	// 这是OCR在高精度识别下返回的坐标值，采用的是由一个数组表示4个顶点的坐标构成，如[0,1,2,3,4,5,6,7]
	// - (0,1) 左上角坐标
	// - (2,3) 右上角坐标
	// - (4,5) 右下角坐标
	// - (6,7) 左下角坐标
	Position []*int64 `json:"Position,omitnil,omitempty" name:"Position"`
}

type QrcodeImgSize struct {
	// 宽
	Wide *int64 `json:"Wide,omitnil,omitempty" name:"Wide"`

	// 高
	High *int64 `json:"High,omitnil,omitempty" name:"High"`
}

// Predefined struct for user
type QrcodeOCRRequestParams struct {
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，支持PNG、JPG、JPEG、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，支持PNG、JPG、JPEG、PDF格式。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type QrcodeOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，支持PNG、JPG、JPEG、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，支持PNG、JPG、JPEG、PDF格式。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *QrcodeOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QrcodeOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QrcodeOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QrcodeOCRResponseParams struct {
	// <p>二维码/条形码识别结果信息，具体内容请点击左侧链接。</p>
	CodeResults []*QrcodeResultsInfo `json:"CodeResults,omitnil,omitempty" name:"CodeResults"`

	// <p>图片大小，具体内容请点击左侧链接。</p>
	ImgSize *QrcodeImgSize `json:"ImgSize,omitnil,omitempty" name:"ImgSize"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QrcodeOCRResponse struct {
	*tchttp.BaseResponse
	Response *QrcodeOCRResponseParams `json:"Response"`
}

func (r *QrcodeOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QrcodeOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QrcodePositionObj struct {
	// 左上顶点坐标（如果是条形码，X和Y都为-1）
	LeftTop *Coord `json:"LeftTop,omitnil,omitempty" name:"LeftTop"`

	// 右上顶点坐标（如果是条形码，X和Y都为-1）
	RightTop *Coord `json:"RightTop,omitnil,omitempty" name:"RightTop"`

	// 右下顶点坐标（如果是条形码，X和Y都为-1）
	RightBottom *Coord `json:"RightBottom,omitnil,omitempty" name:"RightBottom"`

	// 左下顶点坐标（如果是条形码，X和Y都为-1）
	LeftBottom *Coord `json:"LeftBottom,omitnil,omitempty" name:"LeftBottom"`
}

type QrcodeResultsInfo struct {
	// 类型包括
	// 二维码：QR_CODE
	// 一维码：EAN-13、EAN-8、EAN-2、UPC-A、UPC-E、CODE-39、CODE-93、CODE-128 
	// PDF：PDF_417
	// DataMatrix：DATA_MATRIX
	// 小程序码：WX_CODE
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// 二维码/条形码包含的地址
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 二维码/条形码坐标
	Position *QrcodePositionObj `json:"Position,omitnil,omitempty" name:"Position"`
}

// Predefined struct for user
type QueryEnterpriseBasicInfoRequestParams struct {
	// <p>统一社会信用代码。CreditCode、EntName 必须提供一个，如果都提供，只使用 CreditCode。</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称。CreditCode、EntName 必须提供一个，如果都提供，只使用 CreditCode。</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`
}

type QueryEnterpriseBasicInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>统一社会信用代码。CreditCode、EntName 必须提供一个，如果都提供，只使用 CreditCode。</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称。CreditCode、EntName 必须提供一个，如果都提供，只使用 CreditCode。</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`
}

func (r *QueryEnterpriseBasicInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryEnterpriseBasicInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CreditCode")
	delete(f, "EntName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryEnterpriseBasicInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryEnterpriseBasicInfoResponseParams struct {
	// <p>请求状态。<br>枚举值：<br>0：成功，计费；<br>1：系统异常，不计费；<br>2：查询无结果，不计费。</p>
	StatusCode *int64 `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// <p>统一社会信用代码。</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称。</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`

	// <p>主体类型。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>法人代表。</p>
	LrName *string `json:"LrName,omitnil,omitempty" name:"LrName"`

	// <p>注册资本。</p>
	Capital *string `json:"Capital,omitnil,omitempty" name:"Capital"`

	// <p>企业登记住所或注册地址。</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>经营范围。</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>登记机关。</p>
	RegistrationAuthority *string `json:"RegistrationAuthority,omitnil,omitempty" name:"RegistrationAuthority"`

	// <p>经营状态（标准化），枚举值：<br>1：开业（在营）；<br>2：迁出；<br>3：注销；<br>4：吊销；<br>5：撤销；<br>6：停业；<br>7：撤销登记；<br>0：其他；/：无法查询。</p>
	OperatingStatus *string `json:"OperatingStatus,omitnil,omitempty" name:"OperatingStatus"`

	// <p>经营状态（原始值）。</p>
	RawOperatingStatus *string `json:"RawOperatingStatus,omitnil,omitempty" name:"RawOperatingStatus"`

	// <p>成立日期。</p>
	SetDate *string `json:"SetDate,omitnil,omitempty" name:"SetDate"`

	// <p>营业期限：一般包括营业开始时间和结束时间<br>参数格式：yyyy-MM-dd/yyyy-MM-dd<br>无固定期限的格式为：yyyy-MM-dd/<br>部分企业历史数据可能为空，将返回：/<br>无法查询，将返回：/</p>
	OperatingPeriod *string `json:"OperatingPeriod,omitnil,omitempty" name:"OperatingPeriod"`

	// <p>核准日期。</p>
	ApprovalDate *string `json:"ApprovalDate,omitnil,omitempty" name:"ApprovalDate"`

	// <p>所在省份。</p>
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// <p>所在省份的行政区划代码。</p>
	ProvinceCode *string `json:"ProvinceCode,omitnil,omitempty" name:"ProvinceCode"`

	// <p>所在城市。</p>
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// <p>所在城市的行政区划代码。</p>
	CityCode *string `json:"CityCode,omitnil,omitempty" name:"CityCode"`

	// <p>所在区县。</p>
	District *string `json:"District,omitnil,omitempty" name:"District"`

	// <p>所在区县的行政区划代码。</p>
	DistrictCode *string `json:"DistrictCode,omitnil,omitempty" name:"DistrictCode"`

	// <p>注册资本币种。</p>
	CapitalCurrency *string `json:"CapitalCurrency,omitnil,omitempty" name:"CapitalCurrency"`

	// <p>组织机构代码。</p>
	OrganizationCode *string `json:"OrganizationCode,omitnil,omitempty" name:"OrganizationCode"`

	// <p>企业英文名称。</p>
	EnglishName *string `json:"EnglishName,omitnil,omitempty" name:"EnglishName"`

	// <p>企业曾用名列表。</p>
	FormerNames []*string `json:"FormerNames,omitnil,omitempty" name:"FormerNames"`

	// <p>原注册号。</p>
	OriginalRegNum *string `json:"OriginalRegNum,omitnil,omitempty" name:"OriginalRegNum"`

	// <p>实收资本。</p>
	PaidInCapital *string `json:"PaidInCapital,omitnil,omitempty" name:"PaidInCapital"`

	// <p>吊销日期。</p>
	RevokeDate *string `json:"RevokeDate,omitnil,omitempty" name:"RevokeDate"`

	// <p>吊销原因。</p>
	RevokeReason *string `json:"RevokeReason,omitnil,omitempty" name:"RevokeReason"`

	// <p>注销日期。</p>
	CancellationDate *string `json:"CancellationDate,omitnil,omitempty" name:"CancellationDate"`

	// <p>注销原因。</p>
	CancellationReason *string `json:"CancellationReason,omitnil,omitempty" name:"CancellationReason"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryEnterpriseBasicInfoResponse struct {
	*tchttp.BaseResponse
	Response *QueryEnterpriseBasicInfoResponseParams `json:"Response"`
}

func (r *QueryEnterpriseBasicInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryEnterpriseBasicInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionAnswerAgentRequestParams struct {
	// <p>图片的 Base64 值，不包含 data: 前缀，解码后不超过 20MB。支持 PNG、JPG、JPEG、BMP、GIF、WEBP、HEIC、HEIF、TIFF 格式。ImageBase64 与 ImageUrl 至少需传入其一，都传入时以 ImageBase64 为准。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 URL 地址，最大长度 2048 字符，图片下载时间不超过 3 秒。支持格式同 ImageBase64。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否开启切边增强（含弯曲矫正与方向矫正）。默认为 true。关闭时不返回 ImagePreprocess 事件；开启后增强失败会自动使用原图继续处理，不影响结果返回。</p>
	EnableCropEnhance *bool `json:"EnableCropEnhance,omitnil,omitempty" name:"EnableCropEnhance"`

	// <p>是否补齐题干与作答应答原文。默认为 false。开启后会在 Complete 事件中补齐 Question 与 Answer 的文本内容，并额外返回 Struct 阶段的 Progress 事件，处理耗时相应增加。</p>
	EnableQuestionText *bool `json:"EnableQuestionText,omitnil,omitempty" name:"EnableQuestionText"`

	// <p>题目信息输出配置。当前版本暂不生效，可省略。</p>
	QuestionConfigMap *QuestionConfig `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`
}

type QuestionAnswerAgentRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值，不包含 data: 前缀，解码后不超过 20MB。支持 PNG、JPG、JPEG、BMP、GIF、WEBP、HEIC、HEIF、TIFF 格式。ImageBase64 与 ImageUrl 至少需传入其一，都传入时以 ImageBase64 为准。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 URL 地址，最大长度 2048 字符，图片下载时间不超过 3 秒。支持格式同 ImageBase64。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>是否开启切边增强（含弯曲矫正与方向矫正）。默认为 true。关闭时不返回 ImagePreprocess 事件；开启后增强失败会自动使用原图继续处理，不影响结果返回。</p>
	EnableCropEnhance *bool `json:"EnableCropEnhance,omitnil,omitempty" name:"EnableCropEnhance"`

	// <p>是否补齐题干与作答应答原文。默认为 false。开启后会在 Complete 事件中补齐 Question 与 Answer 的文本内容，并额外返回 Struct 阶段的 Progress 事件，处理耗时相应增加。</p>
	EnableQuestionText *bool `json:"EnableQuestionText,omitnil,omitempty" name:"EnableQuestionText"`

	// <p>题目信息输出配置。当前版本暂不生效，可省略。</p>
	QuestionConfigMap *QuestionConfig `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`
}

func (r *QuestionAnswerAgentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionAnswerAgentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "EnableCropEnhance")
	delete(f, "EnableQuestionText")
	delete(f, "QuestionConfigMap")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QuestionAnswerAgentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionAnswerAgentResponseParams struct {
	// <p>事件类型</p><p>枚举值：</p><ul><li>Progress： 处理</li><li>ImagePreprocess： 图像切边增强</li><li>QuestionMarking： 试题批改</li></ul>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>从 0 递增，用于判断丢帧 / 乱序</p><p>枚举值：</p><ul><li>1： 事件处理顺序1</li><li>2： 事件处理顺序2</li></ul>
	EventIndex *string `json:"EventIndex,omitnil,omitempty" name:"EventIndex"`

	// <p>标记当前处理的子阶段</p><p>枚举值：</p><ul><li>ImagePreprocess： 图像切题增强</li><li>Grading： 试题批改</li></ul>
	Stage *string `json:"Stage,omitnil,omitempty" name:"Stage"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>Start： 开始</li><li>Complete： 完成</li><li>End： 结束</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>耗时(ms)</p><p>枚举值：</p><ul><li>852： 耗时852ms</li></ul>
	DurationMs *string `json:"DurationMs,omitnil,omitempty" name:"DurationMs"`

	// <p>图片/PDF的 Url 地址。</p><p>枚举值：</p><ul><li>https://ocr-demo-1254418846.cos.ap-guangzhou.myqcloud.com/general/GeneralAccurateOCR/GeneralAccurateOCR1.jpg： 图片/PDF的 Url 地址</li></ul>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>方法名称</p><p>枚举值：</p><ul><li>CropEnhance： 图像切边增强</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>预处理后图片宽度</p>
	Width *string `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>预处理后图片高度</p>
	Height *string `json:"Height,omitnil,omitempty" name:"Height"`

	// <p>输入图片宽度</p>
	OrgWidth *string `json:"OrgWidth,omitnil,omitempty" name:"OrgWidth"`

	// <p>输入图片高度</p>
	OrgHeight *string `json:"OrgHeight,omitnil,omitempty" name:"OrgHeight"`

	// <p>旋转角度</p>
	Angle *string `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>是否成功执行</p><p>枚举值：</p><ul><li>true： 成功</li></ul>
	Succeeded *string `json:"Succeeded,omitnil,omitempty" name:"Succeeded"`

	// <p>切题详情</p>
	QuestionInfo *QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// <p>时间戳（毫秒，UTC）</p><p>枚举值：</p><ul><li>1796283137005： 北京时间（UTC+8）：<strong>2026‑11‑02 11:32:17</strong></li></ul>
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。本接口为流式响应接口，当请求成功时，RequestId 会被放在 HTTP 响应的 Header "X-TC-RequestId" 中。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QuestionAnswerAgentResponse struct {
	tchttp.BaseSSEResponse `json:"-"`
	Response *QuestionAnswerAgentResponseParams `json:"Response"`
}

func (r *QuestionAnswerAgentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionAnswerAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QuestionConfig struct {
	// 是否输出每道题的知识点。默认为 false。
	KnowledgePoints *bool `json:"KnowledgePoints,omitnil,omitempty" name:"KnowledgePoints"`

	// 是否输出每道题的正确答案。默认为 false。
	TrueAnswer *bool `json:"TrueAnswer,omitnil,omitempty" name:"TrueAnswer"`

	// 是否启用步骤级批改。默认为 false。
	StepCorrection *bool `json:"StepCorrection,omitnil,omitempty" name:"StepCorrection"`

	// 是否输出子题题干与子题插图坐标。默认为 false。
	OutputSubQuestionsAndCoords *bool `json:"OutputSubQuestionsAndCoords,omitnil,omitempty" name:"OutputSubQuestionsAndCoords"`

	// 是否关闭答案解析输出。默认为 false。
	DisableAnswerAnalysis *bool `json:"DisableAnswerAnalysis,omitnil,omitempty" name:"DisableAnswerAnalysis"`

	// 是否启用坐标精调。默认为 false。
	UseCoordAssist *bool `json:"UseCoordAssist,omitnil,omitempty" name:"UseCoordAssist"`
}

type QuestionInfo struct {
	// <p>旋转角度</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// <p>预处理后图片高度</p><p>单位：px</p>
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`

	// <p>预处理后图片宽度</p><p>单位：px</p>
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>文档元素</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultList []*ResultList `json:"ResultList,omitnil,omitempty" name:"ResultList"`

	// <p>输入图片高度</p><p>单位：px</p>
	OrgHeight *int64 `json:"OrgHeight,omitnil,omitempty" name:"OrgHeight"`

	// <p>输入图片宽度</p><p>单位：px</p>
	OrgWidth *int64 `json:"OrgWidth,omitnil,omitempty" name:"OrgWidth"`

	// <p>废弃字段</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>预处理后的图片URL,如果开启了图像切边矫正，后续的坐标都是基于当前图片返回的坐标</p>
	ReturnImageUrl *string `json:"ReturnImageUrl,omitnil,omitempty" name:"ReturnImageUrl"`

	// <p>【批改 API 专属特性】图片类型预判别（常规作业 / 非作业图片 / 无作答痕迹），仅 ModelType = yuanbao_correction_model 且快速模式下生效。其他模型类型不支持该能力。</p>
	ClassName *string `json:"ClassName,omitnil,omitempty" name:"ClassName"`

	// <p>文档所在页</p>
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// <p>【批改 API 专属特性】单张试卷维度的个人信息，json结构字符串返回<br>当AssistMarkType=3时，会返回 &quot;{"nameIndex": "待批改学生文件序号1"}&quot; 作为多个学生答题卡批改的文件序号标识<br>当AssistMarkType!=3时，会根据开关PaperStudentInfo抽取学生相关信息返回</p>
	ExamineeInfo *string `json:"ExamineeInfo,omitnil,omitempty" name:"ExamineeInfo"`
}

// Predefined struct for user
type QuestionOCRRequestParams struct {
	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启切边增强和弯曲矫正,默认为false不开启
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`
}

type QuestionOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启切边增强和弯曲矫正,默认为false不开启
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`
}

func (r *QuestionOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "EnableImageCrop")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QuestionOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionOCRResponseParams struct {
	// 检测到的文本信息
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QuestionOCRResponse struct {
	*tchttp.BaseResponse
	Response *QuestionOCRResponseParams `json:"Response"`
}

func (r *QuestionOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionSplitLayoutOCRRequestParams struct {
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否开启切边增强和弯曲矫正,默认为false不开启,<strong>已经更新多模态大模型版本，效果强劲</strong></p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>false: 使用当前默认模型返回结构化信息更全面，但检测精度一般<br>true:  使用多模态推理模型，速度更快精度更高，但只返回题目最外层边框</p><p>默认true</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`
}

type QuestionSplitLayoutOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否开启切边增强和弯曲矫正,默认为false不开启,<strong>已经更新多模态大模型版本，效果强劲</strong></p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>false: 使用当前默认模型返回结构化信息更全面，但检测精度一般<br>true:  使用多模态推理模型，速度更快精度更高，但只返回题目最外层边框</p><p>默认true</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`
}

func (r *QuestionSplitLayoutOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionSplitLayoutOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "EnableImageCrop")
	delete(f, "UseNewModel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QuestionSplitLayoutOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionSplitLayoutOCRResponseParams struct {
	// <p>检测到的文本信息</p>
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QuestionSplitLayoutOCRResponse struct {
	*tchttp.BaseResponse
	Response *QuestionSplitLayoutOCRResponseParams `json:"Response"`
}

func (r *QuestionSplitLayoutOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionSplitLayoutOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionSplitOCRRequestParams struct {
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否开启切边增强和弯曲矫正【<strong>更新大模型版图像切边矫正，效果强劲</strong>】,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>是否只返回检测框，默认false</p>
	EnableOnlyDetectBorder *bool `json:"EnableOnlyDetectBorder,omitnil,omitempty" name:"EnableOnlyDetectBorder"`

	// <p>模型选择，默认true<br>true:  使用hunyuan多模态推理模型，推理效果更强（题目框选、手写答案坐标定位能力更优，但不返回题目选项和题目类型信息）<br>false: 使用youtu模型(结构化信息更全面，但手写答案坐标精度一般)</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`

	// <p>是否开启单题跨栏检测，默认false</p><p>true:开启，跨栏检测耗时更长（+10s）<br>false:关闭</p>
	AllowCrossColumn *bool `json:"AllowCrossColumn,omitnil,omitempty" name:"AllowCrossColumn"`
}

type QuestionSplitOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否开启切边增强和弯曲矫正【<strong>更新大模型版图像切边矫正，效果强劲</strong>】,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>是否只返回检测框，默认false</p>
	EnableOnlyDetectBorder *bool `json:"EnableOnlyDetectBorder,omitnil,omitempty" name:"EnableOnlyDetectBorder"`

	// <p>模型选择，默认true<br>true:  使用hunyuan多模态推理模型，推理效果更强（题目框选、手写答案坐标定位能力更优，但不返回题目选项和题目类型信息）<br>false: 使用youtu模型(结构化信息更全面，但手写答案坐标精度一般)</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`

	// <p>是否开启单题跨栏检测，默认false</p><p>true:开启，跨栏检测耗时更长（+10s）<br>false:关闭</p>
	AllowCrossColumn *bool `json:"AllowCrossColumn,omitnil,omitempty" name:"AllowCrossColumn"`
}

func (r *QuestionSplitOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionSplitOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "EnableImageCrop")
	delete(f, "EnableOnlyDetectBorder")
	delete(f, "UseNewModel")
	delete(f, "AllowCrossColumn")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QuestionSplitOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QuestionSplitOCRResponseParams struct {
	// <p>检测到的文本信息</p>
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QuestionSplitOCRResponse struct {
	*tchttp.BaseResponse
	Response *QuestionSplitOCRResponseParams `json:"Response"`
}

func (r *QuestionSplitOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QuestionSplitOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QuotaInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`
}

type RailwayTicketInfo struct {
	// 电子发票类型
	TypeOfVoucher *string `json:"TypeOfVoucher,omitnil,omitempty" name:"TypeOfVoucher"`

	// 电子客票号
	ElectronicTicketNum *string `json:"ElectronicTicketNum,omitnil,omitempty" name:"ElectronicTicketNum"`

	// 开票日期
	DateOfIssue *string `json:"DateOfIssue,omitnil,omitempty" name:"DateOfIssue"`

	// 售票或退票类型
	TypeOfBusiness *string `json:"TypeOfBusiness,omitnil,omitempty" name:"TypeOfBusiness"`

	// 始发站
	DepartureStation *string `json:"DepartureStation,omitnil,omitempty" name:"DepartureStation"`

	// 始发站英文
	PhonicsOfDepartureStation *string `json:"PhonicsOfDepartureStation,omitnil,omitempty" name:"PhonicsOfDepartureStation"`

	// 到达站
	DestinationStation *string `json:"DestinationStation,omitnil,omitempty" name:"DestinationStation"`

	// 到达站英文
	PhonicsOfDestinationStation *string `json:"PhonicsOfDestinationStation,omitnil,omitempty" name:"PhonicsOfDestinationStation"`

	// 火车号
	TrainNumber *string `json:"TrainNumber,omitnil,omitempty" name:"TrainNumber"`

	// 火车出发日期
	TravelDate *string `json:"TravelDate,omitnil,omitempty" name:"TravelDate"`

	// 始发时间
	DepartureTime *string `json:"DepartureTime,omitnil,omitempty" name:"DepartureTime"`

	// 空调特点
	AirConditioningCharacteristics *string `json:"AirConditioningCharacteristics,omitnil,omitempty" name:"AirConditioningCharacteristics"`

	// 座位类型
	SeatLevel *string `json:"SeatLevel,omitnil,omitempty" name:"SeatLevel"`

	// 火车第几车
	Carriage *string `json:"Carriage,omitnil,omitempty" name:"Carriage"`

	// 座位号
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 票价
	Fare *string `json:"Fare,omitnil,omitempty" name:"Fare"`

	// 发票号码
	ElectronicInvoiceRailwayETicketNumber *string `json:"ElectronicInvoiceRailwayETicketNumber,omitnil,omitempty" name:"ElectronicInvoiceRailwayETicketNumber"`

	// 身份证号
	IdNumber *string `json:"IdNumber,omitnil,omitempty" name:"IdNumber"`

	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 金额
	TotalAmountExcludingTax *string `json:"TotalAmountExcludingTax,omitnil,omitempty" name:"TotalAmountExcludingTax"`

	// 税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 税额
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`

	// 购买方名称
	NameOfPurchaser *string `json:"NameOfPurchaser,omitnil,omitempty" name:"NameOfPurchaser"`

	// 统一社会信用代码
	UnifiedSocialCreditCodeOfPurchaser *string `json:"UnifiedSocialCreditCodeOfPurchaser,omitnil,omitempty" name:"UnifiedSocialCreditCodeOfPurchaser"`

	// 原发票号码
	NumberOfOriginalInvoice *string `json:"NumberOfOriginalInvoice,omitnil,omitempty" name:"NumberOfOriginalInvoice"`
}

type ReasoningConfig struct {
	// <p>推理输出模式。可选值：enum（枚举值输出）、string（自由文本输出）。<br>enum：VLM 必须从 EnumValues 中选择一个值输出，适用于二值判断或分类决策。<br>string：VLM 输出自由文本，适用于需要自然语言解释的场景。</p>
	OutputMode *string `json:"OutputMode,omitnil,omitempty" name:"OutputMode"`

	// <p>枚举值集合，仅在 OutputMode=enum 时生效，设置后VLM推理结果必须精确命中此集合中的某个值，否则会返回“输出偏离枚举值”，Prompt中的指令应与枚举值匹配。</p>
	EnumValues []*string `json:"EnumValues,omitnil,omitempty" name:"EnumValues"`

	// <p>文本输出最大长度，仅在 OutputMode=string 时生效。</p><p>取值范围：[1, 500]</p>
	MaxLength *int64 `json:"MaxLength,omitnil,omitempty" name:"MaxLength"`

	// <p>是否在推理时向 VLM 传入原图进行多模态理解，不传入时默认为true。<br>true：VLM 同时接收原图和渲染后的 Prompt，具备多模态理解能力，可直接&quot;看&quot;图片内容进行推理。<br>false：不传入原图，仅以渲染后的 Prompt（含变量注入值）进行纯文本推理，适用于推理逻辑完全基于结构化出参字段（如水印文字、置信度比较等）的场景。<br>建议：当 ReasoningPrompt 中未涉及&quot;观察图片&quot;、&quot;分析图片&quot;等多模态指令，推理规则完全基于 ${变量名} 引用的文字结果时，可设为 false 以获得更低的延迟。</p>
	EnableImageInput *bool `json:"EnableImageInput,omitnil,omitempty" name:"EnableImageInput"`
}

type ReasoningResult struct {
	// <p>实际使用的推理输出模式：enum 或 string。</p>
	OutputMode *string `json:"OutputMode,omitnil,omitempty" name:"OutputMode"`

	// <p>枚举模式下的推理结果值。当 OutputMode=enum 时返回，取值对应请求中配置的 EnumValues。</p>
	EnumValue *string `json:"EnumValue,omitnil,omitempty" name:"EnumValue"`

	// <p>文本模式下的推理结果值。当 OutputMode=string 时返回，以文本形式描述推理结论。</p>
	TextValue *string `json:"TextValue,omitnil,omitempty" name:"TextValue"`

	// <p>VLM 原始输出文本（未经过结构化校验）。该字段仅用于调试，生产环境可忽略。</p>
	RawOutput *string `json:"RawOutput,omitnil,omitempty" name:"RawOutput"`

	// <p>变量替换后的用户 Prompt 文本。该字段仅用于调试，生产环境可忽略。</p>
	RenderedPrompt *string `json:"RenderedPrompt,omitnil,omitempty" name:"RenderedPrompt"`
}

// Predefined struct for user
type RecognizeAgentRequestParams struct {
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>需识别的PDF页码。仅支持PDF单页识别，当上传文件为PDF时有效。</p><p>默认值：1</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>模型选择。</p><p>枚举值：</p><ul><li>0： 推理模型。</li><li>1： 识别、推理模型。</li></ul><p>默认值：0</p>
	SelectModel *int64 `json:"SelectModel,omitnil,omitempty" name:"SelectModel"`

	// <p>任务类型。</p><p>枚举值：</p><ul><li><p>0： 全文识别。识别且输出全文内容。</p></li><li><p>1： 判断。判断输入图的内容是否为Query中的内容，返回结果为是或否。如Query:&quot;增值税发票&quot;，该任务类型下，将判断输入图是否为增值税发票，返回&quot;是&quot;或&quot;否&quot;。</p></li><li><p>2： 分类。判断输入图属于Query中具体哪个分类项。如Query:[&quot;营业执照&quot;,&quot;合同&quot;,&quot;票据&quot;]，在该任务类型下，将判断输入图是否属于&quot;营业执照&quot;、&quot;合同&quot;、&quot;票据&quot;，返回&quot;营业执照&quot;/&quot;合同&quot;/&quot;票据&quot;或&quot;均不符合&quot;。</p></li><li><p>3： 总结提炼。总结输入图与Query相关的内容。如Query:&quot;工作经历&quot;，在该任务类型下，将输出输入图中和&quot;工作经历&quot;相关的内容，或&quot;无相关内容&quot;。</p></li><li><p>4： 信息提取。按照自定义字段提取Key-Value，且支持多层级提取，详见入参SchemaItems说明。入参可参考下面的接口示例QueryType=4场景</p></li></ul><p>默认值：0</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>自定义提取字段的结构，详见SchemaList结构。仅当QueryType=4时生效。</p><p>注：.N表示数组型参数。</p>
	SchemaItems []*SchemaList `json:"SchemaItems,omitnil,omitempty" name:"SchemaItems"`

	// <p>推理任务的提示词。与QueryType搭配使用，具体说明见QueryType描述。1）仅当QueryType=1/2/3时生效，且QueryType=1/3时，长度必须为1；2）QueryType=2，Query长度必须符合2≤x≤5。</p><p>注：.N表示数组型参数。</p>
	Query []*string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>是否需要返回坐标。</p><p>默认值：false</p><p>注：仅对QueryType=4时生效，且坐标位置为 Response.ExtractFields.Polygon。</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`
}

type RecognizeAgentRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片/PDF的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>需识别的PDF页码。仅支持PDF单页识别，当上传文件为PDF时有效。</p><p>默认值：1</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>模型选择。</p><p>枚举值：</p><ul><li>0： 推理模型。</li><li>1： 识别、推理模型。</li></ul><p>默认值：0</p>
	SelectModel *int64 `json:"SelectModel,omitnil,omitempty" name:"SelectModel"`

	// <p>任务类型。</p><p>枚举值：</p><ul><li><p>0： 全文识别。识别且输出全文内容。</p></li><li><p>1： 判断。判断输入图的内容是否为Query中的内容，返回结果为是或否。如Query:&quot;增值税发票&quot;，该任务类型下，将判断输入图是否为增值税发票，返回&quot;是&quot;或&quot;否&quot;。</p></li><li><p>2： 分类。判断输入图属于Query中具体哪个分类项。如Query:[&quot;营业执照&quot;,&quot;合同&quot;,&quot;票据&quot;]，在该任务类型下，将判断输入图是否属于&quot;营业执照&quot;、&quot;合同&quot;、&quot;票据&quot;，返回&quot;营业执照&quot;/&quot;合同&quot;/&quot;票据&quot;或&quot;均不符合&quot;。</p></li><li><p>3： 总结提炼。总结输入图与Query相关的内容。如Query:&quot;工作经历&quot;，在该任务类型下，将输出输入图中和&quot;工作经历&quot;相关的内容，或&quot;无相关内容&quot;。</p></li><li><p>4： 信息提取。按照自定义字段提取Key-Value，且支持多层级提取，详见入参SchemaItems说明。入参可参考下面的接口示例QueryType=4场景</p></li></ul><p>默认值：0</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>自定义提取字段的结构，详见SchemaList结构。仅当QueryType=4时生效。</p><p>注：.N表示数组型参数。</p>
	SchemaItems []*SchemaList `json:"SchemaItems,omitnil,omitempty" name:"SchemaItems"`

	// <p>推理任务的提示词。与QueryType搭配使用，具体说明见QueryType描述。1）仅当QueryType=1/2/3时生效，且QueryType=1/3时，长度必须为1；2）QueryType=2，Query长度必须符合2≤x≤5。</p><p>注：.N表示数组型参数。</p>
	Query []*string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>是否需要返回坐标。</p><p>默认值：false</p><p>注：仅对QueryType=4时生效，且坐标位置为 Response.ExtractFields.Polygon。</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`
}

func (r *RecognizeAgentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeAgentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "PdfPageNumber")
	delete(f, "SelectModel")
	delete(f, "QueryType")
	delete(f, "SchemaItems")
	delete(f, "Query")
	delete(f, "EnableCoord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeAgentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeAgentResponseParams struct {
	// <p>返回内容。详见ListInfo。</p>
	Response []*ListInfo `json:"Response,omitnil,omitempty" name:"Response"`

	// <p>图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负。</p>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeAgentResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeAgentResponseParams `json:"Response"`
}

func (r *RecognizeAgentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeEncryptedIDCardOCRRequestParams struct {
	// <p>请求体被加密后的密文（Base64编码），本接口只支持加密传输</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>敏感数据加密信息。对传入信息有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT：身份证有照片的一面（人像面），<br>BACK：身份证有国徽的一面（国徽面），<br>该参数如果不填，将为您自动判断身份证正反面。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// <p>以下可选字段均为bool 类型，默认false：<br>CropIdCard，身份证照片裁剪（去掉证件外多余的边缘、自动矫正拍摄角度）<br>CropPortrait，人像照片裁剪（自动抠取身份证头像区域）<br>CopyWarn，复印件告警<br>BorderCheckWarn，边框不完整和框内遮挡告警<br>ReshootWarn，屏幕翻拍告警<br>DetectPsWarn，疑似存在PS痕迹告警（CardWarnType参数为 Advanced时同时开启电子身份证、水印告警）<br>TempIdWarn，临时身份证告警<br>InvalidDateWarn，身份证有效日期不合法告警<br>Quality，图片质量分数（评价图片的模糊程度）<br>MultiCardDetect，是否开启正反面同框识别（仅支持二代身份证正反页同框识别或临时身份证正反页同框识别）<br>ReflectWarn，是否开启反光检测<br>SDK 设置方式参考：Config = Json.stringify({&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true})<br>API 3.0 Explorer 设置方式参考：Config = {&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true}</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>默认值为true，打开识别结果纠正开关。开关开启后，身份证号、出生日期、性别，三个字段会进行矫正补齐，统一结果输出；若关闭此开关，以上三个字段不会进行矫正补齐，保持原始识别结果输出，若原图出现篡改情况，这三个字段的识别结果可能会不统一。</p>
	EnableRecognitionRectify *bool `json:"EnableRecognitionRectify,omitnil,omitempty" name:"EnableRecognitionRectify"`

	// <p>默认值为false。</p><p>此开关需要在反光检测开关开启下才会生效（即此开关生效的前提是config入参里的&quot;ReflectWarn&quot;:true），若EnableReflectDetail设置为true，则会返回反光点覆盖区域详情。反光点覆盖区域详情分为四部分：人像照片位置、国徽位置、识别字段位置、其他位置。一个反光点允许覆盖多个区域，且一张图片可能存在多个反光点。</p>
	EnableReflectDetail *bool `json:"EnableReflectDetail,omitnil,omitempty" name:"EnableReflectDetail"`

	// <p>Basic：使用基础卡证告警能力（含基础PS告警）； Advanced：开启进阶PS告警能力，PS告警效果更佳但需要更长耗时；建议测试对比后选用，默认值为 Basic</p>
	CardWarnType *string `json:"CardWarnType,omitnil,omitempty" name:"CardWarnType"`
}

type RecognizeEncryptedIDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>请求体被加密后的密文（Base64编码），本接口只支持加密传输</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>敏感数据加密信息。对传入信息有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>FRONT：身份证有照片的一面（人像面），<br>BACK：身份证有国徽的一面（国徽面），<br>该参数如果不填，将为您自动判断身份证正反面。</p>
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// <p>以下可选字段均为bool 类型，默认false：<br>CropIdCard，身份证照片裁剪（去掉证件外多余的边缘、自动矫正拍摄角度）<br>CropPortrait，人像照片裁剪（自动抠取身份证头像区域）<br>CopyWarn，复印件告警<br>BorderCheckWarn，边框不完整和框内遮挡告警<br>ReshootWarn，屏幕翻拍告警<br>DetectPsWarn，疑似存在PS痕迹告警（CardWarnType参数为 Advanced时同时开启电子身份证、水印告警）<br>TempIdWarn，临时身份证告警<br>InvalidDateWarn，身份证有效日期不合法告警<br>Quality，图片质量分数（评价图片的模糊程度）<br>MultiCardDetect，是否开启正反面同框识别（仅支持二代身份证正反页同框识别或临时身份证正反页同框识别）<br>ReflectWarn，是否开启反光检测<br>SDK 设置方式参考：Config = Json.stringify({&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true})<br>API 3.0 Explorer 设置方式参考：Config = {&quot;CropIdCard&quot;:true,&quot;CropPortrait&quot;:true}</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>默认值为true，打开识别结果纠正开关。开关开启后，身份证号、出生日期、性别，三个字段会进行矫正补齐，统一结果输出；若关闭此开关，以上三个字段不会进行矫正补齐，保持原始识别结果输出，若原图出现篡改情况，这三个字段的识别结果可能会不统一。</p>
	EnableRecognitionRectify *bool `json:"EnableRecognitionRectify,omitnil,omitempty" name:"EnableRecognitionRectify"`

	// <p>默认值为false。</p><p>此开关需要在反光检测开关开启下才会生效（即此开关生效的前提是config入参里的&quot;ReflectWarn&quot;:true），若EnableReflectDetail设置为true，则会返回反光点覆盖区域详情。反光点覆盖区域详情分为四部分：人像照片位置、国徽位置、识别字段位置、其他位置。一个反光点允许覆盖多个区域，且一张图片可能存在多个反光点。</p>
	EnableReflectDetail *bool `json:"EnableReflectDetail,omitnil,omitempty" name:"EnableReflectDetail"`

	// <p>Basic：使用基础卡证告警能力（含基础PS告警）； Advanced：开启进阶PS告警能力，PS告警效果更佳但需要更长耗时；建议测试对比后选用，默认值为 Basic</p>
	CardWarnType *string `json:"CardWarnType,omitnil,omitempty" name:"CardWarnType"`
}

func (r *RecognizeEncryptedIDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeEncryptedIDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EncryptedBody")
	delete(f, "Encryption")
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CardSide")
	delete(f, "Config")
	delete(f, "EnableRecognitionRectify")
	delete(f, "EnableReflectDetail")
	delete(f, "CardWarnType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeEncryptedIDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeEncryptedIDCardOCRResponseParams struct {
	// <p>姓名（人像面）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>性别（人像面）</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>民族（人像面）</p>
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// <p>出生日期（人像面）</p>
	Birth *string `json:"Birth,omitnil,omitempty" name:"Birth"`

	// <p>地址（人像面）</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>身份证号（人像面）</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>发证机关（国徽面）</p>
	Authority *string `json:"Authority,omitnil,omitempty" name:"Authority"`

	// <p>证件有效期（国徽面）</p>
	ValidDate *string `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// <p>扩展信息，不请求则不返回，具体输入参考示例3和示例4。<br>IdCard，裁剪后身份证照片的base64编码，请求 Config.CropIdCard 时返回；<br>Portrait，身份证头像照片的base64编码，请求 Config.CropPortrait 时返回；<br>Quality，图片质量分数，请求 Config.Quality 时返回（取值范围：0 ~ 100，分数越低越模糊，建议阈值≥50）;<br>BorderCodeValue，身份证边框不完整告警阈值分数，请求 Config.BorderCheckWarn时返回（取值范围：0 ~ 100，分数越低边框遮挡可能性越低，建议阈值≤50）;<br>WarnInfos，告警信息，Code 告警码列表和释义：<br>-9100 身份证有效日期不合法告警，<br>-9101 身份证边框不完整告警，<br>-9102 身份证复印件告警（黑白及彩色复印件）,<br>-9108 身份证复印件告警（仅黑白复印件），<br>-9103 身份证翻拍告警，<br>-9105 身份证框内遮挡告警，<br>-9104 临时身份证告警，<br>-9106 身份证疑似存在PS痕迹告警，<br>-9107 身份证反光告警，<br>-9110 电子身份证告警，<br>-9111 水印告警（仅CardWarnType参数为Advanced时），</p>
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// <p>反光点覆盖区域详情结果，具体内容请点击左侧链接</p>
	ReflectDetailInfos []*ReflectDetailInfo `json:"ReflectDetailInfos,omitnil,omitempty" name:"ReflectDetailInfos"`

	// <p>加密后的数据（Base64编码）</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>敏感数据加密信息</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeEncryptedIDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeEncryptedIDCardOCRResponseParams `json:"Response"`
}

func (r *RecognizeEncryptedIDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeEncryptedIDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeFormulaOCRRequestParams struct {
	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type RecognizeFormulaOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *RecognizeFormulaOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeFormulaOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeFormulaOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeFormulaOCRResponseParams struct {
	// 图片旋转角度(角度制)，文本的水平方向为 0；顺时针为正，逆时针为负
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 检测到的文本信息
	FormulaInfoList []*TextFormulaInfo `json:"FormulaInfoList,omitnil,omitempty" name:"FormulaInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeFormulaOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeFormulaOCRResponseParams `json:"Response"`
}

func (r *RecognizeFormulaOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeFormulaOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeGeneralCardWarnRequestParams struct {
	// <p>图片链接</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片base64</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>卡证类型参数，选填，不填则默认为General，枚举值：<br>（如输入图片的卡证类型明确，建议填入，可降低请求耗时）</p><p>General：系统自动分类/其他类型<br>IDCard：身份证<br>Passport：护照<br>BankCard：银行卡<br>VehicleLicense：行驶证<br>DriverLicense：驾驶证<br>BizLicense：营业执照<br>HmtResidentPermit：港澳台居住证<br>ForeignPermanentResident：外国人永居证<br>MainlandPermit：港澳台来往内地通行证<br>SocialSecurityCard：社保卡</p>
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type RecognizeGeneralCardWarnRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片链接</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片base64</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>卡证类型参数，选填，不填则默认为General，枚举值：<br>（如输入图片的卡证类型明确，建议填入，可降低请求耗时）</p><p>General：系统自动分类/其他类型<br>IDCard：身份证<br>Passport：护照<br>BankCard：银行卡<br>VehicleLicense：行驶证<br>DriverLicense：驾驶证<br>BizLicense：营业执照<br>HmtResidentPermit：港澳台居住证<br>ForeignPermanentResident：外国人永居证<br>MainlandPermit：港澳台来往内地通行证<br>SocialSecurityCard：社保卡</p>
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。</p>
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *RecognizeGeneralCardWarnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeGeneralCardWarnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "CardType")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeGeneralCardWarnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeGeneralCardWarnResponseParams struct {
	// <p>卡证类型参数，枚举值：<br>（如入参CardType未填或填入General，返回自动分类的卡证类型，未能分类的其他类型返回General；如入参CardType填入General以外的值，则不进行自动分类、返回相同的值）</p><p>General：其他类型<br>IDCard：身份证<br>Passport：护照<br>BankCard：银行卡<br>VehicleLicense：行驶证<br>DriverLicense：驾驶证<br>BizLicense：营业执照<br>HmtResidentPermit：港澳台居住证<br>ForeignPermanentResident：外国人永居证<br>MainlandPermit：港澳台来往内地通行证<br>SocialSecurityCard：社保卡</p>
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>模糊信息</p>
	Blur *GeneralCardWarnInfo `json:"Blur,omitnil,omitempty" name:"Blur"`

	// <p>边框不完整信息</p>
	BorderIncomplete *GeneralCardWarnInfo `json:"BorderIncomplete,omitnil,omitempty" name:"BorderIncomplete"`

	// <p>复印件信息</p>
	Copy *GeneralCardWarnInfo `json:"Copy,omitnil,omitempty" name:"Copy"`

	// <p>ps篡改信息</p>
	Ps *GeneralCardWarnInfo `json:"Ps,omitnil,omitempty" name:"Ps"`

	// <p>反光信息</p>
	Reflection *GeneralCardWarnInfo `json:"Reflection,omitnil,omitempty" name:"Reflection"`

	// <p>翻拍件信息</p>
	Reprint *GeneralCardWarnInfo `json:"Reprint,omitnil,omitempty" name:"Reprint"`

	// <p>是否截图</p>
	Screenshot *GeneralCardWarnInfo `json:"Screenshot,omitnil,omitempty" name:"Screenshot"`

	// <p>是否遮挡</p>
	Cover *GeneralCardWarnInfo `json:"Cover,omitnil,omitempty" name:"Cover"`

	// <p>是否重叠</p>
	Overlap *GeneralCardWarnInfo `json:"Overlap,omitnil,omitempty" name:"Overlap"`

	// <p>是否水印</p>
	Watermark *GeneralCardWarnInfo `json:"Watermark,omitnil,omitempty" name:"Watermark"`

	// <p>是否电子证照（目前仅支持电子身份证、电子营业执照识别、电子行驶证、电子驾驶证）</p>
	Electron *GeneralCardWarnInfo `json:"Electron,omitnil,omitempty" name:"Electron"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeGeneralCardWarnResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeGeneralCardWarnResponseParams `json:"Response"`
}

func (r *RecognizeGeneralCardWarnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeGeneralCardWarnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeGeneralInvoiceRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：单边介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：单边介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的票据类型列表，为空或不填表示识别全部类型。当传入单个类型时，图片均采用该票类型进行处理。
	// 暂不支持多个参数进行局部控制。
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票 ）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	// 17：医疗发票
	// 18：完税凭证
	// 19：海关缴款书
	// 20：银行回单
	// 21：网约车行程单
	// 22：海关进/出口货物报关单
	// 23：海外发票
	// 24：购物小票
	// 25：销货清单
	// -1：其他发票
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// 是否开启其他票识别，默认值为true，开启后可支持其他发票的智能识别。	
	EnableOther *bool `json:"EnableOther,omitnil,omitempty" name:"EnableOther"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	EnablePdf *bool `json:"EnablePdf,omitnil,omitempty" name:"EnablePdf"`

	// 需要识别的PDF页面的对应页码，传入时仅支持PDF单页识别，当上传文件为PDF且EnablePdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启PDF多页识别，默认值为false，开启后可同时支持多页PDF的识别返回，仅支持返回文件前30页。开启后EnablePdf和PdfPageNumber入参不进行控制。
	EnableMultiplePage *bool `json:"EnableMultiplePage,omitnil,omitempty" name:"EnableMultiplePage"`

	// 是否返回切割图片base64，默认值为false。
	EnableCutImage *bool `json:"EnableCutImage,omitnil,omitempty" name:"EnableCutImage"`

	// 是否打开字段坐标返回。默认为false。
	EnableItemPolygon *bool `json:"EnableItemPolygon,omitnil,omitempty" name:"EnableItemPolygon"`

	// 是否开启二维码识别。
	EnableQRCode *bool `json:"EnableQRCode,omitnil,omitempty" name:"EnableQRCode"`

	// 是否开启印章识别，默认为false
	EnableSeal *bool `json:"EnableSeal,omitnil,omitempty" name:"EnableSeal"`
}

type RecognizeGeneralInvoiceRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：单边介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：单边介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 需要识别的票据类型列表，为空或不填表示识别全部类型。当传入单个类型时，图片均采用该票类型进行处理。
	// 暂不支持多个参数进行局部控制。
	// 0：出租车发票
	// 1：定额发票
	// 2：火车票
	// 3：增值税发票
	// 5：机票行程单
	// 8：通用机打发票
	// 9：汽车票
	// 10：轮船票
	// 11：增值税发票（卷票 ）
	// 12：购车发票
	// 13：过路过桥费发票
	// 15：非税发票
	// 16：全电发票
	// 17：医疗发票
	// 18：完税凭证
	// 19：海关缴款书
	// 20：银行回单
	// 21：网约车行程单
	// 22：海关进/出口货物报关单
	// 23：海外发票
	// 24：购物小票
	// 25：销货清单
	// -1：其他发票
	Types []*int64 `json:"Types,omitnil,omitempty" name:"Types"`

	// 是否开启其他票识别，默认值为true，开启后可支持其他发票的智能识别。	
	EnableOther *bool `json:"EnableOther,omitnil,omitempty" name:"EnableOther"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	EnablePdf *bool `json:"EnablePdf,omitnil,omitempty" name:"EnablePdf"`

	// 需要识别的PDF页面的对应页码，传入时仅支持PDF单页识别，当上传文件为PDF且EnablePdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启PDF多页识别，默认值为false，开启后可同时支持多页PDF的识别返回，仅支持返回文件前30页。开启后EnablePdf和PdfPageNumber入参不进行控制。
	EnableMultiplePage *bool `json:"EnableMultiplePage,omitnil,omitempty" name:"EnableMultiplePage"`

	// 是否返回切割图片base64，默认值为false。
	EnableCutImage *bool `json:"EnableCutImage,omitnil,omitempty" name:"EnableCutImage"`

	// 是否打开字段坐标返回。默认为false。
	EnableItemPolygon *bool `json:"EnableItemPolygon,omitnil,omitempty" name:"EnableItemPolygon"`

	// 是否开启二维码识别。
	EnableQRCode *bool `json:"EnableQRCode,omitnil,omitempty" name:"EnableQRCode"`

	// 是否开启印章识别，默认为false
	EnableSeal *bool `json:"EnableSeal,omitnil,omitempty" name:"EnableSeal"`
}

func (r *RecognizeGeneralInvoiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeGeneralInvoiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Types")
	delete(f, "EnableOther")
	delete(f, "EnablePdf")
	delete(f, "PdfPageNumber")
	delete(f, "EnableMultiplePage")
	delete(f, "EnableCutImage")
	delete(f, "EnableItemPolygon")
	delete(f, "EnableQRCode")
	delete(f, "EnableSeal")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeGeneralInvoiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeGeneralInvoiceResponseParams struct {
	// 混贴票据识别结果，具体内容请点击左侧链接。
	MixedInvoiceItems []*InvoiceItem `json:"MixedInvoiceItems,omitnil,omitempty" name:"MixedInvoiceItems"`

	// PDF文件总页码
	TotalPDFCount *int64 `json:"TotalPDFCount,omitnil,omitempty" name:"TotalPDFCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeGeneralInvoiceResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeGeneralInvoiceResponseParams `json:"Response"`
}

func (r *RecognizeGeneralInvoiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeGeneralInvoiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeMedicalInvoiceOCRRequestParams struct {
	// 图片的Base64 值。支持的文件格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载文件经Base64编码后不超过 10M。文件下载时间不超过 3 秒。输入参数 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的Url 地址。支持的文件格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载文件经 Base64 编码后不超过 10M。文件下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否需要返回识别出的文本行在原图上的四点坐标，默认不返回
	ReturnVertex *bool `json:"ReturnVertex,omitnil,omitempty" name:"ReturnVertex"`

	// 是否需要返回识别出的文本行在旋转纠正之后的图像中的四点坐标，默认不返回
	ReturnCoord *bool `json:"ReturnCoord,omitnil,omitempty" name:"ReturnCoord"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type RecognizeMedicalInvoiceOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的Base64 值。支持的文件格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载文件经Base64编码后不超过 10M。文件下载时间不超过 3 秒。输入参数 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的Url 地址。支持的文件格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载文件经 Base64 编码后不超过 10M。文件下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否需要返回识别出的文本行在原图上的四点坐标，默认不返回
	ReturnVertex *bool `json:"ReturnVertex,omitnil,omitempty" name:"ReturnVertex"`

	// 是否需要返回识别出的文本行在旋转纠正之后的图像中的四点坐标，默认不返回
	ReturnCoord *bool `json:"ReturnCoord,omitnil,omitempty" name:"ReturnCoord"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *RecognizeMedicalInvoiceOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeMedicalInvoiceOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "ReturnVertex")
	delete(f, "ReturnCoord")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeMedicalInvoiceOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeMedicalInvoiceOCRResponseParams struct {
	// 识别出的字段信息
	MedicalInvoiceInfos []*MedicalInvoiceInfo `json:"MedicalInvoiceInfos,omitnil,omitempty" name:"MedicalInvoiceInfos"`

	// 图片旋转角度（角度制），文本的水平方向为0°，顺时针为正，逆时针为负。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeMedicalInvoiceOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeMedicalInvoiceOCRResponseParams `json:"Response"`
}

func (r *RecognizeMedicalInvoiceOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeMedicalInvoiceOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeStoreNameRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type RecognizeStoreNameRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *RecognizeStoreNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeStoreNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeStoreNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeStoreNameResponseParams struct {
	// 门头照名称
	StoreInfo []*StoreInfo `json:"StoreInfo,omitnil,omitempty" name:"StoreInfo"`

	// 图片旋转角度（角度制），文本的水平方向为0°，顺时针为正，逆时针为负
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 门头照标签
	StoreLabel []*string `json:"StoreLabel,omitnil,omitempty" name:"StoreLabel"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeStoreNameResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeStoreNameResponseParams `json:"Response"`
}

func (r *RecognizeStoreNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeStoreNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeTableAccurateOCRRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，且长宽比小于3（短边分辨率大于600, 长边分辨率小于等于短边分辨率的三倍）。支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，且长宽比小于3（短边分辨率大于600, 长边分辨率小于等于短边分辨率的三倍）。支持PNG、JPG、JPEG、BMP、PDF格式。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否使用新模型</p><p>枚举值：</p><ul><li>false： 使用当前默认模型，耗时短且支持坐标返回</li><li>true： 使用新模型，复杂表格识别效果更好，耗时稍长</li></ul><p>默认值：false</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`

	// <p>是否输出单元格坐标。注：仅当UseNewModel=true时支持。</p><p>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`
}

type RecognizeTableAccurateOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，且长宽比小于3（短边分辨率大于600, 长边分辨率小于等于短边分辨率的三倍）。支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片/PDF经Base64编码后不超过 10M，分辨率建议600*800以上，且长宽比小于3（短边分辨率大于600, 长边分辨率小于等于短边分辨率的三倍）。支持PNG、JPG、JPEG、BMP、PDF格式。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF有效，默认值为1。</p>
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>是否使用新模型</p><p>枚举值：</p><ul><li>false： 使用当前默认模型，耗时短且支持坐标返回</li><li>true： 使用新模型，复杂表格识别效果更好，耗时稍长</li></ul><p>默认值：false</p>
	UseNewModel *bool `json:"UseNewModel,omitnil,omitempty" name:"UseNewModel"`

	// <p>是否输出单元格坐标。注：仅当UseNewModel=true时支持。</p><p>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`
}

func (r *RecognizeTableAccurateOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeTableAccurateOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "PdfPageNumber")
	delete(f, "UseNewModel")
	delete(f, "EnableTableCellCoord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeTableAccurateOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeTableAccurateOCRResponseParams struct {
	// <p>检测到的文本信息，具体内容请点击左侧链接。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableDetections []*TableInfo `json:"TableDetections,omitnil,omitempty" name:"TableDetections"`

	// <p>Base64 编码后的 Excel 数据。</p>
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>图片为PDF时，返回PDF的总页数，默认为0</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PdfPageSize *int64 `json:"PdfPageSize,omitnil,omitempty" name:"PdfPageSize"`

	// <p>图片旋转角度（角度制），文本的水平方向为0°。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeTableAccurateOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeTableAccurateOCRResponseParams `json:"Response"`
}

func (r *RecognizeTableAccurateOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeTableAccurateOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeTableOCRRequestParams struct {
	// 图片/PDF的 Base64 值。
	// 要求图片/PDF经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。
	// 要求图片/PDF经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 语言，zh：中英文（默认）jap：日文
	TableLanguage *string `json:"TableLanguage,omitnil,omitempty" name:"TableLanguage"`
}

type RecognizeTableOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Base64 值。
	// 要求图片/PDF经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。
	// 要求图片/PDF经Base64编码后不超过 7M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 语言，zh：中英文（默认）jap：日文
	TableLanguage *string `json:"TableLanguage,omitnil,omitempty" name:"TableLanguage"`
}

func (r *RecognizeTableOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeTableOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "TableLanguage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeTableOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeTableOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TableDetections []*TableDetectInfo `json:"TableDetections,omitnil,omitempty" name:"TableDetections"`

	// Base64 编码后的 Excel 数据。
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 图片为PDF时，返回PDF的总页数，默认为0
	PdfPageSize *int64 `json:"PdfPageSize,omitnil,omitempty" name:"PdfPageSize"`

	// 图片旋转角度（角度制），文本的水平方向为0°，统一以逆时针方向旋转，逆时针为负，角度范围为-360°至0°。
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeTableOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeTableOCRResponseParams `json:"Response"`
}

func (r *RecognizeTableOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeTableOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeThaiIDCardOCRRequestParams struct {
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>卡证背面图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	BackImageBase64 *string `json:"BackImageBase64,omitnil,omitempty" name:"BackImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>卡证背面图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	BackImageUrl *string `json:"BackImageUrl,omitnil,omitempty" name:"BackImageUrl"`

	// <p>图片开关。默认为false，不返回泰国身份证头像照片的base64编码。<br>设置为true时，返回旋转矫正后的泰国身份证头像照片的base64编码</p>
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

type RecognizeThaiIDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>卡证背面图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	BackImageBase64 *string `json:"BackImageBase64,omitnil,omitempty" name:"BackImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>卡证背面图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	BackImageUrl *string `json:"BackImageUrl,omitnil,omitempty" name:"BackImageUrl"`

	// <p>图片开关。默认为false，不返回泰国身份证头像照片的base64编码。<br>设置为true时，返回旋转矫正后的泰国身份证头像照片的base64编码</p>
	CropPortrait *bool `json:"CropPortrait,omitnil,omitempty" name:"CropPortrait"`
}

func (r *RecognizeThaiIDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeThaiIDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "BackImageBase64")
	delete(f, "ImageUrl")
	delete(f, "BackImageUrl")
	delete(f, "CropPortrait")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeThaiIDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeThaiIDCardOCRResponseParams struct {
	// <p>身份证号码</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>泰文姓名</p>
	ThaiName *string `json:"ThaiName,omitnil,omitempty" name:"ThaiName"`

	// <p>英文姓名</p>
	EnFirstName *string `json:"EnFirstName,omitnil,omitempty" name:"EnFirstName"`

	// <p>英文姓名</p>
	EnLastName *string `json:"EnLastName,omitnil,omitempty" name:"EnLastName"`

	// <p>泰文签发日期</p>
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// <p>泰文到期日期</p>
	ExpirationDate *string `json:"ExpirationDate,omitnil,omitempty" name:"ExpirationDate"`

	// <p>英文签发日期</p>
	EnIssueDate *string `json:"EnIssueDate,omitnil,omitempty" name:"EnIssueDate"`

	// <p>英文到期日期</p>
	EnExpirationDate *string `json:"EnExpirationDate,omitnil,omitempty" name:"EnExpirationDate"`

	// <p>泰文出生日期</p>
	Birthday *string `json:"Birthday,omitnil,omitempty" name:"Birthday"`

	// <p>英文出生日期</p>
	EnBirthday *string `json:"EnBirthday,omitnil,omitempty" name:"EnBirthday"`

	// <p>宗教信仰</p>
	Religion *string `json:"Religion,omitnil,omitempty" name:"Religion"`

	// <p>序列号</p>
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// <p>地址</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>背面号码</p>
	LaserID *string `json:"LaserID,omitnil,omitempty" name:"LaserID"`

	// <p>证件人像照片抠取</p>
	PortraitImage *string `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`

	// <p>告警码<br>-9101 证件边框不完整告警<br>-9102 证件复印件告警<br>-9103 证件翻拍告警<br>-9104 证件PS告警<br>-9107 证件反光告警<br>-9108 证件模糊告警<br>-9109 告警能力未开通</p>
	WarnCardInfos []*int64 `json:"WarnCardInfos,omitnil,omitempty" name:"WarnCardInfos"`

	// <p>该字段已废弃， 将固定返回&quot;1&quot;，不建议使用。</p>
	//
	// Deprecated: AdvancedInfo is deprecated.
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// <p>卡证正面图片中，证件主体的数量（仅请求曼谷地域[ap-bangkok]返回）</p>
	CardCount *int64 `json:"CardCount,omitnil,omitempty" name:"CardCount"`

	// <p>泰文姓名</p>
	ThaiFirstName *string `json:"ThaiFirstName,omitnil,omitempty" name:"ThaiFirstName"`

	// <p>泰文姓名</p>
	ThaiLastName *string `json:"ThaiLastName,omitnil,omitempty" name:"ThaiLastName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeThaiIDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeThaiIDCardOCRResponseParams `json:"Response"`
}

func (r *RecognizeThaiIDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeThaiIDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeValidIDCardOCRRequestParams struct {
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>0 自动，自动判断输入证件的类型<br>1 身份证人像面，指定输入证件类型为二代身份证人像面<br>2 身份证国徽面，指定输入证件类型为二代身份证国徽面<br>3 身份证人像国徽面，指定输入证件类型为二代身份证人像面或者国徽面<br>4 临时身份证人像面，指定输入证件类型为临时身份证人像面<br>5 临时身份证国徽面，指定输入证件类型为临时身份证国徽面<br>6 临时身份证人像国徽面，指定输入证件类型为临时身份证人像面或者国徽面<br>7 港澳台居住证人像面，指定输入证件类型为港澳台居住证人像面<br>8 港澳台居住证国徽面，指定输入证件类型为港澳台居住证国徽面<br>9 港澳台居住证人像国徽面，指定输入证件类型为港澳台居住证人像面或者国徽面<br>10 外国人永久居留身份证人像面，指定输入证件类型为外国人永久居留证人像面<br>11 外国人永久居留身份证国徽面，指定输入证件类型为外国人永久居留证国徽面<br>12 外国人永久居留身份证人像国徽面，指定输入证件类型为外国人永久居留证人像或者国徽面<br>该参数如果不填，将为您自动判断卡证类型。</p>
	CardType *int64 `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>默认值为false，打开返回证件头像切图。</p>
	EnablePortrait *bool `json:"EnablePortrait,omitnil,omitempty" name:"EnablePortrait"`

	// <p>默认值为false，打开返回证件主体切图。</p>
	EnableCropImage *bool `json:"EnableCropImage,omitnil,omitempty" name:"EnableCropImage"`

	// <p>默认值为false，打开返回边缘完整性判断。</p>
	EnableBorderCheck *bool `json:"EnableBorderCheck,omitnil,omitempty" name:"EnableBorderCheck"`

	// <p>默认值为false，打开返回证件是否被遮挡。</p>
	EnableOcclusionCheck *bool `json:"EnableOcclusionCheck,omitnil,omitempty" name:"EnableOcclusionCheck"`

	// <p>默认值为false，打开返回证件是否存在复印。</p>
	EnableCopyCheck *bool `json:"EnableCopyCheck,omitnil,omitempty" name:"EnableCopyCheck"`

	// <p>默认值为false，打开返回证件是否存在屏幕翻拍。</p>
	EnableReshootCheck *bool `json:"EnableReshootCheck,omitnil,omitempty" name:"EnableReshootCheck"`

	// <p>默认值为false，打开返回是否存在反光。</p>
	EnableReflectCheck *bool `json:"EnableReflectCheck,omitnil,omitempty" name:"EnableReflectCheck"`

	// <p>默认值为false，打开返回证件是否存在PS。类型为：临时、港澳台居住证、外国人居住证失效</p>
	EnablePSCheck *bool `json:"EnablePSCheck,omitnil,omitempty" name:"EnablePSCheck"`

	// <p>默认值为false，打开返回字段级反光和字段级完整性告警。类型为：临时、港澳台居住证、外国人居住证失效</p>
	EnableWordCheck *bool `json:"EnableWordCheck,omitnil,omitempty" name:"EnableWordCheck"`

	// <p>默认值为false，打开返回证件是否模糊。</p>
	EnableQualityCheck *bool `json:"EnableQualityCheck,omitnil,omitempty" name:"EnableQualityCheck"`

	// <p>默认值为false，打开返回是否存在电子身份证判断。</p>
	EnableElectronCheck *bool `json:"EnableElectronCheck,omitnil,omitempty" name:"EnableElectronCheck"`
}

type RecognizeValidIDCardOCRRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>0 自动，自动判断输入证件的类型<br>1 身份证人像面，指定输入证件类型为二代身份证人像面<br>2 身份证国徽面，指定输入证件类型为二代身份证国徽面<br>3 身份证人像国徽面，指定输入证件类型为二代身份证人像面或者国徽面<br>4 临时身份证人像面，指定输入证件类型为临时身份证人像面<br>5 临时身份证国徽面，指定输入证件类型为临时身份证国徽面<br>6 临时身份证人像国徽面，指定输入证件类型为临时身份证人像面或者国徽面<br>7 港澳台居住证人像面，指定输入证件类型为港澳台居住证人像面<br>8 港澳台居住证国徽面，指定输入证件类型为港澳台居住证国徽面<br>9 港澳台居住证人像国徽面，指定输入证件类型为港澳台居住证人像面或者国徽面<br>10 外国人永久居留身份证人像面，指定输入证件类型为外国人永久居留证人像面<br>11 外国人永久居留身份证国徽面，指定输入证件类型为外国人永久居留证国徽面<br>12 外国人永久居留身份证人像国徽面，指定输入证件类型为外国人永久居留证人像或者国徽面<br>该参数如果不填，将为您自动判断卡证类型。</p>
	CardType *int64 `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>默认值为false，打开返回证件头像切图。</p>
	EnablePortrait *bool `json:"EnablePortrait,omitnil,omitempty" name:"EnablePortrait"`

	// <p>默认值为false，打开返回证件主体切图。</p>
	EnableCropImage *bool `json:"EnableCropImage,omitnil,omitempty" name:"EnableCropImage"`

	// <p>默认值为false，打开返回边缘完整性判断。</p>
	EnableBorderCheck *bool `json:"EnableBorderCheck,omitnil,omitempty" name:"EnableBorderCheck"`

	// <p>默认值为false，打开返回证件是否被遮挡。</p>
	EnableOcclusionCheck *bool `json:"EnableOcclusionCheck,omitnil,omitempty" name:"EnableOcclusionCheck"`

	// <p>默认值为false，打开返回证件是否存在复印。</p>
	EnableCopyCheck *bool `json:"EnableCopyCheck,omitnil,omitempty" name:"EnableCopyCheck"`

	// <p>默认值为false，打开返回证件是否存在屏幕翻拍。</p>
	EnableReshootCheck *bool `json:"EnableReshootCheck,omitnil,omitempty" name:"EnableReshootCheck"`

	// <p>默认值为false，打开返回是否存在反光。</p>
	EnableReflectCheck *bool `json:"EnableReflectCheck,omitnil,omitempty" name:"EnableReflectCheck"`

	// <p>默认值为false，打开返回证件是否存在PS。类型为：临时、港澳台居住证、外国人居住证失效</p>
	EnablePSCheck *bool `json:"EnablePSCheck,omitnil,omitempty" name:"EnablePSCheck"`

	// <p>默认值为false，打开返回字段级反光和字段级完整性告警。类型为：临时、港澳台居住证、外国人居住证失效</p>
	EnableWordCheck *bool `json:"EnableWordCheck,omitnil,omitempty" name:"EnableWordCheck"`

	// <p>默认值为false，打开返回证件是否模糊。</p>
	EnableQualityCheck *bool `json:"EnableQualityCheck,omitnil,omitempty" name:"EnableQualityCheck"`

	// <p>默认值为false，打开返回是否存在电子身份证判断。</p>
	EnableElectronCheck *bool `json:"EnableElectronCheck,omitnil,omitempty" name:"EnableElectronCheck"`
}

func (r *RecognizeValidIDCardOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeValidIDCardOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CardType")
	delete(f, "EnablePortrait")
	delete(f, "EnableCropImage")
	delete(f, "EnableBorderCheck")
	delete(f, "EnableOcclusionCheck")
	delete(f, "EnableCopyCheck")
	delete(f, "EnableReshootCheck")
	delete(f, "EnableReflectCheck")
	delete(f, "EnablePSCheck")
	delete(f, "EnableWordCheck")
	delete(f, "EnableQualityCheck")
	delete(f, "EnableElectronCheck")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RecognizeValidIDCardOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RecognizeValidIDCardOCRResponseParams struct {
	// <p>卡证类型<br>身份证人像面<br>身份证国徽面</p><p>临时身份证人像面<br>临时身份证人像面</p><p>港澳台居住证人像面<br>港澳台居住证国徽面</p><p>外国人永久居留证人像面<br>外国人永久居留证国徽面</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>身份证信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IDCardInfo *IDCardInfo `json:"IDCardInfo,omitnil,omitempty" name:"IDCardInfo"`

	// <p>临时身份证信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TemporaryIDCardInfo *TemporaryIDCardInfo `json:"TemporaryIDCardInfo,omitnil,omitempty" name:"TemporaryIDCardInfo"`

	// <p>港澳台居住证信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResidencePermitInfo *ResidencePermitInfo `json:"ResidencePermitInfo,omitnil,omitempty" name:"ResidencePermitInfo"`

	// <p>外国人永久居留证信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermanentResidencePermitInfo *PermanentResidencePermitInfo `json:"PermanentResidencePermitInfo,omitnil,omitempty" name:"PermanentResidencePermitInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RecognizeValidIDCardOCRResponse struct {
	*tchttp.BaseResponse
	Response *RecognizeValidIDCardOCRResponseParams `json:"Response"`
}

func (r *RecognizeValidIDCardOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RecognizeValidIDCardOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ReconstructDocumentFailedPage struct {
	// <p>解析失败页码。</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`
}

type Rect struct {
	// <p>左上角x</p>
	X *int64 `json:"X,omitnil,omitempty" name:"X"`

	// <p>左上角y</p>
	Y *int64 `json:"Y,omitnil,omitempty" name:"Y"`

	// <p>宽度</p><p>单位：px</p>
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// <p>高度</p><p>单位：px</p>
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`
}

type RedLetterInvoiceItem struct {
	// <p>红字发票代码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>红字发票号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>红字开票日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>红字发票状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`
}

type ReflectDetailInfo struct {
	// NationalEmblem 国徽位置
	// Portrait 人像照片位置
	// RecognitionField 识别字段位置
	// Others 其他位置
	Position *string `json:"Position,omitnil,omitempty" name:"Position"`
}

type RequestIdInfo struct {
	// 请求 api 的 requestid
	ApiRequestId *string `json:"ApiRequestId,omitnil,omitempty" name:"ApiRequestId"`

	// 请求 api 的错误码
	ApiErrorCode *string `json:"ApiErrorCode,omitnil,omitempty" name:"ApiErrorCode"`

	// 告警码
	WarnCodes []*int64 `json:"WarnCodes,omitnil,omitempty" name:"WarnCodes"`
}

type RerankResult struct {
	// 文档在输入 Docs 列表中的索引，从 0 开始，用于回溯原文档。
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 文档与查询内容的相关性得分，数值越大越相关。
	Score *float64 `json:"Score,omitnil,omitempty" name:"Score"`
}

// Predefined struct for user
type ResidenceBookletOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type ResidenceBookletOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *ResidenceBookletOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResidenceBookletOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResidenceBookletOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResidenceBookletOCRResponseParams struct {
	// 户号
	HouseholdNumber *string `json:"HouseholdNumber,omitnil,omitempty" name:"HouseholdNumber"`

	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 性别
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 出生地
	BirthPlace *string `json:"BirthPlace,omitnil,omitempty" name:"BirthPlace"`

	// 民族
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 籍贯
	NativePlace *string `json:"NativePlace,omitnil,omitempty" name:"NativePlace"`

	// 出生日期
	BirthDate *string `json:"BirthDate,omitnil,omitempty" name:"BirthDate"`

	// 公民身份证件编号
	IdCardNumber *string `json:"IdCardNumber,omitnil,omitempty" name:"IdCardNumber"`

	// 文化程度
	EducationDegree *string `json:"EducationDegree,omitnil,omitempty" name:"EducationDegree"`

	// 服务处所
	ServicePlace *string `json:"ServicePlace,omitnil,omitempty" name:"ServicePlace"`

	// 户别
	Household *string `json:"Household,omitnil,omitempty" name:"Household"`

	// 住址
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 承办人签章文字
	Signature *string `json:"Signature,omitnil,omitempty" name:"Signature"`

	// 签发日期
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// 户主页编号
	HomePageNumber *string `json:"HomePageNumber,omitnil,omitempty" name:"HomePageNumber"`

	// 户主姓名
	HouseholderName *string `json:"HouseholderName,omitnil,omitempty" name:"HouseholderName"`

	// 户主或与户主关系
	Relationship *string `json:"Relationship,omitnil,omitempty" name:"Relationship"`

	// 本市（县）其他住址
	OtherAddresses *string `json:"OtherAddresses,omitnil,omitempty" name:"OtherAddresses"`

	// 宗教信仰
	ReligiousBelief *string `json:"ReligiousBelief,omitnil,omitempty" name:"ReligiousBelief"`

	// 身高
	Height *string `json:"Height,omitnil,omitempty" name:"Height"`

	// 血型
	BloodType *string `json:"BloodType,omitnil,omitempty" name:"BloodType"`

	// 婚姻状况
	MaritalStatus *string `json:"MaritalStatus,omitnil,omitempty" name:"MaritalStatus"`

	// 兵役状况
	VeteranStatus *string `json:"VeteranStatus,omitnil,omitempty" name:"VeteranStatus"`

	// 职业
	Profession *string `json:"Profession,omitnil,omitempty" name:"Profession"`

	// 何时由何地迁来本市(县)
	MoveToCityInformation *string `json:"MoveToCityInformation,omitnil,omitempty" name:"MoveToCityInformation"`

	// 何时由何地迁来本址
	MoveToSiteInformation *string `json:"MoveToSiteInformation,omitnil,omitempty" name:"MoveToSiteInformation"`

	// 登记日期
	RegistrationDate *string `json:"RegistrationDate,omitnil,omitempty" name:"RegistrationDate"`

	// 曾用名
	FormerName *string `json:"FormerName,omitnil,omitempty" name:"FormerName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResidenceBookletOCRResponse struct {
	*tchttp.BaseResponse
	Response *ResidenceBookletOCRResponseParams `json:"Response"`
}

func (r *ResidenceBookletOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResidenceBookletOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResidencePermitInfo struct {
	// 姓名（人像面）
	Name *ContentInfo `json:"Name,omitnil,omitempty" name:"Name"`

	// 性别（人像面）
	Sex *ContentInfo `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 民族（人像面）
	Nation *ContentInfo `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 出生日期（人像面）
	Birth *ContentInfo `json:"Birth,omitnil,omitempty" name:"Birth"`

	// 地址（人像面）
	Address *ContentInfo `json:"Address,omitnil,omitempty" name:"Address"`

	// 公民身份号码（人像面）
	IdNum *ContentInfo `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 发证机关（国徽面）
	Authority *ContentInfo `json:"Authority,omitnil,omitempty" name:"Authority"`

	// 证件有效期（国徽面）
	ValidDate *ContentInfo `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// WarnInfos，告警信息
	WarnInfos *CardWarnInfo `json:"WarnInfos,omitnil,omitempty" name:"WarnInfos"`

	// IdCard，裁剪后身份证照片的base64编码，请求 EnableCropImage 时返回；
	CardImage *ContentInfo `json:"CardImage,omitnil,omitempty" name:"CardImage"`

	// Portrait，身份证头像照片的base64编码，请求 EnablePortrait 时返回；
	PortraitImage *ContentInfo `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`

	// 通行证号码，港澳台居住证国徽面 返回该字段
	PassNum *ContentInfo `json:"PassNum,omitnil,omitempty" name:"PassNum"`

	// 签发次数，港澳台居住证国徽面 返回该字段
	IssueNum *ContentInfo `json:"IssueNum,omitnil,omitempty" name:"IssueNum"`
}

type ResultList struct {
	// <p>题干</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Question []*Element `json:"Question,omitnil,omitempty" name:"Question"`

	// <p>选项</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Option []*Element `json:"Option,omitnil,omitempty" name:"Option"`

	// <p>插图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Figure []*Element `json:"Figure,omitnil,omitempty" name:"Figure"`

	// <p>表格</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Table []*Element `json:"Table,omitnil,omitempty" name:"Table"`

	// <p>答案</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Answer []*Element `json:"Answer,omitnil,omitempty" name:"Answer"`

	// <p>解析</p>
	Parse []*Element `json:"Parse,omitnil,omitempty" name:"Parse"`

	// <p>整题的坐标，多页单题跨页/单页单题跨栏场景下，存在一道题有多个坐标</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Coord []*Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`

	// <p>单题跨栏/跨页场景下：配合CoordPageIndex一起使用，支持多坐标显示在不同页，按顺序对齐</p><p>默认值：[]</p>
	CoordPageIndex []*int64 `json:"CoordPageIndex,omitnil,omitempty" name:"CoordPageIndex"`

	// <p>【批改 API 专属特性】返回步骤批改场景下的正确答案内容</p>
	RightAnswer *string `json:"RightAnswer,omitnil,omitempty" name:"RightAnswer"`

	// <p>学科（如语文、数学、英语）</p>
	Subject *string `json:"Subject,omitnil,omitempty" name:"Subject"`

	// <p>返回题目的知识点内容</p>
	KnowledgePoints []*string `json:"KnowledgePoints,omitnil,omitempty" name:"KnowledgePoints"`

	// <p>【批改 API 专属特性】</p><ol><li>当ModelType= yuanbao_correction_model 且快速模式下，通过该字段返回题目维度的答案解析</li><li>其他批改配置参数情况，该字段返回空，通过AnswerElement. AnswerAnalysis返回答案维度答案解析</li></ol>
	AnswerAnalysis *string `json:"AnswerAnalysis,omitnil,omitempty" name:"AnswerAnalysis"`

	// <p>年级：小学/初中/高中</p>
	Grade *string `json:"Grade,omitnil,omitempty" name:"Grade"`

	// <p>【批改 API专属特性】返回题目维度的批改置信度（0-100）值越高表示答案准确度越高<br>备注：仅有ModelType=youtu_correction_model模型且非快速模式支持返回。</p>
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`
}

// Predefined struct for user
type RideHailingDriverLicenseOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500\*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type RideHailingDriverLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500\*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *RideHailingDriverLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RideHailingDriverLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RideHailingDriverLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RideHailingDriverLicenseOCRResponseParams struct {
	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 证号，对应网约车驾驶证字段：证号/从业资格证号/驾驶员证号/身份证号
	LicenseNumber *string `json:"LicenseNumber,omitnil,omitempty" name:"LicenseNumber"`

	// 有效起始日期
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 有效期截止时间，对应网约车驾驶证字段：有效期至/营运期限止
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 初始发证日期，对应网约车驾驶证字段：初始领证日期/发证日期
	ReleaseDate *string `json:"ReleaseDate,omitnil,omitempty" name:"ReleaseDate"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RideHailingDriverLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *RideHailingDriverLicenseOCRResponseParams `json:"Response"`
}

func (r *RideHailingDriverLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RideHailingDriverLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RideHailingTransportLicenseOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500\*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type RideHailingTransportLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500\*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *RideHailingTransportLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RideHailingTransportLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RideHailingTransportLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RideHailingTransportLicenseOCRResponseParams struct {
	// 交运管许可字号。
	OperationLicenseNumber *string `json:"OperationLicenseNumber,omitnil,omitempty" name:"OperationLicenseNumber"`

	// 车辆所有人，对应网约车运输证字段：车辆所有人/车主名称/业户名称。
	VehicleOwner *string `json:"VehicleOwner,omitnil,omitempty" name:"VehicleOwner"`

	// 车牌号码，对应网约车运输证字段：车牌号码/车辆号牌。
	VehicleNumber *string `json:"VehicleNumber,omitnil,omitempty" name:"VehicleNumber"`

	// 有效起始日期。
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 有效期截止时间，对应网约车运输证字段：有效期至/营运期限止。
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 初始发证日期，对应网约车运输证字段：初始领证日期/发证日期。
	ReleaseDate *string `json:"ReleaseDate,omitnil,omitempty" name:"ReleaseDate"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RideHailingTransportLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *RideHailingTransportLicenseOCRResponseParams `json:"Response"`
}

func (r *RideHailingTransportLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RideHailingTransportLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunRerankRequestParams struct {
	// <p>选择模型。<br>0：Rerank-2b<br>1：Rerank-0.6b</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>查询内容。用于匹配的query，即用户检索意图。</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>文档内容列表。</p>
	Docs []*string `json:"Docs,omitnil,omitempty" name:"Docs"`
}

type RunRerankRequest struct {
	*tchttp.BaseRequest
	
	// <p>选择模型。<br>0：Rerank-2b<br>1：Rerank-0.6b</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>查询内容。用于匹配的query，即用户检索意图。</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>文档内容列表。</p>
	Docs []*string `json:"Docs,omitnil,omitempty" name:"Docs"`
}

func (r *RunRerankRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunRerankRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Model")
	delete(f, "Query")
	delete(f, "Docs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunRerankRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunRerankResponseParams struct {
	// <p>重排序后的结果列表，按相关性得分从高到低排列。</p>
	Results []*RerankResult `json:"Results,omitnil,omitempty" name:"Results"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunRerankResponse struct {
	*tchttp.BaseResponse
	Response *RunRerankResponseParams `json:"Response"`
}

func (r *RunRerankResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunRerankResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SaleInventory struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`
}

type SceneWarnInfo struct {
	// <p>是否存在该提示</p>
	IsWarn *bool `json:"IsWarn,omitnil,omitempty" name:"IsWarn"`

	// <p>风险程度（0-1）</p>
	RiskConfidence *float64 `json:"RiskConfidence,omitnil,omitempty" name:"RiskConfidence"`

	// <p>提示位置四点坐标，仅部分提示类型支持返回提示位置坐标</p>
	Polygon []*Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`
}

type SchemaList struct {
	// <p>自定义需提取的字段名称。注：若需提取多个字段，可定义多个KeyName。</p>
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// <p>字段类型。</p><p>枚举值：</p><ul><li>0： 表示KeyName为简单字段（如姓名、性别等）。</li><li>1： 表示KeyName为数组对象（如工作经历、教育经历列表）。</li></ul>
	KeyType *int64 `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// <p>补充提取字段的描述。</p>
	KeyPrompt *string `json:"KeyPrompt,omitnil,omitempty" name:"KeyPrompt"`

	// <p>嵌套SchemaList结构，最多支持嵌套三层。注：仅当KeyType=1时生效。</p>
	SubItems []*SchemaList `json:"SubItems,omitnil,omitempty" name:"SubItems"`
}

type SealInfo struct {
	// 印章主体内容
	SealBody *string `json:"SealBody,omitnil,omitempty" name:"SealBody"`

	// 印章坐标
	Location *Rect `json:"Location,omitnil,omitempty" name:"Location"`

	// 印章其它文本内容
	OtherTexts []*string `json:"OtherTexts,omitnil,omitempty" name:"OtherTexts"`

	// 印章类型，表示为:
	// 圆形印章：0
	// 椭圆形印章：1
	// 方形印章：2
	// 菱形印章：3
	// 三角形印章：4
	SealShape *string `json:"SealShape,omitnil,omitempty" name:"SealShape"`
}

// Predefined struct for user
type SealOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	EnablePdf *bool `json:"EnablePdf,omitnil,omitempty" name:"EnablePdf"`

	// 需要识别的PDF页面的对应页码，传入时仅支持PDF单页识别，当上传文件为PDF且EnablePdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type SealOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 10M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	EnablePdf *bool `json:"EnablePdf,omitnil,omitempty" name:"EnablePdf"`

	// 需要识别的PDF页面的对应页码，传入时仅支持PDF单页识别，当上传文件为PDF且EnablePdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *SealOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SealOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "EnablePdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SealOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SealOCRResponseParams struct {
	// 印章内容
	SealBody *string `json:"SealBody,omitnil,omitempty" name:"SealBody"`

	// 印章坐标
	Location *Rect `json:"Location,omitnil,omitempty" name:"Location"`

	// 其它文本内容
	OtherTexts []*string `json:"OtherTexts,omitnil,omitempty" name:"OtherTexts"`

	// 全部印章信息
	SealInfos []*SealInfo `json:"SealInfos,omitnil,omitempty" name:"SealInfos"`

	// 印章类型，表示为：
	// 圆形印章：0
	// 椭圆形印章：1
	// 方形印章：2
	// 菱形印章：3
	// 三角形印章：4
	SealShape *string `json:"SealShape,omitnil,omitempty" name:"SealShape"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SealOCRResponse struct {
	*tchttp.BaseResponse
	Response *SealOCRResponseParams `json:"Response"`
}

func (r *SealOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SealOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ShippingInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 姓名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 出发车站
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// 到达车站
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// 票价
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 币种
	CurrencyCode *string `json:"CurrencyCode,omitnil,omitempty" name:"CurrencyCode"`
}

type ShoppingReceipt struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`
}

type SingleInvoiceInfo struct {
	// 识别出的字段名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 字段属于第几行，用于相同字段的排版，如发票明细表格项目，普通字段使用默认值为-1，表示无列排版。
	Row *int64 `json:"Row,omitnil,omitempty" name:"Row"`
}

type SingleInvoiceItem struct {
	// 增值税专用发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatSpecialInvoice *VatInvoiceInfo `json:"VatSpecialInvoice,omitnil,omitempty" name:"VatSpecialInvoice"`

	// 增值税普通发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatCommonInvoice *VatInvoiceInfo `json:"VatCommonInvoice,omitnil,omitempty" name:"VatCommonInvoice"`

	// 增值税电子普通发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicCommonInvoice *VatInvoiceInfo `json:"VatElectronicCommonInvoice,omitnil,omitempty" name:"VatElectronicCommonInvoice"`

	// 增值税电子专用发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicSpecialInvoice *VatInvoiceInfo `json:"VatElectronicSpecialInvoice,omitnil,omitempty" name:"VatElectronicSpecialInvoice"`

	// 区块链电子发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicInvoiceBlockchain *VatInvoiceInfo `json:"VatElectronicInvoiceBlockchain,omitnil,omitempty" name:"VatElectronicInvoiceBlockchain"`

	// 增值税电子普通发票(通行费)
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicInvoiceToll *VatInvoiceInfo `json:"VatElectronicInvoiceToll,omitnil,omitempty" name:"VatElectronicInvoiceToll"`

	// 电子发票(专用发票)
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicSpecialInvoiceFull *VatElectronicInfo `json:"VatElectronicSpecialInvoiceFull,omitnil,omitempty" name:"VatElectronicSpecialInvoiceFull"`

	// 电子发票(普通发票)
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatElectronicInvoiceFull *VatElectronicInfo `json:"VatElectronicInvoiceFull,omitnil,omitempty" name:"VatElectronicInvoiceFull"`

	// 通用机打发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	MachinePrintedInvoice *MachinePrintedInvoice `json:"MachinePrintedInvoice,omitnil,omitempty" name:"MachinePrintedInvoice"`

	// 汽车票
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusInvoice *BusInvoice `json:"BusInvoice,omitnil,omitempty" name:"BusInvoice"`

	// 轮船票
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShippingInvoice *ShippingInvoice `json:"ShippingInvoice,omitnil,omitempty" name:"ShippingInvoice"`

	// 过路过桥费发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	TollInvoice *TollInvoice `json:"TollInvoice,omitnil,omitempty" name:"TollInvoice"`

	// 其他发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	OtherInvoice *OtherInvoice `json:"OtherInvoice,omitnil,omitempty" name:"OtherInvoice"`

	// 机动车销售统一发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	MotorVehicleSaleInvoice *MotorVehicleSaleInvoice `json:"MotorVehicleSaleInvoice,omitnil,omitempty" name:"MotorVehicleSaleInvoice"`

	// 二手车销售统一发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedCarPurchaseInvoice *UsedCarPurchaseInvoice `json:"UsedCarPurchaseInvoice,omitnil,omitempty" name:"UsedCarPurchaseInvoice"`

	// 增值税普通发票(卷票)
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatInvoiceRoll *VatInvoiceRoll `json:"VatInvoiceRoll,omitnil,omitempty" name:"VatInvoiceRoll"`

	// 出租车发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxiTicket *TaxiTicket `json:"TaxiTicket,omitnil,omitempty" name:"TaxiTicket"`

	// 定额发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	QuotaInvoice *QuotaInvoice `json:"QuotaInvoice,omitnil,omitempty" name:"QuotaInvoice"`

	// 机票行程单
	// 注意：此字段可能返回 null，表示取不到有效值。
	AirTransport *AirTransport `json:"AirTransport,omitnil,omitempty" name:"AirTransport"`

	// 非税收入通用票据
	// 注意：此字段可能返回 null，表示取不到有效值。
	NonTaxIncomeGeneralBill *NonTaxIncomeBill `json:"NonTaxIncomeGeneralBill,omitnil,omitempty" name:"NonTaxIncomeGeneralBill"`

	// 非税收入一般缴款书(电子)
	// 注意：此字段可能返回 null，表示取不到有效值。
	NonTaxIncomeElectronicBill *NonTaxIncomeBill `json:"NonTaxIncomeElectronicBill,omitnil,omitempty" name:"NonTaxIncomeElectronicBill"`

	// 火车票
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrainTicket *TrainTicket `json:"TrainTicket,omitnil,omitempty" name:"TrainTicket"`

	// 医疗门诊收费票据（电子）
	// 注意：此字段可能返回 null，表示取不到有效值。
	MedicalOutpatientInvoice *MedicalInvoice `json:"MedicalOutpatientInvoice,omitnil,omitempty" name:"MedicalOutpatientInvoice"`

	// 医疗住院收费票据（电子）
	// 注意：此字段可能返回 null，表示取不到有效值。
	MedicalHospitalizedInvoice *MedicalInvoice `json:"MedicalHospitalizedInvoice,omitnil,omitempty" name:"MedicalHospitalizedInvoice"`

	// 增值税销货清单
	// 注意：此字段可能返回 null，表示取不到有效值。
	VatSalesList *VatInvoiceInfo `json:"VatSalesList,omitnil,omitempty" name:"VatSalesList"`

	// 电子发票（火车票）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicTrainTicketFull *ElectronicTrainTicketFull `json:"ElectronicTrainTicketFull,omitnil,omitempty" name:"ElectronicTrainTicketFull"`

	// 电子发票（机票行程单）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicFlightTicketFull *ElectronicFlightTicketFull `json:"ElectronicFlightTicketFull,omitnil,omitempty" name:"ElectronicFlightTicketFull"`

	// 完税凭证
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxPayment *TaxPayment `json:"TaxPayment,omitnil,omitempty" name:"TaxPayment"`

	// 海关缴款
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomsPaymentReceipt *CustomsPaymentReceipt `json:"CustomsPaymentReceipt,omitnil,omitempty" name:"CustomsPaymentReceipt"`

	// 银行回单
	// 注意：此字段可能返回 null，表示取不到有效值。
	BankSlip *BankSlip `json:"BankSlip,omitnil,omitempty" name:"BankSlip"`

	// 网约车行程单
	// 注意：此字段可能返回 null，表示取不到有效值。
	OnlineTaxiItinerary *OnlineTaxiItinerary `json:"OnlineTaxiItinerary,omitnil,omitempty" name:"OnlineTaxiItinerary"`

	// 海关进/出口货物报关单
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomsDeclaration *CustomsDeclaration `json:"CustomsDeclaration,omitnil,omitempty" name:"CustomsDeclaration"`

	// 海外发票
	// 注意：此字段可能返回 null，表示取不到有效值。
	OverseasInvoice *OverseasInvoice `json:"OverseasInvoice,omitnil,omitempty" name:"OverseasInvoice"`

	// 购物小票
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShoppingReceipt *ShoppingReceipt `json:"ShoppingReceipt,omitnil,omitempty" name:"ShoppingReceipt"`

	// 销货清单
	// 注意：此字段可能返回 null，表示取不到有效值。
	SaleInventory *SaleInventory `json:"SaleInventory,omitnil,omitempty" name:"SaleInventory"`

	// 机动车销售统一发票（电子）
	// 注意：此字段可能返回 null，表示取不到有效值。
	MotorVehicleSaleInvoiceElectronic *MotorVehicleSaleInvoice `json:"MotorVehicleSaleInvoiceElectronic,omitnil,omitempty" name:"MotorVehicleSaleInvoiceElectronic"`

	// 二手车销售统一发票（电子）
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedCarPurchaseInvoiceElectronic *UsedCarPurchaseInvoice `json:"UsedCarPurchaseInvoiceElectronic,omitnil,omitempty" name:"UsedCarPurchaseInvoiceElectronic"`

	// 通行费电子票据汇总单
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElectronicTollSummary *ElectronicTollSummary `json:"ElectronicTollSummary,omitnil,omitempty" name:"ElectronicTollSummary"`
}

// Predefined struct for user
type SmartStructuralOCRRequestParams struct {
	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 自定义结构化功能需返回的字段名称，例：
	// 若客户只想返回姓名、性别两个字段的识别结果，则输入
	// ItemNames=["姓名","性别"]
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启全文字段识别，默认值为false，开启后可返回全文字段识别结果。
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`
}

type SmartStructuralOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 自定义结构化功能需返回的字段名称，例：
	// 若客户只想返回姓名、性别两个字段的识别结果，则输入
	// ItemNames=["姓名","性别"]
	ItemNames []*string `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// 是否开启全文字段识别，默认值为false，开启后可返回全文字段识别结果。
	ReturnFullText *bool `json:"ReturnFullText,omitnil,omitempty" name:"ReturnFullText"`
}

func (r *SmartStructuralOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SmartStructuralOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "ItemNames")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	delete(f, "ReturnFullText")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SmartStructuralOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SmartStructuralOCRResponseParams struct {
	// 图片旋转角度(角度制)，文本的水平方向
	// 为 0；顺时针为正，逆时针为负
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 识别信息
	StructuralItems []*StructuralItem `json:"StructuralItems,omitnil,omitempty" name:"StructuralItems"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SmartStructuralOCRResponse struct {
	*tchttp.BaseResponse
	Response *SmartStructuralOCRResponseParams `json:"Response"`
}

func (r *SmartStructuralOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SmartStructuralOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StoreInfo struct {
	// 识别出的字段名称(关键字)，如商店名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段Name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 文本行在旋转纠正之后的图像中的像素坐标
	Rect *Rect `json:"Rect,omitnil,omitempty" name:"Rect"`
}

type StructuralItem struct {
	// 识别出的字段名称(关键字)。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 置信度 0 ~100。
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 文本行在旋转纠正之后的图像中的像素
	// 坐标。
	ItemCoord *ItemCoord `json:"ItemCoord,omitnil,omitempty" name:"ItemCoord"`

	// 字段所在行号，下标从0开始，非行字段或未能识别行号的该值返回-1。
	Row *int64 `json:"Row,omitnil,omitempty" name:"Row"`
}

type SubItemGroup struct {
	// <p>子结构嵌套FieldsInfo结构</p>
	Groups []*FieldsInfo `json:"Groups,omitnil,omitempty" name:"Groups"`
}

// Predefined struct for user
type SubmitExtractDocAgentJobRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为前5页。</p>
	//
	// Deprecated: PdfPageNumber is deprecated.
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词。</p>
	ItemNames []*ItemNames `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>是否需要返回坐标，默认false。</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>起始页</p>
	FileStartPageNumber *uint64 `json:"FileStartPageNumber,omitnil,omitempty" name:"FileStartPageNumber"`

	// <p>结束页</p>
	FileEndPageNumber *uint64 `json:"FileEndPageNumber,omitnil,omitempty" name:"FileEndPageNumber"`

	// <p>model_hunyuan:选择混元底座视觉大模型精调抽取任务  model_youtu：选择优图底座多模态大模型精调抽取任务</p>
	ModelConfig *string `json:"ModelConfig,omitnil,omitempty" name:"ModelConfig"`

	// <p>agent支持的类型枚举,不同类型输出结果不一样，默认为0</p><p>0:表示标准抽取Agent</p><p>1:表示合同协议分类+抽取+审核Agent</p>
	AgentType *int64 `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>输出配置扩展，当key对应为1表示开启配置开关。</p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`
}

type SubmitExtractDocAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为前5页。</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>自定义抽取需要的字段名称、字段类型、字段提示词。</p>
	ItemNames []*ItemNames `json:"ItemNames,omitnil,omitempty" name:"ItemNames"`

	// <p>是否需要返回坐标，默认false。</p>
	EnableCoord *bool `json:"EnableCoord,omitnil,omitempty" name:"EnableCoord"`

	// <p>起始页</p>
	FileStartPageNumber *uint64 `json:"FileStartPageNumber,omitnil,omitempty" name:"FileStartPageNumber"`

	// <p>结束页</p>
	FileEndPageNumber *uint64 `json:"FileEndPageNumber,omitnil,omitempty" name:"FileEndPageNumber"`

	// <p>model_hunyuan:选择混元底座视觉大模型精调抽取任务  model_youtu：选择优图底座多模态大模型精调抽取任务</p>
	ModelConfig *string `json:"ModelConfig,omitnil,omitempty" name:"ModelConfig"`

	// <p>agent支持的类型枚举,不同类型输出结果不一样，默认为0</p><p>0:表示标准抽取Agent</p><p>1:表示合同协议分类+抽取+审核Agent</p>
	AgentType *int64 `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>输出配置扩展，当key对应为1表示开启配置开关。</p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`
}

func (r *SubmitExtractDocAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitExtractDocAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "PdfPageNumber")
	delete(f, "ItemNames")
	delete(f, "EnableCoord")
	delete(f, "FileStartPageNumber")
	delete(f, "FileEndPageNumber")
	delete(f, "ModelConfig")
	delete(f, "AgentType")
	delete(f, "QuestionConfigMap")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitExtractDocAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitExtractDocAgentJobResponseParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitExtractDocAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *SubmitExtractDocAgentJobResponseParams `json:"Response"`
}

func (r *SubmitExtractDocAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitExtractDocAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitMarkEssayAgentJobRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。  示例值：/9j/4AAQSkZJRg.....s97n//2Q==</p>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>图片/PDF的 Url 地址。要求图片url不超过100M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。  示例值：https://ocr-demo-1254418846.cos.ap-guangzhou.myqcloud.com/general/GeneralAccurateOCR/GeneralAccurateOCR1.jpg</p>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。 示例值：1</p>
	//
	// Deprecated: PdfPageNumber is deprecated.
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>批改信息输出配置，当key对应为1表示开启配置开关。  当key为StructureAndContent  value为1 表示SentenceSuggest返回篇章结构和内容信息，默认只返回词汇、语句</p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`

	// <p>agent支持的类型枚举,不同类型输出结果不一样，默认为0</p><p>0:表示中英文作文批改Agent</p><p>1:表示教辅试卷题库拆录Agent(支持拆录含解析与答案的教辅（解析、答案可与正文分置首尾，或与试题混排）、多页成套标准答案试卷及带有手写批注痕迹的试题)</p><p>2:表示教辅试卷题库拆录Agent(带坐标版)，在AgentType=1基础上支持返回每页图片、题目坐标、插图坐标、选择题选项拆分</p><p>3:表示答题卡批改Agent，urlList第1张默认为标准答案答题卡，第2到第n张为学生待批改答题卡，n最大50。批改返回每道题答案判断结果</p>
	AgentType *int64 `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>需要识别的页码范围（目前只有AgentType=1支持），单次调用最多支持100页。  参数格式：1-10   示例值：1-2</p>
	PageRange *string `json:"PageRange,omitnil,omitempty" name:"PageRange"`
}

type SubmitMarkEssayAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。  示例值：/9j/4AAQSkZJRg.....s97n//2Q==</p>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>图片/PDF的 Url 地址。要求图片url不超过100M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。  示例值：https://ocr-demo-1254418846.cos.ap-guangzhou.myqcloud.com/general/GeneralAccurateOCR/GeneralAccurateOCR1.jpg</p>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>需要识别的PDF页面的对应页码，仅支持PDF单页识别，默认值为1。 示例值：1</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>批改信息输出配置，当key对应为1表示开启配置开关。  当key为StructureAndContent  value为1 表示SentenceSuggest返回篇章结构和内容信息，默认只返回词汇、语句</p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`

	// <p>agent支持的类型枚举,不同类型输出结果不一样，默认为0</p><p>0:表示中英文作文批改Agent</p><p>1:表示教辅试卷题库拆录Agent(支持拆录含解析与答案的教辅（解析、答案可与正文分置首尾，或与试题混排）、多页成套标准答案试卷及带有手写批注痕迹的试题)</p><p>2:表示教辅试卷题库拆录Agent(带坐标版)，在AgentType=1基础上支持返回每页图片、题目坐标、插图坐标、选择题选项拆分</p><p>3:表示答题卡批改Agent，urlList第1张默认为标准答案答题卡，第2到第n张为学生待批改答题卡，n最大50。批改返回每道题答案判断结果</p>
	AgentType *int64 `json:"AgentType,omitnil,omitempty" name:"AgentType"`

	// <p>需要识别的页码范围（目前只有AgentType=1支持），单次调用最多支持100页。  参数格式：1-10   示例值：1-2</p>
	PageRange *string `json:"PageRange,omitnil,omitempty" name:"PageRange"`
}

func (r *SubmitMarkEssayAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitMarkEssayAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64List")
	delete(f, "ImageUrlList")
	delete(f, "PdfPageNumber")
	delete(f, "QuestionConfigMap")
	delete(f, "AgentType")
	delete(f, "PageRange")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitMarkEssayAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitMarkEssayAgentJobResponseParams struct {
	// <p>任务唯一ID。由服务端生成。 示例值：1334797167793684480</p>
	JobIds []*string `json:"JobIds,omitnil,omitempty" name:"JobIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitMarkEssayAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *SubmitMarkEssayAgentJobResponseParams `json:"Response"`
}

func (r *SubmitMarkEssayAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitMarkEssayAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitMultimodalDocParseJobRequestParams struct {
	// <p>支持解析的文件类型。取值：</p><ul><li>1：PDF 文档</li><li>2：Word 文档（.doc/.docx）</li><li>3：PPT 演示文稿（.ppt/.pptx）</li><li>4：Excel 表格（.xls/.xlsx）</li><li>5：Markdown 文档（.md）</li><li>6：纯文本文件（.txt）</li><li>7：图片文件（.png/.jpg/.jpeg 等）</li><li>8：WPS 文档<br>支持的文件大小：PDF/WORD/PPT 支持 500M 且 300 页。</li></ul>
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>文件的 Url 地址，支持 FileType 参数对应的文件格式及大小。文件下载时间不超过 30 秒。文件存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议文件存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>文件的 Base64 值。支持 FileType 参数对应的文件格式，支持的文件大小不超过 8M。文件下载时间不超过 30 秒。<br>文件的 FileUrl、FileBase64 必须提供一个，如果都提供，只使用 FileUrl。</p>
	FileBase64 *string `json:"FileBase64,omitnil,omitempty" name:"FileBase64"`

	// <p>输出格式。<br>1：json格式<br>2：markdown格式<br>3：xml格式<br>9：json+markdown+xml格式</p>
	ResultType *int64 `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// <p>是否支持子图解析。仅输入格式为 Markdown 时生效，且子图需使用 Markdown 图片语法传入。</p><p></p><p>默认值：false</p>
	EnableSubImg *bool `json:"EnableSubImg,omitnil,omitempty" name:"EnableSubImg"`

	// <p>文档的起始页码。用来指定识别的起始页码，识别的页码包含当前值，不填时默认从文档第一页开始解析。本参数与 FileEndPageNumber 可分开填写，也可只填其中一个。</p>
	FileStartPageNumber *int64 `json:"FileStartPageNumber,omitnil,omitempty" name:"FileStartPageNumber"`

	// <p>文档的结束页码。用来指定识别的结束页码，识别的页码包含当前值，不填时默认解析到文档最后一页。本参数与 FileStartPageNumber 可分开填写，也可只填其中一个。</p>
	FileEndPageNumber *int64 `json:"FileEndPageNumber,omitnil,omitempty" name:"FileEndPageNumber"`

	// <p>任务类型，默认为 0。取值：</p><ul><li>0：默认</li><li>1：Free OCR</li><li>2：OCR</li><li>3：表格识别</li><li>4：代码识别</li></ul>
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否输出单元格坐标。开启后，耗时会稍有增加。<br>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`

	// <p>Markdown文件中图片返回的形式。仅当ResultType=2或9时生效。</p><ul><li>0:markdown中图片以链接+文本内容返回。</li><li>1:markdown中图片以链接形式返回。</li><li>2:markdown中图片以图片中提取的文本内容返回。</li></ul><p>默认值：0</p>
	MarkdownImageResponseType *int64 `json:"MarkdownImageResponseType,omitnil,omitempty" name:"MarkdownImageResponseType"`
}

type SubmitMultimodalDocParseJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>支持解析的文件类型。取值：</p><ul><li>1：PDF 文档</li><li>2：Word 文档（.doc/.docx）</li><li>3：PPT 演示文稿（.ppt/.pptx）</li><li>4：Excel 表格（.xls/.xlsx）</li><li>5：Markdown 文档（.md）</li><li>6：纯文本文件（.txt）</li><li>7：图片文件（.png/.jpg/.jpeg 等）</li><li>8：WPS 文档<br>支持的文件大小：PDF/WORD/PPT 支持 500M 且 300 页。</li></ul>
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>文件的 Url 地址，支持 FileType 参数对应的文件格式及大小。文件下载时间不超过 30 秒。文件存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议文件存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>文件的 Base64 值。支持 FileType 参数对应的文件格式，支持的文件大小不超过 8M。文件下载时间不超过 30 秒。<br>文件的 FileUrl、FileBase64 必须提供一个，如果都提供，只使用 FileUrl。</p>
	FileBase64 *string `json:"FileBase64,omitnil,omitempty" name:"FileBase64"`

	// <p>输出格式。<br>1：json格式<br>2：markdown格式<br>3：xml格式<br>9：json+markdown+xml格式</p>
	ResultType *int64 `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// <p>是否支持子图解析。仅输入格式为 Markdown 时生效，且子图需使用 Markdown 图片语法传入。</p><p></p><p>默认值：false</p>
	EnableSubImg *bool `json:"EnableSubImg,omitnil,omitempty" name:"EnableSubImg"`

	// <p>文档的起始页码。用来指定识别的起始页码，识别的页码包含当前值，不填时默认从文档第一页开始解析。本参数与 FileEndPageNumber 可分开填写，也可只填其中一个。</p>
	FileStartPageNumber *int64 `json:"FileStartPageNumber,omitnil,omitempty" name:"FileStartPageNumber"`

	// <p>文档的结束页码。用来指定识别的结束页码，识别的页码包含当前值，不填时默认解析到文档最后一页。本参数与 FileStartPageNumber 可分开填写，也可只填其中一个。</p>
	FileEndPageNumber *int64 `json:"FileEndPageNumber,omitnil,omitempty" name:"FileEndPageNumber"`

	// <p>任务类型，默认为 0。取值：</p><ul><li>0：默认</li><li>1：Free OCR</li><li>2：OCR</li><li>3：表格识别</li><li>4：代码识别</li></ul>
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>是否输出单元格坐标。开启后，耗时会稍有增加。<br>默认值：false</p>
	EnableTableCellCoord *bool `json:"EnableTableCellCoord,omitnil,omitempty" name:"EnableTableCellCoord"`

	// <p>Markdown文件中图片返回的形式。仅当ResultType=2或9时生效。</p><ul><li>0:markdown中图片以链接+文本内容返回。</li><li>1:markdown中图片以链接形式返回。</li><li>2:markdown中图片以图片中提取的文本内容返回。</li></ul><p>默认值：0</p>
	MarkdownImageResponseType *int64 `json:"MarkdownImageResponseType,omitnil,omitempty" name:"MarkdownImageResponseType"`
}

func (r *SubmitMultimodalDocParseJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitMultimodalDocParseJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileType")
	delete(f, "FileUrl")
	delete(f, "FileBase64")
	delete(f, "ResultType")
	delete(f, "EnableSubImg")
	delete(f, "FileStartPageNumber")
	delete(f, "FileEndPageNumber")
	delete(f, "TaskType")
	delete(f, "EnableTableCellCoord")
	delete(f, "MarkdownImageResponseType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitMultimodalDocParseJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitMultimodalDocParseJobResponseParams struct {
	// <p>任务唯一 ID。30天内可以通过DescribeMultimodalDocParseJob接口查询TaskId对应的处理结果。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitMultimodalDocParseJobResponse struct {
	*tchttp.BaseResponse
	Response *SubmitMultimodalDocParseJobResponseParams `json:"Response"`
}

func (r *SubmitMultimodalDocParseJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitMultimodalDocParseJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitQuestionMarkAgentJobRequestParams struct {
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>不传则默认识别整个PDF，如果识别单页则输入指定页码</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>表示整张试卷批改需要先切题，默认为false</p>
	//
	// Deprecated: BoolSingleQuestion is deprecated.
	BoolSingleQuestion *bool `json:"BoolSingleQuestion,omitnil,omitempty" name:"BoolSingleQuestion"`

	// <p>默认false 表示关闭深度思考  true 表示打开深度思考，更深层次推理分析，速度更慢</p>
	//
	// Deprecated: EnableDeepThink is deprecated.
	EnableDeepThink *bool `json:"EnableDeepThink,omitnil,omitempty" name:"EnableDeepThink"`

	// <p>题目信息输出配置（默认快速模式只输出题目外层题目边框坐标、批改答案、手写答案坐标、答案分析、正确答案）</p><p>当key为QuickGradingEnabled value为false表示关闭快速模式（速度会变慢），新增输出手写作答、题干、插图坐标、知识点；<br>当key为StepCorrection value为true表示启用步骤级批改（速度会变慢）；<br>当key为PaperStudentInfo value为true表示需要返回单张试卷维度的个人信息（比如姓名、学号、班级信息）；</p><p><em>备注：可通过ModelType切换模型体验不同模型的<strong>快速模式</strong>，速度都是8s左右，效果各有优劣</em></p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`

	// <p>【废弃字段】</p>
	//
	// Deprecated: ReferenceAnswer is deprecated.
	ReferenceAnswer *string `json:"ReferenceAnswer,omitnil,omitempty" name:"ReferenceAnswer"`

	// <p>批量base64图片入口，每个base64参考单独ImageBase64参数规则。</p><ol><li>当AssistMarkType为2时，用于提供题目相关的辅助批改图片信息.ImageBase64List.N/ImageUrlList.N来输入含正确解析试卷，最多1张</li><li>当AssistMarkType为0时，ImageBase64List.N/ImageUrlList.N图片会执行多图同时批改逻辑（解决单题跨页场景）</li></ol>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>批量ImageUrl图片入口，每个ImageUrl参考单独ImageUrl参数规则。</p><ol><li>当AssistMarkType为2时，用于提供题目相关的辅助批改图片信息.ImageBase64List.N/ImageUrlList.N 来输入含正确解析试卷，最多1张</li><li>当AssistMarkType为1时，ImageBase64List.N/ImageUrlList.N图片会执行多图同时批改逻辑（解决单题跨页场景）</li></ol>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>辅助批改类型，默认0</p><p>枚举值：</p><ul><li>0： 无辅助批改，直接模型批改</li><li>1： 单题文本辅助批改，配合AnswerAssistMap使用</li><li>2： 整页辅助批改，待批改试卷使用ImageUrl/ImageBase64，答案部分使用ImageBase64List.N/ImageUrlList.N</li><li>3： 答题卡批改模式。支持「答题卡 + 参考试卷（含答案/不含答案）」与「待批改试卷 + 标准答案试卷」多种组合。其中 ImageUrl / ImageBase64 传入参考试卷（支持多页），ImageBase64List.N / ImageUrlList.N 传入答题卡（最多 50 份，每份支持多页）。<strong>该模式当前仅支持按题计费，后续将支持按页计费（按答题卡与参考试卷总页数结算）</strong>。</li></ul>
	AssistMarkType *int64 `json:"AssistMarkType,omitnil,omitempty" name:"AssistMarkType"`

	// <p>单题辅助批改文本内容列表，当AssistMarkType为1时生效，用于提供题目相关的辅助文本信息。</p><ol><li>当key为ReferenceAnswer，value可以输入单题的辅助答案文本。</li><li>当key为QuestionAuxStem，value可以输入单题的辅助题干。</li></ol>
	AnswerAssistMap *string `json:"AnswerAssistMap,omitnil,omitempty" name:"AnswerAssistMap"`

	// <p>是否开启切边、弯曲矫正、方向矫正，开启则批改之前先做图片前处理，图片url地址返回在查询接口的QuestionInfo-&gt; ReturnImageUrl中,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>批改模型选择，默认：yuanbao_correction_model</p><p>枚举值：</p><ul><li>yuanbao_correction_model： 快速批改模型平均耗时8s。针对单题跨栏、多栏（≥2栏）排版及子题数超过 30 道的复杂算式场景，耗时约为快速批改模式的 2 倍+。</li><li>youtu_correction_model： 深度批改模型平均耗时12-30s。全场景支持，<strong>精度更高，并且支持题目级置信度返回</strong>。</li></ul>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`
}

type SubmitQuestionMarkAgentJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片/PDF的 Base64 值。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>图片/PDF的 Url 地址。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>不传则默认识别整个PDF，如果识别单页则输入指定页码</p>
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`

	// <p>表示整张试卷批改需要先切题，默认为false</p>
	BoolSingleQuestion *bool `json:"BoolSingleQuestion,omitnil,omitempty" name:"BoolSingleQuestion"`

	// <p>默认false 表示关闭深度思考  true 表示打开深度思考，更深层次推理分析，速度更慢</p>
	EnableDeepThink *bool `json:"EnableDeepThink,omitnil,omitempty" name:"EnableDeepThink"`

	// <p>题目信息输出配置（默认快速模式只输出题目外层题目边框坐标、批改答案、手写答案坐标、答案分析、正确答案）</p><p>当key为QuickGradingEnabled value为false表示关闭快速模式（速度会变慢），新增输出手写作答、题干、插图坐标、知识点；<br>当key为StepCorrection value为true表示启用步骤级批改（速度会变慢）；<br>当key为PaperStudentInfo value为true表示需要返回单张试卷维度的个人信息（比如姓名、学号、班级信息）；</p><p><em>备注：可通过ModelType切换模型体验不同模型的<strong>快速模式</strong>，速度都是8s左右，效果各有优劣</em></p>
	QuestionConfigMap *string `json:"QuestionConfigMap,omitnil,omitempty" name:"QuestionConfigMap"`

	// <p>【废弃字段】</p>
	ReferenceAnswer *string `json:"ReferenceAnswer,omitnil,omitempty" name:"ReferenceAnswer"`

	// <p>批量base64图片入口，每个base64参考单独ImageBase64参数规则。</p><ol><li>当AssistMarkType为2时，用于提供题目相关的辅助批改图片信息.ImageBase64List.N/ImageUrlList.N来输入含正确解析试卷，最多1张</li><li>当AssistMarkType为0时，ImageBase64List.N/ImageUrlList.N图片会执行多图同时批改逻辑（解决单题跨页场景）</li></ol>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>批量ImageUrl图片入口，每个ImageUrl参考单独ImageUrl参数规则。</p><ol><li>当AssistMarkType为2时，用于提供题目相关的辅助批改图片信息.ImageBase64List.N/ImageUrlList.N 来输入含正确解析试卷，最多1张</li><li>当AssistMarkType为1时，ImageBase64List.N/ImageUrlList.N图片会执行多图同时批改逻辑（解决单题跨页场景）</li></ol>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>辅助批改类型，默认0</p><p>枚举值：</p><ul><li>0： 无辅助批改，直接模型批改</li><li>1： 单题文本辅助批改，配合AnswerAssistMap使用</li><li>2： 整页辅助批改，待批改试卷使用ImageUrl/ImageBase64，答案部分使用ImageBase64List.N/ImageUrlList.N</li><li>3： 答题卡批改模式。支持「答题卡 + 参考试卷（含答案/不含答案）」与「待批改试卷 + 标准答案试卷」多种组合。其中 ImageUrl / ImageBase64 传入参考试卷（支持多页），ImageBase64List.N / ImageUrlList.N 传入答题卡（最多 50 份，每份支持多页）。<strong>该模式当前仅支持按题计费，后续将支持按页计费（按答题卡与参考试卷总页数结算）</strong>。</li></ul>
	AssistMarkType *int64 `json:"AssistMarkType,omitnil,omitempty" name:"AssistMarkType"`

	// <p>单题辅助批改文本内容列表，当AssistMarkType为1时生效，用于提供题目相关的辅助文本信息。</p><ol><li>当key为ReferenceAnswer，value可以输入单题的辅助答案文本。</li><li>当key为QuestionAuxStem，value可以输入单题的辅助题干。</li></ol>
	AnswerAssistMap *string `json:"AnswerAssistMap,omitnil,omitempty" name:"AnswerAssistMap"`

	// <p>是否开启切边、弯曲矫正、方向矫正，开启则批改之前先做图片前处理，图片url地址返回在查询接口的QuestionInfo-&gt; ReturnImageUrl中,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`

	// <p>批改模型选择，默认：yuanbao_correction_model</p><p>枚举值：</p><ul><li>yuanbao_correction_model： 快速批改模型平均耗时8s。针对单题跨栏、多栏（≥2栏）排版及子题数超过 30 道的复杂算式场景，耗时约为快速批改模式的 2 倍+。</li><li>youtu_correction_model： 深度批改模型平均耗时12-30s。全场景支持，<strong>精度更高，并且支持题目级置信度返回</strong>。</li></ul>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`
}

func (r *SubmitQuestionMarkAgentJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitQuestionMarkAgentJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "PdfPageNumber")
	delete(f, "BoolSingleQuestion")
	delete(f, "EnableDeepThink")
	delete(f, "QuestionConfigMap")
	delete(f, "ReferenceAnswer")
	delete(f, "ImageBase64List")
	delete(f, "ImageUrlList")
	delete(f, "AssistMarkType")
	delete(f, "AnswerAssistMap")
	delete(f, "EnableImageCrop")
	delete(f, "ModelType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitQuestionMarkAgentJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitQuestionMarkAgentJobResponseParams struct {
	// <p>任务唯一ID。由服务端生成.</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>【废弃字段】</p>
	//
	// Deprecated: QuestionInfo is deprecated.
	QuestionInfo []*QuestionInfo `json:"QuestionInfo,omitnil,omitempty" name:"QuestionInfo"`

	// <p>【废弃字段】</p>
	//
	// Deprecated: QuestionCount is deprecated.
	QuestionCount *string `json:"QuestionCount,omitnil,omitempty" name:"QuestionCount"`

	// <p>【废弃字段】</p>
	//
	// Deprecated: OriginalImageUrl is deprecated.
	OriginalImageUrl *string `json:"OriginalImageUrl,omitnil,omitempty" name:"OriginalImageUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitQuestionMarkAgentJobResponse struct {
	*tchttp.BaseResponse
	Response *SubmitQuestionMarkAgentJobResponseParams `json:"Response"`
}

func (r *SubmitQuestionMarkAgentJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitQuestionMarkAgentJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitQuestionSplitJobRequestParams struct {
	// <p>批量ImageUrl图片入口。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p><p>入参限制：要求pdf只能有一个url或base64</p>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>批量base64图片入口。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p><p>入参限制：要求pdf只能有一个url或base64</p>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>选择切题模型</p><p>枚举值：</p><ul><li>youtu_crop： 轻量化切题模型，运算速度更快，适合常规切题</li></ul><p>默认值：youtu_crop</p>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>是否开启切边、弯曲矫正、方向矫正，开启则批改之前先做图片前处理，图片url地址返回在查询接口的QuestionInfo-&gt; ReturnImageUr中l,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`
}

type SubmitQuestionSplitJobRequest struct {
	*tchttp.BaseRequest
	
	// <p>批量ImageUrl图片入口。要求Base64不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。</p><p>入参限制：要求pdf只能有一个url或base64</p>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>批量base64图片入口。要求图片经Base64编码后不超过10M，分辨率建议600*800以上，支持PNG、JPG、JPEG、BMP、PDF格式。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。</p><p>入参限制：要求pdf只能有一个url或base64</p>
	ImageBase64List []*string `json:"ImageBase64List,omitnil,omitempty" name:"ImageBase64List"`

	// <p>选择切题模型</p><p>枚举值：</p><ul><li>youtu_crop： 轻量化切题模型，运算速度更快，适合常规切题</li></ul><p>默认值：youtu_crop</p>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>是否开启切边、弯曲矫正、方向矫正，开启则批改之前先做图片前处理，图片url地址返回在查询接口的QuestionInfo-&gt; ReturnImageUr中l,默认为false不开启</p>
	EnableImageCrop *bool `json:"EnableImageCrop,omitnil,omitempty" name:"EnableImageCrop"`
}

func (r *SubmitQuestionSplitJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitQuestionSplitJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageUrlList")
	delete(f, "ImageBase64List")
	delete(f, "ModelType")
	delete(f, "EnableImageCrop")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SubmitQuestionSplitJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SubmitQuestionSplitJobResponseParams struct {
	// <p>任务唯一ID。由服务端生成。</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>PDF 转完之后的图片压缩包列表地址。</p>
	ImageZipUrl *string `json:"ImageZipUrl,omitnil,omitempty" name:"ImageZipUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SubmitQuestionSplitJobResponse struct {
	*tchttp.BaseResponse
	Response *SubmitQuestionSplitJobResponseParams `json:"Response"`
}

func (r *SubmitQuestionSplitJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SubmitQuestionSplitJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TableCell struct {
	// 单元格左上角的列索引
	ColTl *int64 `json:"ColTl,omitnil,omitempty" name:"ColTl"`

	// 单元格左上角的行索引
	RowTl *int64 `json:"RowTl,omitnil,omitempty" name:"RowTl"`

	// 单元格右下角的列索引
	ColBr *int64 `json:"ColBr,omitnil,omitempty" name:"ColBr"`

	// 单元格右下角的行索引
	RowBr *int64 `json:"RowBr,omitnil,omitempty" name:"RowBr"`

	// 单元格内识别出的字符串文本，若文本存在多行，以换行符"\n"隔开
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 单元格类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 单元格置信度
	Confidence *float64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 单元格在图像中的四点坐标
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 此字段为扩展字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 单元格文本属性
	Contents []*CellContent `json:"Contents,omitnil,omitempty" name:"Contents"`
}

type TableCellInfo struct {
	// 单元格左上角的列索引
	ColTl *int64 `json:"ColTl,omitnil,omitempty" name:"ColTl"`

	// 单元格左上角的行索引
	RowTl *int64 `json:"RowTl,omitnil,omitempty" name:"RowTl"`

	// 单元格右下角的列索引
	ColBr *int64 `json:"ColBr,omitnil,omitempty" name:"ColBr"`

	// 单元格右下角的行索引
	RowBr *int64 `json:"RowBr,omitnil,omitempty" name:"RowBr"`

	// 单元格内识别出的字符串文本，若文本存在多行，以换行符"\n"隔开
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 单元格类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 单元格置信度
	Confidence *float64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 单元格在图像中的四点坐标
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`
}

type TableDetectInfo struct {
	// 单元格内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cells []*TableCell `json:"Cells,omitnil,omitempty" name:"Cells"`

	// 表格标题
	// 注意：此字段可能返回 null，表示取不到有效值。
	Titles []*TableTitle `json:"Titles,omitnil,omitempty" name:"Titles"`

	// 图像中的文本块类型，0 为非表格文本，
	// 1 为有线表格，2 为无线表格
	// （接口暂不支持日文无线表格识别，若传入日文无线表格，返回0）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 表格主体四个顶点坐标（依次为左上角，
	// 右上角，右下角，左下角）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableCoordPoint []*Coord `json:"TableCoordPoint,omitnil,omitempty" name:"TableCoordPoint"`
}

type TableInfo struct {
	// 单元格内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cells []*TableCellInfo `json:"Cells,omitnil,omitempty" name:"Cells"`

	// 图像中的文本块类型：0为非表格文本、1为有线表格、2为无线表格，
	// 有线表格：在表格内部，有横线/竖线纵跨整个表格的宽/高；
	// 无线表格：在表格内部，无横线/竖线纵跨整个表格的宽/高。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 表格主体四个顶点坐标（依次为左上角，
	// 右上角，右下角，左下角）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableCoordPoint []*Coord `json:"TableCoordPoint,omitnil,omitempty" name:"TableCoordPoint"`
}

// Predefined struct for user
type TableOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 3M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 3M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type TableOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 3M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 3M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *TableOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TableOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TableOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TableOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接
	TextDetections []*TextTable `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// Base64 编码后的 Excel 数据。
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TableOCRResponse struct {
	*tchttp.BaseResponse
	Response *TableOCRResponseParams `json:"Response"`
}

func (r *TableOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TableOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TableTitle struct {
	// 表格名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`
}

type TaxPayment struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 识别出的字段名称(关键字)，支持以下字段：
	// 税号 、纳税人识别号 、纳税人名称 、金额合计大写 、金额合计小写 、填发日期 、税务机关 、填票人。
	// 示例值：纳税人识别号
	Content []*OtherInvoiceItem `json:"Content,omitnil,omitempty" name:"Content"`

	// 表格。
	TableItems []*OtherInvoiceList `json:"TableItems,omitnil,omitempty" name:"TableItems"`
}

type TaxiTicket struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 上车时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 下车时间
	TimeGetOff *string `json:"TimeGetOff,omitnil,omitempty" name:"TimeGetOff"`

	// 单价
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 里程
	Mileage *string `json:"Mileage,omitnil,omitempty" name:"Mileage"`

	// 总金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 发票所在地
	Place *string `json:"Place,omitnil,omitempty" name:"Place"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 车牌号
	LicensePlate *string `json:"LicensePlate,omitnil,omitempty" name:"LicensePlate"`

	// 燃油附加费
	FuelFee *string `json:"FuelFee,omitnil,omitempty" name:"FuelFee"`

	// 预约叫车服务费
	BookingCallFee *string `json:"BookingCallFee,omitnil,omitempty" name:"BookingCallFee"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`
}

type TemporaryIDCardInfo struct {
	// 姓名（人像面）
	Name *ContentInfo `json:"Name,omitnil,omitempty" name:"Name"`

	// 性别（人像面）
	Sex *ContentInfo `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 民族（人像面）
	Nation *ContentInfo `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 出生日期（人像面）
	Birth *ContentInfo `json:"Birth,omitnil,omitempty" name:"Birth"`

	// 地址（人像面）
	Address *ContentInfo `json:"Address,omitnil,omitempty" name:"Address"`

	// 公民身份号码（人像面）
	IdNum *ContentInfo `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 发证机关（国徽面）
	Authority *ContentInfo `json:"Authority,omitnil,omitempty" name:"Authority"`

	// 证件有效期（国徽面）
	ValidDate *ContentInfo `json:"ValidDate,omitnil,omitempty" name:"ValidDate"`

	// WarnInfos，告警信息
	WarnInfos *CardWarnInfo `json:"WarnInfos,omitnil,omitempty" name:"WarnInfos"`

	// IdCard，裁剪后身份证照片的base64编码，请求 EnableCropImage 时返回；
	CardImage *ContentInfo `json:"CardImage,omitnil,omitempty" name:"CardImage"`

	// Portrait，身份证头像照片的base64编码，请求 EnablePortrait 时返回；
	PortraitImage *ContentInfo `json:"PortraitImage,omitnil,omitempty" name:"PortraitImage"`
}

type TextArithmetic struct {
	// 识别出的文本行内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 算式运算结果，true-正确   false-错误或非法参数
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 保留字段，暂不支持
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 原图文本行坐标，以四个顶点坐标表示（保留字段，暂不支持）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 保留字段，暂不支持
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 文本行旋转纠正之后在图像中的像素坐标，表示为（左上角x, 左上角y，宽width，高height）
	ItemCoord *ItemCoord `json:"ItemCoord,omitnil,omitempty" name:"ItemCoord"`

	// 算式题型编号：
	// ‘1’: 加减乘除四则
	// ‘2’: 加减乘除已知结果求运算因子
	// ‘3’: 判断大小
	// ‘4’: 约等于估算
	// ‘5’: 带余数除法
	// ‘6’: 分数四则运算
	// ‘7’: 单位换算
	// ‘8’: 竖式加减法
	// ‘9’: 竖式乘除法
	// ‘10’: 脱式计算
	// ‘11’: 解方程
	ExpressionType *string `json:"ExpressionType,omitnil,omitempty" name:"ExpressionType"`

	// 错题推荐答案，算式运算结果正确返回为""，算式运算结果错误返回推荐答案 (注：暂不支持多个关系运算符（如`1<10<7`）、无关系运算符（如frac(1,2)+frac(2,3)）、单位换算（如1元=100角）错题的推荐答案返回)
	Answer *string `json:"Answer,omitnil,omitempty" name:"Answer"`
}

// Predefined struct for user
type TextDetectRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type TextDetectRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *TextDetectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TextDetectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TextDetectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TextDetectResponseParams struct {
	// 图片中是否包含文字。
	HasText *bool `json:"HasText,omitnil,omitempty" name:"HasText"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TextDetectResponse struct {
	*tchttp.BaseResponse
	Response *TextDetectResponseParams `json:"Response"`
}

func (r *TextDetectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TextDetectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TextDetection struct {
	// <p>识别出的文本行内容。</p>
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// <p>置信度 0 ~100。</p>
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// <p>文本行坐标，以四个顶点坐标表示。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// <p>此字段为扩展字段。GeneralBasicOcr接口返回段落信息Parag，包含ParagNo。</p>
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// <p>文本行在旋转纠正之后的图像中的像素坐标，表示为（左上角x, 左上角y，宽width，高height）。</p>
	ItemPolygon *ItemCoord `json:"ItemPolygon,omitnil,omitempty" name:"ItemPolygon"`

	// <p>识别出来的单字信息包括单字（包括单字Character和单字置信度confidence）， 支持识别的接口：GeneralBasicOCR、GeneralAccurateOCR。</p>
	Words []*DetectedWords `json:"Words,omitnil,omitempty" name:"Words"`

	// <p>单字在原图中的四点坐标， 支持识别的接口：GeneralBasicOCR、GeneralAccurateOCR。</p>
	WordCoordPoint []*DetectedWordCoordPoint `json:"WordCoordPoint,omitnil,omitempty" name:"WordCoordPoint"`

	// <p>语种信息。注：仅ConfigID配置为MulOCR时支持。zh:中文; en:英文; tha:泰语; may:印尼语; jap:日语; kor:韩语; spa:西班牙语; fre:法语; ger:德语; por:葡萄牙语; vie:越南语; may:马来语; rus:俄语; ita:意大利语; hol:荷兰语; swe:瑞典语; fin:芬兰语; nor:挪威语; hun:匈牙利语; ara:阿拉伯语; hi:印地语。</p>
	Language *string `json:"Language,omitnil,omitempty" name:"Language"`
}

type TextDetectionEn struct {
	// 识别出的文本行内容。
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 置信度 0 ~100。
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 文本行在原图中的四点坐标。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 此字段为扩展字段。目前EnglishOCR接口返回内容为空。
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 英文单词在原图中的四点坐标。
	WordCoordPoint []*WordCoordPoint `json:"WordCoordPoint,omitnil,omitempty" name:"WordCoordPoint"`

	// 候选字符集(包含候选字Character以及置信度Confidence)。
	CandWord []*CandWord `json:"CandWord,omitnil,omitempty" name:"CandWord"`

	// 识别出来的单词信息（包括单词Character和单词置信度confidence）
	Words []*Words `json:"Words,omitnil,omitempty" name:"Words"`
}

type TextFormulaInfo struct {
	// 识别出的文本行内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 识别出的文本行内容坐标
	Coord *Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`
}

type TextGeneralHandwriting struct {
	// 识别出的文本行内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 置信度 0 - 100
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 文本行坐标，以四个顶点坐标表示
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 此字段为扩展字段。
	// 能返回文本行的段落信息，例如：{\"Parag\":{\"ParagNo\":2}}，
	// 其中ParagNo为段落行，从1开始。
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 字的坐标数组，以四个顶点坐标表示
	// 注意：此字段可能返回 null，表示取不到有效值。
	WordPolygon []*Polygon `json:"WordPolygon,omitnil,omitempty" name:"WordPolygon"`
}

type TextTable struct {
	// 单元格左上角的列索引
	ColTl *int64 `json:"ColTl,omitnil,omitempty" name:"ColTl"`

	// 单元格左上角的行索引
	RowTl *int64 `json:"RowTl,omitnil,omitempty" name:"RowTl"`

	// 单元格右下角的列索引
	ColBr *int64 `json:"ColBr,omitnil,omitempty" name:"ColBr"`

	// 单元格右下角的行索引
	RowBr *int64 `json:"RowBr,omitnil,omitempty" name:"RowBr"`

	// 单元格文字
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 单元格类型，包含body（表格主体）、header（表头）、footer（表尾）三种
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 置信度 0 ~100
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 文本行坐标，以四个顶点坐标表示
	Polygon []*Coord `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// 此字段为扩展字段
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`
}

type TextTractorVehicleBack struct {
	// 号牌号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PlateNo *string `json:"PlateNo,omitnil,omitempty" name:"PlateNo"`

	// 准乘人数
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowNum *string `json:"AllowNum,omitnil,omitempty" name:"AllowNum"`

	// 联合收割机质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	CombineHarvesterQuality *string `json:"CombineHarvesterQuality,omitnil,omitempty" name:"CombineHarvesterQuality"`

	// 拖拉机最小使用质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	TractorMinUsageWeight *string `json:"TractorMinUsageWeight,omitnil,omitempty" name:"TractorMinUsageWeight"`

	// 拖拉机最大允许载质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	TractorMaxAllowLoadCapacity *string `json:"TractorMaxAllowLoadCapacity,omitnil,omitempty" name:"TractorMaxAllowLoadCapacity"`

	// 外廓尺寸
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExternalSize *string `json:"ExternalSize,omitnil,omitempty" name:"ExternalSize"`

	// 检验记录
	// 注意：此字段可能返回 null，表示取不到有效值。
	Record *string `json:"Record,omitnil,omitempty" name:"Record"`

	// 类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 住址
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`
}

type TextVatInvoice struct {
	// 识别出的字段名称（关键字）。支持以下字段的识别：
	// 发票代码、 发票号码、 打印发票代码、 打印发票号码、 开票日期、 购买方识别号、 小写金额、 价税合计(大写)、 销售方识别号、 校验码、 购买方名称、 销售方名称、 税额、 复核、 联次名称、 备注、 联次、 密码区、 开票人、 收款人、 （货物或应税劳务、服务名称）、省、 市、 服务类型、 通行费标志、 是否代开、 是否收购、 合计金额、 是否有公司印章、 发票消费类型、 车船税、 机器编号、 成品油标志、 税率、 合计税额、 （购买方地址、电话）、 （销售方地址、电话）、 单价、 金额、 销售方开户行及账号、 购买方开户行及账号、 规格型号、 发票名称、 单位、 数量、 校验码备选、 校验码后六位备选、发票号码备选、车牌号、类型、通行日期起、通行日期止、发票类型。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 识别出的字段名称对应的值，也就是字段Name对应的字符串结果。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 字段在原图中的中的四点坐标。
	// 注意：此字段可能返回 null，表示取不到有效值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Polygon *Polygon `json:"Polygon,omitnil,omitempty" name:"Polygon"`
}

type TextVehicleBack struct {
	// 号牌号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PlateNo *string `json:"PlateNo,omitnil,omitempty" name:"PlateNo"`

	// 档案编号
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileNo *string `json:"FileNo,omitnil,omitempty" name:"FileNo"`

	// 核定人数
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowNum *string `json:"AllowNum,omitnil,omitempty" name:"AllowNum"`

	// 总质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalMass *string `json:"TotalMass,omitnil,omitempty" name:"TotalMass"`

	// 整备质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	CurbWeight *string `json:"CurbWeight,omitnil,omitempty" name:"CurbWeight"`

	// 核定载质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	LoadQuality *string `json:"LoadQuality,omitnil,omitempty" name:"LoadQuality"`

	// 外廓尺寸
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExternalSize *string `json:"ExternalSize,omitnil,omitempty" name:"ExternalSize"`

	// 备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Marks *string `json:"Marks,omitnil,omitempty" name:"Marks"`

	// 检验记录
	// 注意：此字段可能返回 null，表示取不到有效值。
	Record *string `json:"Record,omitnil,omitempty" name:"Record"`

	// 准牵引总质量
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalQuasiMass *string `json:"TotalQuasiMass,omitnil,omitempty" name:"TotalQuasiMass"`

	// 副页编码
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubPageCode *string `json:"SubPageCode,omitnil,omitempty" name:"SubPageCode"`

	// 燃料种类
	// 
	// 注意：此字段可能返回 null，表示取不到有效值。
	FuelType *string `json:"FuelType,omitnil,omitempty" name:"FuelType"`

	// 住址
	AddressElectronic *string `json:"AddressElectronic,omitnil,omitempty" name:"AddressElectronic"`

	// 发证机关
	IssueAuthorityElectronic *string `json:"IssueAuthorityElectronic,omitnil,omitempty" name:"IssueAuthorityElectronic"`

	// 车身颜色
	CarBodyColor *string `json:"CarBodyColor,omitnil,omitempty" name:"CarBodyColor"`
}

type TextVehicleFront struct {
	// 号牌号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PlateNo *string `json:"PlateNo,omitnil,omitempty" name:"PlateNo"`

	// 车辆类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 所有人
	// 注意：此字段可能返回 null，表示取不到有效值。
	Owner *string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// 住址
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 使用性质
	// 注意：此字段可能返回 null，表示取不到有效值。
	UseCharacter *string `json:"UseCharacter,omitnil,omitempty" name:"UseCharacter"`

	// 品牌型号
	// 注意：此字段可能返回 null，表示取不到有效值。
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 车辆识别代号
	// 注意：此字段可能返回 null，表示取不到有效值。
	Vin *string `json:"Vin,omitnil,omitempty" name:"Vin"`

	// 发动机号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	EngineNo *string `json:"EngineNo,omitnil,omitempty" name:"EngineNo"`

	// 注册日期
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegisterDate *string `json:"RegisterDate,omitnil,omitempty" name:"RegisterDate"`

	// 发证日期
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// 印章
	// 注意：此字段可能返回 null，表示取不到有效值。
	Seal *string `json:"Seal,omitnil,omitempty" name:"Seal"`

	// 状态，该字段仅支持电子行驶证返回
	StateElectronic *string `json:"StateElectronic,omitnil,omitempty" name:"StateElectronic"`

	// 检验有效期，该字段仅支持电子行驶证返回
	InspectionValidityTimeElectronic *string `json:"InspectionValidityTimeElectronic,omitnil,omitempty" name:"InspectionValidityTimeElectronic"`

	// 生成时间，该字段仅支持电子行驶证返回
	GenerationTimeElectronic *string `json:"GenerationTimeElectronic,omitnil,omitempty" name:"GenerationTimeElectronic"`
}

type TextWaybill struct {
	// <p>收件人姓名</p>
	RecName *WaybillObj `json:"RecName,omitnil,omitempty" name:"RecName"`

	// <p>收件人手机号</p>
	RecNum *WaybillObj `json:"RecNum,omitnil,omitempty" name:"RecNum"`

	// <p>收件人地址</p>
	RecAddr *WaybillObj `json:"RecAddr,omitnil,omitempty" name:"RecAddr"`

	// <p>寄件人姓名</p>
	SenderName *WaybillObj `json:"SenderName,omitnil,omitempty" name:"SenderName"`

	// <p>寄件人手机号</p>
	SenderNum *WaybillObj `json:"SenderNum,omitnil,omitempty" name:"SenderNum"`

	// <p>寄件人地址</p>
	SenderAddr *WaybillObj `json:"SenderAddr,omitnil,omitempty" name:"SenderAddr"`

	// <p>运单号, 当同时存在 母 / 子 运单号时， 该字段为子运单号</p>
	WaybillNum *WaybillObj `json:"WaybillNum,omitnil,omitempty" name:"WaybillNum"`

	// <p>母运单号， 当不存在母运单号时， 该字段为不存在</p>
	MainWaybillNum *WaybillObj `json:"MainWaybillNum,omitnil,omitempty" name:"MainWaybillNum"`
}

type TollInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 入口
	Entrance *string `json:"Entrance,omitnil,omitempty" name:"Entrance"`

	// 出口
	Exit *string `json:"Exit,omitnil,omitempty" name:"Exit"`

	// 高速标志（0：没有，1：有）
	HighwayMark *int64 `json:"HighwayMark,omitnil,omitempty" name:"HighwayMark"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`
}

type TrainTicket struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 乘车日期
	DateGetOn *string `json:"DateGetOn,omitnil,omitempty" name:"DateGetOn"`

	// 乘车时间
	TimeGetOn *string `json:"TimeGetOn,omitnil,omitempty" name:"TimeGetOn"`

	// 乘车人姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 出发车站
	StationGetOn *string `json:"StationGetOn,omitnil,omitempty" name:"StationGetOn"`

	// 到达车站
	StationGetOff *string `json:"StationGetOff,omitnil,omitempty" name:"StationGetOff"`

	// 座位类型
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 总金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 序列号
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// 身份证号
	UserID *string `json:"UserID,omitnil,omitempty" name:"UserID"`

	// 检票口
	GateNumber *string `json:"GateNumber,omitnil,omitempty" name:"GateNumber"`

	// 车次
	TrainNumber *string `json:"TrainNumber,omitnil,omitempty" name:"TrainNumber"`

	// 手续费
	HandlingFee *string `json:"HandlingFee,omitnil,omitempty" name:"HandlingFee"`

	// 原票价
	OriginalFare *string `json:"OriginalFare,omitnil,omitempty" name:"OriginalFare"`

	// 大写金额
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 座位号
	SeatNumber *string `json:"SeatNumber,omitnil,omitempty" name:"SeatNumber"`

	// 取票地址
	PickUpAddress *string `json:"PickUpAddress,omitnil,omitempty" name:"PickUpAddress"`

	// 是否始发改签
	TicketChange *string `json:"TicketChange,omitnil,omitempty" name:"TicketChange"`

	// 加收票价
	AdditionalFare *string `json:"AdditionalFare,omitnil,omitempty" name:"AdditionalFare"`

	// 收据号码
	ReceiptNumber *string `json:"ReceiptNumber,omitnil,omitempty" name:"ReceiptNumber"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 是否仅供报销使用（0：没有，1：有）
	ReimburseOnlyMark *int64 `json:"ReimburseOnlyMark,omitnil,omitempty" name:"ReimburseOnlyMark"`

	// 是否有退票费标识（0：没有，1：有）
	RefundMark *int64 `json:"RefundMark,omitnil,omitempty" name:"RefundMark"`

	// 是否有改签费标识（0：没有，1：有）
	TicketChangeMark *int64 `json:"TicketChangeMark,omitnil,omitempty" name:"TicketChangeMark"`
}

// Predefined struct for user
type TrainTicketOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type TrainTicketOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *TrainTicketOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TrainTicketOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TrainTicketOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TrainTicketOCRResponseParams struct {
	// 编号
	TicketNum *string `json:"TicketNum,omitnil,omitempty" name:"TicketNum"`

	// 出发站
	StartStation *string `json:"StartStation,omitnil,omitempty" name:"StartStation"`

	// 到达站
	DestinationStation *string `json:"DestinationStation,omitnil,omitempty" name:"DestinationStation"`

	// 出发时间
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 车次
	TrainNum *string `json:"TrainNum,omitnil,omitempty" name:"TrainNum"`

	// 座位号
	Seat *string `json:"Seat,omitnil,omitempty" name:"Seat"`

	// 姓名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 票价
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 席别
	SeatCategory *string `json:"SeatCategory,omitnil,omitempty" name:"SeatCategory"`

	// 身份证号
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 发票消费类型：交通
	InvoiceType *string `json:"InvoiceType,omitnil,omitempty" name:"InvoiceType"`

	// 序列号
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`

	// 加收票价
	AdditionalCost *string `json:"AdditionalCost,omitnil,omitempty" name:"AdditionalCost"`

	// 手续费
	HandlingFee *string `json:"HandlingFee,omitnil,omitempty" name:"HandlingFee"`

	// 大写金额（票面有大写金额该字段才有值）
	LegalAmount *string `json:"LegalAmount,omitnil,omitempty" name:"LegalAmount"`

	// 售票站
	TicketStation *string `json:"TicketStation,omitnil,omitempty" name:"TicketStation"`

	// 原票价（一般有手续费的才有原始票价字段）
	OriginalPrice *string `json:"OriginalPrice,omitnil,omitempty" name:"OriginalPrice"`

	// 发票类型：火车票、火车票补票、火车票退票凭证
	InvoiceStyle *string `json:"InvoiceStyle,omitnil,omitempty" name:"InvoiceStyle"`

	// 收据号码
	ReceiptNumber *string `json:"ReceiptNumber,omitnil,omitempty" name:"ReceiptNumber"`

	// 仅供报销使用：1为是，0为否
	IsReceipt *string `json:"IsReceipt,omitnil,omitempty" name:"IsReceipt"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TrainTicketOCRResponse struct {
	*tchttp.BaseResponse
	Response *TrainTicketOCRResponseParams `json:"Response"`
}

func (r *TrainTicketOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TrainTicketOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Usage struct {
	// <p>输入 Token 数，包含文本 Token 与图像视觉 Token。</p>
	PromptTokens *int64 `json:"PromptTokens,omitnil,omitempty" name:"PromptTokens"`

	// <p>输出 Token 数，按 OCR 结果 JSON 字符串计算。</p>
	CompletionTokens *int64 `json:"CompletionTokens,omitnil,omitempty" name:"CompletionTokens"`

	// <p>总 Token 数 = PromptTokens + CompletionTokens，作为计费口径。</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`
}

type UsedCarPurchaseInvoice struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 是否存在二维码（0：没有，1：有）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 销货单位名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方电话
	SellerTel *string `json:"SellerTel,omitnil,omitempty" name:"SellerTel"`

	// 销售方单位代码/个人身份证号
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 销售方地址
	SellerAddress *string `json:"SellerAddress,omitnil,omitempty" name:"SellerAddress"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方单位代码/个人身份证号
	BuyerID *string `json:"BuyerID,omitnil,omitempty" name:"BuyerID"`

	// 购买方地址
	BuyerAddress *string `json:"BuyerAddress,omitnil,omitempty" name:"BuyerAddress"`

	// 购买方电话
	BuyerTel *string `json:"BuyerTel,omitnil,omitempty" name:"BuyerTel"`

	// 二手车市场
	CompanyName *string `json:"CompanyName,omitnil,omitempty" name:"CompanyName"`

	// 二手车市场纳税人识别号
	CompanyTaxID *string `json:"CompanyTaxID,omitnil,omitempty" name:"CompanyTaxID"`

	// 二手车市场开户银行和账号
	CompanyBankAccount *string `json:"CompanyBankAccount,omitnil,omitempty" name:"CompanyBankAccount"`

	// 二手车市场电话
	CompanyTel *string `json:"CompanyTel,omitnil,omitempty" name:"CompanyTel"`

	// 二手车市场地址
	CompanyAddress *string `json:"CompanyAddress,omitnil,omitempty" name:"CompanyAddress"`

	// 转入地车辆管理所名称
	TransferAdministrationName *string `json:"TransferAdministrationName,omitnil,omitempty" name:"TransferAdministrationName"`

	// 车牌号
	LicensePlate *string `json:"LicensePlate,omitnil,omitempty" name:"LicensePlate"`

	// 登记证号
	RegistrationNumber *string `json:"RegistrationNumber,omitnil,omitempty" name:"RegistrationNumber"`

	// 车辆识别代码
	VIN *string `json:"VIN,omitnil,omitempty" name:"VIN"`

	// 厂牌型号
	VehicleModel *string `json:"VehicleModel,omitnil,omitempty" name:"VehicleModel"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 车辆类型
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 发票联次
	FormType *string `json:"FormType,omitnil,omitempty" name:"FormType"`

	// 发票联名
	FormName *string `json:"FormName,omitnil,omitempty" name:"FormName"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 经营拍卖单位
	AuctionOrgName *string `json:"AuctionOrgName,omitnil,omitempty" name:"AuctionOrgName"`

	// 经营拍卖单位地址
	AuctionOrgAddress *string `json:"AuctionOrgAddress,omitnil,omitempty" name:"AuctionOrgAddress"`

	// 经营拍卖单位纳税人识别号
	AuctionOrgTaxID *string `json:"AuctionOrgTaxID,omitnil,omitempty" name:"AuctionOrgTaxID"`

	// 经营拍卖单位开户银行账号
	AuctionOrgBankAccount *string `json:"AuctionOrgBankAccount,omitnil,omitempty" name:"AuctionOrgBankAccount"`

	// 经营拍卖单位电话
	AuctionOrgPhone *string `json:"AuctionOrgPhone,omitnil,omitempty" name:"AuctionOrgPhone"`

	// 开票人
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 税控码
	TaxCode *string `json:"TaxCode,omitnil,omitempty" name:"TaxCode"`

	// 机器编号
	MachineSerialNumber *string `json:"MachineSerialNumber,omitnil,omitempty" name:"MachineSerialNumber"`

	// 机打发票代码
	MachineCode *string `json:"MachineCode,omitnil,omitempty" name:"MachineCode"`

	// 机打发票号码
	MachineNumber *string `json:"MachineNumber,omitnil,omitempty" name:"MachineNumber"`
}

type UsedVehicleInvoiceInfo struct {
	// <p>所属税局</p>
	TaxBureau *string `json:"TaxBureau,omitnil,omitempty" name:"TaxBureau"`

	// <p>买方单位/个人</p>
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// <p>买方单位代码/身份证号码</p>
	BuyerNo *string `json:"BuyerNo,omitnil,omitempty" name:"BuyerNo"`

	// <p>买方单位/个人地址</p>
	BuyerAddress *string `json:"BuyerAddress,omitnil,omitempty" name:"BuyerAddress"`

	// <p>买方单位电话</p>
	BuyerTel *string `json:"BuyerTel,omitnil,omitempty" name:"BuyerTel"`

	// <p>卖方单位/个人</p>
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// <p>卖方单位代码/身份证号码</p>
	SellerNo *string `json:"SellerNo,omitnil,omitempty" name:"SellerNo"`

	// <p>卖方单位/个人地址</p>
	SellerAddress *string `json:"SellerAddress,omitnil,omitempty" name:"SellerAddress"`

	// <p>卖方单位电话</p>
	SellerTel *string `json:"SellerTel,omitnil,omitempty" name:"SellerTel"`

	// <p>车牌照号</p>
	VehicleLicenseNo *string `json:"VehicleLicenseNo,omitnil,omitempty" name:"VehicleLicenseNo"`

	// <p>登记证号</p>
	RegisterNo *string `json:"RegisterNo,omitnil,omitempty" name:"RegisterNo"`

	// <p>车架号/车辆识别代码</p>
	VehicleIdentifyNo *string `json:"VehicleIdentifyNo,omitnil,omitempty" name:"VehicleIdentifyNo"`

	// <p>转入地车辆管理所名称</p>
	ManagementOffice *string `json:"ManagementOffice,omitnil,omitempty" name:"ManagementOffice"`

	// <p>车价合计</p>
	VehicleTotalPrice *string `json:"VehicleTotalPrice,omitnil,omitempty" name:"VehicleTotalPrice"`

	// <p>经营、拍卖单位</p>
	Auctioneer *string `json:"Auctioneer,omitnil,omitempty" name:"Auctioneer"`

	// <p>经营、拍卖单位地址</p>
	AuctioneerAddress *string `json:"AuctioneerAddress,omitnil,omitempty" name:"AuctioneerAddress"`

	// <p>经营、拍卖单位纳税人识别号</p>
	AuctioneerTaxpayerNum *string `json:"AuctioneerTaxpayerNum,omitnil,omitempty" name:"AuctioneerTaxpayerNum"`

	// <p>经营、拍卖单位开户银行、账号</p>
	AuctioneerBankAccount *string `json:"AuctioneerBankAccount,omitnil,omitempty" name:"AuctioneerBankAccount"`

	// <p>经营、拍卖单位电话</p>
	AuctioneerTel *string `json:"AuctioneerTel,omitnil,omitempty" name:"AuctioneerTel"`

	// <p>二手车市场</p>
	Market *string `json:"Market,omitnil,omitempty" name:"Market"`

	// <p>二手车市场纳税人识别号</p>
	MarketTaxpayerNum *string `json:"MarketTaxpayerNum,omitnil,omitempty" name:"MarketTaxpayerNum"`

	// <p>二手车市场地址</p>
	MarketAddress *string `json:"MarketAddress,omitnil,omitempty" name:"MarketAddress"`

	// <p>二手车市场开户银行账号</p>
	MarketBankAccount *string `json:"MarketBankAccount,omitnil,omitempty" name:"MarketBankAccount"`

	// <p>二手车市场电话</p>
	MarketTel *string `json:"MarketTel,omitnil,omitempty" name:"MarketTel"`

	// <p>车价合计中文大写</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VehicleTotalPriceCN *string `json:"VehicleTotalPriceCN,omitnil,omitempty" name:"VehicleTotalPriceCN"`

	// <p>发票风险等级</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InvoiceRiskLevel *string `json:"InvoiceRiskLevel,omitnil,omitempty" name:"InvoiceRiskLevel"`

	// <p>车辆类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CarType *string `json:"CarType,omitnil,omitempty" name:"CarType"`

	// <p>厂牌型号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PlateModel *string `json:"PlateModel,omitnil,omitempty" name:"PlateModel"`

	// <p>作废人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AbandonerName *string `json:"AbandonerName,omitnil,omitempty" name:"AbandonerName"`

	// <p>作废日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AbandonDate *string `json:"AbandonDate,omitnil,omitempty" name:"AbandonDate"`

	// <p>开票方类型：1 经营单位，2 拍卖单位，03 二手车市场。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssuerType *string `json:"IssuerType,omitnil,omitempty" name:"IssuerType"`

	// <p>开票方纳税人识别号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssuerTaxCode *string `json:"IssuerTaxCode,omitnil,omitempty" name:"IssuerTaxCode"`

	// <p>自行编码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomCode *string `json:"CustomCode,omitnil,omitempty" name:"CustomCode"`

	// <p>商品编码</p>
	TaxClassifyCode *string `json:"TaxClassifyCode,omitnil,omitempty" name:"TaxClassifyCode"`

	// <p>零税率标识：空：非零税率，0：出口零税，1：免税，2：不征税，3 普通零税率</p>
	ZeroTaxRateMark *string `json:"ZeroTaxRateMark,omitnil,omitempty" name:"ZeroTaxRateMark"`
}

type Value struct {
	// 自动识别的字段内容
	AutoContent *string `json:"AutoContent,omitnil,omitempty" name:"AutoContent"`

	// 四点坐标
	// 注意：此字段可能返回 null，表示取不到有效值。
	Coord *Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`

	// 页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	PageIndex *string `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`
}

type VatElectronicInfo struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 税前金额
	PretaxAmount *string `json:"PretaxAmount,omitnil,omitempty" name:"PretaxAmount"`

	// 合计税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方纳税人识别号
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 开票人
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 小计金额
	SubTotal *string `json:"SubTotal,omitnil,omitempty" name:"SubTotal"`

	// 小计税额
	SubTax *string `json:"SubTax,omitnil,omitempty" name:"SubTax"`

	// 电子发票详细条目信息
	VatElectronicItems []*VatElectronicItemInfo `json:"VatElectronicItems,omitnil,omitempty" name:"VatElectronicItems"`

	// 业务类型标志
	ServiceTypeLabel *string `json:"ServiceTypeLabel,omitnil,omitempty" name:"ServiceTypeLabel"`

	// 价税合计(大写)前符号
	TotalCnMark *string `json:"TotalCnMark,omitnil,omitempty" name:"TotalCnMark"`

	// 价税合计(小写)前字样
	TotalMark *string `json:"TotalMark,omitnil,omitempty" name:"TotalMark"`

	// 合计金额前字样
	PretaxAmountMark *string `json:"PretaxAmountMark,omitnil,omitempty" name:"PretaxAmountMark"`

	// 合计税额前字样
	TaxMark *string `json:"TaxMark,omitnil,omitempty" name:"TaxMark"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 全电类型的多页pdf票据中，支持输出票面页码：当前第几页，一共第几页。
	InvoicePageIndex *string `json:"InvoicePageIndex,omitnil,omitempty" name:"InvoicePageIndex"`
}

type VatElectronicItemInfo struct {
	// <p>项目名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数量</p>
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// <p>规格型号</p>
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// <p>单价</p>
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// <p>金额</p>
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>税率</p>
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// <p>税额</p>
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// <p>单位</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>运输工具类型</p>
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// <p>运输工具牌号</p>
	VehicleBrand *string `json:"VehicleBrand,omitnil,omitempty" name:"VehicleBrand"`

	// <p>起始地</p>
	DeparturePlace *string `json:"DeparturePlace,omitnil,omitempty" name:"DeparturePlace"`

	// <p>到达地</p>
	ArrivalPlace *string `json:"ArrivalPlace,omitnil,omitempty" name:"ArrivalPlace"`

	// <p>运输货物名称，仅货物运输服务发票返回</p>
	TransportItemsName *string `json:"TransportItemsName,omitnil,omitempty" name:"TransportItemsName"`

	// <p>建筑服务发生地，仅建筑发票返回</p>
	PlaceOfBuildingService *string `json:"PlaceOfBuildingService,omitnil,omitempty" name:"PlaceOfBuildingService"`

	// <p>建筑项目名称，仅建筑发票返回</p>
	BuildingName *string `json:"BuildingName,omitnil,omitempty" name:"BuildingName"`

	// <p>产权证书/不动产权证号，仅不动产经营租赁服务发票返回</p>
	EstateNumber *string `json:"EstateNumber,omitnil,omitempty" name:"EstateNumber"`

	// <p>面积单位，仅不动产经营租赁服务发票返回</p>
	AreaUnit *string `json:"AreaUnit,omitnil,omitempty" name:"AreaUnit"`

	// <p>出行人，仅旅客运输服务发票返回</p>
	Traveler *string `json:"Traveler,omitnil,omitempty" name:"Traveler"`

	// <p>有效身份证件号，仅旅客运输服务发票返回</p>
	TravelerID *string `json:"TravelerID,omitnil,omitempty" name:"TravelerID"`

	// <p>出行日期，仅旅客运输服务发票返回</p>
	TravelDate *string `json:"TravelDate,omitnil,omitempty" name:"TravelDate"`

	// <p>等级，仅旅客运输服务发票返回</p>
	TravelLevel *string `json:"TravelLevel,omitnil,omitempty" name:"TravelLevel"`

	// <p>通行日期起</p>
	DateStart *string `json:"DateStart,omitnil,omitempty" name:"DateStart"`

	// <p>通行日期止</p>
	DateEnd *string `json:"DateEnd,omitnil,omitempty" name:"DateEnd"`

	// <p>车架号</p>
	VinNo *string `json:"VinNo,omitnil,omitempty" name:"VinNo"`
}

type VatInvoice struct {
	// <p>发票代码</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>发票号码</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// <p>开票日期</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>购方抬头<br>通用机打发票类型时不返回</p>
	BuyerName *string `json:"BuyerName,omitnil,omitempty" name:"BuyerName"`

	// <p>购方税号<br>通用机打发票类型时不返回</p>
	BuyerTaxCode *string `json:"BuyerTaxCode,omitnil,omitempty" name:"BuyerTaxCode"`

	// <p>购方地址电话<br>通用机打发票类型做不返回</p>
	BuyerAddressPhone *string `json:"BuyerAddressPhone,omitnil,omitempty" name:"BuyerAddressPhone"`

	// <p>购方银行账号<br>通用机打发票类型时不返回</p>
	BuyerBankAccount *string `json:"BuyerBankAccount,omitnil,omitempty" name:"BuyerBankAccount"`

	// <p>销方名称</p>
	SellerName *string `json:"SellerName,omitnil,omitempty" name:"SellerName"`

	// <p>销方税号</p>
	SellerTaxCode *string `json:"SellerTaxCode,omitnil,omitempty" name:"SellerTaxCode"`

	// <p>销方地址电话</p>
	SellerAddressPhone *string `json:"SellerAddressPhone,omitnil,omitempty" name:"SellerAddressPhone"`

	// <p>销方银行账号</p>
	SellerBankAccount *string `json:"SellerBankAccount,omitnil,omitempty" name:"SellerBankAccount"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>机器编码</p>
	MachineNo *string `json:"MachineNo,omitnil,omitempty" name:"MachineNo"`

	// <p>票种类型<br>01：增值税专用发票，<br>02：货运运输业增值税专用发票，<br>03：机动车销售统一发票，<br>04：增值税普通发票，<br>08：增值税电子专用发票（含全电，全电仅新版接口支持），<br>09：全电发票，<br>0901：全电纸质发票(增值税专用发票)，<br>0903：全电纸质(机动车销售统一发票)，<br>0904：全电纸质发票(增值税普通发票)，<br>0910：电子发票(普通发票)，<br>0915：全电纸质(二手车销售统一发票)，<br>0920：电子发票(增值税专用发票)，<br>0930：电子发票(机动车销售统一发票)，<br>0940：电子发票(二手车销售统一发票)，<br>10：增值税电子普通发票（含全电，全电仅新版接口支持），<br>11：增值税普通发票（卷式），<br>14：增值税电子（通行费）发票，<br>15：二手车销售统一发票，<br>32：深圳区块链发票，<br>61：电子发票（航空运输电子客票行程单），<br>8208：电子发票(通行费发票)，<br>83：电子发票(铁路电子客票)，<br>100：区块链发票，<br>101：财政票据，<br>102：通用电子发票，<br>103：车辆通行费</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>具体的全电发票类型：01: 全电专用发票；02：全电普通发票；03：全电火车票；04：全电机票行程单</p>
	ElectronicType *string `json:"ElectronicType,omitnil,omitempty" name:"ElectronicType"`

	// <p>检验码</p>
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// <p>是否作废（红冲）是否作废（红冲）<br>Y：已作废，N：未作废，H：红冲，HP：部分红冲，HF：全额红冲</p>
	IsAbandoned *string `json:"IsAbandoned,omitnil,omitempty" name:"IsAbandoned"`

	// <p>是否有销货清单<br>Y: 有清单 N：无清单<br>卷票无</p>
	HasSellerList *string `json:"HasSellerList,omitnil,omitempty" name:"HasSellerList"`

	// <p>销货清单标题</p>
	SellerListTitle *string `json:"SellerListTitle,omitnil,omitempty" name:"SellerListTitle"`

	// <p>销货清单税额</p>
	SellerListTax *string `json:"SellerListTax,omitnil,omitempty" name:"SellerListTax"`

	// <p>不含税金额</p>
	AmountWithoutTax *string `json:"AmountWithoutTax,omitnil,omitempty" name:"AmountWithoutTax"`

	// <p>税额</p>
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`

	// <p>含税金额</p>
	AmountWithTax *string `json:"AmountWithTax,omitnil,omitempty" name:"AmountWithTax"`

	// <p>项目明细</p>
	Items []*VatInvoiceItem `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>所属税局</p>
	TaxBureau *string `json:"TaxBureau,omitnil,omitempty" name:"TaxBureau"`

	// <p>通行费标志:Y、是;N、否</p>
	TrafficFreeFlag *string `json:"TrafficFreeFlag,omitnil,omitempty" name:"TrafficFreeFlag"`

	// <p>是否为红票</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RedLetterInvoiceMark *bool `json:"RedLetterInvoiceMark,omitnil,omitempty" name:"RedLetterInvoiceMark"`

	// <p>开具类型标识（0: 委托代开，1：自开，2：代开，3：代办退税</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssuingTypeMark *int64 `json:"IssuingTypeMark,omitnil,omitempty" name:"IssuingTypeMark"`

	// <p>代开销售方名称</p>
	SellerAgentName *string `json:"SellerAgentName,omitnil,omitempty" name:"SellerAgentName"`

	// <p>代开销售方税号</p>
	SellerAgentTaxID *string `json:"SellerAgentTaxID,omitnil,omitempty" name:"SellerAgentTaxID"`

	// <p>地区代码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// <p>复核人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReviewerName *string `json:"ReviewerName,omitnil,omitempty" name:"ReviewerName"`

	// <p>开票人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IssuerName *string `json:"IssuerName,omitnil,omitempty" name:"IssuerName"`

	// <p>收款人</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PayeeName *string `json:"PayeeName,omitnil,omitempty" name:"PayeeName"`

	// <p>开票机号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MachineCode *string `json:"MachineCode,omitnil,omitempty" name:"MachineCode"`

	// <p>税控码/密码区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxControlCode *string `json:"TaxControlCode,omitnil,omitempty" name:"TaxControlCode"`

	// <p>价税合计（中文大写）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AmountWithTaxCN *string `json:"AmountWithTaxCN,omitnil,omitempty" name:"AmountWithTaxCN"`

	// <p>税率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// <p>特殊票种代码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecialTicketCode *string `json:"SpecialTicketCode,omitnil,omitempty" name:"SpecialTicketCode"`

	// <p>红字发票信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RedLetterInvoices []*RedLetterInvoiceItem `json:"RedLetterInvoices,omitnil,omitempty" name:"RedLetterInvoices"`

	// <p>全电类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullElectronicType *string `json:"FullElectronicType,omitnil,omitempty" name:"FullElectronicType"`

	// <p>OFD版式文件下载链接</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OfdUrl *string `json:"OfdUrl,omitnil,omitempty" name:"OfdUrl"`

	// <p>PDF版式文件下载链接</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PdfUrl *string `json:"PdfUrl,omitnil,omitempty" name:"PdfUrl"`

	// <p>原发票代码，对应蓝字发票代码。</p>
	OriginalCode *string `json:"OriginalCode,omitnil,omitempty" name:"OriginalCode"`

	// <p>原发票号码，对应蓝字发票号码。</p>
	OriginalNumber *string `json:"OriginalNumber,omitnil,omitempty" name:"OriginalNumber"`
}

type VatInvoiceGoodsInfo struct {
	// 项目名称
	Item *string `json:"Item,omitnil,omitempty" name:"Item"`

	// 规格型号
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// 单位
	MeasurementDimension *string `json:"MeasurementDimension,omitnil,omitempty" name:"MeasurementDimension"`

	// 价格
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 数量
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 金额
	Amount *string `json:"Amount,omitnil,omitempty" name:"Amount"`

	// 税率(如6%、免税)
	TaxScheme *string `json:"TaxScheme,omitnil,omitempty" name:"TaxScheme"`

	// 税额
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`
}

type VatInvoiceInfo struct {
	// 校验码
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 发票联次
	FormType *string `json:"FormType,omitnil,omitempty" name:"FormType"`

	// 车船税
	TravelTax *string `json:"TravelTax,omitnil,omitempty" name:"TravelTax"`

	// 购买方地址电话
	BuyerAddrTel *string `json:"BuyerAddrTel,omitnil,omitempty" name:"BuyerAddrTel"`

	// 购买方银行账号
	BuyerBankAccount *string `json:"BuyerBankAccount,omitnil,omitempty" name:"BuyerBankAccount"`

	// 公司印章内容
	CompanySealContent *string `json:"CompanySealContent,omitnil,omitempty" name:"CompanySealContent"`

	// 税务局章内容
	TaxSealContent *string `json:"TaxSealContent,omitnil,omitempty" name:"TaxSealContent"`

	// 服务类型
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 是否存在二维码（0：没有，1：有）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 是否有代开标记（0：没有，1：有）
	AgentMark *int64 `json:"AgentMark,omitnil,omitempty" name:"AgentMark"`

	// 是否有通行费标记（0：没有，1：有）
	TransitMark *int64 `json:"TransitMark,omitnil,omitempty" name:"TransitMark"`

	// 是否有成品油标记（0：没有，1：有）
	OilMark *int64 `json:"OilMark,omitnil,omitempty" name:"OilMark"`

	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 机打发票号码
	NumberConfirm *string `json:"NumberConfirm,omitnil,omitempty" name:"NumberConfirm"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 税前金额
	PretaxAmount *string `json:"PretaxAmount,omitnil,omitempty" name:"PretaxAmount"`

	// 合计税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 机器编号
	MachineCode *string `json:"MachineCode,omitnil,omitempty" name:"MachineCode"`

	// 密码区
	Ciphertext *string `json:"Ciphertext,omitnil,omitempty" name:"Ciphertext"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方纳税人识别号
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 销售方地址电话
	SellerAddrTel *string `json:"SellerAddrTel,omitnil,omitempty" name:"SellerAddrTel"`

	// 销售方银行账号
	SellerBankAccount *string `json:"SellerBankAccount,omitnil,omitempty" name:"SellerBankAccount"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 开票人
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// 复核人
	Reviewer *string `json:"Reviewer,omitnil,omitempty" name:"Reviewer"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 增值税发票项目信息
	VatInvoiceItemInfos []*VatInvoiceItemInfo `json:"VatInvoiceItemInfos,omitnil,omitempty" name:"VatInvoiceItemInfos"`

	// 机打发票代码
	CodeConfirm *string `json:"CodeConfirm,omitnil,omitempty" name:"CodeConfirm"`

	// 收款人
	Receiptor *string `json:"Receiptor,omitnil,omitempty" name:"Receiptor"`

	// 是否有全电纸质票（0：没有，1：有）
	ElectronicFullMark *int64 `json:"ElectronicFullMark,omitnil,omitempty" name:"ElectronicFullMark"`

	// 全电号码
	ElectronicFullNumber *string `json:"ElectronicFullNumber,omitnil,omitempty" name:"ElectronicFullNumber"`

	// 发票联名
	FormName *string `json:"FormName,omitnil,omitempty" name:"FormName"`

	// 是否有区块链标记（0：没有，1：有）	
	BlockChainMark *int64 `json:"BlockChainMark,omitnil,omitempty" name:"BlockChainMark"`

	// 是否有收购标记（0：没有，1：有）	
	AcquisitionMark *int64 `json:"AcquisitionMark,omitnil,omitempty" name:"AcquisitionMark"`

	// 小计金额
	SubTotal *string `json:"SubTotal,omitnil,omitempty" name:"SubTotal"`

	// 小计税额
	SubTax *string `json:"SubTax,omitnil,omitempty" name:"SubTax"`
}

type VatInvoiceItem struct {
	// <p>行号</p>
	LineNo *string `json:"LineNo,omitnil,omitempty" name:"LineNo"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>规格</p>
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`

	// <p>单位</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>数量</p>
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// <p>单价</p>
	UnitPrice *string `json:"UnitPrice,omitnil,omitempty" name:"UnitPrice"`

	// <p>不含税金额</p>
	AmountWithoutTax *string `json:"AmountWithoutTax,omitnil,omitempty" name:"AmountWithoutTax"`

	// <p>税率</p>
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// <p>税额</p>
	TaxAmount *string `json:"TaxAmount,omitnil,omitempty" name:"TaxAmount"`

	// <p>税收分类编码</p>
	TaxClassifyCode *string `json:"TaxClassifyCode,omitnil,omitempty" name:"TaxClassifyCode"`

	// <p>运输工具类型</p>
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// <p>运输工具牌号</p>
	VehicleBrand *string `json:"VehicleBrand,omitnil,omitempty" name:"VehicleBrand"`

	// <p>起始地</p>
	DeparturePlace *string `json:"DeparturePlace,omitnil,omitempty" name:"DeparturePlace"`

	// <p>到达地</p>
	ArrivalPlace *string `json:"ArrivalPlace,omitnil,omitempty" name:"ArrivalPlace"`

	// <p>运输货物名称</p>
	TransportItemsName *string `json:"TransportItemsName,omitnil,omitempty" name:"TransportItemsName"`

	// <p>建筑服务发生地</p>
	ConstructionPlace *string `json:"ConstructionPlace,omitnil,omitempty" name:"ConstructionPlace"`

	// <p>建筑项目名称</p>
	ConstructionName *string `json:"ConstructionName,omitnil,omitempty" name:"ConstructionName"`

	// <p>原始税率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OriginalTaxRate *string `json:"OriginalTaxRate,omitnil,omitempty" name:"OriginalTaxRate"`

	// <p>原始税额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OriginalTaxAmount *string `json:"OriginalTaxAmount,omitnil,omitempty" name:"OriginalTaxAmount"`

	// <p>零税率标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZeroTaxRateMark *string `json:"ZeroTaxRateMark,omitnil,omitempty" name:"ZeroTaxRateMark"`

	// <p>含税单价</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxIncludedUnitPrice *string `json:"TaxIncludedUnitPrice,omitnil,omitempty" name:"TaxIncludedUnitPrice"`

	// <p>含税金额</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaxIncludedAmount *float64 `json:"TaxIncludedAmount,omitnil,omitempty" name:"TaxIncludedAmount"`
}

type VatInvoiceItemInfo struct {
	// 项目名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规格型号
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// 单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 数量
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 单价
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 税率
	TaxRate *string `json:"TaxRate,omitnil,omitempty" name:"TaxRate"`

	// 税额
	Tax *string `json:"Tax,omitnil,omitempty" name:"Tax"`

	// 通行日期起
	DateStart *string `json:"DateStart,omitnil,omitempty" name:"DateStart"`

	// 通行日期止
	DateEnd *string `json:"DateEnd,omitnil,omitempty" name:"DateEnd"`

	// 车牌号
	LicensePlate *string `json:"LicensePlate,omitnil,omitempty" name:"LicensePlate"`

	// 车辆类型
	VehicleType *string `json:"VehicleType,omitnil,omitempty" name:"VehicleType"`

	// 序号
	SerialNumber *string `json:"SerialNumber,omitnil,omitempty" name:"SerialNumber"`
}

// Predefined struct for user
type VatInvoiceOCRRequestParams struct {
	// 图片/PDF的 Base64 值。支持的文件格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片/PDF大小：所下载文件经Base64编码后不超过 10M。文件下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。输入参数 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。支持的文件格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片/PDF大小：所下载文件经 Base64 编码后不超过 10M。文件下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type VatInvoiceOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片/PDF的 Base64 值。支持的文件格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片/PDF大小：所下载文件经Base64编码后不超过 10M。文件下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。输入参数 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片/PDF的 Url 地址。支持的文件格式：PNG、JPG、JPEG、PDF，暂不支持 GIF 格式。支持的图片/PDF大小：所下载文件经 Base64 编码后不超过 10M。文件下载时间不超过 3 秒。支持的图片像素：需介于20-10000px之间。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 是否开启PDF识别，默认值为false，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *uint64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *VatInvoiceOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VatInvoiceOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VatInvoiceOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VatInvoiceOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	VatInvoiceInfos []*TextVatInvoice `json:"VatInvoiceInfos,omitnil,omitempty" name:"VatInvoiceInfos"`

	// 明细条目。VatInvoiceInfos中关于明细项的具体条目。
	Items []*VatInvoiceItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 默认值为0。如果图片为PDF时，返回PDF的总页数。
	PdfPageSize *int64 `json:"PdfPageSize,omitnil,omitempty" name:"PdfPageSize"`

	// 图片旋转角度（角度制），文本的水平方向为0°；顺时针为正，逆时针为负。点击查看<a href="https://cloud.tencent.com/document/product/866/45139">如何纠正倾斜文本</a>
	Angle *float64 `json:"Angle,omitnil,omitempty" name:"Angle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VatInvoiceOCRResponse struct {
	*tchttp.BaseResponse
	Response *VatInvoiceOCRResponseParams `json:"Response"`
}

func (r *VatInvoiceOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VatInvoiceOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VatInvoiceRoll struct {
	// 发票名称
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// 发票代码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 发票号码
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`

	// 机打发票号码
	NumberConfirm *string `json:"NumberConfirm,omitnil,omitempty" name:"NumberConfirm"`

	// 开票日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 校验码
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 销售方名称
	Seller *string `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 销售方纳税人识别号
	SellerTaxID *string `json:"SellerTaxID,omitnil,omitempty" name:"SellerTaxID"`

	// 购买方名称
	Buyer *string `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 购买方纳税人识别号
	BuyerTaxID *string `json:"BuyerTaxID,omitnil,omitempty" name:"BuyerTaxID"`

	// 种类
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 价税合计（小写）
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 价税合计（大写）
	TotalCn *string `json:"TotalCn,omitnil,omitempty" name:"TotalCn"`

	// 发票消费类型
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 省
	Province *string `json:"Province,omitnil,omitempty" name:"Province"`

	// 市
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// 是否有公司印章（0：没有，1：有）
	CompanySealMark *int64 `json:"CompanySealMark,omitnil,omitempty" name:"CompanySealMark"`

	// 是否存在二维码（1：有，0：无）
	QRCodeMark *int64 `json:"QRCodeMark,omitnil,omitempty" name:"QRCodeMark"`

	// 服务类型
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 公司印章内容
	CompanySealContent *string `json:"CompanySealContent,omitnil,omitempty" name:"CompanySealContent"`

	// 税务局章内容
	TaxSealContent *string `json:"TaxSealContent,omitnil,omitempty" name:"TaxSealContent"`

	// 条目
	VatRollItems []*VatRollItem `json:"VatRollItems,omitnil,omitempty" name:"VatRollItems"`
}

type VatInvoiceUserInfo struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 纳税人识别号
	TaxId *string `json:"TaxId,omitnil,omitempty" name:"TaxId"`

	// 地 址、电 话
	AddrTel *string `json:"AddrTel,omitnil,omitempty" name:"AddrTel"`

	// 开户行及账号
	FinancialAccount *string `json:"FinancialAccount,omitnil,omitempty" name:"FinancialAccount"`
}

// Predefined struct for user
type VatInvoiceVerifyNewRequestParams struct {
	// 发票号码，8位、20位（全电票）
	InvoiceNo *string `json:"InvoiceNo,omitnil,omitempty" name:"InvoiceNo"`

	// 开票日期（不支持当天发票查询，支持五年以内开具的发票），格式：“YYYY-MM-DD”，如：2019-12-20。
	InvoiceDate *string `json:"InvoiceDate,omitnil,omitempty" name:"InvoiceDate"`

	// 发票代码（10或12 位），全电发票为空。查验超过5次后当日无法再查。
	InvoiceCode *string `json:"InvoiceCode,omitnil,omitempty" name:"InvoiceCode"`

	// 票种类型 01:增值税专用发票， 02:货运运输业增值税专用发 票， 03:机动车销售统一发票， 04:增值税普通发票， 08:增值税电子专用发票(含全电)， 10:增值税电子普通发票(含全电)， 11:增值税普通发票(卷式)， 14:增值税电子(通行费)发 票， 15:二手车销售统一发票，16:财务发票， 32:深圳区块链发票(云南区块链因业务调整现已下线)。
	InvoiceKind *string `json:"InvoiceKind,omitnil,omitempty" name:"InvoiceKind"`

	// 校验码后 6 位，增值税普通发票、增值税电子普通发票、增值税普通发票(卷式)、增值税电子普通发票(通行费)、全电纸质发票（增值税普通发票）、财政票据时必填;
	// 区块链为 5 位
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 不含税金额，增值税专用发票、增值税电子专用发票、机动车销售统一发票、二手车销售统一发票、区块链发票、财政发票时必填; 全电发票为价税合计(含税金额)
	Amount *string `json:"Amount,omitnil,omitempty" name:"Amount"`

	// 地区编码，通用机打电子发票时必填。
	// 广东:4400，浙江:3300
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 销方税号，通用机打电子发票必填，区块链发票时必填
	SellerTaxCode *string `json:"SellerTaxCode,omitnil,omitempty" name:"SellerTaxCode"`

	// 是否开启通用机打电子发票，默认为关闭。
	EnableCommonElectronic *bool `json:"EnableCommonElectronic,omitnil,omitempty" name:"EnableCommonElectronic"`

	// 是否允许查验当日发票，默认值为false。请注意，发票从开具到录入税局需要一定的时间来更新和验证发票信息，打开后仅支持查验已成功录入到税局中的当日发票。
	EnableTodayInvoice *bool `json:"EnableTodayInvoice,omitnil,omitempty" name:"EnableTodayInvoice"`
}

type VatInvoiceVerifyNewRequest struct {
	*tchttp.BaseRequest
	
	// 发票号码，8位、20位（全电票）
	InvoiceNo *string `json:"InvoiceNo,omitnil,omitempty" name:"InvoiceNo"`

	// 开票日期（不支持当天发票查询，支持五年以内开具的发票），格式：“YYYY-MM-DD”，如：2019-12-20。
	InvoiceDate *string `json:"InvoiceDate,omitnil,omitempty" name:"InvoiceDate"`

	// 发票代码（10或12 位），全电发票为空。查验超过5次后当日无法再查。
	InvoiceCode *string `json:"InvoiceCode,omitnil,omitempty" name:"InvoiceCode"`

	// 票种类型 01:增值税专用发票， 02:货运运输业增值税专用发 票， 03:机动车销售统一发票， 04:增值税普通发票， 08:增值税电子专用发票(含全电)， 10:增值税电子普通发票(含全电)， 11:增值税普通发票(卷式)， 14:增值税电子(通行费)发 票， 15:二手车销售统一发票，16:财务发票， 32:深圳区块链发票(云南区块链因业务调整现已下线)。
	InvoiceKind *string `json:"InvoiceKind,omitnil,omitempty" name:"InvoiceKind"`

	// 校验码后 6 位，增值税普通发票、增值税电子普通发票、增值税普通发票(卷式)、增值税电子普通发票(通行费)、全电纸质发票（增值税普通发票）、财政票据时必填;
	// 区块链为 5 位
	CheckCode *string `json:"CheckCode,omitnil,omitempty" name:"CheckCode"`

	// 不含税金额，增值税专用发票、增值税电子专用发票、机动车销售统一发票、二手车销售统一发票、区块链发票、财政发票时必填; 全电发票为价税合计(含税金额)
	Amount *string `json:"Amount,omitnil,omitempty" name:"Amount"`

	// 地区编码，通用机打电子发票时必填。
	// 广东:4400，浙江:3300
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 销方税号，通用机打电子发票必填，区块链发票时必填
	SellerTaxCode *string `json:"SellerTaxCode,omitnil,omitempty" name:"SellerTaxCode"`

	// 是否开启通用机打电子发票，默认为关闭。
	EnableCommonElectronic *bool `json:"EnableCommonElectronic,omitnil,omitempty" name:"EnableCommonElectronic"`

	// 是否允许查验当日发票，默认值为false。请注意，发票从开具到录入税局需要一定的时间来更新和验证发票信息，打开后仅支持查验已成功录入到税局中的当日发票。
	EnableTodayInvoice *bool `json:"EnableTodayInvoice,omitnil,omitempty" name:"EnableTodayInvoice"`
}

func (r *VatInvoiceVerifyNewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VatInvoiceVerifyNewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InvoiceNo")
	delete(f, "InvoiceDate")
	delete(f, "InvoiceCode")
	delete(f, "InvoiceKind")
	delete(f, "CheckCode")
	delete(f, "Amount")
	delete(f, "RegionCode")
	delete(f, "SellerTaxCode")
	delete(f, "EnableCommonElectronic")
	delete(f, "EnableTodayInvoice")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VatInvoiceVerifyNewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VatInvoiceVerifyNewResponseParams struct {
	// 增值税发票、购车发票、全电发票的基础要素字段信息。
	Invoice *VatInvoice `json:"Invoice,omitnil,omitempty" name:"Invoice"`

	// 机动车销售统一发票详细字段信息。
	VehicleInvoiceInfo *VehicleInvoiceInfo `json:"VehicleInvoiceInfo,omitnil,omitempty" name:"VehicleInvoiceInfo"`

	// 二手车销售统一发票详细字段信息。
	UsedVehicleInvoiceInfo *UsedVehicleInvoiceInfo `json:"UsedVehicleInvoiceInfo,omitnil,omitempty" name:"UsedVehicleInvoiceInfo"`

	// 通行费发票详细字段信息。
	PassInvoiceInfoList []*PassInvoiceInfo `json:"PassInvoiceInfoList,omitnil,omitempty" name:"PassInvoiceInfoList"`

	// 全电发票（铁路电子客票）详细字段信息。
	ElectronicTrainTicket *ElectronicTrainTicket `json:"ElectronicTrainTicket,omitnil,omitempty" name:"ElectronicTrainTicket"`

	// 全电发票（航空运输电子客票行程单）详细字段信息。
	ElectronicAirTransport *ElectronicAirTransport `json:"ElectronicAirTransport,omitnil,omitempty" name:"ElectronicAirTransport"`

	// 财政发票详细字段信息
	FinancialBill *FinancialBill `json:"FinancialBill,omitnil,omitempty" name:"FinancialBill"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VatInvoiceVerifyNewResponse struct {
	*tchttp.BaseResponse
	Response *VatInvoiceVerifyNewResponseParams `json:"Response"`
}

func (r *VatInvoiceVerifyNewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VatInvoiceVerifyNewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VatRollItem struct {
	// 项目名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 数量
	Quantity *string `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 单价
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`
}

type VehicleInvoiceInfo struct {
	// <p>车辆类型</p>
	CarType *string `json:"CarType,omitnil,omitempty" name:"CarType"`

	// <p>厂牌型号</p>
	PlateModel *string `json:"PlateModel,omitnil,omitempty" name:"PlateModel"`

	// <p>产地</p>
	ProduceAddress *string `json:"ProduceAddress,omitnil,omitempty" name:"ProduceAddress"`

	// <p>合格证号</p>
	CertificateNo *string `json:"CertificateNo,omitnil,omitempty" name:"CertificateNo"`

	// <p>进口证明书号</p>
	ImportNo *string `json:"ImportNo,omitnil,omitempty" name:"ImportNo"`

	// <p>LSVCA2NP9HN0xxxxx</p>
	VinNo *string `json:"VinNo,omitnil,omitempty" name:"VinNo"`

	// <p>完税证书号</p>
	PayTaxesNo *string `json:"PayTaxesNo,omitnil,omitempty" name:"PayTaxesNo"`

	// <p>吨位</p>
	Tonnage *string `json:"Tonnage,omitnil,omitempty" name:"Tonnage"`

	// <p>限乘人数</p>
	LimitCount *string `json:"LimitCount,omitnil,omitempty" name:"LimitCount"`

	// <p>发动机号码</p>
	EngineNo *string `json:"EngineNo,omitnil,omitempty" name:"EngineNo"`

	// <p>商检单号</p>
	BizCheckFormNo *string `json:"BizCheckFormNo,omitnil,omitempty" name:"BizCheckFormNo"`

	// <p>主管税务机关代码</p>
	TaxtationOrgCode *string `json:"TaxtationOrgCode,omitnil,omitempty" name:"TaxtationOrgCode"`

	// <p>主管税务机关名称</p>
	TaxtationOrgName *string `json:"TaxtationOrgName,omitnil,omitempty" name:"TaxtationOrgName"`

	// <p>税率</p>
	MotorTaxRate *string `json:"MotorTaxRate,omitnil,omitempty" name:"MotorTaxRate"`

	// <p>银行账号</p>
	MotorBankName *string `json:"MotorBankName,omitnil,omitempty" name:"MotorBankName"`

	// <p>开户行</p>
	MotorBankAccount *string `json:"MotorBankAccount,omitnil,omitempty" name:"MotorBankAccount"`

	// <p>销售地址</p>
	SellerAddress *string `json:"SellerAddress,omitnil,omitempty" name:"SellerAddress"`

	// <p>销售电话</p>
	SellerTel *string `json:"SellerTel,omitnil,omitempty" name:"SellerTel"`

	// <p>购方身份证</p>
	BuyerNo *string `json:"BuyerNo,omitnil,omitempty" name:"BuyerNo"`
}

// Predefined struct for user
type VehicleLicenseOCRRequestParams struct {
	// 图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。
	// 建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// FRONT 为行驶证主页正面（有红色印章的一面），
	// BACK 为行驶证副页正面（有号码号牌的一面），
	// DOUBLE 为行驶证主页正面和副页正面。
	// 默认值为：FRONT。
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// FRONT为行驶证主页正面（有红色印章的一面），BACK 为拖拉机行驶证副页正面识别
	TractorCardSide *string `json:"TractorCardSide,omitnil,omitempty" name:"TractorCardSide"`
}

type VehicleLicenseOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。要求图片经Base64编码后不超过 7M，分辨率建议500*800以上，支持PNG、JPG、JPEG、BMP格式。建议卡片部分占据图片2/3以上。图片下载时间不超过 3 秒。
	// 建议图片存储于腾讯云，可保障更高的下载速度和稳定性。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// FRONT 为行驶证主页正面（有红色印章的一面），
	// BACK 为行驶证副页正面（有号码号牌的一面），
	// DOUBLE 为行驶证主页正面和副页正面。
	// 默认值为：FRONT。
	CardSide *string `json:"CardSide,omitnil,omitempty" name:"CardSide"`

	// FRONT为行驶证主页正面（有红色印章的一面），BACK 为拖拉机行驶证副页正面识别
	TractorCardSide *string `json:"TractorCardSide,omitnil,omitempty" name:"TractorCardSide"`
}

func (r *VehicleLicenseOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VehicleLicenseOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "CardSide")
	delete(f, "TractorCardSide")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VehicleLicenseOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VehicleLicenseOCRResponseParams struct {
	// 行驶证主页正面的识别结果，CardSide 为 FRONT。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrontInfo *TextVehicleFront `json:"FrontInfo,omitnil,omitempty" name:"FrontInfo"`

	// 行驶证副页正面的识别结果，CardSide 为 BACK。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackInfo *TextVehicleBack `json:"BackInfo,omitnil,omitempty" name:"BackInfo"`

	// Code 告警码列表和释义：
	// -9102  复印件告警
	// -9103  翻拍件告警
	// -9104  反光告警
	// -9105  模糊告警
	// -9106  边框不完整告警
	// 注：告警码可以同时存在多个
	RecognizeWarnCode []*int64 `json:"RecognizeWarnCode,omitnil,omitempty" name:"RecognizeWarnCode"`

	// 告警码说明：
	// WARN_DRIVER_LICENSE_COPY_CARD 复印件告警
	// WARN_DRIVER_LICENSE_SCREENED_CARD 翻拍件告警
	// WARN_DRIVER_LICENSE_REFLECTION 反光告警
	// WARN_DRIVER_LICENSE_BLUR 模糊告警
	// WARN_DRIVER_LICENSE_BORDER_INCOMPLETE 边框不完整告警
	// 注：告警信息可以同时存在多个
	RecognizeWarnMsg []*string `json:"RecognizeWarnMsg,omitnil,omitempty" name:"RecognizeWarnMsg"`

	// 行驶证类型 电子行驶证：Electronic 普通行驶证：Normal
	VehicleLicenseType *string `json:"VehicleLicenseType,omitnil,omitempty" name:"VehicleLicenseType"`

	// 拖拉机行驶证副页正面的识别结果，CardSide 为 BACK。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TractorBackInfo *TextTractorVehicleBack `json:"TractorBackInfo,omitnil,omitempty" name:"TractorBackInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VehicleLicenseOCRResponse struct {
	*tchttp.BaseResponse
	Response *VehicleLicenseOCRResponseParams `json:"Response"`
}

func (r *VehicleLicenseOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VehicleLicenseOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VehicleRegCertInfo struct {
	// <p>识别出的字段名称(关键字)，支持以下字段：<br>【注册登记信息栏/摘要信息栏、转移登记摘要信息栏】<br>车辆型号、车辆识别代号/车架号、发动机号、制造厂名称、轴距、轮胎数、总质量、外廓尺寸、轴数、车辆出厂日期、发证日期、使用性质、车辆获得方式、车辆类型、国产/进口、燃料种类、车身颜色、发动机型号、车辆品牌、编号、转向形式、<br>机动车所有人1、身份证明名称1、号码1、登记机关1、登记日期1<br>机动车所有人2、身份证明名称2、号码2、登记机关2、登记日期2<br>机动车所有人3、身份证明名称3、号码3、登记机关3、登记日期3<br>机动车所有人4、身份证明名称4、号码4、登记机关4、登记日期4<br>机动车所有人5、身份证明名称5、号码5、登记机关5、登记日期5<br>机动车所有人6、身份证明名称6、号码6、登记机关6、登记日期6<br>机动车所有人7、身份证明名称7、号码7、登记机关7、登记日期7<br>【登记栏】<br>机动车登记证书编号、标题（目前支持转让登记、抵押登记、解除抵押）<br>[标题：转让登记]<br>姓名/名称、身份证明名称/号码、获得方式、机动车登记编号、转让登记日期<br>[标题：抵押登记]<br>抵押权人姓名/名称、身份证明名称/号码、抵押登记日期<br>[标题：解除抵押]<br>解除抵押日期</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>识别出的字段名称对应的值，也就是字段name对应的字符串结果。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type VehicleRegCertOCRRequestParams struct {
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type VehicleRegCertOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经Base64编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。
	// 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。
	// 支持的图片大小：所下载图片经 Base64 编码后不超过 7M。图片下载时间不超过 3 秒。
	// 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。
	// 非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *VehicleRegCertOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VehicleRegCertOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VehicleRegCertOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VehicleRegCertOCRResponseParams struct {
	// 机动车登记证书识别结果，具体内容请点击左侧链接。
	VehicleRegCertInfos []*VehicleRegCertInfo `json:"VehicleRegCertInfos,omitnil,omitempty" name:"VehicleRegCertInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VehicleRegCertOCRResponse struct {
	*tchttp.BaseResponse
	Response *VehicleRegCertOCRResponseParams `json:"Response"`
}

func (r *VehicleRegCertOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VehicleRegCertOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyBizLicenseEnterprise3RequestParams struct {
	// <p>统一社会信用代码</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`

	// <p>法人代表</p>
	LrName *string `json:"LrName,omitnil,omitempty" name:"LrName"`

	// <p>核验类型 </p><p>枚举值：</p><ul><li>ENT_2META： 企业名称 、统一社会信用代码</li><li>ENT_3META： 企业名称 、统一社会信用代码 、法人代表名称</li></ul>
	VerifyType *string `json:"VerifyType,omitnil,omitempty" name:"VerifyType"`
}

type VerifyBizLicenseEnterprise3Request struct {
	*tchttp.BaseRequest
	
	// <p>统一社会信用代码</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`

	// <p>法人代表</p>
	LrName *string `json:"LrName,omitnil,omitempty" name:"LrName"`

	// <p>核验类型 </p><p>枚举值：</p><ul><li>ENT_2META： 企业名称 、统一社会信用代码</li><li>ENT_3META： 企业名称 、统一社会信用代码 、法人代表名称</li></ul>
	VerifyType *string `json:"VerifyType,omitnil,omitempty" name:"VerifyType"`
}

func (r *VerifyBizLicenseEnterprise3Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyBizLicenseEnterprise3Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CreditCode")
	delete(f, "EntName")
	delete(f, "LrName")
	delete(f, "VerifyType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyBizLicenseEnterprise3Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyBizLicenseEnterprise3ResponseParams struct {
	// <p>0 成功，计费<br>1 系统异常，不计费<br>2 查询无结果，不计费</p>
	StatusCode *int64 `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// <p>验证结果<br>1：三要素完全匹配<br>0：三要素不完全匹配<br>仅StatusCode为0时返回</p>
	VerifyResult *int64 `json:"VerifyResult,omitnil,omitempty" name:"VerifyResult"`

	// <p>企业状态</p><p>枚举值：</p><ul><li>1： 开业（在营）/ 在营</li><li>2： 迁出 / 非在营</li><li>3： 注销</li><li>4： 吊销</li><li>5： 撤销</li><li>6： 停业</li><li>7： 撤销登记</li><li>0： 其他</li><li>/： 无法查询</li></ul><p>企业状态  当VerifyType参数为ENT_2META时，可返回：  0-7,  /   当VerifyType参数为ENT_3META时，可返回  1，2</p>
	OperatingStatus *string `json:"OperatingStatus,omitnil,omitempty" name:"OperatingStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyBizLicenseEnterprise3Response struct {
	*tchttp.BaseResponse
	Response *VerifyBizLicenseEnterprise3ResponseParams `json:"Response"`
}

func (r *VerifyBizLicenseEnterprise3Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyBizLicenseEnterprise3Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyBizLicenseEnterprise4RequestParams struct {
	// <p>统一社会信用代码</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`

	// <p>法人代表</p>
	LrName *string `json:"LrName,omitnil,omitempty" name:"LrName"`

	// <p>注册登记证件号码</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>请求体被加密后的密文（Base64 编码）。支持将 CreditCode、EntName、LrName、IdNum 中任意一个、多个或全部字段组成 JSON 后整包加密。启用加密时，本参数与 Encryption 均必填；已加密字段在外层传 &quot;&quot;，其余字段在外层传明文。不加密时无需传入。 示例值：/9j/cpA8uWgtLjDSY.....HmPx1Lt1A==</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>敏感数据加密信息，具体结构见左侧链接。对四要素中任意一个、多个或全部字段进行加密时，本参数与 EncryptedBody 均必填；不加密时无需传入。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type VerifyBizLicenseEnterprise4Request struct {
	*tchttp.BaseRequest
	
	// <p>统一社会信用代码</p>
	CreditCode *string `json:"CreditCode,omitnil,omitempty" name:"CreditCode"`

	// <p>企业名称</p>
	EntName *string `json:"EntName,omitnil,omitempty" name:"EntName"`

	// <p>法人代表</p>
	LrName *string `json:"LrName,omitnil,omitempty" name:"LrName"`

	// <p>注册登记证件号码</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>请求体被加密后的密文（Base64 编码）。支持将 CreditCode、EntName、LrName、IdNum 中任意一个、多个或全部字段组成 JSON 后整包加密。启用加密时，本参数与 Encryption 均必填；已加密字段在外层传 &quot;&quot;，其余字段在外层传明文。不加密时无需传入。 示例值：/9j/cpA8uWgtLjDSY.....HmPx1Lt1A==</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>敏感数据加密信息，具体结构见左侧链接。对四要素中任意一个、多个或全部字段进行加密时，本参数与 EncryptedBody 均必填；不加密时无需传入。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *VerifyBizLicenseEnterprise4Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyBizLicenseEnterprise4Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CreditCode")
	delete(f, "EntName")
	delete(f, "LrName")
	delete(f, "IdNum")
	delete(f, "EncryptedBody")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyBizLicenseEnterprise4Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyBizLicenseEnterprise4ResponseParams struct {
	// <p>请求状态</p><p>枚举值：</p><ul><li>0： 成功，计费</li><li>1： 系统异常，不计费</li></ul>
	StatusCode *int64 `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// <p>验证结果<br>1：四要素完全匹配<br>0：四要素不完全匹配<br>仅StatusCode为0时返回</p>
	VerifyResult *int64 `json:"VerifyResult,omitnil,omitempty" name:"VerifyResult"`

	// <p>统一社会信用代码是否一致<br>仅StatusCode为0时返回</p>
	IsCreditCodeConsistent *bool `json:"IsCreditCodeConsistent,omitnil,omitempty" name:"IsCreditCodeConsistent"`

	// <p>企业名称是否一致<br>仅StatusCode为0时返回</p>
	IsEntNameConsistent *bool `json:"IsEntNameConsistent,omitnil,omitempty" name:"IsEntNameConsistent"`

	// <p>法人代表是否一致<br>仅StatusCode为0时返回，企业名称与统一社会信用代码均未查得时，固定返回false</p>
	IsLrNameConsistent *bool `json:"IsLrNameConsistent,omitnil,omitempty" name:"IsLrNameConsistent"`

	// <p>注册登记证件号码是否一致<br>仅StatusCode为0时返回，企业名称与统一社会信用代码均未查得时，固定返回false</p>
	IsIdNumConsistent *bool `json:"IsIdNumConsistent,omitnil,omitempty" name:"IsIdNumConsistent"`

	// <p>经营状态</p><p>枚举值：</p><ul><li>1： 开业（在营）</li><li>2： 迁出</li><li>3： 注销</li><li>4： 吊销</li><li>5： 撤销</li><li>6： 停业</li><li>7： 撤销登记</li><li>0： 其他</li><li>/： 无法查询</li></ul>
	OperatingStatus *string `json:"OperatingStatus,omitnil,omitempty" name:"OperatingStatus"`

	// <p>营业期限：一般包括营业开始时间和结束时间</p><p>参数格式：yyyy-MM-dd/yyyy-MM-dd</p><p>无固定期限的格式为：yyyy-MM-dd/<br>部分企业历史数据可能为空，将返回：/<br>无法查询，将返回：/</p>
	OperatingPeriod *string `json:"OperatingPeriod,omitnil,omitempty" name:"OperatingPeriod"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyBizLicenseEnterprise4Response struct {
	*tchttp.BaseResponse
	Response *VerifyBizLicenseEnterprise4ResponseParams `json:"Response"`
}

func (r *VerifyBizLicenseEnterprise4Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyBizLicenseEnterprise4Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyGeneralCardWarnRequestParams struct {
	// <p>卡证类型参数，仅支持传入下列指定值，请按实际情况选择对应卡证类型，目前支持以下类型：<br><strong>身份证件</strong><br>0101 身份证<br>0102 护照<br><strong>经营证照</strong><br>0201 营业执照<br><strong>权属登记</strong><br>0301 行驶证<br><strong>资格许可</strong><br>0401 驾驶证</p>
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>推理 Prompt 模板，默认使用 VLM 对图片进行理解推理，同时支持使用 ${变量名} 进行推理。传入该参数即开启推理流程。</p><p>入参限制：长度限制：1–3000 字符</p>
	ReasoningPrompt *string `json:"ReasoningPrompt,omitnil,omitempty" name:"ReasoningPrompt"`

	// <p>推理输出配置。当 ReasoningPrompt 传入时建议同步传入，未传入时使用默认配置（OutputMode=enum, EnumValues=[&quot;true&quot;,&quot;false&quot;], EnableImageInput=true）。</p>
	ReasoningConfig *ReasoningConfig `json:"ReasoningConfig,omitnil,omitempty" name:"ReasoningConfig"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。 PhoneCam：手机相机水印  WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

type VerifyGeneralCardWarnRequest struct {
	*tchttp.BaseRequest
	
	// <p>卡证类型参数，仅支持传入下列指定值，请按实际情况选择对应卡证类型，目前支持以下类型：<br><strong>身份证件</strong><br>0101 身份证<br>0102 护照<br><strong>经营证照</strong><br>0201 营业执照<br><strong>权属登记</strong><br>0301 行驶证<br><strong>资格许可</strong><br>0401 驾驶证</p>
	CardType *string `json:"CardType,omitnil,omitempty" name:"CardType"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>推理 Prompt 模板，默认使用 VLM 对图片进行理解推理，同时支持使用 ${变量名} 进行推理。传入该参数即开启推理流程。</p><p>入参限制：长度限制：1–3000 字符</p>
	ReasoningPrompt *string `json:"ReasoningPrompt,omitnil,omitempty" name:"ReasoningPrompt"`

	// <p>推理输出配置。当 ReasoningPrompt 传入时建议同步传入，未传入时使用默认配置（OutputMode=enum, EnumValues=[&quot;true&quot;,&quot;false&quot;], EnableImageInput=true）。</p>
	ReasoningConfig *ReasoningConfig `json:"ReasoningConfig,omitnil,omitempty" name:"ReasoningConfig"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。 PhoneCam：手机相机水印  WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

func (r *VerifyGeneralCardWarnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyGeneralCardWarnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CardType")
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "ReasoningPrompt")
	delete(f, "ReasoningConfig")
	delete(f, "IgnoreWatermarkCategories")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyGeneralCardWarnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyGeneralCardWarnResponseParams struct {
	// <p>区域篡改提示</p>
	Tamper *GeneralCardWarnInfo `json:"Tamper,omitnil,omitempty" name:"Tamper"`

	// <p>AIGC合成提示</p>
	Synthesis *GeneralCardWarnInfo `json:"Synthesis,omitnil,omitempty" name:"Synthesis"`

	// <p>模板图片提示</p>
	Template *GeneralCardWarnInfo `json:"Template,omitnil,omitempty" name:"Template"`

	// <p>屏幕翻拍提示</p>
	RemakeScreen *GeneralCardWarnInfo `json:"RemakeScreen,omitnil,omitempty" name:"RemakeScreen"`

	// <p>截图提示</p>
	Screenshot *GeneralCardWarnInfo `json:"Screenshot,omitnil,omitempty" name:"Screenshot"`

	// <p>模糊提示</p>
	Blur *GeneralCardWarnInfo `json:"Blur,omitnil,omitempty" name:"Blur"`

	// <p>边框不完整提示</p>
	BorderIncomplete *GeneralCardWarnInfo `json:"BorderIncomplete,omitnil,omitempty" name:"BorderIncomplete"`

	// <p>复印件提示</p>
	Copy *GeneralCardWarnInfo `json:"Copy,omitnil,omitempty" name:"Copy"`

	// <p>反光提示</p>
	Reflection *GeneralCardWarnInfo `json:"Reflection,omitnil,omitempty" name:"Reflection"`

	// <p>遮挡提示</p>
	Cover *GeneralCardWarnInfo `json:"Cover,omitnil,omitempty" name:"Cover"`

	// <p>重叠提示</p>
	Overlap *GeneralCardWarnInfo `json:"Overlap,omitnil,omitempty" name:"Overlap"`

	// <p>电子证照提示（目前仅支持电子身份证、电子营业执照识别）</p>
	Electron *GeneralCardWarnInfo `json:"Electron,omitnil,omitempty" name:"Electron"`

	// <p>文字水印提示</p>
	TextWatermark *GeneralCardWarnInfo `json:"TextWatermark,omitnil,omitempty" name:"TextWatermark"`

	// <p>水印内容，当未检测到文字水印时不返回，返回多组水印时以 | 分隔。</p>
	WatermarkContent *string `json:"WatermarkContent,omitnil,omitempty" name:"WatermarkContent"`

	// <p>VLM 推理结果。仅当请求中传入 ReasoningPrompt 时返回，否则不返回此字段。</p>
	ReasoningResult *ReasoningResult `json:"ReasoningResult,omitnil,omitempty" name:"ReasoningResult"`

	// <p>是否关键字段被篡改（用于排除卡证背景等非字段区域篡改），目前支持的卡证类型：行驶证、驾驶证。<br>枚举值：<br>是<br>否<br>暂不支持</p>
	IsKeyFieldTamper *string `json:"IsKeyFieldTamper,omitnil,omitempty" name:"IsKeyFieldTamper"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyGeneralCardWarnResponse struct {
	*tchttp.BaseResponse
	Response *VerifyGeneralCardWarnResponseParams `json:"Response"`
}

func (r *VerifyGeneralCardWarnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyGeneralCardWarnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyOfdVatInvoiceOCRRequestParams struct {
	// OFD文件的 Url 地址。
	OfdFileUrl *string `json:"OfdFileUrl,omitnil,omitempty" name:"OfdFileUrl"`

	// OFD文件的 Base64 值。OfdFileUrl 和 OfdFileBase64 必传其一，若两者都传，只使用OfdFileUrl。
	OfdFileBase64 *string `json:"OfdFileBase64,omitnil,omitempty" name:"OfdFileBase64"`

	// 需要识别的OFD发票页面的对应页码，默认值为1。 示例值：1
	OfdPageNumber *int64 `json:"OfdPageNumber,omitnil,omitempty" name:"OfdPageNumber"`
}

type VerifyOfdVatInvoiceOCRRequest struct {
	*tchttp.BaseRequest
	
	// OFD文件的 Url 地址。
	OfdFileUrl *string `json:"OfdFileUrl,omitnil,omitempty" name:"OfdFileUrl"`

	// OFD文件的 Base64 值。OfdFileUrl 和 OfdFileBase64 必传其一，若两者都传，只使用OfdFileUrl。
	OfdFileBase64 *string `json:"OfdFileBase64,omitnil,omitempty" name:"OfdFileBase64"`

	// 需要识别的OFD发票页面的对应页码，默认值为1。 示例值：1
	OfdPageNumber *int64 `json:"OfdPageNumber,omitnil,omitempty" name:"OfdPageNumber"`
}

func (r *VerifyOfdVatInvoiceOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyOfdVatInvoiceOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OfdFileUrl")
	delete(f, "OfdFileBase64")
	delete(f, "OfdPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyOfdVatInvoiceOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyOfdVatInvoiceOCRResponseParams struct {
	// 发票类型
	// 026:增值税电子普通发票
	// 028:增值税电子专用发票
	// 010:电子发票（普通发票）
	// 020:电子发票（增值税专用发票）
	// 030:电子发票（铁路电子客票）
	// 040:电子发票（航空运输电子客票行程单）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 发票代码
	InvoiceCode *string `json:"InvoiceCode,omitnil,omitempty" name:"InvoiceCode"`

	// 发票号码
	InvoiceNumber *string `json:"InvoiceNumber,omitnil,omitempty" name:"InvoiceNumber"`

	// 开票日期
	IssueDate *string `json:"IssueDate,omitnil,omitempty" name:"IssueDate"`

	// 验证码
	InvoiceCheckCode *string `json:"InvoiceCheckCode,omitnil,omitempty" name:"InvoiceCheckCode"`

	// 机器编号
	MachineNumber *string `json:"MachineNumber,omitnil,omitempty" name:"MachineNumber"`

	// 密码区
	TaxControlCode *string `json:"TaxControlCode,omitnil,omitempty" name:"TaxControlCode"`

	// 购买方
	Buyer *VatInvoiceUserInfo `json:"Buyer,omitnil,omitempty" name:"Buyer"`

	// 销售方
	Seller *VatInvoiceUserInfo `json:"Seller,omitnil,omitempty" name:"Seller"`

	// 价税合计
	TaxInclusiveTotalAmount *string `json:"TaxInclusiveTotalAmount,omitnil,omitempty" name:"TaxInclusiveTotalAmount"`

	// 开票人
	InvoiceClerk *string `json:"InvoiceClerk,omitnil,omitempty" name:"InvoiceClerk"`

	// 收款人
	Payee *string `json:"Payee,omitnil,omitempty" name:"Payee"`

	// 复核人
	Checker *string `json:"Checker,omitnil,omitempty" name:"Checker"`

	// 税额
	TaxTotalAmount *string `json:"TaxTotalAmount,omitnil,omitempty" name:"TaxTotalAmount"`

	// 不含税金额
	TaxExclusiveTotalAmount *string `json:"TaxExclusiveTotalAmount,omitnil,omitempty" name:"TaxExclusiveTotalAmount"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 货物或服务清单
	GoodsInfos []*VatInvoiceGoodsInfo `json:"GoodsInfos,omitnil,omitempty" name:"GoodsInfos"`

	// 航空运输电子客票行程单信息
	AirTicketInfo *AirTicketInfo `json:"AirTicketInfo,omitnil,omitempty" name:"AirTicketInfo"`

	// 铁路电子客票
	RailwayTicketInfo *RailwayTicketInfo `json:"RailwayTicketInfo,omitnil,omitempty" name:"RailwayTicketInfo"`

	// 发票标题
	InvoiceTitle *string `json:"InvoiceTitle,omitnil,omitempty" name:"InvoiceTitle"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyOfdVatInvoiceOCRResponse struct {
	*tchttp.BaseResponse
	Response *VerifyOfdVatInvoiceOCRResponseParams `json:"Response"`
}

func (r *VerifyOfdVatInvoiceOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyOfdVatInvoiceOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyScenePhotoRequestParams struct {
	// <p>场景类型参数，如果场景无法细分请选用该大类的第一个子类，目前支持以下类型：<br><strong>经营场所照</strong><br>0101 门头照<br>0102 店内照<br>0103 流动经营照    </p><p><strong>车牌业务照</strong><br>0201 车牌</p>
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// <p>鉴伪模式，目前支持以下模式，对应支持不同的入参、出参，默认值为Image。<br>Image：图像鉴伪模式，根据图像分析输出告警提示，支持自定义推理，支持区域篡改提示、AIGC合成提示、屏幕翻拍提示、截图提示、文字水印提示、水印内容、模板图片提示、VLM 推理结果。<strong>每次调用按1次调用计费</strong>。<br>Video：视频鉴伪模式，根据视频分析输出告警提示，不支持自定义推理，支持屏幕翻拍提示。<strong>每次调用按1次调用计费</strong>。<br>Hybrid：混合鉴伪模式，综合图像、视频分析输出告警提示，支持自定义推理，支持区域篡改提示、AIGC合成提示、屏幕翻拍提示、截图提示、文字水印提示、水印内容、模板图片提示、VLM 推理结果。<strong>每次调用按2次调用计费</strong>。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>视频的 Url 地址。格式支持：mp4、avi、mov、mkv、webm，要求视频不超过 100M。建议视频时长不小于1s。</p>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>推理 Prompt 模板，默认使用 VLM 对图片进行理解推理，同时支持使用 ${变量名} 进行推理。传入该参数即开启推理流程。</p><p>入参限制：长度限制：1–3000 字符</p>
	ReasoningPrompt *string `json:"ReasoningPrompt,omitnil,omitempty" name:"ReasoningPrompt"`

	// <p>推理输出配置。当 ReasoningPrompt 传入时建议同步传入，未传入时使用默认配置（OutputMode=enum, EnumValues=[&quot;true&quot;,&quot;false&quot;], EnableImageInput=true）。</p>
	ReasoningConfig *ReasoningConfig `json:"ReasoningConfig,omitnil,omitempty" name:"ReasoningConfig"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。<br>PhoneCam：手机相机水印<br>WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

type VerifyScenePhotoRequest struct {
	*tchttp.BaseRequest
	
	// <p>场景类型参数，如果场景无法细分请选用该大类的第一个子类，目前支持以下类型：<br><strong>经营场所照</strong><br>0101 门头照<br>0102 店内照<br>0103 流动经营照    </p><p><strong>车牌业务照</strong><br>0201 车牌</p>
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// <p>鉴伪模式，目前支持以下模式，对应支持不同的入参、出参，默认值为Image。<br>Image：图像鉴伪模式，根据图像分析输出告警提示，支持自定义推理，支持区域篡改提示、AIGC合成提示、屏幕翻拍提示、截图提示、文字水印提示、水印内容、模板图片提示、VLM 推理结果。<strong>每次调用按1次调用计费</strong>。<br>Video：视频鉴伪模式，根据视频分析输出告警提示，不支持自定义推理，支持屏幕翻拍提示。<strong>每次调用按1次调用计费</strong>。<br>Hybrid：混合鉴伪模式，综合图像、视频分析输出告警提示，支持自定义推理，支持区域篡改提示、AIGC合成提示、屏幕翻拍提示、截图提示、文字水印提示、水印内容、模板图片提示、VLM 推理结果。<strong>每次调用按2次调用计费</strong>。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>视频的 Url 地址。格式支持：mp4、avi、mov、mkv、webm，要求视频不超过 100M。建议视频时长不小于1s。</p>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>图片的 Url 地址。要求图片经Base64编码后不超过 10M。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片的 Base64 值。要求图片经Base64编码后不超过 10M。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>推理 Prompt 模板，默认使用 VLM 对图片进行理解推理，同时支持使用 ${变量名} 进行推理。传入该参数即开启推理流程。</p><p>入参限制：长度限制：1–3000 字符</p>
	ReasoningPrompt *string `json:"ReasoningPrompt,omitnil,omitempty" name:"ReasoningPrompt"`

	// <p>推理输出配置。当 ReasoningPrompt 传入时建议同步传入，未传入时使用默认配置（OutputMode=enum, EnumValues=[&quot;true&quot;,&quot;false&quot;], EnableImageInput=true）。</p>
	ReasoningConfig *ReasoningConfig `json:"ReasoningConfig,omitnil,omitempty" name:"ReasoningConfig"`

	// <p>水印提示排除类型，选择出参“水印提示”排除掉的水印类型，不传的话即代表任意水印都会提示。<br>PhoneCam：手机相机水印<br>WatermarkCam：水印相机水印</p>
	IgnoreWatermarkCategories []*string `json:"IgnoreWatermarkCategories,omitnil,omitempty" name:"IgnoreWatermarkCategories"`
}

func (r *VerifyScenePhotoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyScenePhotoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Scene")
	delete(f, "Mode")
	delete(f, "VideoUrl")
	delete(f, "ImageUrl")
	delete(f, "ImageBase64")
	delete(f, "ReasoningPrompt")
	delete(f, "ReasoningConfig")
	delete(f, "IgnoreWatermarkCategories")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyScenePhotoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyScenePhotoResponseParams struct {
	// <p>区域篡改提示</p>
	Tamper *SceneWarnInfo `json:"Tamper,omitnil,omitempty" name:"Tamper"`

	// <p>AIGC合成提示</p>
	Synthesis *SceneWarnInfo `json:"Synthesis,omitnil,omitempty" name:"Synthesis"`

	// <p>屏幕翻拍提示</p>
	RemakeScreen *SceneWarnInfo `json:"RemakeScreen,omitnil,omitempty" name:"RemakeScreen"`

	// <p>截图提示</p>
	Screenshot *SceneWarnInfo `json:"Screenshot,omitnil,omitempty" name:"Screenshot"`

	// <p>文字水印提示</p>
	TextWatermark *SceneWarnInfo `json:"TextWatermark,omitnil,omitempty" name:"TextWatermark"`

	// <p>水印内容，当未检测到文字水印时不返回，返回多组水印时以 | 分隔。</p>
	WatermarkContent *string `json:"WatermarkContent,omitnil,omitempty" name:"WatermarkContent"`

	// <p>模板图片提示</p>
	Template *SceneWarnInfo `json:"Template,omitnil,omitempty" name:"Template"`

	// <p>VLM 推理结果。仅当请求中传入 ReasoningPrompt 时返回，否则不返回此字段。</p>
	ReasoningResult *ReasoningResult `json:"ReasoningResult,omitnil,omitempty" name:"ReasoningResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyScenePhotoResponse struct {
	*tchttp.BaseResponse
	Response *VerifyScenePhotoResponseParams `json:"Response"`
}

func (r *VerifyScenePhotoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyScenePhotoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VinOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

type VinOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`
}

func (r *VinOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VinOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VinOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VinOCRResponseParams struct {
	// 检测到的车辆 VIN 码。
	Vin *string `json:"Vin,omitnil,omitempty" name:"Vin"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VinOCRResponse struct {
	*tchttp.BaseResponse
	Response *VinOCRResponseParams `json:"Response"`
}

func (r *VinOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VinOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type WaybillOCRRequestParams struct {
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 预检测开关，当待识别运单占整个输入图像的比例较小时，建议打开预检测开关。默认值为false。
	EnablePreDetect *bool `json:"EnablePreDetect,omitnil,omitempty" name:"EnablePreDetect"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

type WaybillOCRRequest struct {
	*tchttp.BaseRequest
	
	// 图片的 Base64 值。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经Base64编码后不超过 10M。图片下载时间不超过 3 秒。图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageUrl。
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// 图片的 Url 地址。支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。非腾讯云存储的 Url 速度和稳定性可能受一定影响。
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// 预检测开关，当待识别运单占整个输入图像的比例较小时，建议打开预检测开关。默认值为false。
	EnablePreDetect *bool `json:"EnablePreDetect,omitnil,omitempty" name:"EnablePreDetect"`

	// 是否开启PDF识别，默认值为true，开启后可同时支持图片和PDF的识别。
	IsPdf *bool `json:"IsPdf,omitnil,omitempty" name:"IsPdf"`

	// 需要识别的PDF页面的对应页码，仅支持PDF单页识别，当上传文件为PDF且IsPdf参数值为true时有效，默认值为1。
	PdfPageNumber *int64 `json:"PdfPageNumber,omitnil,omitempty" name:"PdfPageNumber"`
}

func (r *WaybillOCRRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *WaybillOCRRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "EnablePreDetect")
	delete(f, "IsPdf")
	delete(f, "PdfPageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "WaybillOCRRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type WaybillOCRResponseParams struct {
	// 检测到的文本信息，具体内容请点击左侧链接。
	TextDetections *TextWaybill `json:"TextDetections,omitnil,omitempty" name:"TextDetections"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type WaybillOCRResponse struct {
	*tchttp.BaseResponse
	Response *WaybillOCRResponseParams `json:"Response"`
}

func (r *WaybillOCRResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *WaybillOCRResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type WaybillObj struct {
	// 识别出的文本行内容
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`
}

type WordCoordPoint struct {
	// 英文OCR识别出的每个单词在原图中的四点坐标。
	WordCoordinate []*Coord `json:"WordCoordinate,omitnil,omitempty" name:"WordCoordinate"`
}

type WordItem struct {
	// 文本块内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 四点坐标
	Coord *Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`

	// 描述性信息
	AdvancedInfo *string `json:"AdvancedInfo,omitnil,omitempty" name:"AdvancedInfo"`

	// 单词的四点坐标
	WordCoord []*WordPolygon `json:"WordCoord,omitnil,omitempty" name:"WordCoord"`
}

type WordPolygon struct {
	// 文本块内容
	DetectedText *string `json:"DetectedText,omitnil,omitempty" name:"DetectedText"`

	// 四点坐标
	Coord *Polygon `json:"Coord,omitnil,omitempty" name:"Coord"`
}

type Words struct {
	// 置信度 0 ~100
	Confidence *int64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// 候选字Character
	Character *string `json:"Character,omitnil,omitempty" name:"Character"`
}