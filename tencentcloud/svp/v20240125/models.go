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

package v20240125

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type CreateSavingPlanOrderRequestParams struct {
	// <p>地域编码</p>
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>区域编码</p>
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>预付费类型</p><p>枚举值：</p><ul><li>1： 全预付</li><li>2： 部分预付</li><li>3： 不预付</li></ul>
	PrePayType *string `json:"PrePayType,omitnil,omitempty" name:"PrePayType"`

	// <p>时长</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>时长单位</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>商品唯一标识</p>
	CommodityCode *string `json:"CommodityCode,omitnil,omitempty" name:"CommodityCode"`

	// <p>承诺时长内的小额金额（单位：元）</p>
	PromiseUseAmount *int64 `json:"PromiseUseAmount,omitnil,omitempty" name:"PromiseUseAmount"`

	// <p>节省计划的指定生效时间，若不传则为当前下单时间。传参数格式:&quot;2023-10-01 00:00:00&quot;，仅支持指定日期的0点时刻</p>
	SpecifyEffectTime *string `json:"SpecifyEffectTime,omitnil,omitempty" name:"SpecifyEffectTime"`

	// <p>可重入ID</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>节省计划结算类型</p><p>枚举值：</p><ul><li>1： 小时结算包</li><li>2： 日结算包</li><li>3： 月结算包</li></ul><p>默认值：1</p><p>不填写时默认为小时结算包</p>
	CommitmentPeriod *int64 `json:"CommitmentPeriod,omitnil,omitempty" name:"CommitmentPeriod"`
}

type CreateSavingPlanOrderRequest struct {
	*tchttp.BaseRequest
	
	// <p>地域编码</p>
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>区域编码</p>
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>预付费类型</p><p>枚举值：</p><ul><li>1： 全预付</li><li>2： 部分预付</li><li>3： 不预付</li></ul>
	PrePayType *string `json:"PrePayType,omitnil,omitempty" name:"PrePayType"`

	// <p>时长</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>时长单位</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>商品唯一标识</p>
	CommodityCode *string `json:"CommodityCode,omitnil,omitempty" name:"CommodityCode"`

	// <p>承诺时长内的小额金额（单位：元）</p>
	PromiseUseAmount *int64 `json:"PromiseUseAmount,omitnil,omitempty" name:"PromiseUseAmount"`

	// <p>节省计划的指定生效时间，若不传则为当前下单时间。传参数格式:&quot;2023-10-01 00:00:00&quot;，仅支持指定日期的0点时刻</p>
	SpecifyEffectTime *string `json:"SpecifyEffectTime,omitnil,omitempty" name:"SpecifyEffectTime"`

	// <p>可重入ID</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>节省计划结算类型</p><p>枚举值：</p><ul><li>1： 小时结算包</li><li>2： 日结算包</li><li>3： 月结算包</li></ul><p>默认值：1</p><p>不填写时默认为小时结算包</p>
	CommitmentPeriod *int64 `json:"CommitmentPeriod,omitnil,omitempty" name:"CommitmentPeriod"`
}

