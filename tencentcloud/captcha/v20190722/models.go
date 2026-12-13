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

package v20190722

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type CaptchaOperDataInterceptUnit struct {
	// 时间
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// 停止验证数量
	AllStopCnt *float64 `json:"AllStopCnt,omitnil,omitempty" name:"AllStopCnt"`

	// 图片停止加载数量
	PicStopCnt *float64 `json:"PicStopCnt,omitnil,omitempty" name:"PicStopCnt"`

	// 策略拦截数量
	StrategyStopCnt *float64 `json:"StrategyStopCnt,omitnil,omitempty" name:"StrategyStopCnt"`
}

type CaptchaOperDataLoadTimeUnit struct {
	// <p>时间</p>
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// <p>Market加载时间</p><p>单位：毫秒</p>
	MarketLoadTime *float64 `json:"MarketLoadTime,omitnil,omitempty" name:"MarketLoadTime"`

	// <p>AppId加载时间</p><p>单位：毫秒</p>
	AppIdLoadTime *float64 `json:"AppIdLoadTime,omitnil,omitempty" name:"AppIdLoadTime"`
}

type CaptchaOperDataRes struct {
	// 验证码加载耗时数据返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperDataLoadTimeUnitArray []*CaptchaOperDataLoadTimeUnit `json:"OperDataLoadTimeUnitArray,omitnil,omitempty" name:"OperDataLoadTimeUnitArray"`

	// 验证码拦截情况数据返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperDataInterceptUnitArray []*CaptchaOperDataInterceptUnit `json:"OperDataInterceptUnitArray,omitnil,omitempty" name:"OperDataInterceptUnitArray"`

	// 验证码尝试次数数据返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperDataTryTimesUnitArray []*CaptchaOperDataTryTimesUnit `json:"OperDataTryTimesUnitArray,omitnil,omitempty" name:"OperDataTryTimesUnitArray"`

	// 验证码尝试次数分布数据返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperDataTryTimesDistributeUnitArray []*CaptchaOperDataTryTimesDistributeUnit `json:"OperDataTryTimesDistributeUnitArray,omitnil,omitempty" name:"OperDataTryTimesDistributeUnitArray"`
}

type CaptchaOperDataTryTimesDistributeUnit struct {
	// 尝试次数
	TryCount *int64 `json:"TryCount,omitnil,omitempty" name:"TryCount"`

	// 用户请求数量
	UserCount *int64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`
}

type CaptchaOperDataTryTimesUnit struct {
	// <p>时间</p>
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// <p>平均尝试次数</p>
	CntPerPass []*float64 `json:"CntPerPass,omitnil,omitempty" name:"CntPerPass"`

	// <p>market平均尝试次数</p>
	MarketCntPerPass *float64 `json:"MarketCntPerPass,omitnil,omitempty" name:"MarketCntPerPass"`
}

type CaptchaQueryData struct {
	// 数量
	Cnt *int64 `json:"Cnt,omitnil,omitempty" name:"Cnt"`

	// 时间
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

type CaptchaStatisticObj struct {
	// <p>请求总量</p>
	ActionTotal *int64 `json:"ActionTotal,omitnil,omitempty" name:"ActionTotal"`

	// <p>验证总量</p>
	VerifyTotal *int64 `json:"VerifyTotal,omitnil,omitempty" name:"VerifyTotal"`

	// <p>验证通过总量</p>
	VerifyThroughTotal *int64 `json:"VerifyThroughTotal,omitnil,omitempty" name:"VerifyThroughTotal"`

	// <p>验证拦截总量</p>
	VerifyInterceptTotal *int64 `json:"VerifyInterceptTotal,omitnil,omitempty" name:"VerifyInterceptTotal"`

	// <p>票据校验总量</p>
	TicketTotal *int64 `json:"TicketTotal,omitnil,omitempty" name:"TicketTotal"`

	// <p>票据通过总量</p>
	TicketThroughTotal *int64 `json:"TicketThroughTotal,omitnil,omitempty" name:"TicketThroughTotal"`

	// <p>票据拦截总量</p>
	TicketInterceptTotal *int64 `json:"TicketInterceptTotal,omitnil,omitempty" name:"TicketInterceptTotal"`

	// <p>请求趋势图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestTrend []*RequestTrendObj `json:"RequestTrend,omitnil,omitempty" name:"RequestTrend"`

	// <p>拦截率趋势图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InterceptPerTrend []*InterceptPerTrendObj `json:"InterceptPerTrend,omitnil,omitempty" name:"InterceptPerTrend"`

	// <p>票据校验趋势图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TicketCheckTrend []*TicketCheckTrendObj `json:"TicketCheckTrend,omitnil,omitempty" name:"TicketCheckTrend"`
}

type CaptchaTicketDataRes struct {
	// 票据验证总量返回
	TicketAmountArray []*TicketAmountUnit `json:"TicketAmountArray,omitnil,omitempty" name:"TicketAmountArray"`

	// 票据验证通过量返回
	TicketThroughArray []*TicketThroughUnit `json:"TicketThroughArray,omitnil,omitempty" name:"TicketThroughArray"`

	// 票据验证拦截量返回
	TicketInterceptArray []*TicketInterceptUnit `json:"TicketInterceptArray,omitnil,omitempty" name:"TicketInterceptArray"`
}

type CaptchaUserAllAppId struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 注册应用名称
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// 腾讯云APPID
	TcAppId *int64 `json:"TcAppId,omitnil,omitempty" name:"TcAppId"`

	// 渠道信息
	ChannelInfo *string `json:"ChannelInfo,omitnil,omitempty" name:"ChannelInfo"`
}

// Predefined struct for user
type DescribeCaptchaAppIdInfoRequestParams struct {
	// <p>验证码应用注册APPID</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`
}

type DescribeCaptchaAppIdInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>验证码应用注册APPID</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`
}

func (r *DescribeCaptchaAppIdInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaAppIdInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaAppIdInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaAppIdInfoResponseParams struct {
	// <p>界面风格</p>
	SchemeColor *string `json:"SchemeColor,omitnil,omitempty" name:"SchemeColor"`

	// <p>语言</p>
	Language *int64 `json:"Language,omitnil,omitempty" name:"Language"`

	// <p>场景</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>防控风险等级</p>
	EvilInterceptGrade *int64 `json:"EvilInterceptGrade,omitnil,omitempty" name:"EvilInterceptGrade"`

	// <p>智能验证</p>
	SmartVerify *int64 `json:"SmartVerify,omitnil,omitempty" name:"SmartVerify"`

	// <p>智能引擎</p>
	SmartEngine *int64 `json:"SmartEngine,omitnil,omitempty" name:"SmartEngine"`

	// <p>验证码类型</p>
	CapType *int64 `json:"CapType,omitnil,omitempty" name:"CapType"`

	// <p>应用名称</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>域名限制</p>
	DomainLimit *string `json:"DomainLimit,omitnil,omitempty" name:"DomainLimit"`

	// <p>邮件告警</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MailAlarm []*string `json:"MailAlarm,omitnil,omitempty" name:"MailAlarm"`

	// <p>流量控制</p>
	TrafficThreshold *int64 `json:"TrafficThreshold,omitnil,omitempty" name:"TrafficThreshold"`

	// <p>加密key</p>
	EncryptKey *string `json:"EncryptKey,omitnil,omitempty" name:"EncryptKey"`

	// <p>是否全屏</p>
	TopFullScreen *int64 `json:"TopFullScreen,omitnil,omitempty" name:"TopFullScreen"`

	// <p>成功返回0 其它失败</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>返回操作信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaAppIdInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaAppIdInfoResponseParams `json:"Response"`
}

func (r *DescribeCaptchaAppIdInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaAppIdInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaDataRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询类型
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeCaptchaDataRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询类型
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeCaptchaDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaDataResponseParams struct {
	// 返回码 0 成功 其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 数据数组
	Data []*CaptchaQueryData `json:"Data,omitnil,omitempty" name:"Data"`

	// 返回信息描述
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaDataResponseParams `json:"Response"`
}

func (r *DescribeCaptchaDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaDataSumRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type DescribeCaptchaDataSumRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *DescribeCaptchaDataSumRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaDataSumRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaDataSumRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaDataSumResponseParams struct {
	// 请求总量
	GetSum *int64 `json:"GetSum,omitnil,omitempty" name:"GetSum"`

	// 请求验证成功量
	VfySuccSum *int64 `json:"VfySuccSum,omitnil,omitempty" name:"VfySuccSum"`

	// 请求验证量
	VfySum *int64 `json:"VfySum,omitnil,omitempty" name:"VfySum"`

	// 拦截攻击量
	AttackSum *int64 `json:"AttackSum,omitnil,omitempty" name:"AttackSum"`

	// 返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 成功返回0  其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 票据校验总量
	CheckTicketSum *int64 `json:"CheckTicketSum,omitnil,omitempty" name:"CheckTicketSum"`

	// 票据验证通过量
	TicketThroughputSum *int64 `json:"TicketThroughputSum,omitnil,omitempty" name:"TicketThroughputSum"`

	// 票据验证拦截量
	TicketInterceptSum *int64 `json:"TicketInterceptSum,omitnil,omitempty" name:"TicketInterceptSum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaDataSumResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaDataSumResponseParams `json:"Response"`
}

func (r *DescribeCaptchaDataSumResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaDataSumResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniDataRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间 例如：2019112900
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间 例如：2019112902
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询类型 安全验证码小程序插件分类查询数据接口，请求量type=0、通过量type=1、验证量type=2、拦截量type=3 小时级查询（五小时左右延迟）
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeCaptchaMiniDataRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间 例如：2019112900
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间 例如：2019112902
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 查询类型 安全验证码小程序插件分类查询数据接口，请求量type=0、通过量type=1、验证量type=2、拦截量type=3 小时级查询（五小时左右延迟）
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeCaptchaMiniDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaMiniDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniDataResponseParams struct {
	// 返回码 0 成功 其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 数据数组
	Data []*CaptchaQueryData `json:"Data,omitnil,omitempty" name:"Data"`

	// 返回信息描述
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaMiniDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaMiniDataResponseParams `json:"Response"`
}

func (r *DescribeCaptchaMiniDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniDataSumRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type DescribeCaptchaMiniDataSumRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *DescribeCaptchaMiniDataSumRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniDataSumRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaMiniDataSumRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniDataSumResponseParams struct {
	// 请求总量
	GetSum *int64 `json:"GetSum,omitnil,omitempty" name:"GetSum"`

	// 请求验证成功量
	VfySuccSum *int64 `json:"VfySuccSum,omitnil,omitempty" name:"VfySuccSum"`

	// 请求验证量
	VfySum *int64 `json:"VfySum,omitnil,omitempty" name:"VfySum"`

	// 拦截攻击量
	AttackSum *int64 `json:"AttackSum,omitnil,omitempty" name:"AttackSum"`

	// 返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 成功返回0  其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 票据校验总量
	CheckTicketSum *int64 `json:"CheckTicketSum,omitnil,omitempty" name:"CheckTicketSum"`

	// 票据验证通过量
	TicketThroughputSum *int64 `json:"TicketThroughputSum,omitnil,omitempty" name:"TicketThroughputSum"`

	// 票据验证拦截量
	TicketInterceptSum *int64 `json:"TicketInterceptSum,omitnil,omitempty" name:"TicketInterceptSum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaMiniDataSumResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaMiniDataSumResponseParams `json:"Response"`
}

func (r *DescribeCaptchaMiniDataSumResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniDataSumResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniOperDataRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询类型
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 查询结束时间
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`
}

type DescribeCaptchaMiniOperDataRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询类型
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 查询结束时间
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *DescribeCaptchaMiniOperDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniOperDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "Type")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaMiniOperDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniOperDataResponseParams struct {
	// 成功返回 0 其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 用户操作数据
	Data *CaptchaOperDataRes `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaMiniOperDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaMiniOperDataResponseParams `json:"Response"`
}

func (r *DescribeCaptchaMiniOperDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniOperDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniResultRequestParams struct {
	// <p>固定填值：9</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>验证码返回给用户的票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>业务 ID，网站或应用在多个业务中使用此服务，通过此 ID 区分统计数据</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>场景 ID，网站或应用的业务下有多个场景使用此服务，通过此 ID 区分统计数据</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`
}

type DescribeCaptchaMiniResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>固定填值：9</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>验证码返回给用户的票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>业务 ID，网站或应用在多个业务中使用此服务，通过此 ID 区分统计数据</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>场景 ID，网站或应用的业务下有多个场景使用此服务，通过此 ID 区分统计数据</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`
}

func (r *DescribeCaptchaMiniResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaType")
	delete(f, "Ticket")
	delete(f, "UserIp")
	delete(f, "CaptchaAppId")
	delete(f, "AppSecretKey")
	delete(f, "BusinessId")
	delete(f, "SceneId")
	delete(f, "MacAddress")
	delete(f, "Imei")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaMiniResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniResultResponseParams struct {
	// <p>1     ticket verification succeeded     票据验证成功<br>7     CaptchaAppId does not match     票据与验证码应用APPID不匹配<br>8     ticket expired     票据超时<br>10    ticket format error     票据格式不正确<br>15    ticket decryption failed     票据解密失败<br>16    CaptchaAppId wrong format     检查验证码应用APPID错误<br>21    (1)ticket error     票据验证错误 (2)diff 一般是由于用户网络较差，导致前端自动容灾，而生成了容灾票据，业务侧可根据需要进行跳过或二次处理<br>25    invalid ticket     无效票据<br>26    system internal error     系统内部错误<br>31    UnauthorizedOperation.Unauthorized   无有效套餐包/账户已欠费<br>100   param err     参数校验错误</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>状态描述及验证错误信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaMiniResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaMiniResultResponseParams `json:"Response"`
}

func (r *DescribeCaptchaMiniResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniRiskResultRequestParams struct {
	// <p>固定填值：9（滑块验证码）</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>验证码返回给用户的票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>验证码应用APPID</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>用于服务器端校验验证码票据的验证密钥，请妥善保密，请勿泄露给第三方</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>业务 ID，网站或应用在多个业务中使用此服务，通过此 ID 区分统计数据</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>场景 ID，网站或应用的业务下有多个场景使用此服务，通过此 ID 区分统计数据</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>验证场景：1 活动防刷场景，2 登录保护场景，3 注册保护场景。根据需求选择场景参数。</p>
	SceneCode *int64 `json:"SceneCode,omitnil,omitempty" name:"SceneCode"`

	// <p>用户操作来源的微信开放账号</p>
	WeChatOpenId *string `json:"WeChatOpenId,omitnil,omitempty" name:"WeChatOpenId"`
}

type DescribeCaptchaMiniRiskResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>固定填值：9（滑块验证码）</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>验证码返回给用户的票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>验证码应用APPID</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>用于服务器端校验验证码票据的验证密钥，请妥善保密，请勿泄露给第三方</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>业务 ID，网站或应用在多个业务中使用此服务，通过此 ID 区分统计数据</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>场景 ID，网站或应用的业务下有多个场景使用此服务，通过此 ID 区分统计数据</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>验证场景：1 活动防刷场景，2 登录保护场景，3 注册保护场景。根据需求选择场景参数。</p>
	SceneCode *int64 `json:"SceneCode,omitnil,omitempty" name:"SceneCode"`

	// <p>用户操作来源的微信开放账号</p>
	WeChatOpenId *string `json:"WeChatOpenId,omitnil,omitempty" name:"WeChatOpenId"`
}

func (r *DescribeCaptchaMiniRiskResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniRiskResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaType")
	delete(f, "Ticket")
	delete(f, "UserIp")
	delete(f, "CaptchaAppId")
	delete(f, "AppSecretKey")
	delete(f, "BusinessId")
	delete(f, "SceneId")
	delete(f, "MacAddress")
	delete(f, "Imei")
	delete(f, "SceneCode")
	delete(f, "WeChatOpenId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaMiniRiskResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaMiniRiskResultResponseParams struct {
	// <p>1 ticket verification succeeded 票据验证成功<br>7 CaptchaAppId does not match 票据与验证码应用APPID不匹配<br>8 ticket expired 票据超时<br>10 ticket format error 票据格式不正确<br>15 ticket decryption failed 票据解密失败<br>16 CaptchaAppId wrong format 检查验证码应用APPID错误<br>21 ticket error 票据验证错误<br>25 bad visitor 策略拦截<br>26 system internal error 系统内部错误<br>100 param err 参数校验错误</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>状态描述及验证错误信息<br>注意：此字段可能返回 null，表示取不到有效值。</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// <p>拦截策略返回信息<br>注意：此字段可能返回 null，表示取不到有效值。</p>
	ManageMarketingRiskValue *OutputManageMarketingRiskValue `json:"ManageMarketingRiskValue,omitnil,omitempty" name:"ManageMarketingRiskValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaMiniRiskResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaMiniRiskResultResponseParams `json:"Response"`
}

func (r *DescribeCaptchaMiniRiskResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaMiniRiskResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaOperDataRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询类型
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 查询结束时间
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`
}

type DescribeCaptchaOperDataRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间
	Start *uint64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询类型
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 查询结束时间
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *DescribeCaptchaOperDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaOperDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "Type")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaOperDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaOperDataResponseParams struct {
	// 成功返回 0 其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 用户操作数据
	Data *CaptchaOperDataRes `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaOperDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaOperDataResponseParams `json:"Response"`
}

func (r *DescribeCaptchaOperDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaOperDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaRceResultRequestParams struct {
	// <p>固定填值：9。</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>前端回调函数返回的用户验证票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>前端回调函数返回的随机字符串</p>
	Randstr *string `json:"Randstr,omitnil,omitempty" name:"Randstr"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>预留字段</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>预留字段</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>是否返回前端获取验证码时间，取值1：需要返回</p>
	NeedGetCaptchaTime *int64 `json:"NeedGetCaptchaTime,omitnil,omitempty" name:"NeedGetCaptchaTime"`
}

type DescribeCaptchaRceResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>固定填值：9。</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>前端回调函数返回的用户验证票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>前端回调函数返回的随机字符串</p>
	Randstr *string `json:"Randstr,omitnil,omitempty" name:"Randstr"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>预留字段</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>预留字段</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>是否返回前端获取验证码时间，取值1：需要返回</p>
	NeedGetCaptchaTime *int64 `json:"NeedGetCaptchaTime,omitnil,omitempty" name:"NeedGetCaptchaTime"`
}

func (r *DescribeCaptchaRceResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaRceResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaType")
	delete(f, "Ticket")
	delete(f, "UserIp")
	delete(f, "Randstr")
	delete(f, "CaptchaAppId")
	delete(f, "AppSecretKey")
	delete(f, "BusinessId")
	delete(f, "SceneId")
	delete(f, "MacAddress")
	delete(f, "Imei")
	delete(f, "NeedGetCaptchaTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaRceResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaRceResultResponseParams struct {
	// <p>状态码</p><p>枚举值：</p><ul><li>1： OK 验证通过</li><li>7： captcha no match 传入的Randstr不合法，请检查Randstr是否与前端返回的Randstr一致</li><li>8： ticket expired 传入的Ticket已过期（Ticket有效期5分钟），请重新生成Ticket、Randstr进行校验</li><li>9： ticket reused 传入的Ticket被重复使用，请重新生成Ticket、Randstr进行校验</li><li>15： decrypt fail 传入的Ticket不合法，请检查Ticket是否与前端返回的Ticket一致</li><li>16： appid-ticket mismatch 传入的CaptchaAppId错误，请检查CaptchaAppId是否与前端传入的CaptchaAppId一致，并且保证CaptchaAppId是从验证码控制台【验证管理】-&gt;【基础配置】中获取</li><li>21： diff 票据校验异常，可能的原因是（1）若Ticket包含trerror前缀，一般是由于用户网络较差，导致前端自动容灾，而生成了容灾票据，业务侧可根据需要进行跳过或二次处理。（2）若Ticket不包含trerror前缀，则是由于验证码风控系统发现请求有安全风险，业务侧可根据需要进行拦截。</li><li>100： appid-secretkey-ticket mismatch 参数校验错误，（1）请检查CaptchaAppId与AppSecretKey是否正确，CaptchaAppId、AppSecretKey需要在验证码控制台【验证管理】&gt;【基础配置】中获取（2）请检查传入的Ticket是否由传入的CaptchaAppId生成</li></ul>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>状态描述及验证错误信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// <p>无感验证模式下，该参数返回验证结果：<br>EvilLevel=0 请求无恶意<br>EvilLevel=100 请求有恶意</p>
	EvilLevel *int64 `json:"EvilLevel,omitnil,omitempty" name:"EvilLevel"`

	// <p>前端获取验证码时间，时间戳格式</p>
	GetCaptchaTime *int64 `json:"GetCaptchaTime,omitnil,omitempty" name:"GetCaptchaTime"`

	// <p>拦截类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvilBitmap *int64 `json:"EvilBitmap,omitnil,omitempty" name:"EvilBitmap"`

	// <p>提交验证码时间</p>
	SubmitCaptchaTime *int64 `json:"SubmitCaptchaTime,omitnil,omitempty" name:"SubmitCaptchaTime"`

	// <p>rce检测结果</p>
	RceResult *RceResult `json:"RceResult,omitnil,omitempty" name:"RceResult"`

	// <p>设备风险大类</p>
	DeviceRiskCategory *string `json:"DeviceRiskCategory,omitnil,omitempty" name:"DeviceRiskCategory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaRceResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaRceResultResponseParams `json:"Response"`
}

func (r *DescribeCaptchaRceResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaRceResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaResultRequestParams struct {
	// <p>固定填值：9。</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>前端回调函数返回的用户验证票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>前端回调函数返回的随机字符串</p>
	Randstr *string `json:"Randstr,omitnil,omitempty" name:"Randstr"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>预留字段</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>预留字段</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>是否返回前端获取验证码时间，取值1：需要返回</p>
	NeedGetCaptchaTime *int64 `json:"NeedGetCaptchaTime,omitnil,omitempty" name:"NeedGetCaptchaTime"`
}

type DescribeCaptchaResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>固定填值：9。</p>
	CaptchaType *uint64 `json:"CaptchaType,omitnil,omitempty" name:"CaptchaType"`

	// <p>前端回调函数返回的用户验证票据</p>
	Ticket *string `json:"Ticket,omitnil,omitempty" name:"Ticket"`

	// <p>业务侧获取到的验证码使用者的外网IP</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>前端回调函数返回的随机字符串</p>
	Randstr *string `json:"Randstr,omitnil,omitempty" name:"Randstr"`

	// <p>验证码应用ID。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到CaptchaAppId。</p>
	CaptchaAppId *uint64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>验证码应用密钥。登录 <a href="https://console.cloud.tencent.com/captcha/graphical">验证码控制台</a>，在验证列表的【密钥】列，即可查看到AppSecretKey。AppSecretKey属于服务器端校验验证码票据的密钥，请妥善保密，请勿泄露给第三方。</p>
	AppSecretKey *string `json:"AppSecretKey,omitnil,omitempty" name:"AppSecretKey"`

	// <p>预留字段</p>
	BusinessId *uint64 `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>预留字段</p>
	SceneId *uint64 `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// <p>mac 地址或设备唯一标识</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>手机设备号</p>
	Imei *string `json:"Imei,omitnil,omitempty" name:"Imei"`

	// <p>是否返回前端获取验证码时间，取值1：需要返回</p>
	NeedGetCaptchaTime *int64 `json:"NeedGetCaptchaTime,omitnil,omitempty" name:"NeedGetCaptchaTime"`
}

func (r *DescribeCaptchaResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaType")
	delete(f, "Ticket")
	delete(f, "UserIp")
	delete(f, "Randstr")
	delete(f, "CaptchaAppId")
	delete(f, "AppSecretKey")
	delete(f, "BusinessId")
	delete(f, "SceneId")
	delete(f, "MacAddress")
	delete(f, "Imei")
	delete(f, "NeedGetCaptchaTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaResultResponseParams struct {
	// <p>状态码</p><p>枚举值：</p><ul><li>1： OK 验证通过</li><li>7： captcha no match 传入的Randstr不合法，请检查Randstr是否与前端返回的Randstr一致</li><li>8： ticket expired 传入的Ticket已过期（Ticket有效期5分钟），请重新生成Ticket、Randstr进行校验</li><li>9： ticket reused 传入的Ticket被重复使用，请重新生成Ticket、Randstr进行校验</li><li>15： decrypt fail 传入的Ticket不合法，请检查Ticket是否与前端返回的Ticket一致</li><li>16： appid-ticket mismatch 传入的CaptchaAppId错误，请检查CaptchaAppId是否与前端传入的CaptchaAppId一致，并且保证CaptchaAppId是从验证码控制台【验证管理】-&gt;【基础配置】中获取</li><li>21： diff 票据校验异常，可能的原因是（1）若Ticket包含trerror前缀，一般是由于用户网络较差，导致前端自动容灾，而生成了容灾票据，业务侧可根据需要进行跳过或二次处理。（2）若Ticket不包含trerror前缀，则是由于验证码风控系统发现请求有安全风险，业务侧可根据需要进行拦截。</li><li>100： appid-secretkey-ticket mismatch 参数校验错误，（1）请检查CaptchaAppId与AppSecretKey是否正确，CaptchaAppId、AppSecretKey需要在验证码控制台【验证管理】&gt;【基础配置】中获取（2）请检查传入的Ticket是否由传入的CaptchaAppId生成</li></ul>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>状态描述及验证错误信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// <p>无感验证模式下，该参数返回验证结果：<br>EvilLevel=0 请求无恶意<br>EvilLevel=100 请求有恶意</p>
	EvilLevel *int64 `json:"EvilLevel,omitnil,omitempty" name:"EvilLevel"`

	// <p>前端获取验证码时间，时间戳格式</p>
	GetCaptchaTime *int64 `json:"GetCaptchaTime,omitnil,omitempty" name:"GetCaptchaTime"`

	// <p>拦截类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EvilBitmap *int64 `json:"EvilBitmap,omitnil,omitempty" name:"EvilBitmap"`

	// <p>提交验证码时间</p>
	SubmitCaptchaTime *int64 `json:"SubmitCaptchaTime,omitnil,omitempty" name:"SubmitCaptchaTime"`

	// <p>设备风险大类</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceRiskCategory *string `json:"DeviceRiskCategory,omitnil,omitempty" name:"DeviceRiskCategory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaResultResponseParams `json:"Response"`
}

func (r *DescribeCaptchaResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaTicketDataRequestParams struct {
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间 例如：20200909
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间 例如：20220314
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type DescribeCaptchaTicketDataRequest struct {
	*tchttp.BaseRequest
	
	// 验证码应用ID
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 查询开始时间 例如：20200909
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间 例如：20220314
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *DescribeCaptchaTicketDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaTicketDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "Start")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaTicketDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaTicketDataResponseParams struct {
	// 成功返回 0 其它失败
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 验证码票据信息
	Data *CaptchaTicketDataRes `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaTicketDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaTicketDataResponseParams `json:"Response"`
}

func (r *DescribeCaptchaTicketDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaTicketDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaUserAllAppIdRequestParams struct {

}

type DescribeCaptchaUserAllAppIdRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeCaptchaUserAllAppIdRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaUserAllAppIdRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCaptchaUserAllAppIdRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCaptchaUserAllAppIdResponseParams struct {
	// <p>用户注册的所有Appid和应用名称</p>
	Data []*CaptchaUserAllAppId `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>成功返回 0  其它失败</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>返回操作信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCaptchaUserAllAppIdResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCaptchaUserAllAppIdResponseParams `json:"Response"`
}

func (r *DescribeCaptchaUserAllAppIdResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCaptchaUserAllAppIdResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRequestStatisticsRequestParams struct {
	// <p>验证码AppId</p>
	CaptchaAppId *string `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>开始时间字符串</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间字符串</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

type GetRequestStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// <p>验证码AppId</p>
	CaptchaAppId *string `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>开始时间字符串</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间字符串</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

func (r *GetRequestStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRequestStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "StartTimeStr")
	delete(f, "EndTimeStr")
	delete(f, "Dimension")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRequestStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRequestStatisticsResponseParams struct {
	// <p>查询后数据块</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CaptchaStatisticObj `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>验证码返回码</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>验证码返回信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRequestStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *GetRequestStatisticsResponseParams `json:"Response"`
}

func (r *GetRequestStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRequestStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTicketStatisticsRequestParams struct {
	// 验证码AppId
	CaptchaAppId *string `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 开始时间字符串
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// 结束时间字符串
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// 查询粒度
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

type GetTicketStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// 验证码AppId
	CaptchaAppId *string `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// 开始时间字符串
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// 结束时间字符串
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// 查询粒度
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

func (r *GetTicketStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTicketStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "StartTimeStr")
	delete(f, "EndTimeStr")
	delete(f, "Dimension")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTicketStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTicketStatisticsResponseParams struct {
	// 查询后数据块
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CaptchaStatisticObj `json:"Data,omitnil,omitempty" name:"Data"`

	// 验证码返回码
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// 验证码返回信息
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTicketStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *GetTicketStatisticsResponseParams `json:"Response"`
}

func (r *GetTicketStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTicketStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTotalRequestStatisticsRequestParams struct {
	// <p>开始时间字符串</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间字符串</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

type GetTotalRequestStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间字符串</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间字符串</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

func (r *GetTotalRequestStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTotalRequestStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTimeStr")
	delete(f, "EndTimeStr")
	delete(f, "Dimension")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTotalRequestStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTotalRequestStatisticsResponseParams struct {
	// <p>查询后数据块</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CaptchaStatisticObj `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>验证码返回码</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>验证码返回信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTotalRequestStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *GetTotalRequestStatisticsResponseParams `json:"Response"`
}

func (r *GetTotalRequestStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTotalRequestStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTotalTicketStatisticsRequestParams struct {
	// <p>开始时间</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度<br>分钟：“1”<br>小时：“2”<br>天：“3”</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

type GetTotalTicketStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间</p>
	StartTimeStr *string `json:"StartTimeStr,omitnil,omitempty" name:"StartTimeStr"`

	// <p>结束时间</p>
	EndTimeStr *string `json:"EndTimeStr,omitnil,omitempty" name:"EndTimeStr"`

	// <p>查询粒度<br>分钟：“1”<br>小时：“2”<br>天：“3”</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`
}

func (r *GetTotalTicketStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTotalTicketStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTimeStr")
	delete(f, "EndTimeStr")
	delete(f, "Dimension")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetTotalTicketStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetTotalTicketStatisticsResponseParams struct {
	// <p>返回数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CaptchaStatisticObj `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>返回码</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>返回信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetTotalTicketStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *GetTotalTicketStatisticsResponseParams `json:"Response"`
}

func (r *GetTotalTicketStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetTotalTicketStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type InterceptPerTrendObj struct {
	// 时间参数
	Ftime *string `json:"Ftime,omitnil,omitempty" name:"Ftime"`

	// 拦截率
	RequestInterceptPer *float64 `json:"RequestInterceptPer,omitnil,omitempty" name:"RequestInterceptPer"`

	// 答案拦截率
	AnswerInterceptPer *float64 `json:"AnswerInterceptPer,omitnil,omitempty" name:"AnswerInterceptPer"`

	// 策略拦截率
	PolicyInterceptPer *float64 `json:"PolicyInterceptPer,omitnil,omitempty" name:"PolicyInterceptPer"`
}

type OutputManageMarketingRiskValue struct {
	// <p>账号 ID。对应输入参数： AccountType 是 1 时，对应 QQ 的 OpenID。<br>AccountType 是 2 时，对应微信的 OpenID/UnionID。<br>AccountType 是 4 时，对应手机号。<br>AccountType 是 8 时，对应 imei、idfa、imeiMD5 或者 idfaMD5。<br>AccountType 是 0 时，对应账号信息。<br>AccountType 是 10004 时，对应手机号的 MD5。<br>注意：此字段可能返回 null，表示取不到有效值。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>操作时间戳，单位秒（对应输入参数）。</p>
	PostTime *int64 `json:"PostTime,omitnil,omitempty" name:"PostTime"`

	// <p>对应输入参数，AccountType 是 QQ 或微信开放账号时，用于标识 QQ 或微信用户登录 后关联业务自身的账号 ID。<br>注意：此字段可能返回 null，表示取不到有效值。</p>
	AssociateAccount *string `json:"AssociateAccount,omitnil,omitempty" name:"AssociateAccount"`

	// <p>业务详情</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>风险值 pass : 无恶意<br>review：需要人工审核<br>reject：拒绝，高风险恶意</p>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>风险类型，请查看下面详细说明<br>账号风险<br>        账号信用低    1    账号近期存在因恶意被处罚历史，网络低活跃，被举报等因素<br>    疑似 低活跃账号    11    账号活跃度与正常用户有差异<br>    垃圾账号    2    疑似批量注册小号，近期存在严重违规或大量举报<br>    疑似小号    21    账号有疑似线上养号，小号等行为<br>    疑似 违规账号    22    账号曾有违规行为、曾被举报过、曾因违规被处罚过等<br>    无效账号    3    送检账号参数无法成功解析，请检查微信 openid 是否有<br>    黑名单    4    该账号在业务侧有过拉黑记录<br>    白名单     5    业务自行有添加过白名单记录<br>行为风险<br>        批量操作    101    存在 ip/设备/环境等因素的聚集性异常<br>    疑似 IP 属性聚集     1011    出现 IP 聚集<br>    疑似 设备属性聚集     1012    出现设备聚集<br>    自动机     103    疑似自动机批量请求<br>    微信登录态无效     104    检查 wxtoken 参数，是否已经失效<br>环境风险<br>        环境异常     201    操作 ip/设备/环境存在异常。当前 ip 为非常用 ip 或恶意 ip 段<br>    疑似 非常用IP请求     2011    当前请求 IP 非该账号常用 IP<br>    疑似 IP 异常     2012    使用 idc 机房 ip 或 使用代理 ip 或 使用恶意 ip<br>    非公网有效 ip     205    传进来的 IP 地址为内网 ip 地址或者 ip 保留地</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RiskType []*int64 `json:"RiskType,omitnil,omitempty" name:"RiskType"`
}

type RceResult struct {
	// <p>用户ID</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>操作时间戳</p>
	PostTime *int64 `json:"PostTime,omitnil,omitempty" name:"PostTime"`

	// <p>业务参数</p>
	AssociateAccount *string `json:"AssociateAccount,omitnil,omitempty" name:"AssociateAccount"`

	// <p>用户Ip</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`

	// <p>风险等级</p>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>风险类型</p>
	RiskType []*int64 `json:"RiskType,omitnil,omitempty" name:"RiskType"`

	// <p>设备唯一ID</p>
	ConstId *string `json:"ConstId,omitnil,omitempty" name:"ConstId"`

	// <p>风险扩展参数</p>
	RiskInformation *string `json:"RiskInformation,omitnil,omitempty" name:"RiskInformation"`
}

type RequestTrendObj struct {
	// 时间参数
	Ftime *string `json:"Ftime,omitnil,omitempty" name:"Ftime"`

	// 请求量
	RequestAction *int64 `json:"RequestAction,omitnil,omitempty" name:"RequestAction"`

	// 验证量
	RequestVerify *int64 `json:"RequestVerify,omitnil,omitempty" name:"RequestVerify"`

	// 通过量
	RequestThroughput *int64 `json:"RequestThroughput,omitnil,omitempty" name:"RequestThroughput"`

	// 拦截量
	RequestIntercept *uint64 `json:"RequestIntercept,omitnil,omitempty" name:"RequestIntercept"`
}

type TicketAmountUnit struct {
	// 时间
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// 票据验证总量
	Amount *int64 `json:"Amount,omitnil,omitempty" name:"Amount"`
}

type TicketCheckTrendObj struct {
	// 时间参数
	Ftime *string `json:"Ftime,omitnil,omitempty" name:"Ftime"`

	// 票据校验量
	TicketCount *int64 `json:"TicketCount,omitnil,omitempty" name:"TicketCount"`

	// 票据通过量
	TicketThroughput *int64 `json:"TicketThroughput,omitnil,omitempty" name:"TicketThroughput"`

	// 票据拦截量
	TicketIntercept *int64 `json:"TicketIntercept,omitnil,omitempty" name:"TicketIntercept"`
}

type TicketInterceptUnit struct {
	// 时间
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// 票据验证拦截量
	Intercept *int64 `json:"Intercept,omitnil,omitempty" name:"Intercept"`
}

type TicketThroughUnit struct {
	// 时间
	DateKey *string `json:"DateKey,omitnil,omitempty" name:"DateKey"`

	// 票据验证的通过量
	Through *int64 `json:"Through,omitnil,omitempty" name:"Through"`
}

// Predefined struct for user
type UpdateCaptchaAppIdInfoRequestParams struct {
	// <p>验证码应用ID</p>
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>应用名</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>域名限制</p>
	DomainLimit *string `json:"DomainLimit,omitnil,omitempty" name:"DomainLimit"`

	// <p>场景类型</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>验证码类型</p>
	CapType *int64 `json:"CapType,omitnil,omitempty" name:"CapType"`

	// <p>风险级别</p>
	EvilInterceptGrade *int64 `json:"EvilInterceptGrade,omitnil,omitempty" name:"EvilInterceptGrade"`

	// <p>智能检测</p>
	SmartVerify *int64 `json:"SmartVerify,omitnil,omitempty" name:"SmartVerify"`

	// <p>开启智能引擎</p>
	SmartEngine *int64 `json:"SmartEngine,omitnil,omitempty" name:"SmartEngine"`

	// <p>web风格</p>
	SchemeColor *string `json:"SchemeColor,omitnil,omitempty" name:"SchemeColor"`

	// <p>语言</p>
	CaptchaLanguage *int64 `json:"CaptchaLanguage,omitnil,omitempty" name:"CaptchaLanguage"`

	// <p>告警邮箱</p>
	MailAlarm *string `json:"MailAlarm,omitnil,omitempty" name:"MailAlarm"`

	// <p>是否全屏</p>
	TopFullScreen *int64 `json:"TopFullScreen,omitnil,omitempty" name:"TopFullScreen"`

	// <p>流量限制</p>
	TrafficThreshold *int64 `json:"TrafficThreshold,omitnil,omitempty" name:"TrafficThreshold"`
}

type UpdateCaptchaAppIdInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>验证码应用ID</p>
	CaptchaAppId *int64 `json:"CaptchaAppId,omitnil,omitempty" name:"CaptchaAppId"`

	// <p>应用名</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>域名限制</p>
	DomainLimit *string `json:"DomainLimit,omitnil,omitempty" name:"DomainLimit"`

	// <p>场景类型</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>验证码类型</p>
	CapType *int64 `json:"CapType,omitnil,omitempty" name:"CapType"`

	// <p>风险级别</p>
	EvilInterceptGrade *int64 `json:"EvilInterceptGrade,omitnil,omitempty" name:"EvilInterceptGrade"`

	// <p>智能检测</p>
	SmartVerify *int64 `json:"SmartVerify,omitnil,omitempty" name:"SmartVerify"`

	// <p>开启智能引擎</p>
	SmartEngine *int64 `json:"SmartEngine,omitnil,omitempty" name:"SmartEngine"`

	// <p>web风格</p>
	SchemeColor *string `json:"SchemeColor,omitnil,omitempty" name:"SchemeColor"`

	// <p>语言</p>
	CaptchaLanguage *int64 `json:"CaptchaLanguage,omitnil,omitempty" name:"CaptchaLanguage"`

	// <p>告警邮箱</p>
	MailAlarm *string `json:"MailAlarm,omitnil,omitempty" name:"MailAlarm"`

	// <p>是否全屏</p>
	TopFullScreen *int64 `json:"TopFullScreen,omitnil,omitempty" name:"TopFullScreen"`

	// <p>流量限制</p>
	TrafficThreshold *int64 `json:"TrafficThreshold,omitnil,omitempty" name:"TrafficThreshold"`
}

func (r *UpdateCaptchaAppIdInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCaptchaAppIdInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CaptchaAppId")
	delete(f, "AppName")
	delete(f, "DomainLimit")
	delete(f, "SceneType")
	delete(f, "CapType")
	delete(f, "EvilInterceptGrade")
	delete(f, "SmartVerify")
	delete(f, "SmartEngine")
	delete(f, "SchemeColor")
	delete(f, "CaptchaLanguage")
	delete(f, "MailAlarm")
	delete(f, "TopFullScreen")
	delete(f, "TrafficThreshold")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCaptchaAppIdInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCaptchaAppIdInfoResponseParams struct {
	// <p>返回码 0 成功，其它失败</p>
	CaptchaCode *int64 `json:"CaptchaCode,omitnil,omitempty" name:"CaptchaCode"`

	// <p>返回操作信息</p>
	CaptchaMsg *string `json:"CaptchaMsg,omitnil,omitempty" name:"CaptchaMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCaptchaAppIdInfoResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCaptchaAppIdInfoResponseParams `json:"Response"`
}

func (r *UpdateCaptchaAppIdInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCaptchaAppIdInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}