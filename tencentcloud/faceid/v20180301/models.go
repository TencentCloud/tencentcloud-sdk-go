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

package v20180301

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AttackRegion struct {
	// <p>攻击区域的四点坐标，固定为轴对齐矩形，按 左上 → 右上 → 右下 → 左下 顺时针顺序排列。单位为像素，坐标原点为图像左上角。数组长度固定为 4。</p>
	Polygon []*Point `json:"Polygon,omitnil,omitempty" name:"Polygon"`

	// <p>攻击描述，对该区域命中的可疑特征进行详细说明。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type AttackRiskDetail struct {
	// <p>疑似的攻击痕迹类型，具体类型如下：<br>SuspectedSpoofingAttack：翻拍攻击<br>SuspectedSynthesisImage：疑似合成图片<br>SuspectedSynthesisVideo：疑似合成视频<br>SuspectedAnomalyAttack：人脸特征疑似非真人<br>SuspectedAdversarialAttack：疑似对抗样本攻击<br>SuspectedBlackIndustry：疑似黑产批量模板攻击<br>SuspectedWatermark：疑似存在水印</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

// Predefined struct for user
type BankCard2EVerificationRequestParams struct {
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type BankCard2EVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *BankCard2EVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCard2EVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "BankCard")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BankCard2EVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCard2EVerificationResponseParams struct {
	// 认证结果码。
	// - 计费结果码：
	//   '0': '认证通过'。
	//   '-1': '认证未通过'。
	//  '-4': '持卡人信息有误'。
	//   '-5': '未开通无卡支付'。
	//   '-6': '此卡被没收'。
	//   '-7': '无效卡号'。
	//   '-8': '此卡无对应发卡行'。
	//   '-9': '该卡未初始化或睡眠卡'。
	//   '-10': '作弊卡、吞卡'。
	//   '-11': '此卡已挂失'。
	//   '-12': '该卡已过期'。
	//   '-13': '受限制的卡'。
	//   '-14': '密码错误次数超限'。
	//   '-15': '发卡行不支持此交易'。
	//   '-18': '卡状态异常或卡号错误'。
	// 
	// - 不计费结果码：
	//   '-2': '姓名校验不通过'。
	//   '-3': '银行卡号格式有误'。
	//   '-16': '验证中心服务繁忙'。
	//   '-17': '验证次数超限，请次日重试'。
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BankCard2EVerificationResponse struct {
	*tchttp.BaseResponse
	Response *BankCard2EVerificationResponseParams `json:"Response"`
}

func (r *BankCard2EVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCard2EVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCard4EVerificationRequestParams struct {
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 手机号码。
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 开户证件号。
	// - 与CertType参数的证件类型一致，如：身份证，则传入身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 证件类型。
	// - 请确认该证件为开户时使用的证件类型，未用于开户的证件信息不支持验证。
	// - 目前默认为0：身份证，其他证件类型暂不支持。
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号、手机号、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type BankCard4EVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 手机号码。
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 开户证件号。
	// - 与CertType参数的证件类型一致，如：身份证，则传入身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 证件类型。
	// - 请确认该证件为开户时使用的证件类型，未用于开户的证件信息不支持验证。
	// - 目前默认为0：身份证，其他证件类型暂不支持。
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号、手机号、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *BankCard4EVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCard4EVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "BankCard")
	delete(f, "Phone")
	delete(f, "IdCard")
	delete(f, "CertType")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BankCard4EVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCard4EVerificationResponseParams struct {
	// 认证结果码。
	// - 收费结果码：
	// '0': '认证通过'。
	// '-1': '认证未通过'。
	// '-6': '持卡人信息有误'。
	// '-7': '未开通无卡支付'。
	// '-8': '此卡被没收'。
	// '-9': '无效卡号'。
	// '-10': '此卡无对应发卡行'。
	// '-11': '该卡未初始化或睡眠卡'。
	// '-12': '作弊卡、吞卡'。
	// '-13': '此卡已挂失'。
	// '-14': '该卡已过期'。
	// '-15': '受限制的卡'。
	// '-16': '密码错误次数超限'。
	// '-17': '发卡行不支持此交易'。
	// '-21': '卡状态异常或卡号错误'。
	// 
	// - 不收费结果码：
	// '-2': '姓名校验不通过'。
	// '-3': '身份证号码有误'。
	// '-4': '银行卡号格式有误'。
	// '-5': '手机号码不合法'。
	// '-18': '验证中心服务繁忙'。
	// '-19': '验证次数超限，请次日重试'。
	// '-20': '该证件号暂不支持核验，当前仅支持二代身份证'。
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BankCard4EVerificationResponse struct {
	*tchttp.BaseResponse
	Response *BankCard4EVerificationResponseParams `json:"Response"`
}

func (r *BankCard4EVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCard4EVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCardVerificationRequestParams struct {
	// 开户证件号。
	// - 与CertType参数的证件类型一致，如：身份证，则传入身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 证件类型。
	// - 请确认该证件为开户时使用的证件类型，未用于开户的证件信息不支持验证。
	// - 目前默认：0 身份证，其他证件类型暂不支持。
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type BankCardVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 开户证件号。
	// - 与CertType参数的证件类型一致，如：身份证，则传入身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 银行卡。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 证件类型。
	// - 请确认该证件为开户时使用的证件类型，未用于开户的证件信息不支持验证。
	// - 目前默认：0 身份证，其他证件类型暂不支持。
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号、银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *BankCardVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCardVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "BankCard")
	delete(f, "CertType")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BankCardVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BankCardVerificationResponseParams struct {
	// 认证结果码。
	// - 收费结果码：
	// '0': '认证通过'。
	// '-1': '认证未通过'。
	// '-5': '持卡人信息有误'。
	// '-6': '未开通无卡支付'。
	// '-7': '此卡被没收'。
	// '-8': '无效卡号'。
	// '-9': '此卡无对应发卡行'。
	// '-10': '该卡未初始化或睡眠卡'。
	// '-11': '作弊卡、吞卡'。
	// '-12': '此卡已挂失'。
	// '-13': '该卡已过期'。
	// '-14': '受限制的卡'。
	// '-15': '密码错误次数超限'。
	// '-16': '发卡行不支持此交易'。
	// '-20': '卡状态异常或卡号错误'。
	// 
	// - 不收费结果码：
	// '-2': '姓名校验不通过'。
	// '-3': '身份证号码有误'。
	// '-4': '银行卡号格式有误'。
	// '-17': '验证中心服务繁忙'。
	// '-18': '验证次数超限，请次日重试'。
	// '-19': '该证件号暂不支持核验，当前仅支持二代身份证'。	
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BankCardVerificationResponse struct {
	*tchttp.BaseResponse
	Response *BankCardVerificationResponseParams `json:"Response"`
}

func (r *BankCardVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BankCardVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BlackListItem struct {
	// <p>黑名单条目 ID，客户创建条目时自定义，用于回溯是哪一条命中</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>条目类型。当前仅有 face（人脸）</p>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>人脸相似度，字符串形式表示，保留 4 位小数，取值 0.0000–1.0000</p>
	FaceScore *string `json:"FaceScore,omitnil,omitempty" name:"FaceScore"`

	// <p>背景相似度</p>
	BackgroundScore *string `json:"BackgroundScore,omitnil,omitempty" name:"BackgroundScore"`
}

type ChargeDetail struct {
	// 一比一时间时间戳，13位。
	ReqTime *string `json:"ReqTime,omitnil,omitempty" name:"ReqTime"`

	// 一比一请求的唯一标记。
	Seq *string `json:"Seq,omitnil,omitempty" name:"Seq"`

	// 一比一时使用的、脱敏后的身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 已废弃。请使用“IdCard”字段
	//
	// Deprecated: Idcard is deprecated.
	Idcard *string `json:"Idcard,omitnil,omitempty" name:"Idcard"`

	// 一比一时使用的、脱敏后的姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 一比一的相似度。0-100，保留2位小数。
	Sim *string `json:"Sim,omitnil,omitempty" name:"Sim"`

	// 本次详情是否收费。
	IsNeedCharge *bool `json:"IsNeedCharge,omitnil,omitempty" name:"IsNeedCharge"`

	// 收费类型，比对、核身、混合部署。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 本次活体一比一最终结果。
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// 本次活体一比一最终结果描述。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

// Predefined struct for user
type CheckBankCardInformationRequestParams struct {
	// 银行卡号。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 敏感数据加密信息。
	// - 对传入信息（银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type CheckBankCardInformationRequest struct {
	*tchttp.BaseRequest
	
	// 银行卡号。
	BankCard *string `json:"BankCard,omitnil,omitempty" name:"BankCard"`

	// 敏感数据加密信息。
	// - 对传入信息（银行卡号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *CheckBankCardInformationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckBankCardInformationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BankCard")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckBankCardInformationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckBankCardInformationResponseParams struct {
	// 认证结果码，收费情况如下。
	// - 收费结果码：
	// 0: 查询成功
	// -1: 未查到信息
	// -5: 卡号无效
	// 
	// - 不收费结果码：
	// -2：验证中心服务繁忙
	// -3：银行卡不存在
	// -4：认证次数超过当日限制，请次日重试
	// -6:   暂不支持该银行卡种
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 开户行。
	AccountBank *string `json:"AccountBank,omitnil,omitempty" name:"AccountBank"`

	// 卡性质。
	// - 取值范围：
	// 1：借记卡。
	// 2：贷记卡。
	// 3：预付费卡。
	// 4：准贷记卡
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckBankCardInformationResponse struct {
	*tchttp.BaseResponse
	Response *CheckBankCardInformationResponseParams `json:"Response"`
}

func (r *CheckBankCardInformationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckBankCardInformationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckEidTokenStatusRequestParams struct {
	// E证通流程的唯一标识，调用[GetEidToken](https://cloud.tencent.com/document/product/1007/54089)接口时生成。
	EidToken *string `json:"EidToken,omitnil,omitempty" name:"EidToken"`
}

type CheckEidTokenStatusRequest struct {
	*tchttp.BaseRequest
	
	// E证通流程的唯一标识，调用[GetEidToken](https://cloud.tencent.com/document/product/1007/54089)接口时生成。
	EidToken *string `json:"EidToken,omitnil,omitempty" name:"EidToken"`
}

func (r *CheckEidTokenStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckEidTokenStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EidToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckEidTokenStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckEidTokenStatusResponseParams struct {
	// 状态。
	// - init：EidToken未验证。
	// - doing: EidToken验证中。
	// - finished: EidToken验证完成。
	// - timeout: EidToken已超时。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckEidTokenStatusResponse struct {
	*tchttp.BaseResponse
	Response *CheckEidTokenStatusResponseParams `json:"Response"`
}

func (r *CheckEidTokenStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckEidTokenStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckIdCardInformationRequestParams struct {
	// <p>身份证人像面的 Base64 值。</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经Base64编码后不超过 7M。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>ImageBase64、ImageUrl二者必须提供其中之一。若都提供了，则按照ImageUrl&gt;ImageBase64的优先级使用参数。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>身份证人像面的 Url 地址</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。</li><li>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>配置。</p><ul><li><p>以下可选字段均为bool 类型，默认false。<br>CopyWarn，复印件告警。<br>BorderCheckWarn，边框和框内遮挡告警。<br>ReshootWarn，翻拍告警。<br>DetectPsWarn，PS检测告警（疑似存在PS痕迹）。<br>TempIdWarn，临时身份证告警。<br>Quality，图片质量告警（评价图片模糊程度）。</p></li><li><p>SDK 设置方式参考：<br>Config = Json.stringify({&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true})。</p></li><li><p>API 3.0 Explorer 设置方式参考：<br>Config = {&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true}。</p></li></ul>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否需要对返回中的敏感信息进行加密。</p><ul><li>默认false。</li><li>敏感信息包括：Response.IdNum、Response.Name。</li></ul>
	IsEncrypt *bool `json:"IsEncrypt,omitnil,omitempty" name:"IsEncrypt"`

	// <p>是否需要对响应体加密。</p>
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// <p>是否需要对返回中的敏感信息进行加密,需指定加密算法Algorithm、CBC加密的初始向量、加密后的对称密钥。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type CheckIdCardInformationRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证人像面的 Base64 值。</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经Base64编码后不超过 7M。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>ImageBase64、ImageUrl二者必须提供其中之一。若都提供了，则按照ImageUrl&gt;ImageBase64的优先级使用参数。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>身份证人像面的 Url 地址</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经 Base64 编码后不超过 10M。图片下载时间不超过 3 秒。</li><li>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>配置。</p><ul><li><p>以下可选字段均为bool 类型，默认false。<br>CopyWarn，复印件告警。<br>BorderCheckWarn，边框和框内遮挡告警。<br>ReshootWarn，翻拍告警。<br>DetectPsWarn，PS检测告警（疑似存在PS痕迹）。<br>TempIdWarn，临时身份证告警。<br>Quality，图片质量告警（评价图片模糊程度）。</p></li><li><p>SDK 设置方式参考：<br>Config = Json.stringify({&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true})。</p></li><li><p>API 3.0 Explorer 设置方式参考：<br>Config = {&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true}。</p></li></ul>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否需要对返回中的敏感信息进行加密。</p><ul><li>默认false。</li><li>敏感信息包括：Response.IdNum、Response.Name。</li></ul>
	IsEncrypt *bool `json:"IsEncrypt,omitnil,omitempty" name:"IsEncrypt"`

	// <p>是否需要对响应体加密。</p>
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// <p>是否需要对返回中的敏感信息进行加密,需指定加密算法Algorithm、CBC加密的初始向量、加密后的对称密钥。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *CheckIdCardInformationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckIdCardInformationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Config")
	delete(f, "IsEncrypt")
	delete(f, "IsEncryptResponse")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckIdCardInformationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckIdCardInformationResponseParams struct {
	// <p>相似度。- 取值范围 [0.00, 100.00]。- 推荐相似度大于等于70时可判断为同一人（采用固定阈值70，误通过率为万分之一，不支持调整阈值）。</p>
	Sim *float64 `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>业务错误码。- 成功情况返回Success。- 错误情况请参考下方错误码 列表中FailedOperation部分</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>性别。</p>
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>民族。</p>
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// <p>出生日期。</p>
	Birth *string `json:"Birth,omitnil,omitempty" name:"Birth"`

	// <p>地址。</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>身份证号。</p>
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>身份证头像照片的base64编码，如果抠图失败会拿整张身份证做比对并返回空。</p>
	Portrait *string `json:"Portrait,omitnil,omitempty" name:"Portrait"`

	// <p>告警信息。</p><ul><li><p>当在Config中配置了告警信息会停止人像比对，Result返回错误（FailedOperation.OcrWarningOccurred）并有此告警信息。</p></li><li><p>Code 告警码列表和释义：<br>&#39;-9101&#39;：身份证边框不完整告警。<br>&#39;-9102&#39;：身份证复印件告警。<br>&#39;-9103&#39;：身份证翻拍告警。<br>&#39;-9105&#39;：身份证框内遮挡告警。<br>&#39;-9104&#39;：临时身份证告警。<br>&#39;-9106&#39;：身份证 PS 告警（疑似存在PS痕迹）。<br>&#39;-8001&#39;：图片模糊告警。</p></li><li><p>多个会用“|” 隔开，如 &quot;-9101|-9106|-9104&quot;。</p></li></ul>
	Warnings *string `json:"Warnings,omitnil,omitempty" name:"Warnings"`

	// <p>图片质量分数。</p><ul><li>当请求Config中配置图片模糊告警该参数才有意义。</li><li>取值范围（0～100），目前默认阈值是50分，低于50分会触发模糊告警。</li></ul>
	Quality *float64 `json:"Quality,omitnil,omitempty" name:"Quality"`

	// <p>敏感数据加密信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>加密后的数据。</p>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckIdCardInformationResponse struct {
	*tchttp.BaseResponse
	Response *CheckIdCardInformationResponseParams `json:"Response"`
}

func (r *CheckIdCardInformationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckIdCardInformationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckIdNameDateRequestParams struct {
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 身份证有效期开始时间。
	// - 格式：YYYYMMDD，如：20210701。
	ValidityBegin *string `json:"ValidityBegin,omitnil,omitempty" name:"ValidityBegin"`

	// 身份证有效期到期时间。
	// 格式：YYYYMMDD，长期用“00000000”代替，如：20210701。
	ValidityEnd *string `json:"ValidityEnd,omitnil,omitempty" name:"ValidityEnd"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type CheckIdNameDateRequest struct {
	*tchttp.BaseRequest
	
	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 身份证有效期开始时间。
	// - 格式：YYYYMMDD，如：20210701。
	ValidityBegin *string `json:"ValidityBegin,omitnil,omitempty" name:"ValidityBegin"`

	// 身份证有效期到期时间。
	// 格式：YYYYMMDD，长期用“00000000”代替，如：20210701。
	ValidityEnd *string `json:"ValidityEnd,omitnil,omitempty" name:"ValidityEnd"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *CheckIdNameDateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckIdNameDateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "IdCard")
	delete(f, "ValidityBegin")
	delete(f, "ValidityEnd")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckIdNameDateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckIdNameDateResponseParams struct {
	// 认证结果码，收费情况如下。
	// 
	// - 收费结果码：
	// 0: 一致。
	// -1: 不一致。
	// 
	// - 不收费结果码：
	// -2: 非法身份证号（长度、校验位等不正确）。
	// -3: 非法姓名（长度、格式等不正确）。
	// -4: 非法有效期（长度、格式等不正确）。
	// -5: 身份信息无效。
	// -6: 证件库服务异常。
	// -7: 证件库中无此身份证记录。
	// -8: 认证次数超过当日限制，请次日重试。
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckIdNameDateResponse struct {
	*tchttp.BaseResponse
	Response *CheckIdNameDateResponseParams `json:"Response"`
}

func (r *CheckIdNameDateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckIdNameDateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckPhoneAndNameRequestParams struct {
	// <p>⼿机号。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type CheckPhoneAndNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>⼿机号。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *CheckPhoneAndNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckPhoneAndNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mobile")
	delete(f, "Name")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckPhoneAndNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckPhoneAndNameResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li><p>收费结果码：<br>0: 验证结果一致。<br>1: 验证结果不一致。</p></li><li><p>不收费结果码：<br>-1:查无记录。<br>-2:引擎未知错误。<br>-3:引擎服务异常。<br>-4:姓名校验不通过。<br>-5:手机号码不合法。<br>-6: 认证次数超过当日限制，请次日重试。<br>-13：该号段不支持验证</p></li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckPhoneAndNameResponse struct {
	*tchttp.BaseResponse
	Response *CheckPhoneAndNameResponseParams `json:"Response"`
}

func (r *CheckPhoneAndNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckPhoneAndNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetectAIFakeFacesRequestParams struct {
	// <p>传入需要检测的人脸图片或人脸视频（当前仅支持单人脸检测），使用base64编码的形式，如您的场景视频和图片都有，我们更建议您使用视频进行检测，为了提供更好的检测效果，请您注意以下输入数据的限制与建议：</p><ul><li><p>图片的Base64值：<br>建议整体图像480x640的分辨率，脸部大小在 100X100 以上，由手机前置摄像头拍摄。<br>Base64编码后的图片数据大小建议不超过3M、最大不可超过10M，仅支持jpg、png格式。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p></li><li><p>视频的Base64值：<br>Base64编码后的大小建议在8M以内、最大不可超过10M，支持mp4、avi、flv、mov格式，由手机前置摄像头拍摄。<br>视频建议时长为2～5s，最大不可超过20s。<br>视频分辨率建议为480x640（最大支持720p），帧率在25fps~30fps之间。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p></li></ul><p>若您未使用Encryption进行加密传输，则本字段为必填参数。</p>
	FaceInput *string `json:"FaceInput,omitnil,omitempty" name:"FaceInput"`

	// <p>传入的类型。</p><ul><li>取值范围：<br>1：传入的是图片类型。<br>2：传入的是视频类型。<br>其他：返回错误码InvalidParameter。</li></ul><p>若您未使用Encryption进行加密传输，则本字段为必填参数。</p>
	FaceInputType *int64 `json:"FaceInputType,omitnil,omitempty" name:"FaceInputType"`

	// <p>是否需要对请求信息进行全包体加密。</p><ul><li>支持的加密算法:AES-256-CBC、SM4-GCM。</li><li>有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>加密后的密文。</p><ul><li>加密前的数据格式如下:{&quot;FaceInput&quot;:&quot;AAAAA&quot;,&quot;FaceInputType&quot;:1}。</li></ul>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>一次性携带本次请求的风控上下文，即“是谁、在哪、从哪个 IP 发起”</p>
	ExtraRiskInfo *ExtraRiskInfo `json:"ExtraRiskInfo,omitnil,omitempty" name:"ExtraRiskInfo"`
}

type DetectAIFakeFacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>传入需要检测的人脸图片或人脸视频（当前仅支持单人脸检测），使用base64编码的形式，如您的场景视频和图片都有，我们更建议您使用视频进行检测，为了提供更好的检测效果，请您注意以下输入数据的限制与建议：</p><ul><li><p>图片的Base64值：<br>建议整体图像480x640的分辨率，脸部大小在 100X100 以上，由手机前置摄像头拍摄。<br>Base64编码后的图片数据大小建议不超过3M、最大不可超过10M，仅支持jpg、png格式。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p></li><li><p>视频的Base64值：<br>Base64编码后的大小建议在8M以内、最大不可超过10M，支持mp4、avi、flv、mov格式，由手机前置摄像头拍摄。<br>视频建议时长为2～5s，最大不可超过20s。<br>视频分辨率建议为480x640（最大支持720p），帧率在25fps~30fps之间。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p></li></ul><p>若您未使用Encryption进行加密传输，则本字段为必填参数。</p>
	FaceInput *string `json:"FaceInput,omitnil,omitempty" name:"FaceInput"`

	// <p>传入的类型。</p><ul><li>取值范围：<br>1：传入的是图片类型。<br>2：传入的是视频类型。<br>其他：返回错误码InvalidParameter。</li></ul><p>若您未使用Encryption进行加密传输，则本字段为必填参数。</p>
	FaceInputType *int64 `json:"FaceInputType,omitnil,omitempty" name:"FaceInputType"`

	// <p>是否需要对请求信息进行全包体加密。</p><ul><li>支持的加密算法:AES-256-CBC、SM4-GCM。</li><li>有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>加密后的密文。</p><ul><li>加密前的数据格式如下:{&quot;FaceInput&quot;:&quot;AAAAA&quot;,&quot;FaceInputType&quot;:1}。</li></ul>
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>一次性携带本次请求的风控上下文，即“是谁、在哪、从哪个 IP 发起”</p>
	ExtraRiskInfo *ExtraRiskInfo `json:"ExtraRiskInfo,omitnil,omitempty" name:"ExtraRiskInfo"`
}

func (r *DetectAIFakeFacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetectAIFakeFacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FaceInput")
	delete(f, "FaceInputType")
	delete(f, "Encryption")
	delete(f, "EncryptedBody")
	delete(f, "ExtraRiskInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DetectAIFakeFacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetectAIFakeFacesResponseParams struct {
	// <p>对于输入图片/视频的检测结果，检测是否存在人脸攻击。</p><ul><li>Low：低攻击风险。</li><li>Mid：中度疑似攻击。</li><li>High：高度疑似攻击。</li></ul><p>建议返回值为High时判断为拦截，Mid和Low判断为通过，以更好平衡安全性和通过率。</p>
	AttackRiskLevel *string `json:"AttackRiskLevel,omitnil,omitempty" name:"AttackRiskLevel"`

	// <p>检测到的疑似攻击痕迹列表，仅当AttackRiskLevel为High或Mid时返回。</p><ul><li>说明：未检测到攻击痕迹时，返回空数组。</li><li>此出参仅作为结果判断的参考，实际应用仍建议使用AttackRiskLevel的结果。</li></ul>
	AttackRiskDetailList []*AttackRiskDetail `json:"AttackRiskDetailList,omitnil,omitempty" name:"AttackRiskDetailList"`

	// <p>返回额外信息（包括命中模板的详细信息）。</p>
	ExtraInfo *ExtraInfo `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>附加风险结论的独立容器，回答“本次附加风险检查是否可信、有没有发现问题”。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraRiskResult *ExtraRiskResult `json:"ExtraRiskResult,omitnil,omitempty" name:"ExtraRiskResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DetectAIFakeFacesResponse struct {
	*tchttp.BaseResponse
	Response *DetectAIFakeFacesResponseParams `json:"Response"`
}

func (r *DetectAIFakeFacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetectAIFakeFacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetectAuthRequestParams struct {
	// <p>业务流程ID。</p><ul><li>用于细分客户使用场景, 可为业务配置不同的业务流程。</li><li>申请开通服务后，登录腾讯云<a href="https://console.cloud.tencent.com/faceid">慧眼人脸核身控制</a>进行创建，审核通过后即可调用。</li><li>如有疑问，请添加<a href="https://cloud.tencent.com/document/product/1007/56130">腾讯云人脸核身小助手</a>进行咨询。</li></ul>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>本接口不需要传递此参数。</p>
	TerminalType *string `json:"TerminalType,omitnil,omitempty" name:"TerminalType"`

	// <p>验证人的身份证号码。</p><ul><li>调用 detectAuth 时，该字段是否必传，以在<a href="https://console.cloud.tencent.com/faceid/access">控制台</a>申请 ruleId 时的配置提示为准，具体必填字段请参阅控制台界面。</li><li>若身份证号包含字母，该字母必须为大写 X，小写 x 将无法通过校验。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>验证人的姓名。</p><ul><li>调用 detectAuth 时，该字段是否必传，以在<a href="https://console.cloud.tencent.com/faceid/access">控制台</a>申请 ruleId 时的配置提示为准，具体必填字段请参阅控制台界面。</li><li>最长长度32位。中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>认证结束后重定向的回调链接地址，仅微信H5场景使用。</p><ul><li>最长长度1024位。</li><li>默认值：[腾讯云人脸核身产品介绍页](URL Here)https://cloud.tencent.com/product/faceid?Is=sdk-topnav</li></ul>
	RedirectUrl *string `json:"RedirectUrl,omitnil,omitempty" name:"RedirectUrl"`

	// <p>透传字段，在获取验证结果时返回。</p><ul><li>最长长度1024位。</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>用于人脸比对的图像数据，使用base64编码。</p><ul><li>Base64编码后的图片数据大小不超过3M。</li><li>仅支持jpg、png格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>敏感数据加密信息。对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>意愿核身（朗读模式）使用的文案。</p><ul><li>若未使用意愿核身（朗读模式），则该字段无需传入。</li><li>最长可接受120的字符串长度。</li></ul>
	IntentionVerifyText *string `json:"IntentionVerifyText,omitnil,omitempty" name:"IntentionVerifyText"`

	// <p>意愿核身（语音播报+语音回答模式）使用的文案。</p><ul><li>包括：系统语音播报的文本、需要核验的标准文本。</li><li>问答模式支持1-10轮（不超过10轮）的意愿确认。</li></ul>
	IntentionQuestions []*IntentionQuestion `json:"IntentionQuestions,omitnil,omitempty" name:"IntentionQuestions"`

	// <p>意愿核身（点头确认模式）使用的文案。</p><ul><li>若未使用意愿核身（点头确认模式），则该字段无需传入。</li><li>点头确认模式支持1-10轮（不超过10轮）的意愿确认。</li></ul>
	IntentionActions []*IntentionActionConfig `json:"IntentionActions,omitnil,omitempty" name:"IntentionActions"`

	// <p>意愿核身流程配置。</p>
	Config *RuleIdConfig `json:"Config,omitnil,omitempty" name:"Config"`
}

type DetectAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务流程ID。</p><ul><li>用于细分客户使用场景, 可为业务配置不同的业务流程。</li><li>申请开通服务后，登录腾讯云<a href="https://console.cloud.tencent.com/faceid">慧眼人脸核身控制</a>进行创建，审核通过后即可调用。</li><li>如有疑问，请添加<a href="https://cloud.tencent.com/document/product/1007/56130">腾讯云人脸核身小助手</a>进行咨询。</li></ul>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>本接口不需要传递此参数。</p>
	TerminalType *string `json:"TerminalType,omitnil,omitempty" name:"TerminalType"`

	// <p>验证人的身份证号码。</p><ul><li>调用 detectAuth 时，该字段是否必传，以在<a href="https://console.cloud.tencent.com/faceid/access">控制台</a>申请 ruleId 时的配置提示为准，具体必填字段请参阅控制台界面。</li><li>若身份证号包含字母，该字母必须为大写 X，小写 x 将无法通过校验。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>验证人的姓名。</p><ul><li>调用 detectAuth 时，该字段是否必传，以在<a href="https://console.cloud.tencent.com/faceid/access">控制台</a>申请 ruleId 时的配置提示为准，具体必填字段请参阅控制台界面。</li><li>最长长度32位。中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>认证结束后重定向的回调链接地址，仅微信H5场景使用。</p><ul><li>最长长度1024位。</li><li>默认值：[腾讯云人脸核身产品介绍页](URL Here)https://cloud.tencent.com/product/faceid?Is=sdk-topnav</li></ul>
	RedirectUrl *string `json:"RedirectUrl,omitnil,omitempty" name:"RedirectUrl"`

	// <p>透传字段，在获取验证结果时返回。</p><ul><li>最长长度1024位。</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>用于人脸比对的图像数据，使用base64编码。</p><ul><li>Base64编码后的图片数据大小不超过3M。</li><li>仅支持jpg、png格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>敏感数据加密信息。对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>意愿核身（朗读模式）使用的文案。</p><ul><li>若未使用意愿核身（朗读模式），则该字段无需传入。</li><li>最长可接受120的字符串长度。</li></ul>
	IntentionVerifyText *string `json:"IntentionVerifyText,omitnil,omitempty" name:"IntentionVerifyText"`

	// <p>意愿核身（语音播报+语音回答模式）使用的文案。</p><ul><li>包括：系统语音播报的文本、需要核验的标准文本。</li><li>问答模式支持1-10轮（不超过10轮）的意愿确认。</li></ul>
	IntentionQuestions []*IntentionQuestion `json:"IntentionQuestions,omitnil,omitempty" name:"IntentionQuestions"`

	// <p>意愿核身（点头确认模式）使用的文案。</p><ul><li>若未使用意愿核身（点头确认模式），则该字段无需传入。</li><li>点头确认模式支持1-10轮（不超过10轮）的意愿确认。</li></ul>
	IntentionActions []*IntentionActionConfig `json:"IntentionActions,omitnil,omitempty" name:"IntentionActions"`

	// <p>意愿核身流程配置。</p>
	Config *RuleIdConfig `json:"Config,omitnil,omitempty" name:"Config"`
}

func (r *DetectAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetectAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "TerminalType")
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "RedirectUrl")
	delete(f, "Extra")
	delete(f, "ImageBase64")
	delete(f, "Encryption")
	delete(f, "IntentionVerifyText")
	delete(f, "IntentionQuestions")
	delete(f, "IntentionActions")
	delete(f, "Config")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DetectAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetectAuthResponseParams struct {
	// <p>用于发起核身流程的URL，仅微信H5场景使用。</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>一次核验流程的唯一标识。</p><ul><li>有效时间为7,200秒，超过有效期再进行人脸核验会报错，请在有效期内进行核验。</li><li>完成人脸核验后，需根据此标识调用<a href="https://cloud.tencent.com/document/api/1007/41957">获取实名核身结果信息增强版</a>获取用户最终验证结果信息。</li></ul>
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DetectAuthResponse struct {
	*tchttp.BaseResponse
	Response *DetectAuthResponseParams `json:"Response"`
}

func (r *DetectAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetectAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetectDetail struct {
	// <p>请求时间戳。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReqTime *string `json:"ReqTime,omitnil,omitempty" name:"ReqTime"`

	// <p>本次活体一比一请求的唯一标记。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Seq *string `json:"Seq,omitnil,omitempty" name:"Seq"`

	// <p>参与本次活体一比一的身份证号。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Idcard *string `json:"Idcard,omitnil,omitempty" name:"Idcard"`

	// <p>参与本次活体一比一的姓名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>本次活体一比一的相似度。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sim *string `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>本次活体一比一是否收费</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsNeedCharge *bool `json:"IsNeedCharge,omitnil,omitempty" name:"IsNeedCharge"`

	// <p>本次活体一比一最终结果。0为成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Errcode *int64 `json:"Errcode,omitnil,omitempty" name:"Errcode"`

	// <p>本次活体一比一最终结果描述。（仅描述用，文案更新时不会通知。）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Errmsg *string `json:"Errmsg,omitnil,omitempty" name:"Errmsg"`

	// <p>本次活体结果。0为成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Livestatus *int64 `json:"Livestatus,omitnil,omitempty" name:"Livestatus"`

	// <p>本次活体结果描述。（仅描述用，文案更新时不会通知。）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Livemsg *string `json:"Livemsg,omitnil,omitempty" name:"Livemsg"`

	// <p>本次一比一结果。0为成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comparestatus *int64 `json:"Comparestatus,omitnil,omitempty" name:"Comparestatus"`

	// <p>本次一比一结果描述。（仅描述用，文案更新时不会通知。）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comparemsg *string `json:"Comparemsg,omitnil,omitempty" name:"Comparemsg"`

	// <p>比对库源类型。包括：商业库；业务方自有库（用户上传照片、客户的混合库、混合部署库）；二次验证库；人工审核库；</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CompareLibType *string `json:"CompareLibType,omitnil,omitempty" name:"CompareLibType"`

	// <p>枚举活体检测类型：<br>0：未知<br>1：数字活体<br>2：动作活体<br>3：静默活体<br>4：一闪活体（动作+光线）<br>5: 远近活体</p><p>枚举值：</p><ul><li>0： 未知</li><li>1： 数字活体</li><li>2： 动作活体</li><li>3： 静默活体</li><li>4： 一闪活体（动作+光线）</li><li>5： 远近活体</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessMode *uint64 `json:"LivenessMode,omitnil,omitempty" name:"LivenessMode"`
}

type DetectInfoBestFrame struct {
	// 活体比对最佳帧Base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrame *string `json:"BestFrame,omitnil,omitempty" name:"BestFrame"`

	// 自截帧Base64编码数组。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrames []*string `json:"BestFrames,omitnil,omitempty" name:"BestFrames"`
}

type DetectInfoIdCardData struct {
	// OCR正面照片的base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrFront *string `json:"OcrFront,omitnil,omitempty" name:"OcrFront"`

	// OCR反面照片的base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrBack *string `json:"OcrBack,omitnil,omitempty" name:"OcrBack"`

	// 旋转裁边后的正面照片base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessedFrontImage *string `json:"ProcessedFrontImage,omitnil,omitempty" name:"ProcessedFrontImage"`

	// 旋转裁边后的背面照片base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessedBackImage *string `json:"ProcessedBackImage,omitnil,omitempty" name:"ProcessedBackImage"`

	// 身份证正面人像图base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Avatar *string `json:"Avatar,omitnil,omitempty" name:"Avatar"`

	// 身份证人像面告警码。
	// - 开启身份证告警功能后才会返回。
	// - 返回数组中可能出现的告警码如下：
	//     - -9100 身份证有效日期不合法告警。
	//     - -9101 身份证边框不完整告警。
	//     - -9102 身份证复印件告警。
	//     - -9103 身份证翻拍告警。
	//     - -9105 身份证框内遮挡告警。
	//     - -9104 临时身份证告警。
	//     - -9106 身份证 PS 告警（疑似存在PS痕迹）。
	//     - -9107 身份证反光告警。
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarnInfos []*int64 `json:"WarnInfos,omitnil,omitempty" name:"WarnInfos"`

	// 身份证国徽面告警码。
	// - 开启身份证告警功能后才会返回。
	// - 返回数组中可能出现的告警码如下：
	//     -   -9100 身份证有效日期不合法告警，
	//     -     -9101 身份证边框不完整告警，
	//     -     -9102 身份证复印件告警，
	//     -     -9103 身份证翻拍告警，
	//     -     -9105 身份证框内遮挡告警，
	//     -     -9104 临时身份证告警，
	//     -     -9106 身份证 PS 告警（疑似存在PS痕迹），
	//     -     -9107 身份证反光告警。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackWarnInfos []*int64 `json:"BackWarnInfos,omitnil,omitempty" name:"BackWarnInfos"`
}

type DetectInfoText struct {
	// <p>本次流程最终验证结果。</p><ul><li>取值范围：0为成功。</li><li>仅包含活体人脸核身结果，不包含意愿核身结果。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrCode *int64 `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>本次流程最终验证结果描述。</p><ul><li>仅描述用，文案更新时不会通知。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// <p>本次验证使用的身份证号。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>用户认证时使用的证件号码类型。</p><ul><li>取值范围：<br>  0：二代身份证的证件号码。<br>  1：港澳台居住证的证件号码。<br>  2：其他（核验使用的证件号码非合法身份号码）。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UseIDType *uint64 `json:"UseIDType,omitnil,omitempty" name:"UseIDType"`

	// <p>本次验证使用的姓名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>身份校验环节识别结果：民族。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrNation *string `json:"OcrNation,omitnil,omitempty" name:"OcrNation"`

	// <p>身份校验环节识别结果：家庭住址。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrAddress *string `json:"OcrAddress,omitnil,omitempty" name:"OcrAddress"`

	// <p>身份校验环节识别结果：生日。</p><ul><li>格式为：YYYY/M/D</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrBirth *string `json:"OcrBirth,omitnil,omitempty" name:"OcrBirth"`

	// <p>身份校验环节识别结果：签发机关。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrAuthority *string `json:"OcrAuthority,omitnil,omitempty" name:"OcrAuthority"`

	// <p>身份校验环节识别结果：有效日期。</p><ul><li>格式为：YYYY.MM.DD-YYYY.MM.DD。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrValidDate *string `json:"OcrValidDate,omitnil,omitempty" name:"OcrValidDate"`

	// <p>身份校验环节识别结果：姓名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrName *string `json:"OcrName,omitnil,omitempty" name:"OcrName"`

	// <p>身份校验环节识别结果：身份证号。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrIdCard *string `json:"OcrIdCard,omitnil,omitempty" name:"OcrIdCard"`

	// <p>身份校验环节识别结果：性别。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcrGender *string `json:"OcrGender,omitnil,omitempty" name:"OcrGender"`

	// <p>身份校验环节采用的信息上传方式。</p><ul><li>取值有&quot;NFC&quot;、&quot;OCR&quot;、&quot;手动输入&quot;、&quot;其他&quot;</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdInfoFrom *string `json:"IdInfoFrom,omitnil,omitempty" name:"IdInfoFrom"`

	// <p>本次流程最终活体结果。</p><ul><li>0为成功</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LiveStatus *int64 `json:"LiveStatus,omitnil,omitempty" name:"LiveStatus"`

	// <p>本次流程最终活体结果描述。</p><ul><li>仅描述用，文案更新时不会通知。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LiveMsg *string `json:"LiveMsg,omitnil,omitempty" name:"LiveMsg"`

	// <p>本次流程最终一比一结果。</p><ul><li>0为成功</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comparestatus *int64 `json:"Comparestatus,omitnil,omitempty" name:"Comparestatus"`

	// <p>本次流程最终一比一结果描述。</p><ul><li>仅描述用，文案更新时不会通知。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comparemsg *string `json:"Comparemsg,omitnil,omitempty" name:"Comparemsg"`

	// <p>本次流程活体一比一的分数。- 取值范围 [0.00, 100.00]。- 相似度大于等于70时才判断为同一人，阈值不支持自定义。- 阈值70的误通过率为万分之一。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sim *string `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>地理位置经纬度。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// <p>Auth接口带入额外信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>本次流程进行的活体一比一流水。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessDetail []*DetectDetail `json:"LivenessDetail,omitnil,omitempty" name:"LivenessDetail"`

	// <p>描述当前请求活体阶段被拒绝的详细原因，该参数仅限PLUS版本核身服务返回。- 详情如下：<br>01-用户全程闭眼<br>02-用户未完成指定动作<br>03-疑似翻拍攻击<br>04-疑似合成攻击<br>05-疑似黑产模板<br>06-疑似存在水印<br>07-反光校验未通过<br>08-疑似中途换人<br>09-人脸质量过差<br>10-距离校验不通过<br>11-疑似对抗样本攻击<br>12-嘴巴区域疑似存在攻击痕迹<br>13-眼睛区域疑似存在攻击痕迹<br>14-眼睛或嘴巴被遮挡</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessInfoTag []*string `json:"LivenessInfoTag,omitnil,omitempty" name:"LivenessInfoTag"`

	// <p>手机号码。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>本次流程最终比对库源类型。</p><ul><li>取值范围：<br>  权威库。<br>  业务方自有库（用户上传照片、客户的混合库、混合部署库）。<br>  二次验证库。<br>  人工审核库。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CompareLibType *string `json:"CompareLibType,omitnil,omitempty" name:"CompareLibType"`

	// <p>本次流程最终活体类型。</p><ul><li>取值范围：<br>  0：未知<br>  1：数字活体<br>  2：动作活体<br>  3：静默活体<br>  4：一闪活体（动作+光线）<br>  5：远近活体</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessMode *uint64 `json:"LivenessMode,omitnil,omitempty" name:"LivenessMode"`

	// <p>nfc重复计费requestId列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NFCRequestIds []*string `json:"NFCRequestIds,omitnil,omitempty" name:"NFCRequestIds"`

	// <p>nfc重复计费计数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NFCBillingCounts *int64 `json:"NFCBillingCounts,omitnil,omitempty" name:"NFCBillingCounts"`

	// <p>港澳台居住证通行证号码。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PassNo *string `json:"PassNo,omitnil,omitempty" name:"PassNo"`

	// <p>港澳台居住证签发次数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VisaNum *string `json:"VisaNum,omitnil,omitempty" name:"VisaNum"`

	// <p>活体检测的动作顺序，多动作以“,”分隔。<br>输出格式如：“1,2”表示“张嘴+眨眼”。</p><ul><li>详细序列值含义如下：<br> 1：张嘴<br>2：眨眼<br>3：点头<br>4：摇头<br>5：静默<br>注：仅浮层H5产品返回</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessActionSequence *string `json:"LivenessActionSequence,omitnil,omitempty" name:"LivenessActionSequence"`
}

type DetectInfoVideoData struct {
	// 活体视频的base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessVideo *string `json:"LivenessVideo,omitnil,omitempty" name:"LivenessVideo"`

	// 当次token中所有用户活体视频的COS存储路径，仅当您开启数据存储服务且“IsReturnAllVideo”入参取值为true 时返回。
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessVideos []*VideoDetailData `json:"LivenessVideos,omitnil,omitempty" name:"LivenessVideos"`
}

type EidInfo struct {
	// 商户方 appeIDcode 的数字证书。
	EidCode *string `json:"EidCode,omitnil,omitempty" name:"EidCode"`

	// Eid中心针对商户方EidCode的电子签名。
	EidSign *string `json:"EidSign,omitnil,omitempty" name:"EidSign"`

	// 商户方公钥加密的会话密钥的base64字符串，[指引详见](https://cloud.tencent.com/document/product/1007/63370)。
	DesKey *string `json:"DesKey,omitnil,omitempty" name:"DesKey"`

	// 会话密钥sm2加密后的base64字符串，[指引详见](https://cloud.tencent.com/document/product/1007/63370)。
	UserInfo *string `json:"UserInfo,omitnil,omitempty" name:"UserInfo"`
}

// Predefined struct for user
type EncryptedPhoneVerificationRequestParams struct {
	// 身份证号，加密方式以EncryptionMode为准
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名，加密方式以EncryptionMode为准
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 手机号，加密方式以EncryptionMode为准
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 敏感信息的加密方式，目前支持明文、MD5和SHA256加密传输，参数取值：
	// 
	// 0：明文，不加密
	// 1：使用MD5加密
	// 2：使用SHA256
	// 3：使用SM3加密
	EncryptionMode *string `json:"EncryptionMode,omitnil,omitempty" name:"EncryptionMode"`
}

type EncryptedPhoneVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 身份证号，加密方式以EncryptionMode为准
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名，加密方式以EncryptionMode为准
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 手机号，加密方式以EncryptionMode为准
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 敏感信息的加密方式，目前支持明文、MD5和SHA256加密传输，参数取值：
	// 
	// 0：明文，不加密
	// 1：使用MD5加密
	// 2：使用SHA256
	// 3：使用SM3加密
	EncryptionMode *string `json:"EncryptionMode,omitnil,omitempty" name:"EncryptionMode"`
}

func (r *EncryptedPhoneVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EncryptedPhoneVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Phone")
	delete(f, "EncryptionMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EncryptedPhoneVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EncryptedPhoneVerificationResponseParams struct {
	// 认证结果码:
	// 【收费结果码】
	// 0:   三要素信息一致
	// -4:  三要素信息不一致
	// 
	// 【不收费结果码】
	// -7: 身份证号码有误
	// -8: 参数错误
	// -9: 没有记录
	// -11: 验证中心服务繁忙
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 运营商名称。
	// 取值范围为["移动","联通","电信",""]
	ISP *string `json:"ISP,omitnil,omitempty" name:"ISP"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EncryptedPhoneVerificationResponse struct {
	*tchttp.BaseResponse
	Response *EncryptedPhoneVerificationResponseParams `json:"Response"`
}

func (r *EncryptedPhoneVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EncryptedPhoneVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Encryption struct {
	// <p>在使用加密服务时，填入要被加密的字段。本接口中可填入加密后的一个或多个字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EncryptList []*string `json:"EncryptList,omitnil,omitempty" name:"EncryptList"`

	// <p>加密后的对称密钥，关于密钥的生成和使用请查阅<a href="https://cloud.tencent.com/document/product/1007/47180">数据加密</a> 文档。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CiphertextBlob *string `json:"CiphertextBlob,omitnil,omitempty" name:"CiphertextBlob"`

	// <p>有加密需求的用户，传入CBC加密的初始向量（客户自定义字符串，长度16字符）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Iv *string `json:"Iv,omitnil,omitempty" name:"Iv"`

	// <p>加密使用的算法（支持&#39;AES-256-CBC&#39;、&#39;SM4-GCM&#39;），不传默认为&#39;AES-256-CBC&#39;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// <p>SM4-GCM算法生成的消息摘要（校验消息完整性时使用）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagList []*string `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type ExtraInfo struct {
	// 命中模板的详细信息，仅返回命中的相似度最高的模板信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetrievalLivenessExtraInfo []*RetrievalLivenessExtraInfo `json:"RetrievalLivenessExtraInfo,omitnil,omitempty" name:"RetrievalLivenessExtraInfo"`
}

type ExtraRiskInfo struct {
	// <p>客户业务域内稳定且唯一的人员标识，用于把同一人员的多次位置上报关联起来，判断是否存在异常位移。</p><p>入参限制：长度 ≤ 128 字符；不可含控制字符（ASCII &lt; 0x20 或 0x7F）；建议传脱敏标识，勿传明文身份证号/手机号</p>
	PersonId *string `json:"PersonId,omitnil,omitempty" name:"PersonId"`

	// <p>设备采集时的纬度，WGS84 十进制度    </p><p>入参限制：与 Longitude 必须成对出现；取值 [-90, 90]；须为有效数字，不接受 NaN/Inf；JSON 中按字符串传（如 &quot;22.5431&quot;）</p>
	Latitude *string `json:"Latitude,omitnil,omitempty" name:"Latitude"`

	// <p>设备采集时的经度，WGS84 十进制度    </p><p>入参限制：与 Latitude 必须成对出现；取值 [-180, 180]；其余同上</p>
	Longitude *string `json:"Longitude,omitnil,omitempty" name:"Longitude"`

	// <p>设备采集时的公网出口 IP    </p><p>入参限制：长度 ≤ 64；须为可解析的 IPv4/IPv6；私网、回环、链路本地、组播地址视为不可定位</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`
}

type ExtraRiskResult struct {
	// <p>本次附加检查的完成度，回答“这次结果可否采信”。</p><p>枚举值：</p><ul><li>Completed： 本次请求所需的检查均已给出结论（命中或通过）</li><li>Partial： 至少一项检查未能给出结论：依赖不可用、数据不足、入参不完整或非法。结果仅供参考，不代表安全</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>附加风险等级，可能为空字符串</p><p>枚举值：</p><ul><li>High： 存在已生效的风险命中项（此时 RiskDetailList 非空）</li><li>Low： 检查已完成，且确认无命中</li><li>&quot;&quot;（空字符串）    ： 未识别：本次没有任何一项检查能给出结论，或检查未全部完成。既不代表有风险，也不代表安全</li></ul>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>命中的风险项列表，未命中时为空数组 []</p>
	BlackListResult []*BlackListItem `json:"BlackListResult,omitnil,omitempty" name:"BlackListResult"`

	// <p>人脸黑名单命中明细，未命中时为空数组 []</p>
	RiskDetailList []*RiskDetailItem `json:"RiskDetailList,omitnil,omitempty" name:"RiskDetailList"`
}

// Predefined struct for user
type GetActionSequenceRequestParams struct {
	// <p>默认不需要使用。</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

type GetActionSequenceRequest struct {
	*tchttp.BaseRequest
	
	// <p>默认不需要使用。</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

func (r *GetActionSequenceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetActionSequenceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ActionType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetActionSequenceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetActionSequenceResponseParams struct {
	// <p>动作顺序，例如：2,1 or 1,2。- 1代表张嘴，2代表眨眼。</p>
	ActionSequence *string `json:"ActionSequence,omitnil,omitempty" name:"ActionSequence"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetActionSequenceResponse struct {
	*tchttp.BaseResponse
	Response *GetActionSequenceResponseParams `json:"Response"`
}

func (r *GetActionSequenceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetActionSequenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackDetailRequestParams struct {
	// <p>待查询的检测请求 ID，来自上游检测接口（如 <code>DetectAIFakeFaces</code>）返回的 <code>RequestId</code>。长度 32 ~ 64，仅支持数字、字母及短横线 <code>-</code>。检测结果保留期为 3 天，超期后将返回 <code>ResourceUnavailable.ResultExpired</code>。</p>
	SeqId *string `json:"SeqId,omitnil,omitempty" name:"SeqId"`
}

type GetAttackDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>待查询的检测请求 ID，来自上游检测接口（如 <code>DetectAIFakeFaces</code>）返回的 <code>RequestId</code>。长度 32 ~ 64，仅支持数字、字母及短横线 <code>-</code>。检测结果保留期为 3 天，超期后将返回 <code>ResourceUnavailable.ResultExpired</code>。</p>
	SeqId *string `json:"SeqId,omitnil,omitempty" name:"SeqId"`
}

func (r *GetAttackDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SeqId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAttackDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackDetailResponseParams struct {
	// <p>检测命中的攻击区域列表。本次检测未命中任何攻击区域时返回空数组 []</p>
	AttackRegionList []*AttackRegion `json:"AttackRegionList,omitnil,omitempty" name:"AttackRegionList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAttackDetailResponse struct {
	*tchttp.BaseResponse
	Response *GetAttackDetailResponseParams `json:"Response"`
}

func (r *GetAttackDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDetectInfoEnhancedRequestParams struct {
	// 人脸核身流程的标识，调用[DetectAuth](https://cloud.tencent.com/document/product/1007/31816)接口时生成。
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 用于细分客户使用场景，由腾讯侧在线下对接时分配。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 指定拉取的结果信息。
	// - 取值（0：全部；1：文本类；2：身份证信息；3：视频最佳截图信息；4：视频信息；5：意愿核身朗读模式相关结果；6：意愿核身问答/点头模式相关结果）。
	// - 例如 13 表示拉取文本类、视频最佳截图信息。
	// - 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`

	// 从活体视频中截取一定张数的自截帧。
	// - 默认值为0，最大值为10，超出10的最多只给10张。
	// - InfoType需要包含3。
	BestFramesCount *uint64 `json:"BestFramesCount,omitnil,omitempty" name:"BestFramesCount"`

	// 是否对身份证照片进行裁边。
	// - 默认为false。
	// - InfoType需要包含2。
	IsCutIdCardImage *bool `json:"IsCutIdCardImage,omitnil,omitempty" name:"IsCutIdCardImage"`

	// 是否需要从身份证中抠出头像。
	// - 默认为false。
	// - InfoType需要包含2。
	IsNeedIdCardAvatar *bool `json:"IsNeedIdCardAvatar,omitnil,omitempty" name:"IsNeedIdCardAvatar"`

	// 已弃用。
	IsEncrypt *bool `json:"IsEncrypt,omitnil,omitempty" name:"IsEncrypt"`

	// 是否需要对返回中的敏感信息进行加密。
	// - 只需指定加密算法Algorithm即可，其余字段传入默认值。
	// - 敏感信息包括：Response.Text.IdCard、Response.Text.Name、Response.Text.OcrIdCard、Response.Text.OcrName。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// 是否对回包整体进行加密。
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// 是否需要返回认证中间过程的刷脸重试视频，默认不开启，多段视频需要存储到COS空间中，因此开启后还需要额外开启数据存储服务才可生效。详见[数据存储指引](https://cloud.tencent.com/document/product/1007/104229)。
	IsReturnAllVideo *bool `json:"IsReturnAllVideo,omitnil,omitempty" name:"IsReturnAllVideo"`
}

type GetDetectInfoEnhancedRequest struct {
	*tchttp.BaseRequest
	
	// 人脸核身流程的标识，调用[DetectAuth](https://cloud.tencent.com/document/product/1007/31816)接口时生成。
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 用于细分客户使用场景，由腾讯侧在线下对接时分配。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 指定拉取的结果信息。
	// - 取值（0：全部；1：文本类；2：身份证信息；3：视频最佳截图信息；4：视频信息；5：意愿核身朗读模式相关结果；6：意愿核身问答/点头模式相关结果）。
	// - 例如 13 表示拉取文本类、视频最佳截图信息。
	// - 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`

	// 从活体视频中截取一定张数的自截帧。
	// - 默认值为0，最大值为10，超出10的最多只给10张。
	// - InfoType需要包含3。
	BestFramesCount *uint64 `json:"BestFramesCount,omitnil,omitempty" name:"BestFramesCount"`

	// 是否对身份证照片进行裁边。
	// - 默认为false。
	// - InfoType需要包含2。
	IsCutIdCardImage *bool `json:"IsCutIdCardImage,omitnil,omitempty" name:"IsCutIdCardImage"`

	// 是否需要从身份证中抠出头像。
	// - 默认为false。
	// - InfoType需要包含2。
	IsNeedIdCardAvatar *bool `json:"IsNeedIdCardAvatar,omitnil,omitempty" name:"IsNeedIdCardAvatar"`

	// 已弃用。
	IsEncrypt *bool `json:"IsEncrypt,omitnil,omitempty" name:"IsEncrypt"`

	// 是否需要对返回中的敏感信息进行加密。
	// - 只需指定加密算法Algorithm即可，其余字段传入默认值。
	// - 敏感信息包括：Response.Text.IdCard、Response.Text.Name、Response.Text.OcrIdCard、Response.Text.OcrName。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// 是否对回包整体进行加密。
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// 是否需要返回认证中间过程的刷脸重试视频，默认不开启，多段视频需要存储到COS空间中，因此开启后还需要额外开启数据存储服务才可生效。详见[数据存储指引](https://cloud.tencent.com/document/product/1007/104229)。
	IsReturnAllVideo *bool `json:"IsReturnAllVideo,omitnil,omitempty" name:"IsReturnAllVideo"`
}

func (r *GetDetectInfoEnhancedRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDetectInfoEnhancedRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BizToken")
	delete(f, "RuleId")
	delete(f, "InfoType")
	delete(f, "BestFramesCount")
	delete(f, "IsCutIdCardImage")
	delete(f, "IsNeedIdCardAvatar")
	delete(f, "IsEncrypt")
	delete(f, "Encryption")
	delete(f, "IsEncryptResponse")
	delete(f, "IsReturnAllVideo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDetectInfoEnhancedRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDetectInfoEnhancedResponseParams struct {
	// 人脸核身识别结果及文本类信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Text *DetectInfoText `json:"Text,omitnil,omitempty" name:"Text"`

	// 身份证照片信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdCardData *DetectInfoIdCardData `json:"IdCardData,omitnil,omitempty" name:"IdCardData"`

	// 最佳帧信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrame *DetectInfoBestFrame `json:"BestFrame,omitnil,omitempty" name:"BestFrame"`

	// 视频信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	VideoData *DetectInfoVideoData `json:"VideoData,omitnil,omitempty" name:"VideoData"`

	// 敏感数据加密信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// 意愿核身朗读模式结果信息。
	// - 若未使用意愿核身功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionVerifyData *IntentionVerifyData `json:"IntentionVerifyData,omitnil,omitempty" name:"IntentionVerifyData"`

	// 意愿核身问答模式结果。
	// 
	// - 若未使用该意愿核身功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionQuestionResult *IntentionQuestionResult `json:"IntentionQuestionResult,omitnil,omitempty" name:"IntentionQuestionResult"`

	// 意愿核身点头确认模式的结果信息。
	// - 若未使用该意愿核身功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionActionResult *IntentionActionResult `json:"IntentionActionResult,omitnil,omitempty" name:"IntentionActionResult"`

	// 加密后的数据。
	// 注意：此字段可能返回 null，表示取不到有效值。
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// 本次请求是否配置开启意愿核身校验。 
	// false：未开启意愿核身校验 
	// true：已开启意愿核身校验 
	// 说明：若请求开启了意愿核身校验，可结合IntentionVerifyType中具体使用的校验模式从对应的出参Result中获取最终的核验结果；若请求没有开启意愿核身校验，则可在出参Text中获取最终的核验结果。
	IsVerifyIntention *bool `json:"IsVerifyIntention,omitnil,omitempty" name:"IsVerifyIntention"`

	// 本次请求意愿核身校验使用的具体模式。
	// 0：问答模式
	// 1：点头确认模式
	// 2：朗读模式
	// 若未使用意愿核身功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值
	IntentionVerifyType *string `json:"IntentionVerifyType,omitnil,omitempty" name:"IntentionVerifyType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDetectInfoEnhancedResponse struct {
	*tchttp.BaseResponse
	Response *GetDetectInfoEnhancedResponseParams `json:"Response"`
}

func (r *GetDetectInfoEnhancedResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDetectInfoEnhancedResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDetectInfoRequestParams struct {
	// 人脸核身流程的标识，调用DetectAuth接口时生成。
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 用于细分客户使用场景，申请开通服务后，可以在腾讯云慧眼人脸核身控制台（https://console.cloud.tencent.com/faceid） 自助接入里面创建，审核通过后即可调用。如有疑问，请加慧眼小助手微信（faceid001）进行咨询。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 指定拉取的结果信息，取值（0：全部；1：文本类；2：身份证正反面；3：视频最佳截图照片；4：视频）。
	// 如 134表示拉取文本类、视频最佳截图照片、视频。
	// 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`
}

type GetDetectInfoRequest struct {
	*tchttp.BaseRequest
	
	// 人脸核身流程的标识，调用DetectAuth接口时生成。
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 用于细分客户使用场景，申请开通服务后，可以在腾讯云慧眼人脸核身控制台（https://console.cloud.tencent.com/faceid） 自助接入里面创建，审核通过后即可调用。如有疑问，请加慧眼小助手微信（faceid001）进行咨询。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 指定拉取的结果信息，取值（0：全部；1：文本类；2：身份证正反面；3：视频最佳截图照片；4：视频）。
	// 如 134表示拉取文本类、视频最佳截图照片、视频。
	// 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`
}

func (r *GetDetectInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDetectInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BizToken")
	delete(f, "RuleId")
	delete(f, "InfoType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDetectInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDetectInfoResponseParams struct {
	// JSON字符串。
	// {
	//   // 文本类信息
	//   "Text": {
	//     "ErrCode": null,      // 本次核身最终结果。0为成功
	//     "ErrMsg": null,       // 本次核身最终结果信息描述。
	//     "IdCard": "",         // 本次核身最终获得的身份证号。
	//     "Name": "",           // 本次核身最终获得的姓名。
	//     "OcrNation": null,    // ocr阶段获取的民族
	//     "OcrAddress": null,   // ocr阶段获取的地址
	//     "OcrBirth": null,     // ocr阶段获取的出生信息
	//     "OcrAuthority": null, // ocr阶段获取的证件签发机关
	//     "OcrValidDate": null, // ocr阶段获取的证件有效期
	//     "OcrName": null,      // ocr阶段获取的姓名
	//     "OcrIdCard": null,    // ocr阶段获取的身份证号
	//     "OcrGender": null,    // ocr阶段获取的性别
	//     "LiveStatus": null,   // 活体检测阶段的错误码。0为成功
	//     "LiveMsg": null,      // 活体检测阶段的错误信息
	//     "Comparestatus": null,// 一比一阶段的错误码。0为成功
	//     "Comparemsg": null,   // 一比一阶段的错误信息
	//     "Sim": null, // 比对相似度
	//     "Location": null, // 地理位置信息
	//     "Extra": "",          // DetectAuth结果传进来的Extra信息
	//     "Detail": {           // 活体一比一信息详情
	//       "LivenessData": [
	//             {
	//               ErrCode: null, // 活体比对验证错误码
	//               ErrMsg: null, // 活体比对验证错误描述
	//               ReqTime: null, // 活体验证时间戳
	//               IdCard: null, // 验证身份证号
	//               Name: null // 验证姓名
	//             }
	//       ]
	//     }
	//   },
	//   // 身份证正反面照片Base64
	//   "IdCardData": {
	//     "OcrFront": null,
	//     "OcrBack": null
	//   },
	//   // 视频最佳帧截图Base64
	//   "BestFrame": {
	//     "BestFrame": null
	//   },
	//   // 活体视频Base64
	//   "VideoData": {
	//     "LivenessVideo": null
	//   }
	// }
	DetectInfo *string `json:"DetectInfo,omitnil,omitempty" name:"DetectInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDetectInfoResponse struct {
	*tchttp.BaseResponse
	Response *GetDetectInfoResponseParams `json:"Response"`
}

func (r *GetDetectInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDetectInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetEidResultRequestParams struct {
	// E证通流程的唯一标识，调用[GetEidToken](https://cloud.tencent.com/document/product/1007/54089)接口时生成。
	EidToken *string `json:"EidToken,omitnil,omitempty" name:"EidToken"`

	// 指定需要拉取的结果信息。
	// - 取值范围：
	//      0：全部。
	//     1：文本类。
	//     2：身份证信息。
	//     3：最佳截图信息。
	//     5：意愿核身朗读模式相关结果。
	//     6：意愿核身问答/点头模式相关结果。
	// - 例如 13表示拉取文本类、最佳截图信息。
	// - 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`

	// 从活体视频中截取一定张数的最佳帧。
	// - 默认为0，最大为3，超出3的最多只给3张。
	// - InfoType需要包含3。
	BestFramesCount *uint64 `json:"BestFramesCount,omitnil,omitempty" name:"BestFramesCount"`

	// 是否对身份证照片进行裁边。
	// - 默认为false。
	// - InfoType需要包含2。
	IsCutIdCardImage *bool `json:"IsCutIdCardImage,omitnil,omitempty" name:"IsCutIdCardImage"`

	// 是否需要从身份证中抠出头像。
	// - 默认为false。
	// - InfoType需要包含2。
	IsNeedIdCardAvatar *bool `json:"IsNeedIdCardAvatar,omitnil,omitempty" name:"IsNeedIdCardAvatar"`
}

type GetEidResultRequest struct {
	*tchttp.BaseRequest
	
	// E证通流程的唯一标识，调用[GetEidToken](https://cloud.tencent.com/document/product/1007/54089)接口时生成。
	EidToken *string `json:"EidToken,omitnil,omitempty" name:"EidToken"`

	// 指定需要拉取的结果信息。
	// - 取值范围：
	//      0：全部。
	//     1：文本类。
	//     2：身份证信息。
	//     3：最佳截图信息。
	//     5：意愿核身朗读模式相关结果。
	//     6：意愿核身问答/点头模式相关结果。
	// - 例如 13表示拉取文本类、最佳截图信息。
	// - 默认值：0
	InfoType *string `json:"InfoType,omitnil,omitempty" name:"InfoType"`

	// 从活体视频中截取一定张数的最佳帧。
	// - 默认为0，最大为3，超出3的最多只给3张。
	// - InfoType需要包含3。
	BestFramesCount *uint64 `json:"BestFramesCount,omitnil,omitempty" name:"BestFramesCount"`

	// 是否对身份证照片进行裁边。
	// - 默认为false。
	// - InfoType需要包含2。
	IsCutIdCardImage *bool `json:"IsCutIdCardImage,omitnil,omitempty" name:"IsCutIdCardImage"`

	// 是否需要从身份证中抠出头像。
	// - 默认为false。
	// - InfoType需要包含2。
	IsNeedIdCardAvatar *bool `json:"IsNeedIdCardAvatar,omitnil,omitempty" name:"IsNeedIdCardAvatar"`
}

func (r *GetEidResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetEidResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EidToken")
	delete(f, "InfoType")
	delete(f, "BestFramesCount")
	delete(f, "IsCutIdCardImage")
	delete(f, "IsNeedIdCardAvatar")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetEidResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetEidResultResponseParams struct {
	// 人脸核身识别结果及文本类信息。
	// - 基于对敏感信息的保护，验证使用的姓名和身份证号统一通过加密后从EidInfo参数中返回。
	// - 如需获取请在控制台申请返回身份信息，详见[E证通获取实名信息指引](https://cloud.tencent.com/document/product/1007/63370)。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Text *DetectInfoText `json:"Text,omitnil,omitempty" name:"Text"`

	// 身份证照片信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdCardData *DetectInfoIdCardData `json:"IdCardData,omitnil,omitempty" name:"IdCardData"`

	// 最佳帧信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrame *DetectInfoBestFrame `json:"BestFrame,omitnil,omitempty" name:"BestFrame"`

	// Eid信息。
	// - EidInfo字段只有在人脸核身控制台完成“申请返回实名信息”之后返回，操作指引详见 [E证通获取实名信息指引](https://cloud.tencent.com/document/product/1007/63370)。
	// - Eid信息包括商户下用户唯一标识以及加密后的姓名、身份证号信息。
	// - 解密方式详见 [E证通获取实名信息指引](https://cloud.tencent.com/document/product/1007/63370)
	// - 只有整个核验流程完成之后才能返回该字段信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	EidInfo *EidInfo `json:"EidInfo,omitnil,omitempty" name:"EidInfo"`

	// 意愿核身朗读模式相关信息。
	// - 若未使用意愿核身朗读功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionVerifyData *IntentionVerifyData `json:"IntentionVerifyData,omitnil,omitempty" name:"IntentionVerifyData"`

	// 意愿核身问答模式相关信息。
	// - 若未使用意愿核身问答模式功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionQuestionResult *IntentionQuestionResult `json:"IntentionQuestionResult,omitnil,omitempty" name:"IntentionQuestionResult"`

	// 意愿核身点头确认模式的结果信息。
	// - 若未使用该意愿核身功能，该字段返回值可以不处理。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionActionResult *IntentionActionResult `json:"IntentionActionResult,omitnil,omitempty" name:"IntentionActionResult"`

	// 本次请求是否配置开启意愿校验。 
	// false：未开启意愿校验 
	// true：已开启意愿校验 
	// 说明：若请求开启了意愿校验，可结合IntentionVerifyType中具体使用的校验模式从对应的出参Result中获取最终的核验结果；若请求没有开启意愿校验，则可在出参Text中获取最终的核验结果。
	IsVerifyIntention *bool `json:"IsVerifyIntention,omitnil,omitempty" name:"IsVerifyIntention"`

	// 本次请求意愿校验使用的具体模式。 
	// 0：问答模式 
	// 1：点头确认模式 
	// 2：朗读模式 
	// 若未使用意愿核身功能，该字段返回值可以不处理。 
	// 注意：此字段可能返回 null，表示取不到有效值
	IntentionVerifyType *string `json:"IntentionVerifyType,omitnil,omitempty" name:"IntentionVerifyType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetEidResultResponse struct {
	*tchttp.BaseResponse
	Response *GetEidResultResponseParams `json:"Response"`
}

func (r *GetEidResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetEidResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetEidTokenConfig struct {
	// 姓名身份证输入方式。
	// - 取值范围：
	// 1：传身份证正反面OCR。
	// 2：传身份证正面OCR。
	// 3：用户手动输入。
	// 4：客户后台传入。
	// - 默认值：1。
	// - 注意：使用OCR时仅支持用户修改结果中的姓名。
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`

	// 是否使用意愿核身。
	// 
	// - 默认不使用。
	// - 注意：如开启使用，则计费标签按【意愿核身】计费标签计价；如不开启，则计费标签按【E证通】计费标签计价，价格详见：[价格说明](https://cloud.tencent.com/document/product/1007/56804)。
	UseIntentionVerify *bool `json:"UseIntentionVerify,omitnil,omitempty" name:"UseIntentionVerify"`

	// 意愿核身模式。
	// - 取值范围：
	// 1：语音朗读模式。
	// 2：语音问答模式。
	// 3：点头确认模式。
	// - 默认值为1。
	IntentionMode *string `json:"IntentionMode,omitnil,omitempty" name:"IntentionMode"`

	// 意愿核身朗读模式使用的文案。
	// - 若未使用意愿核身朗读功能，该字段无需传入。
	// - 默认为空，最长可接受120的字符串长度。
	IntentionVerifyText *string `json:"IntentionVerifyText,omitnil,omitempty" name:"IntentionVerifyText"`

	// 意愿核身问答模式的配置列表。
	// - 问答模式支持1-10轮（不超过10轮）的意愿确认。
	IntentionQuestions []*IntentionQuestion `json:"IntentionQuestions,omitnil,omitempty" name:"IntentionQuestions"`

	// 意愿核身（点头确认模式）使用的文案。
	// - 若未使用意愿核身（点头确认模式），则该字段无需传入。
	// - 默认为空，最长可接受150的字符串长度。
	// - 点头确认模式支持1-10轮（不超过10轮）的意愿确认。
	IntentionActions []*IntentionActionConfig `json:"IntentionActions,omitnil,omitempty" name:"IntentionActions"`

	// 意愿核身过程中识别用户的回答意图。
	// - 开启后除了IntentionQuestions的Answers列表中的标准回答会通过，近似意图的回答也会通过。
	// - 默认开启。
	IntentionRecognition *bool `json:"IntentionRecognition,omitnil,omitempty" name:"IntentionRecognition"`

	// 是否支持港澳台居住证识别。
	IsSupportHMTResidentPermitOCR *bool `json:"IsSupportHMTResidentPermitOCR,omitnil,omitempty" name:"IsSupportHMTResidentPermitOCR"`

	// 用户语音回答过程中是否开启张嘴识别检测。
	// - 默认不开启。
	// - 仅在意愿核身问答模式中使用。
	MouthOpenRecognition *bool `json:"MouthOpenRecognition,omitnil,omitempty" name:"MouthOpenRecognition"`

	// 意愿核身语音播报速度。
	// - 配置后问答模式和点头模式的语音播报环节都会生效。
	// - 默认值为0。
	// - 取值范围： 
	// 0：智能语速（根据播报文案的长度自动调整语音播报速度）。
	// 1：固定1倍速。
	// 2：固定1.2倍速。
	// 3：固定1.5倍速。
	Speed *uint64 `json:"Speed,omitnil,omitempty" name:"Speed"`
}

// Predefined struct for user
type GetEidTokenRequestParams struct {
	// <p>EID商户ID。</p><ul><li>商户ID通过人脸核身控制台<a href="https://console.cloud.tencent.com/faceid/access">自助接入</a>申请。</li><li>商户ID与您通过腾讯云人脸核身控制台完成自助接入时所使用的腾讯云账号绑定。</li><li>必须使用申请该商户ID时登录的腾讯云账号所对应的腾讯云API密钥调用该接口。</li></ul>
	MerchantId *string `json:"MerchantId,omitnil,omitempty" name:"MerchantId"`

	// <p>身份标识。</p><ul><li>未使用OCR服务时，必须传入。</li><li>规则：a-z，A-Z，0-9组合。</li><li>最长长度32位。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>未使用OCR服务时，必须传入。</li><li>最长长度32位。</li><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>透传字段，在获取验证结果时返回。</p><ul><li>最长长度1024位。</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>小程序模式配置，包括如何传入姓名身份证的配置，以及是否使用意愿核身。</p>
	Config *GetEidTokenConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>用户从Url中进入核身认证结束后重定向的回调链接地址。</p><ul><li>最长长度1024位。</li><li>EidToken会在该链接的query参数中。</li></ul>
	RedirectUrl *string `json:"RedirectUrl,omitnil,omitempty" name:"RedirectUrl"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type GetEidTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>EID商户ID。</p><ul><li>商户ID通过人脸核身控制台<a href="https://console.cloud.tencent.com/faceid/access">自助接入</a>申请。</li><li>商户ID与您通过腾讯云人脸核身控制台完成自助接入时所使用的腾讯云账号绑定。</li><li>必须使用申请该商户ID时登录的腾讯云账号所对应的腾讯云API密钥调用该接口。</li></ul>
	MerchantId *string `json:"MerchantId,omitnil,omitempty" name:"MerchantId"`

	// <p>身份标识。</p><ul><li>未使用OCR服务时，必须传入。</li><li>规则：a-z，A-Z，0-9组合。</li><li>最长长度32位。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>未使用OCR服务时，必须传入。</li><li>最长长度32位。</li><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>透传字段，在获取验证结果时返回。</p><ul><li>最长长度1024位。</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>小程序模式配置，包括如何传入姓名身份证的配置，以及是否使用意愿核身。</p>
	Config *GetEidTokenConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>用户从Url中进入核身认证结束后重定向的回调链接地址。</p><ul><li>最长长度1024位。</li><li>EidToken会在该链接的query参数中。</li></ul>
	RedirectUrl *string `json:"RedirectUrl,omitnil,omitempty" name:"RedirectUrl"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *GetEidTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetEidTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MerchantId")
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Extra")
	delete(f, "Config")
	delete(f, "RedirectUrl")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetEidTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetEidTokenResponseParams struct {
	// <p>一次核身流程的标识。</p><ul><li>有效时间为600秒。</li><li>完成核身后，可用该标识获取验证结果信息。</li></ul>
	EidToken *string `json:"EidToken,omitnil,omitempty" name:"EidToken"`

	// <p>发起核身流程的URL。</p><ul><li>用于H5场景核身。</li></ul>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetEidTokenResponse struct {
	*tchttp.BaseResponse
	Response *GetEidTokenResponseParams `json:"Response"`
}

func (r *GetEidTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetEidTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdResultRequestParams struct {
	// <p>SDK人脸核身流程的标识。</p><ul><li>调用<a href="https://cloud.tencent.com/document/product/1007/49198">GetFaceIdToken</a>接口时生成。</li></ul>
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`

	// <p>是否需要拉取视频。</p><ul><li>默认false：不需要。</li></ul>
	IsNeedVideo *bool `json:"IsNeedVideo,omitnil,omitempty" name:"IsNeedVideo"`

	// <p>是否需要拉取截帧。</p><ul><li>默认false：不需要。</li></ul>
	IsNeedBestFrame *bool `json:"IsNeedBestFrame,omitnil,omitempty" name:"IsNeedBestFrame"`

	// <p>是否对回包整体进行加密。</p>
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// <p>是否需要对返回中的敏感信息进行加密。<br>只需指定加密算法Algorithm即可，其余字段传入默认值。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type GetFaceIdResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>SDK人脸核身流程的标识。</p><ul><li>调用<a href="https://cloud.tencent.com/document/product/1007/49198">GetFaceIdToken</a>接口时生成。</li></ul>
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`

	// <p>是否需要拉取视频。</p><ul><li>默认false：不需要。</li></ul>
	IsNeedVideo *bool `json:"IsNeedVideo,omitnil,omitempty" name:"IsNeedVideo"`

	// <p>是否需要拉取截帧。</p><ul><li>默认false：不需要。</li></ul>
	IsNeedBestFrame *bool `json:"IsNeedBestFrame,omitnil,omitempty" name:"IsNeedBestFrame"`

	// <p>是否对回包整体进行加密。</p>
	IsEncryptResponse *bool `json:"IsEncryptResponse,omitnil,omitempty" name:"IsEncryptResponse"`

	// <p>是否需要对返回中的敏感信息进行加密。<br>只需指定加密算法Algorithm即可，其余字段传入默认值。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *GetFaceIdResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FaceIdToken")
	delete(f, "IsNeedVideo")
	delete(f, "IsNeedBestFrame")
	delete(f, "IsEncryptResponse")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFaceIdResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdResultResponseParams struct {
	// <p>身份证。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>业务核验结果。</p><ul><li>参考：https://cloud.tencent.com/document/product/1007/47912。</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务核验描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>相似度。</p><ul><li>取值：0-100。</li><li>数值越大相似度越高。</li></ul>
	Similarity *float64 `json:"Similarity,omitnil,omitempty" name:"Similarity"`

	// <p>用户核验的视频base64。</p><ul><li>如果选择了使用cos，返回完整cos地址，如https://bucket.cos.ap-guangzhou.myqcloud.com/objectKey。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VideoBase64 *string `json:"VideoBase64,omitnil,omitempty" name:"VideoBase64"`

	// <p>用户核验视频的截帧base64。</p><ul><li>如果选择了使用cos，返回完整cos地址如https://bucket.cos.ap-guangzhou.myqcloud.com/objectKey。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrameBase64 *string `json:"BestFrameBase64,omitnil,omitempty" name:"BestFrameBase64"`

	// <p>获取token时透传的信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>plus版：描述当前请求所在设备的风险标签。</p><ul><li>详情如下：<br>01-设备疑似被Root/设备疑似越狱。<br>02-设备疑似被注入。<br>03-设备疑似为模拟器。<br>04-设备疑似存在风险操作。<br>05-摄像头疑似被劫持。<br>06-疑似黑产设备。<br>null-无设备风险。</li><li>增强版：此字段不生效，默认为null。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceInfoTag *string `json:"DeviceInfoTag,omitnil,omitempty" name:"DeviceInfoTag"`

	// <p>行为风险标签。</p><ul><li>仅错误码返回1007（设备疑似被劫持）时返回风险标签。</li><li>标签说明：<br>02：攻击风险</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RiskInfoTag *string `json:"RiskInfoTag,omitnil,omitempty" name:"RiskInfoTag"`

	// <p>plus版：描述当前请求活体阶段被拒绝的详细原因。</p><ul><li>详情如下：<br>01-用户全程闭眼。<br>02-用户未完成指定动作。<br>03-疑似翻拍攻击。<br>04-疑似合成图片。<br>05-疑似合成视频。<br>06-疑似合成动作。<br>07-疑似黑产模板。<br>08-疑似存在水印。<br>09-反光校验未通过。<br>10-最佳帧校验未通过。<br>11-人脸质量过差。<br>12-人脸距离不匹配。<br>13-疑似对抗样本攻击。<br>null-无。</li><li>增强版：此字段不生效，默认为null。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LivenessInfoTag *string `json:"LivenessInfoTag,omitnil,omitempty" name:"LivenessInfoTag"`

	// <p>plus版：描述当前请求所在设备的风险等级，共4级。</p><ul><li>详情如下：<br>1 - 安全。<br>2 - 低风险。<br>3 - 中风险。<br>4 - 高危。<br>null - 未获取到风险等级。</li><li>增强版：此字段不生效，默认为null。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceInfoLevel *string `json:"DeviceInfoLevel,omitnil,omitempty" name:"DeviceInfoLevel"`

	// <p>敏感数据加密信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>加密后的数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EncryptedBody *string `json:"EncryptedBody,omitnil,omitempty" name:"EncryptedBody"`

	// <p>用户核验的身份证人像页base64</p>
	IdCardFrontBase64 *string `json:"IdCardFrontBase64,omitnil,omitempty" name:"IdCardFrontBase64"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFaceIdResultResponse struct {
	*tchttp.BaseResponse
	Response *GetFaceIdResultResponseParams `json:"Response"`
}

func (r *GetFaceIdResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdRiskInfoRequestParams struct {
	// SDK人脸核身流程的标识，调用[GetFaceidRiskInfoToken](https://cloud.tencent.com/document/product/1007/104581)接口时生成。
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`
}

type GetFaceIdRiskInfoRequest struct {
	*tchttp.BaseRequest
	
	// SDK人脸核身流程的标识，调用[GetFaceidRiskInfoToken](https://cloud.tencent.com/document/product/1007/104581)接口时生成。
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`
}

func (r *GetFaceIdRiskInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdRiskInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FaceIdToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFaceIdRiskInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdRiskInfoResponseParams struct {
	// 描述当前请求所在设备的风险标签
	// - 详情如下：
	// 01-设备疑似被Root/设备疑似越狱。
	// 02-设备疑似被注入。
	// 03-设备疑似为模拟器。
	// 04-设备疑似存在风险操作。
	// 05-摄像头疑似被劫持。
	// 06-疑似黑产设备。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceInfoTag *string `json:"DeviceInfoTag,omitnil,omitempty" name:"DeviceInfoTag"`

	// 描述当前请求所在设备的风险等级，共4级。
	// - 详情如下：
	//  1 - 低风险。
	//  2 - 中风险。
	//  3 - 高风险。
	//  4 - 攻击。 
	// -1表示未获取到风险等级。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceInfoLevel *int64 `json:"DeviceInfoLevel,omitnil,omitempty" name:"DeviceInfoLevel"`

	// 设备id标识。
	// 注意：此字段可能返回 null，表示取不到有效值。
	OpenId *string `json:"OpenId,omitnil,omitempty" name:"OpenId"`

	// 描述当前请求所在设备的相机指纹风险等级，共4级。
	// - 详情如下：
	//  1 - 低风险。
	//  2 - 中风险。
	//  3 - 高风险。
	//  4 - 攻击。
	//  -1表示未获取到风险等级。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CameraInfoLevel *int64 `json:"CameraInfoLevel,omitnil,omitempty" name:"CameraInfoLevel"`

	// 描述当前请求所在设备的相机指纹风险标签。
	// 
	// - 详情如下：
	//  01-设备疑似被Root/设备疑似越狱。
	//  02-设备疑似被注入。
	//  03-设备疑似为模拟器。
	//  04-设备疑似存在风险操作。
	//  05-摄像头疑似被劫持。
	//  06-疑似黑产设备。
	//  空表示没有相机指纹风险。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CameraInfoTag *string `json:"CameraInfoTag,omitnil,omitempty" name:"CameraInfoTag"`

	// 获取token时透传的信息。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFaceIdRiskInfoResponse struct {
	*tchttp.BaseResponse
	Response *GetFaceIdRiskInfoResponseParams `json:"Response"`
}

func (r *GetFaceIdRiskInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdRiskInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdTokenRequestParams struct {
	// <p>比对库。</p><ul><li>取值范围：<br>LOCAL：本地上传照片。<br>BUSINESS：商业库。</li></ul>
	CompareLib *string `json:"CompareLib,omitnil,omitempty" name:"CompareLib"`

	// <p>身份证。</p><ul><li>CompareLib为商业库时必传。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>CompareLib为商业库时必传。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>图片的Base64。</p><ul><li>CompareLib为上传照片比对时必传。</li><li>Base64后图片最大8MB。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>SDK中生成的Meta字符串。</p>
	Meta *string `json:"Meta,omitnil,omitempty" name:"Meta"`

	// <p>透传参数。</p><ul><li>1000长度字符串</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>是否使用cos桶。</p><ul><li>默认为false。</li><li>设置该参数为true后，核身过程中的视频图片将会存储在人脸核身控制台授权cos的bucket中，拉取结果时会返回对应资源完整cos地址。</li><li>开通地址见https://console.cloud.tencent.com/faceid/cos</li><li>【注意】选择该参数为true后将不返回base64数据，请根据接入情况谨慎修改。</li></ul>
	UseCos *bool `json:"UseCos,omitnil,omitempty" name:"UseCos"`

	// <p>敏感数据加密信息。对传入信息（姓名、身份证号、自传照片）有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用于细分客户使用场景。</p><ul><li>申请开通服务后，可以在腾讯云慧眼人脸核身控制台（https://console.cloud.tencent.com/faceid） 自助接入里面创建，审核通过后即可调用。</li><li>如有疑问，请添加腾讯云人脸核身小助手进行咨询。</li></ul>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>SDK和用户设备的元信息。该字段的值由HuiYan SDK以JSON字符串格式返回。  说明：不要修改返回值，直接传递即可。</p>
	MetaData *string `json:"MetaData,omitnil,omitempty" name:"MetaData"`
}

type GetFaceIdTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>比对库。</p><ul><li>取值范围：<br>LOCAL：本地上传照片。<br>BUSINESS：商业库。</li></ul>
	CompareLib *string `json:"CompareLib,omitnil,omitempty" name:"CompareLib"`

	// <p>身份证。</p><ul><li>CompareLib为商业库时必传。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>CompareLib为商业库时必传。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>图片的Base64。</p><ul><li>CompareLib为上传照片比对时必传。</li><li>Base64后图片最大8MB。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>SDK中生成的Meta字符串。</p>
	Meta *string `json:"Meta,omitnil,omitempty" name:"Meta"`

	// <p>透传参数。</p><ul><li>1000长度字符串</li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>是否使用cos桶。</p><ul><li>默认为false。</li><li>设置该参数为true后，核身过程中的视频图片将会存储在人脸核身控制台授权cos的bucket中，拉取结果时会返回对应资源完整cos地址。</li><li>开通地址见https://console.cloud.tencent.com/faceid/cos</li><li>【注意】选择该参数为true后将不返回base64数据，请根据接入情况谨慎修改。</li></ul>
	UseCos *bool `json:"UseCos,omitnil,omitempty" name:"UseCos"`

	// <p>敏感数据加密信息。对传入信息（姓名、身份证号、自传照片）有加密需求的用户可使用此参数，详情请点击左侧链接。</p>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>用于细分客户使用场景。</p><ul><li>申请开通服务后，可以在腾讯云慧眼人脸核身控制台（https://console.cloud.tencent.com/faceid） 自助接入里面创建，审核通过后即可调用。</li><li>如有疑问，请添加腾讯云人脸核身小助手进行咨询。</li></ul>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>SDK和用户设备的元信息。该字段的值由HuiYan SDK以JSON字符串格式返回。  说明：不要修改返回值，直接传递即可。</p>
	MetaData *string `json:"MetaData,omitnil,omitempty" name:"MetaData"`
}

func (r *GetFaceIdTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CompareLib")
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "ImageBase64")
	delete(f, "Meta")
	delete(f, "Extra")
	delete(f, "UseCos")
	delete(f, "Encryption")
	delete(f, "RuleId")
	delete(f, "MetaData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFaceIdTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceIdTokenResponseParams struct {
	// <p>token值。- 有效期 10分钟。- 只能完成1次核身。</p>
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`

	// <p>客户端配置信息，SDK将使用该配置进行后续操作。请将返回值原样传递给客户端SDK。</p>
	ClientConfig *string `json:"ClientConfig,omitnil,omitempty" name:"ClientConfig"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFaceIdTokenResponse struct {
	*tchttp.BaseResponse
	Response *GetFaceIdTokenResponseParams `json:"Response"`
}

func (r *GetFaceIdTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceIdTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceidRiskInfoTokenRequestParams struct {
	// SDK中生成的Meta字符串。
	Meta *string `json:"Meta,omitnil,omitempty" name:"Meta"`

	// 透传参数 1000长度字符串。
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`
}

type GetFaceidRiskInfoTokenRequest struct {
	*tchttp.BaseRequest
	
	// SDK中生成的Meta字符串。
	Meta *string `json:"Meta,omitnil,omitempty" name:"Meta"`

	// 透传参数 1000长度字符串。
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`
}

func (r *GetFaceidRiskInfoTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceidRiskInfoTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Meta")
	delete(f, "Extra")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFaceidRiskInfoTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFaceidRiskInfoTokenResponseParams struct {
	// 有效期 10分钟。只能完成1次核身。
	FaceIdToken *string `json:"FaceIdToken,omitnil,omitempty" name:"FaceIdToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFaceidRiskInfoTokenResponse struct {
	*tchttp.BaseResponse
	Response *GetFaceidRiskInfoTokenResponseParams `json:"Response"`
}

func (r *GetFaceidRiskInfoTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFaceidRiskInfoTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetLiveCodeRequestParams struct {

}

type GetLiveCodeRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetLiveCodeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetLiveCodeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetLiveCodeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetLiveCodeResponseParams struct {
	// 数字验证码。
	LiveCode *string `json:"LiveCode,omitnil,omitempty" name:"LiveCode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetLiveCodeResponse struct {
	*tchttp.BaseResponse
	Response *GetLiveCodeResponseParams `json:"Response"`
}

func (r *GetLiveCodeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetLiveCodeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNFCTokenRequestParams struct {

}

type GetNFCTokenRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetNFCTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNFCTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetNFCTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNFCTokenResponseParams struct {
	// NFCToken
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetNFCTokenResponse struct {
	*tchttp.BaseResponse
	Response *GetNFCTokenResponseParams `json:"Response"`
}

func (r *GetNFCTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNFCTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWeChatBillDetailsRequestParams struct {
	// 拉取的日期（YYYY-MM-DD）。
	// - 最大可追溯到365天前。
	// - 当天6点后才能拉取前一天的数据。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 游标。
	// - 用于分页。
	// - 取第一页时传0，取后续页面时，传入本接口响应中返回的NextCursor字段的值。
	Cursor *uint64 `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// 需要拉取账单详情业务对应的RuleId。
	// - 不传会返回所有RuleId数据。
	// - 默认为空字符串。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type GetWeChatBillDetailsRequest struct {
	*tchttp.BaseRequest
	
	// 拉取的日期（YYYY-MM-DD）。
	// - 最大可追溯到365天前。
	// - 当天6点后才能拉取前一天的数据。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 游标。
	// - 用于分页。
	// - 取第一页时传0，取后续页面时，传入本接口响应中返回的NextCursor字段的值。
	Cursor *uint64 `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// 需要拉取账单详情业务对应的RuleId。
	// - 不传会返回所有RuleId数据。
	// - 默认为空字符串。
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *GetWeChatBillDetailsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWeChatBillDetailsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Date")
	delete(f, "Cursor")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWeChatBillDetailsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWeChatBillDetailsResponseParams struct {
	// 是否还有下一页。
	// - 该字段为true时，需要将NextCursor的值作为入参Cursor继续调用本接口。
	HasNextPage *bool `json:"HasNextPage,omitnil,omitempty" name:"HasNextPage"`

	// 下一页的游标，用于分页。
	NextCursor *uint64 `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// 数据。
	WeChatBillDetails []*WeChatBillDetail `json:"WeChatBillDetails,omitnil,omitempty" name:"WeChatBillDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWeChatBillDetailsResponse struct {
	*tchttp.BaseResponse
	Response *GetWeChatBillDetailsResponseParams `json:"Response"`
}

func (r *GetWeChatBillDetailsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWeChatBillDetailsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWxNFCResultRequestParams struct {
	// <p>前端 NFC SDK返回的唯一标识ID</p>
	NFCToken *string `json:"NFCToken,omitnil,omitempty" name:"NFCToken"`
}

type GetWxNFCResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>前端 NFC SDK返回的唯一标识ID</p>
	NFCToken *string `json:"NFCToken,omitnil,omitempty" name:"NFCToken"`
}

func (r *GetWxNFCResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWxNFCResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NFCToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetWxNFCResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetWxNFCResultResponseParams struct {
	// <p>NFC计费结果码，NFC识读成功一次则计费一次（同一个NFC请求重复拉取结果不会重复计费）。计费结果码取值范围：<br>  0：识读成功，计费<br>-1：识读失败，不计费</p>
	ResultCode *string `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>身份证号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// <p>姓名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证件中的人像照片</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Picture *string `json:"Picture,omitnil,omitempty" name:"Picture"`

	// <p>身份类证件正面照片（人像面）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdCardFrontImg *string `json:"IdCardFrontImg,omitnil,omitempty" name:"IdCardFrontImg"`

	// <p>身份类证件背面照片（国徽面）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdCardBackImg *string `json:"IdCardBackImg,omitnil,omitempty" name:"IdCardBackImg"`

	// <p>出生日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BirthDate *string `json:"BirthDate,omitnil,omitempty" name:"BirthDate"`

	// <p>有效期起始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>有效期结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>住址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>民族</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// <p>性别</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>证件类型</p><p>枚举值：</p><ul><li>01： 身份证</li><li>03： 中国护照</li><li>06： 港澳通行证</li><li>07： 台胞证</li><li>08： 外国护照</li><li>13： 外国人永久居留证</li><li>14： 港澳台居民居住证</li><li>15： 回乡证</li><li>16： 大陆居民来往台湾通行证</li><li>99： 其他证件</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdType *string `json:"IdType,omitnil,omitempty" name:"IdType"`

	// <p>英文姓名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnName *string `json:"EnName,omitnil,omitempty" name:"EnName"`

	// <p>签发机关</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SigningOrganization *string `json:"SigningOrganization,omitnil,omitempty" name:"SigningOrganization"`

	// <p>港澳台居民居住证，通行证号码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OtherIdNum *string `json:"OtherIdNum,omitnil,omitempty" name:"OtherIdNum"`

	// <p>旅行证件国籍</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// <p>旅行证件机读区第二行 29~42 位</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PersonalNumber *string `json:"PersonalNumber,omitnil,omitempty" name:"PersonalNumber"`

	// <p>证件的验真结果</p><ul><li>JSON格式如下： {&quot;result_issuer &quot;:&quot;签发者证书合法性验证结果 &quot;,&quot;result_paper&quot;:&quot;证件安全对象合法性验证结果 &quot;,&quot;result_data&quot; :&quot;防数据篡改验证结果 &quot;,&quot;result_chip&quot; :&quot;防证书件芯片被复制验证结果&quot;} 。 - 取值范围： 0:验证通过，1: 验证不通过，2: 未验证，3:部分通过，当4项核验结果都为0时，表示证件为真。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckMRTD *string `json:"CheckMRTD,omitnil,omitempty" name:"CheckMRTD"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetWxNFCResultResponse struct {
	*tchttp.BaseResponse
	Response *GetWxNFCResultResponseParams `json:"Response"`
}

func (r *GetWxNFCResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetWxNFCResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IdCardOCRVerificationRequestParams struct {
	// <p>身份证号。</p><ul><li>姓名和身份证号、ImageBase64、ImageUrl三者必须提供其中之一。</li><li>若都提供了，则按照姓名和身份证号&gt;ImageBase64&gt;ImageUrl的优先级使用参数。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>身份证人像面的 Base64 值。</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经Base64编码后不超过 3M。请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>身份证人像面的 Url 地址。- 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。- 支持的图片大小：所下载图片经 Base64 编码后不超过 3M。图片下载时间不超过 3 秒。- 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。- 非腾讯云COS的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>告警配置。</p><ul><li>仅当使用ImageBase64或者ImageUrl时，告警配置生效</li><li>以下可选字段均为bool 类型，默认false。<ul><li>CopyWarn，复印件告警。</li><li>BorderCheckWarn，边框和框内遮挡告警。</li><li>ReshootWarn，翻拍告警。</li><li>DetectPsWarn，PS检测告警（疑似存在PS痕迹）。</li><li>TempIdWarn，临时身份证告警。</li><li>Quality，图片质量告警（评价图片模糊程度）。</li></ul></li><li>SDK 设置方式参考：Config = Json.stringify({&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true})。</li><li>API 3.0 Explorer 设置方式参考：Config = {&quot;CopyWarn&quot;:true,&quot;Quality&quot;:true}。</li></ul>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`
}

type IdCardOCRVerificationRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p><ul><li>姓名和身份证号、ImageBase64、ImageUrl三者必须提供其中之一。</li><li>若都提供了，则按照姓名和身份证号&gt;ImageBase64&gt;ImageUrl的优先级使用参数。</li></ul>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>身份证人像面的 Base64 值。</p><ul><li>支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。</li><li>支持的图片大小：所下载图片经Base64编码后不超过 3M。请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>身份证人像面的 Url 地址。- 支持的图片格式：PNG、JPG、JPEG，暂不支持 GIF 格式。- 支持的图片大小：所下载图片经 Base64 编码后不超过 3M。图片下载时间不超过 3 秒。- 图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。- 非腾讯云COS的 Url 速度和稳定性可能受一定影响。</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>告警配置。</p><ul><li>仅当使用ImageBase64或者ImageUrl时，告警配置生效</li><li>以下可选字段均为bool 类型，默认false。<ul><li>CopyWarn，复印件告警。</li><li>BorderCheckWarn，边框和框内遮挡告警。</li><li>ReshootWarn，翻拍告警。</li><li>DetectPsWarn，PS检测告警（疑似存在PS痕迹）。</li><li>TempIdWarn，临时身份证告警。</li><li>Quality，图片质量告警（评价图片模糊程度）。</li></ul></li><li>SDK 设置方式参考：Config = Json.stringify({&quot;CopyWarn&quot;:true,&quot;ReshootWarn&quot;:true})。</li><li>API 3.0 Explorer 设置方式参考：Config = {&quot;CopyWarn&quot;:true,&quot;Quality&quot;:true}。</li></ul>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`
}

func (r *IdCardOCRVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IdCardOCRVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "Encryption")
	delete(f, "Config")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IdCardOCRVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IdCardOCRVerificationResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li>收费结果码：<br>0: 姓名和身份证号一致。<br>-1: 姓名和身份证号不一致。</li><li>不收费结果码：<br>-2: 非法身份证号（长度、校验位等不正确）。<br>-3: 非法姓名（长度、格式等不正确）。<br>-4: 证件库服务异常。<br>-5: 证件库中无此身份证记录。<br>-6: 权威比对系统升级中，请稍后再试。<br>-7: 认证次数超过当日限制。</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>用于验证的姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用于验证的身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>OCR得到的性别。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// <p>OCR得到的民族。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// <p>OCR得到的生日。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Birth *string `json:"Birth,omitnil,omitempty" name:"Birth"`

	// <p>OCR得到的地址。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>身份证头像照片的base64编码</p>
	Portrait *string `json:"Portrait,omitnil,omitempty" name:"Portrait"`

	// <p>告警信息。</p><ul><li>Code 告警码列表和释义：<br>  &#39;-9101&#39;：身份证边框不完整告警。<br>  &#39;-9102&#39;：身份证复印件告警。<br>  &#39;-9103&#39;：身份证翻拍告警。<br>  &#39;-9105&#39;：身份证框内遮挡告警。&#39;<br>  &#39;-9104&#39;：临时身份证告警。<br>  &#39;-9106&#39;：身份证 PS 告警（疑似存在PS痕迹）。<br>  &#39;-9107&#39;：身份证反光告警。<br>  &#39;-9108&#39;：身份证复印件告警（仅黑白复印件）。<br>  &#39;-9109&#39;：身份证有效日期不合法告警。<br>  &#39;-8001&#39;：图片模糊告警。</li><li>多个会用“|” 隔开，如 &quot;-9101|-9106|-9104&quot;。</li></ul>
	Warnings *string `json:"Warnings,omitnil,omitempty" name:"Warnings"`

	// <p>图片质量分数。</p><ul><li>当请求Config中配置图片模糊告警该参数才有意义。</li><li><ul><li>取值范围（0～100），目前默认阈值是50分，低于50分会触发模糊告警。</li></ul></li></ul>
	Quality *float64 `json:"Quality,omitnil,omitempty" name:"Quality"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IdCardOCRVerificationResponse struct {
	*tchttp.BaseResponse
	Response *IdCardOCRVerificationResponseParams `json:"Response"`
}

func (r *IdCardOCRVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IdCardOCRVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IdCardVerificationRequestParams struct {
	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type IdCardVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 敏感数据加密信息。
	// - 对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *IdCardVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IdCardVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IdCardVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IdCardVerificationResponseParams struct {
	// 认证结果码，收费情况如下。
	// - 收费结果码：
	// 0: 姓名和身份证号一致
	// -1: 姓名和身份证号不一致
	// 不收费结果码：
	// -2: 非法身份证号（长度、校验位等不正确）
	// -3: 非法姓名（长度、格式等不正确）
	// -4: 证件库服务异常
	// -5: 证件库中无此身份证记录
	// -6: 权威比对系统升级中，请稍后再试
	// -7: 认证次数超过当日限制
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IdCardVerificationResponse struct {
	*tchttp.BaseResponse
	Response *IdCardVerificationResponseParams `json:"Response"`
}

func (r *IdCardVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IdCardVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImageRecognitionV2RequestParams struct {
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用于人脸比对的照片，图片的Base64值；<br>Base64编码后的图片数据大小不超过3M，仅支持jpg、png格式。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>本接口不需要传递此参数。</p>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>自定义描述字段。</p><ul><li><p>用于描述调用业务信息，出参中将返回此描述字段。</p></li><li><p>每个自定义描述字段最长支持10 个字符（即 [0,10] 个字符）；不传该参数时，出参中此字段返回空字符串。</p></li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`
}

type ImageRecognitionV2Request struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用于人脸比对的照片，图片的Base64值；<br>Base64编码后的图片数据大小不超过3M，仅支持jpg、png格式。<br>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</p>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>本接口不需要传递此参数。</p>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`

	// <p>自定义描述字段。</p><ul><li><p>用于描述调用业务信息，出参中将返回此描述字段。</p></li><li><p>每个自定义描述字段最长支持10 个字符（即 [0,10] 个字符）；不传该参数时，出参中此字段返回空字符串。</p></li></ul>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`
}

func (r *ImageRecognitionV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImageRecognitionV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "ImageBase64")
	delete(f, "Optional")
	delete(f, "Encryption")
	delete(f, "Extra")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImageRecognitionV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImageRecognitionV2ResponseParams struct {
	// <p>相似度。- 取值范围 [0.00, 100.00]。- 推荐相似度大于等于70时可判断为同一人（采用固定阈值70，误通过率为万分之一，不支持调整阈值）</p>
	Sim *float64 `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>业务错误码。</p><ul><li>成功情况返回Success。</li><li>错误情况请参考下方错误码 列表中FailedOperation部分</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>调用接口中自定义的描述字段。</p>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImageRecognitionV2Response struct {
	*tchttp.BaseResponse
	Response *ImageRecognitionV2ResponseParams `json:"Response"`
}

func (r *ImageRecognitionV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImageRecognitionV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type IntentionActionConfig struct {
	// 点头确认模式下，系统语音播报使用的问题文本，问题最大长度为250个字符。
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`
}

type IntentionActionResult struct {
	// 意愿核身错误码：
	// 0: "成功"       
	// -1: "参数错误"    
	// -2: "系统异常"    
	// -101: "请保持人脸在框内"    
	// -102: "检测到多张人脸"   
	// -103: "人脸检测失败"   
	// -104: "人脸检测不完整"   
	// -105: "请勿遮挡眼睛"    
	// -106: "请勿遮挡嘴巴"     
	// -107: "请勿遮挡鼻子"     
	// -201: "人脸比对相似度低"    
	// -202: "人脸比对失败"    
	// -301: "意愿核验不通过"   
	// -800: "前端不兼容错误"    
	// -801: "用户未授权摄像头和麦克风权限"   
	// -802: "核验流程异常中断，请勿切屏或进行其他操作"   
	// -803: "用户主动关闭链接/异常断开链接"   
	// -804: "用户当前网络不稳定，请重试"  
	// -998: "系统数据异常"   
	// -999: "系统未知错误，请联系人工核实"   
	// 若在人脸核身过程失败、未进入意愿确认过程，则该参数返回为空，请参考人脸核身错误码结果（DetectInfoText.ErrCode)
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinalResultDetailCode *int64 `json:"FinalResultDetailCode,omitnil,omitempty" name:"FinalResultDetailCode"`

	// 意愿核身错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinalResultMessage *string `json:"FinalResultMessage,omitnil,omitempty" name:"FinalResultMessage"`

	// 意愿核身结果详细数据，与每段点头确认过程一一对应
	// 注意：此字段可能返回 null，表示取不到有效值。
	Details []*IntentionActionResultDetail `json:"Details,omitnil,omitempty" name:"Details"`
}

type IntentionActionResultDetail struct {
	// 视频base64编码（其中包含全程提示文本和点头音频，mp4格式）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Video *string `json:"Video,omitnil,omitempty" name:"Video"`

	// 屏幕截图base64编码列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScreenShot []*string `json:"ScreenShot,omitnil,omitempty" name:"ScreenShot"`
}

type IntentionQuestion struct {
	// 当选择语音问答模式时，系统自动播报的问题文本。
	// - 最大长度为250个字符。
	Question *string `json:"Question,omitnil,omitempty" name:"Question"`

	// 当选择语音问答模式时，用于判断用户回答是否通过的标准答案列表。
	// - 传入后可自动判断用户回答文本是否在标准文本列表中。
	// - 列表长度最大为50，单个答案长度限制10个字符。
	Answers []*string `json:"Answers,omitnil,omitempty" name:"Answers"`
}

type IntentionQuestionResult struct {
	// <p>意愿核身错误码。<br>-取值范围：<br>0: &quot;成功&quot;<br>-1: &quot;参数错误&quot;<br>-2: &quot;系统异常&quot;<br>-101: &quot;请保持人脸在框内&quot;<br>-102: &quot;检测到多张人脸&quot;<br>-103: &quot;人脸检测失败&quot;<br>-104: &quot;人脸检测不完整&quot;<br>-105: &quot;请勿遮挡眼睛&quot;<br>-106: &quot;请勿遮挡嘴巴&quot;<br>-107: &quot;请勿遮挡鼻子&quot;<br>-201: &quot;人脸比对相似度低&quot;<br>-202: &quot;人脸比对失败&quot;<br>-301: &quot;意愿核验不通过&quot;<br>-302: &quot;用户回答阶段未检测到张嘴动作&quot;<br>-303: &quot;在规定时间内未识别到用户的有效朗读语音，语音核验项未通过&quot;<br>-304: &quot;在规定时间内未识别到用户的点头动作，动作核验项未通过&quot;<br>-800: &quot;前端不兼容错误&quot;<br>-801: &quot;用户未授权摄像头和麦克风权限&quot;<br>-802: &quot;核验流程异常中断，请勿切屏或进行其他操作&quot;<br>-803: &quot;用户主动关闭链接 / 异常断开链接&quot;<br>-804: &quot;用户当前网络不稳定，请重试&quot;<br>-810: &quot;核身过程中与服务端的通信连接被非正常关闭，本次核身未完成&quot;<br>-811: &quot;与服务端建立或维持通信连接时发生错误，本次核身未能进行&quot;<br>-812: &quot;核身页面在初始化通信连接阶段发生异常，核身流程未能启动&quot;<br>-813: &quot;视频核身链路的通信通道初始化失败，核身流程未能启动&quot;<br>-814: &quot;视频核身链路的通信通道发生传输错误，本次核身中断&quot;<br>-815: &quot;视频核身链路的通信通道被非正常关闭，本次核身中断&quot;<br>-820: &quot;进入视频核身房间失败，未能建立音视频链路，本次核身未开始&quot;<br>-821: &quot;本地摄像头或麦克风采集与推流失败，核身所需音视频未能上传&quot;<br>-822: &quot;音视频服务请求失败或超时，本次核身中断&quot;<br>-823: &quot;核身会话中的对端已退出或会话被关闭，本次核身提前结束&quot;<br>-824: &quot;本地视频采集在核身过程中暂停或停止，核身画面中断&quot;<br>-830: &quot;音视频核身组件加载失败，核身页面不具备视频核身能力&quot;<br>-831: &quot;核身页面处理服务端下发消息时发生异常，核身流程未能继续&quot;<br>-910: &quot;发起视频录制后，录制未在规定时间内成功启动，本次核身未生成录制视频&quot;<br>-911: &quot;视频录制在进行中被中断，录制未完整结束，本次核身缺少完整的录制视频&quot;<br>-912: &quot;视频录制已完成，但在上传保存环节失败，录制文件未成功入库&quot;<br>-920: &quot;麦克风音频通道未在规定时间内建立成功，本次核身无法采集用户语音&quot;<br>-930: &quot;语音识别服务未能启动，本次核身的语音核验环节未开始执行&quot;<br>-931: &quot;语音识别过程中出现异常，未能得到有效的语音识别结果&quot;<br>-950: &quot;动作核验流程初始化失败，本次核身未进入动作校验环节&quot;<br>-998: &quot;系统数据异常&quot;<br>-999: &quot;系统未知错误，请联系人工核实&quot;</p><ul><li>若在人脸核身过程失败、未进入意愿确认过程，则该参数返回为空，请参考人脸核身错误码结果（DetectInfoText.ErrCode)</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinalResultDetailCode *int64 `json:"FinalResultDetailCode,omitnil,omitempty" name:"FinalResultDetailCode"`

	// <p>意愿核身错误信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinalResultMessage *string `json:"FinalResultMessage,omitnil,omitempty" name:"FinalResultMessage"`

	// <p>视频base64。</p><ul><li>其中包含全程问题和回答音频，mp4格式。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Video *string `json:"Video,omitnil,omitempty" name:"Video"`

	// <p>屏幕截图base64列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScreenShot []*string `json:"ScreenShot,omitnil,omitempty" name:"ScreenShot"`

	// <p>和答案匹配结果列表。</p><ul><li>取值范围（0：成功；-1：不匹配）</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultCode []*string `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>回答问题语音识别结果列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsrResult []*string `json:"AsrResult,omitnil,omitempty" name:"AsrResult"`

	// <p>答案录音音频。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Audios []*string `json:"Audios,omitnil,omitempty" name:"Audios"`

	// <p>意愿核身最终结果。</p><ul><li>取值范围：<br>0：认证通过。<br>-1：认证未通过。<br>-2：浏览器内核不兼容，无法进行意愿校验。</li><li>建议使用“FinalResultDetailCode”参数获取详细的错误码信息。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FinalResultCode *string `json:"FinalResultCode,omitnil,omitempty" name:"FinalResultCode"`
}

type IntentionVerifyData struct {
	// <p>意愿确认环节中录制的视频（base64）。</p><ul><li>若不存在则为空字符串。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionVerifyVideo *string `json:"IntentionVerifyVideo,omitnil,omitempty" name:"IntentionVerifyVideo"`

	// <p>意愿确认环节中用户语音转文字的识别结果。</p><ul><li>若不存在则为空字符串。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsrResult *string `json:"AsrResult,omitnil,omitempty" name:"AsrResult"`

	// <p>意愿确认环节（朗读模式）的结果码。取值范围：<br>0: &quot;成功&quot;<br>-1: &quot;系统异常&quot;<br>-2: &quot;参数错误&quot;<br>-3:&quot;业务繁忙，请重试&quot;<br>-4：&quot;后端服务异常，请重试&quot;<br>-5：&quot;后端服务进房异常，请重试&quot;<br>-6：&quot;后端服务录制异常，请重试&quot;<br>-7：&quot;文件存储异常，请重试&quot;<br>-8：&quot;后端服务重复进房，请重试&quot;<br>-9：&quot;实时视频流异常，请重试&quot;<br>-10：&quot;语音识别失败，请重试&quot;<br>-11：&quot;流程已中断，请重试&quot;<br>-12：&quot;流程未完成，请重试&quot;<br>-13：&quot;token校验不通过，请重试&quot;<br>-14：&quot;流程已结束&quot;<br>-15:&quot;超过预设重试次数&quot;<br>-16:&quot;系统未知错误，请联系人工核实&quot;<br>-17:&quot;未检测到用户声音&quot;<br>3001:&quot;请保持人脸在框内&quot;<br>3002:&quot;检测到多张人脸&quot;<br>3003:&quot;人脸检测失败&quot;<br>3011:&quot;人脸比对相似度低&quot;<br>3012:&quot;人脸比对失败&quot;<br>-800: &quot;前端不兼容错误&quot;<br>-801: &quot;用户未授权摄像头和麦克风权限&quot;<br>-802: &quot;核验流程异常中断，请勿切屏或进行其他操作&quot;<br>-803: &quot;用户主动关闭链接/异常断开链接&quot;</p><p>说明：若在人脸核身过程失败、未进入意愿确认过程，则该参数返回为空，请参考人脸核身错误码结果（DetectInfoText.ErrCode）注意：此字段可能返回 null，表示取不到有效值。<br>示例值：0</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCode *int64 `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>意愿确认环节的结果信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// <p>意愿确认环节中录制视频的最佳帧（base64）。</p><ul><li>若不存在则为空字符串。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionVerifyBestFrame *string `json:"IntentionVerifyBestFrame,omitnil,omitempty" name:"IntentionVerifyBestFrame"`

	// <p>本次流程用户语音与传入文本比对的相似度分值，取值范围 [0.00, 100.00]。只有配置了相似度阈值后才进行语音校验并返回相似度分值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: AsrResultSimilarity is deprecated.
	AsrResultSimilarity *string `json:"AsrResultSimilarity,omitnil,omitempty" name:"AsrResultSimilarity"`

	// <p>意愿确认环节中录制的音频（base64）。</p><ul><li>若不存在则为空字符串。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentionVerifyAudio *string `json:"IntentionVerifyAudio,omitnil,omitempty" name:"IntentionVerifyAudio"`
}

// Predefined struct for user
type LivenessCompareRequestParams struct {
	// <p>活体检测类型。</p><ul><li>取值：LIP/ACTION/SILENT。</li><li>LIP为数字模式，ACTION为动作模式，SILENT为静默模式，三种模式选择一种传入。</li></ul>
	LivenessType *string `json:"LivenessType,omitnil,omitempty" name:"LivenessType"`

	// <p>用于人脸比对的照片的Base64值。</p><ul><li>Base64编码后的图片数据大小不超过3M，仅支持jpg、png格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageBase64。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>用于人脸比对照片的URL地址。</p><ul><li>图片下载后经Base64编码后的数据大小不超过3M，仅支持jpg、png格式。</li><li>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageBase64。</li><li>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>验证数据。</p><ul><li>数字模式传参：传数字验证码，验证码需先调用<a href="https://cloud.tencent.com/document/product/1007/31821">获取数字验证码接口</a>得到；</li><li>动作模式传参：传动作顺序，动作顺序需先调用<a href="https://cloud.tencent.com/document/product/1007/31822">获取动作顺序接口</a>得到；</li><li>静默模式传参：空。</li></ul>
	ValidateData *string `json:"ValidateData,omitnil,omitempty" name:"ValidateData"`

	// <p>额外配置，传入JSON字符串。</p><ul><li>格式如下：<br>{<br>&quot;BestFrameNum&quot;: 2  //需要返回多张最佳截图，取值范围2-10<br>}</li></ul>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>用于活体检测的视频，视频的Base64值。</p><ul><li>Base64编码后的大小不超过8M，支持mp4、avi、flv格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li></ul>
	VideoBase64 *string `json:"VideoBase64,omitnil,omitempty" name:"VideoBase64"`

	// <p>用于活体检测的视频Url 地址。</p><ul><li>视频下载后经Base64编码后不超过 8M，视频下载耗时不超过4S，支持mp4、avi、flv格式。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li><li>建议视频存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议视频存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`
}

type LivenessCompareRequest struct {
	*tchttp.BaseRequest
	
	// <p>活体检测类型。</p><ul><li>取值：LIP/ACTION/SILENT。</li><li>LIP为数字模式，ACTION为动作模式，SILENT为静默模式，三种模式选择一种传入。</li></ul>
	LivenessType *string `json:"LivenessType,omitnil,omitempty" name:"LivenessType"`

	// <p>用于人脸比对的照片的Base64值。</p><ul><li>Base64编码后的图片数据大小不超过3M，仅支持jpg、png格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageBase64。</li></ul>
	ImageBase64 *string `json:"ImageBase64,omitnil,omitempty" name:"ImageBase64"`

	// <p>用于人脸比对照片的URL地址。</p><ul><li>图片下载后经Base64编码后的数据大小不超过3M，仅支持jpg、png格式。</li><li>图片的 ImageUrl、ImageBase64 必须提供一个，如果都提供，只使用 ImageBase64。</li><li>图片存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议图片存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>验证数据。</p><ul><li>数字模式传参：传数字验证码，验证码需先调用<a href="https://cloud.tencent.com/document/product/1007/31821">获取数字验证码接口</a>得到；</li><li>动作模式传参：传动作顺序，动作顺序需先调用<a href="https://cloud.tencent.com/document/product/1007/31822">获取动作顺序接口</a>得到；</li><li>静默模式传参：空。</li></ul>
	ValidateData *string `json:"ValidateData,omitnil,omitempty" name:"ValidateData"`

	// <p>额外配置，传入JSON字符串。</p><ul><li>格式如下：<br>{<br>&quot;BestFrameNum&quot;: 2  //需要返回多张最佳截图，取值范围2-10<br>}</li></ul>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>用于活体检测的视频，视频的Base64值。</p><ul><li>Base64编码后的大小不超过8M，支持mp4、avi、flv格式。</li><li>请使用标准的Base64编码方式(带=补位)，编码规范参考RFC4648。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li></ul>
	VideoBase64 *string `json:"VideoBase64,omitnil,omitempty" name:"VideoBase64"`

	// <p>用于活体检测的视频Url 地址。</p><ul><li>视频下载后经Base64编码后不超过 8M，视频下载耗时不超过4S，支持mp4、avi、flv格式。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li><li>建议视频存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议视频存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`
}

func (r *LivenessCompareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LivenessCompareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LivenessType")
	delete(f, "ImageBase64")
	delete(f, "ImageUrl")
	delete(f, "ValidateData")
	delete(f, "Optional")
	delete(f, "VideoBase64")
	delete(f, "VideoUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "LivenessCompareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type LivenessCompareResponseParams struct {
	// <p>验证通过后的视频最佳截图照片。</p><ul><li>照片为BASE64编码后的值，jpg格式。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrameBase64 *string `json:"BestFrameBase64,omitnil,omitempty" name:"BestFrameBase64"`

	// <p>相似度。- 取值范围 [0.00, 100.00]。- 推荐相似度大于等于70时可判断为同一人（采用固定阈值70，误通过率为万分之一，不支持调整阈值）。</p>
	Sim *float64 `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>业务错误码。</p><ul><li>成功情况返回Success。</li><li>错误情况请参考下方错误码，列表中FailedOperation部分。</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>最佳截图列表。</p><ul><li>仅在配置了返回多张最佳截图时返回。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrameList []*string `json:"BestFrameList,omitnil,omitempty" name:"BestFrameList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type LivenessCompareResponse struct {
	*tchttp.BaseResponse
	Response *LivenessCompareResponseParams `json:"Response"`
}

func (r *LivenessCompareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LivenessCompareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type LivenessRecognitionRequestParams struct {
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>活体检测类型。</p><ul><li>取值：LIP/ACTION/SILENT。</li><li>LIP为数字模式，ACTION为动作模式，SILENT为静默模式，三种模式选择一种传入。</li></ul>
	LivenessType *string `json:"LivenessType,omitnil,omitempty" name:"LivenessType"`

	// <p>用于活体检测的视频，视频的BASE64值；<br>BASE64编码后的大小不超过8M，支持mp4、avi、flv格式。</p>
	VideoBase64 *string `json:"VideoBase64,omitnil,omitempty" name:"VideoBase64"`

	// <p>用于活体检测的视频Url 地址。</p><ul><li>视频下载后经Base64编码不超过 8M，视频下载耗时不超过4S，支持mp4、avi、flv格式。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li><li>建议视频存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议视频存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>验证数据。</p><ul><li>数字活体模式传参：传数字验证码，验证码需先调用<a href="https://cloud.tencent.com/document/product/1007/31821">获取数字验证码接口</a>得到；</li><li>动作活体模式传参：传动作顺序，动作顺序需先调用<a href="https://cloud.tencent.com/document/product/1007/31822">获取动作顺序接口</a>得到；</li><li>静默活体模式传参：空。</li></ul>
	ValidateData *string `json:"ValidateData,omitnil,omitempty" name:"ValidateData"`

	// <p>额外配置，传入JSON字符串。</p><ul><li>格式如下：<br>{<br>&quot;BestFrameNum&quot;: 2  //需要返回多张最佳截图，取值范围2-10<br>}</li></ul>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type LivenessRecognitionRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p><ul><li>中文请使用UTF-8编码。</li></ul>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>活体检测类型。</p><ul><li>取值：LIP/ACTION/SILENT。</li><li>LIP为数字模式，ACTION为动作模式，SILENT为静默模式，三种模式选择一种传入。</li></ul>
	LivenessType *string `json:"LivenessType,omitnil,omitempty" name:"LivenessType"`

	// <p>用于活体检测的视频，视频的BASE64值；<br>BASE64编码后的大小不超过8M，支持mp4、avi、flv格式。</p>
	VideoBase64 *string `json:"VideoBase64,omitnil,omitempty" name:"VideoBase64"`

	// <p>用于活体检测的视频Url 地址。</p><ul><li>视频下载后经Base64编码不超过 8M，视频下载耗时不超过4S，支持mp4、avi、flv格式。</li><li>视频的 VideoUrl、VideoBase64 必须提供一个，如果都提供，只使用 VideoBase64。</li><li>建议视频存储于腾讯云的 Url 可保障更高的下载速度和稳定性，建议视频存储于腾讯云。</li><li>非腾讯云存储的 Url 速度和稳定性可能受一定影响。</li></ul>
	VideoUrl *string `json:"VideoUrl,omitnil,omitempty" name:"VideoUrl"`

	// <p>验证数据。</p><ul><li>数字活体模式传参：传数字验证码，验证码需先调用<a href="https://cloud.tencent.com/document/product/1007/31821">获取数字验证码接口</a>得到；</li><li>动作活体模式传参：传动作顺序，动作顺序需先调用<a href="https://cloud.tencent.com/document/product/1007/31822">获取动作顺序接口</a>得到；</li><li>静默活体模式传参：空。</li></ul>
	ValidateData *string `json:"ValidateData,omitnil,omitempty" name:"ValidateData"`

	// <p>额外配置，传入JSON字符串。</p><ul><li>格式如下：<br>{<br>&quot;BestFrameNum&quot;: 2  //需要返回多张最佳截图，取值范围2-10<br>}</li></ul>
	Optional *string `json:"Optional,omitnil,omitempty" name:"Optional"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *LivenessRecognitionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LivenessRecognitionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "LivenessType")
	delete(f, "VideoBase64")
	delete(f, "VideoUrl")
	delete(f, "ValidateData")
	delete(f, "Optional")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "LivenessRecognitionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type LivenessRecognitionResponseParams struct {
	// <p>验证通过后的视频最佳截图照片。</p><ul><li>照片为BASE64编码后的值，jpg格式。</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrameBase64 *string `json:"BestFrameBase64,omitnil,omitempty" name:"BestFrameBase64"`

	// <p>相似度。- 取值范围 [0.00, 100.00]。- 推荐相似度大于等于70时可判断为同一人，（采用固定阈值70，误通过率为万分之一，不支持调整阈值）</p>
	Sim *float64 `json:"Sim,omitnil,omitempty" name:"Sim"`

	// <p>业务错误码。</p><ul><li>成功情况返回Success。</li><li>错误情况请参考下方错误码 列表中FailedOperation部分</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>最佳截图列表，仅在配置了返回多张最佳截图时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BestFrameList []*string `json:"BestFrameList,omitnil,omitempty" name:"BestFrameList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type LivenessRecognitionResponse struct {
	*tchttp.BaseResponse
	Response *LivenessRecognitionResponseParams `json:"Response"`
}

func (r *LivenessRecognitionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *LivenessRecognitionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MinorsVerificationRequestParams struct {
	// 参与校验的参数类型。
	// 0：使用手机号进行校验；
	// 1：使用姓名与身份证号进行校验。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 手机号，11位数字，
	// 特别提示：
	// 手机号验证只限制在腾讯健康守护可信模型覆盖的数据范围内，与手机号本身在运营商是否实名无关联，不在范围会提示“手机号未实名”，建议客户与传入姓名和身份证号信息组合使用。
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// 身份证号码。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 敏感数据加密信息。对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type MinorsVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 参与校验的参数类型。
	// 0：使用手机号进行校验；
	// 1：使用姓名与身份证号进行校验。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 手机号，11位数字，
	// 特别提示：
	// 手机号验证只限制在腾讯健康守护可信模型覆盖的数据范围内，与手机号本身在运营商是否实名无关联，不在范围会提示“手机号未实名”，建议客户与传入姓名和身份证号信息组合使用。
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// 身份证号码。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 敏感数据加密信息。对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *MinorsVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MinorsVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "Mobile")
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MinorsVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MinorsVerificationResponseParams struct {
	// 结果码，收费情况如下。
	// 收费结果码：
	// 0: 成年
	// -1: 未成年
	// -3: 姓名和身份证号不一致
	// 
	// 不收费结果码：
	// -2: 未查询到手机号信息
	// -4: 非法身份证号（长度、校验位等不正确）
	// -5: 非法姓名（长度、格式等不正确）
	// -6: 权威数据源服务异常
	// -7: 未查询到身份信息
	// -8: 权威数据源升级中，请稍后再试
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 该字段的值为年龄区间。格式为[a,b)，
	// [0,8)表示年龄小于8周岁区间，不包括8岁；
	// [8,16)表示年龄8-16周岁区间，不包括16岁；
	// [16,18)表示年龄16-18周岁区间，不包括18岁；
	// [18,+)表示年龄大于18周岁。
	AgeRange *string `json:"AgeRange,omitnil,omitempty" name:"AgeRange"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MinorsVerificationResponse struct {
	*tchttp.BaseResponse
	Response *MinorsVerificationResponseParams `json:"Response"`
}

func (r *MinorsVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MinorsVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MobileNetworkTimeVerificationRequestParams struct {
	// <p>手机号码。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type MobileNetworkTimeVerificationRequest struct {
	*tchttp.BaseRequest
	
	// <p>手机号码。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *MobileNetworkTimeVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MobileNetworkTimeVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mobile")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MobileNetworkTimeVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MobileNetworkTimeVerificationResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li><p>收费结果码：<br>-0: 成功。<br>-2: 手机号不存在<br>-3: 手机号存在，但无法查询到在网时长。</p></li><li><p>不收费结果码：<br>-1: 手机号格式不正确。<br>-4: 验证中心服务繁忙。<br>-5：认证次数超过当日限制，请次日重试。<br>-13：该号段不支持验证</p></li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>在网时长区间。</p><ul><li>格式为[a,b)，表示在网时长在a个月以上，b个月以下。</li><li>若b为+时表示没有上限。</li></ul>
	Range *string `json:"Range,omitnil,omitempty" name:"Range"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MobileNetworkTimeVerificationResponse struct {
	*tchttp.BaseResponse
	Response *MobileNetworkTimeVerificationResponseParams `json:"Response"`
}

func (r *MobileNetworkTimeVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MobileNetworkTimeVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MobileStatusRequestParams struct {
	// <p>手机号码。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type MobileStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>手机号码。</p>
	Mobile *string `json:"Mobile,omitnil,omitempty" name:"Mobile"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *MobileStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MobileStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mobile")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MobileStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MobileStatusResponseParams struct {
	// <p>认证结果码，<a href="https://cloud.tencent.com/document/product/1007/84321">收费情况</a>如下。</p><ul><li>收费结果码：<br>0：成功。</li><li>不收费结果码：<br>-1：未查询到结果。<br>-2：手机号格式不正确。<br>-3：验证中心服务繁忙。<br>-4：认证次数超过当日限制，请次日重试。<br>-13：该号段不支持验证</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>状态码。- 取值范围：0：正常。1：停机。2：销号。4：不在网。5：在网但不可用 。99：未知状态。</p>
	StatusCode *int64 `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MobileStatusResponse struct {
	*tchttp.BaseResponse
	Response *MobileStatusResponseParams `json:"Response"`
}

func (r *MobileStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MobileStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ParseNfcDataRequestParams struct {
	// 前端SDK返回。
	ReqId *string `json:"ReqId,omitnil,omitempty" name:"ReqId"`
}

type ParseNfcDataRequest struct {
	*tchttp.BaseRequest
	
	// 前端SDK返回。
	ReqId *string `json:"ReqId,omitnil,omitempty" name:"ReqId"`
}

func (r *ParseNfcDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ParseNfcDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReqId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ParseNfcDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ParseNfcDataResponseParams struct {
	// 结果码。
	// - 取值范围：0为首次查询成功，-1为查询失败。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultCode *string `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// 身份证号。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdNum *string `json:"IdNum,omitnil,omitempty" name:"IdNum"`

	// 姓名。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 照片。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Picture *string `json:"Picture,omitnil,omitempty" name:"Picture"`

	// 出生日期。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BirthDate *string `json:"BirthDate,omitnil,omitempty" name:"BirthDate"`

	// 有效期起始时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 有效期结束时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 住址。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 民族。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nation *string `json:"Nation,omitnil,omitempty" name:"Nation"`

	// 性别。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sex *string `json:"Sex,omitnil,omitempty" name:"Sex"`

	// 类型。
	// - 取值范围：
	// 01：身份证。 
	// 03 ：中国护照。
	// 04 ：军官证。
	// 05 ：武警证。
	// 06：港澳通行证 。
	// 07 ：台胞证 。
	// 08：外国护照 。
	// 09 ：士兵证。
	// 10 ：临时身份证。
	// 11：户口本  。
	// 12 ：警官证 。
	// 13：外国人永久居留证。
	// 14：港澳台居民居住证。
	// 15：回乡证。
	// 16：大陆居民来往台湾通行证。
	// 99：其他证件。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IdType *string `json:"IdType,omitnil,omitempty" name:"IdType"`

	// 英文姓名。
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnName *string `json:"EnName,omitnil,omitempty" name:"EnName"`

	// 签发机关
	// 注意：此字段可能返回 null，表示取不到有效值。
	SigningOrganization *string `json:"SigningOrganization,omitnil,omitempty" name:"SigningOrganization"`

	// 港澳台居民居住证，通行证号码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	OtherIdNum *string `json:"OtherIdNum,omitnil,omitempty" name:"OtherIdNum"`

	// 旅行证件国籍。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nationality *string `json:"Nationality,omitnil,omitempty" name:"Nationality"`

	// 旅行证件机读区第二行 29~42 位。
	// 注意：此字段可能返回 null，表示取不到有效值。
	PersonalNumber *string `json:"PersonalNumber,omitnil,omitempty" name:"PersonalNumber"`

	// 旅行证件类的核验结果。
	// - JSON格式如下：
	// {"result_issuer ":"签发者证书合法性验证结果 ","result_paper":"证件安全对象合法性验证结果 ","result_data" :"防数据篡改验证结果 ","result_chip" :"防证书件芯片被复制验证结果"} 。
	// - 取值范围： 0:验证通过，1: 验证不通过，2: 未验证，3:部分通过，当4项核验结果都为0时，表示证件为真。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckMRTD *string `json:"CheckMRTD,omitnil,omitempty" name:"CheckMRTD"`

	// 身份证照片面合成图片。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageA *string `json:"ImageA,omitnil,omitempty" name:"ImageA"`

	// 身份证国徽面合成图片。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ImageB *string `json:"ImageB,omitnil,omitempty" name:"ImageB"`

	// 对result code的结果描述。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResultDescription *string `json:"ResultDescription,omitnil,omitempty" name:"ResultDescription"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ParseNfcDataResponse struct {
	*tchttp.BaseResponse
	Response *ParseNfcDataResponseParams `json:"Response"`
}

func (r *ParseNfcDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ParseNfcDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCMCCRequestParams struct {
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type PhoneVerificationCMCCRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *PhoneVerificationCMCCRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCMCCRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Phone")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PhoneVerificationCMCCRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCMCCResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li>收费结果码：</li><li>0: 认证通过。</li><li>-4: 信息不一致（手机号已实名，但姓名和身份证号与实名信息不一致）。</li><li>不收费结果码：</li><li>-6: 手机号码不合法。</li><li>-7: 身份证号码有误。</li><li>-8: 姓名校验不通过。</li><li>-9: 没有记录。</li><li>-11: 验证中心服务繁忙。</li><li>-13：该号段不支持验证</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>运营商名称。</p><ul><li>取值范围为[&quot;移动&quot;,&quot;联通&quot;,&quot;电信&quot;,&quot;&quot;]。</li></ul>
	Isp *string `json:"Isp,omitnil,omitempty" name:"Isp"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PhoneVerificationCMCCResponse struct {
	*tchttp.BaseResponse
	Response *PhoneVerificationCMCCResponseParams `json:"Response"`
}

func (r *PhoneVerificationCMCCResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCMCCResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCTCCRequestParams struct {
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type PhoneVerificationCTCCRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *PhoneVerificationCTCCRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCTCCRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Phone")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PhoneVerificationCTCCRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCTCCResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li>收费结果码：</li><li>0: 认证通过。</li><li>-4: 信息不一致（手机号已实名，但姓名和身份证号与实名信息不一致）。</li><li>不收费结果码：</li><li>-6: 手机号码不合法。</li><li>-7: 身份证号码有误。</li><li>-8: 姓名校验不通过。</li><li>-9: 没有记录。</li><li>-11: 验证中心服务繁忙。</li><li>-13：该号段不支持验证</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>运营商名称。</p><ul><li>取值范围为[&quot;移动&quot;,&quot;联通&quot;,&quot;电信&quot;,&quot;&quot;]。</li></ul>
	Isp *string `json:"Isp,omitnil,omitempty" name:"Isp"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PhoneVerificationCTCCResponse struct {
	*tchttp.BaseResponse
	Response *PhoneVerificationCTCCResponseParams `json:"Response"`
}

func (r *PhoneVerificationCTCCResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCTCCResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCUCCRequestParams struct {
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

type PhoneVerificationCUCCRequest struct {
	*tchttp.BaseRequest
	
	// <p>身份证号。</p>
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// <p>姓名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>手机号。</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>敏感数据加密信息。</p><ul><li>对传入信息（姓名、身份证号、手机号）有加密需求的用户可使用此参数，详情请点击左侧链接。</li></ul>
	Encryption *Encryption `json:"Encryption,omitnil,omitempty" name:"Encryption"`
}

func (r *PhoneVerificationCUCCRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCUCCRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Phone")
	delete(f, "Encryption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PhoneVerificationCUCCRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationCUCCResponseParams struct {
	// <p>认证结果码，收费情况如下。</p><ul><li>收费结果码：</li><li>0: 认证通过。</li><li>-4: 信息不一致（手机号已实名，但姓名和身份证号与实名信息不一致）。</li><li>-不收费结果码：</li><li>-6: 手机号码不合法。</li><li>-7: 身份证号码有误。</li><li>-8: 姓名校验不通过。</li><li>-9: 没有记录。</li><li>-11: 验证中心服务繁忙。</li><li>-13：该号段不支持验证</li></ul>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>运营商名称。</p><ul><li>取值范围为[&quot;移动&quot;,&quot;联通&quot;,&quot;电信&quot;,&quot;&quot;]。</li></ul>
	Isp *string `json:"Isp,omitnil,omitempty" name:"Isp"`

	// <p>业务结果描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PhoneVerificationCUCCResponse struct {
	*tchttp.BaseResponse
	Response *PhoneVerificationCUCCResponseParams `json:"Response"`
}

func (r *PhoneVerificationCUCCResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationCUCCResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationRequestParams struct {
	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 手机号。
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 验证模式（详版/简版）。
	// - 简版与详版价格不一致，详见[价格说明](https://cloud.tencent.com/document/product/1007/84321)。
	// - 枚举值：0（简版）；1（详版）。
	// - 默认值为0。
	VerifyMode *string `json:"VerifyMode,omitnil,omitempty" name:"VerifyMode"`

	// 有加密需求的用户，传入kms的CiphertextBlob。关于数据加密可查阅 <a href="https://cloud.tencent.com/document/product/1007/47180">数据加密</a> 文档。
	CiphertextBlob *string `json:"CiphertextBlob,omitnil,omitempty" name:"CiphertextBlob"`

	// 在使用加密服务时，填入要被加密的字段。
	// - 本接口中可填入加密后的IdCard，Name，Phone中的一个或多个。
	EncryptList []*string `json:"EncryptList,omitnil,omitempty" name:"EncryptList"`

	// 有加密需求的用户，传入CBC加密的初始向量。
	Iv *string `json:"Iv,omitnil,omitempty" name:"Iv"`
}

type PhoneVerificationRequest struct {
	*tchttp.BaseRequest
	
	// 身份证号。
	IdCard *string `json:"IdCard,omitnil,omitempty" name:"IdCard"`

	// 姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 手机号。
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 验证模式（详版/简版）。
	// - 简版与详版价格不一致，详见[价格说明](https://cloud.tencent.com/document/product/1007/84321)。
	// - 枚举值：0（简版）；1（详版）。
	// - 默认值为0。
	VerifyMode *string `json:"VerifyMode,omitnil,omitempty" name:"VerifyMode"`

	// 有加密需求的用户，传入kms的CiphertextBlob。关于数据加密可查阅 <a href="https://cloud.tencent.com/document/product/1007/47180">数据加密</a> 文档。
	CiphertextBlob *string `json:"CiphertextBlob,omitnil,omitempty" name:"CiphertextBlob"`

	// 在使用加密服务时，填入要被加密的字段。
	// - 本接口中可填入加密后的IdCard，Name，Phone中的一个或多个。
	EncryptList []*string `json:"EncryptList,omitnil,omitempty" name:"EncryptList"`

	// 有加密需求的用户，传入CBC加密的初始向量。
	Iv *string `json:"Iv,omitnil,omitempty" name:"Iv"`
}

func (r *PhoneVerificationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdCard")
	delete(f, "Name")
	delete(f, "Phone")
	delete(f, "VerifyMode")
	delete(f, "CiphertextBlob")
	delete(f, "EncryptList")
	delete(f, "Iv")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PhoneVerificationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PhoneVerificationResponseParams struct {
	// 认证结果码。
	// - 收费结果码
	// 0: 三要素信息一致。
	// -4: 三要素信息不一致。
	// 
	// - 不收费结果码
	// -6: 手机号码不合法。
	// -7: 身份证号码有误。
	// -8: 姓名校验不通过。
	// -9: 没有记录。
	// -11: 验证中心服务繁忙。
	// -12: 认证次数超过当日限制，请次日重试。
	// -13：该号段不支持验证
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 业务结果描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 运营商名称。
	// - 取值范围为["","移动","电信","联通"]
	Isp *string `json:"Isp,omitnil,omitempty" name:"Isp"`

	// 业务结果详细信息。
	// - 当VerifyMode配置"详版"，且Result为"-4: 三要素信息不一致"时返回。
	// - 枚举值：
	// PhoneIdCardMismatch：手机号码与姓名一致，与身份证号不一致。
	// PhoneNameMismatch：手机号码身份证号一致，与姓名不一致。
	// PhoneNameIdCardMismatch：手机号码与姓名和身份证号均不一致。
	// NameIdCardMismatch：姓名和身份证号不一致。
	// OtherMismatch：其他不一致。
	ResultDetail *string `json:"ResultDetail,omitnil,omitempty" name:"ResultDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PhoneVerificationResponse struct {
	*tchttp.BaseResponse
	Response *PhoneVerificationResponseParams `json:"Response"`
}

func (r *PhoneVerificationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PhoneVerificationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Point struct {
	// <p>横坐标，单位像素，取值范围 [0, 图像宽度]</p>
	X *int64 `json:"X,omitnil,omitempty" name:"X"`

	// <p>纵坐标，单位像素，取值范围 [0, 图像高度]</p>
	Y *int64 `json:"Y,omitnil,omitempty" name:"Y"`
}

type RetrievalLivenessExtraInfo struct {
	// <p>命中的模板类型，其中Common-公共库；Auto-自动聚类库；Owner-自建模板库</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HitGroup *string `json:"HitGroup,omitnil,omitempty" name:"HitGroup"`

	// <p>请求图像与命中攻击模板的相似度，相似度取值范围[0,2]，取值越小表示命中攻击模板的概率越高。默认阈值为0.6，当SimilarityScore≥0.6时判断为正常，SimilarityScore&lt;0.6是判断为攻击。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SimilarityScore *float64 `json:"SimilarityScore,omitnil,omitempty" name:"SimilarityScore"`

	// <p>命中的模板id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HitTemplate *string `json:"HitTemplate,omitnil,omitempty" name:"HitTemplate"`
}

type RiskDetailItem struct {
	// <p>风险项类型</p><p>枚举值：</p><ul><li>IpLocationMismatch： 上报坐标所在国家/地区与 IP 归属国家/地区不一致</li><li>AbnormalLocationChange： 同一人员短时间内发生物理上不可能的位移    </li><li>BlacklistHit： 命中客户自建人脸黑名单</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type RuleIdConfig struct {
	// 意愿核身过程中识别用户的回答意图，开启后除了IntentionQuestions的Answers列表中的标准回答会通过，近似意图的回答也会通过，默认开启。
	IntentionRecognition *bool `json:"IntentionRecognition,omitnil,omitempty" name:"IntentionRecognition"`

	// 意愿核身类型，默认为0：
	// 0：问答模式，DetectAuth接口需要传入IntentionQuestions字段；
	// 1：点头模式，DetectAuth接口需要传入IntentionActions字段；
	IntentionType *int64 `json:"IntentionType,omitnil,omitempty" name:"IntentionType"`

	// 用户语音回答过程中是否开启张嘴识别检测，默认不开启，仅在意愿核身问答模式中使用。
	MouthOpenRecognition *bool `json:"MouthOpenRecognition,omitnil,omitempty" name:"MouthOpenRecognition"`

	// 意愿核身语音播报速度，配置后问答模式和点头模式的语音播报环节都会生效，默认值为0：
	// 0：智能语速（根据播报文案的长度自动调整语音播报速度）
	// 1：固定1倍速
	// 2：固定1.2倍速
	// 3：固定1.5倍速
	Speed *uint64 `json:"Speed,omitnil,omitempty" name:"Speed"`
}

type VideoDetailData struct {
	// 本次活体一比一请求的唯一标记。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Seq *string `json:"Seq,omitnil,omitempty" name:"Seq"`

	// 活体视频的base64编码。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Video *string `json:"Video,omitnil,omitempty" name:"Video"`
}

type WeChatBillDetail struct {
	// token
	BizToken *string `json:"BizToken,omitnil,omitempty" name:"BizToken"`

	// 本token收费次数。（说明：一次核身过程用户可能会重试多次，因此一个biztoken可能会对应多次计费，如需配置重试上限，请[联系我们](https://cloud.tencent.com/document/product/1007/56130)配置。）
	ChargeCount *uint64 `json:"ChargeCount,omitnil,omitempty" name:"ChargeCount"`

	// 本token计费详情
	ChargeDetails []*ChargeDetail `json:"ChargeDetails,omitnil,omitempty" name:"ChargeDetails"`

	// 业务RuleId
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}