func (r *CreateSavingPlanOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSavingPlanOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RegionId")
	delete(f, "ZoneId")
	delete(f, "PrePayType")
	delete(f, "TimeSpan")
	delete(f, "TimeUnit")
	delete(f, "CommodityCode")
	delete(f, "PromiseUseAmount")
	delete(f, "SpecifyEffectTime")
	delete(f, "ClientToken")
	delete(f, "CommitmentPeriod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSavingPlanOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSavingPlanOrderResponseParams struct {
	// <p>订单号</p>
	BigDealId *string `json:"BigDealId,omitnil,omitempty" name:"BigDealId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSavingPlanOrderResponse struct {
	*tchttp.BaseResponse
	Response *CreateSavingPlanOrderResponseParams `json:"Response"`
}

func (r *CreateSavingPlanOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSavingPlanOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanCoverageRequestParams struct {
	// <p>费用起始日期，格式yyyy-MM-dd</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>费用结束日期，格式yyyy-MM-dd</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>取值包括1（缺省值）和2，1表示按天统计覆盖率，2表示按月统计覆盖率，此参数仅影响返回的RateSet聚合粒度，不影响返回的DetailSet</p>
	PeriodType *uint64 `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品编码</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>地域id</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>交易类型编码</p><p>枚举值：</p><ul><li>postpay_deduct_h： 小时结</li><li>postpay_deduct_d： 日结</li><li>postpay_deduct_m： 月结</li></ul>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

type DescribeSavingPlanCoverageRequest struct {
	*tchttp.BaseRequest
	
	// <p>费用起始日期，格式yyyy-MM-dd</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>费用结束日期，格式yyyy-MM-dd</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>取值包括1（缺省值）和2，1表示按天统计覆盖率，2表示按月统计覆盖率，此参数仅影响返回的RateSet聚合粒度，不影响返回的DetailSet</p>
	PeriodType *uint64 `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品编码</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>地域id</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>交易类型编码</p><p>枚举值：</p><ul><li>postpay_deduct_h： 小时结</li><li>postpay_deduct_d： 日结</li><li>postpay_deduct_m： 月结</li></ul>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

func (r *DescribeSavingPlanCoverageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanCoverageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PeriodType")
	delete(f, "ProductCode")
	delete(f, "SubProductCode")
	delete(f, "RegionId")
	delete(f, "ActionType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSavingPlanCoverageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanCoverageResponseParams struct {
	// <p>节省计划覆盖率明细数据</p>
	DetailSet []*SavingPlanCoverageDetail `json:"DetailSet,omitnil,omitempty" name:"DetailSet"`

	// <p>节省计划覆盖率聚合数据</p>
	RateSet []*SavingPlanCoverageRate `json:"RateSet,omitnil,omitempty" name:"RateSet"`

	// <p>查询命中的节省计划覆盖率明细数据总条数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSavingPlanCoverageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSavingPlanCoverageResponseParams `json:"Response"`
}

func (r *DescribeSavingPlanCoverageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanCoverageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanDeductRequestParams struct {
	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 节省计划使用开始的查询结束时间
	StartEndDate *string `json:"StartEndDate,omitnil,omitempty" name:"StartEndDate"`

	// 节省计划使用开始的查询开始时间
	StartStartDate *string `json:"StartStartDate,omitnil,omitempty" name:"StartStartDate"`

	// 地域编码
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 区域编码
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 节省计划资源id
	SpId *string `json:"SpId,omitnil,omitempty" name:"SpId"`

	// 抵扣查询结束时间，格式：yyyy-MM-dd HH:mm:ss
	DeductEndDate *string `json:"DeductEndDate,omitnil,omitempty" name:"DeductEndDate"`

	// 抵扣查询开始时间，格式：yyyy-MM-dd HH:mm:ss
	DeductStartDate *string `json:"DeductStartDate,omitnil,omitempty" name:"DeductStartDate"`

	// 节省计划使用结束的查询结束时间
	EndEndDate *string `json:"EndEndDate,omitnil,omitempty" name:"EndEndDate"`

	// 节省计划使用结束的查询开始时间
	EndStartDate *string `json:"EndStartDate,omitnil,omitempty" name:"EndStartDate"`
}

type DescribeSavingPlanDeductRequest struct {
	*tchttp.BaseRequest
	
	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 节省计划使用开始的查询结束时间
	StartEndDate *string `json:"StartEndDate,omitnil,omitempty" name:"StartEndDate"`

	// 节省计划使用开始的查询开始时间
	StartStartDate *string `json:"StartStartDate,omitnil,omitempty" name:"StartStartDate"`

	// 地域编码
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 区域编码
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 节省计划资源id
	SpId *string `json:"SpId,omitnil,omitempty" name:"SpId"`

	// 抵扣查询结束时间，格式：yyyy-MM-dd HH:mm:ss
	DeductEndDate *string `json:"DeductEndDate,omitnil,omitempty" name:"DeductEndDate"`

	// 抵扣查询开始时间，格式：yyyy-MM-dd HH:mm:ss
	DeductStartDate *string `json:"DeductStartDate,omitnil,omitempty" name:"DeductStartDate"`

	// 节省计划使用结束的查询结束时间
	EndEndDate *string `json:"EndEndDate,omitnil,omitempty" name:"EndEndDate"`

	// 节省计划使用结束的查询开始时间
	EndStartDate *string `json:"EndStartDate,omitnil,omitempty" name:"EndStartDate"`
}

func (r *DescribeSavingPlanDeductRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanDeductRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "StartEndDate")
	delete(f, "StartStartDate")
	delete(f, "RegionId")
	delete(f, "ZoneId")
	delete(f, "SpId")
	delete(f, "DeductEndDate")
	delete(f, "DeductStartDate")
	delete(f, "EndEndDate")
	delete(f, "EndStartDate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSavingPlanDeductRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanDeductResponseParams struct {
	// 查询命中的节省计划抵扣明细数据总条数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 查询命中的节省计划抵扣明细数据明细
	Deducts []*SavingPlanDeductDetail `json:"Deducts,omitnil,omitempty" name:"Deducts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSavingPlanDeductResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSavingPlanDeductResponseParams `json:"Response"`
}

func (r *DescribeSavingPlanDeductResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanDeductResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanOverviewRequestParams struct {
	// 开始时间，格式yyyy-MM-dd 注：查询范围请勿超过6个月
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 结束时间，格式yyyy-MM-dd
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeSavingPlanOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，格式yyyy-MM-dd 注：查询范围请勿超过6个月
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 结束时间，格式yyyy-MM-dd
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeSavingPlanOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSavingPlanOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanOverviewResponseParams struct {
	// 节省计划总览明细数据	
	Overviews []*SavingPlanOverviewDetail `json:"Overviews,omitnil,omitempty" name:"Overviews"`

	// 查询命中的节省计划总览明细数据总条数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSavingPlanOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSavingPlanOverviewResponseParams `json:"Response"`
}

func (r *DescribeSavingPlanOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanUsageRequestParams struct {
	// 开始时间，格式yyyy-MM-dd 注：查询范围请勿超过6个月
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 结束时间，格式yyyy-MM-dd
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询结果数据的时间间隔
	TimeInterval *string `json:"TimeInterval,omitnil,omitempty" name:"TimeInterval"`
}

type DescribeSavingPlanUsageRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，格式yyyy-MM-dd 注：查询范围请勿超过6个月
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 结束时间，格式yyyy-MM-dd
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页数量，最大值为200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询结果数据的时间间隔
	TimeInterval *string `json:"TimeInterval,omitnil,omitempty" name:"TimeInterval"`
}

func (r *DescribeSavingPlanUsageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanUsageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TimeInterval")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSavingPlanUsageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanUsageResponseParams struct {
	// 查询命中的节省计划总览明细数据总条数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 节省计划使用率数据
	Usages []*SavingPlanUsageDetail `json:"Usages,omitnil,omitempty" name:"Usages"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSavingPlanUsageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSavingPlanUsageResponseParams `json:"Response"`
}

func (r *DescribeSavingPlanUsageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanUsageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SavingPlanCoverageDetail struct {
	// <p>资源 ID：账单中出账对象 ID，不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>地域ID</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品编码</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>费用起始日期，格式yyyy-MM-dd</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>费用结束日期，格式yyyy-MM-dd，目前与StartDate相等</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>节省计划覆盖金额（即节省计划支付金额）</p><p>单位：元</p>
	SpCoveredAmount *float64 `json:"SpCoveredAmount,omitnil,omitempty" name:"SpCoveredAmount"`

	// <p>节省计划未覆盖金额（即优惠后总价）</p><p>单位：元</p>
	SpUncoveredAmount *float64 `json:"SpUncoveredAmount,omitnil,omitempty" name:"SpUncoveredAmount"`

	// <p>总支出（即节省计划未覆盖金额 + 节省计划覆盖金额）</p><p>单位：元</p>
	TotalRealAmount *float64 `json:"TotalRealAmount,omitnil,omitempty" name:"TotalRealAmount"`

	// <p>按量计费预期金额（即折前价 * 折扣）</p><p>单位：元</p>
	ExpectedAmount *float64 `json:"ExpectedAmount,omitnil,omitempty" name:"ExpectedAmount"`

	// <p>覆盖率结果，取值为百分比值，取值范围[0,100]</p>
	SpCoverage *float64 `json:"SpCoverage,omitnil,omitempty" name:"SpCoverage"`

	// <p>支付者昵称</p>
	PayerUinName *string `json:"PayerUinName,omitnil,omitempty" name:"PayerUinName"`

	// <p>使用者昵称</p>
	OwnerUinName *string `json:"OwnerUinName,omitnil,omitempty" name:"OwnerUinName"`

	// <p>支付者uin</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>计费项名称</p>
	SubBillingItemName *string `json:"SubBillingItemName,omitnil,omitempty" name:"SubBillingItemName"`

	// <p>计费细项名称</p>
	BillingItemName *string `json:"BillingItemName,omitnil,omitempty" name:"BillingItemName"`

	// <p>子产品名称</p>
	SubProductName *string `json:"SubProductName,omitnil,omitempty" name:"SubProductName"`

	// <p>交易类型编码</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>交易类型名称</p>
	ActionName *string `json:"ActionName,omitnil,omitempty" name:"ActionName"`
}

type SavingPlanCoverageRate struct {
	// <p>聚合时间维度，按天聚合格式为yyyy-MM-dd，按月聚合格式为yyyy-MM</p>
	DatePoint *string `json:"DatePoint,omitnil,omitempty" name:"DatePoint"`

	// <p>覆盖率结果，取值[0, 100]</p>
	Rate *float64 `json:"Rate,omitnil,omitempty" name:"Rate"`

	// <p>节省计划覆盖金额（即节省计划支付金额）</p>
	SpCoveredAmount *float64 `json:"SpCoveredAmount,omitnil,omitempty" name:"SpCoveredAmount"`

	// <p>节省计划未覆盖金额（即优惠后总价）</p>
	SpUncoveredAmount *float64 `json:"SpUncoveredAmount,omitnil,omitempty" name:"SpUncoveredAmount"`
}

type SavingPlanDeductDetail struct {
	// 账号id
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 账号名称
	OwnerUinName *string `json:"OwnerUinName,omitnil,omitempty" name:"OwnerUinName"`

	// 抵扣账号id
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 抵扣账号名称
	PayerUinName *string `json:"PayerUinName,omitnil,omitempty" name:"PayerUinName"`

	// 节省计划资源id
	SpId *string `json:"SpId,omitnil,omitempty" name:"SpId"`

	// 产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品名称
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 子产品编码
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 子产品名称
	SubProductName *string `json:"SubProductName,omitnil,omitempty" name:"SubProductName"`

	// 交易ID
	OutTradeNo *string `json:"OutTradeNo,omitnil,omitempty" name:"OutTradeNo"`

	// 地域id
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 地区id
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 地区名称
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 开始使用时间
	SpStartTime *string `json:"SpStartTime,omitnil,omitempty" name:"SpStartTime"`

	// 结束使用时间
	SpEndTime *string `json:"SpEndTime,omitnil,omitempty" name:"SpEndTime"`

	// 折扣时间
	DeductTime *string `json:"DeductTime,omitnil,omitempty" name:"DeductTime"`

	// 抵扣金额，单位分
	DeductAmount *string `json:"DeductAmount,omitnil,omitempty" name:"DeductAmount"`

	// 抵扣折扣率
	DeductDiscount *string `json:"DeductDiscount,omitnil,omitempty" name:"DeductDiscount"`

	// 抵扣比率
	DeductRate *string `json:"DeductRate,omitnil,omitempty" name:"DeductRate"`
}

type SavingPlanOverviewDetail struct {
	// 节省计划资源id
	SpId *string `json:"SpId,omitnil,omitempty" name:"SpId"`

	// 节省计划类型
	SpType *string `json:"SpType,omitnil,omitempty" name:"SpType"`

	// 支付金额（单位：元）
	PayAmount *string `json:"PayAmount,omitnil,omitempty" name:"PayAmount"`

	// 开始时间 yyyy-mm-dd HH:mm:ss格式
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间 yyyy-mm-dd HH:mm:ss格式
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 1 生效 2 失效 3 作废
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 累计节省金额（单位：元）
	SavingAmount *string `json:"SavingAmount,omitnil,omitempty" name:"SavingAmount"`

	// 地域
	Region []*string `json:"Region,omitnil,omitempty" name:"Region"`

	// 1 全预付 2 部分预付 3 全不预付
	PayType *uint64 `json:"PayType,omitnil,omitempty" name:"PayType"`

	// 购买时间 yyyy-mm-dd HH:mm:ss格式
	BuyTime *string `json:"BuyTime,omitnil,omitempty" name:"BuyTime"`

	// 承诺金额
	// 注意：此字段可能返回 null，表示取不到有效值。
	PromiseAmount *string `json:"PromiseAmount,omitnil,omitempty" name:"PromiseAmount"`
}

type SavingPlanUsageDetail struct {
	// <p>节省计划资源id</p>
	SpId *string `json:"SpId,omitnil,omitempty" name:"SpId"`

	// <p>节省计划类型</p>
	SpType *string `json:"SpType,omitnil,omitempty" name:"SpType"`

	// <p>节省计划状态</p>枚举值：<ul><li> 1：  生效</li><li> 2： 失效 </li><li> 3： 作废</li></ul>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>累计抵扣的金额（单位：元）</p>
	DeductAmount *string `json:"DeductAmount,omitnil,omitempty" name:"DeductAmount"`

	// <p>累计承诺消费金额（单位：元）</p>
	PromiseAmount *string `json:"PromiseAmount,omitnil,omitempty" name:"PromiseAmount"`

	// <p>累计净节省金额（单位：元）</p>
	NetSavings *string `json:"NetSavings,omitnil,omitempty" name:"NetSavings"`

	// <p>使用率</p><p>单位：%</p><p>取值范围为[0, 100]，保留两位小数</p>
	UtilizationRate *float64 `json:"UtilizationRate,omitnil,omitempty" name:"UtilizationRate"`

	// <p>累计流失金额（单位：元）</p>
	LossAmount *string `json:"LossAmount,omitnil,omitempty" name:"LossAmount"`

	// <p>累计按量计费预期金额（单位：元）</p>
	DosageAmount *string `json:"DosageAmount,omitnil,omitempty" name:"DosageAmount"`

	// <p>累计成本金额（单位：元）</p>
	CostAmount *string `json:"CostAmount,omitnil,omitempty" name:"CostAmount"`

	// <p>地域</p>
	Region []*string `json:"Region,omitnil,omitempty" name:"Region"`
}