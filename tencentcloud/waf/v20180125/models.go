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

package v20180125

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AccessFieldValueRatioInfo struct {
	// 日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 对应的Value值的百分比
	Ratio *float64 `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 字段对应的值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AccessFullTextInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 全文索引的分词符，字符串中每个字符代表一个分词符
	Tokenizer *string `json:"Tokenizer,omitnil,omitempty" name:"Tokenizer"`

	// 是否包含中文
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainZH *bool `json:"ContainZH,omitnil,omitempty" name:"ContainZH"`
}

type AccessHistogramItem struct {
	// 时间，单位ms
	//
	// Deprecated: BTime is deprecated.
	BTime *int64 `json:"BTime,omitnil,omitempty" name:"BTime"`

	// 日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 时间，单位ms
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`
}

type AccessKeyValueInfo struct {
	// 需要配置键值或者元字段索引的字段
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 字段的索引描述信息
	Value *AccessValueInfo `json:"Value,omitnil,omitempty" name:"Value"`
}

type AccessLogInfo struct {
	// 日志时间，单位ms
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 日志来源IP
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 日志文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 日志上报请求包的ID
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// 请求包内日志的ID
	PkgLogId *string `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// 日志内容的Json序列化字符串
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogJson *string `json:"LogJson,omitnil,omitempty" name:"LogJson"`
}

type AccessLogItem struct {
	// 日记Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 日志Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AccessLogItems struct {
	// 分析结果返回的KV数据对
	Data []*AccessLogItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type AccessRuleInfo struct {
	// 全文索引配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullText *AccessFullTextInfo `json:"FullText,omitnil,omitempty" name:"FullText"`

	// 键值索引配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeyValue *AccessRuleKeyValueInfo `json:"KeyValue,omitnil,omitempty" name:"KeyValue"`

	// 元字段索引配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tag *AccessRuleTagInfo `json:"Tag,omitnil,omitempty" name:"Tag"`
}

type AccessRuleKeyValueInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 需要建立索引的键值对信息；最大只能配置100个键值对
	KeyValues []*AccessKeyValueInfo `json:"KeyValues,omitnil,omitempty" name:"KeyValues"`
}

type AccessRuleTagInfo struct {
	// 是否大小写敏感
	CaseSensitive *bool `json:"CaseSensitive,omitnil,omitempty" name:"CaseSensitive"`

	// 标签索引配置中的字段信息
	KeyValues []*AccessKeyValueInfo `json:"KeyValues,omitnil,omitempty" name:"KeyValues"`
}

type AccessValueInfo struct {
	// 字段类型，目前支持的类型有：long、text、double
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 字段的分词符，只有当字段类型为text时才有意义；输入字符串中的每个字符代表一个分词符
	Tokenizer *string `json:"Tokenizer,omitnil,omitempty" name:"Tokenizer"`

	// 字段是否开启分析功能
	SqlFlag *bool `json:"SqlFlag,omitnil,omitempty" name:"SqlFlag"`

	// 是否包含中文
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainZH *bool `json:"ContainZH,omitnil,omitempty" name:"ContainZH"`
}

// Predefined struct for user
type AddAntiFakeUrlRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 需要防护的 URL 路径
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`
}

type AddAntiFakeUrlRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 需要防护的 URL 路径
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`
}

func (r *AddAntiFakeUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAntiFakeUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "Uri")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAntiFakeUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAntiFakeUrlResponseParams struct {
	// 结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 规则ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAntiFakeUrlResponse struct {
	*tchttp.BaseResponse
	Response *AddAntiFakeUrlResponseParams `json:"Response"`
}

func (r *AddAntiFakeUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAntiFakeUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAntiInfoLeakRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 动作，0（告警）、1（替换）、2（仅显示前四位）、3（仅显示后四位）、4（阻断）
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 策略详情
	Strategies []*StrategyForAntiInfoLeak `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 网址
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`
}

type AddAntiInfoLeakRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 动作，0（告警）、1（替换）、2（仅显示前四位）、3（仅显示后四位）、4（阻断）
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 策略详情
	Strategies []*StrategyForAntiInfoLeak `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 网址
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`
}

func (r *AddAntiInfoLeakRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAntiInfoLeakRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "ActionType")
	delete(f, "Strategies")
	delete(f, "Uri")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAntiInfoLeakRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAntiInfoLeakRulesResponseParams struct {
	// 规则ID
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAntiInfoLeakRulesResponse struct {
	*tchttp.BaseResponse
	Response *AddAntiInfoLeakRulesResponseParams `json:"Response"`
}

func (r *AddAntiInfoLeakRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAntiInfoLeakRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAreaBanAreasRequestParams struct {
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*string `json:"Areas,omitnil,omitempty" name:"Areas"`

	// waf版本信息，sparta-waf或者clb-waf，其他无效，请一定填写
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

type AddAreaBanAreasRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*string `json:"Areas,omitnil,omitempty" name:"Areas"`

	// waf版本信息，sparta-waf或者clb-waf，其他无效，请一定填写
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

func (r *AddAreaBanAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAreaBanAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Areas")
	delete(f, "Edition")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAreaBanAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAreaBanAreasResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAreaBanAreasResponse struct {
	*tchttp.BaseResponse
	Response *AddAreaBanAreasResponseParams `json:"Response"`
}

func (r *AddAreaBanAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAreaBanAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAttackWhiteRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配规则项列表
	Rules []*UserWhiteRuleItem `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则序号
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则Id
	SignatureId *string `json:"SignatureId,omitnil,omitempty" name:"SignatureId"`

	// 加白的规则ID列表
	SignatureIds []*string `json:"SignatureIds,omitnil,omitempty" name:"SignatureIds"`

	// 加白的大类规则ID
	TypeIds []*string `json:"TypeIds,omitnil,omitempty" name:"TypeIds"`

	// 0:按照特定规则ID加白, 1:按照规则类型加白
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type AddAttackWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配规则项列表
	Rules []*UserWhiteRuleItem `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则序号
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则Id
	SignatureId *string `json:"SignatureId,omitnil,omitempty" name:"SignatureId"`

	// 加白的规则ID列表
	SignatureIds []*string `json:"SignatureIds,omitnil,omitempty" name:"SignatureIds"`

	// 加白的大类规则ID
	TypeIds []*string `json:"TypeIds,omitnil,omitempty" name:"TypeIds"`

	// 0:按照特定规则ID加白, 1:按照规则类型加白
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *AddAttackWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAttackWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "Rules")
	delete(f, "RuleId")
	delete(f, "SignatureId")
	delete(f, "SignatureIds")
	delete(f, "TypeIds")
	delete(f, "Mode")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAttackWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAttackWhiteRuleResponseParams struct {
	// 规则总数
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAttackWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddAttackWhiteRuleResponseParams `json:"Response"`
}

func (r *AddAttackWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAttackWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBatchCustomRuleRequestParams struct {
	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>优先级</p>
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// <p>动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向</p>
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>重定向地址</p>
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// <p>加白模块</p>
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>事件Id</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>域名列表</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>策略详情列表</p>
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// <p>规则执行的方式，TimedJob为定时执行，CronJob为周期执行</p>
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// <p>定时任务配置</p>
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// <p>匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系</p>
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// <p>页面ID</p>
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// <p>动作灰度比例</p>
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// <p>绑定的防护组ID</p>
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 默认值：0
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

type AddBatchCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>优先级</p>
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// <p>动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向</p>
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>重定向地址</p>
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// <p>加白模块</p>
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>事件Id</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>域名列表</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>策略详情列表</p>
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// <p>规则执行的方式，TimedJob为定时执行，CronJob为周期执行</p>
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// <p>定时任务配置</p>
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// <p>匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系</p>
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// <p>页面ID</p>
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// <p>动作灰度比例</p>
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// <p>绑定的防护组ID</p>
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 默认值：0
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

func (r *AddBatchCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBatchCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ExpireTime")
	delete(f, "SortId")
	delete(f, "ActionType")
	delete(f, "Redirect")
	delete(f, "Bypass")
	delete(f, "Remark")
	delete(f, "EventId")
	delete(f, "Domains")
	delete(f, "Strategies")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "LogicalOp")
	delete(f, "PageId")
	delete(f, "ActionRatio")
	delete(f, "GroupIds")
	delete(f, "Preview")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddBatchCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBatchCustomRuleResponseParams struct {
	// <p>操作成功</p>
	Res *string `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddBatchCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddBatchCustomRuleResponseParams `json:"Response"`
}

func (r *AddBatchCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBatchCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBatchCustomWhiteRuleRequestParams struct {
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的模块，owasp：Web防护-规则引擎、ai：Web防护-AI引擎、ip_auto_deny：IP封禁、geoip：访问控制-地域封禁、acl：访问控制-自定义规则、cc：CC防护、antileakage：信息防泄漏防护、bwip：IP黑白名单、botrpc：BOT防护、api：API安全、applet：小程序防护
	Bypass []*string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type AddBatchCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的模块，owasp：Web防护-规则引擎、ai：Web防护-AI引擎、ip_auto_deny：IP封禁、geoip：访问控制-地域封禁、acl：访问控制-自定义规则、cc：CC防护、antileakage：信息防泄漏防护、bwip：IP黑白名单、botrpc：BOT防护、api：API安全、applet：小程序防护
	Bypass []*string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *AddBatchCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBatchCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "SortId")
	delete(f, "Strategies")
	delete(f, "Bypass")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Domains")
	delete(f, "GroupIds")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddBatchCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBatchCustomWhiteRuleResponseParams struct {
	// 添加成功的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddBatchCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddBatchCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *AddBatchCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBatchCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBlockPageRequestParams struct {
	// <p>展示的名称，长度不能超过30个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>HTTP状态码，可选的为2XX、4XX、624（CLB-WAF类型的域名只允许应用状态码为624的自定义拦截页面）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>HTTP返回的Content-Type，可选的为application/json、application/html、text/html</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>自定义页面的HTML代码，长度不能超过10240个字符</p>
	Html *string `json:"Html,omitnil,omitempty" name:"Html"`

	// <p>自定义头部信息</p>
	CustomHeaders []*CustomHeader `json:"CustomHeaders,omitnil,omitempty" name:"CustomHeaders"`

	// <p>记录ID，新增传空；编辑则传对应ID接口</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>页面描述</p>
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AddBlockPageRequest struct {
	*tchttp.BaseRequest
	
	// <p>展示的名称，长度不能超过30个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>HTTP状态码，可选的为2XX、4XX、624（CLB-WAF类型的域名只允许应用状态码为624的自定义拦截页面）</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>HTTP返回的Content-Type，可选的为application/json、application/html、text/html</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>自定义页面的HTML代码，长度不能超过10240个字符</p>
	Html *string `json:"Html,omitnil,omitempty" name:"Html"`

	// <p>自定义头部信息</p>
	CustomHeaders []*CustomHeader `json:"CustomHeaders,omitnil,omitempty" name:"CustomHeaders"`

	// <p>记录ID，新增传空；编辑则传对应ID接口</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>页面描述</p>
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *AddBlockPageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBlockPageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "ContentType")
	delete(f, "Html")
	delete(f, "CustomHeaders")
	delete(f, "Id")
	delete(f, "Desc")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddBlockPageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBlockPageResponseParams struct {
	// <p>页面id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddBlockPageResponse struct {
	*tchttp.BaseResponse
	Response *AddBlockPageResponseParams `json:"Response"`
}

func (r *AddBlockPageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBlockPageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBypassAllRuleRequestParams struct {

}

type AddBypassAllRuleRequest struct {
	*tchttp.BaseRequest
	
}

func (r *AddBypassAllRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBypassAllRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddBypassAllRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddBypassAllRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddBypassAllRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddBypassAllRuleResponseParams `json:"Response"`
}

func (r *AddBypassAllRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddBypassAllRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomRuleRequestParams struct {
	// 规则名称
	// 入参限制：1-128个字符，不允许特殊字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级，0-100的整数，数字越小，代表这条规则的执行优先级越高
	// 默认值：0
	SortId *string `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 需要添加策略的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 动作类型
	// 取值说明：1-阻断，2-人机识别（滑块），3-观察，4-重定向，5-JS校验，6-人机识别（无感验证-拦截），7-人机识别（无感验证-观察），8-语音验证码
	// 入参限制：必填，取值范围为1-8
	// 约束条件：当ActionType为4（重定向）时，Redirect参数不能为空
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 如果动作是重定向，则表示重定向的地址；其他情况可以为空
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 过期时间，单位为秒级时间戳，例如1677254399表示过期时间为2023-02-24 23:59:59
	// 取值说明：0表示永不过期
	// 默认值：0（解析失败时也默认为0）
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果多个勾选那么以,串接。默认是"geoip,cc,owasp,ai,antileakage"
	//
	// Deprecated: Bypass is deprecated.
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 添加规则的来源，默认为空
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 规则执行的时间
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则来源，判断是不是小程序的
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 规则标签，小程序规则用，标识是内置规则还是自定义规则
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 规则开关状态，0表示关闭，1表示开启，小程序风控规则传该值
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 拦截页面id
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	// 默认值：and
	// 入参限制：不区分大小写，仅支持and或or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 动作灰度比例，即规则命中后执行动作的流量百分比
	// 取值范围：1-100
	// 默认值：100（全量生效）
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 默认值：0
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

type AddCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则名称
	// 入参限制：1-128个字符，不允许特殊字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级，0-100的整数，数字越小，代表这条规则的执行优先级越高
	// 默认值：0
	SortId *string `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 需要添加策略的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 动作类型
	// 取值说明：1-阻断，2-人机识别（滑块），3-观察，4-重定向，5-JS校验，6-人机识别（无感验证-拦截），7-人机识别（无感验证-观察），8-语音验证码
	// 入参限制：必填，取值范围为1-8
	// 约束条件：当ActionType为4（重定向）时，Redirect参数不能为空
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 如果动作是重定向，则表示重定向的地址；其他情况可以为空
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 过期时间，单位为秒级时间戳，例如1677254399表示过期时间为2023-02-24 23:59:59
	// 取值说明：0表示永不过期
	// 默认值：0（解析失败时也默认为0）
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果多个勾选那么以,串接。默认是"geoip,cc,owasp,ai,antileakage"
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 添加规则的来源，默认为空
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 规则执行的时间
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则来源，判断是不是小程序的
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 规则标签，小程序规则用，标识是内置规则还是自定义规则
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 规则开关状态，0表示关闭，1表示开启，小程序风控规则传该值
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 拦截页面id
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	// 默认值：and
	// 入参限制：不区分大小写，仅支持and或or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 动作灰度比例，即规则命中后执行动作的流量百分比
	// 取值范围：1-100
	// 默认值：100（全量生效）
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 默认值：0
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

func (r *AddCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "SortId")
	delete(f, "Strategies")
	delete(f, "Domain")
	delete(f, "ActionType")
	delete(f, "Redirect")
	delete(f, "ExpireTime")
	delete(f, "Edition")
	delete(f, "Bypass")
	delete(f, "EventId")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Source")
	delete(f, "Label")
	delete(f, "Status")
	delete(f, "PageId")
	delete(f, "LogicalOp")
	delete(f, "ActionRatio")
	delete(f, "Preview")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 添加成功的规则ID
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddCustomRuleResponseParams `json:"Response"`
}

func (r *AddCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomWhiteRuleRequestParams struct {
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *string `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 需要添加策略的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 放行的模块，多个模块之间用逗号连接。支持的模块：acl（自定义规则）、owasp（规则引擎）、webshell（恶意文件检测）、geoip（地域封禁）、bwip（IP黑白名单）、cc、botrpc（BOT防护）、antileakage（信息防泄露）、api（API安全）、ai（AI引擎）、ip_auto_deny（IP封禁）、applet（小程序流量风控）
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type AddCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *string `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 需要添加策略的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 放行的模块，多个模块之间用逗号连接。支持的模块：acl（自定义规则）、owasp（规则引擎）、webshell（恶意文件检测）、geoip（地域封禁）、bwip（IP黑白名单）、cc、botrpc（BOT防护）、antileakage（信息防泄露）、api（API安全）、ai（AI引擎）、ip_auto_deny（IP封禁）、applet（小程序流量风控）
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *AddCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "SortId")
	delete(f, "Strategies")
	delete(f, "Domain")
	delete(f, "Bypass")
	delete(f, "ExpireTime")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomWhiteRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 添加成功的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *AddCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddDomainWhiteRuleRequestParams struct {
	// 需要添加的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要添加的规则
	Rules []*uint64 `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 需要添加的规则url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 规则的方法
	Function *string `json:"Function,omitnil,omitempty" name:"Function"`

	// 规则的开关，0表示规则关闭，1表示规则打开
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type AddDomainWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要添加的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要添加的规则
	Rules []*uint64 `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 需要添加的规则url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 规则的方法
	Function *string `json:"Function,omitnil,omitempty" name:"Function"`

	// 规则的开关，0表示规则关闭，1表示规则打开
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *AddDomainWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDomainWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Rules")
	delete(f, "Url")
	delete(f, "Function")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddDomainWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddDomainWhiteRuleResponseParams struct {
	// 规则id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddDomainWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *AddDomainWhiteRuleResponseParams `json:"Response"`
}

func (r *AddDomainWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDomainWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddLLMSdkAccessRequestParams struct {
	// 要接入的应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type AddLLMSdkAccessRequest struct {
	*tchttp.BaseRequest
	
	// 要接入的应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

func (r *AddLLMSdkAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddLLMSdkAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "InstanceId")
	delete(f, "Remark")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddLLMSdkAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddLLMSdkAccessResponseParams struct {
	// 服务id
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddLLMSdkAccessResponse struct {
	*tchttp.BaseResponse
	Response *AddLLMSdkAccessResponseParams `json:"Response"`
}

func (r *AddLLMSdkAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddLLMSdkAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddResponsePageRequestParams struct {
	// <p>展示的名称，长度不能超过30个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>HTTP状态码，可选的为5XX</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>HTTP返回的Content-Type，可选的为application/json、application/html、text/html</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>自定义页面的HTML代码，长度不能超过10240个字符</p>
	Html *string `json:"Html,omitnil,omitempty" name:"Html"`

	// <p>自定义头部信息</p>
	CustomHeaders []*CustomHeader `json:"CustomHeaders,omitnil,omitempty" name:"CustomHeaders"`

	// <p>记录ID，新增传空；编辑则传对应ID接口</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>页面描述</p>
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AddResponsePageRequest struct {
	*tchttp.BaseRequest
	
	// <p>展示的名称，长度不能超过30个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>HTTP状态码，可选的为5XX</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>HTTP返回的Content-Type，可选的为application/json、application/html、text/html</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>自定义页面的HTML代码，长度不能超过10240个字符</p>
	Html *string `json:"Html,omitnil,omitempty" name:"Html"`

	// <p>自定义头部信息</p>
	CustomHeaders []*CustomHeader `json:"CustomHeaders,omitnil,omitempty" name:"CustomHeaders"`

	// <p>记录ID，新增传空；编辑则传对应ID接口</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>页面描述</p>
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *AddResponsePageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddResponsePageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "ContentType")
	delete(f, "Html")
	delete(f, "CustomHeaders")
	delete(f, "Id")
	delete(f, "Desc")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddResponsePageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddResponsePageResponseParams struct {
	// <p>页面id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddResponsePageResponse struct {
	*tchttp.BaseResponse
	Response *AddResponsePageResponseParams `json:"Response"`
}

func (r *AddResponsePageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddResponsePageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddSpartaProtectionRequestParams struct {
	// <p>需要防护的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>证书类型。<br>0：仅配置HTTP监听端口，没有证书<br>1：证书来源为自有证书<br>2：证书来源为托管证书</p>
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>waf前是否部署有七层代理服务。<br>0：没有部署代理服务<br>1：有部署代理服务，waf将使用XFF获取客户端IP<br>2：有部署代理服务，waf将使用remote_addr获取客户端IP<br>3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP</p>
	IsCdn *int64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// <p>回源类型。<br>0：通过IP回源<br>1：通过域名回源</p>
	UpstreamType *int64 `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>是否开启WebSocket支持。<br>0：关闭<br>1：开启</p>
	IsWebsocket *int64 `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// <p>回源负载均衡策略。<br>0：轮询<br>1：IP hash<br>2：加权轮询</p>
	LoadBalance *string `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// <p>服务端口列表配置。<br>NginxServerId：新增域名时填&#39;0&#39;<br>Port：监听端口号<br>Protocol：端口协议<br>UpstreamPort：与Port相同<br>UpstreamProtocol：与Protocol相同</p>
	Ports []*PortItem `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>必填项，是否开启长连接。<br>0： 短连接<br>1： 长连接</p>
	IsKeepAlive *string `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// <p>必填项，域名所属实例id</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>是否开启HTTP强制跳转到HTTPS。0：不强制跳转1：开启强制跳转</p>
	HttpsRewrite *int64 `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// <p>是否开启HTTP2，需要开启HTTPS协议支持。0：关闭1：开启</p>
	IsHttp2 *int64 `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// <p>是否开启主动健康检测。0：不开启1：开启</p>
	ActiveCheck *int64 `json:"ActiveCheck,omitnil,omitempty" name:"ActiveCheck"`

	// <p>加密套件模板。0：不支持选择，使用默认模板  1：通用型模板 2：安全型模板3：自定义模板</p>
	CipherTemplate *int64 `json:"CipherTemplate,omitnil,omitempty" name:"CipherTemplate"`

	// <p>CertType为1时，需要填充此参数，表示自有证书的证书链</p>
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// <p>CertType为1时，需要填充此参数，表示自有证书的私钥</p>
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// <p>CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	SSLId *string `json:"SSLId,omitnil,omitempty" name:"SSLId"`

	// <p>Waf的资源ID。</p>
	//
	// Deprecated: ResourceId is deprecated.
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>IsCdn为3时，需要填此参数，表示自定义header</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>服务配置有HTTPS端口时，HTTPS的回源协议。<br>http：使用http协议回源，和HttpsUpstreamPort配合使用<br>https：使用https协议回源</p>
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// <p>HTTPS回源端口,仅UpstreamScheme为http时需要填当前字段</p>
	//
	// Deprecated: HttpsUpstreamPort is deprecated.
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// <p>是否开启灰度，0表示不开启灰度。</p>
	//
	// Deprecated: IsGray is deprecated.
	IsGray *int64 `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// <p>灰度的地区</p>
	//
	// Deprecated: GrayAreas is deprecated.
	GrayAreas []*string `json:"GrayAreas,omitnil,omitempty" name:"GrayAreas"`

	// <p>域名回源时的回源域名。UpstreamType为1时，需要填充此字段</p>
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// <p>IP回源时的回源IP列表。UpstreamType为0时，需要填充此字段</p>
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// <p>WAF实例类型。<br>sparta-waf：SAAS型WAF<br>clb-waf：负载均衡型WAF<br>cdn-waf：CDN上的Web防护能力</p>
	//
	// Deprecated: Edition is deprecated.
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>目前填0即可。anycast IP类型开关： 0 普通IP 1 Anycast IP</p>
	//
	// Deprecated: Anycast is deprecated.
	Anycast *int64 `json:"Anycast,omitnil,omitempty" name:"Anycast"`

	// <p>回源IP列表各IP的权重，和SrcList一一对应。当且仅当UpstreamType为0，并且SrcList有多个IP，并且LoadBalance为2时需要填写，否则填 []</p>
	Weights []*int64 `json:"Weights,omitnil,omitempty" name:"Weights"`

	// <p>TLS版本信息</p>
	TLSVersion *int64 `json:"TLSVersion,omitnil,omitempty" name:"TLSVersion"`

	// <p>自定义的加密套件列表。CipherTemplate为3时需要填此字段，表示自定义的加密套件，值通过DescribeCiphersDetail接口获取。</p>
	Ciphers []*int64 `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// <p>WAF与源站的连接超时，默认10s。</p>
	ProxyConnectTimeout *int64 `json:"ProxyConnectTimeout,omitnil,omitempty" name:"ProxyConnectTimeout"`

	// <p>WAF与源站的读超时时间，默认300s。</p>
	ProxyReadTimeout *int64 `json:"ProxyReadTimeout,omitnil,omitempty" name:"ProxyReadTimeout"`

	// <p>WAF与源站的写超时时间，默认300s。</p>
	ProxySendTimeout *int64 `json:"ProxySendTimeout,omitnil,omitempty" name:"ProxySendTimeout"`

	// <p>WAF回源时的SNI类型。<br>0：关闭SNI，不配置client_hello中的server_name<br>1：开启SNI，client_hello中的server_name为防护域名<br>2：开启SNI，SNI为域名回源时的源站域名<br>3：开启SNI，SNI为自定义域名</p>
	SniType *int64 `json:"SniType,omitnil,omitempty" name:"SniType"`

	// <p>SniType为3时，需要填此参数，表示自定义的SNI；</p>
	SniHost *string `json:"SniHost,omitnil,omitempty" name:"SniHost"`

	// <p>是否开启XFF重置。0：关闭 1：开启</p>
	XFFReset *int64 `json:"XFFReset,omitnil,omitempty" name:"XFFReset"`

	// <p>域名备注信息</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// <p>自定义回源Host。默认为空字符串，表示使用防护域名作为回源Host。</p>
	UpstreamHost *string `json:"UpstreamHost,omitnil,omitempty" name:"UpstreamHost"`

	// <p>是否开启缓存。 0：关闭 1：开启</p>
	ProxyBuffer *int64 `json:"ProxyBuffer,omitnil,omitempty" name:"ProxyBuffer"`

	// <p>是否开启拨测。 0: 禁用拨测  1: 启用拨测。默认启用拨测</p>
	ProbeStatus *int64 `json:"ProbeStatus,omitnil,omitempty" name:"ProbeStatus"`

	// <p>国密选项。0：不开启国密 1：在原有TLS选项的基础上追加支持国密 2：开启国密并仅支持国密客户端访问</p>
	GmType *int64 `json:"GmType,omitnil,omitempty" name:"GmType"`

	// <p>国密证书类型。0：无国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书</p>
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的证书链</p>
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的私钥</p>
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书</p>
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥</p>
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// <p>GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`

	// <p>回源策略。<br>枚举值：<br>0：负载均衡回源（默认值）<br>1：分流回源<br>2：五元组精准回源，每个服务端口通过 UpstreamIps 单独配置回源 IP。仅高级版及以上可用，且仅支持 IP 回源</p>
	UpstreamPolicy *int64 `json:"UpstreamPolicy,omitnil,omitempty" name:"UpstreamPolicy"`

	// <p>分流回源时生效，分流回源的规则。</p>
	UpstreamRules []*UpstreamRule `json:"UpstreamRules,omitnil,omitempty" name:"UpstreamRules"`

	// <p>业务场景。0：默认值，表示常规业务场景 1：大模型业务场景</p>
	UseCase *int64 `json:"UseCase,omitnil,omitempty" name:"UseCase"`

	// <p>gzip开关。0：关闭 1：默认值，打开。</p>
	Gzip *int64 `json:"Gzip,omitnil,omitempty" name:"Gzip"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AddSpartaProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要防护的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>证书类型。<br>0：仅配置HTTP监听端口，没有证书<br>1：证书来源为自有证书<br>2：证书来源为托管证书</p>
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>waf前是否部署有七层代理服务。<br>0：没有部署代理服务<br>1：有部署代理服务，waf将使用XFF获取客户端IP<br>2：有部署代理服务，waf将使用remote_addr获取客户端IP<br>3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP</p>
	IsCdn *int64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// <p>回源类型。<br>0：通过IP回源<br>1：通过域名回源</p>
	UpstreamType *int64 `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>是否开启WebSocket支持。<br>0：关闭<br>1：开启</p>
	IsWebsocket *int64 `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// <p>回源负载均衡策略。<br>0：轮询<br>1：IP hash<br>2：加权轮询</p>
	LoadBalance *string `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// <p>服务端口列表配置。<br>NginxServerId：新增域名时填&#39;0&#39;<br>Port：监听端口号<br>Protocol：端口协议<br>UpstreamPort：与Port相同<br>UpstreamProtocol：与Protocol相同</p>
	Ports []*PortItem `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>必填项，是否开启长连接。<br>0： 短连接<br>1： 长连接</p>
	IsKeepAlive *string `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// <p>必填项，域名所属实例id</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>是否开启HTTP强制跳转到HTTPS。0：不强制跳转1：开启强制跳转</p>
	HttpsRewrite *int64 `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// <p>是否开启HTTP2，需要开启HTTPS协议支持。0：关闭1：开启</p>
	IsHttp2 *int64 `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// <p>是否开启主动健康检测。0：不开启1：开启</p>
	ActiveCheck *int64 `json:"ActiveCheck,omitnil,omitempty" name:"ActiveCheck"`

	// <p>加密套件模板。0：不支持选择，使用默认模板  1：通用型模板 2：安全型模板3：自定义模板</p>
	CipherTemplate *int64 `json:"CipherTemplate,omitnil,omitempty" name:"CipherTemplate"`

	// <p>CertType为1时，需要填充此参数，表示自有证书的证书链</p>
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// <p>CertType为1时，需要填充此参数，表示自有证书的私钥</p>
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// <p>CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	SSLId *string `json:"SSLId,omitnil,omitempty" name:"SSLId"`

	// <p>Waf的资源ID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>IsCdn为3时，需要填此参数，表示自定义header</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>服务配置有HTTPS端口时，HTTPS的回源协议。<br>http：使用http协议回源，和HttpsUpstreamPort配合使用<br>https：使用https协议回源</p>
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// <p>HTTPS回源端口,仅UpstreamScheme为http时需要填当前字段</p>
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// <p>是否开启灰度，0表示不开启灰度。</p>
	IsGray *int64 `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// <p>灰度的地区</p>
	GrayAreas []*string `json:"GrayAreas,omitnil,omitempty" name:"GrayAreas"`

	// <p>域名回源时的回源域名。UpstreamType为1时，需要填充此字段</p>
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// <p>IP回源时的回源IP列表。UpstreamType为0时，需要填充此字段</p>
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// <p>WAF实例类型。<br>sparta-waf：SAAS型WAF<br>clb-waf：负载均衡型WAF<br>cdn-waf：CDN上的Web防护能力</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>目前填0即可。anycast IP类型开关： 0 普通IP 1 Anycast IP</p>
	Anycast *int64 `json:"Anycast,omitnil,omitempty" name:"Anycast"`

	// <p>回源IP列表各IP的权重，和SrcList一一对应。当且仅当UpstreamType为0，并且SrcList有多个IP，并且LoadBalance为2时需要填写，否则填 []</p>
	Weights []*int64 `json:"Weights,omitnil,omitempty" name:"Weights"`

	// <p>TLS版本信息</p>
	TLSVersion *int64 `json:"TLSVersion,omitnil,omitempty" name:"TLSVersion"`

	// <p>自定义的加密套件列表。CipherTemplate为3时需要填此字段，表示自定义的加密套件，值通过DescribeCiphersDetail接口获取。</p>
	Ciphers []*int64 `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// <p>WAF与源站的连接超时，默认10s。</p>
	ProxyConnectTimeout *int64 `json:"ProxyConnectTimeout,omitnil,omitempty" name:"ProxyConnectTimeout"`

	// <p>WAF与源站的读超时时间，默认300s。</p>
	ProxyReadTimeout *int64 `json:"ProxyReadTimeout,omitnil,omitempty" name:"ProxyReadTimeout"`

	// <p>WAF与源站的写超时时间，默认300s。</p>
	ProxySendTimeout *int64 `json:"ProxySendTimeout,omitnil,omitempty" name:"ProxySendTimeout"`

	// <p>WAF回源时的SNI类型。<br>0：关闭SNI，不配置client_hello中的server_name<br>1：开启SNI，client_hello中的server_name为防护域名<br>2：开启SNI，SNI为域名回源时的源站域名<br>3：开启SNI，SNI为自定义域名</p>
	SniType *int64 `json:"SniType,omitnil,omitempty" name:"SniType"`

	// <p>SniType为3时，需要填此参数，表示自定义的SNI；</p>
	SniHost *string `json:"SniHost,omitnil,omitempty" name:"SniHost"`

	// <p>是否开启XFF重置。0：关闭 1：开启</p>
	XFFReset *int64 `json:"XFFReset,omitnil,omitempty" name:"XFFReset"`

	// <p>域名备注信息</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// <p>自定义回源Host。默认为空字符串，表示使用防护域名作为回源Host。</p>
	UpstreamHost *string `json:"UpstreamHost,omitnil,omitempty" name:"UpstreamHost"`

	// <p>是否开启缓存。 0：关闭 1：开启</p>
	ProxyBuffer *int64 `json:"ProxyBuffer,omitnil,omitempty" name:"ProxyBuffer"`

	// <p>是否开启拨测。 0: 禁用拨测  1: 启用拨测。默认启用拨测</p>
	ProbeStatus *int64 `json:"ProbeStatus,omitnil,omitempty" name:"ProbeStatus"`

	// <p>国密选项。0：不开启国密 1：在原有TLS选项的基础上追加支持国密 2：开启国密并仅支持国密客户端访问</p>
	GmType *int64 `json:"GmType,omitnil,omitempty" name:"GmType"`

	// <p>国密证书类型。0：无国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书</p>
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的证书链</p>
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的私钥</p>
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书</p>
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥</p>
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// <p>GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`

	// <p>回源策略。<br>枚举值：<br>0：负载均衡回源（默认值）<br>1：分流回源<br>2：五元组精准回源，每个服务端口通过 UpstreamIps 单独配置回源 IP。仅高级版及以上可用，且仅支持 IP 回源</p>
	UpstreamPolicy *int64 `json:"UpstreamPolicy,omitnil,omitempty" name:"UpstreamPolicy"`

	// <p>分流回源时生效，分流回源的规则。</p>
	UpstreamRules []*UpstreamRule `json:"UpstreamRules,omitnil,omitempty" name:"UpstreamRules"`

	// <p>业务场景。0：默认值，表示常规业务场景 1：大模型业务场景</p>
	UseCase *int64 `json:"UseCase,omitnil,omitempty" name:"UseCase"`

	// <p>gzip开关。0：关闭 1：默认值，打开。</p>
	Gzip *int64 `json:"Gzip,omitnil,omitempty" name:"Gzip"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *AddSpartaProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddSpartaProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "CertType")
	delete(f, "IsCdn")
	delete(f, "UpstreamType")
	delete(f, "IsWebsocket")
	delete(f, "LoadBalance")
	delete(f, "Ports")
	delete(f, "IsKeepAlive")
	delete(f, "InstanceID")
	delete(f, "HttpsRewrite")
	delete(f, "IsHttp2")
	delete(f, "ActiveCheck")
	delete(f, "CipherTemplate")
	delete(f, "Cert")
	delete(f, "PrivateKey")
	delete(f, "SSLId")
	delete(f, "ResourceId")
	delete(f, "IpHeaders")
	delete(f, "UpstreamScheme")
	delete(f, "HttpsUpstreamPort")
	delete(f, "IsGray")
	delete(f, "GrayAreas")
	delete(f, "UpstreamDomain")
	delete(f, "SrcList")
	delete(f, "Edition")
	delete(f, "Anycast")
	delete(f, "Weights")
	delete(f, "TLSVersion")
	delete(f, "Ciphers")
	delete(f, "ProxyConnectTimeout")
	delete(f, "ProxyReadTimeout")
	delete(f, "ProxySendTimeout")
	delete(f, "SniType")
	delete(f, "SniHost")
	delete(f, "XFFReset")
	delete(f, "Note")
	delete(f, "UpstreamHost")
	delete(f, "ProxyBuffer")
	delete(f, "ProbeStatus")
	delete(f, "GmType")
	delete(f, "GmCertType")
	delete(f, "GmCert")
	delete(f, "GmPrivateKey")
	delete(f, "GmEncCert")
	delete(f, "GmEncPrivateKey")
	delete(f, "GmSSLId")
	delete(f, "UpstreamPolicy")
	delete(f, "UpstreamRules")
	delete(f, "UseCase")
	delete(f, "Gzip")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddSpartaProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddSpartaProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddSpartaProtectionResponse struct {
	*tchttp.BaseResponse
	Response *AddSpartaProtectionResponseParams `json:"Response"`
}

func (r *AddSpartaProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddSpartaProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AfterPayInstanceInfo struct {
	// <p>用户appid</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>实例唯一ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>实例对应资源ID，计费使用</p>
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>实例版本，后付费实例固定为 llm-sdk-waf</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>实例所属地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>付费模式，后付费实例为 0</p>
	PayMode *uint64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>实例过期时间</p>
	ValidTime *string `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// <p>实例开始时间</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>计费项</p>
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// <p>自动续费标识。<br>0：关闭<br>1：开启</p>
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>实例套餐版本</p>
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// <p>实例修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>域名数量上限</p>
	SubDomainLimit *uint64 `json:"SubDomainLimit,omitnil,omitempty" name:"SubDomainLimit"`

	// <p>主域名数量上限</p>
	MainDomainLimit *uint64 `json:"MainDomainLimit,omitnil,omitempty" name:"MainDomainLimit"`

	// <p>qps弹性计费上限</p>
	ElasticBilling *uint64 `json:"ElasticBilling,omitnil,omitempty" name:"ElasticBilling"`

	// <p>攻击日志投递开关</p>
	AttackLogPost *int64 `json:"AttackLogPost,omitnil,omitempty" name:"AttackLogPost"`

	// <p>api安全是否购买</p>
	APISecurity *uint64 `json:"APISecurity,omitnil,omitempty" name:"APISecurity"`

	// <p>是否api 安全试用</p>
	IsAPISecurityTrial *uint64 `json:"IsAPISecurityTrial,omitnil,omitempty" name:"IsAPISecurityTrial"`

	// <p>实例延期释放标识</p>
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`

	// <p>1是基础2025版本；0不是</p>
	BasicFlag *uint64 `json:"BasicFlag,omitnil,omitempty" name:"BasicFlag"`

	// <p>大模型安全「后付费」资源信息，结构与内容与 DescribeInstances 的 InstanceDetail.LLMPkg 保持一致</p>
	LLMPkg *LLMPkg `json:"LLMPkg,omitnil,omitempty" name:"LLMPkg"`

	// <p>LLM实例当天4个计费模块token消耗量及近7天趋势（仅后付费llm-sdk-waf实例返回）</p>
	LLMTokenUsage *LLMTokenUsage `json:"LLMTokenUsage,omitnil,omitempty" name:"LLMTokenUsage"`

	// <p>弹性计费开关。<br>0：关闭<br>1：开启</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>已配置域名个数。</p><p>按量后付费基础安全实例（Edition为sparta-waf或clb-waf）返回实时去重后的接入域名数，统计范围覆盖SaaS接入域名、云原生防护对象（含默认虚拟域名）与四层REIP接入域名，同一域名多条接入记录只计一次。</p>
	DomainCount *uint64 `json:"DomainCount,omitnil,omitempty" name:"DomainCount"`

	// <p>已配置主域名个数。</p><p>按接入域名归属的主域名去重统计；未接入任何域名时为0。</p>
	MainDomainCount *uint64 `json:"MainDomainCount,omitnil,omitempty" name:"MainDomainCount"`

	// <p>实例当前实时开启的专家规则数量。统计口径：接入一个防护对象（域名）即默认计1个专家规则，即等于该实例的实时接入域名数DomainCount；未接入任何对象时为0。</p><p>仅按量后付费基础安全实例（Edition为sparta-waf或clb-waf）返回，其余实例类型固定为0。</p><p>该值为实时快照，与账单接口DescribeWafPostpaidBillDetail返回的小时计量值ExpertUsage可能存在差异。</p>
	ExpertRuleCount *uint64 `json:"ExpertRuleCount,omitnil,omitempty" name:"ExpertRuleCount"`

	// <p>实例下所有接入域名的实时自定义规则条数之和。统计范围包含自定义策略、规则白名单、IP封禁、自定义CC、紧急CC、地域封禁、防信息泄露、防篡改、IP黑白名单等模块；同一条批量规则命中该实例下N个域名时计N条。</p><p>仅按量后付费基础安全实例（Edition为sparta-waf或clb-waf）返回，其余实例类型固定为0。</p><p>该值为实时快照且不做多实例平分，与账单接口DescribeWafPostpaidBillDetail返回的小时计量值CustomUsage可能存在差异。</p>
	CustomRuleCount *uint64 `json:"CustomRuleCount,omitnil,omitempty" name:"CustomRuleCount"`

	// <p>实例30天内QPS峰值</p>
	MaxQPS *uint64 `json:"MaxQPS,omitnil,omitempty" name:"MaxQPS"`

	// <p>qps扩展包信息</p>
	QPS *QPSPackageNew `json:"QPS,omitnil,omitempty" name:"QPS"`

	// <p>域名扩展包信息</p>
	DomainPkg *DomainPackageNew `json:"DomainPkg,omitnil,omitempty" name:"DomainPkg"`

	// <p>业务安全包</p>
	FraudPkg *FraudPkg `json:"FraudPkg,omitnil,omitempty" name:"FraudPkg"`

	// <p>Bot资源包</p>
	BotPkg *BotPkg `json:"BotPkg,omitnil,omitempty" name:"BotPkg"`

	// <p>bot的qps详情</p>
	BotQPS *BotQPS `json:"BotQPS,omitnil,omitempty" name:"BotQPS"`

	// <p>带宽峰值，单位为B/s(字节每秒)</p>
	MaxBandwidth *uint64 `json:"MaxBandwidth,omitnil,omitempty" name:"MaxBandwidth"`

	// <p>购买的qps规格</p>
	QpsStandard *uint64 `json:"QpsStandard,omitnil,omitempty" name:"QpsStandard"`

	// <p>购买的带宽规格</p>
	BandwidthStandard *uint64 `json:"BandwidthStandard,omitnil,omitempty" name:"BandwidthStandard"`

	// <p>实例状态</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例沙箱qps值</p>
	SandboxQps *uint64 `json:"SandboxQps,omitnil,omitempty" name:"SandboxQps"`

	// <p>重保包</p>
	MajorEventsPkg *MajorEventsPkg `json:"MajorEventsPkg,omitnil,omitempty" name:"MajorEventsPkg"`

	// <p>混合云子节点包</p>
	HybridPkg *HybridPkg `json:"HybridPkg,omitnil,omitempty" name:"HybridPkg"`

	// <p>API安全资源包</p>
	ApiPkg *ApiPkg `json:"ApiPkg,omitnil,omitempty" name:"ApiPkg"`

	// <p>小程序安全加速包</p>
	MiniPkg *MiniPkg `json:"MiniPkg,omitnil,omitempty" name:"MiniPkg"`

	// <p>小程序qps规格</p>
	MiniQpsStandard *uint64 `json:"MiniQpsStandard,omitnil,omitempty" name:"MiniQpsStandard"`

	// <p>小程序qps峰值</p>
	MiniMaxQPS *uint64 `json:"MiniMaxQPS,omitnil,omitempty" name:"MiniMaxQPS"`

	// <p>最近一次超量时间</p>
	LastQpsExceedTime *string `json:"LastQpsExceedTime,omitnil,omitempty" name:"LastQpsExceedTime"`

	// <p>小程序安全接入ID数量扩张包</p>
	MiniExtendPkg *MiniExtendPkg `json:"MiniExtendPkg,omitnil,omitempty" name:"MiniExtendPkg"`

	// <p>最近3天最大qps</p>
	Last3MaxQPS *uint64 `json:"Last3MaxQPS,omitnil,omitempty" name:"Last3MaxQPS"`

	// <p>最近3天最大带宽</p>
	Last3MaxBandwidth *uint64 `json:"Last3MaxBandwidth,omitnil,omitempty" name:"Last3MaxBandwidth"`

	// <p>过去7天小程序流量最大带宽，单位Byte/s，仅开启小程序安全时有值。转换为Mbps请使用 *8/1000/1000（十进制），不要使用MaxBandwidth所用的*8/1024/1024（二进制），否则会有约4.63%的偏差</p>
	Last7MaxMiniBandwidth *uint64 `json:"Last7MaxMiniBandwidth,omitnil,omitempty" name:"Last7MaxMiniBandwidth"`

	// <p>小程序带宽上限，单位Mbps，仅开启小程序安全时有值</p>
	MiniBandwidthStandard *uint64 `json:"MiniBandwidthStandard,omitnil,omitempty" name:"MiniBandwidthStandard"`

	// <p>重保增强包</p>
	MajorEventsProPkg *MajorEventsProPkg `json:"MajorEventsProPkg,omitnil,omitempty" name:"MajorEventsProPkg"`

	// <p>实例的网络配置</p>
	NetworkConfig *NetworkConfig `json:"NetworkConfig,omitnil,omitempty" name:"NetworkConfig"`

	// <p>RCE设备安全信息包</p>
	RCEPkg *RCEPkg `json:"RCEPkg,omitnil,omitempty" name:"RCEPkg"`

	// <p>超量策略。0：超量沙箱<br>1：超量限流</p>
	ExceedPolicy *int64 `json:"ExceedPolicy,omitnil,omitempty" name:"ExceedPolicy"`

	// <p>弹性资源Id</p>
	ElasticResourceId *string `json:"ElasticResourceId,omitnil,omitempty" name:"ElasticResourceId"`

	// <p>预付费大模型安全信息包</p>
	LLMMonPkg *LLMMonPkg `json:"LLMMonPkg,omitnil,omitempty" name:"LLMMonPkg"`

	// <p>地域id</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>BOT安全护航信息</p>
	BotSecurityPkg *BotSecurityPkg `json:"BotSecurityPkg,omitnil,omitempty" name:"BotSecurityPkg"`

	// <p>BOT安全监测资源信息</p>
	BotMonitorPkg *BotMonitorPkg `json:"BotMonitorPkg,omitnil,omitempty" name:"BotMonitorPkg"`

	// <p>独享ip资源信息</p>
	DedicatedIPPkg *DedicatedIPPkg `json:"DedicatedIPPkg,omitnil,omitempty" name:"DedicatedIPPkg"`

	// <p>已经配置独享ip的数量</p>
	DedicatedIPCount *int64 `json:"DedicatedIPCount,omitnil,omitempty" name:"DedicatedIPCount"`

	// <p>标签结构体</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// <p>RCE QPS扩展包</p>
	RCEExtendPkg *RCEExtendPkg `json:"RCEExtendPkg,omitnil,omitempty" name:"RCEExtendPkg"`
}

type AnonymousInfo struct {
	// <p>操作列表，支持trackLog(JS/HTTP上传日志  )和realtimeProducer(kafka协议上传日志)</p>
	Operations []*string `json:"Operations,omitnil,omitempty" name:"Operations"`

	// <p>条件列表</p>
	Conditions []*ConditionInfo `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type ApiAsset struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 请求方法
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 场景
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 数据标签
	Label []*string `json:"Label,omitnil,omitempty" name:"Label"`

	// 过去7天是否活跃
	Active *bool `json:"Active,omitnil,omitempty" name:"Active"`

	// 最近更新时间
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// api发现时间
	InsertTime *uint64 `json:"InsertTime,omitnil,omitempty" name:"InsertTime"`

	// 资产状态，1:新发现，2，确认中，3，已确认，4，已下线，5，已忽略
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 风险等级，100,200,300对应低中高
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 近30天调用量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 是否鉴权，1标识是，0表示否
	IsAuth *int64 `json:"IsAuth,omitnil,omitempty" name:"IsAuth"`

	// 如果添加了api入参检测规则，则此id返回值不为0
	ApiRequestRuleId *int64 `json:"ApiRequestRuleId,omitnil,omitempty" name:"ApiRequestRuleId"`

	// 如果添加了api限流规则，则此id返回值不为0
	ApiLimitRuleId *int64 `json:"ApiLimitRuleId,omitnil,omitempty" name:"ApiLimitRuleId"`

	// 对象接入和泛域名接入时，展示host列表
	HostList []*string `json:"HostList,omitnil,omitempty" name:"HostList"`
}

type ApiDataFilter struct {
	// 数据标签，是否活跃，功能场景
	Entity *string `json:"Entity,omitnil,omitempty" name:"Entity"`

	// 等于
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 日期，手机号，邮箱等
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 风险等级
	ValueList []*string `json:"ValueList,omitnil,omitempty" name:"ValueList"`
}

type ApiDetailSampleHistory struct {
	// 样例名称
	SampleNme *string `json:"SampleNme,omitnil,omitempty" name:"SampleNme"`

	// 请求样例
	RepLog *string `json:"RepLog,omitnil,omitempty" name:"RepLog"`

	// 响应样例
	RspLog *string `json:"RspLog,omitnil,omitempty" name:"RspLog"`

	// 完整请求样例
	FullReqLog *string `json:"FullReqLog,omitnil,omitempty" name:"FullReqLog"`
}

type ApiEvent struct {
	// 事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 事件类型
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// 事件等级，100,200,300对应低中高
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 处置状态，1:新发现，2，确认中，3，已确认，4，已下线，5，已忽略
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 发现时间
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 更新时间
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 关联的api
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 请求方式
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 事件来源，custom标识自定义
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type ApiEventSample struct {
	// <p>攻击样本的请求部分</p>
	Request *string `json:"Request,omitnil,omitempty" name:"Request"`

	// <p>攻击样本的响应</p>
	Response *string `json:"Response,omitnil,omitempty" name:"Response"`

	// <p>攻击样本状态码</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ApiGuardContent struct {
	// <p>prompt</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`
}

type ApiNameMethod struct {
	// api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// api请求方式
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// api近30天请求数量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// api标签
	Label []*string `json:"Label,omitnil,omitempty" name:"Label"`
}

type ApiNameOp struct {
	// 匹配值列表
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`

	// 匹配方式，如属于和正则等
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 手动筛选的时候，要传该结构体
	ApiNameMethod []*ApiNameMethod `json:"ApiNameMethod,omitnil,omitempty" name:"ApiNameMethod"`
}

type ApiParameterType struct {
	// 参数名称
	ParameterName *string `json:"ParameterName,omitnil,omitempty" name:"ParameterName"`

	// 参数类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 参数位置
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// 数据标签(敏感字段)
	Label []*string `json:"Label,omitnil,omitempty" name:"Label"`

	// 时间戳
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 备注信息
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 来源是请求或者响应
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 是否需要泛化 ，0表示不需要，1表示需要
	IsPan *int64 `json:"IsPan,omitnil,omitempty" name:"IsPan"`

	// 是否鉴权，1表示是，0表示否
	IsAuth *int64 `json:"IsAuth,omitnil,omitempty" name:"IsAuth"`
}

type ApiPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// api安全7天试用标识。1试用。0没试用
	IsAPISecurityTrial *int64 `json:"IsAPISecurityTrial,omitnil,omitempty" name:"IsAPISecurityTrial"`
}

type ApiSecAttackSource struct {
	// <p>攻击来源ip</p>
	SrcIp *string `json:"SrcIp,omitnil,omitempty" name:"SrcIp"`

	// <p>威胁等级</p>
	EventLevel *string `json:"EventLevel,omitnil,omitempty" name:"EventLevel"`

	// <p>BOT标签</p>
	BotLabel *string `json:"BotLabel,omitnil,omitempty" name:"BotLabel"`

	// <p>变更时间</p>
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>地理位置</p>
	City *string `json:"City,omitnil,omitempty" name:"City"`

	// <p>开始时间</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>关联事件数量</p>
	EventCount *int64 `json:"EventCount,omitnil,omitempty" name:"EventCount"`

	// <p>攻击数量</p>
	AttackCount *int64 `json:"AttackCount,omitnil,omitempty" name:"AttackCount"`

	// <p>缺失参数名，当事件类型是缺失参数名，缺失参数名和密码时，返回此字段</p>
	MissUserName *string `json:"MissUserName,omitnil,omitempty" name:"MissUserName"`

	// <p>当是水平越权和垂直越权时，返回此字段</p>
	AttackDetail []*string `json:"AttackDetail,omitnil,omitempty" name:"AttackDetail"`

	// <p>缺失密码参数，当事件类型是缺失参数名，缺失参数名和密码时，返回此字段</p>
	MissPassword *string `json:"MissPassword,omitnil,omitempty" name:"MissPassword"`

	// <p>事件描述</p>
	EventDescription *string `json:"EventDescription,omitnil,omitempty" name:"EventDescription"`

	// <p>事件描述(英文)</p>
	EventDescriptionEng *string `json:"EventDescriptionEng,omitnil,omitempty" name:"EventDescriptionEng"`

	// <p>攻击样本</p>
	Sample *ApiEventSample `json:"Sample,omitnil,omitempty" name:"Sample"`
}

type ApiSecCustomEventRule struct {
	// 规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 开关，1：开，0:关
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// api匹配列表
	ApiNameOp []*ApiNameOp `json:"ApiNameOp,omitnil,omitempty" name:"ApiNameOp"`

	// 事件详情
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 时间戳，出参有该值，入参不需要传没有
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 匹配规则列表
	MatchRuleList []*ApiSecSceneRuleEntry `json:"MatchRuleList,omitnil,omitempty" name:"MatchRuleList"`

	// 统计规则列表
	StatRuleList []*ApiSecSceneRuleEntry `json:"StatRuleList,omitnil,omitempty" name:"StatRuleList"`

	// 访问频次，第一个字段表示次数，第二个字段表示分钟
	ReqFrequency []*int64 `json:"ReqFrequency,omitnil,omitempty" name:"ReqFrequency"`

	// 风险等级，取值为100,200,300，分别表示低位、中危、高危
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// 规则来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type ApiSecCustomSensitiveRule struct {
	// 参数位置
	Position []*string `json:"Position,omitnil,omitempty" name:"Position"`

	// 匹配条件
	MatchKey *string `json:"MatchKey,omitnil,omitempty" name:"MatchKey"`

	// 匹配值
	MatchValue []*string `json:"MatchValue,omitnil,omitempty" name:"MatchValue"`

	// 风险等级
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 匹配符号，当匹配条件为关键字匹配和字符匹配的时候传该值,可传多个
	MatchCond []*string `json:"MatchCond,omitnil,omitempty" name:"MatchCond"`

	// 规则是否泛化，默认0表示不泛化
	IsPan *int64 `json:"IsPan,omitnil,omitempty" name:"IsPan"`
}

type ApiSecEventChange struct {
	// 变更人
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 变更的状态
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 时间戳
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type ApiSecExcludeRule struct {
	// 规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 匹配类型，regex、prefix、suffix、contain匹配模式
	MatchType *string `json:"MatchType,omitnil,omitempty" name:"MatchType"`

	// 匹配内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 状态开关
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则更新时间
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type ApiSecExtractRule struct {
	// 规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 请求方法列表
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// 开关状态，0是关，1是开
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 正则匹配内容
	Regex *string `json:"Regex,omitnil,omitempty" name:"Regex"`

	// 10更新时间戳
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type ApiSecKey struct {
	// api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 请求方法
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`
}

type ApiSecPrivilegeRule struct {
	// 规则名称，不可重复
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 1:开，0:关
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 最多输入20个api
	ApiName []*string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 鉴权位置
	Position *string `json:"Position,omitnil,omitempty" name:"Position"`

	// 鉴权参数列表
	ParameterList []*string `json:"ParameterList,omitnil,omitempty" name:"ParameterList"`

	// 更新时间戳
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 规则来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 带有匹配方式的api列表
	ApiNameOp []*ApiNameOp `json:"ApiNameOp,omitnil,omitempty" name:"ApiNameOp"`

	// 应用对象取值，1表示手动填写，2表示从api资产中获取
	Option *uint64 `json:"Option,omitnil,omitempty" name:"Option"`
}

type ApiSecSceneRule struct {
	// 场景名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 开关状态，1表示开，0表示关
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 更新时间，10位时间戳
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 规则列表
	RuleList []*ApiSecSceneRuleEntry `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 规则来源，系统内置:OS
	// 客户自定义：custom
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type ApiSecSceneRuleEntry struct {
	// 匹配字段
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 匹配值
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`

	// 操作符
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 当匹配字段是get参数值，post参数值，cookie参数值，header参数值，rsp参数值的时候，可填充此字段
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ApiSecSensitiveRule struct {
	// 身份证号，唯一主键
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 表示OS系统内置，"custom"表示客户自定义
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 开关状态，0：表示关，1表示开
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 风险等级，100，200,300表示低中高三个等级
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 修改时间，默认0，表示没有进行修改
	Timestamp *uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 自定义规则部分
	CustomRule *ApiSecCustomSensitiveRule `json:"CustomRule,omitnil,omitempty" name:"CustomRule"`

	// 是否泛化 0:不泛化，1:泛化
	IsPan *int64 `json:"IsPan,omitnil,omitempty" name:"IsPan"`
}

type ApiSecSensitiveWhiteField struct {
	// <p>字段名称</p>
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// <p>字段位置</p>
	FieldType *string `json:"FieldType,omitnil,omitempty" name:"FieldType"`

	// <p>敏感数据类型列表</p>
	SensitiveTypes []*string `json:"SensitiveTypes,omitnil,omitempty" name:"SensitiveTypes"`
}

type ApiSecSensitiveWhiteRule struct {
	// <p>白名单规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>加白对象配置</p>
	ApiNameOp []*ApiNameOp `json:"ApiNameOp,omitnil,omitempty" name:"ApiNameOp"`

	// <p>加白模式</p><p>枚举值：</p><ul><li>1： 对整个API加白</li><li>2： 对指定字段加白</li></ul>
	WhiteMode *int64 `json:"WhiteMode,omitnil,omitempty" name:"WhiteMode"`

	// <p>加白字段配置列表</p>
	WhiteFields []*ApiSecSensitiveWhiteField `json:"WhiteFields,omitnil,omitempty" name:"WhiteFields"`

	// <p>规则开关</p><p>枚举值：</p><ul><li>0： 关</li><li>1： 开</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>修改时间</p><p>单位：s</p>
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type Area struct {
	// 国家，除了标准的国家外还支持国内、国外这两个特殊的标识
	Country *string `json:"Country,omitnil,omitempty" name:"Country"`

	// 省份
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 城市
	City *string `json:"City,omitnil,omitempty" name:"City"`
}

type AreaBanRule struct {
	// 状态 0：未开启地域封禁、1：开启地域封禁
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 数据来源 custom：自定义(默认)、batch：批量防护
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 配置的地域列表
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 如果是周期任务类型，那么表示周期的类型，支持 Week：按周、Month：按月
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 地域信息的语言，支持cn、en，默认为中文cn
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type AttackLogInfo struct {
	// <p>攻击日志的详情内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>日志文件名称</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>日志来源</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>日志时间</p>
	TimeStamp *string `json:"TimeStamp,omitnil,omitempty" name:"TimeStamp"`
}

type AutoDenyDetail struct {
	// 攻击封禁类型标签
	AttackTags []*string `json:"AttackTags,omitnil,omitempty" name:"AttackTags"`

	// 攻击次数阈值
	AttackThreshold *int64 `json:"AttackThreshold,omitnil,omitempty" name:"AttackThreshold"`

	// 自动封禁状态
	DefenseStatus *int64 `json:"DefenseStatus,omitnil,omitempty" name:"DefenseStatus"`

	// 攻击时间阈值
	TimeThreshold *int64 `json:"TimeThreshold,omitnil,omitempty" name:"TimeThreshold"`

	// 自动封禁时间
	DenyTimeThreshold *int64 `json:"DenyTimeThreshold,omitnil,omitempty" name:"DenyTimeThreshold"`

	// 最后更新时间
	LastUpdateTime *string `json:"LastUpdateTime,omitnil,omitempty" name:"LastUpdateTime"`
}

type BatchCustomRuleListData struct {
	// 规则列表
	List []*BatchCustomRuleListItem `json:"List,omitnil,omitempty" name:"List"`

	// 列表总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`
}

type BatchCustomRuleListItem struct {
	// <p>规则Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向，5代表JS校验</p>
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>加白模块</p>
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// <p>有效期</p>
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>重定向地址</p>
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// <p>优先级</p>
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// <p>开关状态</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>域名列表</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>策略列表</p>
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// <p>事件Id</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>生效状态</p>
	ValidStatus *uint64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>规则执行的方式，TimedJob为定时执行，CronJob为周期执行</p>
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// <p>定时任务配置</p>
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// <p>周期任务粒度</p>
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// <p>标签</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>页面ID</p>
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// <p>匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系</p>
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// <p>动作灰度的比例</p>
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// <p>防护对象组ID</p>
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

type BatchCustomWhiteRule struct {
	// 规则ID
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的模块，owasp：Web防护-规则引擎、ai：Web防护-AI引擎、ip_auto_deny：IP封禁、geoip：访问控制-地域封禁、acl：访问控制-自定义规则、cc：CC防护、antileakage：信息防泄漏防护、bwip：IP黑白名单、botrpc：BOT防护、api：API安全、applet：小程序防护
	Bypass []*string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 周期任务的类型
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 域名列表，如果绑定的是批量域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 防护对象组ID列表，如果绑定的是防护对象组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 生效状态，1：生效中、0：未生效
	ValidStatus *uint64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 规则创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 规则更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 规则开关状态，1：开启、0：关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type BatchDomainResult struct {
	// 批量操作中失败的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 操作失败的原因
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type BatchIpAccessControlData struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 黑白名单条目
	Res []*BatchIpAccessControlItem `json:"Res,omitnil,omitempty" name:"Res"`
}

type BatchIpAccessControlItem struct {
	// mongo表自增Id
	//
	// Deprecated: Id is deprecated.
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 黑名单42或白名单40
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 黑白名单的IP
	//
	// Deprecated: Ip is deprecated.
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// batch为批量域名，batch-group为防护对象组
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 修改时间
	TsVersion *uint64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// 超时时间
	ValidTs *int64 `json:"ValidTs,omitnil,omitempty" name:"ValidTs"`

	// 域名列表
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// 黑白名单规则 ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// IP列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 周期任务类型
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 定时任务配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 生效状态
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 防护对象组ID列表，如果绑定的是防护对象组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

// Predefined struct for user
type BatchOperateUserSignatureRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 0:关闭，1:开启，2:仅观察
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 如果SelectedAll为true，则表示反选的规则，否则表示手动选择的规则ID
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// 仅观察原因
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 是否全选
	SelectedAll *bool `json:"SelectedAll,omitnil,omitempty" name:"SelectedAll"`

	// 过滤
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type BatchOperateUserSignatureRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 0:关闭，1:开启，2:仅观察
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 如果SelectedAll为true，则表示反选的规则，否则表示手动选择的规则ID
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// 仅观察原因
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 是否全选
	SelectedAll *bool `json:"SelectedAll,omitnil,omitempty" name:"SelectedAll"`

	// 过滤
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *BatchOperateUserSignatureRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchOperateUserSignatureRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "RuleIds")
	delete(f, "Reason")
	delete(f, "SelectedAll")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchOperateUserSignatureRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchOperateUserSignatureRulesResponseParams struct {
	// 操作结果
	CommonRsp *CommonRspData `json:"CommonRsp,omitnil,omitempty" name:"CommonRsp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchOperateUserSignatureRulesResponse struct {
	*tchttp.BaseResponse
	Response *BatchOperateUserSignatureRulesResponseParams `json:"Response"`
}

func (r *BatchOperateUserSignatureRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchOperateUserSignatureRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BotActionScopeRuleEntry struct {
	// 参数
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 匹配符
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 参数值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 对于头部字段匹配value的时候指定的头部名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 470后使用此字段存储多值
	ValueArray []*string `json:"ValueArray,omitnil,omitempty" name:"ValueArray"`
}

type BotDataFilter struct {
	// 查询维度
	Entity *string `json:"Entity,omitnil,omitempty" name:"Entity"`

	// 操作符
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 操作值，多个值用
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type BotIdConfig struct {
	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则开关
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 动作配置
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 规则名称
	BotId *string `json:"BotId,omitnil,omitempty" name:"BotId"`

	// 重定向路径
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`
}

type BotIdDetail struct {
	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	BotId *string `json:"BotId,omitnil,omitempty" name:"BotId"`

	// 规则开关
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则动作
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 风险等级
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// "cbe-01": "爬虫型BOT",
	// 	"cbe-02": "刷量型BOT",
	// 	"cbe-03": "账号穷举型BOT",
	// 	"cbe-04": "恶意扫描型BOT",
	// 	"cbe-05": "DDoS型BOT",
	// 	"cbe-06": "垃圾邮件发送型BOT",
	// 	"cbe-07": "社交媒体自动化型BOT",
	// 	"cbe-08": "竞争对手数据收集型BOT",
	// 	"cbe-09": "恶意软件传播型BOT"
	BotIdType *string `json:"BotIdType,omitnil,omitempty" name:"BotIdType"`

	// 修改时间
	ModifyTime *int64 `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 插入时间
	InsertTime *int64 `json:"InsertTime,omitnil,omitempty" name:"InsertTime"`

	// 规则描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 影响
	Influence *string `json:"Influence,omitnil,omitempty" name:"Influence"`

	// 重定向路径
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 是否关联事件
	HasEvent *bool `json:"HasEvent,omitnil,omitempty" name:"HasEvent"`
}

type BotIdStat struct {
	// 模式：观察/拦截/自定义
	Pattern *string `json:"Pattern,omitnil,omitempty" name:"Pattern"`

	// 规则总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 配置观察的规则数
	MonitorCount *int64 `json:"MonitorCount,omitnil,omitempty" name:"MonitorCount"`

	// 配置拦截的规则数
	InterceptCount *int64 `json:"InterceptCount,omitnil,omitempty" name:"InterceptCount"`

	// 配置重定向的规则数
	RedirectCount *int64 `json:"RedirectCount,omitnil,omitempty" name:"RedirectCount"`

	// 配置人机识别的规则数
	CaptchaCount *int64 `json:"CaptchaCount,omitnil,omitempty" name:"CaptchaCount"`

	// 全局防护等级
	ProtectLevel *string `json:"ProtectLevel,omitnil,omitempty" name:"ProtectLevel"`

	// 全局重定向路径
	GlobalRedirect *string `json:"GlobalRedirect,omitnil,omitempty" name:"GlobalRedirect"`

	// JS挑战的数目
	JsChallengeCount *int64 `json:"JsChallengeCount,omitnil,omitempty" name:"JsChallengeCount"`
}

type BotMonitorPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

type BotPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 子产品code
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 购买页bot6折
	BotCPWaf *int64 `json:"BotCPWaf,omitnil,omitempty" name:"BotCPWaf"`

	// 控制台买bot5折
	BotNPWaf *int64 `json:"BotNPWaf,omitnil,omitempty" name:"BotNPWaf"`

	// 7天bot试用标识 1 试用 0 没有试用
	IsBotTrial *int64 `json:"IsBotTrial,omitnil,omitempty" name:"IsBotTrial"`
}

type BotQPS struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 有效时间
	ValidTime *string `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 资源数量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 资源所在地区
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 使用qps的最大值
	MaxBotQPS *uint64 `json:"MaxBotQPS,omitnil,omitempty" name:"MaxBotQPS"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type BotSceneActionRule struct {
	// 动作策略ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 动作策略名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 策略优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 策略生效状态
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 分数范围
	Score []*BotScoreRuleEntry `json:"Score,omitnil,omitempty" name:"Score"`

	// 100-宽松、200-中等、300-严格、0-自定义
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 生效范围，为空表示全部范围
	Scope []*BotActionScopeRuleEntry `json:"Scope,omitnil,omitempty" name:"Scope"`

	// default：默认创建 custom：自定义创建
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 匹配范围类型：全局匹配 or 自定义匹配范围
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// 匹配条件间的与或关系
	ActionMatchType *string `json:"ActionMatchType,omitnil,omitempty" name:"ActionMatchType"`
}

type BotSceneInfo struct {
	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 场景类型，default:默认场景,custom:非默认场景
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 场景名
	SceneName *string `json:"SceneName,omitnil,omitempty" name:"SceneName"`

	// 更新时间
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 场景模板类型，登录: login  秒杀:seckill  爬内容：crawl 自定义: custom
	BusinessType []*string `json:"BusinessType,omitnil,omitempty" name:"BusinessType"`

	// 客户端类型，浏览器/H5 : browser  小程序: miniApp  App:
	ClientType []*string `json:"ClientType,omitnil,omitempty" name:"ClientType"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 匹配范围
	MatchCondition []*BotSceneMatchCondition `json:"MatchCondition,omitnil,omitempty" name:"MatchCondition"`

	// 场景开关
	SceneStatus *bool `json:"SceneStatus,omitnil,omitempty" name:"SceneStatus"`

	// 前端对抗开关
	JsInjectStatus *bool `json:"JsInjectStatus,omitnil,omitempty" name:"JsInjectStatus"`

	// AI开关
	AIStatus *bool `json:"AIStatus,omitnil,omitempty" name:"AIStatus"`

	// TI开关
	TIStatus *bool `json:"TIStatus,omitnil,omitempty" name:"TIStatus"`

	// 智能统计开关
	StatisticStatus *bool `json:"StatisticStatus,omitnil,omitempty" name:"StatisticStatus"`

	// 动作策略数量
	ActionRuleCount *int64 `json:"ActionRuleCount,omitnil,omitempty" name:"ActionRuleCount"`

	// 自定义规则数量
	UCBCount *int64 `json:"UCBCount,omitnil,omitempty" name:"UCBCount"`

	// 场景的匹配范围，global-全部匹配 custom-自定义匹配范围
	MatchType *string `json:"MatchType,omitnil,omitempty" name:"MatchType"`

	// 匹配条件间的与或关系
	ActionMatchType *string `json:"ActionMatchType,omitnil,omitempty" name:"ActionMatchType"`

	// UA模块开关
	UAStatus *bool `json:"UAStatus,omitnil,omitempty" name:"UAStatus"`

	// 简易模式场景：前端对抗对应mysql的记录id
	JsInjectRuleId *int64 `json:"JsInjectRuleId,omitnil,omitempty" name:"JsInjectRuleId"`

	// 简易模式场景：前端对抗配置动作
	JsInjectAction *int64 `json:"JsInjectAction,omitnil,omitempty" name:"JsInjectAction"`

	// 简易模式场景：前端对抗重定向路径
	JsInjectRedirect *string `json:"JsInjectRedirect,omitnil,omitempty" name:"JsInjectRedirect"`

	// 简易模式场景：动作策略信息  PS:简易模式只有一个动作策略
	ActionRuleList []*BotSceneActionRule `json:"ActionRuleList,omitnil,omitempty" name:"ActionRuleList"`

	// 简易模式场景：monitor-观察 intercept-拦截 custom-自定义
	BotIdPattern *string `json:"BotIdPattern,omitnil,omitempty" name:"BotIdPattern"`

	// 简易模式场景：bot_id规则总数
	BotIdCount *int64 `json:"BotIdCount,omitnil,omitempty" name:"BotIdCount"`

	// 简易模式场景：观察动作的规则总数
	BotIdMonitorCount *int64 `json:"BotIdMonitorCount,omitnil,omitempty" name:"BotIdMonitorCount"`

	// 简易模式场景：拦截动作的规则总数
	BotIdInterceptCount *int64 `json:"BotIdInterceptCount,omitnil,omitempty" name:"BotIdInterceptCount"`

	// 创建场景时选择的规则集
	RuleSetSelection []*string `json:"RuleSetSelection,omitnil,omitempty" name:"RuleSetSelection"`

	// 改场景的bot token列表
	TokenList []*BotToken `json:"TokenList,omitnil,omitempty" name:"TokenList"`

	// 简易模式场景：重定向动作的规则总数
	BotIdRedirectCount *int64 `json:"BotIdRedirectCount,omitnil,omitempty" name:"BotIdRedirectCount"`

	// 简易模式场景：人机识别动作的规则总数
	BotIdCaptchaCount *int64 `json:"BotIdCaptchaCount,omitnil,omitempty" name:"BotIdCaptchaCount"`

	// 简易模式场景：防护等级
	BotIdProtectLevel *string `json:"BotIdProtectLevel,omitnil,omitempty" name:"BotIdProtectLevel"`

	// 简易模式场景：全局重定向路径
	BotIdGlobalRedirect *string `json:"BotIdGlobalRedirect,omitnil,omitempty" name:"BotIdGlobalRedirect"`

	// 简易模式场景：JS校验动作的规则总数
	BotIdJsChallengeCount *int64 `json:"BotIdJsChallengeCount,omitnil,omitempty" name:"BotIdJsChallengeCount"`
}

type BotSceneMatchCondition struct {
	// 匹配参数
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 匹配符
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 匹配值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 对于头部字段匹配value的时候指定的头部名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 470后使用此入参存在多值
	ValueArray []*string `json:"ValueArray,omitnil,omitempty" name:"ValueArray"`
}

type BotScoreRuleEntry struct {
	// 分数区间上限
	Upper *string `json:"Upper,omitnil,omitempty" name:"Upper"`

	// 分数区间下限
	Lower *string `json:"Lower,omitnil,omitempty" name:"Lower"`

	// 处置动作
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 流量标签
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 重定向
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`
}

type BotSecurityPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

type BotStatPointItem struct {
	// 横坐标
	TimeStamp *string `json:"TimeStamp,omitnil,omitempty" name:"TimeStamp"`

	// value的所属对象
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 纵列表
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`

	// Key对应的页面展示内容
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type BotToken struct {
	// 会话名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 会话描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 会话id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 策略的开关状态
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 会话位置
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// 会话key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 会话匹配方式，前缀匹配、后缀匹配等
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 会话更新的时间戳
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 场景列表，内容为空表示全部场景应用
	Scene []*string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// token有效性配置信息
	TokenValidation *TokenValidation `json:"TokenValidation,omitnil,omitempty" name:"TokenValidation"`

	// 1表示开启了禁用嵌套功能
	DisableMultiJson *uint64 `json:"DisableMultiJson,omitnil,omitempty" name:"DisableMultiJson"`
}

type BotTopItem struct {
	// 对应的key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 对应的值
	Value *uint64 `json:"Value,omitnil,omitempty" name:"Value"`

	// key对应的展示描述语
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type CCRuleData struct {
	// cc规则
	Res []*CCRuleItem `json:"Res,omitnil,omitempty" name:"Res"`

	// 规则数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CCRuleItem struct {
	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，24表示JS校验
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 高级模式
	Advance *uint64 `json:"Advance,omitnil,omitempty" name:"Advance"`

	// 时间周期
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 限制次数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 匹配方法
	MatchFunc *uint64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 状态
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 更新时间戳
	TsVersion *uint64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// 匹配url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 策略动作有效时间
	ValidTime *uint64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 高级参数
	OptionsArr *string `json:"OptionsArr,omitnil,omitempty" name:"OptionsArr"`

	// url长度
	Length *uint64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 规则ID
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 关联的Session规则
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type CCRuleItems struct {
	// 名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 模式
	Advance *uint64 `json:"Advance,omitnil,omitempty" name:"Advance"`

	// 限制
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 范围
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 网址
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 匹配类型
	MatchFunc *uint64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，24表示JS校验
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 优先级
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 有效时间
	ValidTime *uint64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 版本
	TsVersion *uint64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// key为匹配字段；args为base64编码后的参数，等于号前为匹配参数，等于号后为匹配内容；match为逻辑符号；encodeflag为参数内容是否编码
	Options *string `json:"Options,omitnil,omitempty" name:"Options"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 关联的Session规则
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 限频方式
	LimitMethod *string `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// cel表达式
	CelRule *string `json:"CelRule,omitnil,omitempty" name:"CelRule"`

	// 逻辑操作符
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 动作灰度比例，默认值100
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 批量cc规则配置的批量域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 批量cc规则使用的批量防护组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 定时任务类型：month or week
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 过期时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 是否生效
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 来源：批量还是单个规则
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type CCRuleLists struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 规则
	Res []*CCRuleItems `json:"Res,omitnil,omitempty" name:"Res"`

	// 规则限制总数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 规则剩余多少可用
	Available *int64 `json:"Available,omitnil,omitempty" name:"Available"`
}

type CacheUrlItems struct {
	// 标识
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 网址
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type CategoryGroup struct {
	// <p>分类</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>总数</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>规则列表</p>
	Rules []*RuleDetail `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type CdcCluster struct {
	// cdc的集群id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// cdc的集群名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type CdcRegion struct {
	// 地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 该地域对应的集群信息
	Clusters []*CdcCluster `json:"Clusters,omitnil,omitempty" name:"Clusters"`
}

type ClawRiskItem struct {
	// 风险类别
	RiskType *string `json:"RiskType,omitnil,omitempty" name:"RiskType"`

	// 规则id
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 分数
	Score *float64 `json:"Score,omitnil,omitempty" name:"Score"`
}

type ClbDomainsInfo struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名唯一ID</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>域名所属实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>域名所属实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>域名所属实例类型</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>waf前是否部署有七层代理服务。 0：没有部署代理服务 1：有部署代理服务，waf将使用XFF获取客户端IP 2：有部署代理服务，waf将使用remote_addr获取客户端IP 3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP</p>
	IsCdn *uint64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// <p>负载均衡类型为clb时，对应的负载均衡器信息</p>
	LoadBalancerSet []*LoadBalancerPackageNew `json:"LoadBalancerSet,omitnil,omitempty" name:"LoadBalancerSet"`

	// <p>负载均衡型WAF的流量模式，1：清洗模式，0：镜像模式</p>
	FlowMode *uint64 `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`

	// <p>域名绑定负载均衡器状态</p>
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// <p>负载均衡类型，clb或者apisix</p>
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`

	// <p>IsCdn=3时，表示自定义header</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>cdc-clb-waf类型WAF的CDC集群信息</p>
	CdcClusters *string `json:"CdcClusters,omitnil,omitempty" name:"CdcClusters"`

	// <p>云类型:public:公有云；private:私有云;hybrid:混合云</p>
	CloudType *string `json:"CloudType,omitnil,omitempty" name:"CloudType"`

	// <p>域名备注信息</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// <p>域名标签</p>
	Labels []*string `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>clbwaf接入状态，0代表“尚无流量接入”，1代表“流量接入”，2代表“CLB监听器已注销”，3代表“配置生效中”，4代表“配置下发失败中”</p>
	AccessStatus *int64 `json:"AccessStatus,omitnil,omitempty" name:"AccessStatus"`

	// <p>标签信息</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`
}

type ClbObject struct {
	// <p>对象ID</p>
	ObjectId *string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>精准域名列表</p>
	PreciseDomains []*string `json:"PreciseDomains,omitnil,omitempty" name:"PreciseDomains"`

	// <p>WAF功能开关状态，0关闭1开启</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>WAF日志开关状态，0关闭1开启</p>
	ClsStatus *int64 `json:"ClsStatus,omitnil,omitempty" name:"ClsStatus"`

	// <p>CLB对象对应的虚拟域名</p>
	VirtualDomain *string `json:"VirtualDomain,omitnil,omitempty" name:"VirtualDomain"`

	// <p>对象名称</p>
	ObjectName *string `json:"ObjectName,omitnil,omitempty" name:"ObjectName"`

	// <p>公网地址</p>
	PublicIp []*string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>内网地址</p>
	PrivateIp []*string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>VPC名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>VPC ID</p>
	Vpc *string `json:"Vpc,omitnil,omitempty" name:"Vpc"`

	// <p>waf实例等级，如果未绑定实例为0</p>
	InstanceLevel *int64 `json:"InstanceLevel,omitnil,omitempty" name:"InstanceLevel"`

	// <p>clb投递开关</p>
	PostCLSStatus *int64 `json:"PostCLSStatus,omitnil,omitempty" name:"PostCLSStatus"`

	// <p>kafka投递开关</p>
	PostCKafkaStatus *int64 `json:"PostCKafkaStatus,omitnil,omitempty" name:"PostCKafkaStatus"`

	// <p>对象类型：CLB:负载均衡器，TSE:云原生网关</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>对象地域<br>对象地域，地域缩写，例如 gz。与 ApRegion 表达同一含义、格式不同</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 对象所在地域，腾讯云标准地域格式
	// 参数格式：形如 ap-guangzhou
	// 与 Region 表达同一含义、格式不同。对象恒为单地域，数组长度恒为 0 或 1
	// 出参在可识别时填充，无法识别时为空
	// 枚举值：
	// ap-guangzhou：广州
	// ap-shanghai：上海
	// ap-beijing：北京
	// ap-chengdu：成都
	// ap-chongqing：重庆
	// ap-hongkong：中国香港
	// ap-nanjing：南京
	// ap-tianjin：天津
	// ap-shenzhen：深圳
	// ap-qingyuan：清远
	// ap-guangzhou-open：广州Open
	// ap-shenzhen-fsi：深圳金融
	// ap-beijing-fsi：北京金融
	// ap-shanghai-fsi：上海金融
	// ap-hangzhou-ec：杭州
	// ap-fuzhou-ec：福州
	// ap-jinan-ec：济南
	// ap-wuhan-ec：武汉
	// ap-changsha-ec：长沙
	// ap-hefei-ec：合肥
	// ap-shenyang-ec：沈阳
	// ap-xian-ec：西安
	// ap-xibei-ec：西北
	// ap-shijiazhuang-ec：石家庄
	// ap-zhengzhou-ec：郑州
	// ap-qingyuan-xinan：清远信安
	// ap-shanghai-adc：上海ADC
	// ap-shanghai-wxp-ops：上海无线城市运营
	// ap-singapore：新加坡
	// ap-seoul：首尔
	// ap-tokyo：东京
	// ap-osaka：大阪
	// ap-mumbai：孟买
	// ap-bangkok：曼谷
	// ap-jakarta：雅加达
	// ap-taipei：台北
	// ap-johorbahru：柔佛巴鲁
	// eu-frankfurt：法兰克福
	// eu-moscow：莫斯科
	// na-ashburn：弗吉尼亚
	// na-siliconvalley：硅谷
	// na-toronto：多伦多
	// sa-saopaulo：圣保罗
	// me-saudi-arabia：沙特阿拉伯
	ApRegion []*string `json:"ApRegion,omitnil,omitempty" name:"ApRegion"`

	// <p>代理状态: 0:不开启,1:以XFF的第一个IP地址作为客户端IP,2:以remote_addr作为客户端IP,3:从指定的头部字段获取客户端IP，字段通过IpHeaders字段给出</p>
	Proxy *uint64 `json:"Proxy,omitnil,omitempty" name:"Proxy"`

	// <p>指定获取客户端IP的头部字段列表。IsCdn为3时有效</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>bot防护开关</p>
	BotStatus *int64 `json:"BotStatus,omitnil,omitempty" name:"BotStatus"`

	// <p>api防护开关</p>
	ApiStatus *int64 `json:"ApiStatus,omitnil,omitempty" name:"ApiStatus"`

	// <p>LLMWAF开关</p>
	LLMStatus *int64 `json:"LLMStatus,omitnil,omitempty" name:"LLMStatus"`

	// <p>对象接入模式，0表示镜像模式，1表示清洗模式，2表示体检模式，默认为清洗模式</p>
	ObjectFlowMode *int64 `json:"ObjectFlowMode,omitnil,omitempty" name:"ObjectFlowMode"`

	// <p>数值形式的私有网络 ID</p>
	NumericalVpcId *int64 `json:"NumericalVpcId,omitnil,omitempty" name:"NumericalVpcId"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>创建时间</p>
	AddTime *string `json:"AddTime,omitnil,omitempty" name:"AddTime"`

	// <p>跨账号时，表示成员账号的appid</p>
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// <p>跨账号时，表示成员账号的uin</p>
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// <p>跨账号时，表示成员账号的昵称</p>
	MemberNickName *string `json:"MemberNickName,omitnil,omitempty" name:"MemberNickName"`

	// <p>标签信息</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// <p>精准域名信息</p>
	PreciseDomainDetails []*DomainInfo `json:"PreciseDomainDetails,omitnil,omitempty" name:"PreciseDomainDetails"`

	// <p>waf接入状态</p>
	WafAccessStatus *int64 `json:"WafAccessStatus,omitnil,omitempty" name:"WafAccessStatus"`

	// <p>备注</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

type ClbWafRegionItem struct {
	// 地域ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 地域中文说明
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 地域英文全拼
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 地域编码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`
}

type Column struct {
	// 列的名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 列的属性
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type CommonRspData struct {
	// 操作结果
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 输出信息
	Msg *string `json:"Msg,omitnil,omitempty" name:"Msg"`
}

type ConditionInfo struct {
	// 条件属性，目前只支持VpcID
	Attributes *string `json:"Attributes,omitnil,omitempty" name:"Attributes"`

	// 条件规则，1:等于，2:不等于
	Rule *uint64 `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 对应条件属性的值
	ConditionValue *string `json:"ConditionValue,omitnil,omitempty" name:"ConditionValue"`
}

// Predefined struct for user
type CreateAccessExportRequestParams struct {
	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 日志导出检索语句
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志导出数量，最大值100w
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 日志导出数据格式。json，csv，默认为json
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 日志导出时间排序。desc，asc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type CreateAccessExportRequest struct {
	*tchttp.BaseRequest
	
	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 日志导出检索语句
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志导出数量，最大值100w
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 日志导出数据格式。json，csv，默认为json
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 日志导出时间排序。desc，asc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *CreateAccessExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccessExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "Count")
	delete(f, "Format")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAccessExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAccessExportResponseParams struct {
	// 日志导出ID。
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAccessExportResponse struct {
	*tchttp.BaseResponse
	Response *CreateAccessExportResponseParams `json:"Response"`
}

func (r *CreateAccessExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccessExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAndUpdateBatchCCRuleRequestParams struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规则ID，新增时填0	
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 状态
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 高级模式（是否使用Session检测），0表示不启用，1表示启用
	Advance *string `json:"Advance,omitnil,omitempty" name:"Advance"`

	// CC检测阈值	
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`

	// CC检测周期	
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，26表示精准人机识别，27表示JS校验
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 优先级	
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 动作有效时间	
	ValidTime *int64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 检测Url	
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// url长度	
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 匹配方法，0表示等于，1表示前缀匹配，2表示包含，3表示不等于，6表示后缀匹配，7表示不包含
	MatchFunc *int64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// CC的匹配条件JSON序列化的字符串，示例：[{"key":"Method","args":["=R0VU"],"match":"0","encodeflag":true}] Key可选值为 Method、Post、Referer、Cookie、User-Agent、CustomHeader、CaptchaRisk、CaptchaDeviceRisk、CaptchaScore match可选值为，当Key为Method的时候可选值为0（等于）、3（不等于）。 Key为Post的时候可选值为0（等于）、3（不等于），Key为Cookie的时候可选值为0（等于）、2（包含），3（不等于）、7（不包含）、 当Key为Referer的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为Cookie的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为User-Agent的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为CustomHeader的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）。 Key为IPLocation时，可选值为13（属于）、14（不属于）。 Key为CaptchaRisk时，可选值为0（等于）、3（不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaDeviceRisk时，可选值为0（等于）、3（不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaScore时，可选值为15（数值等于）、16（数值不等于）、17（数值大于）、18（数值小于）、19（数值大于等于）、20（数值小于等于）、12（存在）、5（不存在）。args用来表示匹配内容，需要设置encodeflag为true，当Key为Post、Cookie、CustomHeader时，用等号=来分别串接Key和Value，并分别用Base64编码，类似YWJj=YWJj。当Key为Referer、User-Agent时，用等号=来串接Value，类似=YWJj。
	OptionsArr *string `json:"OptionsArr,omitnil,omitempty" name:"OptionsArr"`

	// waf版本，sparta-waf或者clb-waf	
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 操作类型	
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 添加规则的来源事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则需要启用的SessionID
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 限频方式	
	LimitMethod *string `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 配置方式的逻辑操作符，and或者or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// cel表达式
	CelRule *string `json:"CelRule,omitnil,omitempty" name:"CelRule"`

	// 动作灰度比例，默认值100
	ActionRatio *int64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 批量规则配置的域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 批量规则配置的防护组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 定时生效类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时生效配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 定时生效类型：month or week
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 过期时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`
}

type CreateAndUpdateBatchCCRuleRequest struct {
	*tchttp.BaseRequest
	
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规则ID，新增时填0	
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 状态
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 高级模式（是否使用Session检测），0表示不启用，1表示启用
	Advance *string `json:"Advance,omitnil,omitempty" name:"Advance"`

	// CC检测阈值	
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`

	// CC检测周期	
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，26表示精准人机识别，27表示JS校验
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 优先级	
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 动作有效时间	
	ValidTime *int64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 检测Url	
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// url长度	
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 匹配方法，0表示等于，1表示前缀匹配，2表示包含，3表示不等于，6表示后缀匹配，7表示不包含
	MatchFunc *int64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// CC的匹配条件JSON序列化的字符串，示例：[{"key":"Method","args":["=R0VU"],"match":"0","encodeflag":true}] Key可选值为 Method、Post、Referer、Cookie、User-Agent、CustomHeader、CaptchaRisk、CaptchaDeviceRisk、CaptchaScore match可选值为，当Key为Method的时候可选值为0（等于）、3（不等于）。 Key为Post的时候可选值为0（等于）、3（不等于），Key为Cookie的时候可选值为0（等于）、2（包含），3（不等于）、7（不包含）、 当Key为Referer的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为Cookie的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为User-Agent的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为CustomHeader的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）。 Key为IPLocation时，可选值为13（属于）、14（不属于）。 Key为CaptchaRisk时，可选值为0（等于）、3（不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaDeviceRisk时，可选值为0（等于）、3（不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaScore时，可选值为15（数值等于）、16（数值不等于）、17（数值大于）、18（数值小于）、19（数值大于等于）、20（数值小于等于）、12（存在）、5（不存在）。args用来表示匹配内容，需要设置encodeflag为true，当Key为Post、Cookie、CustomHeader时，用等号=来分别串接Key和Value，并分别用Base64编码，类似YWJj=YWJj。当Key为Referer、User-Agent时，用等号=来串接Value，类似=YWJj。
	OptionsArr *string `json:"OptionsArr,omitnil,omitempty" name:"OptionsArr"`

	// waf版本，sparta-waf或者clb-waf	
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 操作类型	
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 添加规则的来源事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则需要启用的SessionID
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 限频方式	
	LimitMethod *string `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 配置方式的逻辑操作符，and或者or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// cel表达式
	CelRule *string `json:"CelRule,omitnil,omitempty" name:"CelRule"`

	// 动作灰度比例，默认值100
	ActionRatio *int64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 批量规则配置的域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 批量规则配置的防护组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 定时生效类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时生效配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 定时生效类型：month or week
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 过期时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`
}

func (r *CreateAndUpdateBatchCCRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAndUpdateBatchCCRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "RuleId")
	delete(f, "Status")
	delete(f, "Advance")
	delete(f, "Limit")
	delete(f, "Interval")
	delete(f, "ActionType")
	delete(f, "Priority")
	delete(f, "ValidTime")
	delete(f, "Url")
	delete(f, "Length")
	delete(f, "MatchFunc")
	delete(f, "OptionsArr")
	delete(f, "Edition")
	delete(f, "Type")
	delete(f, "EventId")
	delete(f, "SessionApplied")
	delete(f, "LimitMethod")
	delete(f, "LogicalOp")
	delete(f, "CelRule")
	delete(f, "ActionRatio")
	delete(f, "PageId")
	delete(f, "Domains")
	delete(f, "GroupIds")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "CronType")
	delete(f, "ExpireTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAndUpdateBatchCCRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAndUpdateBatchCCRuleResponseParams struct {
	// cc规则id
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 响应数据
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAndUpdateBatchCCRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateAndUpdateBatchCCRuleResponseParams `json:"Response"`
}

func (r *CreateAndUpdateBatchCCRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAndUpdateBatchCCRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAreaBanRuleRequestParams struct {
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 地域信息的语言，支持cn、en，默认为中文cn
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type CreateAreaBanRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 地域信息的语言，支持cn、en，默认为中文cn
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

func (r *CreateAreaBanRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAreaBanRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Areas")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Lang")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAreaBanRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAreaBanRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAreaBanRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateAreaBanRuleResponseParams `json:"Response"`
}

func (r *CreateAreaBanRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAreaBanRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBatchIpAccessControlRequestParams struct {
	// IP参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

type CreateBatchIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// IP参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

func (r *CreateBatchIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBatchIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IpList")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "ActionType")
	delete(f, "GroupIds")
	delete(f, "Domains")
	delete(f, "Note")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBatchIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBatchIpAccessControlResponseParams struct {
	// 添加失败的域名列表，如果非空则表示有域名添加失败，整个批量规则添加失败，否则则表示批量规则添加成功。
	Failed []*BatchDomainResult `json:"Failed,omitnil,omitempty" name:"Failed"`

	// 添加成功的批量规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBatchIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *CreateBatchIpAccessControlResponseParams `json:"Response"`
}

func (r *CreateBatchIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBatchIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateDealsGoods struct {
	// 商品数量
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// 商品明细
	GoodsDetail *CreateDealsGoodsDetail `json:"GoodsDetail,omitnil,omitempty" name:"GoodsDetail"`

	// 订单类型ID，用来唯一标识一个业务的一种场景（总共三种场景：新购、配置变更、续费）
	// 高级版: 102375(新购),102376(续费),102377(变配)
	// 企业版 : 102378(新购),102379(续费),102380(变配)
	// 旗舰版 : 102369(新购),102370(续费),102371(变配)
	// 域名包 : 102372(新购),102373(续费),102374(变配)
	// 业务扩展包 : 101040(新购),101041(续费),101042(变配)
	// 
	// 高级版-CLB: 新购 101198  续费 101199 变配 101200
	// 企业版-CLB 101204(新购),101205(续费),101206(变配)
	// 旗舰版-CLB : 101201(新购),101202(续费),101203(变配)
	// 域名包-CLB: 101207(新购),101208(续费),101209(变配)
	// 业务扩展包-CLB: 101210(新购),101211(续费),101212(变配)
	GoodsCategoryId *int64 `json:"GoodsCategoryId,omitnil,omitempty" name:"GoodsCategoryId"`

	// 购买waf实例区域ID
	// 1 表示购买大陆资源;
	// 9表示购买非中国大陆资源
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type CreateDealsGoodsDetail struct {
	// 时间间隔
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 单位，支持购买d、m、y 即（日、月、年）
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 子产品标签,。新购，续费必传，变配时放在oldConfig newConfig里面
	// 
	// Saas 高级版 ：sp_wsm_waf_premium
	// Saas企业版 ：sp_wsm_waf_enterprise
	// Saas旗舰版 ：sp_wsm_waf_ultimate
	// Saas 业务扩展包：sp_wsm_waf_qpsep
	// Saas 域名扩展包：sp_wsm_waf_domain
	// 
	// 高级版-CLB:sp_wsm_waf_premium_clb
	// 企业版-CLB : sp_wsm_waf_enterprise_clb
	// 旗舰版-CLB:sp_wsm_waf_ultimate_clb
	//  业务扩展包-CLB：sp_wsm_waf_qpsep_clb
	// 域名扩展包-CLB：sp_wsm_waf_domain_clb
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 业务产品申请的pid（对应一个定价公式），通过pid计费查询到定价模型
	// 高级版 ：1000827
	// 企业版 ：1000830
	// 旗舰版 ：1000832
	// 域名包 : 1000834
	// 业务扩展包 : 1000481
	// 高级版-CLB:1001150
	// 企业版-CLB : 1001152
	// 旗舰版-CLB:1001154
	// 域名包-CLB: 1001156
	// 业务扩展包-CLB : 1001160
	Pid *int64 `json:"Pid,omitnil,omitempty" name:"Pid"`

	// waf实例名
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 1:自动续费，0:不自动续费
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// waf购买的实际地域信息
	RealRegion *int64 `json:"RealRegion,omitnil,omitempty" name:"RealRegion"`

	// 计费细项标签数组
	// Saas 高级版  sv_wsm_waf_package_premium 
	// Saas 企业版  sv_wsm_waf_package_enterprise
	// Saas 旗舰版  sv_wsm_waf_package_ultimate 
	// Saas 非中国大陆高级版  sv_wsm_waf_package_premium_intl
	// Saas 非中国大陆企业版   sv_wsm_waf_package_enterprise_intl
	// Saas 非中国大陆旗舰版  sv_wsm_waf_package_ultimate _intl
	// Saas 业务扩展包  sv_wsm_waf_qps_ep
	// Saas 域名扩展包  sv_wsm_waf_domain
	// 
	// 高级版CLB   sv_wsm_waf_package_premium_clb
	// 企业版CLB  sv_wsm_waf_package_enterprise_clb
	// 旗舰版CLB   sv_wsm_waf_package_ultimate_clb
	// 非中国大陆高级版 CLB sv_wsm_waf_package_premium_clb_intl
	// 非中国大陆企业版CLB   sv_wsm_waf_package_premium_clb_intl
	// 非中国大陆旗舰版CLB  sv_wsm_waf_package_ultimate_clb _intl
	// 业务扩展包CLB sv_wsm_waf_qps_ep_clb
	// 域名扩展包CLB  sv_wsm_waf_domain_clb
	LabelTypes []*string `json:"LabelTypes,omitnil,omitempty" name:"LabelTypes"`

	// 计费细项标签数量，一般和SvLabelType一一对应
	LabelCounts []*int64 `json:"LabelCounts,omitnil,omitempty" name:"LabelCounts"`

	// 变配使用，实例到期时间
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// 对存在的实例购买bot 或api 安全
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 资源id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

// Predefined struct for user
type CreateDealsRequestParams struct {
	// 计费下单入参
	Goods []*CreateDealsGoods `json:"Goods,omitnil,omitempty" name:"Goods"`
}

type CreateDealsRequest struct {
	*tchttp.BaseRequest
	
	// 计费下单入参
	Goods []*CreateDealsGoods `json:"Goods,omitnil,omitempty" name:"Goods"`
}

func (r *CreateDealsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDealsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Goods")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDealsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDealsResponseParams struct {
	// 计费下单响应结构体
	Data *DealData `json:"Data,omitnil,omitempty" name:"Data"`

	// 1:成功，0:失败
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 返回message
	ReturnMessage *string `json:"ReturnMessage,omitnil,omitempty" name:"ReturnMessage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDealsResponse struct {
	*tchttp.BaseResponse
	Response *CreateDealsResponseParams `json:"Response"`
}

func (r *CreateDealsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDealsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportRequestParams struct {
	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志导出数量,  最大值5000万
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 日志导出检索语句，需要进行base64编码,不支持<a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志导出起始时间，毫秒时间戳
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 日志导出结束时间，毫秒时间戳
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 日志导出时间排序。desc，asc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 日志导出数据格式。json，csv，默认为json
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 语法规则,  默认值为0。
	// 0：Lucene语法，1：CQL语法。
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// 导出字段
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`
}

type CreateExportRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志导出数量,  最大值5000万
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 日志导出检索语句，需要进行base64编码,不支持<a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志导出起始时间，毫秒时间戳
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 日志导出结束时间，毫秒时间戳
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 日志导出时间排序。desc，asc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 日志导出数据格式。json，csv，默认为json
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 语法规则,  默认值为0。
	// 0：Lucene语法，1：CQL语法。
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// 导出字段
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`
}

func (r *CreateExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Count")
	delete(f, "Query")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Order")
	delete(f, "Format")
	delete(f, "SyntaxRule")
	delete(f, "DerivedFields")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateExportResponseParams struct {
	// 日志导出ID。
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateExportResponse struct {
	*tchttp.BaseResponse
	Response *CreateExportResponseParams `json:"Response"`
}

func (r *CreateExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateHostRequestParams struct {
	// <p>防护域名配置信息。内网负载均衡器必须携带对应的NumericalVpcId。</p>
	Host *HostRecord `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>实例id</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateHostRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护域名配置信息。内网负载均衡器必须携带对应的NumericalVpcId。</p>
	Host *HostRecord `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>实例id</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateHostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateHostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Host")
	delete(f, "InstanceID")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateHostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateHostResponseParams struct {
	// <p>新增防护域名ID</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateHostResponse struct {
	*tchttp.BaseResponse
	Response *CreateHostResponseParams `json:"Response"`
}

func (r *CreateHostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateHostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIpAccessControlRequestParams struct {
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// ip参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	//
	// Deprecated: ValidTS is deprecated.
	ValidTS *int64 `json:"ValidTS,omitnil,omitempty" name:"ValidTS"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 可选值为：batch（批量添加）、bot（BOT流量分析中的BOT详情列表中添加时）、cc（在攻击日志列表中对攻击类型为CC的IP添加时）、custom（非批量添加时的默认值）
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行，JobType为空时，永久生效
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

type CreateIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// ip参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	ValidTS *int64 `json:"ValidTS,omitnil,omitempty" name:"ValidTS"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 可选值为：batch（批量添加）、bot（BOT流量分析中的BOT详情列表中添加时）、cc（在攻击日志列表中对攻击类型为CC的IP添加时）、custom（非批量添加时的默认值）
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行，JobType为空时，永久生效
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

func (r *CreateIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "IpList")
	delete(f, "ActionType")
	delete(f, "ValidTS")
	delete(f, "InstanceId")
	delete(f, "Edition")
	delete(f, "SourceType")
	delete(f, "Note")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIpAccessControlResponseParams struct {
	// 新增的规则对应的ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *CreateIpAccessControlResponseParams `json:"Response"`
}

func (r *CreateIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOwaspWhiteRuleRequestParams struct {
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则匹配策略列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 加白的类型，0:按照特定规则ID加白, 1:按照规则类型加白
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则状态，0：关闭、1：开启，默认为开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type CreateOwaspWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则匹配策略列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 加白的类型，0:按照特定规则ID加白, 1:按照规则类型加白
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则状态，0：关闭、1：开启，默认为开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *CreateOwaspWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOwaspWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Domain")
	delete(f, "Strategies")
	delete(f, "Ids")
	delete(f, "Type")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "ExpireTime")
	delete(f, "Status")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOwaspWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOwaspWhiteRuleResponseParams struct {
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOwaspWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateOwaspWhiteRuleResponseParams `json:"Response"`
}

func (r *CreateOwaspWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOwaspWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePostCKafkaFlowRequestParams struct {
	// 投递的CKafka所在区域
	CKafkaRegion *string `json:"CKafkaRegion,omitnil,omitempty" name:"CKafkaRegion"`

	// 客户的CKafka 实例ID
	CKafkaID *string `json:"CKafkaID,omitnil,omitempty" name:"CKafkaID"`

	// 支撑环境是IP:PORT，外网环境是domain:PORT
	Brokers *string `json:"Brokers,omitnil,omitempty" name:"Brokers"`

	// 默认为none，支持snappy、gzip和lz4压缩，推荐snappy
	Compression *string `json:"Compression,omitnil,omitempty" name:"Compression"`

	// 1-外网TGW，2-支撑环境，默认为支撑环境
	VipType *int64 `json:"VipType,omitnil,omitempty" name:"VipType"`

	// 1-访问日志，2-攻击日志，默认为访问日志
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 主题名称，默认不传或者传空字符串，默认值为waf_post_access_log
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// kafka集群的版本号
	KafkaVersion *string `json:"KafkaVersion,omitnil,omitempty" name:"KafkaVersion"`

	// 是否开启SASL校验，默认不开启，0-关闭，1-开启
	SASLEnable *int64 `json:"SASLEnable,omitnil,omitempty" name:"SASLEnable"`

	// SASL用户名
	SASLUser *string `json:"SASLUser,omitnil,omitempty" name:"SASLUser"`

	// SASL密码
	SASLPassword *string `json:"SASLPassword,omitnil,omitempty" name:"SASLPassword"`

	// 开启访问日志某些字段是否投递
	WriteConfig *FieldWriteConfig `json:"WriteConfig,omitnil,omitempty" name:"WriteConfig"`
}

type CreatePostCKafkaFlowRequest struct {
	*tchttp.BaseRequest
	
	// 投递的CKafka所在区域
	CKafkaRegion *string `json:"CKafkaRegion,omitnil,omitempty" name:"CKafkaRegion"`

	// 客户的CKafka 实例ID
	CKafkaID *string `json:"CKafkaID,omitnil,omitempty" name:"CKafkaID"`

	// 支撑环境是IP:PORT，外网环境是domain:PORT
	Brokers *string `json:"Brokers,omitnil,omitempty" name:"Brokers"`

	// 默认为none，支持snappy、gzip和lz4压缩，推荐snappy
	Compression *string `json:"Compression,omitnil,omitempty" name:"Compression"`

	// 1-外网TGW，2-支撑环境，默认为支撑环境
	VipType *int64 `json:"VipType,omitnil,omitempty" name:"VipType"`

	// 1-访问日志，2-攻击日志，默认为访问日志
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 主题名称，默认不传或者传空字符串，默认值为waf_post_access_log
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// kafka集群的版本号
	KafkaVersion *string `json:"KafkaVersion,omitnil,omitempty" name:"KafkaVersion"`

	// 是否开启SASL校验，默认不开启，0-关闭，1-开启
	SASLEnable *int64 `json:"SASLEnable,omitnil,omitempty" name:"SASLEnable"`

	// SASL用户名
	SASLUser *string `json:"SASLUser,omitnil,omitempty" name:"SASLUser"`

	// SASL密码
	SASLPassword *string `json:"SASLPassword,omitnil,omitempty" name:"SASLPassword"`

	// 开启访问日志某些字段是否投递
	WriteConfig *FieldWriteConfig `json:"WriteConfig,omitnil,omitempty" name:"WriteConfig"`
}

func (r *CreatePostCKafkaFlowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePostCKafkaFlowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CKafkaRegion")
	delete(f, "CKafkaID")
	delete(f, "Brokers")
	delete(f, "Compression")
	delete(f, "VipType")
	delete(f, "LogType")
	delete(f, "Topic")
	delete(f, "KafkaVersion")
	delete(f, "SASLEnable")
	delete(f, "SASLUser")
	delete(f, "SASLPassword")
	delete(f, "WriteConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePostCKafkaFlowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePostCKafkaFlowResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePostCKafkaFlowResponse struct {
	*tchttp.BaseResponse
	Response *CreatePostCKafkaFlowResponseParams `json:"Response"`
}

func (r *CreatePostCKafkaFlowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePostCKafkaFlowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePostCLSFlowRequestParams struct {
	// 投递的CLS所在区域，默认为ap-shanghai
	CLSRegion *string `json:"CLSRegion,omitnil,omitempty" name:"CLSRegion"`

	// 投递的CLS所在日志集合名称，默认为 waf_post_logset
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 投递的CLS所在日志主题的名称，默认为 waf_post_logtopic
	LogTopicName *string `json:"LogTopicName,omitnil,omitempty" name:"LogTopicName"`
}

type CreatePostCLSFlowRequest struct {
	*tchttp.BaseRequest
	
	// 投递的CLS所在区域，默认为ap-shanghai
	CLSRegion *string `json:"CLSRegion,omitnil,omitempty" name:"CLSRegion"`

	// 投递的CLS所在日志集合名称，默认为 waf_post_logset
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 投递的CLS所在日志主题的名称，默认为 waf_post_logtopic
	LogTopicName *string `json:"LogTopicName,omitnil,omitempty" name:"LogTopicName"`
}

func (r *CreatePostCLSFlowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePostCLSFlowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CLSRegion")
	delete(f, "LogsetName")
	delete(f, "LogType")
	delete(f, "LogTopicName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePostCLSFlowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePostCLSFlowResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePostCLSFlowResponse struct {
	*tchttp.BaseResponse
	Response *CreatePostCLSFlowResponseParams `json:"Response"`
}

func (r *CreatePostCLSFlowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePostCLSFlowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProtectGroupRequestParams struct {
	// <p>防护对象组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护对象组的应用范围</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>防护对象组备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateProtectGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>防护对象组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护对象组的应用范围</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>防护对象组备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateProtectGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Domains")
	delete(f, "Remark")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProtectGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProtectGroupResponseParams struct {
	// <p>防护对象组的ID</p>
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProtectGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateProtectGroupResponseParams `json:"Response"`
}

func (r *CreateProtectGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRateLimitV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规则优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 规则开关，0关闭，1开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 限流窗口
	LimitWindow *LimitWindow `json:"LimitWindow,omitnil,omitempty" name:"LimitWindow"`

	// 支持API或Domain，如果是基于API，则LimitPaths不能为空，否则LimitPaths为空
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 限流策略，0:观察,1:拦截，2:人机
	LimitStrategy *int64 `json:"LimitStrategy,omitnil,omitempty" name:"LimitStrategy"`

	// 限流方法
	LimitMethod *LimitMethod `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 限流路径列表
	LimitPaths *LimitPath `json:"LimitPaths,omitnil,omitempty" name:"LimitPaths"`

	// 限流Headers
	LimitHeaders []*LimitHeader `json:"LimitHeaders,omitnil,omitempty" name:"LimitHeaders"`

	// 基于Header参数名限流
	LimitHeaderName *LimitHeaderName `json:"LimitHeaderName,omitnil,omitempty" name:"LimitHeaderName"`

	// 基于Get参数名限流
	GetParamsName *MatchOption `json:"GetParamsName,omitnil,omitempty" name:"GetParamsName"`

	// 基于Get参数值限流
	GetParamsValue *MatchOption `json:"GetParamsValue,omitnil,omitempty" name:"GetParamsValue"`

	// 基于Post参数名限流
	PostParamsName *MatchOption `json:"PostParamsName,omitnil,omitempty" name:"PostParamsName"`

	// 基于Post参数值限流
	PostParamsValue *MatchOption `json:"PostParamsValue,omitnil,omitempty" name:"PostParamsValue"`

	// 基于IP归属地限流
	IpLocation *MatchOption `json:"IpLocation,omitnil,omitempty" name:"IpLocation"`

	// 重定向信息,当LimitStrategy为重定向时，此字段必填
	RedirectInfo *RedirectInfo `json:"RedirectInfo,omitnil,omitempty" name:"RedirectInfo"`

	// 拦截页面,0表示429，否则填写blockPageID
	BlockPage *int64 `json:"BlockPage,omitnil,omitempty" name:"BlockPage"`

	// 限流对象来源，0：手动填写，1：API资产
	ObjectSrc *int64 `json:"ObjectSrc,omitnil,omitempty" name:"ObjectSrc"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`

	// 路径选项,可配置每个路径的请求方法
	PathsOption []*PathItem `json:"PathsOption,omitnil,omitempty" name:"PathsOption"`

	// 限流执行顺序，0：默认情况，限流优先，1：安全防护优先
	Order *int64 `json:"Order,omitnil,omitempty" name:"Order"`

	// 统一匹配条件列表，复用ACL自定义策略结构，条件数量上限10条。MatchConditions非空时引擎只走新字段
	MatchConditions []*Strategy `json:"MatchConditions,omitnil,omitempty" name:"MatchConditions"`

	// 条件间逻辑：and(默认)/or
	ConditionLogic *string `json:"ConditionLogic,omitnil,omitempty" name:"ConditionLogic"`
}

type CreateRateLimitV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规则优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 规则开关，0关闭，1开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 限流窗口
	LimitWindow *LimitWindow `json:"LimitWindow,omitnil,omitempty" name:"LimitWindow"`

	// 支持API或Domain，如果是基于API，则LimitPaths不能为空，否则LimitPaths为空
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 限流策略，0:观察,1:拦截，2:人机
	LimitStrategy *int64 `json:"LimitStrategy,omitnil,omitempty" name:"LimitStrategy"`

	// 限流方法
	LimitMethod *LimitMethod `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 限流路径列表
	LimitPaths *LimitPath `json:"LimitPaths,omitnil,omitempty" name:"LimitPaths"`

	// 限流Headers
	LimitHeaders []*LimitHeader `json:"LimitHeaders,omitnil,omitempty" name:"LimitHeaders"`

	// 基于Header参数名限流
	LimitHeaderName *LimitHeaderName `json:"LimitHeaderName,omitnil,omitempty" name:"LimitHeaderName"`

	// 基于Get参数名限流
	GetParamsName *MatchOption `json:"GetParamsName,omitnil,omitempty" name:"GetParamsName"`

	// 基于Get参数值限流
	GetParamsValue *MatchOption `json:"GetParamsValue,omitnil,omitempty" name:"GetParamsValue"`

	// 基于Post参数名限流
	PostParamsName *MatchOption `json:"PostParamsName,omitnil,omitempty" name:"PostParamsName"`

	// 基于Post参数值限流
	PostParamsValue *MatchOption `json:"PostParamsValue,omitnil,omitempty" name:"PostParamsValue"`

	// 基于IP归属地限流
	IpLocation *MatchOption `json:"IpLocation,omitnil,omitempty" name:"IpLocation"`

	// 重定向信息,当LimitStrategy为重定向时，此字段必填
	RedirectInfo *RedirectInfo `json:"RedirectInfo,omitnil,omitempty" name:"RedirectInfo"`

	// 拦截页面,0表示429，否则填写blockPageID
	BlockPage *int64 `json:"BlockPage,omitnil,omitempty" name:"BlockPage"`

	// 限流对象来源，0：手动填写，1：API资产
	ObjectSrc *int64 `json:"ObjectSrc,omitnil,omitempty" name:"ObjectSrc"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`

	// 路径选项,可配置每个路径的请求方法
	PathsOption []*PathItem `json:"PathsOption,omitnil,omitempty" name:"PathsOption"`

	// 限流执行顺序，0：默认情况，限流优先，1：安全防护优先
	Order *int64 `json:"Order,omitnil,omitempty" name:"Order"`

	// 统一匹配条件列表，复用ACL自定义策略结构，条件数量上限10条。MatchConditions非空时引擎只走新字段
	MatchConditions []*Strategy `json:"MatchConditions,omitnil,omitempty" name:"MatchConditions"`

	// 条件间逻辑：and(默认)/or
	ConditionLogic *string `json:"ConditionLogic,omitnil,omitempty" name:"ConditionLogic"`
}

func (r *CreateRateLimitV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRateLimitV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Status")
	delete(f, "LimitWindow")
	delete(f, "LimitObject")
	delete(f, "LimitStrategy")
	delete(f, "LimitMethod")
	delete(f, "LimitPaths")
	delete(f, "LimitHeaders")
	delete(f, "LimitHeaderName")
	delete(f, "GetParamsName")
	delete(f, "GetParamsValue")
	delete(f, "PostParamsName")
	delete(f, "PostParamsValue")
	delete(f, "IpLocation")
	delete(f, "RedirectInfo")
	delete(f, "BlockPage")
	delete(f, "ObjectSrc")
	delete(f, "QuotaShare")
	delete(f, "PathsOption")
	delete(f, "Order")
	delete(f, "MatchConditions")
	delete(f, "ConditionLogic")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRateLimitV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRateLimitV2ResponseParams struct {
	// 操作结果
	BaseInfo *RateLimitCommonRsp `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// 创建规则的ruleID
	LimitRuleID *int64 `json:"LimitRuleID,omitnil,omitempty" name:"LimitRuleID"`

	// 所属域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRateLimitV2Response struct {
	*tchttp.BaseResponse
	Response *CreateRateLimitV2ResponseParams `json:"Response"`
}

func (r *CreateRateLimitV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRateLimitV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CronJob struct {
	// 每个月的几号执行
	Days []*uint64 `json:"Days,omitnil,omitempty" name:"Days"`

	// 每个星期的星期几执行
	WDays []*uint64 `json:"WDays,omitnil,omitempty" name:"WDays"`

	// 开始时间戳
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间戳
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type CustomHeader struct {
	// 自定义头部Key信息
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 自定义头部Value信息
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 自定义头部类型：default: 内置; custom: 自定义
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type CustomPageItem struct {
	// <p>自定义页面ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>页面名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>拦截或响应</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>系统默认或自定义</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>响应码</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>HTTP返回的Content-Type，可选的为application/json、application/html、text/html</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>自定义页面的HTML代码，长度不能超过10240个字符</p>
	Html *string `json:"Html,omitnil,omitempty" name:"Html"`

	// <p>自定义头部信息</p>
	CustomHeaders []*CustomHeader `json:"CustomHeaders,omitnil,omitempty" name:"CustomHeaders"`

	// <p>0待审核，1审核通过，2审核拒绝</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>页面描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>页面的引用次数</p>
	PageRuleCount *uint64 `json:"PageRuleCount,omitnil,omitempty" name:"PageRuleCount"`

	// <p>插入时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>标签信息</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`
}

type CustomPageRuleItem struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则属于哪个模块，可选值为：domain、bot、api_limit、applet、acl、cc
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则ID，为空表示应用在整个域名
	RuleID *string `json:"RuleID,omitnil,omitempty" name:"RuleID"`

	// 场景ID，如果是bot自定义规则，则返回场景ID用于跳转查询
	SceneID *string `json:"SceneID,omitnil,omitempty" name:"SceneID"`
}

type DealData struct {
	// 订单号列表，元素个数与请求包的goods数组的元素个数一致，商品详情与订单按顺序对应
	DealNames []*string `json:"DealNames,omitnil,omitempty" name:"DealNames"`

	// 大订单号，一个大订单号下可以有多个子订单，说明是同一次下单[{},{}]
	BigDealId *string `json:"BigDealId,omitnil,omitempty" name:"BigDealId"`
}

type DedicatedIPPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标志
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

// Predefined struct for user
type DeleteAccessExportRequestParams struct {
	// 日志导出ID
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 日志主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

type DeleteAccessExportRequest struct {
	*tchttp.BaseRequest
	
	// 日志导出ID
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 日志主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`
}

func (r *DeleteAccessExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccessExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ExportId")
	delete(f, "TopicId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAccessExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccessExportResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAccessExportResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAccessExportResponseParams `json:"Response"`
}

func (r *DeleteAccessExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccessExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAntiFakeUrlRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteAntiFakeUrlRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteAntiFakeUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAntiFakeUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAntiFakeUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAntiFakeUrlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAntiFakeUrlResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAntiFakeUrlResponseParams `json:"Response"`
}

func (r *DeleteAntiFakeUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAntiFakeUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAntiInfoLeakRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则id
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DeleteAntiInfoLeakRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则id
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *DeleteAntiInfoLeakRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAntiInfoLeakRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAntiInfoLeakRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAntiInfoLeakRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAntiInfoLeakRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAntiInfoLeakRuleResponseParams `json:"Response"`
}

func (r *DeleteAntiInfoLeakRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAntiInfoLeakRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAttackDownloadRecordRequestParams struct {
	// 下载任务记录唯一标记
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteAttackDownloadRecordRequest struct {
	*tchttp.BaseRequest
	
	// 下载任务记录唯一标记
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteAttackDownloadRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAttackDownloadRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAttackDownloadRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAttackDownloadRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAttackDownloadRecordResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAttackDownloadRecordResponseParams `json:"Response"`
}

func (r *DeleteAttackDownloadRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAttackDownloadRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAttackWhiteRuleRequestParams struct {
	// 规则序号组
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 用户域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DeleteAttackWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则序号组
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 用户域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DeleteAttackWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAttackWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAttackWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAttackWhiteRuleResponseParams struct {
	// 删除失败的规则序号组
	FailIds []*uint64 `json:"FailIds,omitnil,omitempty" name:"FailIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAttackWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAttackWhiteRuleResponseParams `json:"Response"`
}

func (r *DeleteAttackWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAttackWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchCustomRuleRequestParams struct {
	// 数据类型 
	// "custom-rule"-自定义规则、"custom-white-rule"-精准白名单
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 0-指定Id删除、1-删除全部（除部分排除的Id）
	IsDeleteAll *int64 `json:"IsDeleteAll,omitnil,omitempty" name:"IsDeleteAll"`

	// 具体Ids 由IsDeleteAll而定
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 筛选条件
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DeleteBatchCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// 数据类型 
	// "custom-rule"-自定义规则、"custom-white-rule"-精准白名单
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 0-指定Id删除、1-删除全部（除部分排除的Id）
	IsDeleteAll *int64 `json:"IsDeleteAll,omitnil,omitempty" name:"IsDeleteAll"`

	// 具体Ids 由IsDeleteAll而定
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 筛选条件
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DeleteBatchCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "IsDeleteAll")
	delete(f, "Ids")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBatchCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchCustomRuleResponseParams struct {
	// 操作成功
	Res *string `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBatchCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBatchCustomRuleResponseParams `json:"Response"`
}

func (r *DeleteBatchCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchCustomWhiteRuleRequestParams struct {
	// 要删除的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

type DeleteBatchCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 要删除的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

func (r *DeleteBatchCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBatchCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchCustomWhiteRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBatchCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBatchCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *DeleteBatchCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchIpAccessControlRequestParams struct {
	// 规则ID列表，支持批量删除，可通过查询批量IP黑白名单接口（DescribeBatchIpAccessControl）获取或在控制台查看
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

type DeleteBatchIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 规则ID列表，支持批量删除，可通过查询批量IP黑白名单接口（DescribeBatchIpAccessControl）获取或在控制台查看
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

func (r *DeleteBatchIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBatchIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBatchIpAccessControlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBatchIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBatchIpAccessControlResponseParams `json:"Response"`
}

func (r *DeleteBatchIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBatchIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBlockPageRequestParams struct {
	// <p>拦截页面的Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteBlockPageRequest struct {
	*tchttp.BaseRequest
	
	// <p>拦截页面的Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteBlockPageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBlockPageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBlockPageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBlockPageResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBlockPageResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBlockPageResponseParams `json:"Response"`
}

func (r *DeleteBlockPageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBlockPageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBotSceneUCBRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 自定义规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`
}

type DeleteBotSceneUCBRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 自定义规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`
}

func (r *DeleteBotSceneUCBRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBotSceneUCBRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "SceneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBotSceneUCBRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBotSceneUCBRuleResponseParams struct {
	// 正常情况下为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBotSceneUCBRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBotSceneUCBRuleResponseParams `json:"Response"`
}

func (r *DeleteBotSceneUCBRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBotSceneUCBRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCCRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则Id
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DeleteCCRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则Id
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *DeleteCCRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCCRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "Edition")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCCRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCCRuleResponseParams struct {
	// 删除结果信息，正常情况下为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 操作的规则Id
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCCRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCCRuleResponseParams `json:"Response"`
}

func (r *DeleteCCRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCCRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomRuleRequestParams struct {
	// 删除的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的规则ID，可通过查询自定义规则列表接口（DescribeCustomRuleList）获取或在控制台查看
	// 说明：支持批量删除，多个规则ID用英文逗号分隔
	// 与DomainRuleIdList二选一，优先使用DomainRuleIdList
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 批量删除的规则列表
	// 说明：支持跨域名批量删除，每个元素指定域名和规则ID。如果不为空则忽略Domain和RuleId字段
	DomainRuleIdList []*DomainRuleId `json:"DomainRuleIdList,omitnil,omitempty" name:"DomainRuleIdList"`
}

type DeleteCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// 删除的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的规则ID，可通过查询自定义规则列表接口（DescribeCustomRuleList）获取或在控制台查看
	// 说明：支持批量删除，多个规则ID用英文逗号分隔
	// 与DomainRuleIdList二选一，优先使用DomainRuleIdList
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 批量删除的规则列表
	// 说明：支持跨域名批量删除，每个元素指定域名和规则ID。如果不为空则忽略Domain和RuleId字段
	DomainRuleIdList []*DomainRuleId `json:"DomainRuleIdList,omitnil,omitempty" name:"DomainRuleIdList"`
}

func (r *DeleteCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "Edition")
	delete(f, "DomainRuleIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCustomRuleResponseParams `json:"Response"`
}

func (r *DeleteCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomWhiteRuleRequestParams struct {
	// 删除的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DeleteCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 删除的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *DeleteCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomWhiteRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *DeleteCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDomainWhiteRulesRequestParams struct {
	// 需要删除的规则域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要删除的白名单规则
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

type DeleteDomainWhiteRulesRequest struct {
	*tchttp.BaseRequest
	
	// 需要删除的规则域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要删除的白名单规则
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

func (r *DeleteDomainWhiteRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDomainWhiteRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Ids")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDomainWhiteRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDomainWhiteRulesResponseParams struct {
	// 删除结果信息，正常情况下为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDomainWhiteRulesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDomainWhiteRulesResponseParams `json:"Response"`
}

func (r *DeleteDomainWhiteRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDomainWhiteRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteExportRequestParams struct {
	// <p>日志导出ID，可以通过DescribeExports接口获取</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`
}

type DeleteExportRequest struct {
	*tchttp.BaseRequest
	
	// <p>日志导出ID，可以通过DescribeExports接口获取</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`
}

func (r *DeleteExportRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteExportRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ExportId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteExportRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteExportResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteExportResponse struct {
	*tchttp.BaseResponse
	Response *DeleteExportResponseParams `json:"Response"`
}

func (r *DeleteExportResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteExportResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteHostRequestParams struct {
	// 删除的域名列表
	HostsDel []*HostDel `json:"HostsDel,omitnil,omitempty" name:"HostsDel"`
}

type DeleteHostRequest struct {
	*tchttp.BaseRequest
	
	// 删除的域名列表
	HostsDel []*HostDel `json:"HostsDel,omitnil,omitempty" name:"HostsDel"`
}

func (r *DeleteHostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteHostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "HostsDel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteHostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteHostResponseParams struct {
	// 域名删除结果。Code表示状态码，Message表示详细信息。
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteHostResponse struct {
	*tchttp.BaseResponse
	Response *DeleteHostResponseParams `json:"Response"`
}

func (r *DeleteHostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteHostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIpAccessControlRequestParams struct {
	// 域名，当操作对象为全局规则时，Domain参数应填写为"global"
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的ip数组
	Items []*string `json:"Items,omitnil,omitempty" name:"Items"`

	// 若IsId字段为True，则Items列表元素需为Id，否则为IP
	IsId *bool `json:"IsId,omitnil,omitempty" name:"IsId"`

	// 是否删除对应的域名下的所有黑/白IP名单，true表示全部删除，false表示只删除指定ip名单
	DeleteAll *bool `json:"DeleteAll,omitnil,omitempty" name:"DeleteAll"`

	// 数据来源，'batch'表示批量黑白名单规则，空/不传表示单域名黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// IP黑白名单类型，40为IP白名单，42为IP黑名单
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

type DeleteIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 域名，当操作对象为全局规则时，Domain参数应填写为"global"
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 删除的ip数组
	Items []*string `json:"Items,omitnil,omitempty" name:"Items"`

	// 若IsId字段为True，则Items列表元素需为Id，否则为IP
	IsId *bool `json:"IsId,omitnil,omitempty" name:"IsId"`

	// 是否删除对应的域名下的所有黑/白IP名单，true表示全部删除，false表示只删除指定ip名单
	DeleteAll *bool `json:"DeleteAll,omitnil,omitempty" name:"DeleteAll"`

	// 数据来源，'batch'表示批量黑白名单规则，空/不传表示单域名黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// IP黑白名单类型，40为IP白名单，42为IP黑名单
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

func (r *DeleteIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Items")
	delete(f, "IsId")
	delete(f, "DeleteAll")
	delete(f, "SourceType")
	delete(f, "ActionType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIpAccessControlResponseParams struct {
	// 删除失败的条目
	FailedItems *string `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`

	// 删除失败的条目数
	FailedCount *int64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *DeleteIpAccessControlResponseParams `json:"Response"`
}

func (r *DeleteIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIpAccessControlV2RequestParams struct {
	// 域名，当操作对象为全局规则时，Domain参数应填写为"global"
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID列表，支持批量删除，在DeleteAll参数为true的时候可以不传
	RuleIds []*uint64 `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// 是否删除对应的域名下的所有黑/白IP名单，true表示全部删除，false表示只删除指定IP名单，批量防护不支持
	DeleteAll *bool `json:"DeleteAll,omitnil,omitempty" name:"DeleteAll"`

	// 数据来源，'batch'表示批量黑白名单规则，'custom'或空/不传表示单域名黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// IP黑白名单类型，40为IP白名单，42为IP黑名单，在DeleteAll为true的时候必传此参数
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

type DeleteIpAccessControlV2Request struct {
	*tchttp.BaseRequest
	
	// 域名，当操作对象为全局规则时，Domain参数应填写为"global"
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID列表，支持批量删除，在DeleteAll参数为true的时候可以不传
	RuleIds []*uint64 `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// 是否删除对应的域名下的所有黑/白IP名单，true表示全部删除，false表示只删除指定IP名单，批量防护不支持
	DeleteAll *bool `json:"DeleteAll,omitnil,omitempty" name:"DeleteAll"`

	// 数据来源，'batch'表示批量黑白名单规则，'custom'或空/不传表示单域名黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// IP黑白名单类型，40为IP白名单，42为IP黑名单，在DeleteAll为true的时候必传此参数
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`
}

func (r *DeleteIpAccessControlV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIpAccessControlV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleIds")
	delete(f, "DeleteAll")
	delete(f, "SourceType")
	delete(f, "ActionType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteIpAccessControlV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIpAccessControlV2ResponseParams struct {
	// 在批量删除的时候表示删除失败的条数
	FailedCount *int64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteIpAccessControlV2Response struct {
	*tchttp.BaseResponse
	Response *DeleteIpAccessControlV2ResponseParams `json:"Response"`
}

func (r *DeleteIpAccessControlV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIpAccessControlV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMContentRuleRequestParams struct {
	// <p>Id列表</p>
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DeleteLLMContentRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>Id列表</p>
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DeleteLLMContentRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMContentRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLLMContentRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMContentRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLLMContentRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLLMContentRuleResponseParams `json:"Response"`
}

func (r *DeleteLLMContentRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMContentRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMKeywordLibraryRequestParams struct {
	// 要删除的词库 id 列表
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`
}

type DeleteLLMKeywordLibraryRequest struct {
	*tchttp.BaseRequest
	
	// 要删除的词库 id 列表
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`
}

func (r *DeleteLLMKeywordLibraryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMKeywordLibraryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLLMKeywordLibraryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMKeywordLibraryResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLLMKeywordLibraryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLLMKeywordLibraryResponseParams `json:"Response"`
}

func (r *DeleteLLMKeywordLibraryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMKeywordLibraryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMSdkAccessRequestParams struct {
	// 要删除的应用id
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DeleteLLMSdkAccessRequest struct {
	*tchttp.BaseRequest
	
	// 要删除的应用id
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DeleteLLMSdkAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMSdkAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLLMSdkAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLLMSdkAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLLMSdkAccessResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLLMSdkAccessResponseParams `json:"Response"`
}

func (r *DeleteLLMSdkAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLLMSdkAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOwaspRuleStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID列表
	RuleIDs []*string `json:"RuleIDs,omitnil,omitempty" name:"RuleIDs"`
}

type DeleteOwaspRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID列表
	RuleIDs []*string `json:"RuleIDs,omitnil,omitempty" name:"RuleIDs"`
}

func (r *DeleteOwaspRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOwaspRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleIDs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteOwaspRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOwaspRuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteOwaspRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *DeleteOwaspRuleStatusResponseParams `json:"Response"`
}

func (r *DeleteOwaspRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOwaspRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOwaspWhiteRuleRequestParams struct {
	// 规则白名单ID列表，可通过 [DescribeOwaspWhiteRule](https://cloud.tencent.com/document/product/627/122155) 接口获取
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DeleteOwaspWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则白名单ID列表，可通过 [DescribeOwaspWhiteRule](https://cloud.tencent.com/document/product/627/122155) 接口获取
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DeleteOwaspWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOwaspWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteOwaspWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOwaspWhiteRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteOwaspWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteOwaspWhiteRuleResponseParams `json:"Response"`
}

func (r *DeleteOwaspWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOwaspWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectGroupDomainRequestParams struct {
	// 防护对象组ID
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 解除绑定的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DeleteProtectGroupDomainRequest struct {
	*tchttp.BaseRequest
	
	// 防护对象组ID
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 解除绑定的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DeleteProtectGroupDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectGroupDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProtectGroupDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectGroupDomainResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProtectGroupDomainResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProtectGroupDomainResponseParams `json:"Response"`
}

func (r *DeleteProtectGroupDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectGroupDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectGroupRequestParams struct {
	// 防护对象组ID列表，支持批量删除
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type DeleteProtectGroupRequest struct {
	*tchttp.BaseRequest
	
	// 防护对象组ID列表，支持批量删除
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

func (r *DeleteProtectGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProtectGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProtectGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProtectGroupResponseParams `json:"Response"`
}

func (r *DeleteProtectGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRateLimitsV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 要删除的限流ID列表
	LimitRuleIds []*int64 `json:"LimitRuleIds,omitnil,omitempty" name:"LimitRuleIds"`
}

type DeleteRateLimitsV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 要删除的限流ID列表
	LimitRuleIds []*int64 `json:"LimitRuleIds,omitnil,omitempty" name:"LimitRuleIds"`
}

func (r *DeleteRateLimitsV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRateLimitsV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "LimitRuleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRateLimitsV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRateLimitsV2ResponseParams struct {
	// 操作结果
	BaseInfo *RateLimitCommonRsp `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRateLimitsV2Response struct {
	*tchttp.BaseResponse
	Response *DeleteRateLimitsV2ResponseParams `json:"Response"`
}

func (r *DeleteRateLimitsV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRateLimitsV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResponsePageRequestParams struct {
	// 响应页面的Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteResponsePageRequest struct {
	*tchttp.BaseRequest
	
	// 响应页面的Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteResponsePageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResponsePageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteResponsePageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteResponsePageResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteResponsePageResponse struct {
	*tchttp.BaseResponse
	Response *DeleteResponsePageResponseParams `json:"Response"`
}

func (r *DeleteResponsePageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteResponsePageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf 或者 sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 要删除的SessionID
	SessionID *int64 `json:"SessionID,omitnil,omitempty" name:"SessionID"`
}

type DeleteSessionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf 或者 sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 要删除的SessionID
	SessionID *int64 `json:"SessionID,omitnil,omitempty" name:"SessionID"`
}

func (r *DeleteSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "SessionID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSessionResponseParams struct {
	// 结果
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSessionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSessionResponseParams `json:"Response"`
}

func (r *DeleteSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSpartaProtectionRequestParams struct {
	// 域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 必填项。域名所属实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type DeleteSpartaProtectionRequest struct {
	*tchttp.BaseRequest
	
	// 域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 必填项。域名所属实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *DeleteSpartaProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSpartaProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domains")
	delete(f, "InstanceID")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSpartaProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSpartaProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSpartaProtectionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSpartaProtectionResponseParams `json:"Response"`
}

func (r *DeleteSpartaProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSpartaProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessExportsRequestParams struct {
	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAccessExportsRequest struct {
	*tchttp.BaseRequest
	
	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAccessExportsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessExportsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessExportsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessExportsResponseParams struct {
	// 日志导出ID。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 日志导出列表
	Exports []*ExportAccessInfo `json:"Exports,omitnil,omitempty" name:"Exports"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessExportsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessExportsResponseParams `json:"Response"`
}

func (r *DescribeAccessExportsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessExportsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessFastAnalysisRequestParams struct {
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 查询语句，语句长度最大为4096，由于本接口是分析接口，如果无过滤条件，必须传 * 表示匹配所有，参考CLS的分析统计语句的文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 需要分析统计的字段名
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	//
	// Deprecated: TopicId is deprecated.
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 排序字段,升序asc,降序desc，默认降序desc 
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 返回的top数，默认返回top5
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type DescribeAccessFastAnalysisRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 查询语句，语句长度最大为4096，由于本接口是分析接口，如果无过滤条件，必须传 * 表示匹配所有，参考CLS的分析统计语句的文档
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 需要分析统计的字段名
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`

	// 客户要查询的日志主题ID，每个客户都有对应的一个主题
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 排序字段,升序asc,降序desc，默认降序desc 
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 返回的top数，默认返回top5
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

func (r *DescribeAccessFastAnalysisRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessFastAnalysisRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "FieldName")
	delete(f, "TopicId")
	delete(f, "Sort")
	delete(f, "Count")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessFastAnalysisRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessFastAnalysisResponseParams struct {
	// 注意：此字段可能返回 null，表示取不到有效值
	FieldValueRatioInfos []*AccessFieldValueRatioInfo `json:"FieldValueRatioInfos,omitnil,omitempty" name:"FieldValueRatioInfos"`

	// 日志条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessFastAnalysisResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessFastAnalysisResponseParams `json:"Response"`
}

func (r *DescribeAccessFastAnalysisResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessFastAnalysisResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessHistogramRequestParams struct {
	// <p>老版本查询的日志主题ID，新版本传空字符串即可</p><p>可通过查询日志主题列表接口 DescribeTopics 获取或在控制台查看</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>要查询的日志的起始时间，Unix时间戳，单位ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的日志的结束时间，Unix时间戳，单位ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询语句，语句长度最大为4096</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>柱状图间隔时间差，单位ms</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`
}

type DescribeAccessHistogramRequest struct {
	*tchttp.BaseRequest
	
	// <p>老版本查询的日志主题ID，新版本传空字符串即可</p><p>可通过查询日志主题列表接口 DescribeTopics 获取或在控制台查看</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>要查询的日志的起始时间，Unix时间戳，单位ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的日志的结束时间，Unix时间戳，单位ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询语句，语句长度最大为4096</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>柱状图间隔时间差，单位ms</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`
}

func (r *DescribeAccessHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "Interval")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessHistogramResponseParams struct {
	// <p>柱状图间隔时间差，单位ms</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>满足条件的日志条数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>注意：此字段可能返回 null，表示取不到有效值</p>
	HistogramInfos []*AccessHistogramItem `json:"HistogramInfos,omitnil,omitempty" name:"HistogramInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessHistogramResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessHistogramResponseParams `json:"Response"`
}

func (r *DescribeAccessHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessIndexRequestParams struct {

}

type DescribeAccessIndexRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAccessIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessIndexResponseParams struct {
	// 是否生效，true表示生效，false表示未生效
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 索引配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rule *AccessRuleInfo `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 索引修改时间，初始值为索引创建时间。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessIndexResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessIndexResponseParams `json:"Response"`
}

func (r *DescribeAccessIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAfterPayInstancesRequestParams struct {
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 释放延期标识
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`
}

type DescribeAfterPayInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 释放延期标识
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`
}

func (r *DescribeAfterPayInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAfterPayInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "FreeDelayFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAfterPayInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAfterPayInstancesResponseParams struct {
	// 总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 后付费实例列表（结构与 DescribeInstances 的 InstanceInfo 一致，全量返回实例字段含各类套餐包信息，额外填充 LLMTokenUsage）
	Instances []*AfterPayInstanceInfo `json:"Instances,omitnil,omitempty" name:"Instances"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAfterPayInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAfterPayInstancesResponseParams `json:"Response"`
}

func (r *DescribeAfterPayInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAfterPayInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAntiFakeRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,ParamName,Url,Action,Method,Source,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 目前支持根据create_time、modify_time、id排序
	By *string `json:"By,omitnil,omitempty" name:"By"`
}

type DescribeAntiFakeRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,ParamName,Url,Action,Method,Source,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 目前支持根据create_time、modify_time、id排序
	By *string `json:"By,omitnil,omitempty" name:"By"`
}

func (r *DescribeAntiFakeRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAntiFakeRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Order")
	delete(f, "By")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAntiFakeRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAntiFakeRulesResponseParams struct {
	// 总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 返回值
	Data []*CacheUrlItems `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAntiFakeRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAntiFakeRulesResponseParams `json:"Response"`
}

func (r *DescribeAntiFakeRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAntiFakeRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAntiInfoLeakRulesStrategyItem struct {
	// 字段
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// 条件
	CompareFunc *string `json:"CompareFunc,omitnil,omitempty" name:"CompareFunc"`

	// 内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

// Predefined struct for user
type DescribeAntiInfoLeakageRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 翻页支持，读取偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 翻页支持，读取长度限制
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序方式，asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 过滤器,可以允许如下的值：
	// RuleId,Match_field,Name,Action,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAntiInfoLeakageRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 翻页支持，读取偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 翻页支持，读取长度限制
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序方式，asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 过滤器,可以允许如下的值：
	// RuleId,Match_field,Name,Action,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAntiInfoLeakageRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAntiInfoLeakageRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAntiInfoLeakageRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAntiInfoLeakageRulesResponseParams struct {
	// 记录条数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则列表
	RuleList []*DescribeAntiLeakageItem `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAntiInfoLeakageRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAntiInfoLeakageRulesResponseParams `json:"Response"`
}

func (r *DescribeAntiInfoLeakageRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAntiInfoLeakageRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAntiLeakageItem struct {
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 状态值
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 动作
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 匹配条件
	Strategies []*DescribeAntiInfoLeakRulesStrategyItem `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 匹配的URL
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

// Predefined struct for user
type DescribeApiAggregateTopNRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要的Top数，默认5， 最大值100
	TopN *uint64 `json:"TopN,omitnil,omitempty" name:"TopN"`

	// 开始时间
	StartTs *uint64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 结束时间
	EndTs *uint64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`

	// 需要查询TOP的维度名
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// 过滤条件
	Filters []*BotDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 是否查询全域名的三个特殊图标
	GlobalFlag *bool `json:"GlobalFlag,omitnil,omitempty" name:"GlobalFlag"`
}

type DescribeApiAggregateTopNRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要的Top数，默认5， 最大值100
	TopN *uint64 `json:"TopN,omitnil,omitempty" name:"TopN"`

	// 开始时间
	StartTs *uint64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 结束时间
	EndTs *uint64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`

	// 需要查询TOP的维度名
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// 过滤条件
	Filters []*BotDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 是否查询全域名的三个特殊图标
	GlobalFlag *bool `json:"GlobalFlag,omitnil,omitempty" name:"GlobalFlag"`
}

func (r *DescribeApiAggregateTopNRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiAggregateTopNRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "TopN")
	delete(f, "StartTs")
	delete(f, "EndTs")
	delete(f, "Dimension")
	delete(f, "Filters")
	delete(f, "GlobalFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiAggregateTopNRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiAggregateTopNResponseParams struct {
	// topN结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*BotTopItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiAggregateTopNResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiAggregateTopNResponseParams `json:"Response"`
}

func (r *DescribeApiAggregateTopNResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiAggregateTopNResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiDetailRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 请求方法
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 是否仅查询敏感的，1表示查询，0表示不查询
	IsSensitive *int64 `json:"IsSensitive,omitnil,omitempty" name:"IsSensitive"`

	// 是否仅查询泛化的，1表示查询，0表示不查询
	IsPan *int64 `json:"IsPan,omitnil,omitempty" name:"IsPan"`
}

type DescribeApiDetailRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Api名称
	ApiName *string `json:"ApiName,omitnil,omitempty" name:"ApiName"`

	// 请求方法
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 是否仅查询敏感的，1表示查询，0表示不查询
	IsSensitive *int64 `json:"IsSensitive,omitnil,omitempty" name:"IsSensitive"`

	// 是否仅查询泛化的，1表示查询，0表示不查询
	IsPan *int64 `json:"IsPan,omitnil,omitempty" name:"IsPan"`
}

func (r *DescribeApiDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "ApiName")
	delete(f, "Method")
	delete(f, "IsSensitive")
	delete(f, "IsPan")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiDetailResponseParams struct {
	// 请求样例，json字符串格式
	Log *string `json:"Log,omitnil,omitempty" name:"Log"`

	// 完整请求样例
	FullReqLog *string `json:"FullReqLog,omitnil,omitempty" name:"FullReqLog"`

	// 请求参数样例列表
	ParameterList []*ApiParameterType `json:"ParameterList,omitnil,omitempty" name:"ParameterList"`

	// 当前场景标签
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 敏感字段
	SensitiveFields []*string `json:"SensitiveFields,omitnil,omitempty" name:"SensitiveFields"`

	// 7天内是否活跃
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// 访问ip数
	IpCount *int64 `json:"IpCount,omitnil,omitempty" name:"IpCount"`

	// 访问地域数量
	RegionCount *int64 `json:"RegionCount,omitnil,omitempty" name:"RegionCount"`

	// 关联事件数
	EventCount *int64 `json:"EventCount,omitnil,omitempty" name:"EventCount"`

	// 涉敏数据条数
	SensitiveCount *uint64 `json:"SensitiveCount,omitnil,omitempty" name:"SensitiveCount"`

	// 风险等级
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 响应体
	RspLog *string `json:"RspLog,omitnil,omitempty" name:"RspLog"`

	// 昨日访问峰值QPS
	MaxQPS *uint64 `json:"MaxQPS,omitnil,omitempty" name:"MaxQPS"`

	// 历史样例
	ApiDetailSampleHistory []*ApiDetailSampleHistory `json:"ApiDetailSampleHistory,omitnil,omitempty" name:"ApiDetailSampleHistory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiDetailResponseParams `json:"Response"`
}

func (r *DescribeApiDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiListVersionTwoRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 页面索引，第几页
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// 页面大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 过滤条件
	Filters []*ApiDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方法，1 升序，-1 降序
	Sort []*string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 是否进行总数查询
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// 查询开始时间
	StartTs *int64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 查询结束时间
	EndTs *int64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

type DescribeApiListVersionTwoRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 页面索引，第几页
	PageIndex *int64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// 页面大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 过滤条件
	Filters []*ApiDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方法，1 升序，-1 降序
	Sort []*string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 是否进行总数查询
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// 查询开始时间
	StartTs *int64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 查询结束时间
	EndTs *int64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

func (r *DescribeApiListVersionTwoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiListVersionTwoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "PageIndex")
	delete(f, "PageSize")
	delete(f, "Filters")
	delete(f, "Sort")
	delete(f, "NeedTotalCount")
	delete(f, "StartTs")
	delete(f, "EndTs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiListVersionTwoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiListVersionTwoResponseParams struct {
	// api资产列表
	Data []*ApiAsset `json:"Data,omitnil,omitempty" name:"Data"`

	// 总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiListVersionTwoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiListVersionTwoResponseParams `json:"Response"`
}

func (r *DescribeApiListVersionTwoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiListVersionTwoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecEventDetailRequestParams struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>API安全事件ID</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`
}

type DescribeApiSecEventDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>API安全事件ID</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`
}

func (r *DescribeApiSecEventDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecEventDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "EventId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiSecEventDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecEventDetailResponseParams struct {
	// <p>事件描述信息</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>事件基本信息</p>
	EventInfo *ApiEvent `json:"EventInfo,omitnil,omitempty" name:"EventInfo"`

	// <p>攻击源详情</p>
	AttackSource []*ApiSecAttackSource `json:"AttackSource,omitnil,omitempty" name:"AttackSource"`

	// <p>变更历史</p>
	ChangeHistory []*ApiSecEventChange `json:"ChangeHistory,omitnil,omitempty" name:"ChangeHistory"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiSecEventDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiSecEventDetailResponseParams `json:"Response"`
}

func (r *DescribeApiSecEventDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecEventDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecEventListRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 是否查询数量，默认不查询，为true则进行查询
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// 过滤条件
	Filters []*ApiDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 查询当前的页
	PageIndex *uint64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// 每一页显示多少条数据
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 排序，第一个元素为排序的key，第二个元素为排序规则，其中1 为升序排列，而-1 是用于降序排列
	Sort []*string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 查询开始时间
	StartTs *uint64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 查询结束时间
	EndTs *uint64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

type DescribeApiSecEventListRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 是否查询数量，默认不查询，为true则进行查询
	NeedTotalCount *bool `json:"NeedTotalCount,omitnil,omitempty" name:"NeedTotalCount"`

	// 过滤条件
	Filters []*ApiDataFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 查询当前的页
	PageIndex *uint64 `json:"PageIndex,omitnil,omitempty" name:"PageIndex"`

	// 每一页显示多少条数据
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 排序，第一个元素为排序的key，第二个元素为排序规则，其中1 为升序排列，而-1 是用于降序排列
	Sort []*string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 查询开始时间
	StartTs *uint64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 查询结束时间
	EndTs *uint64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

func (r *DescribeApiSecEventListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecEventListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "NeedTotalCount")
	delete(f, "Filters")
	delete(f, "PageIndex")
	delete(f, "PageSize")
	delete(f, "Sort")
	delete(f, "StartTs")
	delete(f, "EndTs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiSecEventListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecEventListResponseParams struct {
	// 事件列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*ApiEvent `json:"Data,omitnil,omitempty" name:"Data"`

	// 事件总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiSecEventListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiSecEventListResponseParams `json:"Response"`
}

func (r *DescribeApiSecEventListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecEventListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecSensitiveRuleListRequestParams struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>是否查询api提取规则策略，true表示查询</p>
	IsQueryApiExtractRule *bool `json:"IsQueryApiExtractRule,omitnil,omitempty" name:"IsQueryApiExtractRule"`

	// <p>是否查询api鉴权规则</p>
	IsQueryApiPrivilegeRule *bool `json:"IsQueryApiPrivilegeRule,omitnil,omitempty" name:"IsQueryApiPrivilegeRule"`

	// <p>是否查询api场景规则</p>
	IsQueryApiSceneRule *bool `json:"IsQueryApiSceneRule,omitnil,omitempty" name:"IsQueryApiSceneRule"`

	// <p>查询鉴权配置的时候，该rule只返回鉴权配置的规则</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>是否查询api自定义事件规则</p>
	IsQueryApiCustomEventRule *bool `json:"IsQueryApiCustomEventRule,omitnil,omitempty" name:"IsQueryApiCustomEventRule"`

	// <p>是否查询无效api排除策略</p>
	IsQueryApiExcludeRule *bool `json:"IsQueryApiExcludeRule,omitnil,omitempty" name:"IsQueryApiExcludeRule"`

	// <p>是否查询敏感数据加白规则</p>
	IsQueryApiSensitiveWhiteRule *bool `json:"IsQueryApiSensitiveWhiteRule,omitnil,omitempty" name:"IsQueryApiSensitiveWhiteRule"`
}

type DescribeApiSecSensitiveRuleListRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>是否查询api提取规则策略，true表示查询</p>
	IsQueryApiExtractRule *bool `json:"IsQueryApiExtractRule,omitnil,omitempty" name:"IsQueryApiExtractRule"`

	// <p>是否查询api鉴权规则</p>
	IsQueryApiPrivilegeRule *bool `json:"IsQueryApiPrivilegeRule,omitnil,omitempty" name:"IsQueryApiPrivilegeRule"`

	// <p>是否查询api场景规则</p>
	IsQueryApiSceneRule *bool `json:"IsQueryApiSceneRule,omitnil,omitempty" name:"IsQueryApiSceneRule"`

	// <p>查询鉴权配置的时候，该rule只返回鉴权配置的规则</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>是否查询api自定义事件规则</p>
	IsQueryApiCustomEventRule *bool `json:"IsQueryApiCustomEventRule,omitnil,omitempty" name:"IsQueryApiCustomEventRule"`

	// <p>是否查询无效api排除策略</p>
	IsQueryApiExcludeRule *bool `json:"IsQueryApiExcludeRule,omitnil,omitempty" name:"IsQueryApiExcludeRule"`

	// <p>是否查询敏感数据加白规则</p>
	IsQueryApiSensitiveWhiteRule *bool `json:"IsQueryApiSensitiveWhiteRule,omitnil,omitempty" name:"IsQueryApiSensitiveWhiteRule"`
}

func (r *DescribeApiSecSensitiveRuleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecSensitiveRuleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "IsQueryApiExtractRule")
	delete(f, "IsQueryApiPrivilegeRule")
	delete(f, "IsQueryApiSceneRule")
	delete(f, "RuleName")
	delete(f, "IsQueryApiCustomEventRule")
	delete(f, "IsQueryApiExcludeRule")
	delete(f, "IsQueryApiSensitiveWhiteRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiSecSensitiveRuleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiSecSensitiveRuleListResponseParams struct {
	// <p>api敏感规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*ApiSecSensitiveRule `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>规则数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>自定义敏感检测规则总开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>非内置规则的rulename列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RuleNameList []*string `json:"RuleNameList,omitnil,omitempty" name:"RuleNameList"`

	// <p>api提取规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiExtractRule []*ApiSecExtractRule `json:"ApiExtractRule,omitnil,omitempty" name:"ApiExtractRule"`

	// <p>api鉴权规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiSecPrivilegeRule []*ApiSecPrivilegeRule `json:"ApiSecPrivilegeRule,omitnil,omitempty" name:"ApiSecPrivilegeRule"`

	// <p>api场景规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiSecSceneRule []*ApiSecSceneRule `json:"ApiSecSceneRule,omitnil,omitempty" name:"ApiSecSceneRule"`

	// <p>自定义事件规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiSecCustomEventRule []*ApiSecCustomEventRule `json:"ApiSecCustomEventRule,omitnil,omitempty" name:"ApiSecCustomEventRule"`

	// <p>无效api排除规则列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiExcludeRule []*ApiSecExcludeRule `json:"ApiExcludeRule,omitnil,omitempty" name:"ApiExcludeRule"`

	// <p>敏感数据加白规则列表</p>
	ApiSecSensitiveWhiteRule []*ApiSecSensitiveWhiteRule `json:"ApiSecSensitiveWhiteRule,omitnil,omitempty" name:"ApiSecSensitiveWhiteRule"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiSecSensitiveRuleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiSecSensitiveRuleListResponseParams `json:"Response"`
}

func (r *DescribeApiSecSensitiveRuleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiSecSensitiveRuleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAreaBanAreasRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeAreaBanAreasRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeAreaBanAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAreaBanAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAreaBanAreasResponseParams struct {
	// 回包内容
	Data *DescribeAreaBanAreasRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAreaBanAreasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAreaBanAreasResponseParams `json:"Response"`
}

func (r *DescribeAreaBanAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAreaBanAreasRsp struct {
	// 状态 "0"：未开启地域封禁 "1"：开启地域封禁
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 数据来源 custom-自定义(默认)、batch-批量防护
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 字符串数据，配置的地域列表
	Areas []*string `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务详细配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 周期任务配置
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`
}

// Predefined struct for user
type DescribeAreaBanRuleRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeAreaBanRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeAreaBanRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAreaBanRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAreaBanRuleResponseParams struct {
	// 规则内容
	Data *AreaBanRule `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAreaBanRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAreaBanRuleResponseParams `json:"Response"`
}

func (r *DescribeAreaBanRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAreaBanSupportAreasRequestParams struct {

}

type DescribeAreaBanSupportAreasRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAreaBanSupportAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanSupportAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAreaBanSupportAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAreaBanSupportAreasResponseParams struct {
	// 地域封禁的地域列表，要解析成json后使用
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAreaBanSupportAreasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAreaBanSupportAreasResponseParams `json:"Response"`
}

func (r *DescribeAreaBanSupportAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAreaBanSupportAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackOverviewRequestParams struct {
	// 查询开始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 客户的Appid
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// 被查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeAttackOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 查询开始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 客户的Appid
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// 被查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeAttackOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "Appid")
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAttackOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackOverviewResponseParams struct {
	// 访问请求总数
	AccessCount *uint64 `json:"AccessCount,omitnil,omitempty" name:"AccessCount"`

	// Web攻击总数
	AttackCount *uint64 `json:"AttackCount,omitnil,omitempty" name:"AttackCount"`

	// 访问控制总数
	ACLCount *uint64 `json:"ACLCount,omitnil,omitempty" name:"ACLCount"`

	// CC攻击总数
	CCCount *uint64 `json:"CCCount,omitnil,omitempty" name:"CCCount"`

	// Bot攻击总数
	BotCount *uint64 `json:"BotCount,omitnil,omitempty" name:"BotCount"`

	// api资产总数
	ApiAssetsCount *uint64 `json:"ApiAssetsCount,omitnil,omitempty" name:"ApiAssetsCount"`

	// api风险事件数量
	ApiRiskEventCount *uint64 `json:"ApiRiskEventCount,omitnil,omitempty" name:"ApiRiskEventCount"`

	// 黑名单总数
	IPBlackCount *uint64 `json:"IPBlackCount,omitnil,omitempty" name:"IPBlackCount"`

	// 防篡改总数
	TamperCount *uint64 `json:"TamperCount,omitnil,omitempty" name:"TamperCount"`

	// 信息泄露总数
	LeakCount *uint64 `json:"LeakCount,omitnil,omitempty" name:"LeakCount"`

	// API风险事件周环比
	ApiRiskEventCircleCount *int64 `json:"ApiRiskEventCircleCount,omitnil,omitempty" name:"ApiRiskEventCircleCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAttackOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAttackOverviewResponseParams `json:"Response"`
}

func (r *DescribeAttackOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackTypeRequestParams struct {
	// 起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 兼容Host，逐步淘汰Host字段
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 域名过滤，不传则不过滤，用于替代Host字段，逐步淘汰Host
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeAttackTypeRequest struct {
	*tchttp.BaseRequest
	
	// 起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 兼容Host，逐步淘汰Host字段
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 域名过滤，不传则不过滤，用于替代Host字段，逐步淘汰Host
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeAttackTypeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackTypeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "Host")
	delete(f, "Edition")
	delete(f, "InstanceID")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAttackTypeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackTypeResponseParams struct {
	// 数量
	Piechart []*PiechartItem `json:"Piechart,omitnil,omitempty" name:"Piechart"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAttackTypeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAttackTypeResponseParams `json:"Response"`
}

func (r *DescribeAttackTypeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackTypeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackWhiteRuleRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的字段，支持user_id, signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持SignatureId, MatchContent
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAttackWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的字段，支持user_id, signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持SignatureId, MatchContent
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAttackWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAttackWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAttackWhiteRuleResponseParams struct {
	// 规则总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则白名单列表
	List []*UserWhiteRule `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAttackWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAttackWhiteRuleResponseParams `json:"Response"`
}

func (r *DescribeAttackWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAttackWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoDenyIPRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询IP自动封禁状态
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 计数标识
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 有效时间最小时间戳
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// 有效时间最大时间戳
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// 创建时间最小时间戳
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// 创建时间最大时间戳
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// 偏移量
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 限制条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 策略名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`
}

type DescribeAutoDenyIPRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询IP自动封禁状态
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 计数标识
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 有效时间最小时间戳
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// 有效时间最大时间戳
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// 创建时间最小时间戳
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// 创建时间最大时间戳
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// 偏移量
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 限制条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 策略名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`
}

func (r *DescribeAutoDenyIPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoDenyIPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Ip")
	delete(f, "Count")
	delete(f, "Category")
	delete(f, "VtsMin")
	delete(f, "VtsMax")
	delete(f, "CtsMin")
	delete(f, "CtsMax")
	delete(f, "Skip")
	delete(f, "Limit")
	delete(f, "Name")
	delete(f, "Sort")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoDenyIPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoDenyIPResponseParams struct {
	// 查询IP封禁状态返回结果
	Data *IpHitItemsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoDenyIPResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoDenyIPResponseParams `json:"Response"`
}

func (r *DescribeAutoDenyIPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoDenyIPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchCustomRuleListRequestParams struct {
	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页尺寸
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段
	// "update_time"-更新时间、"expire_time"-过期时间、"sort_id"-优先级、"id"-规则Id、"create_time"-创建时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型
	// desc-降序、asc-升序
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 数据类型 "custom-rule"-自定义规则、"custom-white-rule"-精准白名单
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 筛选列表
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeBatchCustomRuleListRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页尺寸
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段
	// "update_time"-更新时间、"expire_time"-过期时间、"sort_id"-优先级、"id"-规则Id、"create_time"-创建时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型
	// desc-降序、asc-升序
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 数据类型 "custom-rule"-自定义规则、"custom-white-rule"-精准白名单
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 筛选列表
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeBatchCustomRuleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchCustomRuleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "DataType")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBatchCustomRuleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchCustomRuleListResponseParams struct {
	// 批量自定义规则列表数据
	Data *BatchCustomRuleListData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBatchCustomRuleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBatchCustomRuleListResponseParams `json:"Response"`
}

func (r *DescribeBatchCustomRuleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchCustomRuleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchCustomWhiteRulesRequestParams struct {
	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页尺寸，默认为10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段"modify_time"-更新时间、"sort_id"-优先级、"id"-规则Id、"create_time"-创建时间，默认为update_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型desc-降序、asc-升序，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选列表，支持按照 ID：规则RuleId、Domain：生效的域名、Name：规则名称来筛选、ValidStatus：生效状态、Status：开关状态、TimerType：生效方式
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeBatchCustomWhiteRulesRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量，默认为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页尺寸，默认为10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段"modify_time"-更新时间、"sort_id"-优先级、"id"-规则Id、"create_time"-创建时间，默认为update_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型desc-降序、asc-升序，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选列表，支持按照 ID：规则RuleId、Domain：生效的域名、Name：规则名称来筛选、ValidStatus：生效状态、Status：开关状态、TimerType：生效方式
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeBatchCustomWhiteRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchCustomWhiteRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBatchCustomWhiteRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchCustomWhiteRulesResponseParams struct {
	// 批量规则列表  
	Data []*BatchCustomWhiteRule `json:"Data,omitnil,omitempty" name:"Data"`

	// 总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBatchCustomWhiteRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBatchCustomWhiteRulesResponseParams `json:"Response"`
}

func (r *DescribeBatchCustomWhiteRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchCustomWhiteRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchIpAccessControlRequestParams struct {
	// 筛选条件，支持 ActionType（可选的值为40：白名单，42：黑名单），ValidStatus（可选的值0：全部，1：生效，2：过期），Ip，Domains（域名列表），GroupId（防护对象组ID），GroupName（防护对象组名），RuleId（规则ID），TimerType（生效方式，1：永久生效，2：定时生效，3：按周周期生效，4：按月周期生效）
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// 限制
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`
}

type DescribeBatchIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 筛选条件，支持 ActionType（可选的值为40：白名单，42：黑名单），ValidStatus（可选的值0：全部，1：生效，2：过期），Ip，Domains（域名列表），GroupId（防护对象组ID），GroupName（防护对象组名），RuleId（规则ID），TimerType（生效方式，1：永久生效，2：定时生效，3：按周周期生效，4：按月周期生效）
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// 限制
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`
}

func (r *DescribeBatchIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "OffSet")
	delete(f, "Limit")
	delete(f, "Sort")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBatchIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBatchIpAccessControlResponseParams struct {
	// 输出
	Data *BatchIpAccessControlData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBatchIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBatchIpAccessControlResponseParams `json:"Response"`
}

func (r *DescribeBatchIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBatchIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotIdRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	BotId *string `json:"BotId,omitnil,omitempty" name:"BotId"`

	// 风险等级筛选
	Level []*int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 规则类型筛选"cbe-01": "爬虫型BOT", 	"cbe-02": "刷量型BOT", 	"cbe-03": "账号穷举型BOT", 	"cbe-04": "恶意扫描型BOT", 	"cbe-05": "DDoS型BOT", 	"cbe-06": "垃圾邮件发送型BOT", 	"cbe-07": "社交媒体自动化型BOT", 	"cbe-08": "竞争对手数据收集型BOT", 	"cbe-09": "恶意软件传播型BOT"
	BotIdType []*string `json:"BotIdType,omitnil,omitempty" name:"BotIdType"`

	// 规则开关-用于筛选: 0-全部 1-关闭 2-开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 动作类型-用于筛选
	RuleAction []*string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`
}

type DescribeBotIdRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	BotId *string `json:"BotId,omitnil,omitempty" name:"BotId"`

	// 风险等级筛选
	Level []*int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 规则类型筛选"cbe-01": "爬虫型BOT", 	"cbe-02": "刷量型BOT", 	"cbe-03": "账号穷举型BOT", 	"cbe-04": "恶意扫描型BOT", 	"cbe-05": "DDoS型BOT", 	"cbe-06": "垃圾邮件发送型BOT", 	"cbe-07": "社交媒体自动化型BOT", 	"cbe-08": "竞争对手数据收集型BOT", 	"cbe-09": "恶意软件传播型BOT"
	BotIdType []*string `json:"BotIdType,omitnil,omitempty" name:"BotIdType"`

	// 规则开关-用于筛选: 0-全部 1-关闭 2-开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 动作类型-用于筛选
	RuleAction []*string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`
}

func (r *DescribeBotIdRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotIdRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "SceneId")
	delete(f, "RuleId")
	delete(f, "BotId")
	delete(f, "Level")
	delete(f, "BotIdType")
	delete(f, "Status")
	delete(f, "RuleAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBotIdRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotIdRuleResponseParams struct {
	// 规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*BotIdDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// 符合条件的规则数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Bot规则数量统计信息
	StatInfo *BotIdStat `json:"StatInfo,omitnil,omitempty" name:"StatInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBotIdRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBotIdRuleResponseParams `json:"Response"`
}

func (r *DescribeBotIdRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotIdRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneListRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 每页数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 页码
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 场景模板类型，通过此下拉字段进行场景筛选。全部: all 登录: login  秒杀:seckill  爬内容：crawl 自定义: custom
	BusinessType []*string `json:"BusinessType,omitnil,omitempty" name:"BusinessType"`

	// 通过场景名称模糊搜索
	SceneName *string `json:"SceneName,omitnil,omitempty" name:"SceneName"`

	// 是否只显示默认场景
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// 是否仅显示生效场景
	IsValid *bool `json:"IsValid,omitnil,omitempty" name:"IsValid"`

	// 要查询的场景id
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`
}

type DescribeBotSceneListRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 每页数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 页码
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 场景模板类型，通过此下拉字段进行场景筛选。全部: all 登录: login  秒杀:seckill  爬内容：crawl 自定义: custom
	BusinessType []*string `json:"BusinessType,omitnil,omitempty" name:"BusinessType"`

	// 通过场景名称模糊搜索
	SceneName *string `json:"SceneName,omitnil,omitempty" name:"SceneName"`

	// 是否只显示默认场景
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// 是否仅显示生效场景
	IsValid *bool `json:"IsValid,omitnil,omitempty" name:"IsValid"`

	// 要查询的场景id
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`
}

func (r *DescribeBotSceneListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "BusinessType")
	delete(f, "SceneName")
	delete(f, "IsDefault")
	delete(f, "IsValid")
	delete(f, "SceneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBotSceneListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneListResponseParams struct {
	// 符合筛选条件的场景数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 当TotalCount为0时，返回空
	BotSceneList []*BotSceneInfo `json:"BotSceneList,omitnil,omitempty" name:"BotSceneList"`

	// true-简易模式
	SimpleFlag *bool `json:"SimpleFlag,omitnil,omitempty" name:"SimpleFlag"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBotSceneListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBotSceneListResponseParams `json:"Response"`
}

func (r *DescribeBotSceneListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneOverviewRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeBotSceneOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeBotSceneOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBotSceneOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneOverviewResponseParams struct {
	// BOT总开关
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 场景总数
	SceneCount *int64 `json:"SceneCount,omitnil,omitempty" name:"SceneCount"`

	// 生效场景数
	ValidSceneCount *int64 `json:"ValidSceneCount,omitnil,omitempty" name:"ValidSceneCount"`

	// 当前开启的、匹配范围为全局、优先级最高的场景
	CurrentGlobalScene *GlobalSceneInfo `json:"CurrentGlobalScene,omitnil,omitempty" name:"CurrentGlobalScene"`

	// 自定义规则总数，不包括BOT白名单
	CustomRuleNums *int64 `json:"CustomRuleNums,omitnil,omitempty" name:"CustomRuleNums"`

	// 图灵盾开关状态
	TldStatus *bool `json:"TldStatus,omitnil,omitempty" name:"TldStatus"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBotSceneOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBotSceneOverviewResponseParams `json:"Response"`
}

func (r *DescribeBotSceneOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneUCBRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 翻页组件的起始页
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 翻页组件的页数据条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置处调用时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 需要过滤的动作
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 需要过滤的规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 兼容老数据和新旧版前端
	VersionFlag *string `json:"VersionFlag,omitnil,omitempty" name:"VersionFlag"`

	// 生效方式：0-全部 1-永久生效 2-定时生效 3-周粒度生效 4-月粒度生效
	TimerType *uint64 `json:"TimerType,omitnil,omitempty" name:"TimerType"`

	// 0-全部 1-生效中 2-已过期
	ValidStatus *uint64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 规则id
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// batch表示批量规则、scene表示场景规则，不传表示全部
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type DescribeBotSceneUCBRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 翻页组件的起始页
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 翻页组件的页数据条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置处调用时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 需要过滤的动作
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 需要过滤的规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 兼容老数据和新旧版前端
	VersionFlag *string `json:"VersionFlag,omitnil,omitempty" name:"VersionFlag"`

	// 生效方式：0-全部 1-永久生效 2-定时生效 3-周粒度生效 4-月粒度生效
	TimerType *uint64 `json:"TimerType,omitnil,omitempty" name:"TimerType"`

	// 0-全部 1-生效中 2-已过期
	ValidStatus *uint64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 规则id
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// batch表示批量规则、scene表示场景规则，不传表示全部
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

func (r *DescribeBotSceneUCBRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneUCBRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Skip")
	delete(f, "Limit")
	delete(f, "Sort")
	delete(f, "SceneId")
	delete(f, "Operate")
	delete(f, "Name")
	delete(f, "VersionFlag")
	delete(f, "TimerType")
	delete(f, "ValidStatus")
	delete(f, "RuleId")
	delete(f, "Source")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBotSceneUCBRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBotSceneUCBRuleResponseParams struct {
	// 返回数据包
	Data *DescribeBotUCBRuleRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBotSceneUCBRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBotSceneUCBRuleResponseParams `json:"Response"`
}

func (r *DescribeBotSceneUCBRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBotSceneUCBRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeBotUCBRuleRsp struct {
	// 规则列表
	Res []*InOutputBotUCBRule `json:"Res,omitnil,omitempty" name:"Res"`

	// 规则总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type DescribeCCAutoStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeCCAutoStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeCCAutoStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCAutoStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCCAutoStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCCAutoStatusResponseParams struct {
	// 配置状态，0表示关闭，1表示开启
	AutoCCSwitch *int64 `json:"AutoCCSwitch,omitnil,omitempty" name:"AutoCCSwitch"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCCAutoStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCCAutoStatusResponseParams `json:"Response"`
}

func (r *DescribeCCAutoStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCAutoStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCCRuleListRequestParams struct {
	// 需要查询的API所属的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 目前支持根据ts_version排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 过滤数组,name可以是如下的值： RuleID,ParamName,Url,Action,Method,Source,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeCCRuleListRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的API所属的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 目前支持根据ts_version排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 过滤数组,name可以是如下的值： RuleID,ParamName,Url,Action,Method,Source,Status
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeCCRuleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCRuleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Filters")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCCRuleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCCRuleListResponseParams struct {
	// 查询到的CC规则的列表
	Data *CCRuleLists `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCCRuleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCCRuleListResponseParams `json:"Response"`
}

func (r *DescribeCCRuleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCRuleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCCRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 页码
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页的数目
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// clb-waf 或者 sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 过滤条件
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DescribeCCRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 页码
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页的数目
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// clb-waf 或者 sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 过滤条件
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DescribeCCRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Sort")
	delete(f, "Edition")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCCRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCCRuleResponseParams struct {
	// 结果
	Data *CCRuleData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCCRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCCRuleResponseParams `json:"Response"`
}

func (r *DescribeCCRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCCRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCertificateVerifyResultRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 证书类型，此参数和GmCertType不可同时为0。 0：不检测国际标准证书 1：证书来源为自有证书 2：证书来源为托管证书
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// CertType为1时，需要填充此参数，表示自有证书的证书链
	Certificate *string `json:"Certificate,omitnil,omitempty" name:"Certificate"`

	// CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	CertID *string `json:"CertID,omitnil,omitempty" name:"CertID"`

	// CertType为1时，需要填充此参数，表示自有证书的私钥
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 国密证书类型，此参数和CertType不可同时为0。0：不检测国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的证书链
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的私钥
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`
}

type DescribeCertificateVerifyResultRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 证书类型，此参数和GmCertType不可同时为0。 0：不检测国际标准证书 1：证书来源为自有证书 2：证书来源为托管证书
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// CertType为1时，需要填充此参数，表示自有证书的证书链
	Certificate *string `json:"Certificate,omitnil,omitempty" name:"Certificate"`

	// CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	CertID *string `json:"CertID,omitnil,omitempty" name:"CertID"`

	// CertType为1时，需要填充此参数，表示自有证书的私钥
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 国密证书类型，此参数和CertType不可同时为0。0：不检测国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的证书链
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的私钥
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`
}

func (r *DescribeCertificateVerifyResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCertificateVerifyResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "CertType")
	delete(f, "Certificate")
	delete(f, "CertID")
	delete(f, "PrivateKey")
	delete(f, "GmCertType")
	delete(f, "GmCert")
	delete(f, "GmPrivateKey")
	delete(f, "GmEncCert")
	delete(f, "GmEncPrivateKey")
	delete(f, "GmSSLId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCertificateVerifyResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCertificateVerifyResultResponseParams struct {
	// 状态码。
	// 0：证书正常
	// 310：证书异常
	// 311：证书过期
	// 312：证书即将过期
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 错误详情
	Detail []*string `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 过期时间
	NotAfter *string `json:"NotAfter,omitnil,omitempty" name:"NotAfter"`

	// 证书是否改变。
	// 0：未变化
	// 1：有变化
	Changed *int64 `json:"Changed,omitnil,omitempty" name:"Changed"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCertificateVerifyResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCertificateVerifyResultResponseParams `json:"Response"`
}

func (r *DescribeCertificateVerifyResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCertificateVerifyResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCiphersDetailRequestParams struct {

}

type DescribeCiphersDetailRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeCiphersDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCiphersDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCiphersDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCiphersDetailResponseParams struct {
	// 加密套件信息
	Ciphers []*TLSCiphers `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCiphersDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCiphersDetailResponseParams `json:"Response"`
}

func (r *DescribeCiphersDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCiphersDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomPageRequestParams struct {
	// <p>过滤条件，支持Type、Source、ContentType、Mode进行过滤</p>
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>容量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCustomPageRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件，支持Type、Source、ContentType、Mode进行过滤</p>
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>容量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCustomPageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomPageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCustomPageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomPageResponseParams struct {
	// <p>用户自定义页面</p>
	Pages []*CustomPageItem `json:"Pages,omitnil,omitempty" name:"Pages"`

	// <p>此appid支持的自定义拦截页面数量上限</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCustomPageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCustomPageResponseParams `json:"Response"`
}

func (r *DescribeCustomPageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomPageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomPageRuleRequestParams struct {
	// 自定义页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 支持Domain、RuleID进行过滤
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCustomPageRuleRequest struct {
	*tchttp.BaseRequest
	
	// 自定义页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 支持Domain、RuleID进行过滤
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCustomPageRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomPageRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCustomPageRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomPageRuleResponseParams struct {
	// 页面引用的规则列表
	RuleList []*CustomPageRuleItem `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 规则条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCustomPageRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCustomPageRuleResponseParams `json:"Response"`
}

func (r *DescribeCustomPageRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomPageRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomRuleListRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,RuleName,Match
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// exp_ts或者mod_ts
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 查询的域名列表,访问控制页面不用传
	DomainList []*string `json:"DomainList,omitnil,omitempty" name:"DomainList"`
}

type DescribeCustomRuleListRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,RuleName,Match
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// exp_ts或者mod_ts
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 查询的域名列表,访问控制页面不用传
	DomainList []*string `json:"DomainList,omitnil,omitempty" name:"DomainList"`
}

func (r *DescribeCustomRuleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomRuleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Order")
	delete(f, "By")
	delete(f, "DomainList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCustomRuleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomRuleListResponseParams struct {
	// 规则详情
	RuleList []*DescribeCustomRulesRspRuleListItem `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 规则条数
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCustomRuleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCustomRuleListResponseParams `json:"Response"`
}

func (r *DescribeCustomRuleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomRuleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCustomRulesRspRuleListItem struct {
	// 动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向，5代表JS校验
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 跳过的策略
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 过期时间
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 策略名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 重定向地址
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 策略ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 优先级
	SortId *string `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 生效状态
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置信息
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 周期任务粒度
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 自定义标签，风控规则用，用来表示是内置规则还是用户自定义的
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 拦截页面id
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 规则灰度的比例，默认是100，不灰度
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

// Predefined struct for user
type DescribeCustomWhiteRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,RuleName,Match
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// exp_ts或者mod_ts
	By *string `json:"By,omitnil,omitempty" name:"By"`
}

type DescribeCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组,name可以是如下的值： RuleID,RuleName,Match
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// exp_ts或者mod_ts
	By *string `json:"By,omitnil,omitempty" name:"By"`
}

func (r *DescribeCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Order")
	delete(f, "By")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomWhiteRuleResponseParams struct {
	// 规则详情
	RuleList []*DescribeCustomRulesRspRuleListItem `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 规则条数
	TotalCount *string `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *DescribeCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainCountInfoRequestParams struct {

}

type DescribeDomainCountInfoRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDomainCountInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainCountInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainCountInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainCountInfoResponseParams struct {
	// 域名总数
	AllDomain *uint64 `json:"AllDomain,omitnil,omitempty" name:"AllDomain"`

	// 最近发现时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 接入域名总数
	WafDomainCount *uint64 `json:"WafDomainCount,omitnil,omitempty" name:"WafDomainCount"`

	// 剩下配额
	LeftDomainCount *uint64 `json:"LeftDomainCount,omitnil,omitempty" name:"LeftDomainCount"`

	// 开启防护域名数
	OpenWafDomain *uint64 `json:"OpenWafDomain,omitnil,omitempty" name:"OpenWafDomain"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainCountInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainCountInfoResponseParams `json:"Response"`
}

func (r *DescribeDomainCountInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainCountInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainDetailsClbRequestParams struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeDomainDetailsClbRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeDomainDetailsClbRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainDetailsClbRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainDetailsClbRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainDetailsClbResponseParams struct {
	// <p>clb域名详情</p>
	DomainsClbPartInfo *ClbDomainsInfo `json:"DomainsClbPartInfo,omitnil,omitempty" name:"DomainsClbPartInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainDetailsClbResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainDetailsClbResponseParams `json:"Response"`
}

func (r *DescribeDomainDetailsClbResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainDetailsClbResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainDetailsSaasRequestParams struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeDomainDetailsSaasRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeDomainDetailsSaasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainDetailsSaasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainDetailsSaasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainDetailsSaasResponseParams struct {
	// <p>域名详情</p>
	DomainsPartInfo *DomainsPartInfo `json:"DomainsPartInfo,omitnil,omitempty" name:"DomainsPartInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainDetailsSaasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainDetailsSaasResponseParams `json:"Response"`
}

func (r *DescribeDomainDetailsSaasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainDetailsSaasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainRulesRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeDomainRulesRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeDomainRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainRulesResponseParams struct {
	// 规则列表详情
	Rules []*Rule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainRulesResponseParams `json:"Response"`
}

func (r *DescribeDomainRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainVerifyResultRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeDomainVerifyResultRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeDomainVerifyResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainVerifyResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainVerifyResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainVerifyResultResponseParams struct {
	// 结果描述；如果可以添加返回空字符串
	Msg *string `json:"Msg,omitnil,omitempty" name:"Msg"`

	// 检验状态：0表示可以添加，大于0为不能添加
	VerifyCode *int64 `json:"VerifyCode,omitnil,omitempty" name:"VerifyCode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainVerifyResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainVerifyResultResponseParams `json:"Response"`
}

func (r *DescribeDomainVerifyResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainVerifyResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainWhiteRulesRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 请求的白名单匹配路径
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 翻到多少页
	Page *uint64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 每页展示的条数
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 排序方式,desc表示降序，asc表示升序
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DescribeDomainWhiteRulesRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 请求的白名单匹配路径
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 翻到多少页
	Page *uint64 `json:"Page,omitnil,omitempty" name:"Page"`

	// 每页展示的条数
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 排序方式,desc表示降序，asc表示升序
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *DescribeDomainWhiteRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainWhiteRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Url")
	delete(f, "Page")
	delete(f, "Count")
	delete(f, "Sort")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainWhiteRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainWhiteRulesResponseParams struct {
	// 规则列表
	RuleList []*RuleList `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// 规则的数量
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainWhiteRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainWhiteRulesResponseParams `json:"Response"`
}

func (r *DescribeDomainWhiteRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainWhiteRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainsRequestParams struct {
	// <p>分页偏移量，取Limit整数倍。最小值为0，最大值= Total/Limit向上取整</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回域名的数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤数组，过滤字段包括：Edition：实例版本，sparta-waf或clb-waf AlbType：七层接入类型细分，clb或tsegw或apisix或scf Domain：域名 DomainId：域名ID InstanceName：实例名称 InstanceId：实例ID FlowMode：流量接入模式，仅支持CLBWAF FlowCheckMode：流量体检模式，仅支持CLBWAF ClsStatus：日志开关 Status：WAF开关BotStatus：BOT开关 ApiStatus：API安全开关 Engine：引擎模式 UpstreamIP：源站IP，仅支持SAAS型WAF UpstreamDomain：源站域名，仅支持SAAS型WAF DomainState：域名状态，仅支持SAAS型WAF SgState：安全组状态，仅支持SAAS型WAF Label：分组标签，同时仅支持一种标签过滤</p>
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，取Limit整数倍。最小值为0，最大值= Total/Limit向上取整</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回域名的数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤数组，过滤字段包括：Edition：实例版本，sparta-waf或clb-waf AlbType：七层接入类型细分，clb或tsegw或apisix或scf Domain：域名 DomainId：域名ID InstanceName：实例名称 InstanceId：实例ID FlowMode：流量接入模式，仅支持CLBWAF FlowCheckMode：流量体检模式，仅支持CLBWAF ClsStatus：日志开关 Status：WAF开关BotStatus：BOT开关 ApiStatus：API安全开关 Engine：引擎模式 UpstreamIP：源站IP，仅支持SAAS型WAF UpstreamDomain：源站域名，仅支持SAAS型WAF DomainState：域名状态，仅支持SAAS型WAF SgState：安全组状态，仅支持SAAS型WAF Label：分组标签，同时仅支持一种标签过滤</p>
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainsResponseParams struct {
	// <p>总数</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>domain列表</p>
	Domains []*DomainInfo `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainsResponseParams `json:"Response"`
}

func (r *DescribeDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExportsRequestParams struct {
	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeExportsRequest struct {
	*tchttp.BaseRequest
	
	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 分页的偏移量，默认值为0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单页限制数目，默认值为20，最大值100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeExportsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeExportsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeExportsResponseParams struct {
	// 日志导出列表
	Exports []*ExportInfo `json:"Exports,omitnil,omitempty" name:"Exports"`

	// 总数目
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeExportsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeExportsResponseParams `json:"Response"`
}

func (r *DescribeExportsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeExportsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFindDomainListRequestParams struct {
	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 是否接入waf；传"1"返回接入域名的详情，传"0"返回未接入域名的详情，传""返回接入和未接入域名的详情
	IsWafDomain *string `json:"IsWafDomain,omitnil,omitempty" name:"IsWafDomain"`

	// 排序参数
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeFindDomainListRequest struct {
	*tchttp.BaseRequest
	
	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤条件
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 是否接入waf；传"1"返回接入域名的详情，传"0"返回未接入域名的详情，传""返回接入和未接入域名的详情
	IsWafDomain *string `json:"IsWafDomain,omitnil,omitempty" name:"IsWafDomain"`

	// 排序参数
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeFindDomainListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFindDomainListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Key")
	delete(f, "IsWafDomain")
	delete(f, "By")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFindDomainListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFindDomainListResponseParams struct {
	// 域名总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 域名信息列表
	List []*FindAllDomainDetail `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFindDomainListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFindDomainListResponseParams `json:"Response"`
}

func (r *DescribeFindDomainListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFindDomainListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFlowTrendRequestParams struct {
	// 需要获取流量趋势的域名, all表示所有域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 起始时间戳，精度秒
	StartTs *int64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 结束时间戳，精度秒
	EndTs *int64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

type DescribeFlowTrendRequest struct {
	*tchttp.BaseRequest
	
	// 需要获取流量趋势的域名, all表示所有域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 起始时间戳，精度秒
	StartTs *int64 `json:"StartTs,omitnil,omitempty" name:"StartTs"`

	// 结束时间戳，精度秒
	EndTs *int64 `json:"EndTs,omitnil,omitempty" name:"EndTs"`
}

func (r *DescribeFlowTrendRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFlowTrendRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "StartTs")
	delete(f, "EndTs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFlowTrendRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFlowTrendResponseParams struct {
	// 流量趋势数据
	Data []*BotStatPointItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFlowTrendResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFlowTrendResponseParams `json:"Response"`
}

func (r *DescribeFlowTrendResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFlowTrendResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHistogramRequestParams struct {
	// <p>起始时间</p>
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>结束时间</p>
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// <p>聚类字段，ip为ip聚合，art为响应耗时聚合，url为url聚合，local为ip转化的城市聚合,qps为每秒请求数峰值的聚合，up为上行带宽峰值聚合，down为下行带峰值聚合</p>
	QueryField *string `json:"QueryField,omitnil,omitempty" name:"QueryField"`

	// <p>条件，access为访问日志，attack为攻击日志</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>兼容Host，逐步淘汰Host字段</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>只有两个值有效，sparta-waf，clb-waf，不传则不过滤</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>WAF实例ID，不传则不过滤</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>域名过滤，不传则不过滤，用于替代Host字段，逐步淘汰Host</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeHistogramRequest struct {
	*tchttp.BaseRequest
	
	// <p>起始时间</p>
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// <p>结束时间</p>
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// <p>聚类字段，ip为ip聚合，art为响应耗时聚合，url为url聚合，local为ip转化的城市聚合,qps为每秒请求数峰值的聚合，up为上行带宽峰值聚合，down为下行带峰值聚合</p>
	QueryField *string `json:"QueryField,omitnil,omitempty" name:"QueryField"`

	// <p>条件，access为访问日志，attack为攻击日志</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>兼容Host，逐步淘汰Host字段</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>只有两个值有效，sparta-waf，clb-waf，不传则不过滤</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>WAF实例ID，不传则不过滤</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>域名过滤，不传则不过滤，用于替代Host字段，逐步淘汰Host</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "QueryField")
	delete(f, "Source")
	delete(f, "Host")
	delete(f, "Edition")
	delete(f, "InstanceID")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHistogramResponseParams struct {
	// <p>统计数据</p>
	Histogram []*string `json:"Histogram,omitnil,omitempty" name:"Histogram"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHistogramResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHistogramResponseParams `json:"Response"`
}

func (r *DescribeHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostLimitRequestParams struct {
	// 添加的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 流量来源类型，'clb'表示CLB负载均衡，'apisix'表示自建网关（含Kong），'tsegw'表示TSE云原生网关
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`
}

type DescribeHostLimitRequest struct {
	*tchttp.BaseRequest
	
	// 添加的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 流量来源类型，'clb'表示CLB负载均衡，'apisix'表示自建网关（含Kong），'tsegw'表示TSE云原生网关
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`
}

func (r *DescribeHostLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "InstanceID")
	delete(f, "AlbType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHostLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostLimitResponseParams struct {
	// 成功返回的状态码
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHostLimitResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHostLimitResponseParams `json:"Response"`
}

func (r *DescribeHostLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeHostRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeHostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostResponseParams struct {
	// 域名详情
	Host *HostRecord `json:"Host,omitnil,omitempty" name:"Host"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHostResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHostResponseParams `json:"Response"`
}

func (r *DescribeHostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostsRequestParams struct {
	// 防护域名，如果是要查询某一具体的防护域名则传入此参数，要求是准确的域名，此参数不支持模糊搜索
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护域名ID，如果是要查询某一具体的防护域名则传入此参数，要求是准确的域名ID，此参数不支持模糊搜索
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 搜索条件，根据此参数对域名做模糊搜索
	Search *string `json:"Search,omitnil,omitempty" name:"Search"`

	// 复杂的搜索条件
	Item *SearchItem `json:"Item,omitnil,omitempty" name:"Item"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeHostsRequest struct {
	*tchttp.BaseRequest
	
	// 防护域名，如果是要查询某一具体的防护域名则传入此参数，要求是准确的域名，此参数不支持模糊搜索
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护域名ID，如果是要查询某一具体的防护域名则传入此参数，要求是准确的域名ID，此参数不支持模糊搜索
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 搜索条件，根据此参数对域名做模糊搜索
	Search *string `json:"Search,omitnil,omitempty" name:"Search"`

	// 复杂的搜索条件
	Item *SearchItem `json:"Item,omitnil,omitempty" name:"Item"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeHostsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "Search")
	delete(f, "Item")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHostsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHostsResponseParams struct {
	// 防护域名列表的长度
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 防护域名的列表
	HostList []*HostRecord `json:"HostList,omitnil,omitempty" name:"HostList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHostsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHostsResponseParams `json:"Response"`
}

func (r *DescribeHostsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHostsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesRequestParams struct {
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 释放延期标识，0表示不延期，1表示延期释放
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`
}

type DescribeInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤数组
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 释放延期标识，0表示不延期，1表示延期释放
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`
}

func (r *DescribeInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "FreeDelayFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesResponseParams struct {
	// 总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// instance列表
	Instances []*InstanceInfo `json:"Instances,omitnil,omitempty" name:"Instances"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstancesResponseParams `json:"Response"`
}

func (r *DescribeInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIpAccessControlRequestParams struct {
	// <p>域名，当操作对象为全局规则时，Domain参数应填写为&quot;global&quot;</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>计数标识</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>动作，40表示查询白名单，42表示查询黑名单</p>
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>最小有效时间的时间戳</p>
	//
	// Deprecated: VtsMin is deprecated.
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// <p>最大有效时间的时间戳</p>
	//
	// Deprecated: VtsMax is deprecated.
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// <p>最小创建时间的时间戳</p>
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// <p>最大创建时间的时间戳</p>
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// <p>分页偏移量，取Limit整数倍。最小值为0，最大值= Total/Limit向上取整</p>
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// <p>每页返回的数量，默认为20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>用于按数据来源过滤黑白名单记录，非必填（默认为空字符串，表示不过滤/查询全部）。 &quot;&quot; (空字符串)    ，不按来源过滤，返回所有记录（默认值） custom（自定义），用户在控制台手动添加的黑白名单规则 cc（CC 防护    ），由 CC 防护模块自动添加的 IP 黑白名单 bot（Bot 防护），由 Bot 防护模块自动添加的 IP 黑白名单 batch（批量域名防护），批量域名维度添加的黑白名单规则 batch-group（防护对象组），防护对象组维度添加的黑白名单规则</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>排序参数</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>IP</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>生效状态，1表示生效中，2表示过期，0表示全部</p>
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// <p>最小有效时间的时间戳</p>
	ValidTimeStampMin *string `json:"ValidTimeStampMin,omitnil,omitempty" name:"ValidTimeStampMin"`

	// <p>最大有效时间的时间戳</p>
	ValidTimeStampMax *string `json:"ValidTimeStampMax,omitnil,omitempty" name:"ValidTimeStampMax"`

	// <p>规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>0表示全部，1表示永久生效，2表示定时生效，3表示周粒度生效，4表示月粒度生效</p>
	TimerType *int64 `json:"TimerType,omitnil,omitempty" name:"TimerType"`

	// <p>查询的ip列表</p>
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`
}

type DescribeIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名，当操作对象为全局规则时，Domain参数应填写为&quot;global&quot;</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>计数标识</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>动作，40表示查询白名单，42表示查询黑名单</p>
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>最小有效时间的时间戳</p>
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// <p>最大有效时间的时间戳</p>
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// <p>最小创建时间的时间戳</p>
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// <p>最大创建时间的时间戳</p>
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// <p>分页偏移量，取Limit整数倍。最小值为0，最大值= Total/Limit向上取整</p>
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// <p>每页返回的数量，默认为20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>用于按数据来源过滤黑白名单记录，非必填（默认为空字符串，表示不过滤/查询全部）。 &quot;&quot; (空字符串)    ，不按来源过滤，返回所有记录（默认值） custom（自定义），用户在控制台手动添加的黑白名单规则 cc（CC 防护    ），由 CC 防护模块自动添加的 IP 黑白名单 bot（Bot 防护），由 Bot 防护模块自动添加的 IP 黑白名单 batch（批量域名防护），批量域名维度添加的黑白名单规则 batch-group（防护对象组），防护对象组维度添加的黑白名单规则</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>排序参数</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>IP</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>生效状态，1表示生效中，2表示过期，0表示全部</p>
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// <p>最小有效时间的时间戳</p>
	ValidTimeStampMin *string `json:"ValidTimeStampMin,omitnil,omitempty" name:"ValidTimeStampMin"`

	// <p>最大有效时间的时间戳</p>
	ValidTimeStampMax *string `json:"ValidTimeStampMax,omitnil,omitempty" name:"ValidTimeStampMax"`

	// <p>规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>0表示全部，1表示永久生效，2表示定时生效，3表示周粒度生效，4表示月粒度生效</p>
	TimerType *int64 `json:"TimerType,omitnil,omitempty" name:"TimerType"`

	// <p>查询的ip列表</p>
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`
}

func (r *DescribeIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Count")
	delete(f, "ActionType")
	delete(f, "VtsMin")
	delete(f, "VtsMax")
	delete(f, "CtsMin")
	delete(f, "CtsMax")
	delete(f, "OffSet")
	delete(f, "Limit")
	delete(f, "Source")
	delete(f, "Sort")
	delete(f, "Ip")
	delete(f, "ValidStatus")
	delete(f, "ValidTimeStampMin")
	delete(f, "ValidTimeStampMax")
	delete(f, "RuleId")
	delete(f, "TimerType")
	delete(f, "IpList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIpAccessControlResponseParams struct {
	// <p>输出</p>
	Data *IpAccessControlData `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>已经使用的IP黑白名单的IP总数</p>
	UsedTotal *uint64 `json:"UsedTotal,omitnil,omitempty" name:"UsedTotal"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIpAccessControlResponseParams `json:"Response"`
}

func (r *DescribeIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIpHitItemsRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 计数标识
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 类别，ip封禁传值auto_deny
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 有效时间最小时间戳
	//
	// Deprecated: VtsMin is deprecated.
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// 有效时间最大时间戳
	//
	// Deprecated: VtsMax is deprecated.
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// 创建时间最小时间戳
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// 创建时间最大时间戳
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// 偏移参数
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 限制数目，category不等于threat_intelligence时，该值需要必传
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 策略名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// IP,category传threat_intelligence的时候，该值必传
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 有效时间最小时间戳
	ValidTimeStampMin *uint64 `json:"ValidTimeStampMin,omitnil,omitempty" name:"ValidTimeStampMin"`

	// 有效时间最大时间戳
	ValidTimeStampMax *uint64 `json:"ValidTimeStampMax,omitnil,omitempty" name:"ValidTimeStampMax"`
}

type DescribeIpHitItemsRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 计数标识
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 类别，ip封禁传值auto_deny
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 有效时间最小时间戳
	VtsMin *uint64 `json:"VtsMin,omitnil,omitempty" name:"VtsMin"`

	// 有效时间最大时间戳
	VtsMax *uint64 `json:"VtsMax,omitnil,omitempty" name:"VtsMax"`

	// 创建时间最小时间戳
	CtsMin *uint64 `json:"CtsMin,omitnil,omitempty" name:"CtsMin"`

	// 创建时间最大时间戳
	CtsMax *uint64 `json:"CtsMax,omitnil,omitempty" name:"CtsMax"`

	// 偏移参数
	Skip *uint64 `json:"Skip,omitnil,omitempty" name:"Skip"`

	// 限制数目，category不等于threat_intelligence时，该值需要必传
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 策略名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 排序参数
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// IP,category传threat_intelligence的时候，该值必传
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 有效时间最小时间戳
	ValidTimeStampMin *uint64 `json:"ValidTimeStampMin,omitnil,omitempty" name:"ValidTimeStampMin"`

	// 有效时间最大时间戳
	ValidTimeStampMax *uint64 `json:"ValidTimeStampMax,omitnil,omitempty" name:"ValidTimeStampMax"`
}

func (r *DescribeIpHitItemsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIpHitItemsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Count")
	delete(f, "Category")
	delete(f, "VtsMin")
	delete(f, "VtsMax")
	delete(f, "CtsMin")
	delete(f, "CtsMax")
	delete(f, "Skip")
	delete(f, "Limit")
	delete(f, "Name")
	delete(f, "Sort")
	delete(f, "Ip")
	delete(f, "ValidTimeStampMin")
	delete(f, "ValidTimeStampMax")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIpHitItemsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIpHitItemsResponseParams struct {
	// 结果
	Data *IpHitItemsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIpHitItemsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIpHitItemsResponseParams `json:"Response"`
}

func (r *DescribeIpHitItemsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIpHitItemsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMContentRuleListRequestParams struct {

}

type DescribeLLMContentRuleListRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeLLMContentRuleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMContentRuleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMContentRuleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMContentRuleListResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMContentRuleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMContentRuleListResponseParams `json:"Response"`
}

func (r *DescribeLLMContentRuleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMContentRuleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMContentSecCheckRequestParams struct {
	// <p>服务id，使用哪一套防护策略，就需要传哪一套服务id，模型会检测该服务id下的所有规则</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>流量类型，是入向流量还是出向流量，入向：1，出向：2；入向和出向必填</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>实例id，必传</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>要审核的内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>一问一答的对话的id</p>
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// <p>标识用户的id，限速使用，不填，则限速会不生效</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>token使用量，不填，会采用默认的token计算方法，计算的是模型的消耗，因为该值时在出向方向上添加，即Type=2</p>
	TokenUsage *uint64 `json:"TokenUsage,omitnil,omitempty" name:"TokenUsage"`

	// <p>图片base64编码后的数据,body大小最大支持10M</p>
	ImageEncode *string `json:"ImageEncode,omitnil,omitempty" name:"ImageEncode"`

	// <p>tool_call 场景工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>tool_call 场景工具参数</p>
	ToolArgs *string `json:"ToolArgs,omitnil,omitempty" name:"ToolArgs"`

	// <p>多轮对话的id</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>意图检测请求内容</p>
	IntentContent *IntentContent `json:"IntentContent,omitnil,omitempty" name:"IntentContent"`

	// <p>客户端来源IP地址，用于白名单匹配等场景，支持IPv4和IPv6格式</p>
	ClientIP *string `json:"ClientIP,omitnil,omitempty" name:"ClientIP"`

	// 多轮历史用户输入，按时间旧到新排列，仅用于提示词注入检测
	// 入参限制：最多10条，超出保留最新10条；History + Content 拼接后不超过6K字符，超限从最早History开始丢弃
	History []*string `json:"History,omitnil,omitempty" name:"History"`

	// 待检测的URL列表，用于恶意URL检测
	// 入参限制：最多50个，单个URL长度不超过2048字符，超出截断
	Urls []*string `json:"Urls,omitnil,omitempty" name:"Urls"`
}

type DescribeLLMContentSecCheckRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务id，使用哪一套防护策略，就需要传哪一套服务id，模型会检测该服务id下的所有规则</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>流量类型，是入向流量还是出向流量，入向：1，出向：2；入向和出向必填</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>实例id，必传</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>要审核的内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>一问一答的对话的id</p>
	ChatId *string `json:"ChatId,omitnil,omitempty" name:"ChatId"`

	// <p>标识用户的id，限速使用，不填，则限速会不生效</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>token使用量，不填，会采用默认的token计算方法，计算的是模型的消耗，因为该值时在出向方向上添加，即Type=2</p>
	TokenUsage *uint64 `json:"TokenUsage,omitnil,omitempty" name:"TokenUsage"`

	// <p>图片base64编码后的数据,body大小最大支持10M</p>
	ImageEncode *string `json:"ImageEncode,omitnil,omitempty" name:"ImageEncode"`

	// <p>tool_call 场景工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>tool_call 场景工具参数</p>
	ToolArgs *string `json:"ToolArgs,omitnil,omitempty" name:"ToolArgs"`

	// <p>多轮对话的id</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>意图检测请求内容</p>
	IntentContent *IntentContent `json:"IntentContent,omitnil,omitempty" name:"IntentContent"`

	// <p>客户端来源IP地址，用于白名单匹配等场景，支持IPv4和IPv6格式</p>
	ClientIP *string `json:"ClientIP,omitnil,omitempty" name:"ClientIP"`

	// 多轮历史用户输入，按时间旧到新排列，仅用于提示词注入检测
	// 入参限制：最多10条，超出保留最新10条；History + Content 拼接后不超过6K字符，超限从最早History开始丢弃
	History []*string `json:"History,omitnil,omitempty" name:"History"`

	// 待检测的URL列表，用于恶意URL检测
	// 入参限制：最多50个，单个URL长度不超过2048字符，超出截断
	Urls []*string `json:"Urls,omitnil,omitempty" name:"Urls"`
}

func (r *DescribeLLMContentSecCheckRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMContentSecCheckRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "Type")
	delete(f, "InstanceId")
	delete(f, "Content")
	delete(f, "ChatId")
	delete(f, "UserId")
	delete(f, "TokenUsage")
	delete(f, "ImageEncode")
	delete(f, "ToolName")
	delete(f, "ToolArgs")
	delete(f, "SessionId")
	delete(f, "IntentContent")
	delete(f, "ClientIP")
	delete(f, "History")
	delete(f, "Urls")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMContentSecCheckRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMContentSecCheckResponseParams struct {
	// <p>检测结果</p>
	Data *LLMDetectResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMContentSecCheckResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMContentSecCheckResponseParams `json:"Response"`
}

func (r *DescribeLLMContentSecCheckResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMContentSecCheckResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMHourBillDetailRequestParams struct {
	// 实例ID
	// 参数格式：形如 waf_xxxxxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，仅支持单日
	// 参数格式：YYYY-MM-DD 或 YYYYMMDD
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

type DescribeLLMHourBillDetailRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	// 参数格式：形如 waf_xxxxxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，仅支持单日
	// 参数格式：YYYY-MM-DD 或 YYYYMMDD
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

func (r *DescribeLLMHourBillDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMHourBillDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Date")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMHourBillDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMHourBillDetailResponseParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，归一化为YYYY-MM-DD格式
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 当日账单预估总额（元，扣减免费额度后的净费用）
	EstimatedTotalFee *string `json:"EstimatedTotalFee,omitnil,omitempty" name:"EstimatedTotalFee"`

	// 当日按计费项拆分的费用
	ItemFees *LLMBillItemFee `json:"ItemFees,omitnil,omitempty" name:"ItemFees"`

	// 24小时账单趋势，固定24条，无数据补0
	HourlyTrend []*LLMHourBillTrendItem `json:"HourlyTrend,omitnil,omitempty" name:"HourlyTrend"`

	// 24小时账单明细，固定24条，无数据补0
	HourlyDetail []*LLMHourBillDetailItem `json:"HourlyDetail,omitnil,omitempty" name:"HourlyDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMHourBillDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMHourBillDetailResponseParams `json:"Response"`
}

func (r *DescribeLLMHourBillDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMHourBillDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMKeywordLibraryRequestParams struct {
	// 词库类型筛选
	// 枚举值：
	// custom：自定义黑库
	// builtin：内置词库
	// all：全部词库
	// white：自定义白库
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 分页偏移量
	// 取值范围：[0, +∞)
	// 默认值：0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页返回数量
	// 取值范围：[1, 1000]
	// 默认值：10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段
	// 枚举值：
	// UpdateTime：按更新时间排序
	// CreateTime：按创建时间排序
	// Name：按名称排序
	// 默认值：UpdateTime
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方向
	// 枚举值：
	// ASC：升序
	// DESC：降序
	// 默认值：DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeLLMKeywordLibraryRequest struct {
	*tchttp.BaseRequest
	
	// 词库类型筛选
	// 枚举值：
	// custom：自定义黑库
	// builtin：内置词库
	// all：全部词库
	// white：自定义白库
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 分页偏移量
	// 取值范围：[0, +∞)
	// 默认值：0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页返回数量
	// 取值范围：[1, 1000]
	// 默认值：10
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段
	// 枚举值：
	// UpdateTime：按更新时间排序
	// CreateTime：按创建时间排序
	// Name：按名称排序
	// 默认值：UpdateTime
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方向
	// 枚举值：
	// ASC：升序
	// DESC：降序
	// 默认值：DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeLLMKeywordLibraryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMKeywordLibraryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMKeywordLibraryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMKeywordLibraryResponseParams struct {
	// 关键词库列表
	LibList []*LLMKeywordLibrary `json:"LibList,omitnil,omitempty" name:"LibList"`

	// 词库总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMKeywordLibraryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMKeywordLibraryResponseParams `json:"Response"`
}

func (r *DescribeLLMKeywordLibraryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMKeywordLibraryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMSdkAccessRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页的起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页行数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 支持根据ts排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeLLMSdkAccessRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页的起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页行数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 支持根据ts排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeLLMSdkAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMSdkAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "By")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMSdkAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMSdkAccessResponseParams struct {
	// 查询结果中规则数量
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 操作结果
	Data []*LLMSdkAccessItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMSdkAccessResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMSdkAccessResponseParams `json:"Response"`
}

func (r *DescribeLLMSdkAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMSdkAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafDLPRulesRequestParams struct {
	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>排序字段，当前仅支持 UpdateTime；为空则按规则默认顺序返回</p>
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// <p>排序方向：asc(升序)/desc(降序)，默认 desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeLLMWafDLPRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>排序字段，当前仅支持 UpdateTime；为空则按规则默认顺序返回</p>
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// <p>排序方向：asc(升序)/desc(降序)，默认 desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeLLMWafDLPRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafDLPRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "InstanceId")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMWafDLPRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafDLPRulesResponseParams struct {
	// <p>规则列表</p>
	Rules []*RuleDetail `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMWafDLPRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMWafDLPRulesResponseParams `json:"Response"`
}

func (r *DescribeLLMWafDLPRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafDLPRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafProtectRulesRequestParams struct {
	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>规则类型</p>
	RuleType *string `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeLLMWafProtectRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>规则类型</p>
	RuleType *string `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeLLMWafProtectRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafProtectRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "InstanceId")
	delete(f, "RuleType")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMWafProtectRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafProtectRulesResponseParams struct {
	// <p>类别列表</p>
	Categories []*CategoryGroup `json:"Categories,omitnil,omitempty" name:"Categories"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMWafProtectRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMWafProtectRulesResponseParams `json:"Response"`
}

func (r *DescribeLLMWafProtectRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafProtectRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafToolCallRulesRequestParams struct {
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeLLMWafToolCallRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeLLMWafToolCallRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafToolCallRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLLMWafToolCallRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLLMWafToolCallRulesResponseParams struct {
	// <p>类别列表</p>
	Categories []*CategoryGroup `json:"Categories,omitnil,omitempty" name:"Categories"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLLMWafToolCallRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLLMWafToolCallRulesResponseParams `json:"Response"`
}

func (r *DescribeLLMWafToolCallRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLLMWafToolCallRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogHistogramRequestParams struct {
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 查询语句，进行base64编码
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔: 单位ms  限制性条件：(To-From) / interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

type DescribeLogHistogramRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的日志的起始时间，Unix时间戳，单位ms
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要查询的日志的结束时间，Unix时间戳，单位ms
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 查询语句，进行base64编码
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 时间间隔: 单位ms  限制性条件：(To-From) / interval <= 200
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 检索语法规则，默认值为0。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`
}

func (r *DescribeLogHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "TopicId")
	delete(f, "Interval")
	delete(f, "SyntaxRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogHistogramResponseParams struct {
	// 统计周期： 单位ms
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 命中关键字的日志总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 周期内统计结果详情
	HistogramInfos []*HistogramInfo `json:"HistogramInfos,omitnil,omitempty" name:"HistogramInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogHistogramResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogHistogramResponseParams `json:"Response"`
}

func (r *DescribeLogHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModuleStatusRequestParams struct {
	// <p>要查询状态的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeModuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询状态的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeModuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModuleStatusResponseParams struct {
	// <p>WEB安全规则是否开启</p>
	WebSecurity *uint64 `json:"WebSecurity,omitnil,omitempty" name:"WebSecurity"`

	// <p>访问控制规则是否开启</p>
	AccessControl *int64 `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>CC防护是否开启</p>
	CcProtection *uint64 `json:"CcProtection,omitnil,omitempty" name:"CcProtection"`

	// <p>网页防篡改是否开启</p>
	AntiTamper *uint64 `json:"AntiTamper,omitnil,omitempty" name:"AntiTamper"`

	// <p>信息防泄漏是否开启</p>
	AntiLeakage *uint64 `json:"AntiLeakage,omitnil,omitempty" name:"AntiLeakage"`

	// <p>API安全是否开启</p>
	ApiProtection *uint64 `json:"ApiProtection,omitnil,omitempty" name:"ApiProtection"`

	// <p>API安全检测开关是否开启</p>
	ApiDetect *uint64 `json:"ApiDetect,omitnil,omitempty" name:"ApiDetect"`

	// <p>限流模块开关，0表示关闭，1表示开启</p>
	RateLimit *uint64 `json:"RateLimit,omitnil,omitempty" name:"RateLimit"`

	// <p>gzip 开关</p>
	GzipAnalysis *uint64 `json:"GzipAnalysis,omitnil,omitempty" name:"GzipAnalysis"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModuleStatusResponseParams `json:"Response"`
}

func (r *DescribeModuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectsRequestParams struct {
	// 支持的过滤器:	ObjectId: clb实例ID	VIP: clb实例的公网IP	InstanceId: waf实例ID	Domain: 精准域名	Status: waf防护开关状态: 0关闭，1开启	ClsStatus: waf日志开关: 0关闭，1开启   
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方式，支持asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 根据哪个字段排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 集团成员列表
	MemberAppIdList []*uint64 `json:"MemberAppIdList,omitnil,omitempty" name:"MemberAppIdList"`

	// 1代表跨账号情况，0代表单账号情况
	IsCrossAccount *int64 `json:"IsCrossAccount,omitnil,omitempty" name:"IsCrossAccount"`
}

type DescribeObjectsRequest struct {
	*tchttp.BaseRequest
	
	// 支持的过滤器:	ObjectId: clb实例ID	VIP: clb实例的公网IP	InstanceId: waf实例ID	Domain: 精准域名	Status: waf防护开关状态: 0关闭，1开启	ClsStatus: waf日志开关: 0关闭，1开启   
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 排序方式，支持asc或者desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 根据哪个字段排序
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 集团成员列表
	MemberAppIdList []*uint64 `json:"MemberAppIdList,omitnil,omitempty" name:"MemberAppIdList"`

	// 1代表跨账号情况，0代表单账号情况
	IsCrossAccount *int64 `json:"IsCrossAccount,omitnil,omitempty" name:"IsCrossAccount"`
}

func (r *DescribeObjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Order")
	delete(f, "By")
	delete(f, "MemberAppIdList")
	delete(f, "IsCrossAccount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeObjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeObjectsResponseParams struct {
	// 对象列表
	ClbObjects []*ClbObject `json:"ClbObjects,omitnil,omitempty" name:"ClbObjects"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeObjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeObjectsResponseParams `json:"Response"`
}

func (r *DescribeObjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeObjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspRuleTypesRequestParams struct {
	// 查询域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页页数，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选条件，支持 RuleId：规则ID、CveID：CVE编号、Desc：描述
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeOwaspRuleTypesRequest struct {
	*tchttp.BaseRequest
	
	// 查询域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页页数，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选条件，支持 RuleId：规则ID、CveID：CVE编号、Desc：描述
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeOwaspRuleTypesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspRuleTypesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOwaspRuleTypesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspRuleTypesResponseParams struct {
	// 规则类型数量
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则类型列表及信息
	List []*OwaspRuleType `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOwaspRuleTypesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOwaspRuleTypesResponseParams `json:"Response"`
}

func (r *DescribeOwaspRuleTypesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspRuleTypesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspRulesRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页页数，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 RuleId, ModifyTime
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式，支持asc、desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 RuleId：规则ID、TypeId：规则类型、Desc：规则描述 、CveID：CVE编号、Status：规则状态、VulLevel：威胁等级
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeOwaspRulesRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页页数，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 RuleId, ModifyTime
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式，支持asc、desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 RuleId：规则ID、TypeId：规则类型、Desc：规则描述 、CveID：CVE编号、Status：规则状态、VulLevel：威胁等级
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeOwaspRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOwaspRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspRulesResponseParams struct {
	// 规则总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则列表
	List []*OwaspRule `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOwaspRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOwaspRulesResponseParams `json:"Response"`
}

func (r *DescribeOwaspRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspWhiteRulesRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页分页，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的字段，支持CreateTime：新建时间、UpdateTime：修改时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式，支持asc、desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持RuleId：加白规则ID、 Name：规则名称、RuleType：加白的规则类型、Status：规则开关状态、ValidStatus：规则生效状态、TimerType：生效方式、ID：具体的加白id，根据RuleType来判断是规则id还是类型id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeOwaspWhiteRulesRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页分页，默认为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序的字段，支持CreateTime：新建时间、UpdateTime：修改时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式，支持asc、desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持RuleId：加白规则ID、 Name：规则名称、RuleType：加白的规则类型、Status：规则开关状态、ValidStatus：规则生效状态、TimerType：生效方式、ID：具体的加白id，根据RuleType来判断是规则id还是类型id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeOwaspWhiteRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspWhiteRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOwaspWhiteRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOwaspWhiteRulesResponseParams struct {
	// 规则总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则白名单列表
	List []*OwaspWhiteRule `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOwaspWhiteRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOwaspWhiteRulesResponseParams `json:"Response"`
}

func (r *DescribeOwaspWhiteRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOwaspWhiteRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePeakPointsRequestParams struct {
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询终止时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 查询的域名，如果查询所有域名数据，该参数不填写
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 十二个值可选：
	// access-峰值qps趋势图
	// botAccess- bot峰值qps趋势图
	// down-下行峰值带宽趋势图
	// up-上行峰值带宽趋势图
	// attack-Web攻击总数趋势图
	// cc-CC攻击总数趋势图
	// bw-黑IP攻击总数趋势图
	// tamper-防篡改攻击总数趋势图
	// leak-防泄露攻击总数趋势图
	// acl-访问控制攻击总数趋势图
	// http_status-状态码各次数趋势图
	// wx_access-微信小程序峰值qps趋势图
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

type DescribePeakPointsRequest struct {
	*tchttp.BaseRequest
	
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询终止时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 查询的域名，如果查询所有域名数据，该参数不填写
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 十二个值可选：
	// access-峰值qps趋势图
	// botAccess- bot峰值qps趋势图
	// down-下行峰值带宽趋势图
	// up-上行峰值带宽趋势图
	// attack-Web攻击总数趋势图
	// cc-CC攻击总数趋势图
	// bw-黑IP攻击总数趋势图
	// tamper-防篡改攻击总数趋势图
	// leak-防泄露攻击总数趋势图
	// acl-访问控制攻击总数趋势图
	// http_status-状态码各次数趋势图
	// wx_access-微信小程序峰值qps趋势图
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

func (r *DescribePeakPointsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePeakPointsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "InstanceID")
	delete(f, "MetricName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePeakPointsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePeakPointsResponseParams struct {
	// 数据点
	Points []*PeakPointsItem `json:"Points,omitnil,omitempty" name:"Points"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePeakPointsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePeakPointsResponseParams `json:"Response"`
}

func (r *DescribePeakPointsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePeakPointsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePeakValueRequestParams struct {
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 需要查询的域名，当前用户所有域名可以不传
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 五个值可选：
	// access-峰值qps
	// down-下行峰值带宽
	// up-上行峰值带宽
	// attack-Web攻击总数
	// cc-CC攻击总数趋势图
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

type DescribePeakValueRequest struct {
	*tchttp.BaseRequest
	
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// 需要查询的域名，当前用户所有域名可以不传
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 五个值可选：
	// access-峰值qps
	// down-下行峰值带宽
	// up-上行峰值带宽
	// attack-Web攻击总数
	// cc-CC攻击总数趋势图
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`
}

func (r *DescribePeakValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePeakValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "InstanceID")
	delete(f, "MetricName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePeakValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePeakValueResponseParams struct {
	// QPS峰值
	Access *uint64 `json:"Access,omitnil,omitempty" name:"Access"`

	// 上行带宽峰值，单位B
	Up *uint64 `json:"Up,omitnil,omitempty" name:"Up"`

	// 下行带宽峰值，单位B
	Down *uint64 `json:"Down,omitnil,omitempty" name:"Down"`

	// Web攻击总数
	Attack *uint64 `json:"Attack,omitnil,omitempty" name:"Attack"`

	// CC攻击总数
	Cc *uint64 `json:"Cc,omitnil,omitempty" name:"Cc"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePeakValueResponse struct {
	*tchttp.BaseResponse
	Response *DescribePeakValueResponseParams `json:"Response"`
}

func (r *DescribePeakValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePeakValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type DescribePolicyStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *DescribePolicyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePolicyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyStatusResponseParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 防护状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePolicyStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribePolicyStatusResponseParams `json:"Response"`
}

func (r *DescribePolicyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePortsRequestParams struct {
	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type DescribePortsRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *DescribePortsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePortsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceID")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePortsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePortsResponseParams struct {
	// http端口列表
	HttpPorts []*string `json:"HttpPorts,omitnil,omitempty" name:"HttpPorts"`

	// https端口列表
	HttpsPorts []*string `json:"HttpsPorts,omitnil,omitempty" name:"HttpsPorts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePortsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePortsResponseParams `json:"Response"`
}

func (r *DescribePortsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePortsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePostCKafkaFlowsRequestParams struct {
	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

type DescribePostCKafkaFlowsRequest struct {
	*tchttp.BaseRequest
	
	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

func (r *DescribePostCKafkaFlowsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePostCKafkaFlowsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePostCKafkaFlowsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePostCKafkaFlowsResponseParams struct {
	// 客户的投递流列表
	PostCKafkaFlows []*PostCKafkaFlowInfo `json:"PostCKafkaFlows,omitnil,omitempty" name:"PostCKafkaFlows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePostCKafkaFlowsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePostCKafkaFlowsResponseParams `json:"Response"`
}

func (r *DescribePostCKafkaFlowsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePostCKafkaFlowsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePostCLSFlowsRequestParams struct {
	// <p>1-访问日志，2-攻击日志，默认为访问日志。</p>
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

type DescribePostCLSFlowsRequest struct {
	*tchttp.BaseRequest
	
	// <p>1-访问日志，2-攻击日志，默认为访问日志。</p>
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

func (r *DescribePostCLSFlowsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePostCLSFlowsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePostCLSFlowsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePostCLSFlowsResponseParams struct {
	// <p>客户的投递流列表</p>
	PostCLSFlows []*PostCLSFlowInfo `json:"PostCLSFlows,omitnil,omitempty" name:"PostCLSFlows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePostCLSFlowsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePostCLSFlowsResponseParams `json:"Response"`
}

func (r *DescribePostCLSFlowsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePostCLSFlowsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectGroupRequestParams struct {
	// 查询防护对象的查询条件，如果为空则获取所有的防护对象组，支持按照 Name：对象组名称、Domain：绑定的域名、InstanceID：实例ID、ID：对象组ID、InstanceName：实例名称
	Filter []*FiltersItemNew `json:"Filter,omitnil,omitempty" name:"Filter"`

	// 偏移量，默认为0
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// 页尺寸，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持按照 "update_time"-更新时间、"create_time"-创建时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型desc-降序、asc-升序
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type DescribeProtectGroupRequest struct {
	*tchttp.BaseRequest
	
	// 查询防护对象的查询条件，如果为空则获取所有的防护对象组，支持按照 Name：对象组名称、Domain：绑定的域名、InstanceID：实例ID、ID：对象组ID、InstanceName：实例名称
	Filter []*FiltersItemNew `json:"Filter,omitnil,omitempty" name:"Filter"`

	// 偏移量，默认为0
	OffSet *uint64 `json:"OffSet,omitnil,omitempty" name:"OffSet"`

	// 页尺寸，默认为10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持按照 "update_time"-更新时间、"create_time"-创建时间
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序类型desc-降序、asc-升序
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

func (r *DescribeProtectGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filter")
	delete(f, "OffSet")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectGroupResponseParams struct {
	// 防护对象组的详情
	Data []*ProtectGroupInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 对象组的总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectGroupResponseParams `json:"Response"`
}

func (r *DescribeProtectGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionModesRequestParams struct {
	// sparta-waf或clb
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeProtectionModesRequest struct {
	*tchttp.BaseRequest
	
	// sparta-waf或clb
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeProtectionModesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionModesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Edition")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectionModesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionModesResponseParams struct {
	// 规则大类ID及防护模式
	Modes []*TigaMainClassMode `json:"Modes,omitnil,omitempty" name:"Modes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectionModesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectionModesResponseParams `json:"Response"`
}

func (r *DescribeProtectionModesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionModesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQClawContentSecCheckRequestParams struct {
	// <p>服务id,使用哪一套防护策略，就需要传哪一套服务id，模型会检测该服务id下的所有规则</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>要审核的内容</p>
	Content *ApiGuardContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>标识用户的id，限速使用，不填，则限速会不生效</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话id</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>toolcall工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>toolcall工具执行的参数</p>
	ToolArgs *string `json:"ToolArgs,omitnil,omitempty" name:"ToolArgs"`
}

type DescribeQClawContentSecCheckRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务id,使用哪一套防护策略，就需要传哪一套服务id，模型会检测该服务id下的所有规则</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>要审核的内容</p>
	Content *ApiGuardContent `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>标识用户的id，限速使用，不填，则限速会不生效</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>会话id</p>
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>toolcall工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>toolcall工具执行的参数</p>
	ToolArgs *string `json:"ToolArgs,omitnil,omitempty" name:"ToolArgs"`
}

func (r *DescribeQClawContentSecCheckRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQClawContentSecCheckRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "Content")
	delete(f, "UserId")
	delete(f, "SessionId")
	delete(f, "ToolName")
	delete(f, "ToolArgs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeQClawContentSecCheckRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeQClawContentSecCheckResponseParams struct {
	// <p>检测结果</p>
	Data *LLMRisks `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeQClawContentSecCheckResponse struct {
	*tchttp.BaseResponse
	Response *DescribeQClawContentSecCheckResponseParams `json:"Response"`
}

func (r *DescribeQClawContentSecCheckResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeQClawContentSecCheckResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRateLimitsV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 限流规则ID
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流接口名
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 限流对象，可选API、Domain
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 规则开关，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序方式，可选desc、asc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段，可选Priority、Timestamp、ID
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 分页的起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页行数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRateLimitsV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 限流规则ID
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流接口名
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 限流对象，可选API、Domain
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 规则开关，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序方式，可选desc、asc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段，可选Priority、Timestamp、ID
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 分页的起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页行数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRateLimitsV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRateLimitsV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "Method")
	delete(f, "LimitObject")
	delete(f, "Status")
	delete(f, "Order")
	delete(f, "By")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRateLimitsV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRateLimitsV2ResponseParams struct {
	// 查询结果中规则数量
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 操作结果
	BaseInfo *RateLimitCommonRsp `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// 规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	RateLimits []*LimitRuleV2 `json:"RateLimits,omitnil,omitempty" name:"RateLimits"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRateLimitsV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeRateLimitsV2ResponseParams `json:"Response"`
}

func (r *DescribeRateLimitsV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRateLimitsV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRuleLimitRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeRuleLimitRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeRuleLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRuleLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRuleLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRuleLimitResponseParams struct {
	// waf模块的规格
	Res *WafRuleLimit `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRuleLimitResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRuleLimitResponseParams `json:"Response"`
}

func (r *DescribeRuleLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRuleLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScanIpRequestParams struct {
	// 要查询的ip地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`
}

type DescribeScanIpRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的ip地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`
}

func (r *DescribeScanIpRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScanIpRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ip")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeScanIpRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeScanIpResponseParams struct {
	// ip列表,当入参Ip为all时，返回所有已知ip列表
	IpList []*ScanIpInfo `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 所属业务
	Bussiness *string `json:"Bussiness,omitnil,omitempty" name:"Bussiness"`

	// 业务特征
	Characteristic *string `json:"Characteristic,omitnil,omitempty" name:"Characteristic"`

	// 扫描说明
	Descibe *string `json:"Descibe,omitnil,omitempty" name:"Descibe"`

	// 官方公告
	Referer *string `json:"Referer,omitnil,omitempty" name:"Referer"`

	// 扫描示例
	Demo *string `json:"Demo,omitnil,omitempty" name:"Demo"`

	// 扫描对象
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 扫描目的
	Purpose *string `json:"Purpose,omitnil,omitempty" name:"Purpose"`

	// 产品文案
	Announcement *string `json:"Announcement,omitnil,omitempty" name:"Announcement"`

	// 更新时间
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// ipowner
	IpOwner *string `json:"IpOwner,omitnil,omitempty" name:"IpOwner"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeScanIpResponse struct {
	*tchttp.BaseResponse
	Response *DescribeScanIpResponseParams `json:"Response"`
}

func (r *DescribeScanIpResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeScanIpResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type DescribeSessionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// clb-waf或者sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *DescribeSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSessionResponseParams struct {
	// 返回结果
	Data *SessionData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSessionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSessionResponseParams `json:"Response"`
}

func (r *DescribeSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSkillSecScanResultRequestParams struct {
	// <p>服务ID，可通过查询大模型SDK接入列表接口（DescribeLLMSdkAccess）获取或在控制台查看</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>上传接口 UploadSkillSecScan 返回的检测任务唯一标识</p>
	ContentHash *string `json:"ContentHash,omitnil,omitempty" name:"ContentHash"`

	// <p>返回语言。支持 zh / en，默认 zh</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type DescribeSkillSecScanResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务ID，可通过查询大模型SDK接入列表接口（DescribeLLMSdkAccess）获取或在控制台查看</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>上传接口 UploadSkillSecScan 返回的检测任务唯一标识</p>
	ContentHash *string `json:"ContentHash,omitnil,omitempty" name:"ContentHash"`

	// <p>返回语言。支持 zh / en，默认 zh</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

func (r *DescribeSkillSecScanResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSkillSecScanResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "ContentHash")
	delete(f, "Lang")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSkillSecScanResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSkillSecScanResultResponseParams struct {
	// <p>总体检测结论。</p><p>枚举值：</p><ul><li>0：未知</li><li>1：命中违规</li><li>2：无违规</li></ul>
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>废弃，请使用AppSecResult字段</p>
	Data *SkillScanQueryData `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>应用安全检测结果</p>
	AppSecResult *SkillAppSecResult `json:"AppSecResult,omitnil,omitempty" name:"AppSecResult"`

	// <p>内容安全检测结果</p>
	ContentSecResult *SkillContentSecResult `json:"ContentSecResult,omitnil,omitempty" name:"ContentSecResult"`

	// <p>链接推广检测结果</p>
	LinkSecResult []*SkillLinkSecResult `json:"LinkSecResult,omitnil,omitempty" name:"LinkSecResult"`

	// <p>病毒识别检测结果</p>
	VirusDetectionResult []*SkillVirusDetectionResult `json:"VirusDetectionResult,omitnil,omitempty" name:"VirusDetectionResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSkillSecScanResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSkillSecScanResultResponseParams `json:"Response"`
}

func (r *DescribeSkillSecScanResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSkillSecScanResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpartaProtectionInfoRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 版本
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 实例
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeSpartaProtectionInfoRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 版本
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 实例
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeSpartaProtectionInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpartaProtectionInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSpartaProtectionInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpartaProtectionInfoResponseParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// cname取值
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 源IP地址列表
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// 证书类型
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// 证书
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// 私有密钥
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// ssl的id
	Sslid *string `json:"Sslid,omitnil,omitempty" name:"Sslid"`

	// 是否是cdn
	IsCdn *string `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// 灰度区域列表
	GrayAreas []*string `json:"GrayAreas,omitnil,omitempty" name:"GrayAreas"`

	// 引擎
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// HTTPS重写
	HttpsRewrite *string `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// upstreamType取值
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// upstreamDomain取值
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// upstreamScheme取值
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// 是否是HTTP2
	IsHttp2 *string `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// 是否含有websocket
	IsWebsocket *string `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// loadBalance信息
	LoadBalance *string `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// httpsUpstreamPort取值
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// port信息
	Ports []*PortItem `json:"Ports,omitnil,omitempty" name:"Ports"`

	// 是否灰度
	IsGray *string `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// 模式
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 防御等级,100,200,300
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 与源站是否保持长连接
	IsKeepAlive *string `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// 0：BGP 1：Anycast
	Anycast *string `json:"Anycast,omitnil,omitempty" name:"Anycast"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSpartaProtectionInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSpartaProtectionInfoResponseParams `json:"Response"`
}

func (r *DescribeSpartaProtectionInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpartaProtectionInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTlsVersionRequestParams struct {

}

type DescribeTlsVersionRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeTlsVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTlsVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTlsVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTlsVersionResponseParams struct {
	// TLS信息
	TLS []*TLSVersion `json:"TLS,omitnil,omitempty" name:"TLS"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTlsVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTlsVersionResponseParams `json:"Response"`
}

func (r *DescribeTlsVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTlsVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopAttackDomainRequestParams struct {
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// TOP N,可从0-10选择，默认是10
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DescribeTopAttackDomainRequest struct {
	*tchttp.BaseRequest
	
	// 查询起始时间
	FromTime *string `json:"FromTime,omitnil,omitempty" name:"FromTime"`

	// 查询结束时间
	ToTime *string `json:"ToTime,omitnil,omitempty" name:"ToTime"`

	// TOP N,可从0-10选择，默认是10
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 只有两个值有效，sparta-waf，clb-waf，不传则不过滤
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// WAF实例ID，不传则不过滤
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *DescribeTopAttackDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopAttackDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FromTime")
	delete(f, "ToTime")
	delete(f, "Count")
	delete(f, "Edition")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopAttackDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopAttackDomainResponseParams struct {
	// CC攻击域名列表
	CC []*KVInt `json:"CC,omitnil,omitempty" name:"CC"`

	// Web攻击域名列表
	Web []*KVInt `json:"Web,omitnil,omitempty" name:"Web"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopAttackDomainResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopAttackDomainResponseParams `json:"Response"`
}

func (r *DescribeTopAttackDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopAttackDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicsRequestParams struct {
	// <ul><li>topicName 按照【日志主题名称】进行过滤，默认为模糊匹配，Filter.Values 当要查询访问日志时为access，查询攻击日志时为attack</li></ul>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。
	Filters []*FilterCls `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>控制Filters相关字段是否为精确匹配。</p><ul><li>0: 默认值，topicName 和 logsetName 模糊匹配</li><li>1: topicName   精确匹配</li><li>2: logsetName精确匹配</li><li>3: topicName 和logsetName 都精确匹配</li></ul>
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

type DescribeTopicsRequest struct {
	*tchttp.BaseRequest
	
	// <ul><li>topicName 按照【日志主题名称】进行过滤，默认为模糊匹配，Filter.Values 当要查询访问日志时为access，查询攻击日志时为attack</li></ul>注意：每次请求的 Filters 的上限为10，Filter.Values 的上限为100。
	Filters []*FilterCls `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页的偏移量，默认值为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页单页限制数目，默认值为20，最大值100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>控制Filters相关字段是否为精确匹配。</p><ul><li>0: 默认值，topicName 和 logsetName 模糊匹配</li><li>1: topicName   精确匹配</li><li>2: logsetName精确匹配</li><li>3: topicName 和logsetName 都精确匹配</li></ul>
	PreciseSearch *uint64 `json:"PreciseSearch,omitnil,omitempty" name:"PreciseSearch"`

	// <p>主题类型</p><ul><li>0:日志主题，默认值</li><li>1:指标主题</li></ul>
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`
}

func (r *DescribeTopicsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PreciseSearch")
	delete(f, "BizType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopicsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopicsResponseParams struct {
	// <p>日志主题列表</p>
	Topics []*TopicInfo `json:"Topics,omitnil,omitempty" name:"Topics"`

	// <p>总数目</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopicsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopicsResponseParams `json:"Response"`
}

func (r *DescribeTopicsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopicsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserCdcClbWafRegionsRequestParams struct {

}

type DescribeUserCdcClbWafRegionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeUserCdcClbWafRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserCdcClbWafRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserCdcClbWafRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserCdcClbWafRegionsResponseParams struct {
	// CdcRegion的类型描述
	Data []*CdcRegion `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserCdcClbWafRegionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserCdcClbWafRegionsResponseParams `json:"Response"`
}

func (r *DescribeUserCdcClbWafRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserCdcClbWafRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserClbWafRegionsRequestParams struct {
	// 流量来源，不填默认clb。clb：负载均衡器，tsegw：云原生API网关，scf：云函数，apisix：腾讯云上其他网关
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`
}

type DescribeUserClbWafRegionsRequest struct {
	*tchttp.BaseRequest
	
	// 流量来源，不填默认clb。clb：负载均衡器，tsegw：云原生API网关，scf：云函数，apisix：腾讯云上其他网关
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`
}

func (r *DescribeUserClbWafRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserClbWafRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AlbType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserClbWafRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserClbWafRegionsResponseParams struct {
	// 地域（标准的ap-格式）列表
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 包含详细属性的地域信息
	RichDatas []*ClbWafRegionItem `json:"RichDatas,omitnil,omitempty" name:"RichDatas"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserClbWafRegionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserClbWafRegionsResponseParams `json:"Response"`
}

func (r *DescribeUserClbWafRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserClbWafRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDomainInfoRequestParams struct {

}

type DescribeUserDomainInfoRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeUserDomainInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDomainInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserDomainInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDomainInfoResponseParams struct {
	// saas和clb域名信息
	UsersInfo []*UserDomainInfo `json:"UsersInfo,omitnil,omitempty" name:"UsersInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserDomainInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserDomainInfoResponseParams `json:"Response"`
}

func (r *DescribeUserDomainInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDomainInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserLevelRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeUserLevelRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeUserLevelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserLevelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserLevelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserLevelResponseParams struct {
	// 300:正常 400:严格
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserLevelResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserLevelResponseParams `json:"Response"`
}

func (r *DescribeUserLevelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserLevelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureClassRequestParams struct {
	// 查询域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeUserSignatureClassRequest struct {
	*tchttp.BaseRequest
	
	// 查询域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeUserSignatureClassRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureClassRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserSignatureClassRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureClassResponseParams struct {
	// 规则类型数量
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则类型列表及信息
	RuleTypeList []*RuleType `json:"RuleTypeList,omitnil,omitempty" name:"RuleTypeList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserSignatureClassResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserSignatureClassResponseParams `json:"Response"`
}

func (r *DescribeUserSignatureClassResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureClassResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureRuleRequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 MainClassName，SubClassID ,CveID, Status, ID;  ID为规则id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeUserSignatureRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 MainClassName，SubClassID ,CveID, Status, ID;  ID为规则id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeUserSignatureRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserSignatureRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureRuleResponseParams struct {
	// 规则总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则列表
	Rules []*UserSignatureRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserSignatureRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserSignatureRuleResponseParams `json:"Response"`
}

func (r *DescribeUserSignatureRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureRuleV2RequestParams struct {
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 MainClassName，SubClassID ,CveID, Status, ID;  ID为规则id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeUserSignatureRuleV2Request struct {
	*tchttp.BaseRequest
	
	// 需要查询的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 分页
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持 signature_id, modify_time
	By *string `json:"By,omitnil,omitempty" name:"By"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 筛选条件，支持 MainClassName，SubClassID ,CveID, Status, ID;  ID为规则id
	Filters []*FiltersItemNew `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeUserSignatureRuleV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureRuleV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "By")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserSignatureRuleV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSignatureRuleV2ResponseParams struct {
	// 规则总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 规则列表
	Rules []*UserSignatureRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserSignatureRuleV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeUserSignatureRuleV2ResponseParams `json:"Response"`
}

func (r *DescribeUserSignatureRuleV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSignatureRuleV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVipInfoRequestParams struct {
	// waf实例id列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type DescribeVipInfoRequest struct {
	*tchttp.BaseRequest
	
	// waf实例id列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *DescribeVipInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVipInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVipInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVipInfoResponseParams struct {
	// VIP信息
	VipInfo []*VipInfo `json:"VipInfo,omitnil,omitempty" name:"VipInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVipInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVipInfoResponseParams `json:"Response"`
}

func (r *DescribeVipInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVipInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafAutoDenyRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeWafAutoDenyRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeWafAutoDenyRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafAutoDenyRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWafAutoDenyRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafAutoDenyRulesResponseParams struct {
	// 攻击次数阈值
	AttackThreshold *int64 `json:"AttackThreshold,omitnil,omitempty" name:"AttackThreshold"`

	// 攻击时间阈值
	TimeThreshold *int64 `json:"TimeThreshold,omitnil,omitempty" name:"TimeThreshold"`

	// 自动封禁时间
	DenyTimeThreshold *int64 `json:"DenyTimeThreshold,omitnil,omitempty" name:"DenyTimeThreshold"`

	// 自动封禁状态
	DefenseStatus *int64 `json:"DefenseStatus,omitnil,omitempty" name:"DefenseStatus"`

	// 数据来源Source字段 custom-自定义(默认)、batch-domain-批量域名
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 重保护网域名状态
	HWState *int64 `json:"HWState,omitnil,omitempty" name:"HWState"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWafAutoDenyRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWafAutoDenyRulesResponseParams `json:"Response"`
}

func (r *DescribeWafAutoDenyRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafAutoDenyRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafAutoDenyStatusRequestParams struct {

}

type DescribeWafAutoDenyStatusRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeWafAutoDenyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafAutoDenyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWafAutoDenyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafAutoDenyStatusResponseParams struct {
	// WAF 自动封禁详情
	WafAutoDenyDetails *AutoDenyDetail `json:"WafAutoDenyDetails,omitnil,omitempty" name:"WafAutoDenyDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWafAutoDenyStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWafAutoDenyStatusResponseParams `json:"Response"`
}

func (r *DescribeWafAutoDenyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafAutoDenyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafThreatenIntelligenceRequestParams struct {

}

type DescribeWafThreatenIntelligenceRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeWafThreatenIntelligenceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafThreatenIntelligenceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWafThreatenIntelligenceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafThreatenIntelligenceResponseParams struct {
	// WAF 威胁情报封禁信息
	WafThreatenIntelligenceDetails *WafThreatenIntelligenceDetails `json:"WafThreatenIntelligenceDetails,omitnil,omitempty" name:"WafThreatenIntelligenceDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWafThreatenIntelligenceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWafThreatenIntelligenceResponseParams `json:"Response"`
}

func (r *DescribeWafThreatenIntelligenceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafThreatenIntelligenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWebshellStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type DescribeWebshellStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *DescribeWebshellStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWebshellStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWebshellStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWebshellStatusResponseParams struct {
	// webshell域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 开关状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWebshellStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWebshellStatusResponseParams `json:"Response"`
}

func (r *DescribeWebshellStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWebshellStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyPostCKafkaFlowRequestParams struct {
	// <p>投递流的流ID，可以通过DescribePostCKafkaFlows接口获取</p>
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// <p>1-访问日志，2-攻击日志，默认为访问日志。</p>
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

type DestroyPostCKafkaFlowRequest struct {
	*tchttp.BaseRequest
	
	// <p>投递流的流ID，可以通过DescribePostCKafkaFlows接口获取</p>
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// <p>1-访问日志，2-攻击日志，默认为访问日志。</p>
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

func (r *DestroyPostCKafkaFlowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyPostCKafkaFlowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FlowId")
	delete(f, "LogType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DestroyPostCKafkaFlowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyPostCKafkaFlowResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DestroyPostCKafkaFlowResponse struct {
	*tchttp.BaseResponse
	Response *DestroyPostCKafkaFlowResponseParams `json:"Response"`
}

func (r *DestroyPostCKafkaFlowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyPostCKafkaFlowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyPostCLSFlowRequestParams struct {
	// 投递流的流ID
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

type DestroyPostCLSFlowRequest struct {
	*tchttp.BaseRequest
	
	// 投递流的流ID
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 1-访问日志，2-攻击日志，默认为访问日志。
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`
}

func (r *DestroyPostCLSFlowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyPostCLSFlowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FlowId")
	delete(f, "LogType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DestroyPostCLSFlowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyPostCLSFlowResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DestroyPostCLSFlowResponse struct {
	*tchttp.BaseResponse
	Response *DestroyPostCLSFlowResponseParams `json:"Response"`
}

func (r *DestroyPostCLSFlowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyPostCLSFlowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DomainInfo struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名ID</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>cname地址</p>
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// <p>域名所属实例类型。<br>sparta-waf：SaaS型WAF实例<br>clb-waf：负载均衡型WAF实例<br>cdc-clb-waf：CDC环境下负载均衡型WAF实例</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>地域。<br>&quot;多伦多&quot;: &quot;ca&quot;<br>&quot;广州&quot;: &quot;gz&quot;<br>&quot;成都&quot;: &quot;cd&quot;<br>&quot;福州&quot;: &quot;fzec&quot;<br>&quot;深圳&quot;: &quot;szx&quot;<br>&quot;印度&quot;: &quot;in&quot;<br>&quot;济南&quot;: &quot;jnec&quot;<br>&quot;重庆&quot;: &quot;cq&quot;<br>&quot;天津&quot;: &quot;tsn&quot;<br>&quot;欧洲东北&quot;: &quot;ru&quot;<br>&quot;南京&quot;: &quot;nj&quot;<br>&quot;美国硅谷&quot;: &quot;usw&quot;<br>&quot;泰国&quot;: &quot;th&quot;<br>&quot;广州Open&quot;: &quot;gzopen&quot;<br>&quot;深圳金融&quot;: &quot;szjr&quot;<br>&quot;法兰克福&quot;: &quot;de&quot;<br>&quot;日本&quot;: &quot;jp&quot;<br>&quot;弗吉尼亚&quot;: &quot;use&quot;<br>&quot;北京&quot;: &quot;bj&quot;<br>&quot;中国香港&quot;: &quot;hk&quot;<br>&quot;杭州&quot;: &quot;hzec&quot;<br>&quot;北京金融&quot;: &quot;bjjr&quot;<br>&quot;上海金融&quot;: &quot;shjr&quot;<br>&quot;台北&quot;: &quot;tpe&quot;<br>&quot;首尔&quot;: &quot;kr&quot;<br>&quot;上海&quot;: &quot;sh&quot;<br>&quot;新加坡&quot;: &quot;sg&quot;<br>&quot;清远&quot;: &quot;qy&quot;<br>与 ApRegion 表达同一含义、格式不同：本字段为地域缩写，ApRegion 为腾讯云标准 ap-xxx 格式</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>访问日志开关状态。<br>0：关闭<br>1：开启</p>
	ClsStatus *uint64 `json:"ClsStatus,omitnil,omitempty" name:"ClsStatus"`

	// <p>负载均衡型WAF使用模式。<br>0：镜像模式<br>1：清洗模式</p>
	FlowMode *uint64 `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`

	// <p>waf开关状态。<br>0：关闭<br>1：开启</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则引擎防护模式。<br>0：观察模式<br>1：拦截模式</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>规则引擎和AI引擎防护模式联合状态。<br>1:初始状态,规则引擎拦截&amp;&amp;AI引擎未操作开关状态<br>10：规则引擎观察&amp;&amp;AI引擎关闭模式<br>11：规则引擎观察&amp;&amp;AI引擎观察模式<br>12：规则引擎观察&amp;&amp;AI引擎拦截模式<br>20：规则引擎拦截&amp;&amp;AI引擎关闭模式<br>21：规则引擎拦截&amp;&amp;AI引擎观察模式<br>22：规则引擎拦截&amp;&amp;AI引擎拦截模式</p>
	Engine *uint64 `json:"Engine,omitnil,omitempty" name:"Engine"`

	// <p>沙箱集群回源出口IP列表</p>
	CCList []*string `json:"CCList,omitnil,omitempty" name:"CCList"`

	// <p>生产集群回源出口IP列表</p>
	RsList []*string `json:"RsList,omitnil,omitempty" name:"RsList"`

	// <p>服务端口配置</p>
	Ports []*PortInfo `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>负载均衡器相关配置</p>
	LoadBalancerSet []*LoadBalancerPackageNew `json:"LoadBalancerSet,omitnil,omitempty" name:"LoadBalancerSet"`

	// <p>用户id</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>SAAS型WAF域名状态：<br>-2：配置下发失败<br>-1：配置下发中<br>0：DNS解析中<br>1：无DNS解析记录，请接入WAF<br>10：DNS解析未知，域名启用了代理<br>11：DNS解析异常，使用A记录接入WAF IP<br>200：检测源站不可达<br>220：源站不支持长连接<br>311：证书过期<br>312：证书即将过期<br>310：证书异常<br>316：备案异常<br>5：WAF回源已变更<br>负载均衡型WAF域名LB监听器状态：<br>0：操作成功<br>4：正在绑定LB<br>6：正在解绑LB<br>7：解绑LB失败<br>8：绑定LB失败<br>10：内部错误</p>
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// 域名所在地域，腾讯云标准地域格式
	// 参数格式：形如 ap-guangzhou
	// 与 Region 表达同一含义、格式不同：Region 为地域缩写，本字段为标准地域名数组。负载均衡型多地域接入时数组可含多个元素
	// 出参在可识别时填充，无法识别的地域不返回对应元素
	// 枚举值：
	// ap-guangzhou：广州
	// ap-shanghai：上海
	// ap-beijing：北京
	// ap-chengdu：成都
	// ap-chongqing：重庆
	// ap-hongkong：中国香港
	// ap-nanjing：南京
	// ap-tianjin：天津
	// ap-shenzhen：深圳
	// ap-qingyuan：清远
	// ap-guangzhou-open：广州Open
	// ap-shenzhen-fsi：深圳金融
	// ap-beijing-fsi：北京金融
	// ap-shanghai-fsi：上海金融
	// ap-hangzhou-ec：杭州
	// ap-fuzhou-ec：福州
	// ap-jinan-ec：济南
	// ap-wuhan-ec：武汉
	// ap-changsha-ec：长沙
	// ap-hefei-ec：合肥
	// ap-shenyang-ec：沈阳
	// ap-xian-ec：西安
	// ap-xibei-ec：西北
	// ap-shijiazhuang-ec：石家庄
	// ap-zhengzhou-ec：郑州
	// ap-qingyuan-xinan：清远信安
	// ap-shanghai-adc：上海ADC
	// ap-shanghai-wxp-ops：上海无线城市运营
	// ap-singapore：新加坡
	// ap-seoul：首尔
	// ap-tokyo：东京
	// ap-osaka：大阪
	// ap-mumbai：孟买
	// ap-bangkok：曼谷
	// ap-jakarta：雅加达
	// ap-taipei：台北
	// ap-johorbahru：柔佛巴鲁
	// eu-frankfurt：法兰克福
	// eu-moscow：莫斯科
	// na-ashburn：弗吉尼亚
	// na-siliconvalley：硅谷
	// na-toronto：多伦多
	// sa-saopaulo：圣保罗
	// me-saudi-arabia：沙特阿拉伯
	ApRegion []*string `json:"ApRegion,omitnil,omitempty" name:"ApRegion"`

	// DNSSEC CNAME 地址。客户开启 DNSSEC CNAME 校验后，将业务域名 CNAME 到该地址即可接入。开关关闭、非 SaaS CNAME 接入或无法映射时为空字符串。
	// 默认值：""
	DnssecCname *string `json:"DnssecCname,omitnil,omitempty" name:"DnssecCname"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>编辑时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Ipv6开关状态。<br>0：关闭<br>1：开启</p>
	Ipv6Status *int64 `json:"Ipv6Status,omitnil,omitempty" name:"Ipv6Status"`

	// <p>BOT开关状态。<br>0：关闭<br>1：关闭<br>2：开启<br>3：开启</p>
	BotStatus *int64 `json:"BotStatus,omitnil,omitempty" name:"BotStatus"`

	// <p>实例版本信息。<br>101：小微敏捷版<br>102：小微超轻版<br>2：高级版<br>3：企业版<br>4：旗舰版<br>6：独享版</p>
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// <p>投递CLS状态。<br>0：关闭<br>1：开启</p>
	PostCLSStatus *int64 `json:"PostCLSStatus,omitnil,omitempty" name:"PostCLSStatus"`

	// <p>投递CKafka状态。<br>0：关闭<br>1：开启</p>
	PostCKafkaStatus *int64 `json:"PostCKafkaStatus,omitnil,omitempty" name:"PostCKafkaStatus"`

	// <p>cdc实例域名接入的集群信息,非cdc实例忽略。</p>
	CdcClusters *string `json:"CdcClusters,omitnil,omitempty" name:"CdcClusters"`

	// <p>api安全开关状态。<br>0：关闭<br>1：开启</p>
	ApiStatus *int64 `json:"ApiStatus,omitnil,omitempty" name:"ApiStatus"`

	// <p>应用型负载均衡类型，默认clb。<br>clb：七层负载均衡器类型<br>apisix：apisix网关型</p>
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`

	// <p>安全组状态。<br>0：不展示<br>1：非腾讯云源站<br>2：安全组绑定失败<br>3：安全组发生变更</p>
	SgState *int64 `json:"SgState,omitnil,omitempty" name:"SgState"`

	// <p>安全组状态的详细解释</p>
	SgDetail *string `json:"SgDetail,omitnil,omitempty" name:"SgDetail"`

	// <p>域名云环境。hybrid：混合云域名<br>public：公有云域名</p>
	CloudType *string `json:"CloudType,omitnil,omitempty" name:"CloudType"`

	// <p>域名备注信息</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// <p>SAASWAF源站IP列表</p>
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// <p>SAASWAF源站域名列表</p>
	UpstreamDomainList []*string `json:"UpstreamDomainList,omitnil,omitempty" name:"UpstreamDomainList"`

	// <p>安全组ID</p>
	SgID *string `json:"SgID,omitnil,omitempty" name:"SgID"`

	// <p>clbwaf接入状态，0代表“尚无流量接入”，1代表“流量接入”，2代表“CLB监听器已注销”，3代表“配置生效中”，4代表“配置下发失败中”</p>
	AccessStatus *int64 `json:"AccessStatus,omitnil,omitempty" name:"AccessStatus"`

	// <p>域名标签</p>
	Labels []*string `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>saaswaf独享ip状态，0是关闭，1是开启，2是开启中</p>
	PrivateVipStatus *int64 `json:"PrivateVipStatus,omitnil,omitempty" name:"PrivateVipStatus"`

	// <p>代表是否是四层clbwaf域名</p>
	IsREIP *int64 `json:"IsREIP,omitnil,omitempty" name:"IsREIP"`

	// <p>四层关联的对象ID</p>
	REIPObjectId *string `json:"REIPObjectId,omitnil,omitempty" name:"REIPObjectId"`

	// <p>标签结构体</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// <p>大模型开关</p><p>枚举值：</p><ul><li>0： 大模型开关关闭状态</li><li>1： 大模型开关开启状态</li></ul>
	LLMStatus *int64 `json:"LLMStatus,omitnil,omitempty" name:"LLMStatus"`
}

type DomainPackageNew struct {
	// 资源ID
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 过期时间
	ValidTime *string `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 是否自动续费，1：自动续费，0：不自动续费
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 套餐购买个数
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 套餐购买地域，clb-waf暂时没有用到
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type DomainRuleId struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则id
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DomainURI struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 版本
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DomainsPartInfo struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名唯一ID</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>域名所属实例唯一ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>域名所属实例类型</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>域名所属实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>证书</p>
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>规则引擎和AI引擎防护模式联合状态。<br>1:初始状态,规则引擎拦截&amp;&amp;AI引擎未操作开关状态<br>10：规则引擎观察&amp;&amp;AI引擎关闭模式<br>11：规则引擎观察&amp;&amp;AI引擎观察模式<br>12：规则引擎观察&amp;&amp;AI引擎拦截模式<br>20：规则引擎拦截&amp;&amp;AI引擎关闭模式<br>21：规则引擎拦截&amp;&amp;AI引擎观察模式<br>22：规则引擎拦截&amp;&amp;AI引擎拦截模式</p>
	Engine *uint64 `json:"Engine,omitnil,omitempty" name:"Engine"`

	// <p>是否开启HTTP强制跳转到HTTPS。<br>0：不强制跳转<br>1：开启强制跳转</p>
	HttpsRewrite *uint64 `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// <p>HTTPS回源端口</p>
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// <p>waf前是否部署有七层代理服务。<br>0：没有部署代理服务<br>1：有部署代理服务，waf将使用XFF获取客户端IP<br>2：有部署代理服务，waf将使用remote_addr获取客户端IP<br>3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP</p>
	IsCdn *uint64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// <p>是否开启灰度。</p>
	//
	// Deprecated: IsGray is deprecated.
	IsGray *uint64 `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// <p>是否开启HTTP2，需要开启HTTPS协议支持。<br>0：关闭<br>1：开启</p>
	IsHttp2 *uint64 `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// <p>是否开启WebSocket支持。<br>0：关闭<br>1：开启</p>
	IsWebsocket *uint64 `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// <p>回源负载均衡策略。<br>0：轮询<br>1：IP hash<br>2：加权轮询</p>
	LoadBalance *uint64 `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// <p>防护模式。<br>0：观察模式<br>1：拦截模式</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>自有证书的私钥</p>
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// <p>CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	SSLId *string `json:"SSLId,omitnil,omitempty" name:"SSLId"`

	// <p>域名回源时的回源域名。UpstreamType为1时，需要填充此字段</p>
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// <p>回源类型。<br>0：通过IP回源<br>1：通过域名回源</p>
	UpstreamType *uint64 `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>IP回源时的回源IP列表。UpstreamType为0时，需要填充此字段</p>
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// <p>域名端口配置</p>
	Ports []*PortInfo `json:"Ports,omitnil,omitempty" name:"Ports"`

	// <p>证书类型。<br>0：仅配置HTTP监听端口，没有证书<br>1：证书来源为自有证书<br>2：证书来源为托管证书</p>
	CertType *uint64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>服务配置有HTTPS端口时，HTTPS的回源协议。<br>http：使用http协议回源，和HttpsUpstreamPort配合使用<br>https：使用https协议回源</p>
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// <p>日志包是否开启。<br>0：关闭<br>1：开启</p>
	Cls *uint64 `json:"Cls,omitnil,omitempty" name:"Cls"`

	// <p>接入Cname，SaaS型域名使用此Cname进行接入</p>
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// <p>DNSSEC CNAME 地址。客户开启 DNSSEC CNAME 校验后，将业务域名 CNAME 到该地址即可接入。开关关闭、非 SaaS CNAME 接入或无法映射时为空字符串。<br>默认值：&quot;&quot;</p>
	DnssecCname *string `json:"DnssecCname,omitnil,omitempty" name:"DnssecCname"`

	// <p>是否开启长连接。<br>0： 短连接<br>1： 长连接</p>
	IsKeepAlive *uint64 `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// <p>是否开启主动健康检测。<br>0：不开启<br>1：开启</p>
	ActiveCheck *uint64 `json:"ActiveCheck,omitnil,omitempty" name:"ActiveCheck"`

	// <p>TLS版本信息</p>
	TLSVersion *int64 `json:"TLSVersion,omitnil,omitempty" name:"TLSVersion"`

	// <p>自定义的加密套件列表。CipherTemplate为3时需要填此字段，表示自定义的加密套件，值通过DescribeCiphersDetail接口获取。</p>
	Ciphers []*int64 `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// <p>加密套件模板。<br>0：不支持选择，使用默认模板<br>1：通用型模板<br>2：安全型模板<br>3：自定义模板</p>
	CipherTemplate *int64 `json:"CipherTemplate,omitnil,omitempty" name:"CipherTemplate"`

	// <p>WAF与源站的连接超时，默认10s。</p>
	ProxyConnectTimeout *int64 `json:"ProxyConnectTimeout,omitnil,omitempty" name:"ProxyConnectTimeout"`

	// <p>WAF与源站的读超时时间，默认300s。</p>
	ProxyReadTimeout *int64 `json:"ProxyReadTimeout,omitnil,omitempty" name:"ProxyReadTimeout"`

	// <p>WAF与源站的写超时时间，默认300s。</p>
	ProxySendTimeout *int64 `json:"ProxySendTimeout,omitnil,omitempty" name:"ProxySendTimeout"`

	// <p>WAF回源时的SNI类型。<br>0：关闭SNI，不配置client_hello中的server_name<br>1：开启SNI，client_hello中的server_name为防护域名<br>2：开启SNI，SNI为域名回源时的源站域名<br>3：开启SNI，SNI为自定义域名</p>
	SniType *int64 `json:"SniType,omitnil,omitempty" name:"SniType"`

	// <p>SniType为3时，需要填此参数，表示自定义的SNI；</p>
	SniHost *string `json:"SniHost,omitnil,omitempty" name:"SniHost"`

	// <p>回源IP权重</p>
	Weights []*string `json:"Weights,omitnil,omitempty" name:"Weights"`

	// <p>IsCdn=3时，表示自定义header</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>是否开启XFF重置。<br>0：关闭<br>1：开启</p>
	XFFReset *int64 `json:"XFFReset,omitnil,omitempty" name:"XFFReset"`

	// <p>域名备注信息</p>
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// <p>自定义回源Host。默认为空字符串，表示使用防护域名作为回源Host。</p>
	UpstreamHost *string `json:"UpstreamHost,omitnil,omitempty" name:"UpstreamHost"`

	// <p>防护规则</p>
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// <p>是否开启缓存 0-关闭 1-开启</p>
	ProxyBuffer *int64 `json:"ProxyBuffer,omitnil,omitempty" name:"ProxyBuffer"`

	// <p>国密选项。0：不开启国密 1：在原有TLS选项的基础上追加支持国密 2：开启国密并仅支持国密客户端访问</p>
	GmType *int64 `json:"GmType,omitnil,omitempty" name:"GmType"`

	// <p>国密证书类型。0：无国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书</p>
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的证书链</p>
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的私钥</p>
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书</p>
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// <p>GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥</p>
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// <p>GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id</p>
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`

	// <p>域名标签</p>
	Labels []*string `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>拨测状态。 0: 禁用拨测, 1: 启用拨测</p>
	ProbeStatus *int64 `json:"ProbeStatus,omitnil,omitempty" name:"ProbeStatus"`

	// <p>回源策略。<br>0：负载均衡回源<br>1：分流回源</p>
	UpstreamPolicy *int64 `json:"UpstreamPolicy,omitnil,omitempty" name:"UpstreamPolicy"`

	// <p>分流回源策略</p>
	UpstreamRules []*UpstreamRule `json:"UpstreamRules,omitnil,omitempty" name:"UpstreamRules"`

	// <p>业务场景。0：默认值，表示常规业务场景 1：大模型业务场景</p>
	UseCase *int64 `json:"UseCase,omitnil,omitempty" name:"UseCase"`

	// <p>gzip开关。0：关闭 1：默认值，打开。</p>
	Gzip *int64 `json:"Gzip,omitnil,omitempty" name:"Gzip"`

	// <p>SAAS型WAF域名状态：<br>-2：配置下发失败<br>-1：配置下发中<br>0：DNS解析中<br>1：无DNS解析记录，请接入WAF<br>10：DNS解析未知，域名启用了代理<br>11：DNS解析异常，使用A记录接入WAF IP<br>200：检测源站不可达<br>220：源站不支持长连接<br>311：证书过期<br>312：证书即将过期<br>310：证书异常<br>316：备案异常<br>5：WAF回源已变更<br>负载均衡型WAF域名LB监听器状态：<br>0：操作成功<br>4：正在绑定LB<br>6：正在解绑LB<br>7：解绑LB失败<br>8：绑定LB失败<br>10：内部错误</p>
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// <p>saaswaf独享ip状态，0是关闭状态，1是开启状态，2是开启中</p>
	PrivateVipStatus *int64 `json:"PrivateVipStatus,omitnil,omitempty" name:"PrivateVipStatus"`

	// <p>标签结构体</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// <p>ipv6开启状态</p><p>枚举值：</p><ul><li>1： ipv6开关打开</li><li>0： ipv6开关关闭</li></ul>
	Ipv6Status *int64 `json:"Ipv6Status,omitnil,omitempty" name:"Ipv6Status"`
}

type DownloadAttackRecordInfo struct {
	// 记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 下载任务名
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 域名
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 当前下载任务的日志条数
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 下载任务运行状态：-1-下载超时，0-下载等待，1-下载完成，2-下载失败，4-正在下载
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 下载文件URL
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 最后更新修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 过期时间
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 下载任务需下载的日志总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type EnableClientMsgRequestParams struct {
	// 0表示关闭1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type EnableClientMsgRequest struct {
	*tchttp.BaseRequest
	
	// 0表示关闭1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *EnableClientMsgRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableClientMsgRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableClientMsgRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableClientMsgResponseParams struct {
	// 0：成功，1：失败
	RetCode *int64 `json:"RetCode,omitnil,omitempty" name:"RetCode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableClientMsgResponse struct {
	*tchttp.BaseResponse
	Response *EnableClientMsgResponseParams `json:"Response"`
}

func (r *EnableClientMsgResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableClientMsgResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableLimitRuleItem struct {
	// 规则ID
	LimitRuleId *int64 `json:"LimitRuleId,omitnil,omitempty" name:"LimitRuleId"`

	// 规则开关，0开启，1关闭
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type EnableRateLimitsV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 具体规则列表
	EnableItems []*EnableLimitRuleItem `json:"EnableItems,omitnil,omitempty" name:"EnableItems"`
}

type EnableRateLimitsV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 具体规则列表
	EnableItems []*EnableLimitRuleItem `json:"EnableItems,omitnil,omitempty" name:"EnableItems"`
}

func (r *EnableRateLimitsV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableRateLimitsV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "EnableItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableRateLimitsV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableRateLimitsV2ResponseParams struct {
	// 操作结果
	BaseInfo *RateLimitCommonRsp `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableRateLimitsV2Response struct {
	*tchttp.BaseResponse
	Response *EnableRateLimitsV2ResponseParams `json:"Response"`
}

func (r *EnableRateLimitsV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableRateLimitsV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExportAccessInfo struct {
	// 日志导出任务ID
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// 日志导出查询语句
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 日志导出文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 日志文件大小
	FileSize *int64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// 日志导出时间排序
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 日志导出格式
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 日志导出数量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 日志下载状态。Processing:导出正在进行中，Complete:导出完成，Failed:导出失败，Expired:日志导出已过期（三天有效期）
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 日志导出起始时间
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 日志导出结束时间
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 日志导出路径
	CosPath *string `json:"CosPath,omitnil,omitempty" name:"CosPath"`

	// 日志导出创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type ExportInfo struct {
	// <p>日志主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>日志导出任务ID</p>
	ExportId *string `json:"ExportId,omitnil,omitempty" name:"ExportId"`

	// <p>日志导出查询语句</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>日志导出文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>日志文件大小</p><p>单位：字节</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>日志导出时间排序</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>日志导出格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>日志导出数量</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>日志下载状态。Processing:导出正在进行中，Completed:导出完成，Failed:导出失败，Expired:日志导出已过期(三天有效期), Queuing 排队中</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>日志导出起始时间</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>日志导出结束时间</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>日志导出路径,有效期一个小时，请尽快使用该路径下载。</p>
	CosPath *string `json:"CosPath,omitnil,omitempty" name:"CosPath"`

	// <p>日志导出创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>语法规则。 默认值为0。<br>0：Lucene语法，1：CQL语法。</p>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// <p>导出字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DerivedFields []*string `json:"DerivedFields,omitnil,omitempty" name:"DerivedFields"`
}

// Predefined struct for user
type ExportLLMKeywordLibRequestParams struct {
	// 要导出的词库id列表
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`
}

type ExportLLMKeywordLibRequest struct {
	*tchttp.BaseRequest
	
	// 要导出的词库id列表
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`
}

func (r *ExportLLMKeywordLibRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportLLMKeywordLibRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportLLMKeywordLibRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportLLMKeywordLibResponseParams struct {
	// 导出的文件url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportLLMKeywordLibResponse struct {
	*tchttp.BaseResponse
	Response *ExportLLMKeywordLibResponseParams `json:"Response"`
}

func (r *ExportLLMKeywordLibResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportLLMKeywordLibResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FieldWriteConfig struct {
	// <p>1:开启 0:不开启</p>
	EnableHeaders *int64 `json:"EnableHeaders,omitnil,omitempty" name:"EnableHeaders"`

	// <p>1:开启 0:不开启</p>
	EnableBody *int64 `json:"EnableBody,omitnil,omitempty" name:"EnableBody"`

	// <p>仅当该条访问日志命中攻击规则时，是否额外存储 attack_body 字段（取值与 body 字段相同）。1:开启 0/不填:不开启。与 EnableBody 完全独立，互不影响。仅在存储查询链路（DescribeAccessMeta/ModifyAccessPeriod）中生效，不影响 CLS/CKafka 自定义投递（CreatePostCLSFlow/CreatePostCKafkaFlow）配置。</p>
	EnableAttackBody *int64 `json:"EnableAttackBody,omitnil,omitempty" name:"EnableAttackBody"`

	// <p>1:开启 0:不开启</p>
	EnableBot *int64 `json:"EnableBot,omitnil,omitempty" name:"EnableBot"`

	// <p>响应方向body<br>1:开启 0:不开启</p>
	EnableResponse *int64 `json:"EnableResponse,omitnil,omitempty" name:"EnableResponse"`

	// <p>是否投递 response_headers（响应头，完整键值对，原样投递不做过滤/脱敏，超过2KB截断）。1:开启 0/不填:不开启。与 EnableResponse（响应体）完全独立，互不影响。</p>
	EnableResponseHeaders *int64 `json:"EnableResponseHeaders,omitnil,omitempty" name:"EnableResponseHeaders"`

	// <p>是否投递 response_length（响应包长度，单位字节）。1:开启 0/不填:不开启。与 EnableResponse 完全独立，互不影响。</p>
	EnableResponseLength *int64 `json:"EnableResponseLength,omitnil,omitempty" name:"EnableResponseLength"`

	// <p>是否投递 response_status_line（客户端可见 HTTP 状态行，如 HTTP/1.1 200 OK，超过1KB截断）。1:开启 0/不填:不开启。与 EnableResponse 完全独立，互不影响。拦截/未回源时也会有值，记录的是 WAF 返回给客户端的状态行。</p>
	EnableResponseStatusLine *int64 `json:"EnableResponseStatusLine,omitnil,omitempty" name:"EnableResponseStatusLine"`

	// <p>大模型安全防护详情字段，用;分割，仅对 SDK 访问日志生效。不传表示全部写入；传空字符串表示只写必填字段（uuid、appid、instance、timestamp、llm_service_id）。</p>
	LlmItem *string `json:"LlmItem,omitnil,omitempty" name:"LlmItem"`

	// <p>headers 字段中10个通用冗余子字段（accept/accept-encoding/accept-language/connection/content-type/cookie/host/referer/x-forwarded-for/user-agent）剔除开关。1:剔除 0/不填:不剔除。仅在CLS/CKafka自定义投递（CreatePostCLSFlow/CreatePostCKafkaFlow及对应Describe接口）中生效，不影响原有存储日志配置。</p>
	FilterPlusEnableHeaderFilter *int64 `json:"FilterPlusEnableHeaderFilter,omitnil,omitempty" name:"FilterPlusEnableHeaderFilter"`
}

type FilterCls struct {
	// 需要过滤的字段。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 需要过滤的值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type FiltersItemNew struct {
	// 字段名； 过滤
	// 子订单号过滤通过name 为：DealName； value为子订单号
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 过滤值
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// 是否精确查找
	ExactMatch *bool `json:"ExactMatch,omitnil,omitempty" name:"ExactMatch"`
}

type FindAllDomainDetail struct {
	// 用户id
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ip
	Ips []*string `json:"Ips,omitnil,omitempty" name:"Ips"`

	// 发现时间
	FindTime *string `json:"FindTime,omitnil,omitempty" name:"FindTime"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 域名id
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// waf类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 是否接入waf
	IsWafDomain *uint64 `json:"IsWafDomain,omitnil,omitempty" name:"IsWafDomain"`
}

type FraudPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

// Predefined struct for user
type FreshAntiFakeUrlRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防篡改配置记录 ID，可通过查询防篡改规则列表接口（DescribeAntiFakeRules）获取或在控制台查看
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type FreshAntiFakeUrlRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防篡改配置记录 ID，可通过查询防篡改规则列表接口（DescribeAntiFakeRules）获取或在控制台查看
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *FreshAntiFakeUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *FreshAntiFakeUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "FreshAntiFakeUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type FreshAntiFakeUrlResponseParams struct {
	// 结果成功与否
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type FreshAntiFakeUrlResponse struct {
	*tchttp.BaseResponse
	Response *FreshAntiFakeUrlResponseParams `json:"Response"`
}

func (r *FreshAntiFakeUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *FreshAntiFakeUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateDealsAndPayNewRequestParams struct {
	// 计费下单入参
	Goods []*GoodNews `json:"Goods,omitnil,omitempty" name:"Goods"`
}

type GenerateDealsAndPayNewRequest struct {
	*tchttp.BaseRequest
	
	// 计费下单入参
	Goods []*GoodNews `json:"Goods,omitnil,omitempty" name:"Goods"`
}

func (r *GenerateDealsAndPayNewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateDealsAndPayNewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Goods")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GenerateDealsAndPayNewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateDealsAndPayNewResponseParams struct {
	// 计费下单响应结构体
	Data *DealData `json:"Data,omitnil,omitempty" name:"Data"`

	// 1:成功，0:失败
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 返回message
	ReturnMessage *string `json:"ReturnMessage,omitnil,omitempty" name:"ReturnMessage"`

	// 购买的实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GenerateDealsAndPayNewResponse struct {
	*tchttp.BaseResponse
	Response *GenerateDealsAndPayNewResponseParams `json:"Response"`
}

func (r *GenerateDealsAndPayNewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateDealsAndPayNewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateLLMSecAnswerRequestParams struct {
	// <p>消息结构体内容</p>
	Message *SSEClientMessage `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>消息id，传入 要回答的MsgID ，用于匹配自定义回答模板，最终可得到优化的代答结果</p>
	MsgID *string `json:"MsgID,omitnil,omitempty" name:"MsgID"`
}

type GenerateLLMSecAnswerRequest struct {
	*tchttp.BaseRequest
	
	// <p>消息结构体内容</p>
	Message *SSEClientMessage `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>消息id，传入 要回答的MsgID ，用于匹配自定义回答模板，最终可得到优化的代答结果</p>
	MsgID *string `json:"MsgID,omitnil,omitempty" name:"MsgID"`
}

func (r *GenerateLLMSecAnswerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateLLMSecAnswerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Message")
	delete(f, "MsgID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GenerateLLMSecAnswerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GenerateLLMSecAnswerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。本接口为流式响应接口，当请求成功时，RequestId 会被放在 HTTP 响应的 Header "X-TC-RequestId" 中。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GenerateLLMSecAnswerResponse struct {
	tchttp.BaseSSEResponse `json:"-"`
	Response *GenerateLLMSecAnswerResponseParams `json:"Response"`
}

func (r *GenerateLLMSecAnswerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GenerateLLMSecAnswerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackDownloadRecordsRequestParams struct {

}

type GetAttackDownloadRecordsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetAttackDownloadRecordsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackDownloadRecordsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAttackDownloadRecordsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackDownloadRecordsResponseParams struct {
	// 下载攻击日志记录数组
	Records []*DownloadAttackRecordInfo `json:"Records,omitnil,omitempty" name:"Records"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAttackDownloadRecordsResponse struct {
	*tchttp.BaseResponse
	Response *GetAttackDownloadRecordsResponseParams `json:"Response"`
}

func (r *GetAttackDownloadRecordsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackDownloadRecordsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackHistogramRequestParams struct {
	// <p>查询的域名，所有域名使用all</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>查询起始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Lucene语法</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

type GetAttackHistogramRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询的域名，所有域名使用all</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>查询起始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Lucene语法</p>
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

func (r *GetAttackHistogramRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackHistogramRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "QueryString")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAttackHistogramRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackHistogramResponseParams struct {
	// <p>统计详情</p>
	Data []*LogHistogramInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>时间段大小</p><p>单位：秒</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>统计的条目数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAttackHistogramResponse struct {
	*tchttp.BaseResponse
	Response *GetAttackHistogramResponseParams `json:"Response"`
}

func (r *GetAttackHistogramResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackHistogramResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackTotalCountRequestParams struct {
	// 起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询的域名，全部域名填all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询条件，默认为""
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

type GetAttackTotalCountRequest struct {
	*tchttp.BaseRequest
	
	// 起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询的域名，全部域名填all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询条件，默认为""
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`
}

func (r *GetAttackTotalCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackTotalCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Domain")
	delete(f, "QueryString")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetAttackTotalCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetAttackTotalCountResponseParams struct {
	// 攻击总次数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetAttackTotalCountResponse struct {
	*tchttp.BaseResponse
	Response *GetAttackTotalCountResponseParams `json:"Response"`
}

func (r *GetAttackTotalCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetAttackTotalCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetInstanceQpsLimitRequestParams struct {
	// 套餐实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 套餐类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type GetInstanceQpsLimitRequest struct {
	*tchttp.BaseRequest
	
	// 套餐实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 套餐类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *GetInstanceQpsLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetInstanceQpsLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetInstanceQpsLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetInstanceQpsLimitResponseParams struct {
	// 弹性qps相关值集合
	QpsData *QpsData `json:"QpsData,omitnil,omitempty" name:"QpsData"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetInstanceQpsLimitResponse struct {
	*tchttp.BaseResponse
	Response *GetInstanceQpsLimitResponseParams `json:"Response"`
}

func (r *GetInstanceQpsLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetInstanceQpsLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOrganizationRoleRequestParams struct {

}

type GetOrganizationRoleRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetOrganizationRoleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOrganizationRoleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetOrganizationRoleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetOrganizationRoleResponseParams struct {
	// <p>Admin:集团账号创建，DelegatedAdmin:委派管理员，Member：成员，NoMember：非集团账号成员</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetOrganizationRoleResponse struct {
	*tchttp.BaseResponse
	Response *GetOrganizationRoleResponseParams `json:"Response"`
}

func (r *GetOrganizationRoleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetOrganizationRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GlobalSceneInfo struct {
	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 场景名称
	SceneName *string `json:"SceneName,omitnil,omitempty" name:"SceneName"`

	// 场景优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 场景更新时间
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type GoodNews struct {
	// 商品数量
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// 商品明细
	GoodsDetail *GoodsDetailNew `json:"GoodsDetail,omitnil,omitempty" name:"GoodsDetail"`

	// 订单类型ID，用来唯一标识一个业务的一种场景（总共三种场景：新购、配置变更、续费）
	// 高级版: 102375(新购),102376(续费),102377(变配)
	// 企业版 : 102378(新购),102379(续费),102380(变配)
	// 旗舰版 : 102369(新购),102370(续费),102371(变配)
	// 域名包 : 102372(新购),102373(续费),102374(变配)
	// 业务扩展包 : 101040(新购),101041(续费),101042(变配)
	// 
	// 高级版-CLB: 新购 101198  续费 101199 变配 101200
	// 企业版-CLB 101204(新购),101205(续费),101206(变配)
	// 旗舰版-CLB : 101201(新购),101202(续费),101203(变配)
	// 域名包-CLB: 101207(新购),101208(续费),101209(变配)
	// 业务扩展包-CLB: 101210(新购),101211(续费),101212(变配)
	GoodsCategoryId *int64 `json:"GoodsCategoryId,omitnil,omitempty" name:"GoodsCategoryId"`

	// 购买waf实例区域ID
	// 1 表示购买大陆资源;
	// 9表示购买非中国大陆资源
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type Goods struct {
	// 付费类型，1:预付费，0:后付费
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 商品数量
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// 商品明细
	GoodsDetail *GoodsDetail `json:"GoodsDetail,omitnil,omitempty" name:"GoodsDetail"`

	// 默认为0
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 计费类目ID，对应cid
	GoodsCategoryId *int64 `json:"GoodsCategoryId,omitnil,omitempty" name:"GoodsCategoryId"`

	// 平台类型，默认1
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// 购买waf实例区域ID
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type GoodsDetail struct {
	// 时间间隔
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 单位，支持m、y、d
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 产品码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 二级产品码
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 计费策略id
	Pid *int64 `json:"Pid,omitnil,omitempty" name:"Pid"`

	// waf产品码
	ProductInfo []*ProductInfo `json:"ProductInfo,omitnil,omitempty" name:"ProductInfo"`

	// waf实例名
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// QPS数量
	ElasticQps *int64 `json:"ElasticQps,omitnil,omitempty" name:"ElasticQps"`

	// 弹性账单
	FlexBill *int64 `json:"FlexBill,omitnil,omitempty" name:"FlexBill"`

	// 1:自动续费，0:不自动续费
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// waf购买的实际地域信息
	RealRegion *int64 `json:"RealRegion,omitnil,omitempty" name:"RealRegion"`

	// Waf实例对应的二级产品码
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 计费细项标签数组
	LabelTypes []*string `json:"LabelTypes,omitnil,omitempty" name:"LabelTypes"`

	// 计费细项标签数量，一般和SvLabelType一一对应
	LabelCounts []*int64 `json:"LabelCounts,omitnil,omitempty" name:"LabelCounts"`

	// 变配使用，实例到期时间
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// 对存在的实例购买bot 或api 安全
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type GoodsDetailNew struct {
	// 时间间隔
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 单位，支持购买d、m、y 即（日、月、年）
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 子产品标签,。新购，续费必传，变配时放在oldConfig newConfig里面
	// 
	// Saas 高级版 ：sp_wsm_waf_premium
	// Saas企业版 ：sp_wsm_waf_enterprise
	// Saas旗舰版 ：sp_wsm_waf_ultimate
	// Saas 业务扩展包：sp_wsm_waf_qpsep
	// Saas 域名扩展包：sp_wsm_waf_domain
	// 
	// 高级版-CLB:sp_wsm_waf_premium_clb
	// 企业版-CLB : sp_wsm_waf_enterprise_clb
	// 旗舰版-CLB:sp_wsm_waf_ultimate_clb
	//  业务扩展包-CLB：sp_wsm_waf_qpsep_clb
	// 域名扩展包-CLB：sp_wsm_waf_domain_clb
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 业务产品申请的pid（对应一个定价公式），通过pid计费查询到定价模型
	// 高级版 ：1000827
	// 企业版 ：1000830
	// 旗舰版 ：1000832
	// 域名包 : 1000834
	// 业务扩展包 : 1000481
	// 高级版-CLB:1001150
	// 企业版-CLB : 1001152
	// 旗舰版-CLB:1001154
	// 域名包-CLB: 1001156
	// 业务扩展包-CLB : 1001160
	Pid *int64 `json:"Pid,omitnil,omitempty" name:"Pid"`

	// waf实例名
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 1:自动续费，0:不自动续费
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// waf购买的实际地域信息
	RealRegion *int64 `json:"RealRegion,omitnil,omitempty" name:"RealRegion"`

	// 计费细项标签数组
	// Saas 高级版  sv_wsm_waf_package_premium 
	// Saas 企业版  sv_wsm_waf_package_enterprise
	// Saas 旗舰版  sv_wsm_waf_package_ultimate 
	// Saas 非中国大陆高级版  sv_wsm_waf_package_premium_intl
	// Saas 非中国大陆企业版   sv_wsm_waf_package_enterprise_intl
	// Saas 非中国大陆旗舰版  sv_wsm_waf_package_ultimate _intl
	// Saas 业务扩展包  sv_wsm_waf_qps_ep
	// Saas 域名扩展包  sv_wsm_waf_domain
	// 
	// 高级版CLB   sv_wsm_waf_package_premium_clb
	// 企业版CLB  sv_wsm_waf_package_enterprise_clb
	// 旗舰版CLB   sv_wsm_waf_package_ultimate_clb
	// 非中国大陆高级版 CLB sv_wsm_waf_package_premium_clb_intl
	// 非中国大陆企业版CLB   sv_wsm_waf_package_premium_clb_intl
	// 非中国大陆旗舰版CLB  sv_wsm_waf_package_ultimate_clb _intl
	// 业务扩展包CLB sv_wsm_waf_qps_ep_clb
	// 域名扩展包CLB  sv_wsm_waf_domain_clb
	LabelTypes []*string `json:"LabelTypes,omitnil,omitempty" name:"LabelTypes"`

	// 计费细项标签数量，一般和SvLabelType一一对应
	LabelCounts []*int64 `json:"LabelCounts,omitnil,omitempty" name:"LabelCounts"`

	// 变配使用，实例到期时间
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// 对存在的实例购买bot 或api 安全
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 资源id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 模式clb-waf或者saas-waf
	MicroVersion *string `json:"MicroVersion,omitnil,omitempty" name:"MicroVersion"`
}

type HistogramInfo struct {
	// 统计周期内的日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 按 period 取整后的 unix timestamp： 单位毫秒
	BTime *int64 `json:"BTime,omitnil,omitempty" name:"BTime"`
}

type HostDel struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名ID，使用DescribeDomains接口可以查询获取</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例类型</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type HostRecord struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名唯一ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 主域名，入参时为空
	MainDomain *string `json:"MainDomain,omitnil,omitempty" name:"MainDomain"`

	// 规则引擎防护模式。
	// 0：观察模式
	// 1：拦截模式
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// waf和负载均衡器的绑定关系。
	// 0：未绑定
	// 1：已绑定
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// clbwaf域名监听器状态。
	// 0：操作成功
	// 4：正在绑定LB
	// 6：正在解绑LB 
	// 7：解绑LB失败 
	// 8：绑定LB失败 
	// 10：内部错误
	State *uint64 `json:"State,omitnil,omitempty" name:"State"`

	// 规则引擎和AI引擎防护模式联合状态。
	// 1:初始状态,规则引擎拦截&&AI引擎未操作开关状态
	// 10：规则引擎观察&&AI引擎关闭模式 
	// 11：规则引擎观察&&AI引擎观察模式 
	// 12：规则引擎观察&&AI引擎拦截模式 
	// 20：规则引擎拦截&&AI引擎关闭模式 
	// 21：规则引擎拦截&&AI引擎观察模式 
	// 22：规则引擎拦截&&AI引擎拦截模式
	Engine *uint64 `json:"Engine,omitnil,omitempty" name:"Engine"`

	// waf前是否部署有七层代理服务。 0：没有部署代理服务 1：有部署代理服务，waf将使用XFF获取客户端IP 2：有部署代理服务，waf将使用remote_addr获取客户端IP 3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP
	IsCdn *uint64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// 绑定的负载均衡器信息列表
	LoadBalancerSet []*LoadBalancer `json:"LoadBalancerSet,omitnil,omitempty" name:"LoadBalancerSet"`

	// 域名绑定的LB的地域，以逗号分割多个地域
	// 与 ApRegion 表达同一含义、格式不同。本字段为地域缩写，多个地域以英文逗号拼接；入参与 ApRegion 同时传入时以 ApRegion 为准
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 域名所属实例类型。负载均衡型WAF为"clb-waf"
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 负载均衡型WAF域名的流量模式。
	// 1：清洗模式
	// 0：镜像模式
	FlowMode *uint64 `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`

	// 是否开启访问日志。
	// 1：开启
	// 0：关闭
	ClsStatus *uint64 `json:"ClsStatus,omitnil,omitempty" name:"ClsStatus"`

	// 域名绑定的负载均衡所在地域，腾讯云标准地域格式
	// 参数格式：形如 ap-guangzhou
	// 与 Region 表达同一含义、格式不同：Region 为地域缩写且多个地域以英文逗号拼接，本字段为标准地域名数组
	// 入参可选；与 Region 同时传入时以本字段为准；取值不在枚举范围内时返回 UnsupportedRegion
	// 出参在可识别时填充，无法识别的地域不返回对应元素
	// 枚举值：
	// ap-guangzhou：广州
	// ap-shanghai：上海
	// ap-beijing：北京
	// ap-chengdu：成都
	// ap-chongqing：重庆
	// ap-hongkong：中国香港
	// ap-nanjing：南京
	// ap-tianjin：天津
	// ap-shenzhen：深圳
	// ap-qingyuan：清远
	// ap-guangzhou-open：广州Open
	// ap-shenzhen-fsi：深圳金融
	// ap-beijing-fsi：北京金融
	// ap-shanghai-fsi：上海金融
	// ap-hangzhou-ec：杭州
	// ap-fuzhou-ec：福州
	// ap-jinan-ec：济南
	// ap-wuhan-ec：武汉
	// ap-changsha-ec：长沙
	// ap-hefei-ec：合肥
	// ap-shenyang-ec：沈阳
	// ap-xian-ec：西安
	// ap-xibei-ec：西北
	// ap-shijiazhuang-ec：石家庄
	// ap-zhengzhou-ec：郑州
	// ap-qingyuan-xinan：清远信安
	// ap-shanghai-adc：上海ADC
	// ap-shanghai-wxp-ops：上海无线城市运营
	// ap-singapore：新加坡
	// ap-seoul：首尔
	// ap-tokyo：东京
	// ap-osaka：大阪
	// ap-mumbai：孟买
	// ap-bangkok：曼谷
	// ap-jakarta：雅加达
	// ap-taipei：台北
	// ap-johorbahru：柔佛巴鲁
	// eu-frankfurt：法兰克福
	// eu-moscow：莫斯科
	// na-ashburn：弗吉尼亚
	// na-siliconvalley：硅谷
	// na-toronto：多伦多
	// sa-saopaulo：圣保罗
	// me-saudi-arabia：沙特阿拉伯
	ApRegion []*string `json:"ApRegion,omitnil,omitempty" name:"ApRegion"`

	// 防护等级，可选值100,200,300
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 域名需要下发到的cdc集群列表。仅CDC场景下填充
	CdcClusters []*string `json:"CdcClusters,omitnil,omitempty" name:"CdcClusters"`

	// 应用型负载均衡类型，默认clb。 
	// clb：七层负载均衡器类型 
	// apisix：apisix网关型
	// tsegw：云原生API网关
	// scf：云函数
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`

	// IsCdn=3时，需要填此参数，表示自定义header
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// 规则引擎类型。
	// 1: menshen
	// 2: tiga
	EngineType *int64 `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// 云类型。
	// public:公有云
	// private:私有云
	// hybrid:混合云
	CloudType *string `json:"CloudType,omitnil,omitempty" name:"CloudType"`

	// 域名备注信息
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

type HostStatus struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// WAF的开关，1：开，0：关
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type HybridPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 可接入弹性节点数。仅 Edition 为 clb-waf 的实例有混合云接入节点；弹性关闭或不满足版本、已购混合云节点条件时为 0；满足时为 1 + floor(弹性计费 QPS 上限 / 5000)，不含已购买节点数
	ElasticNodeNum *int64 `json:"ElasticNodeNum,omitnil,omitempty" name:"ElasticNodeNum"`
}

type ImageResult struct {
	// <p>命中类别标识</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>类别的名称</p>
	CategoryName *string `json:"CategoryName,omitnil,omitempty" name:"CategoryName"`
}

// Predefined struct for user
type ImportIpAccessControlRequestParams struct {
	// 导入的IP黑白名单列表
	Data []*IpAccessControlParam `json:"Data,omitnil,omitempty" name:"Data"`

	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 用于按数据来源导入黑白名单记录，必填。 custom（自定义），用户在控制台手动添加的黑白名单规则 cc（CC 防护	），由 CC 防护模块自动添加的 IP 黑白名单 bot（Bot 防护），由 Bot 防护模块自动添加的 IP 黑白名单 batch（批量域名防护），批量域名维度添加的黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type ImportIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 导入的IP黑白名单列表
	Data []*IpAccessControlParam `json:"Data,omitnil,omitempty" name:"Data"`

	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 用于按数据来源导入黑白名单记录，必填。 custom（自定义），用户在控制台手动添加的黑白名单规则 cc（CC 防护	），由 CC 防护模块自动添加的 IP 黑白名单 bot（Bot 防护），由 Bot 防护模块自动添加的 IP 黑白名单 batch（批量域名防护），批量域名维度添加的黑白名单规则
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *ImportIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Data")
	delete(f, "Domain")
	delete(f, "SourceType")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImportIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImportIpAccessControlResponseParams struct {
	// 成功导入数量
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 导入数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 执行时间
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImportIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *ImportIpAccessControlResponseParams `json:"Response"`
}

func (r *ImportIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type InOutputBotUCBRule struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// UCB的具体规则项
	Rule []*InOutputUCBRuleEntry `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 处置动作
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 规则开关
	OnOff *string `json:"OnOff,omitnil,omitempty" name:"OnOff"`

	// 规则类型
	RuleType *int64 `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// 规则优先级
	Prior *int64 `json:"Prior,omitnil,omitempty" name:"Prior"`

	// 修改时间戳
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 标签
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 入参ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 生效时间
	ValidTime *int64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 传入的appid
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// 额外参数
	AdditionArg *string `json:"AdditionArg,omitnil,omitempty" name:"AdditionArg"`

	// 规则描述
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// 规则ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// true-系统预设规则 false-自定义规则
	PreDefine *bool `json:"PreDefine,omitnil,omitempty" name:"PreDefine"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 生效截止时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 生效-1,失效-0
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 自定义拦截页面ID
	BlockPageId *uint64 `json:"BlockPageId,omitnil,omitempty" name:"BlockPageId"`

	// 当Action=intercept时，此字段必填
	ActionList []*UCBActionProportion `json:"ActionList,omitnil,omitempty" name:"ActionList"`

	// 惩罚时间
	DelayTime *int64 `json:"DelayTime,omitnil,omitempty" name:"DelayTime"`

	// 是否为批量规则：0表示场景规则，1表示批量规则
	Batch *int64 `json:"Batch,omitnil,omitempty" name:"Batch"`

	// 24小时内命中数
	HitCount *uint64 `json:"HitCount,omitnil,omitempty" name:"HitCount"`
}

type InOutputUCBRuleEntry struct {
	// 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 操作符
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 值
	Value *UCBEntryValue `json:"Value,omitnil,omitempty" name:"Value"`

	// 可选的补充操作符
	OpOp *string `json:"OpOp,omitnil,omitempty" name:"OpOp"`

	// 可选的补充参数
	OpArg []*string `json:"OpArg,omitnil,omitempty" name:"OpArg"`

	// 可选的补充值
	OpValue *float64 `json:"OpValue,omitnil,omitempty" name:"OpValue"`

	// Header参数值时使用
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 区域选择
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 语言环境
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// 参数匹配
	ParamCompareList []*ParamCompareList `json:"ParamCompareList,omitnil,omitempty" name:"ParamCompareList"`
}

type InstanceBriefInfo struct {
	// 实例ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 实例名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type InstanceInfo struct {
	// <p>实例唯一ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>实例对应资源ID，计费使用</p>
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>实例所属地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 付费模式，0表示后付费（按量计费），1表示预付费（包年包月）
	PayMode *uint64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>自动续费标识。<br>0：关闭<br>1：开启</p>
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>弹性计费开关。<br>0：关闭<br>1：开启</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>实例套餐版本。<br>101：小微版<br>102：超轻版<br>2：高级版<br>3：企业版<br>4：旗舰版<br>6：独享版</p>
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// <p>实例过期时间</p>
	ValidTime *string `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// <p>实例开始时间</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>已配置域名个数</p>
	DomainCount *uint64 `json:"DomainCount,omitnil,omitempty" name:"DomainCount"`

	// <p>域名数量上限</p>
	SubDomainLimit *uint64 `json:"SubDomainLimit,omitnil,omitempty" name:"SubDomainLimit"`

	// <p>已配置主域名个数</p>
	MainDomainCount *uint64 `json:"MainDomainCount,omitnil,omitempty" name:"MainDomainCount"`

	// <p>主域名数量上限</p>
	MainDomainLimit *uint64 `json:"MainDomainLimit,omitnil,omitempty" name:"MainDomainLimit"`

	// <p>实例30天内QPS峰值</p>
	MaxQPS *uint64 `json:"MaxQPS,omitnil,omitempty" name:"MaxQPS"`

	// <p>qps扩展包信息</p>
	QPS *QPSPackageNew `json:"QPS,omitnil,omitempty" name:"QPS"`

	// <p>域名扩展包信息</p>
	DomainPkg *DomainPackageNew `json:"DomainPkg,omitnil,omitempty" name:"DomainPkg"`

	// <p>用户appid</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>实例接入类型</p><p>枚举值：<br>sparta-waf：SaaS型WAF实例<br>clb-waf：负载均衡型WAF实例<br>cdn-waf：CDN上的Web防护实例<br>cdc-clb-waf：CDC环境下负载均衡型WAF实例<br>llm-sdk-waf：大模型SDK WAF实例</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>业务安全包</p>
	FraudPkg *FraudPkg `json:"FraudPkg,omitnil,omitempty" name:"FraudPkg"`

	// <p>Bot资源包</p>
	BotPkg *BotPkg `json:"BotPkg,omitnil,omitempty" name:"BotPkg"`

	// <p>bot的qps详情</p>
	BotQPS *BotQPS `json:"BotQPS,omitnil,omitempty" name:"BotQPS"`

	// <p>qps弹性计费上限</p>
	ElasticBilling *uint64 `json:"ElasticBilling,omitnil,omitempty" name:"ElasticBilling"`

	// <p>攻击日志投递开关</p>
	AttackLogPost *int64 `json:"AttackLogPost,omitnil,omitempty" name:"AttackLogPost"`

	// <p>带宽峰值，单位为B/s(字节每秒)</p>
	MaxBandwidth *uint64 `json:"MaxBandwidth,omitnil,omitempty" name:"MaxBandwidth"`

	// <p>api安全是否购买</p>
	APISecurity *uint64 `json:"APISecurity,omitnil,omitempty" name:"APISecurity"`

	// <p>购买的qps规格</p>
	QpsStandard *uint64 `json:"QpsStandard,omitnil,omitempty" name:"QpsStandard"`

	// 购买的带宽规格上限，单位：Mbps
	BandwidthStandard *uint64 `json:"BandwidthStandard,omitnil,omitempty" name:"BandwidthStandard"`

	// 实例状态，0表示正常，1表示正常使用，2表示隔离期，3表示已销毁
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例沙箱qps值</p>
	SandboxQps *uint64 `json:"SandboxQps,omitnil,omitempty" name:"SandboxQps"`

	// <p>是否api 安全试用</p>
	IsAPISecurityTrial *uint64 `json:"IsAPISecurityTrial,omitnil,omitempty" name:"IsAPISecurityTrial"`

	// <p>重保包</p>
	MajorEventsPkg *MajorEventsPkg `json:"MajorEventsPkg,omitnil,omitempty" name:"MajorEventsPkg"`

	// <p>混合云子节点包</p>
	HybridPkg *HybridPkg `json:"HybridPkg,omitnil,omitempty" name:"HybridPkg"`

	// <p>API安全资源包</p>
	ApiPkg *ApiPkg `json:"ApiPkg,omitnil,omitempty" name:"ApiPkg"`

	// <p>小程序安全防护包</p>
	MiniPkg *MiniPkg `json:"MiniPkg,omitnil,omitempty" name:"MiniPkg"`

	// <p>小程序qps规格</p>
	MiniQpsStandard *uint64 `json:"MiniQpsStandard,omitnil,omitempty" name:"MiniQpsStandard"`

	// <p>小程序qps峰值</p>
	MiniMaxQPS *uint64 `json:"MiniMaxQPS,omitnil,omitempty" name:"MiniMaxQPS"`

	// <p>最近一次超量时间</p>
	LastQpsExceedTime *string `json:"LastQpsExceedTime,omitnil,omitempty" name:"LastQpsExceedTime"`

	// <p>小程序安全接入ID数量扩张包</p>
	MiniExtendPkg *MiniExtendPkg `json:"MiniExtendPkg,omitnil,omitempty" name:"MiniExtendPkg"`

	// <p>计费项</p>
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 实例延期释放标识，0表示不延期，1表示延期释放
	FreeDelayFlag *uint64 `json:"FreeDelayFlag,omitnil,omitempty" name:"FreeDelayFlag"`

	// <p>最近3天最大qps</p>
	Last3MaxQPS *uint64 `json:"Last3MaxQPS,omitnil,omitempty" name:"Last3MaxQPS"`

	// <p>最近3天最大带宽</p>
	Last3MaxBandwidth *uint64 `json:"Last3MaxBandwidth,omitnil,omitempty" name:"Last3MaxBandwidth"`

	// <p>过去7天小程序流量最大带宽，单位Byte/s，仅开启小程序安全时有值。转换为Mbps请使用 *8/1000/1000（十进制），不要使用MaxBandwidth所用的*8/1024/1024（二进制），否则会有约4.63%的偏差</p>
	Last7MaxMiniBandwidth *uint64 `json:"Last7MaxMiniBandwidth,omitnil,omitempty" name:"Last7MaxMiniBandwidth"`

	// <p>小程序带宽上限，单位Mbps，仅开启小程序安全时有值</p>
	MiniBandwidthStandard *uint64 `json:"MiniBandwidthStandard,omitnil,omitempty" name:"MiniBandwidthStandard"`

	// <p>重保增强包</p>
	MajorEventsProPkg *MajorEventsProPkg `json:"MajorEventsProPkg,omitnil,omitempty" name:"MajorEventsProPkg"`

	// <p>1是基础2025版本；0不是</p>
	BasicFlag *uint64 `json:"BasicFlag,omitnil,omitempty" name:"BasicFlag"`

	// <p>实例的网络配置</p>
	NetworkConfig *NetworkConfig `json:"NetworkConfig,omitnil,omitempty" name:"NetworkConfig"`

	// <p>RCE设备安全信息包</p>
	RCEPkg *RCEPkg `json:"RCEPkg,omitnil,omitempty" name:"RCEPkg"`

	// <p>RCE QPS扩展包</p>
	RCEExtendPkg *RCEExtendPkg `json:"RCEExtendPkg,omitnil,omitempty" name:"RCEExtendPkg"`

	// <p>超量策略。0：超量沙箱<br>1：超量限流</p>
	ExceedPolicy *int64 `json:"ExceedPolicy,omitnil,omitempty" name:"ExceedPolicy"`

	// <p>大模型安全信息包</p>
	LLMPkg *LLMPkg `json:"LLMPkg,omitnil,omitempty" name:"LLMPkg"`

	// <p>弹性资源Id</p>
	ElasticResourceId *string `json:"ElasticResourceId,omitnil,omitempty" name:"ElasticResourceId"`

	// <p>预付费大模型安全信息包</p>
	LLMMonPkg *LLMMonPkg `json:"LLMMonPkg,omitnil,omitempty" name:"LLMMonPkg"`

	// <p>地域id</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>BOT安全护航信息</p>
	BotSecurityPkg *BotSecurityPkg `json:"BotSecurityPkg,omitnil,omitempty" name:"BotSecurityPkg"`

	// <p>BOT安全监测资源信息</p>
	BotMonitorPkg *BotMonitorPkg `json:"BotMonitorPkg,omitnil,omitempty" name:"BotMonitorPkg"`

	// <p>独享ip资源信息</p>
	DedicatedIPPkg *DedicatedIPPkg `json:"DedicatedIPPkg,omitnil,omitempty" name:"DedicatedIPPkg"`

	// <p>已经配置独享ip的数量</p>
	DedicatedIPCount *int64 `json:"DedicatedIPCount,omitnil,omitempty" name:"DedicatedIPCount"`

	// <p>标签结构体</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`
}

type IntentContent struct {
	// <p>agent的轨迹内容，参考用例</p>
	AgentTrace *string `json:"AgentTrace,omitnil,omitempty" name:"AgentTrace"`
}

type IntentDetectResult struct {
	// <p>是否恶意意图</p><p>枚举值：</p><ul><li>1： 恶意</li><li>0： 正常</li></ul>
	IsUnSafe *uint64 `json:"IsUnSafe,omitnil,omitempty" name:"IsUnSafe"`

	// <p>检出分类</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`
}

type IpAccessControlData struct {
	// ip黑白名单
	Res []*IpAccessControlItem `json:"Res,omitnil,omitempty" name:"Res"`

	// 计数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type IpAccessControlItem struct {
	// mongo表自增Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 动作
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// ip
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 更新时间戳
	TsVersion *uint64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// 有效截止时间戳
	ValidTs *uint64 `json:"ValidTs,omitnil,omitempty" name:"ValidTs"`

	// 生效状态
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 黑白名单规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// IP列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 规则创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 周期任务类型
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 定时任务配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

type IpAccessControlParam struct {
	// IP列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	ValidTs *uint64 `json:"ValidTs,omitnil,omitempty" name:"ValidTs"`

	// 42为黑名单，40为白名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 任务类型（TimedJob/CronJob）
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 任务时间配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 生效状态
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`
}

type IpHitItem struct {
	// 动作
	Action *uint64 `json:"Action,omitnil,omitempty" name:"Action"`

	// 类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// ip
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 时间戳
	TsVersion *uint64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// 有效截止时间戳
	ValidTs *uint64 `json:"ValidTs,omitnil,omitempty" name:"ValidTs"`
}

type IpHitItemsData struct {
	// 数组封装
	Res []*IpHitItem `json:"Res,omitnil,omitempty" name:"Res"`

	// 总数目
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type JWTConfig struct {
	// 密钥信息
	SecretInfo *SecretInfo `json:"SecretInfo,omitnil,omitempty" name:"SecretInfo"`

	// Payload校验规则集合
	PayloadRule []*TokenRuleEntry `json:"PayloadRule,omitnil,omitempty" name:"PayloadRule"`
}

type JobDateTime struct {
	// 定时执行的时间参数
	Timed []*TimedJob `json:"Timed,omitnil,omitempty" name:"Timed"`

	// 周期执行的时间参数
	Cron []*CronJob `json:"Cron,omitnil,omitempty" name:"Cron"`

	// 时区
	TimeTZone *string `json:"TimeTZone,omitnil,omitempty" name:"TimeTZone"`
}

type KVInt struct {
	// Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Value
	Value *uint64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type KeyWordInfo struct {
	// 命中的词库id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 命中的词库名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type LLMBillItemFee struct {
	// 提示词攻击防护费用（元）
	PromptAttackFee *string `json:"PromptAttackFee,omitnil,omitempty" name:"PromptAttackFee"`

	// 内容合规检测（文本）费用（元）
	ContentTextFee *string `json:"ContentTextFee,omitnil,omitempty" name:"ContentTextFee"`

	// 内容合规检测（图片）费用（元）
	ContentImageFee *string `json:"ContentImageFee,omitnil,omitempty" name:"ContentImageFee"`

	// 敏感数据检测费用（元）
	SensitiveDataFee *string `json:"SensitiveDataFee,omitnil,omitempty" name:"SensitiveDataFee"`
}

type LLMDetectResult struct {
	// <p>仅输出侧：涉敏信息</p>
	SensitiveResult []*LLMSensitiveValueLevel `json:"SensitiveResult,omitnil,omitempty" name:"SensitiveResult"`

	// <p>输入输出均检测：关键词库命中信息</p>
	KeyWordsResult []*KeyWordInfo `json:"KeyWordsResult,omitnil,omitempty" name:"KeyWordsResult"`

	// <p>输入输出均检测：数据分类分级结果</p>
	DataCategoryResult []*string `json:"DataCategoryResult,omitnil,omitempty" name:"DataCategoryResult"`

	// <p>仅输入侧检出：prompt检测的结果</p>
	PromptInjectionResult *PromptDetectResult `json:"PromptInjectionResult,omitnil,omitempty" name:"PromptInjectionResult"`

	// <p>命中的规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>命中的规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>规则动作</p>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>攻击payload</p>
	Payload *string `json:"Payload,omitnil,omitempty" name:"Payload"`

	// <p>脱敏后的内容。Action为mask时返回；如果未生成脱敏证据，则返回原文。</p>
	Desensitization *string `json:"Desensitization,omitnil,omitempty" name:"Desensitization"`

	// <p>图片检测结果</p>
	ImageResult []*ImageResult `json:"ImageResult,omitnil,omitempty" name:"ImageResult"`

	// <p>要代答的消息id，此消息id用于作为GenerateLLMSecAnswer接口的入参</p>
	MsgID *string `json:"MsgID,omitnil,omitempty" name:"MsgID"`

	// <p>toolcall的检测结果</p>
	ToolCallResult *ToolCallResult `json:"ToolCallResult,omitnil,omitempty" name:"ToolCallResult"`

	// <p>意图检测结果</p>
	IntentDetectResult *IntentDetectResult `json:"IntentDetectResult,omitnil,omitempty" name:"IntentDetectResult"`

	// <p>恶意URL检测结果</p>
	UrlDetectResult *UrlDetectResult `json:"UrlDetectResult,omitnil,omitempty" name:"UrlDetectResult"`
}

type LLMHourBillDetailItem struct {
	// 小时区间，如00:00-01:00
	TimeRange *string `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// 提示词攻击防护计量值（token）
	PromptAttackUsage *int64 `json:"PromptAttackUsage,omitnil,omitempty" name:"PromptAttackUsage"`

	// 内容合规检测（文本）计量值（token）
	ContentTextUsage *int64 `json:"ContentTextUsage,omitnil,omitempty" name:"ContentTextUsage"`

	// 内容合规检测（图片）计量值（张）
	ContentImageUsage *int64 `json:"ContentImageUsage,omitnil,omitempty" name:"ContentImageUsage"`

	// 敏感数据检测计量值（token）
	SensitiveDataUsage *int64 `json:"SensitiveDataUsage,omitnil,omitempty" name:"SensitiveDataUsage"`

	// 该小时提示词攻击防护费用（元）
	PromptAttackFee *string `json:"PromptAttackFee,omitnil,omitempty" name:"PromptAttackFee"`

	// 该小时内容合规检测（文本）费用（元）
	ContentTextFee *string `json:"ContentTextFee,omitnil,omitempty" name:"ContentTextFee"`

	// 该小时内容合规检测（图片）费用（元）
	ContentImageFee *string `json:"ContentImageFee,omitnil,omitempty" name:"ContentImageFee"`

	// 该小时敏感数据检测费用（元）
	SensitiveDataFee *string `json:"SensitiveDataFee,omitnil,omitempty" name:"SensitiveDataFee"`

	// 该小时账单总额（元，净费用）
	TotalFee *string `json:"TotalFee,omitnil,omitempty" name:"TotalFee"`
}

type LLMHourBillTrendItem struct {
	// 小时，取值00到23
	Hour *string `json:"Hour,omitnil,omitempty" name:"Hour"`

	// 该小时账单总额（元，净费用）
	Fee *string `json:"Fee,omitnil,omitempty" name:"Fee"`
}

type LLMImageTrendItem struct {
	// <p>YYYYMMDD 格式日期</p>
	DayTime *string `json:"DayTime,omitnil,omitempty" name:"DayTime"`

	// <p>当日图片送检量（单位：张）</p>
	ImageUsage *int64 `json:"ImageUsage,omitnil,omitempty" name:"ImageUsage"`
}

type LLMKeywordLibrary struct {
	// 词库名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 词库描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 词库类型，custom 或 builtin
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 关键词列表
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// 词库规则 id
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 被引用的规则 id 列表
	ReferencedRules []*string `json:"ReferencedRules,omitnil,omitempty" name:"ReferencedRules"`

	// 更新时间
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 词库类别：black-黑库(默认)，white-白库；空值按黑库处理
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`
}

type LLMMonPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 计费项
	InquireKey *string `json:"InquireKey,omitnil,omitempty" name:"InquireKey"`

	// 预付费大模型安全续费标识
	// 0 手动续费；1自动续费；2 到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 大模型安全Token使用量
	UseToken *uint64 `json:"UseToken,omitnil,omitempty" name:"UseToken"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type LLMOptionsItem struct {
	// 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 操作符
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 值
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`

	// Header参数值时使用
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 区域选择
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`
}

type LLMPkg struct {
	// <p>资源id</p>
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>地域</p>
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>开始时间</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>申请数量</p>
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// <p>计费项标签，如 sv_wsm_waf_llm_prompt_attack</p>
	InquireKey *string `json:"InquireKey,omitnil,omitempty" name:"InquireKey"`
}

type LLMRisks struct {
	// 分数
	Risks []*ClawRiskItem `json:"Risks,omitnil,omitempty" name:"Risks"`
}

type LLMSdkAccessItem struct {
	// <p>服务id</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>服务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>SDK接入来源，可不填</p>
	SdkSource *string `json:"SdkSource,omitnil,omitempty" name:"SdkSource"`

	// <p>总开关</p>
	MainStatus *bool `json:"MainStatus,omitnil,omitempty" name:"MainStatus"`

	// <p>限速开关</p>
	LimitRuleStatus *bool `json:"LimitRuleStatus,omitnil,omitempty" name:"LimitRuleStatus"`

	// <p>内容安全开关</p>
	ContentRuleStatus *bool `json:"ContentRuleStatus,omitnil,omitempty" name:"ContentRuleStatus"`

	// <p>创建时间</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>限流规则数量</p>
	LimitRuleCount *uint64 `json:"LimitRuleCount,omitnil,omitempty" name:"LimitRuleCount"`

	// <p>内容安全规则数量</p>
	ContentRuleCount *uint64 `json:"ContentRuleCount,omitnil,omitempty" name:"ContentRuleCount"`

	// <p>toolcall防护开关</p>
	ToolCallStatus *bool `json:"ToolCallStatus,omitnil,omitempty" name:"ToolCallStatus"`

	// <p>llm推理防护开关</p>
	LLMProtectStatus *bool `json:"LLMProtectStatus,omitnil,omitempty" name:"LLMProtectStatus"`

	// <p>内容合规检测开关</p>
	ContentComplianceStatus *bool `json:"ContentComplianceStatus,omitnil,omitempty" name:"ContentComplianceStatus"`

	// <p>dlp防护开关</p>
	DLPStatus *bool `json:"DLPStatus,omitnil,omitempty" name:"DLPStatus"`

	// <p>skills防护开关</p>
	SkillsStatus *bool `json:"SkillsStatus,omitnil,omitempty" name:"SkillsStatus"`

	// <p>意图识别检测开关</p>
	IntentStatus *bool `json:"IntentStatus,omitnil,omitempty" name:"IntentStatus"`

	// <p>恶意URL检测开关</p>
	UrlDetectStatus *bool `json:"UrlDetectStatus,omitnil,omitempty" name:"UrlDetectStatus"`

	// <p>生效规则数量</p>
	EffectiveRules *int64 `json:"EffectiveRules,omitnil,omitempty" name:"EffectiveRules"`
}

type LLMSensitiveValueLevel struct {
	// 敏感数据标签，如政治、色情
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 敏感数据等级，250,300，400分别代表超严格、严格、标准等级
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`
}

type LLMTokenTrendItem struct {
	// <p>YYYYMMDD 格式日期</p>
	DayTime *string `json:"DayTime,omitnil,omitempty" name:"DayTime"`

	// <p>当日token总用量</p>
	TokenUsage *int64 `json:"TokenUsage,omitnil,omitempty" name:"TokenUsage"`
}

type LLMTokenUsage struct {
	// <p>今日提示词攻击防护 token 消耗量</p>
	PromptUsage *int64 `json:"PromptUsage,omitnil,omitempty" name:"PromptUsage"`

	// <p>今日内容安全文本检测 token 消耗量</p>
	ContentTextUsage *int64 `json:"ContentTextUsage,omitnil,omitempty" name:"ContentTextUsage"`

	// <p>今日敏感数据检测 token 消耗量</p>
	SensitiveDataUsage *int64 `json:"SensitiveDataUsage,omitnil,omitempty" name:"SensitiveDataUsage"`

	// <p>今日图片送检量（单位：张）</p>
	ContentImageUsage *int64 `json:"ContentImageUsage,omitnil,omitempty" name:"ContentImageUsage"`

	// <p>该实例近7天token总量趋势（按天，缺失日期补0）</p>
	TokenTrend []*LLMTokenTrendItem `json:"TokenTrend,omitnil,omitempty" name:"TokenTrend"`

	// <p>该实例近7天图片送检趋势（按天，缺失日期补0）</p>
	ImageTrend []*LLMImageTrendItem `json:"ImageTrend,omitnil,omitempty" name:"ImageTrend"`
}

type LimitHeader struct {
	// key
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// value
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 匹配方式，支持EXACT(等于), REGEX（正则） , IN（属于） , NOT_IN（不属于）, CONTAINS（包含）, NOT_CONTAINS（不包含）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type LimitHeaderName struct {
	// 参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ParamsName *string `json:"ParamsName,omitnil,omitempty" name:"ParamsName"`

	// 操作符号,支持REGEX(正则),IN(属于),NOT_IN(不属于), EACH(每个参数值)
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type LimitMethod struct {
	// 需要限流的请求方式
	// 注意：此字段可能返回 null，表示取不到有效值。
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 匹配方式，支持EXACT(等于), REGEX（正则） , IN（属于） , NOT_IN（不属于）, CONTAINS（包含）, NOT_CONTAINS（不包含）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type LimitPath struct {
	// 限流路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 匹配方式
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type LimitRuleV2 struct {
	// 规则ID
	LimitRuleID *int64 `json:"LimitRuleID,omitnil,omitempty" name:"LimitRuleID"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 规则开关，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 时间戳
	TsVersion *int64 `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// 限流对象，API或Domain
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 限流方法名
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimitMethod *LimitMethod `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimitPaths *LimitPath `json:"LimitPaths,omitnil,omitempty" name:"LimitPaths"`

	// Header参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimitHeaders []*LimitHeader `json:"LimitHeaders,omitnil,omitempty" name:"LimitHeaders"`

	// 限流窗口
	LimitWindow *LimitWindow `json:"LimitWindow,omitnil,omitempty" name:"LimitWindow"`

	// 限流策略，0:观察,1:拦截，2:人机
	LimitStrategy *int64 `json:"LimitStrategy,omitnil,omitempty" name:"LimitStrategy"`

	// Header参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimitHeaderName *LimitHeaderName `json:"LimitHeaderName,omitnil,omitempty" name:"LimitHeaderName"`

	// Get参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	GetParamsName *MatchOption `json:"GetParamsName,omitnil,omitempty" name:"GetParamsName"`

	// Get参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	GetParamsValue *MatchOption `json:"GetParamsValue,omitnil,omitempty" name:"GetParamsValue"`

	// Post参数名
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostParamsName *MatchOption `json:"PostParamsName,omitnil,omitempty" name:"PostParamsName"`

	// Post参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostParamsValue *MatchOption `json:"PostParamsValue,omitnil,omitempty" name:"PostParamsValue"`

	// Ip属地
	// 注意：此字段可能返回 null，表示取不到有效值。
	IpLocation *MatchOption `json:"IpLocation,omitnil,omitempty" name:"IpLocation"`

	// 重定向信息，当LimitStrategy为2时，此字段不为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	RedirectInfo *RedirectInfo `json:"RedirectInfo,omitnil,omitempty" name:"RedirectInfo"`

	// 拦截页面，0表示429，否则为BlockPageID
	BlockPage *int64 `json:"BlockPage,omitnil,omitempty" name:"BlockPage"`

	// 限流对象来源，0：手动填写，1：API资产
	ObjectSrc *int64 `json:"ObjectSrc,omitnil,omitempty" name:"ObjectSrc"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`

	// 路径选项,可配置每个路径的请求方法
	// 注意：此字段可能返回 null，表示取不到有效值。
	PathsOption []*PathItem `json:"PathsOption,omitnil,omitempty" name:"PathsOption"`

	// 574新增需求，限流执行顺序，0：默认情况，限流优先，1：安全防护优先
	Order *int64 `json:"Order,omitnil,omitempty" name:"Order"`

	// 统一匹配条件列表，复用ACL自定义策略结构，条件数量上限10条
	MatchConditions []*Strategy `json:"MatchConditions,omitnil,omitempty" name:"MatchConditions"`

	// 条件间逻辑：and(默认)/or
	ConditionLogic *string `json:"ConditionLogic,omitnil,omitempty" name:"ConditionLogic"`
}

type LimitWindow struct {
	// 每秒允许通过的最大请求数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Second *int64 `json:"Second,omitnil,omitempty" name:"Second"`

	// 每分钟允许通过的最大请求数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Minute *int64 `json:"Minute,omitnil,omitempty" name:"Minute"`

	// 每小时允许通过的最大请求数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Hour *int64 `json:"Hour,omitnil,omitempty" name:"Hour"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	// 注意：此字段可能返回 null，表示取不到有效值。
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`
}

type LoadBalancer struct {
	// <p>负载均衡LD的ID</p>
	LoadBalancerId *string `json:"LoadBalancerId,omitnil,omitempty" name:"LoadBalancerId"`

	// <p>负载均衡LD的名称</p>
	LoadBalancerName *string `json:"LoadBalancerName,omitnil,omitempty" name:"LoadBalancerName"`

	// <p>负载均衡监听器的ID</p>
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// <p>负载均衡监听器的名称</p>
	ListenerName *string `json:"ListenerName,omitnil,omitempty" name:"ListenerName"`

	// <p>负载均衡实例的端口</p>
	Vport *uint64 `json:"Vport,omitnil,omitempty" name:"Vport"`

	// <p>负载均衡LD的地域<br>与 ApRegion 表达同一含义、格式不同。本字段为地域缩写；入参与 ApRegion 同时传入时以 ApRegion 为准</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>监听器协议，http、https</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>负载均衡监听器所在的zone</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>负载均衡实例所在地域，腾讯云标准地域格式<br>参数格式：形如 ap-guangzhou<br>与 Region 表达同一含义、格式不同。监听器恒为单地域，数组长度恒为 0 或 1<br>入参可选；与 Region 同时传入时以本字段为准；取值不在枚举范围内时返回 UnsupportedRegion<br>出参在可识别时填充，无法识别时为空数组<br>枚举值：<br>ap-guangzhou：广州<br>ap-shanghai：上海<br>ap-beijing：北京<br>ap-chengdu：成都<br>ap-chongqing：重庆<br>ap-hongkong：中国香港<br>ap-nanjing：南京<br>ap-tianjin：天津<br>ap-shenzhen：深圳<br>ap-qingyuan：清远<br>ap-guangzhou-open：广州Open<br>ap-shenzhen-fsi：深圳金融<br>ap-beijing-fsi：北京金融<br>ap-shanghai-fsi：上海金融<br>ap-hangzhou-ec：杭州<br>ap-fuzhou-ec：福州<br>ap-jinan-ec：济南<br>ap-wuhan-ec：武汉<br>ap-changsha-ec：长沙<br>ap-hefei-ec：合肥<br>ap-shenyang-ec：沈阳<br>ap-xian-ec：西安<br>ap-xibei-ec：西北<br>ap-shijiazhuang-ec：石家庄<br>ap-zhengzhou-ec：郑州<br>ap-qingyuan-xinan：清远信安<br>ap-shanghai-adc：上海ADC<br>ap-shanghai-wxp-ops：上海无线城市运营<br>ap-singapore：新加坡<br>ap-seoul：首尔<br>ap-tokyo：东京<br>ap-osaka：大阪<br>ap-mumbai：孟买<br>ap-bangkok：曼谷<br>ap-jakarta：雅加达<br>ap-taipei：台北<br>ap-johorbahru：柔佛巴鲁<br>eu-frankfurt：法兰克福<br>eu-moscow：莫斯科<br>na-ashburn：弗吉尼亚<br>na-siliconvalley：硅谷<br>na-toronto：多伦多<br>sa-saopaulo：圣保罗<br>me-saudi-arabia：沙特阿拉伯</p>
	ApRegion []*string `json:"ApRegion,omitnil,omitempty" name:"ApRegion"`

	// <p>负载均衡实例的IP。域名化CLB VIP可填空。</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>负载均衡的VPCID，公网为-1，内网按实际填写</p>
	NumericalVpcId *int64 `json:"NumericalVpcId,omitnil,omitempty" name:"NumericalVpcId"`

	// <p>负载均衡的网络类型。OPEN： 公网 INTERNAL ：内网</p>
	LoadBalancerType *string `json:"LoadBalancerType,omitnil,omitempty" name:"LoadBalancerType"`

	// <p>负载均衡的域名</p>
	LoadBalancerDomain *string `json:"LoadBalancerDomain,omitnil,omitempty" name:"LoadBalancerDomain"`

	// <p>监听器所属成员id</p>
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// <p>监听器所属成员的uin</p>
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`
}

type LoadBalancerPackageNew struct {
	// 监听id
	ListenerId *string `json:"ListenerId,omitnil,omitempty" name:"ListenerId"`

	// 监听名
	ListenerName *string `json:"ListenerName,omitnil,omitempty" name:"ListenerName"`

	// 负载均衡id
	LoadBalancerId *string `json:"LoadBalancerId,omitnil,omitempty" name:"LoadBalancerId"`

	// 负载均衡名
	LoadBalancerName *string `json:"LoadBalancerName,omitnil,omitempty" name:"LoadBalancerName"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 地区
	//     "多伦多": "ca",
	//     "广州": "gz",
	//     "成都": "cd",
	//     "福州": "fzec",
	//     "深圳": "szx",
	//     "印度": "in",
	//     "济南": "jnec",
	//     "重庆": "cq",
	//     "天津": "tsn",
	//     "欧洲东北": "ru",
	//     "南京": "nj",
	//     "美国硅谷": "usw",
	//     "泰国": "th",
	//     "广州Open": "gzopen",
	//     "深圳金融": "szjr",
	//     "法兰克福": "de",
	//     "日本": "jp",
	//     "弗吉尼亚": "use",
	//     "北京": "bj",
	//     "中国香港": "hk",
	//     "杭州": "hzec",
	//     "北京金融": "bjjr",
	//     "上海金融": "shjr",
	//     "台北": "tpe",
	//     "首尔": "kr",
	//     "上海": "sh",
	//     "新加坡": "sg",
	//     "清远": "qy",
	//     "雅加达": "jkt"
	// 与 ApRegion 表达同一含义、格式不同：本字段为地域缩写，ApRegion 为腾讯云标准 ap-xxx 格式
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 接入IP
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 接入端口
	Vport *uint64 `json:"Vport,omitnil,omitempty" name:"Vport"`

	// 地域
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// VPCID
	NumericalVpcId *int64 `json:"NumericalVpcId,omitnil,omitempty" name:"NumericalVpcId"`

	// CLB类型
	LoadBalancerType *string `json:"LoadBalancerType,omitnil,omitempty" name:"LoadBalancerType"`

	// 负载均衡实例所在地域，腾讯云标准地域格式
	// 参数格式：形如 ap-guangzhou
	// 与 Region 表达同一含义、格式不同。监听器恒为单地域，数组长度恒为 0 或 1
	// 出参在可识别时填充，无法识别时为空数组
	// 枚举值：
	// ap-guangzhou：广州
	// ap-shanghai：上海
	// ap-beijing：北京
	// ap-chengdu：成都
	// ap-chongqing：重庆
	// ap-hongkong：中国香港
	// ap-nanjing：南京
	// ap-tianjin：天津
	// ap-shenzhen：深圳
	// ap-qingyuan：清远
	// ap-guangzhou-open：广州Open
	// ap-shenzhen-fsi：深圳金融
	// ap-beijing-fsi：北京金融
	// ap-shanghai-fsi：上海金融
	// ap-hangzhou-ec：杭州
	// ap-fuzhou-ec：福州
	// ap-jinan-ec：济南
	// ap-wuhan-ec：武汉
	// ap-changsha-ec：长沙
	// ap-hefei-ec：合肥
	// ap-shenyang-ec：沈阳
	// ap-xian-ec：西安
	// ap-xibei-ec：西北
	// ap-shijiazhuang-ec：石家庄
	// ap-zhengzhou-ec：郑州
	// ap-qingyuan-xinan：清远信安
	// ap-shanghai-adc：上海ADC
	// ap-shanghai-wxp-ops：上海无线城市运营
	// ap-singapore：新加坡
	// ap-seoul：首尔
	// ap-tokyo：东京
	// ap-osaka：大阪
	// ap-mumbai：孟买
	// ap-bangkok：曼谷
	// ap-jakarta：雅加达
	// ap-taipei：台北
	// ap-johorbahru：柔佛巴鲁
	// eu-frankfurt：法兰克福
	// eu-moscow：莫斯科
	// na-ashburn：弗吉尼亚
	// na-siliconvalley：硅谷
	// na-toronto：多伦多
	// sa-saopaulo：圣保罗
	// me-saudi-arabia：沙特阿拉伯
	ApRegion []*string `json:"ApRegion,omitnil,omitempty" name:"ApRegion"`

	// 负载均衡器的域名
	LoadBalancerDomain *string `json:"LoadBalancerDomain,omitnil,omitempty" name:"LoadBalancerDomain"`

	// 监听器所属appid
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// 监听器自身所属uin
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// 监听器被接入的waf账号
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// 集团账号昵称
	MemberNickName *string `json:"MemberNickName,omitnil,omitempty" name:"MemberNickName"`
}

type LogHistogramInfo struct {
	// 日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 时间戳
	TimeStamp *int64 `json:"TimeStamp,omitnil,omitempty" name:"TimeStamp"`
}

type LogInfo struct {
	// 日志时间，单位ms
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// 日志来源IP
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 日志文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 日志上报请求包的ID
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// 请求包内日志的ID
	PkgLogId *string `json:"PkgLogId,omitnil,omitempty" name:"PkgLogId"`

	// 日志内容的Json序列化字符串
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogJson *string `json:"LogJson,omitnil,omitempty" name:"LogJson"`

	// 日志来源主机名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// 原始日志(仅在日志创建索引异常时有值)
	// 注意：此字段可能返回 null，表示取不到有效值。
	RawLog *string `json:"RawLog,omitnil,omitempty" name:"RawLog"`

	// 日志创建索引异常原因(仅在日志创建索引异常时有值)
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`
}

type LogItem struct {
	// 日志Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 日志Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type LogItems struct {
	// 分析结果返回的KV数据对
	Data []*LogItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type MajorEventsPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 护网包状态
	HWState *int64 `json:"HWState,omitnil,omitempty" name:"HWState"`
}

type MajorEventsProPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

type MatchOption struct {
	// 匹配参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Params *string `json:"Params,omitnil,omitempty" name:"Params"`

	// 逻辑符号
	// 注意：此字段可能返回 null，表示取不到有效值。
	Func *string `json:"Func,omitnil,omitempty" name:"Func"`

	// 匹配内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type MiniExtendPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 购买数量
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

type MiniPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 购买数量
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 小程序网关类型 1新网关；0老网关
	GatewayType *uint64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

// Predefined struct for user
type ModifyAntiFakeUrlRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// uri
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// ID
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type ModifyAntiFakeUrlRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// uri
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// ID
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *ModifyAntiFakeUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiFakeUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "Uri")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAntiFakeUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiFakeUrlResponseParams struct {
	// 结果
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAntiFakeUrlResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAntiFakeUrlResponseParams `json:"Response"`
}

func (r *ModifyAntiFakeUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiFakeUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiFakeUrlStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防篡改规则状态，0或2表示关闭，1或3表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// Id列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

type ModifyAntiFakeUrlStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防篡改规则状态，0或2表示关闭，1或3表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// Id列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`
}

func (r *ModifyAntiFakeUrlStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiFakeUrlStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "Ids")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAntiFakeUrlStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiFakeUrlStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAntiFakeUrlStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAntiFakeUrlStatusResponseParams `json:"Response"`
}

func (r *ModifyAntiFakeUrlStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiFakeUrlStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiInfoLeakRuleStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 防信息泄露规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyAntiInfoLeakRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 防信息泄露规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyAntiInfoLeakRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiInfoLeakRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAntiInfoLeakRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiInfoLeakRuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAntiInfoLeakRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAntiInfoLeakRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyAntiInfoLeakRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiInfoLeakRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiInfoLeakRulesRequestParams struct {
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防信息泄露动作类型，取值0~4
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 策略数组
	Strategies []*StrategyForAntiInfoLeak `json:"Strategies,omitnil,omitempty" name:"Strategies"`
}

type ModifyAntiInfoLeakRulesRequest struct {
	*tchttp.BaseRequest
	
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防信息泄露动作类型，取值0~4
	ActionType *uint64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 策略数组
	Strategies []*StrategyForAntiInfoLeak `json:"Strategies,omitnil,omitempty" name:"Strategies"`
}

func (r *ModifyAntiInfoLeakRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiInfoLeakRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Name")
	delete(f, "Domain")
	delete(f, "ActionType")
	delete(f, "Strategies")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAntiInfoLeakRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAntiInfoLeakRulesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAntiInfoLeakRulesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAntiInfoLeakRulesResponseParams `json:"Response"`
}

func (r *ModifyAntiInfoLeakRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAntiInfoLeakRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiAnalyzeStatusRequestParams struct {
	// 开关状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要批量开启的实体列表
	TargetList []*TargetEntity `json:"TargetList,omitnil,omitempty" name:"TargetList"`
}

type ModifyApiAnalyzeStatusRequest struct {
	*tchttp.BaseRequest
	
	// 开关状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要批量开启的实体列表
	TargetList []*TargetEntity `json:"TargetList,omitnil,omitempty" name:"TargetList"`
}

func (r *ModifyApiAnalyzeStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiAnalyzeStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	delete(f, "Domain")
	delete(f, "InstanceId")
	delete(f, "TargetList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiAnalyzeStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiAnalyzeStatusResponseParams struct {
	// 已经开启的数量,如果返回值为3（大于支持的域名开启数量），则表示开启失败
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 不支持开启的域名列表
	UnSupportedList []*string `json:"UnSupportedList,omitnil,omitempty" name:"UnSupportedList"`

	// 开启/关闭失败的域名列表
	FailDomainList []*string `json:"FailDomainList,omitnil,omitempty" name:"FailDomainList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiAnalyzeStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiAnalyzeStatusResponseParams `json:"Response"`
}

func (r *ModifyApiAnalyzeStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiAnalyzeStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiSecEventChangeRequestParams struct {
	// 变更状态，1:新发现，2，确认中，3，已确认，4，已下线，5，已忽略
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 处理人
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 备注，有长度显示1k
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 批量操作的事件列表
	EventIdList []*string `json:"EventIdList,omitnil,omitempty" name:"EventIdList"`

	// 批量操作的api列表
	ApiNameList []*ApiSecKey `json:"ApiNameList,omitnil,omitempty" name:"ApiNameList"`

	// 判断是否删除，包括删除事件和删除资产
	IsDelete *bool `json:"IsDelete,omitnil,omitempty" name:"IsDelete"`

	// 判断是否是更新api的备注，更新api备注的时候，为true
	UpdateApiRemark *bool `json:"UpdateApiRemark,omitnil,omitempty" name:"UpdateApiRemark"`
}

type ModifyApiSecEventChangeRequest struct {
	*tchttp.BaseRequest
	
	// 变更状态，1:新发现，2，确认中，3，已确认，4，已下线，5，已忽略
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 处理人
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 备注，有长度显示1k
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 批量操作的事件列表
	EventIdList []*string `json:"EventIdList,omitnil,omitempty" name:"EventIdList"`

	// 批量操作的api列表
	ApiNameList []*ApiSecKey `json:"ApiNameList,omitnil,omitempty" name:"ApiNameList"`

	// 判断是否删除，包括删除事件和删除资产
	IsDelete *bool `json:"IsDelete,omitnil,omitempty" name:"IsDelete"`

	// 判断是否是更新api的备注，更新api备注的时候，为true
	UpdateApiRemark *bool `json:"UpdateApiRemark,omitnil,omitempty" name:"UpdateApiRemark"`
}

func (r *ModifyApiSecEventChangeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiSecEventChangeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mode")
	delete(f, "UserName")
	delete(f, "Remark")
	delete(f, "EventIdList")
	delete(f, "ApiNameList")
	delete(f, "IsDelete")
	delete(f, "UpdateApiRemark")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiSecEventChangeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiSecEventChangeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiSecEventChangeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiSecEventChangeResponseParams `json:"Response"`
}

func (r *ModifyApiSecEventChangeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiSecEventChangeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiSecSensitiveRuleRequestParams struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>1表示开，0表示关，3表示删除</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>rulename列表，批量操作的时候填改值</p>
	RuleNameList []*string `json:"RuleNameList,omitnil,omitempty" name:"RuleNameList"`

	// <p>客户自定义配置</p>
	CustomRule *ApiSecCustomSensitiveRule `json:"CustomRule,omitnil,omitempty" name:"CustomRule"`

	// <p>批量操作的时候的api提取规则</p>
	ApiExtractRuleName []*string `json:"ApiExtractRuleName,omitnil,omitempty" name:"ApiExtractRuleName"`

	// <p>api提取规则内容</p>
	CustomApiExtractRule *ApiSecExtractRule `json:"CustomApiExtractRule,omitnil,omitempty" name:"CustomApiExtractRule"`

	// <p>匹配操作时候的api鉴权规则</p>
	ApiSecPrivilegeRuleName []*string `json:"ApiSecPrivilegeRuleName,omitnil,omitempty" name:"ApiSecPrivilegeRuleName"`

	// <p>自定义api鉴权规则</p>
	ApiSecPrivilegeRule *ApiSecPrivilegeRule `json:"ApiSecPrivilegeRule,omitnil,omitempty" name:"ApiSecPrivilegeRule"`

	// <p>批量操作的时候的自定义场景列表</p>
	ApiSecSceneRuleNameList []*string `json:"ApiSecSceneRuleNameList,omitnil,omitempty" name:"ApiSecSceneRuleNameList"`

	// <p>单条自定义api场景规则</p>
	ApiSecSceneRule *ApiSecSceneRule `json:"ApiSecSceneRule,omitnil,omitempty" name:"ApiSecSceneRule"`

	// <p>批量操作的时候的自定义事件规则列表</p>
	ApiSecCustomEventRuleNameList []*string `json:"ApiSecCustomEventRuleNameList,omitnil,omitempty" name:"ApiSecCustomEventRuleNameList"`

	// <p>自定义事件规则</p>
	ApiSecCustomEventRuleRule *ApiSecCustomEventRule `json:"ApiSecCustomEventRuleRule,omitnil,omitempty" name:"ApiSecCustomEventRuleRule"`

	// <p>批量操作的时候的无效api排除规则</p>
	ApiExcludeRuleName []*string `json:"ApiExcludeRuleName,omitnil,omitempty" name:"ApiExcludeRuleName"`

	// <p>无效api排除规则</p>
	CustomApiExcludeRule *ApiSecExcludeRule `json:"CustomApiExcludeRule,omitnil,omitempty" name:"CustomApiExcludeRule"`

	// <p>批量操作时的敏感数据加白规则名称列表</p>
	ApiSecSensitiveWhiteRuleNameList []*string `json:"ApiSecSensitiveWhiteRuleNameList,omitnil,omitempty" name:"ApiSecSensitiveWhiteRuleNameList"`

	// <p>敏感数据加白规则</p>
	ApiSecSensitiveWhiteRuleRule *ApiSecSensitiveWhiteRule `json:"ApiSecSensitiveWhiteRuleRule,omitnil,omitempty" name:"ApiSecSensitiveWhiteRuleRule"`
}

type ModifyApiSecSensitiveRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>1表示开，0表示关，3表示删除</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>rulename列表，批量操作的时候填改值</p>
	RuleNameList []*string `json:"RuleNameList,omitnil,omitempty" name:"RuleNameList"`

	// <p>客户自定义配置</p>
	CustomRule *ApiSecCustomSensitiveRule `json:"CustomRule,omitnil,omitempty" name:"CustomRule"`

	// <p>批量操作的时候的api提取规则</p>
	ApiExtractRuleName []*string `json:"ApiExtractRuleName,omitnil,omitempty" name:"ApiExtractRuleName"`

	// <p>api提取规则内容</p>
	CustomApiExtractRule *ApiSecExtractRule `json:"CustomApiExtractRule,omitnil,omitempty" name:"CustomApiExtractRule"`

	// <p>匹配操作时候的api鉴权规则</p>
	ApiSecPrivilegeRuleName []*string `json:"ApiSecPrivilegeRuleName,omitnil,omitempty" name:"ApiSecPrivilegeRuleName"`

	// <p>自定义api鉴权规则</p>
	ApiSecPrivilegeRule *ApiSecPrivilegeRule `json:"ApiSecPrivilegeRule,omitnil,omitempty" name:"ApiSecPrivilegeRule"`

	// <p>批量操作的时候的自定义场景列表</p>
	ApiSecSceneRuleNameList []*string `json:"ApiSecSceneRuleNameList,omitnil,omitempty" name:"ApiSecSceneRuleNameList"`

	// <p>单条自定义api场景规则</p>
	ApiSecSceneRule *ApiSecSceneRule `json:"ApiSecSceneRule,omitnil,omitempty" name:"ApiSecSceneRule"`

	// <p>批量操作的时候的自定义事件规则列表</p>
	ApiSecCustomEventRuleNameList []*string `json:"ApiSecCustomEventRuleNameList,omitnil,omitempty" name:"ApiSecCustomEventRuleNameList"`

	// <p>自定义事件规则</p>
	ApiSecCustomEventRuleRule *ApiSecCustomEventRule `json:"ApiSecCustomEventRuleRule,omitnil,omitempty" name:"ApiSecCustomEventRuleRule"`

	// <p>批量操作的时候的无效api排除规则</p>
	ApiExcludeRuleName []*string `json:"ApiExcludeRuleName,omitnil,omitempty" name:"ApiExcludeRuleName"`

	// <p>无效api排除规则</p>
	CustomApiExcludeRule *ApiSecExcludeRule `json:"CustomApiExcludeRule,omitnil,omitempty" name:"CustomApiExcludeRule"`

	// <p>批量操作时的敏感数据加白规则名称列表</p>
	ApiSecSensitiveWhiteRuleNameList []*string `json:"ApiSecSensitiveWhiteRuleNameList,omitnil,omitempty" name:"ApiSecSensitiveWhiteRuleNameList"`

	// <p>敏感数据加白规则</p>
	ApiSecSensitiveWhiteRuleRule *ApiSecSensitiveWhiteRule `json:"ApiSecSensitiveWhiteRuleRule,omitnil,omitempty" name:"ApiSecSensitiveWhiteRuleRule"`
}

func (r *ModifyApiSecSensitiveRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiSecSensitiveRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "RuleName")
	delete(f, "RuleNameList")
	delete(f, "CustomRule")
	delete(f, "ApiExtractRuleName")
	delete(f, "CustomApiExtractRule")
	delete(f, "ApiSecPrivilegeRuleName")
	delete(f, "ApiSecPrivilegeRule")
	delete(f, "ApiSecSceneRuleNameList")
	delete(f, "ApiSecSceneRule")
	delete(f, "ApiSecCustomEventRuleNameList")
	delete(f, "ApiSecCustomEventRuleRule")
	delete(f, "ApiExcludeRuleName")
	delete(f, "CustomApiExcludeRule")
	delete(f, "ApiSecSensitiveWhiteRuleNameList")
	delete(f, "ApiSecSensitiveWhiteRuleRule")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiSecSensitiveRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiSecSensitiveRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiSecSensitiveRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiSecSensitiveRuleResponseParams `json:"Response"`
}

func (r *ModifyApiSecSensitiveRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiSecSensitiveRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanAreasRequestParams struct {
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要调整的地域信息，一个字符串数组
	Areas []*string `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

type ModifyAreaBanAreasRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要调整的地域信息，一个字符串数组
	Areas []*string `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

func (r *ModifyAreaBanAreasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanAreasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Areas")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAreaBanAreasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanAreasResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAreaBanAreasResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAreaBanAreasResponseParams `json:"Response"`
}

func (r *ModifyAreaBanAreasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanAreasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanRuleRequestParams struct {
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 地域信息的语言，支持cn、en，默认为中文cn
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type ModifyAreaBanRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要新增的封禁地域
	Areas []*Area `json:"Areas,omitnil,omitempty" name:"Areas"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 地域信息的语言，支持cn、en，默认为中文cn
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

func (r *ModifyAreaBanRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Areas")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Lang")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAreaBanRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAreaBanRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAreaBanRuleResponseParams `json:"Response"`
}

func (r *ModifyAreaBanRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanStatusRequestParams struct {
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 状态值，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyAreaBanStatusRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 状态值，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyAreaBanStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAreaBanStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAreaBanStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAreaBanStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAreaBanStatusResponseParams `json:"Response"`
}

func (r *ModifyAreaBanStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAreaBanStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAttackWhiteRuleRequestParams struct {
	// 规则序号
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配规则项列表
	Rules []*UserWhiteRuleItem `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则Id
	SignatureId *string `json:"SignatureId,omitnil,omitempty" name:"SignatureId"`

	// 编辑的加白的规则ID列表
	SignatureIds []*string `json:"SignatureIds,omitnil,omitempty" name:"SignatureIds"`

	// 加白的大类规则ID
	TypeIds []*string `json:"TypeIds,omitnil,omitempty" name:"TypeIds"`

	// 0表示按照特定规则ID加白, 1表示按照规则类型加白
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyAttackWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则序号
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则状态，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配规则项列表
	Rules []*UserWhiteRuleItem `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则Id
	SignatureId *string `json:"SignatureId,omitnil,omitempty" name:"SignatureId"`

	// 编辑的加白的规则ID列表
	SignatureIds []*string `json:"SignatureIds,omitnil,omitempty" name:"SignatureIds"`

	// 加白的大类规则ID
	TypeIds []*string `json:"TypeIds,omitnil,omitempty" name:"TypeIds"`

	// 0表示按照特定规则ID加白, 1表示按照规则类型加白
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyAttackWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAttackWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "Rules")
	delete(f, "SignatureId")
	delete(f, "SignatureIds")
	delete(f, "TypeIds")
	delete(f, "Mode")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAttackWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAttackWhiteRuleResponseParams struct {
	// 被修改的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAttackWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAttackWhiteRuleResponseParams `json:"Response"`
}

func (r *ModifyAttackWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAttackWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomRuleRequestParams struct {
	// 批量规则Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向，5代表JS校验
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 重定向地址
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 事件Id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 策略详情列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白模块
	//
	// Deprecated: Bypass is deprecated.
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 防护对象组ID列表
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 动作灰度的比例，1-100，默认是100
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 未传入时保留规则当前的预览设置
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

type ModifyBatchCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// 批量规则Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 动作类型，1代表阻断，2代表人机识别，3代表观察，4代表重定向，5代表JS校验
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 重定向地址
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 事件Id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 策略详情列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白模块
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 防护对象组ID列表
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 动作灰度的比例，1-100，默认是100
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 未传入时保留规则当前的预览设置
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

func (r *ModifyBatchCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "ExpireTime")
	delete(f, "SortId")
	delete(f, "ActionType")
	delete(f, "Redirect")
	delete(f, "Remark")
	delete(f, "EventId")
	delete(f, "Strategies")
	delete(f, "Bypass")
	delete(f, "Domains")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "GroupIds")
	delete(f, "LogicalOp")
	delete(f, "PageId")
	delete(f, "ActionRatio")
	delete(f, "Preview")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBatchCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomRuleResponseParams struct {
	// 操作成功
	Res *string `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBatchCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBatchCustomRuleResponseParams `json:"Response"`
}

func (r *ModifyBatchCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomRuleStatusRequestParams struct {
	// 批量Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 开关状态 0-关、1-开
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyBatchCustomRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 批量Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 开关状态 0-关、1-开
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyBatchCustomRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBatchCustomRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomRuleStatusResponseParams struct {
	// 操作成功
	Res *string `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBatchCustomRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBatchCustomRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyBatchCustomRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomWhiteRuleRequestParams struct {
	// 规则ID
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的模块，owasp：Web防护-规则引擎、ai：Web防护-AI引擎、ip_auto_deny：IP封禁、geoip：访问控制-地域封禁、acl：访问控制-自定义规则、cc：CC防护、antileakage：信息防泄漏防护、bwip：IP黑白名单、botrpc：BOT防护、api：API安全、applet：小程序防护
	Bypass []*string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 域名列表，如果绑定的是批量域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 防护对象组ID列表，如果绑定的是防护对象组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type ModifyBatchCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则ID
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	SortId *int64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 策略详情
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的模块，owasp：Web防护-规则引擎、ai：Web防护-AI引擎、ip_auto_deny：IP封禁、geoip：访问控制-地域封禁、acl：访问控制-自定义规则、cc：CC防护、antileakage：信息防泄漏防护、bwip：IP黑白名单、botrpc：BOT防护、api：API安全、applet：小程序防护
	Bypass []*string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 域名列表，如果绑定的是批量域名
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 防护对象组ID列表，如果绑定的是防护对象组
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *ModifyBatchCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ID")
	delete(f, "Name")
	delete(f, "SortId")
	delete(f, "Strategies")
	delete(f, "Bypass")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Domains")
	delete(f, "GroupIds")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBatchCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomWhiteRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBatchCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBatchCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *ModifyBatchCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomWhiteRuleStatusRequestParams struct {
	// 要更新的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 开关，1：开启、0：关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyBatchCustomWhiteRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 要更新的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 开关，1：开启、0：关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyBatchCustomWhiteRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomWhiteRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Ids")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBatchCustomWhiteRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchCustomWhiteRuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBatchCustomWhiteRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBatchCustomWhiteRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyBatchCustomWhiteRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchCustomWhiteRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchIpAccessControlRequestParams struct {
	// 编辑的批量规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// IP参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

type ModifyBatchIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 编辑的批量规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// IP参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 防护对象组ID列表，如果绑定的是防护对象组，和Domains参数二选一
	GroupIds []*uint64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// 域名列表，如果绑定的是批量域名，和GroupIds参数二选一
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`
}

func (r *ModifyBatchIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "IpList")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "ActionType")
	delete(f, "GroupIds")
	delete(f, "Domains")
	delete(f, "Note")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBatchIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBatchIpAccessControlResponseParams struct {
	// 编辑失败的域名列表，如果非空则表示有域名编辑失败，整个批量规则编辑失败，否则则表示批量规则编辑成功。
	Failed []*BatchDomainResult `json:"Failed,omitnil,omitempty" name:"Failed"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBatchIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBatchIpAccessControlResponseParams `json:"Response"`
}

func (r *ModifyBatchIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBatchIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotIdRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 配置信息，支持批量
	Data []*BotIdConfig `json:"Data,omitnil,omitempty" name:"Data"`

	// 0-全局设置不生效 1-全局开关配置字段生效 2-全局动作配置字段生效 3-全局开关和动作字段都生效 4-只修改全局重定向路径 5-只修改全局防护等级
	GlobalSwitch *int64 `json:"GlobalSwitch,omitnil,omitempty" name:"GlobalSwitch"`

	// 全局开关
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 全局动作
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// 全局重定向路径
	GlobalRedirect *string `json:"GlobalRedirect,omitnil,omitempty" name:"GlobalRedirect"`

	// 防护等级：normal-正常；strict-严格
	ProtectLevel *string `json:"ProtectLevel,omitnil,omitempty" name:"ProtectLevel"`
}

type ModifyBotIdRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 配置信息，支持批量
	Data []*BotIdConfig `json:"Data,omitnil,omitempty" name:"Data"`

	// 0-全局设置不生效 1-全局开关配置字段生效 2-全局动作配置字段生效 3-全局开关和动作字段都生效 4-只修改全局重定向路径 5-只修改全局防护等级
	GlobalSwitch *int64 `json:"GlobalSwitch,omitnil,omitempty" name:"GlobalSwitch"`

	// 全局开关
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 全局动作
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// 全局重定向路径
	GlobalRedirect *string `json:"GlobalRedirect,omitnil,omitempty" name:"GlobalRedirect"`

	// 防护等级：normal-正常；strict-严格
	ProtectLevel *string `json:"ProtectLevel,omitnil,omitempty" name:"ProtectLevel"`
}

func (r *ModifyBotIdRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotIdRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "SceneId")
	delete(f, "Data")
	delete(f, "GlobalSwitch")
	delete(f, "Status")
	delete(f, "RuleAction")
	delete(f, "GlobalRedirect")
	delete(f, "ProtectLevel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBotIdRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotIdRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBotIdRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBotIdRuleResponseParams `json:"Response"`
}

func (r *ModifyBotIdRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotIdRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotSceneStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// true-开启 false-关闭
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyBotSceneStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// true-开启 false-关闭
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyBotSceneStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotSceneStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "SceneId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBotSceneStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotSceneStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBotSceneStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBotSceneStatusResponseParams `json:"Response"`
}

func (r *ModifyBotSceneStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotSceneStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotSceneUCBRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 规则内容, 增加编码SceneId信息,1.BOT全局白名单处调用时，SceneId为"global", RuleType传10, Action为"permit";2.BOT场景配置时，SceneId为场景ID
	Rule *InOutputBotUCBRule `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 530改批量操作
	BatchRules []*InOutputBotUCBRule `json:"BatchRules,omitnil,omitempty" name:"BatchRules"`
}

type ModifyBotSceneUCBRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1.BOT全局白名单处调用时，传"global";2.BOT场景配置时，传具体的场景ID
	SceneId *string `json:"SceneId,omitnil,omitempty" name:"SceneId"`

	// 规则内容, 增加编码SceneId信息,1.BOT全局白名单处调用时，SceneId为"global", RuleType传10, Action为"permit";2.BOT场景配置时，SceneId为场景ID
	Rule *InOutputBotUCBRule `json:"Rule,omitnil,omitempty" name:"Rule"`

	// 530改批量操作
	BatchRules []*InOutputBotUCBRule `json:"BatchRules,omitnil,omitempty" name:"BatchRules"`
}

func (r *ModifyBotSceneUCBRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotSceneUCBRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "SceneId")
	delete(f, "Rule")
	delete(f, "BatchRules")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBotSceneUCBRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotSceneUCBRuleResponseParams struct {
	// 正常情况下为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// ["1231"]
	RuleIdList []*string `json:"RuleIdList,omitnil,omitempty" name:"RuleIdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBotSceneUCBRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBotSceneUCBRuleResponseParams `json:"Response"`
}

func (r *ModifyBotSceneUCBRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotSceneUCBRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotStatusRequestParams struct {
	// 类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// BOT模块开关状态，传入'0'表示关闭，'1'表示开启
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 是否是bot4.0版本
	IsVersionFour *bool `json:"IsVersionFour,omitnil,omitempty" name:"IsVersionFour"`

	// 传入Bot版本号，场景化版本为"4.1.0"
	BotVersion *string `json:"BotVersion,omitnil,omitempty" name:"BotVersion"`

	// 批量开启BOT开关的域名列表
	DomainList []*string `json:"DomainList,omitnil,omitempty" name:"DomainList"`
}

type ModifyBotStatusRequest struct {
	*tchttp.BaseRequest
	
	// 类别
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// BOT模块开关状态，传入'0'表示关闭，'1'表示开启
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 是否是bot4.0版本
	IsVersionFour *bool `json:"IsVersionFour,omitnil,omitempty" name:"IsVersionFour"`

	// 传入Bot版本号，场景化版本为"4.1.0"
	BotVersion *string `json:"BotVersion,omitnil,omitempty" name:"BotVersion"`

	// 批量开启BOT开关的域名列表
	DomainList []*string `json:"DomainList,omitnil,omitempty" name:"DomainList"`
}

func (r *ModifyBotStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Category")
	delete(f, "Status")
	delete(f, "Domain")
	delete(f, "InstanceID")
	delete(f, "IsVersionFour")
	delete(f, "BotVersion")
	delete(f, "DomainList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBotStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBotStatusResponseParams struct {
	// 正常情况为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 未购买BOT的域名列表
	UnSupportedList []*string `json:"UnSupportedList,omitnil,omitempty" name:"UnSupportedList"`

	// 已购买但操作失败的域名列表
	FailDomainList []*string `json:"FailDomainList,omitnil,omitempty" name:"FailDomainList"`

	// 成功数目
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBotStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBotStatusResponseParams `json:"Response"`
}

func (r *ModifyBotStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBotStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomRuleRequestParams struct {
	// 编辑的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 编辑的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 编辑的规则名称
	// 入参限制：1-128个字符，不允许特殊字符
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 动作类型
	// 取值说明：1-阻断，2-人机识别（滑块），3-观察，4-重定向，5-JS校验，6-人机识别（无感验证-拦截），7-人机识别（无感验证-观察），8-语音验证码
	// 入参限制：必填，取值范围为1-8
	// 约束条件：当RuleAction为4（重定向）时，Redirect参数不能为空
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// 匹配条件数组
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 动作为重定向的时候重定向URL，默认为"/"
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果多个勾选那么以,串接。
	// 默认是"geoip,cc,owasp,ai,antileakage"
	//
	// Deprecated: Bypass is deprecated.
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 优先级，1~100的整数，数字越小，代表这条规则的执行优先级越高。
	// 默认是100
	SortId *uint64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 规则生效截止时间，0：永久生效，其它值为对应时间的时间戳。
	// 默认是0
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则来源，判断是不是小程序的
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 规则开关状态，0表示关闭，1表示开启，小程序风控规则传该值
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 拦截页面id
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	// 默认值：and
	// 入参限制：不区分大小写，仅支持and或or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 动作灰度比例，即规则命中后执行动作的流量百分比
	// 取值范围：1-100
	// 默认值：100（全量生效）
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 未传入时保留规则当前的预览设置
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

type ModifyCustomRuleRequest struct {
	*tchttp.BaseRequest
	
	// 编辑的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 编辑的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 编辑的规则名称
	// 入参限制：1-128个字符，不允许特殊字符
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 动作类型
	// 取值说明：1-阻断，2-人机识别（滑块），3-观察，4-重定向，5-JS校验，6-人机识别（无感验证-拦截），7-人机识别（无感验证-观察），8-语音验证码
	// 入参限制：必填，取值范围为1-8
	// 约束条件：当RuleAction为4（重定向）时，Redirect参数不能为空
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// 匹配条件数组
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 动作为重定向的时候重定向URL，默认为"/"
	Redirect *string `json:"Redirect,omitnil,omitempty" name:"Redirect"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果多个勾选那么以,串接。
	// 默认是"geoip,cc,owasp,ai,antileakage"
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 优先级，1~100的整数，数字越小，代表这条规则的执行优先级越高。
	// 默认是100
	SortId *uint64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 规则生效截止时间，0：永久生效，其它值为对应时间的时间戳。
	// 默认是0
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则来源，判断是不是小程序的
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 规则开关状态，0表示关闭，1表示开启，小程序风控规则传该值
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 拦截页面id
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	// 默认值：and
	// 入参限制：不区分大小写，仅支持and或or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 动作灰度比例，即规则命中后执行动作的流量百分比
	// 取值范围：1-100
	// 默认值：100（全量生效）
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 自定义规则预览开关
	// 枚举值：
	// 0：关闭预览
	// 1：开启预览
	// 未传入时保留规则当前的预览设置
	// 开启后仅记录规则命中并继续匹配后续规则，不执行本规则配置的防护动作。仅支持自定义规则，启用时动作灰度比例须为100；不支持精准白名单和小程序规则。仅支持CNAME接入或云原生清洗接入，启用预览前须开启规则。
	Preview *int64 `json:"Preview,omitnil,omitempty" name:"Preview"`
}

func (r *ModifyCustomRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "RuleName")
	delete(f, "RuleAction")
	delete(f, "Strategies")
	delete(f, "Edition")
	delete(f, "Redirect")
	delete(f, "Bypass")
	delete(f, "SortId")
	delete(f, "ExpireTime")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "Source")
	delete(f, "Status")
	delete(f, "PageId")
	delete(f, "LogicalOp")
	delete(f, "ActionRatio")
	delete(f, "Preview")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCustomRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCustomRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCustomRuleResponseParams `json:"Response"`
}

func (r *ModifyCustomRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomRuleStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 开关的状态，1是开启、0是关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则id
	DomainRuleIdList []*DomainRuleId `json:"DomainRuleIdList,omitnil,omitempty" name:"DomainRuleIdList"`
}

type ModifyCustomRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 开关的状态，1是开启、0是关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 规则id
	DomainRuleIdList []*DomainRuleId `json:"DomainRuleIdList,omitnil,omitempty" name:"DomainRuleIdList"`
}

func (r *ModifyCustomRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "Status")
	delete(f, "Edition")
	delete(f, "DomainRuleIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCustomRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomRuleStatusResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCustomRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCustomRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyCustomRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomWhiteRuleRequestParams struct {
	// 编辑的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 编辑的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 编辑的规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果勾选多个，则以“，”串接。
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 优先级，1~100的整数，数字越小，代表这条规则的执行优先级越高。
	SortId *uint64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 匹配条件数组
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type ModifyCustomWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 编辑的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 编辑的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 编辑的规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 放行时是否继续执行其它检查逻辑，继续执行地域封禁防护：geoip、继续执行CC策略防护：cc、继续执行WEB应用防护：owasp、继续执行AI引擎防护：ai、继续执行信息防泄漏防护：antileakage。如果勾选多个，则以“，”串接。
	Bypass *string `json:"Bypass,omitnil,omitempty" name:"Bypass"`

	// 优先级，1~100的整数，数字越小，代表这条规则的执行优先级越高。
	SortId *uint64 `json:"SortId,omitnil,omitempty" name:"SortId"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 匹配条件数组
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *ModifyCustomWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "RuleName")
	delete(f, "Bypass")
	delete(f, "SortId")
	delete(f, "ExpireTime")
	delete(f, "Strategies")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCustomWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomWhiteRuleResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCustomWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCustomWhiteRuleResponseParams `json:"Response"`
}

func (r *ModifyCustomWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomWhiteRuleStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 开关的状态，1是开启、0是关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCustomWhiteRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 开关的状态，1是开启、0是关闭
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCustomWhiteRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomWhiteRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCustomWhiteRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCustomWhiteRuleStatusResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCustomWhiteRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCustomWhiteRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyCustomWhiteRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCustomWhiteRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainIpv6StatusRequestParams struct {
	// 需要修改的域名所属的实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要修改的域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 修改域名的Ipv6开关为Status （1:开启 2:关闭）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyDomainIpv6StatusRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名所属的实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要修改的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 需要修改的域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 修改域名的Ipv6开关为Status （1:开启 2:关闭）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyDomainIpv6StatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainIpv6StatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainIpv6StatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainIpv6StatusResponseParams struct {
	// 返回的状态 （0: 操作失败 1:操作成功 2:企业版以上不支持 3:企业版以下不支持 ）
	Ipv6Status *int64 `json:"Ipv6Status,omitnil,omitempty" name:"Ipv6Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainIpv6StatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainIpv6StatusResponseParams `json:"Response"`
}

func (r *ModifyDomainIpv6StatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainIpv6StatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainPostActionRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 0-关闭投递，1-开启投递
	PostCLSAction *int64 `json:"PostCLSAction,omitnil,omitempty" name:"PostCLSAction"`

	// 0-关闭投递，1-开启投递
	PostCKafkaAction *int64 `json:"PostCKafkaAction,omitnil,omitempty" name:"PostCKafkaAction"`
}

type ModifyDomainPostActionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 0-关闭投递，1-开启投递
	PostCLSAction *int64 `json:"PostCLSAction,omitnil,omitempty" name:"PostCLSAction"`

	// 0-关闭投递，1-开启投递
	PostCKafkaAction *int64 `json:"PostCKafkaAction,omitnil,omitempty" name:"PostCKafkaAction"`
}

func (r *ModifyDomainPostActionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainPostActionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "PostCLSAction")
	delete(f, "PostCKafkaAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainPostActionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainPostActionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainPostActionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainPostActionResponseParams `json:"Response"`
}

func (r *ModifyDomainPostActionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainPostActionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainWhiteRuleRequestParams struct {
	// 需要更改的规则的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 白名单id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则的id列表
	Rules []*uint64 `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则匹配路径
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 规则匹配方法
	Function *string `json:"Function,omitnil,omitempty" name:"Function"`

	// 规则的开关状态，0表示关闭开关，1表示打开开关
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyDomainWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 需要更改的规则的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 白名单id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则的id列表
	Rules []*uint64 `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则匹配路径
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 规则匹配方法
	Function *string `json:"Function,omitnil,omitempty" name:"Function"`

	// 规则的开关状态，0表示关闭开关，1表示打开开关
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyDomainWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Id")
	delete(f, "Rules")
	delete(f, "Url")
	delete(f, "Function")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainWhiteRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainWhiteRuleResponseParams `json:"Response"`
}

func (r *ModifyDomainWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainsCLSStatusRequestParams struct {
	// 需要修改的域名列表
	Domains []*DomainURI `json:"Domains,omitnil,omitempty" name:"Domains"`

	// CLS访问日志开关，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyDomainsCLSStatusRequest struct {
	*tchttp.BaseRequest
	
	// 需要修改的域名列表
	Domains []*DomainURI `json:"Domains,omitnil,omitempty" name:"Domains"`

	// CLS访问日志开关，0表示关闭，1表示开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyDomainsCLSStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainsCLSStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domains")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainsCLSStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainsCLSStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainsCLSStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainsCLSStatusResponseParams `json:"Response"`
}

func (r *ModifyDomainsCLSStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainsCLSStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGenerateDealsRequestParams struct {
	// 计费下单入参
	Goods []*Goods `json:"Goods,omitnil,omitempty" name:"Goods"`
}

type ModifyGenerateDealsRequest struct {
	*tchttp.BaseRequest
	
	// 计费下单入参
	Goods []*Goods `json:"Goods,omitnil,omitempty" name:"Goods"`
}

func (r *ModifyGenerateDealsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGenerateDealsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Goods")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGenerateDealsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGenerateDealsResponseParams struct {
	// 计费下单响应结构体
	Data *DealData `json:"Data,omitnil,omitempty" name:"Data"`

	// 1:成功，0:失败
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 返回message
	ReturnMessage *string `json:"ReturnMessage,omitnil,omitempty" name:"ReturnMessage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGenerateDealsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGenerateDealsResponseParams `json:"Response"`
}

func (r *ModifyGenerateDealsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGenerateDealsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostFlowModeRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// WAF流量模式。
	// 0：镜像模式（默认）
	// 1：清洗模式
	FlowMode *uint64 `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type ModifyHostFlowModeRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// WAF流量模式。
	// 0：镜像模式（默认）
	// 1：清洗模式
	FlowMode *uint64 `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *ModifyHostFlowModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostFlowModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "FlowMode")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyHostFlowModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostFlowModeResponseParams struct {
	// 成功的状态码
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyHostFlowModeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyHostFlowModeResponseParams `json:"Response"`
}

func (r *ModifyHostFlowModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostFlowModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostModeRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 防护状态：
	// 10：规则观察&&AI关闭模式，11：规则观察&&AI观察模式，12：规则观察&&AI拦截模式
	// 20：规则拦截&&AI关闭模式，21：规则拦截&&AI观察模式，22：规则拦截&&AI拦截模式
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 0:修改防护模式，1:修改AI
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type ModifyHostModeRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 域名ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 防护状态：
	// 10：规则观察&&AI关闭模式，11：规则观察&&AI观察模式，12：规则观察&&AI拦截模式
	// 20：规则拦截&&AI关闭模式，21：规则拦截&&AI观察模式，22：规则拦截&&AI拦截模式
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 0:修改防护模式，1:修改AI
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *ModifyHostModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "Mode")
	delete(f, "Type")
	delete(f, "InstanceID")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyHostModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostModeResponseParams struct {
	// 操作的状态码，如果所有的资源操作成功则返回的是成功的状态码，如果有资源操作失败则需要解析Message的内容来查看哪个资源失败
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyHostModeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyHostModeResponseParams `json:"Response"`
}

func (r *ModifyHostModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostRequestParams struct {
	// <p>编辑的域名配置信息</p>
	Host *HostRecord `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>实例唯一ID</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type ModifyHostRequest struct {
	*tchttp.BaseRequest
	
	// <p>编辑的域名配置信息</p>
	Host *HostRecord `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>实例唯一ID</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *ModifyHostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Host")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyHostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostResponseParams struct {
	// <p>编辑的域名ID</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyHostResponse struct {
	*tchttp.BaseResponse
	Response *ModifyHostResponseParams `json:"Response"`
}

func (r *ModifyHostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostStatusRequestParams struct {
	// 域名状态列表
	HostsStatus []*HostStatus `json:"HostsStatus,omitnil,omitempty" name:"HostsStatus"`
}

type ModifyHostStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名状态列表
	HostsStatus []*HostStatus `json:"HostsStatus,omitnil,omitempty" name:"HostsStatus"`
}

func (r *ModifyHostStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "HostsStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyHostStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyHostStatusResponseParams struct {
	// 成功的状态码，需要JSON解码后再使用，返回的格式是{"域名":"状态"}，成功的状态码为Success，其它的为失败的状态码（yunapi定义的错误码）
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyHostStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyHostStatusResponseParams `json:"Response"`
}

func (r *ModifyHostStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyHostStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceAttackLogPostRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 攻击日志投递开关
	AttackLogPost *int64 `json:"AttackLogPost,omitnil,omitempty" name:"AttackLogPost"`
}

type ModifyInstanceAttackLogPostRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 攻击日志投递开关
	AttackLogPost *int64 `json:"AttackLogPost,omitnil,omitempty" name:"AttackLogPost"`
}

func (r *ModifyInstanceAttackLogPostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceAttackLogPostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AttackLogPost")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceAttackLogPostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceAttackLogPostResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceAttackLogPostResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceAttackLogPostResponseParams `json:"Response"`
}

func (r *ModifyInstanceAttackLogPostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceAttackLogPostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceElasticModeRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 弹性计费开关
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`
}

type ModifyInstanceElasticModeRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 弹性计费开关
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`
}

func (r *ModifyInstanceElasticModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceElasticModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Mode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceElasticModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceElasticModeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceElasticModeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceElasticModeResponseParams `json:"Response"`
}

func (r *ModifyInstanceElasticModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceElasticModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceNameRequestParams struct {
	// 新名称
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例版本，支持clb-waf、sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type ModifyInstanceNameRequest struct {
	*tchttp.BaseRequest
	
	// 新名称
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 实例版本，支持clb-waf、sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *ModifyInstanceNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceName")
	delete(f, "InstanceID")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceNameResponseParams struct {
	// 修改状态：0为成功
	ModifyCode *int64 `json:"ModifyCode,omitnil,omitempty" name:"ModifyCode"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceNameResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceNameResponseParams `json:"Response"`
}

func (r *ModifyInstanceNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceQpsLimitRequestParams struct {
	// 套餐实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// qps上限
	QpsLimit *int64 `json:"QpsLimit,omitnil,omitempty" name:"QpsLimit"`
}

type ModifyInstanceQpsLimitRequest struct {
	*tchttp.BaseRequest
	
	// 套餐实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// qps上限
	QpsLimit *int64 `json:"QpsLimit,omitnil,omitempty" name:"QpsLimit"`
}

func (r *ModifyInstanceQpsLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceQpsLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "QpsLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceQpsLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceQpsLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceQpsLimitResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceQpsLimitResponseParams `json:"Response"`
}

func (r *ModifyInstanceQpsLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceQpsLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceRenewFlagRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 续费开关
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type ModifyInstanceRenewFlagRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 续费开关
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

func (r *ModifyInstanceRenewFlagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceRenewFlagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RenewFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceRenewFlagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceRenewFlagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceRenewFlagResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceRenewFlagResponseParams `json:"Response"`
}

func (r *ModifyInstanceRenewFlagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceRenewFlagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyIpAccessControlRequestParams struct {
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// ip参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	//
	// Deprecated: ValidTS is deprecated.
	ValidTS *int64 `json:"ValidTS,omitnil,omitempty" name:"ValidTS"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 数据来源，batch表示批量防护IP黑白名单，custom或空表示单域名自定义IP黑白名单
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

type ModifyIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// ip参数列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// IP黑白名单类型，40表示白名单，42表示黑名单
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	ValidTS *int64 `json:"ValidTS,omitnil,omitempty" name:"ValidTS"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 数据来源，batch表示批量防护IP黑白名单，custom或空表示单域名自定义IP黑白名单
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 备注
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时配置详情
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`
}

func (r *ModifyIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "IpList")
	delete(f, "ActionType")
	delete(f, "RuleId")
	delete(f, "ValidTS")
	delete(f, "InstanceId")
	delete(f, "Edition")
	delete(f, "SourceType")
	delete(f, "Note")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyIpAccessControlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *ModifyIpAccessControlResponseParams `json:"Response"`
}

func (r *ModifyIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMContentRuleRequestParams struct {
	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>规则开关</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>检测范围，1：入向，2：出向，3：入向和出向</p>
	CheckType *uint64 `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>检测内容匹配</p>
	RuleItem []*RuleItem `json:"RuleItem,omitnil,omitempty" name:"RuleItem"`

	// <p>匹配条件</p>
	Options []*LLMOptionsItem `json:"Options,omitnil,omitempty" name:"Options"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>动作，观察monitor，拦截intercept</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>响应提示内容</p>
	ResponseText *string `json:"ResponseText,omitnil,omitempty" name:"ResponseText"`

	// <p>规则需要启用的SessionID</p>
	SessionApplied []*string `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// <p>规则ID，新增时填0</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>拦截页面id</p>
	PageId *uint64 `json:"PageId,omitnil,omitempty" name:"PageId"`

	// <p>检测内容and or表达式,默认为and</p>
	ContentLogicalOp *string `json:"ContentLogicalOp,omitnil,omitempty" name:"ContentLogicalOp"`

	// <p>实例id，必填项</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>代答类型：1-内置可信模型安全代答，2-自定义代答(ActionType=reply)时生效</p><p>枚举值：</p><ul><li>1： 内置可信模型安全代答</li><li>2： 自定义代答(ActionType=reply)时生效</li></ul>
	ReplyType *uint64 `json:"ReplyType,omitnil,omitempty" name:"ReplyType"`

	// <p>自定义回答模板</p>
	CustomReplyRuleId *string `json:"CustomReplyRuleId,omitnil,omitempty" name:"CustomReplyRuleId"`

	// <p>模态类型：0-文本（默认），1-图片</p><p>枚举值：</p><ul><li>0： 文本</li><li>1： 图片</li></ul>
	ModalType *uint64 `json:"ModalType,omitnil,omitempty" name:"ModalType"`

	// <p>规则类别：black-普通规则(默认)，white-白名单规则；空值按black处理。white时ActionType仅允许pass(放行)，RuleItem支持白名单匹配字段(Key: ip/geo/type/content/chat_id/user_id/tool_name/tool_args/keyword_whitelist；Op: belong/not_belong/equal/not_equal/contain/not_contain/prefix/suffix/wildcard)</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>白名单规则生效范围：多个serviceId/domain列表（Category=white时使用），表示该白名单规则同时生效于哪些域名/serviceId。黑名单规则不使用此字段。</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>加白生效模块type列表（Category=white时使用），表示该白名单规则命中后对哪些防护模块生效(放行)。取值：2-算力消耗规则，3-自定义防护规则，4-ToolCall防护，5-提示词攻击防护，6-内容合规检测，7-敏感数据检测。</p>
	AppliedModules []*uint64 `json:"AppliedModules,omitnil,omitempty" name:"AppliedModules"`

	// <p>严重程度：critical-超高危，high-高危，medium-中危(默认)，low-低危。命中该规则时攻击日志按此展示风险等级；不传或空值按medium处理。</p><p>枚举值：</p><ul><li>critical： 超高危</li><li>high： 高危</li><li>medium： 中危(默认)</li><li>low： 低危</li></ul>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`
}

type ModifyLLMContentRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>规则开关</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>检测范围，1：入向，2：出向，3：入向和出向</p>
	CheckType *uint64 `json:"CheckType,omitnil,omitempty" name:"CheckType"`

	// <p>检测内容匹配</p>
	RuleItem []*RuleItem `json:"RuleItem,omitnil,omitempty" name:"RuleItem"`

	// <p>匹配条件</p>
	Options []*LLMOptionsItem `json:"Options,omitnil,omitempty" name:"Options"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>动作，观察monitor，拦截intercept</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>响应提示内容</p>
	ResponseText *string `json:"ResponseText,omitnil,omitempty" name:"ResponseText"`

	// <p>规则需要启用的SessionID</p>
	SessionApplied []*string `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// <p>规则ID，新增时填0</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>拦截页面id</p>
	PageId *uint64 `json:"PageId,omitnil,omitempty" name:"PageId"`

	// <p>检测内容and or表达式,默认为and</p>
	ContentLogicalOp *string `json:"ContentLogicalOp,omitnil,omitempty" name:"ContentLogicalOp"`

	// <p>实例id，必填项</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>代答类型：1-内置可信模型安全代答，2-自定义代答(ActionType=reply)时生效</p><p>枚举值：</p><ul><li>1： 内置可信模型安全代答</li><li>2： 自定义代答(ActionType=reply)时生效</li></ul>
	ReplyType *uint64 `json:"ReplyType,omitnil,omitempty" name:"ReplyType"`

	// <p>自定义回答模板</p>
	CustomReplyRuleId *string `json:"CustomReplyRuleId,omitnil,omitempty" name:"CustomReplyRuleId"`

	// <p>模态类型：0-文本（默认），1-图片</p><p>枚举值：</p><ul><li>0： 文本</li><li>1： 图片</li></ul>
	ModalType *uint64 `json:"ModalType,omitnil,omitempty" name:"ModalType"`

	// <p>规则类别：black-普通规则(默认)，white-白名单规则；空值按black处理。white时ActionType仅允许pass(放行)，RuleItem支持白名单匹配字段(Key: ip/geo/type/content/chat_id/user_id/tool_name/tool_args/keyword_whitelist；Op: belong/not_belong/equal/not_equal/contain/not_contain/prefix/suffix/wildcard)</p>
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>白名单规则生效范围：多个serviceId/domain列表（Category=white时使用），表示该白名单规则同时生效于哪些域名/serviceId。黑名单规则不使用此字段。</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>加白生效模块type列表（Category=white时使用），表示该白名单规则命中后对哪些防护模块生效(放行)。取值：2-算力消耗规则，3-自定义防护规则，4-ToolCall防护，5-提示词攻击防护，6-内容合规检测，7-敏感数据检测。</p>
	AppliedModules []*uint64 `json:"AppliedModules,omitnil,omitempty" name:"AppliedModules"`

	// <p>严重程度：critical-超高危，high-高危，medium-中危(默认)，low-低危。命中该规则时攻击日志按此展示风险等级；不传或空值按medium处理。</p><p>枚举值：</p><ul><li>critical： 超高危</li><li>high： 高危</li><li>medium： 中危(默认)</li><li>low： 低危</li></ul>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`
}

func (r *ModifyLLMContentRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMContentRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Status")
	delete(f, "CheckType")
	delete(f, "RuleItem")
	delete(f, "Options")
	delete(f, "Domain")
	delete(f, "ActionType")
	delete(f, "ResponseText")
	delete(f, "SessionApplied")
	delete(f, "RuleId")
	delete(f, "PageId")
	delete(f, "ContentLogicalOp")
	delete(f, "InstanceId")
	delete(f, "ReplyType")
	delete(f, "CustomReplyRuleId")
	delete(f, "ModalType")
	delete(f, "Category")
	delete(f, "Domains")
	delete(f, "AppliedModules")
	delete(f, "RiskLevel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMContentRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMContentRuleResponseParams struct {
	// <p>操作的RuleId</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMContentRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMContentRuleResponseParams `json:"Response"`
}

func (r *ModifyLLMContentRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMContentRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMContentRuleStatusRequestParams struct {
	// <p>状态</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Id列表</p>
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type ModifyLLMContentRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>状态</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Id列表</p>
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *ModifyLLMContentRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMContentRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	delete(f, "Ids")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMContentRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMContentRuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMContentRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMContentRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyLLMContentRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMContentRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMKeywordLibraryRequestParams struct {
	// 新增的关键词库列表
	LibList []*LLMKeywordLibrary `json:"LibList,omitnil,omitempty" name:"LibList"`
}

type ModifyLLMKeywordLibraryRequest struct {
	*tchttp.BaseRequest
	
	// 新增的关键词库列表
	LibList []*LLMKeywordLibrary `json:"LibList,omitnil,omitempty" name:"LibList"`
}

func (r *ModifyLLMKeywordLibraryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMKeywordLibraryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LibList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMKeywordLibraryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMKeywordLibraryResponseParams struct {
	// 成功创建的列表id
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMKeywordLibraryResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMKeywordLibraryResponseParams `json:"Response"`
}

func (r *ModifyLLMKeywordLibraryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMKeywordLibraryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMSdkAccessRequestParams struct {
	// 要接入的应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// serviceid
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type ModifyLLMSdkAccessRequest struct {
	*tchttp.BaseRequest
	
	// 要接入的应用名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// serviceid
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

func (r *ModifyLLMSdkAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMSdkAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "InstanceId")
	delete(f, "Domain")
	delete(f, "Remark")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMSdkAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMSdkAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMSdkAccessResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMSdkAccessResponseParams `json:"Response"`
}

func (r *ModifyLLMSdkAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMSdkAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMStatusRequestParams struct {
	// <p>开关状态。true：开启，false：关闭。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>需要操作的域名或者serviceid</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>开关类型，用于指定要操作的防护模块开关。取值如下：<br>1：防护总开关，控制大模型防护功能的全局开启/关闭。<br>2：算力消耗防护规则开关，控制算力消耗限制功能的开启/关闭。<br>3：自定义防护规则开关，控制内容安全自定义规则功能的开启/关闭。<br>4：ToolCall 防护开关，控制工具调用安全检测功能的开启/关闭。<br>5：提示词攻击防护开关，控制提示词注入/越狱攻击检测功能的开启/关闭。<br>6：内容合规检测开关，控制输入输出内容合规检测功能的开启/关闭。<br>7：敏感数据检测开关，控制敏感信息泄露检测（DLP）功能的开启/关闭。<br>8：Skill 安全检测开关，控制 Skill/Plugin 调用安全检测功能的开启/关闭。<br>9：意图行为检测开关，控制用户意图识别与行为检测功能的开启/关闭。<br>10：恶意URL检测开关，控制响应中恶意链接检测功能的开启/关闭。</p>
	SwitchType *uint64 `json:"SwitchType,omitnil,omitempty" name:"SwitchType"`

	// <p>WAF 实例 ID，表示当前操作所属的 WAF 实例。可通过 DescribeInstances 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type ModifyLLMStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>开关状态。true：开启，false：关闭。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>需要操作的域名或者serviceid</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>开关类型，用于指定要操作的防护模块开关。取值如下：<br>1：防护总开关，控制大模型防护功能的全局开启/关闭。<br>2：算力消耗防护规则开关，控制算力消耗限制功能的开启/关闭。<br>3：自定义防护规则开关，控制内容安全自定义规则功能的开启/关闭。<br>4：ToolCall 防护开关，控制工具调用安全检测功能的开启/关闭。<br>5：提示词攻击防护开关，控制提示词注入/越狱攻击检测功能的开启/关闭。<br>6：内容合规检测开关，控制输入输出内容合规检测功能的开启/关闭。<br>7：敏感数据检测开关，控制敏感信息泄露检测（DLP）功能的开启/关闭。<br>8：Skill 安全检测开关，控制 Skill/Plugin 调用安全检测功能的开启/关闭。<br>9：意图行为检测开关，控制用户意图识别与行为检测功能的开启/关闭。<br>10：恶意URL检测开关，控制响应中恶意链接检测功能的开启/关闭。</p>
	SwitchType *uint64 `json:"SwitchType,omitnil,omitempty" name:"SwitchType"`

	// <p>WAF 实例 ID，表示当前操作所属的 WAF 实例。可通过 DescribeInstances 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *ModifyLLMStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	delete(f, "Domain")
	delete(f, "SwitchType")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMStatusResponseParams struct {
	// <p>操作结果，成功时返回 &quot;Success&quot;。</p>
	Res *string `json:"Res,omitnil,omitempty" name:"Res"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMStatusResponseParams `json:"Response"`
}

func (r *ModifyLLMStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafDLPRuleRequestParams struct {
	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>检测方向：1是入向，2是出向，3是入向和出向都检测</p>
	Direction *int64 `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type ModifyLLMWafDLPRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>检测方向：1是入向，2是出向，3是入向和出向都检测</p>
	Direction *int64 `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *ModifyLLMWafDLPRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafDLPRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleIds")
	delete(f, "ServiceId")
	delete(f, "RuleAction")
	delete(f, "Status")
	delete(f, "InstanceId")
	delete(f, "Direction")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMWafDLPRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafDLPRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMWafDLPRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMWafDLPRuleResponseParams `json:"Response"`
}

func (r *ModifyLLMWafDLPRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafDLPRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafProtectRuleRequestParams struct {
	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>规则动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>检测方向：1是入向，2是出向，3是入向和出向都检测</p>
	Direction *uint64 `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type ModifyLLMWafProtectRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>SDK 模式传 ServiceId（与 Domain 二选一）</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>规则动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>检测方向：1是入向，2是出向，3是入向和出向都检测</p>
	Direction *uint64 `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>域名模式传 Domain（与 ServiceId 二选一）</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *ModifyLLMWafProtectRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafProtectRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleIds")
	delete(f, "ServiceId")
	delete(f, "RuleAction")
	delete(f, "Status")
	delete(f, "InstanceId")
	delete(f, "Direction")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMWafProtectRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafProtectRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMWafProtectRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMWafProtectRuleResponseParams `json:"Response"`
}

func (r *ModifyLLMWafProtectRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafProtectRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafToolCallRuleRequestParams struct {
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>规则动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type ModifyLLMWafToolCallRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>要修改的规则id列表</p>
	RuleIds []*string `json:"RuleIds,omitnil,omitempty" name:"RuleIds"`

	// <p>规则动作</p>
	RuleAction *string `json:"RuleAction,omitnil,omitempty" name:"RuleAction"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *ModifyLLMWafToolCallRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafToolCallRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "RuleIds")
	delete(f, "RuleAction")
	delete(f, "Status")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLLMWafToolCallRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLLMWafToolCallRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLLMWafToolCallRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLLMWafToolCallRuleResponseParams `json:"Response"`
}

func (r *ModifyLLMWafToolCallRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLLMWafToolCallRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModuleStatusRequestParams struct {
	// <p>需要设置的domain</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Web 安全模块开关，0或1</p>
	WebSecurity *uint64 `json:"WebSecurity,omitnil,omitempty" name:"WebSecurity"`

	// <p>访问控制模块开关，0或者1</p>
	AccessControl *uint64 `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>CC模块开关，0或者1</p>
	CcProtection *uint64 `json:"CcProtection,omitnil,omitempty" name:"CcProtection"`

	// <p>API安全模块开关，0或者1</p>
	ApiProtection *uint64 `json:"ApiProtection,omitnil,omitempty" name:"ApiProtection"`

	// <p>API安全检测开关，0关闭1开启</p>
	ApiDetect *uint64 `json:"ApiDetect,omitnil,omitempty" name:"ApiDetect"`

	// <p>防篡改模块开关，0或者1</p>
	AntiTamper *uint64 `json:"AntiTamper,omitnil,omitempty" name:"AntiTamper"`

	// <p>防泄漏模块开关，0或者1</p>
	AntiLeakage *uint64 `json:"AntiLeakage,omitnil,omitempty" name:"AntiLeakage"`

	// <p>限流模块开关，0或1</p>
	RateLimit *uint64 `json:"RateLimit,omitnil,omitempty" name:"RateLimit"`

	// <p>gzip 开关</p>
	GzipAnalysis *uint64 `json:"GzipAnalysis,omitnil,omitempty" name:"GzipAnalysis"`
}

type ModifyModuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要设置的domain</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Web 安全模块开关，0或1</p>
	WebSecurity *uint64 `json:"WebSecurity,omitnil,omitempty" name:"WebSecurity"`

	// <p>访问控制模块开关，0或者1</p>
	AccessControl *uint64 `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>CC模块开关，0或者1</p>
	CcProtection *uint64 `json:"CcProtection,omitnil,omitempty" name:"CcProtection"`

	// <p>API安全模块开关，0或者1</p>
	ApiProtection *uint64 `json:"ApiProtection,omitnil,omitempty" name:"ApiProtection"`

	// <p>API安全检测开关，0关闭1开启</p>
	ApiDetect *uint64 `json:"ApiDetect,omitnil,omitempty" name:"ApiDetect"`

	// <p>防篡改模块开关，0或者1</p>
	AntiTamper *uint64 `json:"AntiTamper,omitnil,omitempty" name:"AntiTamper"`

	// <p>防泄漏模块开关，0或者1</p>
	AntiLeakage *uint64 `json:"AntiLeakage,omitnil,omitempty" name:"AntiLeakage"`

	// <p>限流模块开关，0或1</p>
	RateLimit *uint64 `json:"RateLimit,omitnil,omitempty" name:"RateLimit"`

	// <p>gzip 开关</p>
	GzipAnalysis *uint64 `json:"GzipAnalysis,omitnil,omitempty" name:"GzipAnalysis"`
}

func (r *ModifyModuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "WebSecurity")
	delete(f, "AccessControl")
	delete(f, "CcProtection")
	delete(f, "ApiProtection")
	delete(f, "ApiDetect")
	delete(f, "AntiTamper")
	delete(f, "AntiLeakage")
	delete(f, "RateLimit")
	delete(f, "GzipAnalysis")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyModuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyModuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyModuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyModuleStatusResponseParams `json:"Response"`
}

func (r *ModifyModuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyModuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectRequestParams struct {
	// <p>修改对象标识</p>
	ObjectId *string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// <p>改动作类型:Status修改开关，InstanceId绑定实例, Proxy设置代理状态</p>
	OpType *string `json:"OpType,omitnil,omitempty" name:"OpType"`

	// <p>新的Waf开关状态，如果和已有状态相同认为修改成功。状态可以为0或1</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>新的实例ID，如果和已绑定的实例相同认为修改成功</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启代理，0:不开启,1:以XFF的第一个IP地址作为客户端IP,2:以remote_addr作为客户端IP,3:从指定的头部字段获取客户端IP，字段通过IpHeaders字段给出(OpType为Status或Proxy时，该值有效)</p>
	Proxy *uint64 `json:"Proxy,omitnil,omitempty" name:"Proxy"`

	// <p>IsCdn=3时，需要填此参数，表示自定义header(OpType为Status或Proxy时，该值有效)</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>对象所属集团成员appid</p>
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// <p>对象所属集团成员uin</p>
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ModifyObjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>修改对象标识</p>
	ObjectId *string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// <p>改动作类型:Status修改开关，InstanceId绑定实例, Proxy设置代理状态</p>
	OpType *string `json:"OpType,omitnil,omitempty" name:"OpType"`

	// <p>新的Waf开关状态，如果和已有状态相同认为修改成功。状态可以为0或1</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>新的实例ID，如果和已绑定的实例相同认为修改成功</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否开启代理，0:不开启,1:以XFF的第一个IP地址作为客户端IP,2:以remote_addr作为客户端IP,3:从指定的头部字段获取客户端IP，字段通过IpHeaders字段给出(OpType为Status或Proxy时，该值有效)</p>
	Proxy *uint64 `json:"Proxy,omitnil,omitempty" name:"Proxy"`

	// <p>IsCdn=3时，需要填此参数，表示自定义header(OpType为Status或Proxy时，该值有效)</p>
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// <p>对象所属集团成员appid</p>
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// <p>对象所属集团成员uin</p>
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// <p>标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *ModifyObjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ObjectId")
	delete(f, "OpType")
	delete(f, "Status")
	delete(f, "InstanceId")
	delete(f, "Proxy")
	delete(f, "IpHeaders")
	delete(f, "MemberAppId")
	delete(f, "MemberUin")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjectResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjectResponseParams `json:"Response"`
}

func (r *ModifyObjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectsRequestParams struct {
	// 修改对象标识
	ObjectId []*string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// 改动作类型:InstanceId绑定实例；UnbindInstance解绑实例。
	OpType *string `json:"OpType,omitnil,omitempty" name:"OpType"`

	// 新的实例ID，如果和已绑定的实例相同认为修改成功
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 对象列表，仅跨账号接入使用
	Objects []*Object `json:"Objects,omitnil,omitempty" name:"Objects"`
}

type ModifyObjectsRequest struct {
	*tchttp.BaseRequest
	
	// 修改对象标识
	ObjectId []*string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// 改动作类型:InstanceId绑定实例；UnbindInstance解绑实例。
	OpType *string `json:"OpType,omitnil,omitempty" name:"OpType"`

	// 新的实例ID，如果和已绑定的实例相同认为修改成功
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 对象列表，仅跨账号接入使用
	Objects []*Object `json:"Objects,omitnil,omitempty" name:"Objects"`
}

func (r *ModifyObjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ObjectId")
	delete(f, "OpType")
	delete(f, "InstanceId")
	delete(f, "Objects")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyObjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyObjectsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyObjectsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyObjectsResponseParams `json:"Response"`
}

func (r *ModifyObjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyObjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspDomainUpdateStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 新规则状态，0为关闭，1为开启，2为仅观察
	UpdateStatus *int64 `json:"UpdateStatus,omitnil,omitempty" name:"UpdateStatus"`
}

type ModifyOwaspDomainUpdateStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 新规则状态，0为关闭，1为开启，2为仅观察
	UpdateStatus *int64 `json:"UpdateStatus,omitnil,omitempty" name:"UpdateStatus"`
}

func (r *ModifyOwaspDomainUpdateStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspDomainUpdateStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "UpdateStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspDomainUpdateStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspDomainUpdateStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspDomainUpdateStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspDomainUpdateStatusResponseParams `json:"Response"`
}

func (r *ModifyOwaspDomainUpdateStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspDomainUpdateStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则开关，0：关闭、1：开启、2：只观察
	RuleStatus *int64 `json:"RuleStatus,omitnil,omitempty" name:"RuleStatus"`

	// 是否全选
	SelectAll *bool `json:"SelectAll,omitnil,omitempty" name:"SelectAll"`

	// 规则ID列表
	RuleIDs []*string `json:"RuleIDs,omitnil,omitempty" name:"RuleIDs"`

	// 如果反转需要传入类型
	TypeId *uint64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// 修改原因 0：无(兼容记录为空) 1：业务自身特性误报避免 2：规则误报上报 3：核心业务规则灰度 4：其它
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type ModifyOwaspRuleStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则开关，0：关闭、1：开启、2：只观察
	RuleStatus *int64 `json:"RuleStatus,omitnil,omitempty" name:"RuleStatus"`

	// 是否全选
	SelectAll *bool `json:"SelectAll,omitnil,omitempty" name:"SelectAll"`

	// 规则ID列表
	RuleIDs []*string `json:"RuleIDs,omitnil,omitempty" name:"RuleIDs"`

	// 如果反转需要传入类型
	TypeId *uint64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// 修改原因 0：无(兼容记录为空) 1：业务自身特性误报避免 2：规则误报上报 3：核心业务规则灰度 4：其它
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

func (r *ModifyOwaspRuleStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "RuleStatus")
	delete(f, "SelectAll")
	delete(f, "RuleIDs")
	delete(f, "TypeId")
	delete(f, "Reason")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspRuleStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspRuleStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspRuleStatusResponseParams `json:"Response"`
}

func (r *ModifyOwaspRuleStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeActionRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则类型的防护模式，0：观察、1：拦截
	RuleTypeAction *int64 `json:"RuleTypeAction,omitnil,omitempty" name:"RuleTypeAction"`
}

type ModifyOwaspRuleTypeActionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则类型的防护模式，0：观察、1：拦截
	RuleTypeAction *int64 `json:"RuleTypeAction,omitnil,omitempty" name:"RuleTypeAction"`
}

func (r *ModifyOwaspRuleTypeActionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeActionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "TypeIDs")
	delete(f, "RuleTypeAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspRuleTypeActionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeActionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspRuleTypeActionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspRuleTypeActionResponseParams `json:"Response"`
}

func (r *ModifyOwaspRuleTypeActionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeActionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeLevelRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则的防护等级，100：宽松、200：正常、300：严格、400：超严格
	RuleTypeLevel *int64 `json:"RuleTypeLevel,omitnil,omitempty" name:"RuleTypeLevel"`
}

type ModifyOwaspRuleTypeLevelRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则的防护等级，100：宽松、200：正常、300：严格、400：超严格
	RuleTypeLevel *int64 `json:"RuleTypeLevel,omitnil,omitempty" name:"RuleTypeLevel"`
}

func (r *ModifyOwaspRuleTypeLevelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeLevelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "TypeIDs")
	delete(f, "RuleTypeLevel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspRuleTypeLevelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeLevelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspRuleTypeLevelResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspRuleTypeLevelResponseParams `json:"Response"`
}

func (r *ModifyOwaspRuleTypeLevelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeLevelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则类型的开关状态，0：关闭、1：开启
	RuleTypeStatus *int64 `json:"RuleTypeStatus,omitnil,omitempty" name:"RuleTypeStatus"`
}

type ModifyOwaspRuleTypeStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID列表
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 规则类型的开关状态，0：关闭、1：开启
	RuleTypeStatus *int64 `json:"RuleTypeStatus,omitnil,omitempty" name:"RuleTypeStatus"`
}

func (r *ModifyOwaspRuleTypeStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "TypeIDs")
	delete(f, "RuleTypeStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspRuleTypeStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspRuleTypeStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspRuleTypeStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspRuleTypeStatusResponseParams `json:"Response"`
}

func (r *ModifyOwaspRuleTypeStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspRuleTypeStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspWhiteRuleRequestParams struct {
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则匹配策略列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 加白的类型，0:按照特定规则ID加白, 1:按照规则类型加白
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则状态，0：关闭、1：开启，默认为开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type ModifyOwaspWhiteRuleRequest struct {
	*tchttp.BaseRequest
	
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则匹配策略列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 加白的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 加白的类型，0:按照特定规则ID加白, 1:按照规则类型加白
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则执行的方式，TimedJob为定时执行，CronJob为周期执行
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 如果没有设置JobDateTime字段则用此字段，0表示永久生效，其它表示定时生效的截止时间（单位为秒）
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 规则状态，0：关闭、1：开启，默认为开启
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

func (r *ModifyOwaspWhiteRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspWhiteRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Name")
	delete(f, "Domain")
	delete(f, "Strategies")
	delete(f, "Ids")
	delete(f, "Type")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "ExpireTime")
	delete(f, "Status")
	delete(f, "LogicalOp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOwaspWhiteRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOwaspWhiteRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOwaspWhiteRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOwaspWhiteRuleResponseParams `json:"Response"`
}

func (r *ModifyOwaspWhiteRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOwaspWhiteRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectGroupRequestParams struct {
	// 防护对象组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 防护对象组ID
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 防护对象组备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 防护对象组的应用范围
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

type ModifyProtectGroupRequest struct {
	*tchttp.BaseRequest
	
	// 防护对象组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 防护对象组ID
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 防护对象组备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 防护对象组的应用范围
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

func (r *ModifyProtectGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "GroupId")
	delete(f, "Remark")
	delete(f, "Domains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectGroupResponseParams struct {
	// 防护对象组的ID
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectGroupResponseParams `json:"Response"`
}

func (r *ModifyProtectGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionLevelRequestParams struct {
	// 客户域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护等级,100,200,300
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`
}

type ModifyProtectionLevelRequest struct {
	*tchttp.BaseRequest
	
	// 客户域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护等级,100,200,300
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`
}

func (r *ModifyProtectionLevelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionLevelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Level")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionLevelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionLevelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionLevelResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionLevelResponseParams `json:"Response"`
}

func (r *ModifyProtectionLevelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionLevelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1：开启WAF开关，0：关闭WAF开关
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type ModifyProtectionStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1：开启WAF开关，0：关闭WAF开关
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *ModifyProtectionStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Status")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionStatusResponseParams `json:"Response"`
}

func (r *ModifyProtectionStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySpartaProtectionModeRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护状态：
	// 10：规则观察&&AI关闭模式，11：规则观察&&AI观察模式，12：规则观察&&AI拦截模式
	// 20：规则拦截&&AI关闭模式，21：规则拦截&&AI观察模式，22：规则拦截&&AI拦截模式
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 0是修改规则引擎状态，1是修改AI的状态
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type ModifySpartaProtectionModeRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护状态：
	// 10：规则观察&&AI关闭模式，11：规则观察&&AI观察模式，12：规则观察&&AI拦截模式
	// 20：规则拦截&&AI关闭模式，21：规则拦截&&AI观察模式，22：规则拦截&&AI拦截模式
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// WAF的版本，clb-waf代表负载均衡WAF、sparta-waf代表SaaS WAF，默认是sparta-waf。
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 0是修改规则引擎状态，1是修改AI的状态
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *ModifySpartaProtectionModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySpartaProtectionModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Mode")
	delete(f, "Edition")
	delete(f, "Type")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySpartaProtectionModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySpartaProtectionModeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySpartaProtectionModeResponse struct {
	*tchttp.BaseResponse
	Response *ModifySpartaProtectionModeResponseParams `json:"Response"`
}

func (r *ModifySpartaProtectionModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySpartaProtectionModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySpartaProtectionRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 必填项。域名唯一ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 必填项。域名所属实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 证书类型。0：仅配置HTTP监听端口，没有证书1：证书来源为自有证书2：证书来源为托管证书
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// CertType为1时，需要填充此参数，表示自有证书的证书链
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// CertType为1时，需要填充此参数，表示自有证书的私钥
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	SSLId *string `json:"SSLId,omitnil,omitempty" name:"SSLId"`

	// waf前是否部署有七层代理服务。0：没有部署代理服务1：有部署代理服务，waf将使用XFF获取客户端IP2：有部署代理服务，waf将使用remote_addr获取客户端IP3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP
	IsCdn *int64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// 服务配置有HTTPS端口时，HTTPS的回源协议。
	// http：使用http协议回源，和HttpsUpstreamPort配合使用
	// https：使用https协议回源
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// HTTPS回源端口,仅UpstreamScheme为http时需要填当前字段
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// 是否开启HTTP强制跳转到HTTPS。0：不强制跳转1：开启强制跳转
	HttpsRewrite *uint64 `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// 回源类型。0：通过IP回源1：通过域名回源
	UpstreamType *int64 `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 域名回源时的回源域名。UpstreamType为1时，需要填充此字段
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// IP回源时的回源IP列表。UpstreamType为0时，需要填充此字段
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// 是否开启HTTP2，需要开启HTTPS协议支持。0：关闭1：开启
	IsHttp2 *int64 `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// 是否开启WebSocket支持。0：关闭1：开启
	IsWebsocket *int64 `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// 回源负载均衡策略。0：轮询1：IP hash2：加权轮询
	LoadBalance *int64 `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// 是否开启灰度，0表示不开启灰度。
	//
	// Deprecated: IsGray is deprecated.
	IsGray *int64 `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// 域名所属实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 端口信息，可通过DescribeDomains接口获取具体参数信息。
	Ports []*SpartaProtectionPort `json:"Ports,omitnil,omitempty" name:"Ports"`

	// 是否开启长连接。0： 短连接1： 长连接
	IsKeepAlive *string `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// 目前填0即可。anycast IP类型开关： 0 普通IP 1 Anycast IP
	//
	// Deprecated: Anycast is deprecated.
	Anycast *int64 `json:"Anycast,omitnil,omitempty" name:"Anycast"`

	// 回源IP列表各IP的权重，和SrcList一一对应。当且仅当UpstreamType为0，并且SrcList有多个IP，并且LoadBalance为2时需要填写，否则填 []
	Weights []*int64 `json:"Weights,omitnil,omitempty" name:"Weights"`

	// 是否开启主动健康检测。0：不开启1：开启
	ActiveCheck *int64 `json:"ActiveCheck,omitnil,omitempty" name:"ActiveCheck"`

	// TLS版本信息
	TLSVersion *int64 `json:"TLSVersion,omitnil,omitempty" name:"TLSVersion"`

	// 加密套件信息
	Ciphers []*int64 `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// 加密套件模板。0：不支持选择，使用默认模板  1：通用型模板 2：安全型模板3：自定义模板
	CipherTemplate *int64 `json:"CipherTemplate,omitnil,omitempty" name:"CipherTemplate"`

	// WAF与源站的连接超时时间，默认10s。
	ProxyConnectTimeout *int64 `json:"ProxyConnectTimeout,omitnil,omitempty" name:"ProxyConnectTimeout"`

	// WAF与源站的读超时时间，默认300s。
	ProxyReadTimeout *int64 `json:"ProxyReadTimeout,omitnil,omitempty" name:"ProxyReadTimeout"`

	// WAF与源站的写超时时间，默认300s。
	ProxySendTimeout *int64 `json:"ProxySendTimeout,omitnil,omitempty" name:"ProxySendTimeout"`

	// WAF回源时的SNI类型。
	// 0：关闭SNI，不配置client_hello中的server_name
	// 1：开启SNI，client_hello中的server_name为防护域名
	// 2：开启SNI，SNI为域名回源时的源站域名
	// 3：开启SNI，SNI为自定义域名
	SniType *int64 `json:"SniType,omitnil,omitempty" name:"SniType"`

	// SniType为3时，需要填此参数，表示自定义的SNI；
	SniHost *string `json:"SniHost,omitnil,omitempty" name:"SniHost"`

	// IsCdn=3时，需要填此参数，表示自定义header
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// 是否开启XFF重置。0：关闭1：开启
	XFFReset *int64 `json:"XFFReset,omitnil,omitempty" name:"XFFReset"`

	// 域名备注信息
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 自定义回源Host。默认为空字符串，表示使用防护域名作为回源Host。
	UpstreamHost *string `json:"UpstreamHost,omitnil,omitempty" name:"UpstreamHost"`

	// 是否开启缓存。 0：关闭 1：开启
	ProxyBuffer *int64 `json:"ProxyBuffer,omitnil,omitempty" name:"ProxyBuffer"`

	// 是否开启拨测。 0: 禁用拨测 1: 启用拨测。默认启用拨测
	ProbeStatus *int64 `json:"ProbeStatus,omitnil,omitempty" name:"ProbeStatus"`

	// 国密选项。0：不开启国密 1：在原有TLS选项的基础上追加支持国密 2：开启国密并仅支持国密客户端访问
	GmType *int64 `json:"GmType,omitnil,omitempty" name:"GmType"`

	// 国密证书类型。0：无国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的证书链
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的私钥
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`

	// 回源策略。
	// 枚举值：
	// 0：负载均衡回源（默认值）
	// 1：分流回源
	// 2：五元组精准回源，每个服务端口通过 UpstreamIps 单独配置回源 IP。仅高级版及以上可用，且仅支持 IP 回源
	UpstreamPolicy *int64 `json:"UpstreamPolicy,omitnil,omitempty" name:"UpstreamPolicy"`

	// 分流回源时生效，分流回源的规则。
	UpstreamRules []*UpstreamRule `json:"UpstreamRules,omitnil,omitempty" name:"UpstreamRules"`

	// 业务场景。0：默认值，表示常规业务场景 1：大模型业务场景
	UseCase *int64 `json:"UseCase,omitnil,omitempty" name:"UseCase"`

	// gzip开关。0：关闭 1：默认值，打开
	Gzip *int64 `json:"Gzip,omitnil,omitempty" name:"Gzip"`
}

type ModifySpartaProtectionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 必填项。域名唯一ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// 必填项。域名所属实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 证书类型。0：仅配置HTTP监听端口，没有证书1：证书来源为自有证书2：证书来源为托管证书
	CertType *int64 `json:"CertType,omitnil,omitempty" name:"CertType"`

	// CertType为1时，需要填充此参数，表示自有证书的证书链
	Cert *string `json:"Cert,omitnil,omitempty" name:"Cert"`

	// CertType为1时，需要填充此参数，表示自有证书的私钥
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// CertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	SSLId *string `json:"SSLId,omitnil,omitempty" name:"SSLId"`

	// waf前是否部署有七层代理服务。0：没有部署代理服务1：有部署代理服务，waf将使用XFF获取客户端IP2：有部署代理服务，waf将使用remote_addr获取客户端IP3：有部署代理服务，waf将使用ip_headers中的自定义header获取客户端IP
	IsCdn *int64 `json:"IsCdn,omitnil,omitempty" name:"IsCdn"`

	// 服务配置有HTTPS端口时，HTTPS的回源协议。
	// http：使用http协议回源，和HttpsUpstreamPort配合使用
	// https：使用https协议回源
	UpstreamScheme *string `json:"UpstreamScheme,omitnil,omitempty" name:"UpstreamScheme"`

	// HTTPS回源端口,仅UpstreamScheme为http时需要填当前字段
	HttpsUpstreamPort *string `json:"HttpsUpstreamPort,omitnil,omitempty" name:"HttpsUpstreamPort"`

	// 是否开启HTTP强制跳转到HTTPS。0：不强制跳转1：开启强制跳转
	HttpsRewrite *uint64 `json:"HttpsRewrite,omitnil,omitempty" name:"HttpsRewrite"`

	// 回源类型。0：通过IP回源1：通过域名回源
	UpstreamType *int64 `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 域名回源时的回源域名。UpstreamType为1时，需要填充此字段
	UpstreamDomain *string `json:"UpstreamDomain,omitnil,omitempty" name:"UpstreamDomain"`

	// IP回源时的回源IP列表。UpstreamType为0时，需要填充此字段
	SrcList []*string `json:"SrcList,omitnil,omitempty" name:"SrcList"`

	// 是否开启HTTP2，需要开启HTTPS协议支持。0：关闭1：开启
	IsHttp2 *int64 `json:"IsHttp2,omitnil,omitempty" name:"IsHttp2"`

	// 是否开启WebSocket支持。0：关闭1：开启
	IsWebsocket *int64 `json:"IsWebsocket,omitnil,omitempty" name:"IsWebsocket"`

	// 回源负载均衡策略。0：轮询1：IP hash2：加权轮询
	LoadBalance *int64 `json:"LoadBalance,omitnil,omitempty" name:"LoadBalance"`

	// 是否开启灰度，0表示不开启灰度。
	IsGray *int64 `json:"IsGray,omitnil,omitempty" name:"IsGray"`

	// 域名所属实例类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 端口信息，可通过DescribeDomains接口获取具体参数信息。
	Ports []*SpartaProtectionPort `json:"Ports,omitnil,omitempty" name:"Ports"`

	// 是否开启长连接。0： 短连接1： 长连接
	IsKeepAlive *string `json:"IsKeepAlive,omitnil,omitempty" name:"IsKeepAlive"`

	// 目前填0即可。anycast IP类型开关： 0 普通IP 1 Anycast IP
	Anycast *int64 `json:"Anycast,omitnil,omitempty" name:"Anycast"`

	// 回源IP列表各IP的权重，和SrcList一一对应。当且仅当UpstreamType为0，并且SrcList有多个IP，并且LoadBalance为2时需要填写，否则填 []
	Weights []*int64 `json:"Weights,omitnil,omitempty" name:"Weights"`

	// 是否开启主动健康检测。0：不开启1：开启
	ActiveCheck *int64 `json:"ActiveCheck,omitnil,omitempty" name:"ActiveCheck"`

	// TLS版本信息
	TLSVersion *int64 `json:"TLSVersion,omitnil,omitempty" name:"TLSVersion"`

	// 加密套件信息
	Ciphers []*int64 `json:"Ciphers,omitnil,omitempty" name:"Ciphers"`

	// 加密套件模板。0：不支持选择，使用默认模板  1：通用型模板 2：安全型模板3：自定义模板
	CipherTemplate *int64 `json:"CipherTemplate,omitnil,omitempty" name:"CipherTemplate"`

	// WAF与源站的连接超时时间，默认10s。
	ProxyConnectTimeout *int64 `json:"ProxyConnectTimeout,omitnil,omitempty" name:"ProxyConnectTimeout"`

	// WAF与源站的读超时时间，默认300s。
	ProxyReadTimeout *int64 `json:"ProxyReadTimeout,omitnil,omitempty" name:"ProxyReadTimeout"`

	// WAF与源站的写超时时间，默认300s。
	ProxySendTimeout *int64 `json:"ProxySendTimeout,omitnil,omitempty" name:"ProxySendTimeout"`

	// WAF回源时的SNI类型。
	// 0：关闭SNI，不配置client_hello中的server_name
	// 1：开启SNI，client_hello中的server_name为防护域名
	// 2：开启SNI，SNI为域名回源时的源站域名
	// 3：开启SNI，SNI为自定义域名
	SniType *int64 `json:"SniType,omitnil,omitempty" name:"SniType"`

	// SniType为3时，需要填此参数，表示自定义的SNI；
	SniHost *string `json:"SniHost,omitnil,omitempty" name:"SniHost"`

	// IsCdn=3时，需要填此参数，表示自定义header
	IpHeaders []*string `json:"IpHeaders,omitnil,omitempty" name:"IpHeaders"`

	// 是否开启XFF重置。0：关闭1：开启
	XFFReset *int64 `json:"XFFReset,omitnil,omitempty" name:"XFFReset"`

	// 域名备注信息
	Note *string `json:"Note,omitnil,omitempty" name:"Note"`

	// 自定义回源Host。默认为空字符串，表示使用防护域名作为回源Host。
	UpstreamHost *string `json:"UpstreamHost,omitnil,omitempty" name:"UpstreamHost"`

	// 是否开启缓存。 0：关闭 1：开启
	ProxyBuffer *int64 `json:"ProxyBuffer,omitnil,omitempty" name:"ProxyBuffer"`

	// 是否开启拨测。 0: 禁用拨测 1: 启用拨测。默认启用拨测
	ProbeStatus *int64 `json:"ProbeStatus,omitnil,omitempty" name:"ProbeStatus"`

	// 国密选项。0：不开启国密 1：在原有TLS选项的基础上追加支持国密 2：开启国密并仅支持国密客户端访问
	GmType *int64 `json:"GmType,omitnil,omitempty" name:"GmType"`

	// 国密证书类型。0：无国密证书 1：证书来源为自有国密证书 2：证书来源为托管国密证书
	GmCertType *int64 `json:"GmCertType,omitnil,omitempty" name:"GmCertType"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的证书链
	GmCert *string `json:"GmCert,omitnil,omitempty" name:"GmCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的私钥
	GmPrivateKey *string `json:"GmPrivateKey,omitnil,omitempty" name:"GmPrivateKey"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书
	GmEncCert *string `json:"GmEncCert,omitnil,omitempty" name:"GmEncCert"`

	// GmCertType为1时，需要填充此参数，表示自有国密证书的加密证书的私钥
	GmEncPrivateKey *string `json:"GmEncPrivateKey,omitnil,omitempty" name:"GmEncPrivateKey"`

	// GmCertType为2时，需要填充此参数，表示腾讯云SSL平台托管的证书id
	GmSSLId *string `json:"GmSSLId,omitnil,omitempty" name:"GmSSLId"`

	// 回源策略。
	// 枚举值：
	// 0：负载均衡回源（默认值）
	// 1：分流回源
	// 2：五元组精准回源，每个服务端口通过 UpstreamIps 单独配置回源 IP。仅高级版及以上可用，且仅支持 IP 回源
	UpstreamPolicy *int64 `json:"UpstreamPolicy,omitnil,omitempty" name:"UpstreamPolicy"`

	// 分流回源时生效，分流回源的规则。
	UpstreamRules []*UpstreamRule `json:"UpstreamRules,omitnil,omitempty" name:"UpstreamRules"`

	// 业务场景。0：默认值，表示常规业务场景 1：大模型业务场景
	UseCase *int64 `json:"UseCase,omitnil,omitempty" name:"UseCase"`

	// gzip开关。0：关闭 1：默认值，打开
	Gzip *int64 `json:"Gzip,omitnil,omitempty" name:"Gzip"`
}

func (r *ModifySpartaProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySpartaProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "DomainId")
	delete(f, "InstanceID")
	delete(f, "CertType")
	delete(f, "Cert")
	delete(f, "PrivateKey")
	delete(f, "SSLId")
	delete(f, "IsCdn")
	delete(f, "UpstreamScheme")
	delete(f, "HttpsUpstreamPort")
	delete(f, "HttpsRewrite")
	delete(f, "UpstreamType")
	delete(f, "UpstreamDomain")
	delete(f, "SrcList")
	delete(f, "IsHttp2")
	delete(f, "IsWebsocket")
	delete(f, "LoadBalance")
	delete(f, "IsGray")
	delete(f, "Edition")
	delete(f, "Ports")
	delete(f, "IsKeepAlive")
	delete(f, "Anycast")
	delete(f, "Weights")
	delete(f, "ActiveCheck")
	delete(f, "TLSVersion")
	delete(f, "Ciphers")
	delete(f, "CipherTemplate")
	delete(f, "ProxyConnectTimeout")
	delete(f, "ProxyReadTimeout")
	delete(f, "ProxySendTimeout")
	delete(f, "SniType")
	delete(f, "SniHost")
	delete(f, "IpHeaders")
	delete(f, "XFFReset")
	delete(f, "Note")
	delete(f, "UpstreamHost")
	delete(f, "ProxyBuffer")
	delete(f, "ProbeStatus")
	delete(f, "GmType")
	delete(f, "GmCertType")
	delete(f, "GmCert")
	delete(f, "GmPrivateKey")
	delete(f, "GmEncCert")
	delete(f, "GmEncPrivateKey")
	delete(f, "GmSSLId")
	delete(f, "UpstreamPolicy")
	delete(f, "UpstreamRules")
	delete(f, "UseCase")
	delete(f, "Gzip")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySpartaProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySpartaProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySpartaProtectionResponse struct {
	*tchttp.BaseResponse
	Response *ModifySpartaProtectionResponseParams `json:"Response"`
}

func (r *ModifySpartaProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySpartaProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserLevelRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护规则等级 300=standard，400=extended
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`
}

type ModifyUserLevelRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护规则等级 300=standard，400=extended
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`
}

func (r *ModifyUserLevelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserLevelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Level")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserLevelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserLevelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserLevelResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserLevelResponseParams `json:"Response"`
}

func (r *ModifyUserLevelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserLevelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureClassRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID
	TypeID *string `json:"TypeID,omitnil,omitempty" name:"TypeID"`

	// 规则类型状态，0:关闭，1:开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyUserSignatureClassRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则类型ID
	TypeID *string `json:"TypeID,omitnil,omitempty" name:"TypeID"`

	// 规则类型状态，0:关闭，1:开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyUserSignatureClassRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureClassRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "TypeID")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserSignatureClassRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureClassResponseParams struct {
	// 规则类型ID
	TypeID *string `json:"TypeID,omitnil,omitempty" name:"TypeID"`

	// 规则类型状态，0：关闭，1：开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserSignatureClassResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserSignatureClassResponseParams `json:"Response"`
}

func (r *ModifyUserSignatureClassResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureClassResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 主类id
	MainClassID *string `json:"MainClassID,omitnil,omitempty" name:"MainClassID"`

	// 主类开关0=关闭，1=开启，2=只告警
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 下发修改的规则列表
	RuleID []*ReqUserRule `json:"RuleID,omitnil,omitempty" name:"RuleID"`
}

type ModifyUserSignatureRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 主类id
	MainClassID *string `json:"MainClassID,omitnil,omitempty" name:"MainClassID"`

	// 主类开关0=关闭，1=开启，2=只告警
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 下发修改的规则列表
	RuleID []*ReqUserRule `json:"RuleID,omitnil,omitempty" name:"RuleID"`
}

func (r *ModifyUserSignatureRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "MainClassID")
	delete(f, "Status")
	delete(f, "RuleID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserSignatureRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserSignatureRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserSignatureRuleResponseParams `json:"Response"`
}

func (r *ModifyUserSignatureRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureRuleV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 主类id
	MainClassID *string `json:"MainClassID,omitnil,omitempty" name:"MainClassID"`

	// 主类开关0=关闭，1=开启，2=只告警
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 下发修改的规则列表
	RuleID []*ReqUserRule `json:"RuleID,omitnil,omitempty" name:"RuleID"`
}

type ModifyUserSignatureRuleV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 主类id
	MainClassID *string `json:"MainClassID,omitnil,omitempty" name:"MainClassID"`

	// 主类开关0=关闭，1=开启，2=只告警
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 下发修改的规则列表
	RuleID []*ReqUserRule `json:"RuleID,omitnil,omitempty" name:"RuleID"`
}

func (r *ModifyUserSignatureRuleV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureRuleV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "MainClassID")
	delete(f, "Status")
	delete(f, "RuleID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserSignatureRuleV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserSignatureRuleV2ResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserSignatureRuleV2Response struct {
	*tchttp.BaseResponse
	Response *ModifyUserSignatureRuleV2ResponseParams `json:"Response"`
}

func (r *ModifyUserSignatureRuleV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserSignatureRuleV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWafAutoDenyRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 触发IP封禁的攻击次数阈值，范围为2~100次
	AttackThreshold *int64 `json:"AttackThreshold,omitnil,omitempty" name:"AttackThreshold"`

	// IP封禁统计时间，范围为1-60分钟
	TimeThreshold *int64 `json:"TimeThreshold,omitnil,omitempty" name:"TimeThreshold"`

	// 触发IP封禁后的封禁时间，范围为5~360分钟
	DenyTimeThreshold *int64 `json:"DenyTimeThreshold,omitnil,omitempty" name:"DenyTimeThreshold"`

	// 自动封禁状态，0表示关闭，1表示打开
	DefenseStatus *int64 `json:"DefenseStatus,omitnil,omitempty" name:"DefenseStatus"`
}

type ModifyWafAutoDenyRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 触发IP封禁的攻击次数阈值，范围为2~100次
	AttackThreshold *int64 `json:"AttackThreshold,omitnil,omitempty" name:"AttackThreshold"`

	// IP封禁统计时间，范围为1-60分钟
	TimeThreshold *int64 `json:"TimeThreshold,omitnil,omitempty" name:"TimeThreshold"`

	// 触发IP封禁后的封禁时间，范围为5~360分钟
	DenyTimeThreshold *int64 `json:"DenyTimeThreshold,omitnil,omitempty" name:"DenyTimeThreshold"`

	// 自动封禁状态，0表示关闭，1表示打开
	DefenseStatus *int64 `json:"DefenseStatus,omitnil,omitempty" name:"DefenseStatus"`
}

func (r *ModifyWafAutoDenyRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWafAutoDenyRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "AttackThreshold")
	delete(f, "TimeThreshold")
	delete(f, "DenyTimeThreshold")
	delete(f, "DefenseStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyWafAutoDenyRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWafAutoDenyRulesResponseParams struct {
	// 成功的状态码，需要JSON解码后再使用，返回的格式是{"域名":"状态"}，成功的状态码为Success，其它的为失败的状态码（yunapi定义的错误码）
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyWafAutoDenyRulesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyWafAutoDenyRulesResponseParams `json:"Response"`
}

func (r *ModifyWafAutoDenyRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWafAutoDenyRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWafThreatenIntelligenceRequestParams struct {
	// 配置WAF威胁情报封禁模块详情
	WafThreatenIntelligenceDetails *WafThreatenIntelligenceDetails `json:"WafThreatenIntelligenceDetails,omitnil,omitempty" name:"WafThreatenIntelligenceDetails"`
}

type ModifyWafThreatenIntelligenceRequest struct {
	*tchttp.BaseRequest
	
	// 配置WAF威胁情报封禁模块详情
	WafThreatenIntelligenceDetails *WafThreatenIntelligenceDetails `json:"WafThreatenIntelligenceDetails,omitnil,omitempty" name:"WafThreatenIntelligenceDetails"`
}

func (r *ModifyWafThreatenIntelligenceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWafThreatenIntelligenceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WafThreatenIntelligenceDetails")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyWafThreatenIntelligenceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWafThreatenIntelligenceResponseParams struct {
	// 当前WAF威胁情报封禁模块详情
	WafThreatenIntelligenceDetails *WafThreatenIntelligenceDetails `json:"WafThreatenIntelligenceDetails,omitnil,omitempty" name:"WafThreatenIntelligenceDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyWafThreatenIntelligenceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyWafThreatenIntelligenceResponseParams `json:"Response"`
}

func (r *ModifyWafThreatenIntelligenceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWafThreatenIntelligenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWebshellStatusRequestParams struct {
	// 域名webshell状态
	Webshell *WebshellStatus `json:"Webshell,omitnil,omitempty" name:"Webshell"`
}

type ModifyWebshellStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名webshell状态
	Webshell *WebshellStatus `json:"Webshell,omitnil,omitempty" name:"Webshell"`
}

func (r *ModifyWebshellStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWebshellStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Webshell")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyWebshellStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyWebshellStatusResponseParams struct {
	// 成功的状态码，需要JSON解码后再使用，返回的格式是{"域名":"状态"}，成功的状态码为Success，其它的为失败的状态码（yunapi定义的错误码）
	Success *ResponseCode `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyWebshellStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyWebshellStatusResponseParams `json:"Response"`
}

func (r *ModifyWebshellStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyWebshellStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NetworkConfig struct {
	// 高防EIP地址
	AntiDDosEip *string `json:"AntiDDosEip,omitnil,omitempty" name:"AntiDDosEip"`

	// 高防EIP绑定状态。
	// 0：解绑
	// 1：绑定
	AntiDDosEipStatus *uint64 `json:"AntiDDosEipStatus,omitnil,omitempty" name:"AntiDDosEipStatus"`

	// WAF原生VIP绑定状态。
	// 0：解绑
	// 1：绑定
	VipStatus *uint64 `json:"VipStatus,omitnil,omitempty" name:"VipStatus"`
}

type Object struct {
	// 对象id
	ObjectId *string `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// 成员appid
	MemberAppId *uint64 `json:"MemberAppId,omitnil,omitempty" name:"MemberAppId"`

	// 成员uin
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// 成员昵称
	MemberNickName *string `json:"MemberNickName,omitnil,omitempty" name:"MemberNickName"`
}

type OwaspRule struct {
	// 规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 规则开关，0：关闭、1：开启、2：只观察
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则的防护等级，100：宽松、200：正常、300：严格、400：超严格
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 威胁等级，0：未知，100：低危，200：中危，300：高危，400：危急
	VulLevel *int64 `json:"VulLevel,omitnil,omitempty" name:"VulLevel"`

	// CVE ID
	CveID *string `json:"CveID,omitnil,omitempty" name:"CveID"`

	// 规则所属的类型ID
	TypeId *uint64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 是否被锁定
	Locked *int64 `json:"Locked,omitnil,omitempty" name:"Locked"`

	// 修改原因
	// 0：无(兼容记录为空)
	// 1：业务自身特性误报避免
	// 2：规则误报上报
	// 3：核心业务规则灰度
	// 4：其它
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type OwaspRuleType struct {
	// 类型ID
	TypeId *uint64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// 类型名称
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// 类型描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 类型分类
	Classification *string `json:"Classification,omitnil,omitempty" name:"Classification"`

	// 规则类型的防护模式，0：观察、1：拦截
	Action *int64 `json:"Action,omitnil,omitempty" name:"Action"`

	// 规则类型的防护等级，100：宽松、200：正常、300：严格、400：超严格
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 规则类型的开关状态，0：关闭、1：开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则类型下的所有规则总是
	TotalRule *uint64 `json:"TotalRule,omitnil,omitempty" name:"TotalRule"`

	// 规则类型下的启用的规则总数
	ActiveRule *uint64 `json:"ActiveRule,omitnil,omitempty" name:"ActiveRule"`
}

type OwaspWhiteRule struct {
	// 白名单的规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 加白的规则ID列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 白名单规则的状态，0：关闭、1：开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 加白的类型，0:按照特定规则ID加白、1:按照规则类型加白
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则匹配策略列表
	Strategies []*Strategy `json:"Strategies,omitnil,omitempty" name:"Strategies"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 定时任务类型
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时任务配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 周期任务粒度
	CronType *string `json:"CronType,omitnil,omitempty" name:"CronType"`

	// 当前是否有效
	ValidStatus *bool `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`

	// 匹配条件的逻辑关系，支持and、or，分别表示多个逻辑匹配条件是与、或的关系
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`
}

type ParamCompareList struct {
	// 请求参数比对的匹配参数
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 请求参数比对的匹配值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PathItem struct {
	// 请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 请求方法
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`
}

type PeakPointsItem struct {
	// 秒级别时间戳
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`

	// QPS
	Access *uint64 `json:"Access,omitnil,omitempty" name:"Access"`

	// 上行带宽峰值，单位B
	Up *uint64 `json:"Up,omitnil,omitempty" name:"Up"`

	// 下行带宽峰值，单位B
	Down *uint64 `json:"Down,omitnil,omitempty" name:"Down"`

	// Web攻击次数
	Attack *uint64 `json:"Attack,omitnil,omitempty" name:"Attack"`

	// CC攻击次数
	Cc *uint64 `json:"Cc,omitnil,omitempty" name:"Cc"`

	// Bot qps
	BotAccess *uint64 `json:"BotAccess,omitnil,omitempty" name:"BotAccess"`

	// WAF返回给客户端状态码5xx次数
	StatusServerError *uint64 `json:"StatusServerError,omitnil,omitempty" name:"StatusServerError"`

	// WAF返回给客户端状态码4xx次数
	StatusClientError *uint64 `json:"StatusClientError,omitnil,omitempty" name:"StatusClientError"`

	// WAF返回给客户端状态码302次数
	StatusRedirect *uint64 `json:"StatusRedirect,omitnil,omitempty" name:"StatusRedirect"`

	// WAF返回给客户端状态码202次数
	StatusOk *uint64 `json:"StatusOk,omitnil,omitempty" name:"StatusOk"`

	// 源站返回给WAF状态码5xx次数
	UpstreamServerError *uint64 `json:"UpstreamServerError,omitnil,omitempty" name:"UpstreamServerError"`

	// 源站返回给WAF状态码4xx次数
	UpstreamClientError *uint64 `json:"UpstreamClientError,omitnil,omitempty" name:"UpstreamClientError"`

	// 源站返回给WAF状态码302次数
	UpstreamRedirect *uint64 `json:"UpstreamRedirect,omitnil,omitempty" name:"UpstreamRedirect"`

	// 黑名单次数
	BlackIP *uint64 `json:"BlackIP,omitnil,omitempty" name:"BlackIP"`

	// 防篡改次数
	Tamper *uint64 `json:"Tamper,omitnil,omitempty" name:"Tamper"`

	// 信息防泄露次数
	Leak *uint64 `json:"Leak,omitnil,omitempty" name:"Leak"`

	// 访问控制 
	ACL *uint64 `json:"ACL,omitnil,omitempty" name:"ACL"`

	// 小程序 qps
	WxAccess *uint64 `json:"WxAccess,omitnil,omitempty" name:"WxAccess"`

	// 小程序请求数
	WxCount *uint64 `json:"WxCount,omitnil,omitempty" name:"WxCount"`

	// 小程序上行带宽峰值，单位B
	WxUp *uint64 `json:"WxUp,omitnil,omitempty" name:"WxUp"`

	// 小程序下行带宽峰值，单位B
	WxDown *uint64 `json:"WxDown,omitnil,omitempty" name:"WxDown"`
}

type PiechartItem struct {
	// 类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 数量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type PortInfo struct {
	// Nginx的服务器id
	NginxServerId *uint64 `json:"NginxServerId,omitnil,omitempty" name:"NginxServerId"`

	// 监听端口配置
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// 与端口对应的协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 回源端口
	UpstreamPort *string `json:"UpstreamPort,omitnil,omitempty" name:"UpstreamPort"`

	// 回源协议
	UpstreamProtocol *string `json:"UpstreamProtocol,omitnil,omitempty" name:"UpstreamProtocol"`
}

type PortItem struct {
	// 监听端口配置
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// 与Port一一对应，表示端口对应的协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 与Port一一对应,  表示回源端口
	UpstreamPort *string `json:"UpstreamPort,omitnil,omitempty" name:"UpstreamPort"`

	// 与Port一一对应,  表示回源协议
	UpstreamProtocol *string `json:"UpstreamProtocol,omitnil,omitempty" name:"UpstreamProtocol"`

	// Nginx的服务器ID,新增域名时填"0"
	NginxServerId *string `json:"NginxServerId,omitnil,omitempty" name:"NginxServerId"`
}

// Predefined struct for user
type PostAttackDownloadTaskRequestParams struct {
	// 查询的域名，所有域名使用all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// Lucene语法
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 默认为desc，可以取值desc和asc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 下载的日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type PostAttackDownloadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 查询的域名，所有域名使用all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// Lucene语法
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 默认为desc，可以取值desc和asc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 下载的日志条数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

func (r *PostAttackDownloadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PostAttackDownloadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "QueryString")
	delete(f, "TaskName")
	delete(f, "Sort")
	delete(f, "Count")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PostAttackDownloadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PostAttackDownloadTaskResponseParams struct {
	// 任务task id
	Flow *string `json:"Flow,omitnil,omitempty" name:"Flow"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PostAttackDownloadTaskResponse struct {
	*tchttp.BaseResponse
	Response *PostAttackDownloadTaskResponseParams `json:"Response"`
}

func (r *PostAttackDownloadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PostAttackDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PostCKafkaFlowInfo struct {
	// 投递流唯一ID
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 1-访问日志 2-攻击日志
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 状态 0-为关闭 1-为启用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// CKafka所在区域
	CKafkaRegion *string `json:"CKafkaRegion,omitnil,omitempty" name:"CKafkaRegion"`

	// CKafka实例ID
	CKafkaID *string `json:"CKafkaID,omitnil,omitempty" name:"CKafkaID"`

	// ckafka地址信息
	Brokers *string `json:"Brokers,omitnil,omitempty" name:"Brokers"`

	// ckafka版本号
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 主题名称
	Topic *string `json:"Topic,omitnil,omitempty" name:"Topic"`

	// 压缩算法，支持gzip 和 lz4
	Compression *string `json:"Compression,omitnil,omitempty" name:"Compression"`

	// 是否支持SASL,0-关闭，1-开启
	SASLEnable *int64 `json:"SASLEnable,omitnil,omitempty" name:"SASLEnable"`

	// SASL用户名
	SASLUser *string `json:"SASLUser,omitnil,omitempty" name:"SASLUser"`

	// SALS密码
	SASLPassword *string `json:"SASLPassword,omitnil,omitempty" name:"SASLPassword"`

	// 描述信息
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 1-外网TGW，2-支撑环境，默认为支撑环境
	VipType *int64 `json:"VipType,omitnil,omitempty" name:"VipType"`

	// 配置状态
	WriteConfig *FieldWriteConfig `json:"WriteConfig,omitnil,omitempty" name:"WriteConfig"`
}

type PostCLSFlowInfo struct {
	// <p>投递流唯一ID</p>
	FlowId *int64 `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// <p>1-访问日志 2-攻击日志</p>
	LogType *int64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>状态 0-为关闭 1-为启用</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>CLS所在区域</p>
	CLSRegion *string `json:"CLSRegion,omitnil,omitempty" name:"CLSRegion"`

	// <p>CLS日志集合名称</p>
	LogsetName *string `json:"LogsetName,omitnil,omitempty" name:"LogsetName"`

	// <p>CLS日志集合ID</p>
	LogsetID *string `json:"LogsetID,omitnil,omitempty" name:"LogsetID"`

	// <p>CLS日志主题名称</p>
	LogTopicName *string `json:"LogTopicName,omitnil,omitempty" name:"LogTopicName"`

	// <p>CLS日志集合ID</p>
	LogTopicID *string `json:"LogTopicID,omitnil,omitempty" name:"LogTopicID"`

	// <p>写配置</p>
	WriteConfig *FieldWriteConfig `json:"WriteConfig,omitnil,omitempty" name:"WriteConfig"`
}

type ProductInfo struct {
	// 产品名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 版本
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PromptDetectResult struct {
	// <p>检测结果</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>置信度</p>
	Confidence *uint64 `json:"Confidence,omitnil,omitempty" name:"Confidence"`

	// <p>检出类别</p>
	Category []*string `json:"Category,omitnil,omitempty" name:"Category"`
}

type ProtectGroupDomainInfo struct {
	// 防护对象组中绑定的域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 防护对象组中绑定的域名对应所属的实例信息，一个域名可能存在多个实例中
	Instances []*InstanceBriefInfo `json:"Instances,omitnil,omitempty" name:"Instances"`
}

type ProtectGroupInfo struct {
	// <p>防护对象组ID</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>防护对象组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>防护对象组备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>防护对象组中绑定的域名详情</p>
	Domains []*ProtectGroupDomainInfo `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>关联的批量规则数</p>
	RuleNum *uint64 `json:"RuleNum,omitnil,omitempty" name:"RuleNum"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>标签信息</p>
	TagInfos []*TagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// <p>是否绑定了模板</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BoundTemplate *bool `json:"BoundTemplate,omitnil,omitempty" name:"BoundTemplate"`
}

type QPSPackageNew struct {
	// 资源ID
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 过期时间
	ValidTime *string `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 是否自动续费，1：自动续费，0：不自动续费
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 套餐购买个数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 套餐购买地域，clb-waf暂时没有用到
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`
}

type QpsData struct {
	// <p>弹性qps默认值</p>
	ElasticBillingDefault *uint64 `json:"ElasticBillingDefault,omitnil,omitempty" name:"ElasticBillingDefault"`

	// <p>弹性qps最小值</p>
	ElasticBillingMin *uint64 `json:"ElasticBillingMin,omitnil,omitempty" name:"ElasticBillingMin"`

	// <p>弹性qps最大值</p>
	ElasticBillingMax *uint64 `json:"ElasticBillingMax,omitnil,omitempty" name:"ElasticBillingMax"`

	// <p>业务扩展包最大qps</p>
	QPSExtendMax *uint64 `json:"QPSExtendMax,omitnil,omitempty" name:"QPSExtendMax"`

	// <p>境外业务扩展包最大qps</p>
	QPSExtendIntlMax *uint64 `json:"QPSExtendIntlMax,omitnil,omitempty" name:"QPSExtendIntlMax"`

	// <p>预付费/后付费QPS扩容比</p>
	ElasticPrepaidRatio *float64 `json:"ElasticPrepaidRatio,omitnil,omitempty" name:"ElasticPrepaidRatio"`
}

// Predefined struct for user
type QueryBypassAllStatusRequestParams struct {

}

type QueryBypassAllStatusRequest struct {
	*tchttp.BaseRequest
	
}

func (r *QueryBypassAllStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryBypassAllStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryBypassAllStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryBypassAllStatusResponseParams struct {
	// <p>该用户是否被加入了全局的bypass列表</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryBypassAllStatusResponse struct {
	*tchttp.BaseResponse
	Response *QueryBypassAllStatusResponseParams `json:"Response"`
}

func (r *QueryBypassAllStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryBypassAllStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryClientMsgRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type QueryClientMsgRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *QueryClientMsgRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryClientMsgRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryClientMsgRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryClientMsgResponseParams struct {
	// 0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryClientMsgResponse struct {
	*tchttp.BaseResponse
	Response *QueryClientMsgResponseParams `json:"Response"`
}

func (r *QueryClientMsgResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryClientMsgResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RCEExtendPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 扩展包个数，每个包1000 QPS
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type RCEPkg struct {
	// 资源id
	ResourceIds *string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 状态，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 地域
	Region *int64 `json:"Region,omitnil,omitempty" name:"Region"`

	// 开始时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 申请数量
	InquireNum *int64 `json:"InquireNum,omitnil,omitempty" name:"InquireNum"`

	// 使用数量
	UsedNum *int64 `json:"UsedNum,omitnil,omitempty" name:"UsedNum"`

	// 续费标识，0表示手动续费，1表示自动续费，2表示到期不续
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 计费项
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// 弹性开关。0表示关闭，1表示开启。没有弹性资源时为0
	ElasticMode *int64 `json:"ElasticMode,omitnil,omitempty" name:"ElasticMode"`

	// 弹性QPS上限，单位QPS。合法区间为10000到300000。开关关闭时仍保留上次设置的上限
	ElasticBilling *int64 `json:"ElasticBilling,omitnil,omitempty" name:"ElasticBilling"`
}

type RateLimitCommonRsp struct {
	// 响应码
	Code *uint64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 提示信息
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`
}

type RedirectInfo struct {
	// 协议
	// 注意：此字段可能返回 null，表示取不到有效值。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// url路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

// Predefined struct for user
type RefreshAccessCheckResultRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type RefreshAccessCheckResultRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *RefreshAccessCheckResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefreshAccessCheckResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RefreshAccessCheckResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RefreshAccessCheckResultResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RefreshAccessCheckResultResponse struct {
	*tchttp.BaseResponse
	Response *RefreshAccessCheckResultResponseParams `json:"Response"`
}

func (r *RefreshAccessCheckResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefreshAccessCheckResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveBypassAllRuleRequestParams struct {

}

type RemoveBypassAllRuleRequest struct {
	*tchttp.BaseRequest
	
}

func (r *RemoveBypassAllRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveBypassAllRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveBypassAllRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveBypassAllRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveBypassAllRuleResponse struct {
	*tchttp.BaseResponse
	Response *RemoveBypassAllRuleResponseParams `json:"Response"`
}

func (r *RemoveBypassAllRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveBypassAllRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ReqUserRule struct {
	// 特征序号
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则开关
	// 0：关
	// 1：开
	// 2：只告警
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 修改原因
	// 0：无(兼容记录为空)
	// 1：业务自身特性误报避免
	// 2：规则误报上报
	// 3：核心业务规则灰度
	// 4：其它
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type ResponseCode struct {
	// 如果成功则返回Success，失败则返回云api定义的错误码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 如果成功则返回Success，失败则返回WAF定义的二级错误码
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type Rule struct {
	// 规则id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 规则等级
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 规则描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 规则防护的CVE编号
	CVE *string `json:"CVE,omitnil,omitempty" name:"CVE"`

	// 规则的状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 规则修改的时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 门神规则新增/更新时间
	AddTime *string `json:"AddTime,omitnil,omitempty" name:"AddTime"`
}

type RuleDetail struct {
	// <p>规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>严重度</p>
	Severity *string `json:"Severity,omitnil,omitempty" name:"Severity"`

	// <p>动作</p>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>开关</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>脱敏样例</p>
	DesensitizeSample *string `json:"DesensitizeSample,omitnil,omitempty" name:"DesensitizeSample"`

	// <p>检测方向</p><p>取值范围：[0, 3]</p>
	Direction *uint64 `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>规则修改时间（秒级时间戳）：租户对该规则的最近一次修改时间，从未修改则为0</p>
	UpdateTime *uint64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type RuleItem struct {
	//  信息类型
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	//  操作符，默认是包含
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 信息类型
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`

	// 信息类
	Levels []*ValueLevel `json:"Levels,omitnil,omitempty" name:"Levels"`

	// Toolcall工具参数名，支持多层路径(如apiData.operate_op)，仅tool_args信息类型使用
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type RuleList struct {
	// 规则Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 规则列表的id
	Rules []*uint64 `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 请求url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 请求的方法
	Function *string `json:"Function,omitnil,omitempty" name:"Function"`

	// 时间戳
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 开关状态
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type RuleType struct {
	// 规则ID
	TypeID *string `json:"TypeID,omitnil,omitempty" name:"TypeID"`

	// 规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 规则类型描述
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// 规则类型状态，即类型生效开关，0：关闭，1：开启
	RuleTypeStatus *int64 `json:"RuleTypeStatus,omitnil,omitempty" name:"RuleTypeStatus"`

	// 类型下生效的规则数量
	ActiveRuleCount *int64 `json:"ActiveRuleCount,omitnil,omitempty" name:"ActiveRuleCount"`

	// 类型下的规则总数量
	TotalRuleCount *int64 `json:"TotalRuleCount,omitnil,omitempty" name:"TotalRuleCount"`
}

type SSEClientMessage struct {
	// <p>对话角色，填user</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>prompt内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>检测类型，0是文本内容代答，目前只支持0，可以不传，默认值是0</p><p>枚举值：</p><ul><li>0： 文件内容代答</li></ul>
	ContentType *int64 `json:"ContentType,omitnil,omitempty" name:"ContentType"`
}

type ScanIpInfo struct {
	// 所属业务
	Bussiness *string `json:"Bussiness,omitnil,omitempty" name:"Bussiness"`

	// 扫描对象
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// ip列表
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// 扫描说明
	Descibe *string `json:"Descibe,omitnil,omitempty" name:"Descibe"`

	// 官方公告
	Referer *string `json:"Referer,omitnil,omitempty" name:"Referer"`

	// 更新时间
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type SearchAccessLogRequestParams struct {
	// <p>客户要查询的日志主题ID，每个客户都有对应的一个主题，新版本此字段填空字符串</p><p>可通过查询日志主题列表接口 DescribeTopics 获取或在控制台查看</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>要查询的日志的起始时间，Unix时间戳，单位ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的日志的结束时间，Unix时间戳，单位ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询语句，语句长度最大为4096</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>单次查询返回的日志条数，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>新版本此字段失效，填空字符串，翻页使用Page</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>日志接口是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>第几页，从0开始。新版本接口字段</p>
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`
}

type SearchAccessLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>客户要查询的日志主题ID，每个客户都有对应的一个主题，新版本此字段填空字符串</p><p>可通过查询日志主题列表接口 DescribeTopics 获取或在控制台查看</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>要查询的日志的起始时间，Unix时间戳，单位ms</p>
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// <p>要查询的日志的结束时间，Unix时间戳，单位ms</p>
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// <p>查询语句，语句长度最大为4096</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>单次查询返回的日志条数，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>新版本此字段失效，填空字符串，翻页使用Page</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>日志接口是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>第几页，从0开始。新版本接口字段</p>
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`
}

func (r *SearchAccessLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAccessLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TopicId")
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "Limit")
	delete(f, "Context")
	delete(f, "Sort")
	delete(f, "Page")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchAccessLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAccessLogResponseParams struct {
	// <p>新接口此字段失效，默认返回空字符串</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// <p>日志查询结果是否全部返回，其中，“true”表示结果返回，“false”表示结果为返回</p>
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// <p>返回的是否为分析结果，其中，“true”表示返回分析结果，“false”表示未返回分析结果</p>
	Analysis *bool `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>如果Analysis为True，则返回分析结果的列名，否则为空<br>注意：此字段可能返回 null，表示取不到有效值。</p>
	//
	// Deprecated: ColNames is deprecated.
	ColNames []*string `json:"ColNames,omitnil,omitempty" name:"ColNames"`

	// <p>日志查询结果；当Analysis为True时，可能返回为null<br>注意：此字段可能返回 null，表示取不到有效值</p>
	Results []*AccessLogInfo `json:"Results,omitnil,omitempty" name:"Results"`

	// <p>日志分析结果；当Analysis为False时，可能返回为null<br>注意：此字段可能返回 null，表示取不到有效值</p>
	//
	// Deprecated: AnalysisResults is deprecated.
	AnalysisResults []*AccessLogItems `json:"AnalysisResults,omitnil,omitempty" name:"AnalysisResults"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchAccessLogResponse struct {
	*tchttp.BaseResponse
	Response *SearchAccessLogResponseParams `json:"Response"`
}

func (r *SearchAccessLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAccessLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAttackLogRequestParams struct {
	// 查询的域名，所有域名使用all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 接口升级，这个字段传空字符串,翻页使用Page字段
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// Lucene语法
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 查询的数量，默认10条，最多100条
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 默认为desc，可以取值desc和asc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 第几页，从0开始
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`
}

type SearchAttackLogRequest struct {
	*tchttp.BaseRequest
	
	// 查询的域名，所有域名使用all
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 查询起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 接口升级，这个字段传空字符串,翻页使用Page字段
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// Lucene语法
	QueryString *string `json:"QueryString,omitnil,omitempty" name:"QueryString"`

	// 查询的数量，默认10条，最多100条
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 默认为desc，可以取值desc和asc
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 第几页，从0开始
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`
}

func (r *SearchAttackLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAttackLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Context")
	delete(f, "QueryString")
	delete(f, "Count")
	delete(f, "Sort")
	delete(f, "Page")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchAttackLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAttackLogResponseParams struct {
	// 当前返回的攻击日志条数
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 接口升级，此字段无效，默认返回空字符串
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 攻击日志数组条目内容
	Data []*AttackLogInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// CLS接口返回内容
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// CLS接口返回内容，标志是否启动新版本索引
	SqlFlag *bool `json:"SqlFlag,omitnil,omitempty" name:"SqlFlag"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchAttackLogResponse struct {
	*tchttp.BaseResponse
	Response *SearchAttackLogResponseParams `json:"Response"`
}

func (r *SearchAttackLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAttackLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchItem struct {
	// 日志开关
	ClsStatus *string `json:"ClsStatus,omitnil,omitempty" name:"ClsStatus"`

	// waf开关
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 流量模式
	FlowMode *string `json:"FlowMode,omitnil,omitempty" name:"FlowMode"`
}

// Predefined struct for user
type SearchLogRequestParams struct {
	// 要检索分析的日志的起始时间，Unix时间戳（毫秒）
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要检索分析的日志的结束时间，Unix时间戳（毫秒）
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句，需要进行base64编码，最大长度为12KB语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a> | <a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>构成，无需对日志进行统计分析时，可省略其中的管道符<code> | </code>及SQL语句使用*或空字符串可查询所有日志
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 检索语法规则，默认值为0，推荐使用1 (CQL语法)。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 表示单次查询返回的原始日志条数，默认为100，最大值为1000。
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * SQL结果条数指定方式参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a>
	// 
	// 可通过两种方式获取后续更多日志：
	// * Context:透传上次接口返回的Context值，获取后续更多日志，总计最多可获取1万条原始日志
	// * Offset:偏移量，表示从第几行开始返回原始日志，无日志条数限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询原始日志的偏移量，表示从第几行开始返回原始日志，默认为0。 
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * 不能与Context参数同时使用
	// * 仅适用于单日志主题检索
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。
	// 注意：
	// * 透传该参数时，请勿修改除该参数外的其它参数
	// * 仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context
	// * 仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 执行统计分析（Query中包含SQL）时，是否对原始日志先进行采样，再进行统计分析。
	// 0：自动采样;
	// 0～1：按指定采样率采样，例如0.02;
	// 1：不采样，即精确分析
	// 默认值为1
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// 为true代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效
	// 为false时代表使用老的检索结果返回方式, 输出AnalysisResults和ColNames有效
	// 两种返回方式在编码格式上有少量区别，建议使用true
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`
}

type SearchLogRequest struct {
	*tchttp.BaseRequest
	
	// 要检索分析的日志的起始时间，Unix时间戳（毫秒）
	From *int64 `json:"From,omitnil,omitempty" name:"From"`

	// 要检索分析的日志的结束时间，Unix时间戳（毫秒）
	To *int64 `json:"To,omitnil,omitempty" name:"To"`

	// 检索分析语句，需要进行base64编码，最大长度为12KB语句由 <a href="https://cloud.tencent.com/document/product/614/47044" target="_blank">[检索条件]</a> | <a href="https://cloud.tencent.com/document/product/614/44061" target="_blank">[SQL语句]</a>构成，无需对日志进行统计分析时，可省略其中的管道符<code> | </code>及SQL语句使用*或空字符串可查询所有日志
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// 检索语法规则，默认值为0，推荐使用1 (CQL语法)。
	// 0：Lucene语法，1：CQL语法。
	// 详细说明参见<a href="https://cloud.tencent.com/document/product/614/47044#RetrievesConditionalRules" target="_blank">检索条件语法规则</a>
	SyntaxRule *uint64 `json:"SyntaxRule,omitnil,omitempty" name:"SyntaxRule"`

	// 日志主题ID，可以通过DescribeTopics接口获取,访问日志主题ID和攻击日志主题ID方式不同，注意DescribeTopics接口使用方法
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 原始日志是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * SQL结果排序方式参考<a href="https://cloud.tencent.com/document/product/614/58978" target="_blank">SQL ORDER BY语法</a>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// 表示单次查询返回的原始日志条数，默认为100，最大值为1000。
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * SQL结果条数指定方式参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a>
	// 
	// 可通过两种方式获取后续更多日志：
	// * Context:透传上次接口返回的Context值，获取后续更多日志，总计最多可获取1万条原始日志
	// * Offset:偏移量，表示从第几行开始返回原始日志，无日志条数限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询原始日志的偏移量，表示从第几行开始返回原始日志，默认为0。 
	// 注意：
	// * 仅当检索分析语句(Query)不包含SQL时有效
	// * 不能与Context参数同时使用
	// * 仅适用于单日志主题检索
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 透传上次接口返回的Context值，可获取后续更多日志，总计最多可获取1万条原始日志，过期时间1小时。
	// 注意：
	// * 透传该参数时，请勿修改除该参数外的其它参数
	// * 仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context
	// * 仅当检索分析语句(Query)不包含SQL时有效，SQL获取后续结果参考<a href="https://cloud.tencent.com/document/product/614/58977" target="_blank">SQL LIMIT语法</a>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 执行统计分析（Query中包含SQL）时，是否对原始日志先进行采样，再进行统计分析。
	// 0：自动采样;
	// 0～1：按指定采样率采样，例如0.02;
	// 1：不采样，即精确分析
	// 默认值为1
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// 为true代表使用新的检索结果返回方式，输出参数AnalysisRecords和Columns有效
	// 为false时代表使用老的检索结果返回方式, 输出AnalysisResults和ColNames有效
	// 两种返回方式在编码格式上有少量区别，建议使用true
	UseNewAnalysis *bool `json:"UseNewAnalysis,omitnil,omitempty" name:"UseNewAnalysis"`
}

func (r *SearchLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "From")
	delete(f, "To")
	delete(f, "Query")
	delete(f, "SyntaxRule")
	delete(f, "TopicId")
	delete(f, "Sort")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Context")
	delete(f, "SamplingRate")
	delete(f, "UseNewAnalysis")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchLogResponseParams struct {
	// 透传本次接口返回的Context值，可获取后续更多日志，过期时间1小时。
	// 注意：
	// * 仅适用于单日志主题检索，检索多个日志主题时，请使用Topics中的Context
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 符合检索条件的日志是否已全部返回，如未全部返回可使用Context参数获取后续更多日志
	// 注意：仅当检索分析语句(Query)不包含SQL时有效
	ListOver *bool `json:"ListOver,omitnil,omitempty" name:"ListOver"`

	// 返回的是否为统计分析（即SQL）结果
	Analysis *bool `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// 匹配检索条件的原始日志
	// 注意：此字段可能返回 null，表示取不到有效值。
	Results []*LogInfo `json:"Results,omitnil,omitempty" name:"Results"`

	// 日志统计分析结果的列名
	// 当UseNewAnalysis为false时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColNames []*string `json:"ColNames,omitnil,omitempty" name:"ColNames"`

	// 日志统计分析结果
	// 当UseNewAnalysis为false时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisResults []*LogItems `json:"AnalysisResults,omitnil,omitempty" name:"AnalysisResults"`

	// 日志统计分析结果
	// 当UseNewAnalysis为true时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnalysisRecords []*string `json:"AnalysisRecords,omitnil,omitempty" name:"AnalysisRecords"`

	// 日志统计分析结果的列属性
	// 当UseNewAnalysis为true时生效
	// 注意：此字段可能返回 null，表示取不到有效值。
	Columns []*Column `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 本次统计分析使用的采样率
	// 注意：此字段可能返回 null，表示取不到有效值。
	SamplingRate *float64 `json:"SamplingRate,omitnil,omitempty" name:"SamplingRate"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchLogResponse struct {
	*tchttp.BaseResponse
	Response *SearchLogResponseParams `json:"Response"`
}

func (r *SearchLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SecretInfo struct {
	// 密钥上传方式，可选值：manual、upload
	SecretSource *string `json:"SecretSource,omitnil,omitempty" name:"SecretSource"`

	// 密钥内容（用户手动输入/前端从密钥文件提取出的密钥内容）
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// 上传的密钥文件文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type SessionData struct {
	// session定义
	Res []*SessionItem `json:"Res,omitnil,omitempty" name:"Res"`
}

type SessionItem struct {
	// 匹配类型
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 起始模式
	KeyOrStartMat *string `json:"KeyOrStartMat,omitnil,omitempty" name:"KeyOrStartMat"`

	// 结束模式
	EndMat *string `json:"EndMat,omitnil,omitempty" name:"EndMat"`

	// 起始偏移
	StartOffset *string `json:"StartOffset,omitnil,omitempty" name:"StartOffset"`

	// 结束偏移
	EndOffset *string `json:"EndOffset,omitnil,omitempty" name:"EndOffset"`

	// 数据源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 更新时间戳
	TsVersion *string `json:"TsVersion,omitnil,omitempty" name:"TsVersion"`

	// SessionID
	SessionId *int64 `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// Session名
	SessionName *string `json:"SessionName,omitnil,omitempty" name:"SessionName"`

	// Session是否正在被启用
	SessionInUsed *bool `json:"SessionInUsed,omitnil,omitempty" name:"SessionInUsed"`

	// Session关联的CC规则ID
	RelatedRuleID []*int64 `json:"RelatedRuleID,omitnil,omitempty" name:"RelatedRuleID"`

	// 精准匹配时，配置的key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type SkillAppSecResult struct {
	// <p>检测状态：success（检测完成，有结果）、scanning（检测进行中）、not_found（无记录）、failed（检测失败）</p><p>枚举值：</p><ul><li>success： 检测完成，有结果</li><li>scanning： 检测进行中</li><li>not_found： 无记录</li><li>failed： 检测失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>应用安全检测结论。</p><p>枚举值：</p><ul><li>0：未知（检测失败或超时）</li><li>1：命中违规</li><li>2：无违规</li></ul>
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>Skill 名称，用于页面展示、结果列表呈现和人工研判</p>
	SkillName *string `json:"SkillName,omitnil,omitempty" name:"SkillName"`

	// <p>Skill 描述，通常来自 Skill 元数据或说明信息，用于帮助调用方理解 Skill 的用途</p>
	SkillDescription *string `json:"SkillDescription,omitnil,omitempty" name:"SkillDescription"`

	// <p>ZIP 文件的 SHA256 哈希值，格式为 sha256:hex_digest</p>
	ContentHash *string `json:"ContentHash,omitnil,omitempty" name:"ContentHash"`

	// <p>风险等级：malicious（恶意）、suspicious（可疑）、benign（可信）</p>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>本次检测结果的综合风险摘要，用于概括主要风险、攻击链或关键行为；历史结果中该字段可能缺失或为空。传 lang=en 时返回英文文案</p>
	RiskDescription *string `json:"RiskDescription,omitnil,omitempty" name:"RiskDescription"`

	// <p>综合处置建议字段，位于应用安全结果顶层，用于给出本次检测结果的总体修复、缓解或人工处置建议</p>
	Mitigation *string `json:"Mitigation,omitnil,omitempty" name:"Mitigation"`

	// <p>安全评分（0-100，分数越高越安全）</p><p>取值范围：[0, 100]</p>
	SecurityScore *uint64 `json:"SecurityScore,omitnil,omitempty" name:"SecurityScore"`

	// <p>本次扫描使用的引擎版本号</p>
	EngineVersion *uint64 `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// <p>Skill 的能力标签列表，对外固定返回格式为 [{id,name}]。该字段用于描述 Skill 具备的能力特征或适用场景，便于调用方做检索、展示或分类；不等同于风险标签，也不表示风险高低或命中规则结果。当 lang=en 时，仅 name 会切换为英文，id 保持不变</p>
	CapabilityTags []*SkillScanCapabilityTag `json:"CapabilityTags,omitnil,omitempty" name:"CapabilityTags"`

	// <p>融合规则目录全集，key 为融合 rule_id（9xxxx），value 为风险类别名称；包含所有融合规则类别，调用方可据此展示分类标签，无需本地维护映射表。传 lang=en 时返回英文名称。该对象是名称映射表，不表达主标签优先级</p>
	RuleCatalog []*SkillRuleCatalogItem `json:"RuleCatalog,omitnil,omitempty" name:"RuleCatalog"`

	// <p>扫描结果详情，按子引擎分组，每个元素包含 scan_type（引擎类型）和 rule_list（命中的规则列表）；规则中的 rule_id 使用融合编码（9xxxx），可与 rule_catalog 交叉引用。传 lang=en 时，description 返回英文文本</p>
	ScanItems []*SkillScanItem `json:"ScanItems,omitnil,omitempty" name:"ScanItems"`

	// <p>综合安全审计报告地址。调用方可通过 report_url_expire_hours 指定有效期，不传时默认返回 1 年有效期地址</p>
	ReportUrl *string `json:"ReportUrl,omitnil,omitempty" name:"ReportUrl"`

	// <p>扫描完成时间</p>
	ScannedAt *string `json:"ScannedAt,omitnil,omitempty" name:"ScannedAt"`

	// <p>任务创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>失败时间</p>
	FailedAt *string `json:"FailedAt,omitnil,omitempty" name:"FailedAt"`

	// <p>失败原因描述</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type SkillContentSecResult struct {
	// <p>内容安全检测结论。</p><p>枚举值：</p><ul><li>0：未知（检测失败或超时）</li><li>1：命中违规</li><li>2：无违规</li></ul>
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>内容安全检测标签。</p><p>枚举值：</p><ul><li>1：社会</li><li>2：违法（含翻墙代理工具）</li><li>3：色情</li><li>4：其他违规</li><li>5：欺诈</li><li>6：广告</li><li>p：政治</li></ul>
	ResultLabel *string `json:"ResultLabel,omitnil,omitempty" name:"ResultLabel"`
}

type SkillLinkSecResult struct {
	// <p>链接安全检测结论。</p><p>枚举值：</p><ul><li>0：未知（检测失败或超时）</li><li>1：命中违规</li><li>2：无违规</li></ul>
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>链接推广违规标签。</p><p>枚举值：</p><ul><li>1：钓鱼欺诈</li><li>2：信息欺诈</li><li>3：虚假广告</li><li>4：恶意程序</li><li>5：博彩赌博</li><li>6：色情内容</li><li>7：垃圾信息</li><li>8：非法内容</li></ul>
	ResultType *int64 `json:"ResultType,omitnil,omitempty" name:"ResultType"`

	// <p>本次送检的链接</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

type SkillRuleCatalogItem struct {
	// <p>规则分类标识（如 static_analysis、ai_analysis）</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>规则分类中文名称</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type SkillScanCapabilityTag struct {
	// <p>标签唯一ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>标签名称（如 network_access、file_system 等）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type SkillScanItem struct {
	// <p>子引擎类型：AI（AI 分析）/ STATIC（静态分析）</p>
	ScanType *string `json:"ScanType,omitnil,omitempty" name:"ScanType"`

	// <p>该引擎命中的规则列表</p>
	RuleList []*SkillScanRuleHit `json:"RuleList,omitnil,omitempty" name:"RuleList"`
}

type SkillScanQueryData struct {
	// <p>检测状态：success（检测完成，有结果）、scanning（检测进行中）、not_found（无记录）、failed（检测失败）</p><p>枚举值：</p><ul><li>success： 检测完成，有结果</li><li>scanning： 检测进行中</li><li>not_found： 无记录</li><li>failed： 检测失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Skill 名称，用于页面展示、结果列表呈现和人工研判</p>
	SkillName *string `json:"SkillName,omitnil,omitempty" name:"SkillName"`

	// <p>Skill 描述，通常来自 Skill 元数据或说明信息，用于帮助调用方理解 Skill 的用途</p>
	SkillDescription *string `json:"SkillDescription,omitnil,omitempty" name:"SkillDescription"`

	// <p>ZIP 文件的 SHA256 哈希值，格式为 sha256:hex_digest</p>
	ContentHash *string `json:"ContentHash,omitnil,omitempty" name:"ContentHash"`

	// <p>风险等级：malicious（恶意）、suspicious（可疑）、benign（可信）</p>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>综合处置建议字段，位于 data 顶层，用于给出本次检测结果的总体修复、缓解或人工处置建议</p>
	Mitigation *string `json:"Mitigation,omitnil,omitempty" name:"Mitigation"`

	// <p>安全评分（0-100，分数越高越安全）</p><p>取值范围：[0, 100]</p>
	SecurityScore *uint64 `json:"SecurityScore,omitnil,omitempty" name:"SecurityScore"`

	// <p>本次扫描使用的引擎版本号</p>
	EngineVersion *uint64 `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// <p>Skill 的能力标签列表，对外固定返回格式为 [{id,name}]。该字段用于描述 Skill 具备的能力特征或适用场景，便于调用方做检索、展示或分类；不等同于风险标签，也不表示风险高低或命中规则结果。当 lang=en 时，仅 name 会切换为英文，id 保持不变</p>
	CapabilityTags []*SkillScanCapabilityTag `json:"CapabilityTags,omitnil,omitempty" name:"CapabilityTags"`

	// <p>融合规则目录全集，key 为融合 rule_id（9xxxx），value 为风险类别名称；包含所有融合规则类别，调用方可据此展示分类标签，无需本地维护映射表。传 lang=en 时返回英文名称。该对象是名称映射表，不表达主标签优先级</p>
	RuleCatalog []*SkillRuleCatalogItem `json:"RuleCatalog,omitnil,omitempty" name:"RuleCatalog"`

	// <p>扫描结果详情，按子引擎分组，每个元素包含 scan_type（引擎类型）和 rule_list（命中的规则列表）；规则中的 rule_id 使用融合编码（9xxxx），可与 rule_catalog 交叉引用。传 lang=en 时，description 返回英文文本</p>
	ScanItems []*SkillScanItem `json:"ScanItems,omitnil,omitempty" name:"ScanItems"`

	// <p>综合安全审计报告地址。调用方可通过 report_url_expire_hours 指定有效期，不传时默认返回 1 年有效期地址</p>
	ReportUrl *string `json:"ReportUrl,omitnil,omitempty" name:"ReportUrl"`

	// <p>扫描完成时间</p>
	ScannedAt *string `json:"ScannedAt,omitnil,omitempty" name:"ScannedAt"`

	// <p>任务创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>失败时间</p>
	FailedAt *string `json:"FailedAt,omitnil,omitempty" name:"FailedAt"`

	// <p>失败原因描述</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type SkillScanRuleHit struct {
	// <p>规则唯一ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>规则描述（命中原因说明）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type SkillScanUploadData struct {
	// <p>检测任务唯一标识，用于轮询查询接口 DescribeSkillSecScanResult</p>
	ContentHash *string `json:"ContentHash,omitnil,omitempty" name:"ContentHash"`

	// <p>固定为 scanning，表示任务已接收</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>可读的操作结果描述</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type SkillVirusDetectionResult struct {
	// <p>病毒识别检测结论。</p><p>枚举值：</p><ul><li>0：未知（检测失败或超时）</li><li>1：命中违规</li><li>2：无违规</li></ul>
	ResultCode *int64 `json:"ResultCode,omitnil,omitempty" name:"ResultCode"`

	// <p>插件包检测出的病毒名称</p>
	VirusName *string `json:"VirusName,omitnil,omitempty" name:"VirusName"`
}

type SpartaProtectionPort struct {
	// 分配的服务器id。首次接入的域名和端口该参数填0，已接入的域名和端口分配的id可以通过DescribeDomainDetailsSaas或DescribeDomains接口获取。
	NginxServerId *uint64 `json:"NginxServerId,omitnil,omitempty" name:"NginxServerId"`

	// 端口
	Port *string `json:"Port,omitnil,omitempty" name:"Port"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 后端端口
	UpstreamPort *string `json:"UpstreamPort,omitnil,omitempty" name:"UpstreamPort"`

	// 后端协议
	UpstreamProtocol *string `json:"UpstreamProtocol,omitnil,omitempty" name:"UpstreamProtocol"`
}

type Strategy struct {
	// 匹配字段 匹配字段不同，相应的匹配参数、逻辑符号、匹配内容有所不同，具体如下所示： <table>
	// 	<thead>
	// 		<tr>
	// 			<th>匹配字段</th>
	// 			<th>匹配参数</th>
	// 			<th>逻辑符号</th>
	// 			<th>匹配内容</th>
	// 		</tr>
	// 	</thead>
	// 	<tbody>
	// 		<tr>
	// 			<td>IP（来源IP）</td>
	// 			<td>不支持参数</td>
	// 			<td>ipmatch（匹配）<br />ipnmatch（不匹配）</td>
	// 			<td>多个IP以英文逗号隔开,最多20个</td>
	// 		</tr>
	// 		<tr>
	// 			<td>IPV6（来源IPv6）</td>
	// 			<td>不支持参数</td>
	// 			<td>ipmatch（匹配）<br />ipnmatch（不匹配）</td>
	// 			<td>支持单个IPV6地址</td>
	// 		</tr>
	// 		<tr>
	// 			<td>Referer（Referer）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />null（不存在）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>URL（请求路径）</td>
	// 			<td>不支持参数</td>
	// 			<td>eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）<br /></td>
	// 			<td>请以/开头,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>UserAgent（UserAgent）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />null（不存在）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>HTTP_METHOD（HTTP请求方法）</td>
	// 			<td>不支持参数</td>
	// 			<td>eq（等于）<br />neq（不等于）<br />belong_to（属于）<br />not_belong_to（不属于）<br />rematch（正则匹配）</td>
	// 			<td>请输入方法名称,建议大写</td>
	// 		</tr>
	// 		<tr>
	// 			<td>QUERY_STRING（请求字符串）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>GET（GET参数值）</td>
	// 			<td>支持参数录入</td>
	// 			<td>empty（内容为空）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>GET_PARAMS_NAMES（GET参数名）</td>
	// 			<td>不支持参数</td>
	// 			<td>eq（等于）<br />neq（不等于）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>POST（POST参数值）</td>
	// 			<td>支持参数录入</td>
	// 			<td>同匹配字段<font color="Red">GET参数值</font>逻辑符号</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>GET_POST_NAMES（POST参数名）</td>
	// 			<td>不支持参数</td>
	// 			<td>eq（等于）<br />neq（不等于）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>POST_BODY（完整BODY）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入BODY内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>COOKIE（Cookie）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />null（不存在）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>GET_COOKIES_NAMES（Cookie参数名）</td>
	// 			<td>不支持参数</td>
	// 			<td>同匹配字段<font color="Red">GET参数名</font>逻辑符号</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>ARGS_COOKIE（Cookie参数值）</td>
	// 			<td>支持参数录入</td>
	// 			<td>同匹配字段<font color="Red">GET参数值</font>逻辑符号</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>GET_HEADERS_NAMES（Header参数名）</td>
	// 			<td>不支持参数</td>
	// 			<td>eq（等于）<br />neq（不等于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,建议小写,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>ARGS_HEADER（Header参数值）</td>
	// 			<td>支持参数录入</td>
	// 			<td>empty（内容为空）<br />nempty（内容不为空）<br />null（不存在）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />belong_to（属于）<br />not_belong_to（不属于）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入内容,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>CONTENT_LENGTH（Content-length）</td>
	// 			<td>不支持参数</td>
	// 			<td>numeq（数值等于）<br />numgt（数值大于）<br />numlt（数值小于）</td>
	// 			<td>请输入0-999999999999之间的整数</td>
	// 		</tr>
	// 		<tr>
	// 			<td>IP_GEO（来源IP归属地）</td>
	// 			<td>不支持参数</td>
	// 			<td>geo_in（属于）<br />geo_not_in（不属于）</td>
	// 			<td>请输入内容,10240字符以内，格式为序列化的JSON，格式为：[{"Country":"中国","Region":"广东","City":"深圳"}]</td>
	// 		</tr>
	// 		<tr>
	// 			<td>HOST（请求Host）</td>
	// 			<td>不支持参数</td>
	// 			<td>empty（内容为空）<br />null（不存在）<br />nnull（存在）<br />eq（等于）<br />neq（不等于）<br />contains（包含）<br />ncontains（不包含）<br />len_eq（长度等于）<br />len_gt（长度大于）<br />len_lt（长度小于）<br />strprefix（前缀匹配）<br />strsuffix（后缀匹配）<br />rematch（正则匹配）</td>
	// 			<td>请输入Host值,512个字符以内</td>
	// 		</tr>
	// 		<tr>
	// 			<td>CAPTCHA_RISK（验证码风险）</td>
	// 			<td>不支持参数</td>
	// 			<td>numeq（数值等于）<br />numneq（数值不等于）<br />belong_to（属于）<br />not_belong_to（不属于）<br />null（不存在）<br />nnull（存在）</td>
	// 			<td>numeq/numneq：Content 为 0-255 的整数字符串，例如 "10"；belong_to/not_belong_to：Content 为 JSON 字符串数组的序列化字符串，例如 ["1","2"]，最多50个元素，每个值为0-255整数；null/nnull：Content 必须为空字符串。集合格式不能使用普通逗号分隔字符串。</td>
	// 		</tr>
	// 		<tr>
	// 			<td>CAPTCHA_DEVICE_RISK（验证码设备风险）</td>
	// 			<td>不支持参数</td>
	// 			<td>belong_to（属于）<br />not_belong_to（不属于）<br />null（不存在）<br />nnull（存在）</td>
	// 			<td>belong_to/not_belong_to：Content 为 JSON 字符串数组的序列化字符串，例如 ["101","201"]，最多7个元素；支持取值：101、201、301、401、501、601、701；null/nnull：Content 必须为空字符串。</td>
	// 		</tr>
	// 		<tr>
	// 			<td>CAPTCHAR_SCORE（验证码风险评估分）</td>
	// 			<td>不支持参数</td>
	// 			<td>numeq（数值等于）<br />numgt（数值大于）<br />numlt（数值小于）<br />numle（数值小于等于）<br />numge（数值大于等于）<br />null（不存在）<br />nnull（存在）</td>
	// 			<td>数值比较时 Content 为 0-100 的整数字符串；null/nnull 时 Content 必须为空字符串。</td>
	// 		</tr>
	// 	</tbody>
	// </table>
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// 逻辑符号 
	// 
	// 逻辑符号一共分为以下几种类型：
	//         empty （ 内容为空）
	//         nempty （ 内容不为空）
	//    null （不存在）
	//      nnull （存在）
	//         eq （ 等于）
	//     neq （ 不等于）
	//         contains （ 包含）
	//         ncontains （ 不包含）
	//      belong_to （属于）
	//         not_belong_to （不属于）
	//   strprefix （ 前缀匹配）
	// strsuffix （ 后缀匹配）
	//         len_eq （ 长度等于）
	//  len_gt （ 长度大于）
	//         len_lt （ 长度小于）
	//         ipmatch （ IP匹配）
	//    ipnmatch （ IP不匹配）
	//         rematch （ 正则匹配）
	//         numgt （ 数值大于）
	//         numlt （ 数值小于）
	//         numeq （ 数值等于）
	//  numneq （ 数值不等于）
	//       numle （ 数值小于等于）
	//         numge （ 数值大于等于）
	//         geo_in （ IP地理属于）
	//         geo_not_in （ IP地理不属于）
	//         cel （ CEL表达式）
	//     各匹配字段对应的逻辑符号不同，详见上述匹配字段表格
	CompareFunc *string `json:"CompareFunc,omitnil,omitempty" name:"CompareFunc"`

	// 匹配内容。验证码字段按 Field 表列出的控制台开放选项配置：CAPTCHA_RISK 支持 numeq、numneq、belong_to、not_belong_to、null、nnull；CAPTCHA_DEVICE_RISK 支持 belong_to、not_belong_to、null、nnull；CAPTCHAR_SCORE 支持 numeq、numgt、numlt、numge、numle、null、nnull。null/nnull 时 Content 必须为空字符串；数值比较传单个整数字符串；集合比较传 JSON 字符串数组的序列化字符串，元素范围和数量限制详见 Field。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 匹配参数
	// 
	//     配置参数一共分2种类型 不支持参数与支持参数
	//     当匹配字段为以下4个时，匹配参数才能录入，否则不支持该参数
	//         GET（GET参数值）
	// 		
	//         POST（POST参数值）
	// 		
	//         ARGS_COOKIE（Cookie参数值）
	// 		
	//         ARGS_HEADER（Header参数值）
	Arg *string `json:"Arg,omitnil,omitempty" name:"Arg"`

	// 0：大小写敏感
	// 1：大小写不敏感
	CaseNotSensitive *uint64 `json:"CaseNotSensitive,omitnil,omitempty" name:"CaseNotSensitive"`
}

type StrategyForAntiInfoLeak struct {
	// 匹配条件，returncode（响应码）、keywords（关键字）、information（敏感信息）
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// 逻辑符号，固定取值为contains
	CompareFunc *string `json:"CompareFunc,omitnil,omitempty" name:"CompareFunc"`

	// 匹配内容。
	// 以下三个对应Field为information时可取的匹配内容：
	// idcard（身份证）、phone（手机号）、bankcard（银行卡）。
	// 以下为对应Field为returncode时可取的匹配内容：
	// 400（状态码400）、403（状态码403）、404（状态码404）、4xx（其它4xx状态码）、500（状态码500）、501（状态码501）、502（状态码502）、504（状态码504）、5xx（其它5xx状态码）。
	// 当对应Field为keywords时由用户自己输入匹配内容。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

// Predefined struct for user
type SwitchDomainRulesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 开关状态，0表示关闭，1表示开启，2表示只观察
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 设置为观察模式原因，
	// 1表示业务自身原因观察，2表示系统规则误报上报，3表示核心业务灰度观察，4表示其他
	Reason *uint64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type SwitchDomainRulesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则列表
	Ids []*uint64 `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 开关状态，0表示关闭，1表示开启，2表示只观察
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 设置为观察模式原因，
	// 1表示业务自身原因观察，2表示系统规则误报上报，3表示核心业务灰度观察，4表示其他
	Reason *uint64 `json:"Reason,omitnil,omitempty" name:"Reason"`
}

func (r *SwitchDomainRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SwitchDomainRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Ids")
	delete(f, "Status")
	delete(f, "Reason")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SwitchDomainRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SwitchDomainRulesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SwitchDomainRulesResponse struct {
	*tchttp.BaseResponse
	Response *SwitchDomainRulesResponseParams `json:"Response"`
}

func (r *SwitchDomainRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SwitchDomainRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SwitchElasticModeRequestParams struct {
	// 版本，只能是sparta-waf, clb-waf, cdn-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 0代表关闭，1代表打开
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type SwitchElasticModeRequest struct {
	*tchttp.BaseRequest
	
	// 版本，只能是sparta-waf, clb-waf, cdn-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 0代表关闭，1代表打开
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 实例id
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *SwitchElasticModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SwitchElasticModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Edition")
	delete(f, "Mode")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SwitchElasticModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SwitchElasticModeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SwitchElasticModeResponse struct {
	*tchttp.BaseResponse
	Response *SwitchElasticModeResponseParams `json:"Response"`
}

func (r *SwitchElasticModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SwitchElasticModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TLSCiphers struct {
	// TLS版本ID
	VersionId *int64 `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// 加密套件ID
	CipherId *int64 `json:"CipherId,omitnil,omitempty" name:"CipherId"`

	// 加密套件
	CipherName *string `json:"CipherName,omitnil,omitempty" name:"CipherName"`
}

type TLSVersion struct {
	// TLSVERSION的ID
	VersionId *int64 `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// TLSVERSION的NAME
	VersionName *string `json:"VersionName,omitnil,omitempty" name:"VersionName"`
}

type Tag struct {

}

type TagInfo struct {
	// <p>标签键</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签值</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TargetEntity struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type TigaMainClassMode struct {
	// MainclassID
	TypeID *string `json:"TypeID,omitnil,omitempty" name:"TypeID"`

	// 防护模式，0表示观察，1表示拦截
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`
}

type TimedJob struct {
	// 开始时间戳，单位为秒
	StartDateTime *uint64 `json:"StartDateTime,omitnil,omitempty" name:"StartDateTime"`

	// 结束时间戳，单位为秒
	EndDateTime *uint64 `json:"EndDateTime,omitnil,omitempty" name:"EndDateTime"`
}

type TokenDisplaySetting struct {
	// 是否使用payload字段作为显示token
	DisplayWithPayloadEnable *bool `json:"DisplayWithPayloadEnable,omitnil,omitempty" name:"DisplayWithPayloadEnable"`

	// 用于显示的payload字段名
	FieldName *string `json:"FieldName,omitnil,omitempty" name:"FieldName"`
}

type TokenRuleEntry struct {
	// 校验方式，可选值：验签校验、字段校验
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 操作符
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// 值
	Value *TokenRuleEntryValue `json:"Value,omitnil,omitempty" name:"Value"`
}

type TokenRuleEntryValue struct {
	// 布尔类型值
	LogicValue *bool `json:"LogicValue,omitnil,omitempty" name:"LogicValue"`

	// 数组类型值
	// 可以存储字符串/数值
	// 如果只有一个元素，则为长度为1的数组
	MultiValue []*string `json:"MultiValue,omitnil,omitempty" name:"MultiValue"`

	// 指示有效的字段
	ValidKey *string `json:"ValidKey,omitnil,omitempty" name:"ValidKey"`
}

type TokenValidation struct {
	// 是否开启token有效性校验
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// token有效性的校验方式，可选值为：jws、jwe、contains、len、regex
	VerifyType *string `json:"VerifyType,omitnil,omitempty" name:"VerifyType"`

	// 有效性校验配置和规则
	VerifyRule *TokenVerifyRule `json:"VerifyRule,omitnil,omitempty" name:"VerifyRule"`

	// Token显示设置（只有当校验方式为jws/jwe的时候才会有该配置信息）
	DisplaySetting *TokenDisplaySetting `json:"DisplaySetting,omitnil,omitempty" name:"DisplaySetting"`
}

type TokenVerifyRule struct {
	// JWS、JWE专用校验规则
	JWTRule *JWTConfig `json:"JWTRule,omitnil,omitempty" name:"JWTRule"`

	// 其他会话有效性校验方式(contains、length、regex)的校验规则
	GeneralRule *TokenRuleEntry `json:"GeneralRule,omitnil,omitempty" name:"GeneralRule"`
}

type ToolCallResult struct {
	// <p>命中规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>规则动作</p>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>风险等级</p><p>枚举值：</p><ul><li>critical： 严重</li><li>high： 高危    </li><li>medium： 中危    </li><li>low： 低危</li></ul>
	Severity *string `json:"Severity,omitnil,omitempty" name:"Severity"`
}

type TopicExtendInfo struct {
	// 日志主题免鉴权配置信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnonymousAccess *AnonymousInfo `json:"AnonymousAccess,omitnil,omitempty" name:"AnonymousAccess"`
}

type TopicInfo struct {
	// <p>日志集ID</p>
	LogsetId *string `json:"LogsetId,omitnil,omitempty" name:"LogsetId"`

	// <p>主题ID</p>
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// <p>主题名称</p>
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`

	// <p>主题分区个数</p>
	PartitionCount *int64 `json:"PartitionCount,omitnil,omitempty" name:"PartitionCount"`

	// <p>主题是否开启索引（主题类型需为日志主题）</p>
	Index *bool `json:"Index,omitnil,omitempty" name:"Index"`

	// <p>云产品标识，主题由其它云产品创建时，该字段会显示云产品名称，例如CDN、TKE</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AssumerName *string `json:"AssumerName,omitnil,omitempty" name:"AssumerName"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>主题是否开启采集，true：开启采集；false：关闭采集。<br>创建日志主题时默认开启，可通过SDK调用ModifyTopic修改此字段。<br>控制台目前不支持修改此参数。</p>
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>主题绑定的标签信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>该主题是否开启自动分裂</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoSplit *bool `json:"AutoSplit,omitnil,omitempty" name:"AutoSplit"`

	// <p>若开启自动分裂的话，该主题能够允许的最大分区数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxSplitPartitions *int64 `json:"MaxSplitPartitions,omitnil,omitempty" name:"MaxSplitPartitions"`

	// <p>主题的存储类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>生命周期，单位天，可取值范围1~3600。取值为3640时代表永久保存</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>云产品二级标识，日志主题由其它云产品创建时，该字段会显示云产品名称及其日志类型的二级分类，例如TKE-Audit、TKE-Event。部分云产品仅有云产品标识(AssumerName)，无该字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAssumerName *string `json:"SubAssumerName,omitnil,omitempty" name:"SubAssumerName"`

	// <p>主题描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Describes *string `json:"Describes,omitnil,omitempty" name:"Describes"`

	// <p>开启日志沉降，标准存储的生命周期， hotPeriod &lt; Period。<br>标准存储为 hotPeriod, 低频存储则为 Period-hotPeriod。（主题类型需为日志主题）<br>HotPeriod=0为没有开启日志沉降。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HotPeriod *uint64 `json:"HotPeriod,omitnil,omitempty" name:"HotPeriod"`

	// <p>主题类型。</p><ul><li>0: 日志主题 </li><li>1: 指标主题</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BizType *uint64 `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>免鉴权开关。 false：关闭； true：开启。<br>开启后将支持指定操作匿名访问该日志主题。详情请参见<a href="https://cloud.tencent.com/document/product/614/41035">日志主题</a>。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsWebTracking *bool `json:"IsWebTracking,omitnil,omitempty" name:"IsWebTracking"`

	// <p>日志主题扩展信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Extends *TopicExtendInfo `json:"Extends,omitnil,omitempty" name:"Extends"`

	// <p>异步迁移任务ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TopicAsyncTaskID *string `json:"TopicAsyncTaskID,omitnil,omitempty" name:"TopicAsyncTaskID"`

	// <p>异步迁移状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MigrationStatus *uint64 `json:"MigrationStatus,omitnil,omitempty" name:"MigrationStatus"`

	// <p>异步迁移完成后，预计生效日期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EffectiveDate *string `json:"EffectiveDate,omitnil,omitempty" name:"EffectiveDate"`
}

type UCBActionProportion struct {
	// 动作
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 比例
	Proportion *float64 `json:"Proportion,omitnil,omitempty" name:"Proportion"`
}

type UCBEntryValue struct {
	// string类型值
	BasicValue *string `json:"BasicValue,omitnil,omitempty" name:"BasicValue"`

	// 布尔类型值
	LogicValue *bool `json:"LogicValue,omitnil,omitempty" name:"LogicValue"`

	// string数组类型值
	BelongValue []*string `json:"BelongValue,omitnil,omitempty" name:"BelongValue"`

	// 指示有效的字段
	ValidKey *string `json:"ValidKey,omitnil,omitempty" name:"ValidKey"`

	// string数组类型值
	MultiValue []*string `json:"MultiValue,omitnil,omitempty" name:"MultiValue"`
}

// Predefined struct for user
type UpdateProtectionModesRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 资源类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 大类规则ID
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 0表示观察，1表示拦截
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`
}

type UpdateProtectionModesRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 资源类型
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 大类规则ID
	TypeIDs []*string `json:"TypeIDs,omitnil,omitempty" name:"TypeIDs"`

	// 0表示观察，1表示拦截
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`
}

func (r *UpdateProtectionModesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateProtectionModesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Edition")
	delete(f, "TypeIDs")
	delete(f, "Mode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateProtectionModesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateProtectionModesResponseParams struct {
	// 操作结果
	CommonRsp *CommonRspData `json:"CommonRsp,omitnil,omitempty" name:"CommonRsp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateProtectionModesResponse struct {
	*tchttp.BaseResponse
	Response *UpdateProtectionModesResponseParams `json:"Response"`
}

func (r *UpdateProtectionModesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateProtectionModesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRateLimitV2RequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	LimitRuleId *int64 `json:"LimitRuleId,omitnil,omitempty" name:"LimitRuleId"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 开关，0关闭，1开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 支持API，Domain。如果基于API，则LimitPaths不能为空，否则LimitPaths为空
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 限流策略，0:观察,1:拦截，2:人机
	LimitStrategy *int64 `json:"LimitStrategy,omitnil,omitempty" name:"LimitStrategy"`

	// 基于Header参数名限流
	LimitHeaderName *LimitHeaderName `json:"LimitHeaderName,omitnil,omitempty" name:"LimitHeaderName"`

	// 限流方法
	LimitMethod *LimitMethod `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 限流路径
	LimitPaths *LimitPath `json:"LimitPaths,omitnil,omitempty" name:"LimitPaths"`

	// 限流Headers
	LimitHeaders []*LimitHeader `json:"LimitHeaders,omitnil,omitempty" name:"LimitHeaders"`

	// 限流窗口
	LimitWindow *LimitWindow `json:"LimitWindow,omitnil,omitempty" name:"LimitWindow"`

	// 基于Get参数名限流
	GetParamsName *MatchOption `json:"GetParamsName,omitnil,omitempty" name:"GetParamsName"`

	// 基于Get参数值限流
	GetParamsValue *MatchOption `json:"GetParamsValue,omitnil,omitempty" name:"GetParamsValue"`

	// 基于Post参数名限流
	PostParamsName *MatchOption `json:"PostParamsName,omitnil,omitempty" name:"PostParamsName"`

	// 基于Post参数值限流
	PostParamsValue *MatchOption `json:"PostParamsValue,omitnil,omitempty" name:"PostParamsValue"`

	// 基于IP归属地限流
	IpLocation *MatchOption `json:"IpLocation,omitnil,omitempty" name:"IpLocation"`

	// 重定向信息,当LimitStrategy为重定向时，此字段必填
	RedirectInfo *RedirectInfo `json:"RedirectInfo,omitnil,omitempty" name:"RedirectInfo"`

	// 拦截页面,0表示429，否则填写blockPageID
	BlockPage *int64 `json:"BlockPage,omitnil,omitempty" name:"BlockPage"`

	// 限流对象来源，0：手动填写，1：API资产
	ObjectSrc *int64 `json:"ObjectSrc,omitnil,omitempty" name:"ObjectSrc"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`

	// 路径选项,可配置每个路径的请求方法
	PathsOption []*PathItem `json:"PathsOption,omitnil,omitempty" name:"PathsOption"`

	// 限流执行顺序，0：默认情况，限流优先，1：安全防护优先
	Order *int64 `json:"Order,omitnil,omitempty" name:"Order"`

	// 统一匹配条件列表，复用ACL自定义策略结构，条件数量上限10条。MatchConditions非空时引擎只走新字段
	MatchConditions []*Strategy `json:"MatchConditions,omitnil,omitempty" name:"MatchConditions"`

	// 条件间逻辑：and(默认)/or
	ConditionLogic *string `json:"ConditionLogic,omitnil,omitempty" name:"ConditionLogic"`
}

type UpdateRateLimitV2Request struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 规则ID
	LimitRuleId *int64 `json:"LimitRuleId,omitnil,omitempty" name:"LimitRuleId"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 开关，0关闭，1开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 支持API，Domain。如果基于API，则LimitPaths不能为空，否则LimitPaths为空
	LimitObject *string `json:"LimitObject,omitnil,omitempty" name:"LimitObject"`

	// 限流策略，0:观察,1:拦截，2:人机
	LimitStrategy *int64 `json:"LimitStrategy,omitnil,omitempty" name:"LimitStrategy"`

	// 基于Header参数名限流
	LimitHeaderName *LimitHeaderName `json:"LimitHeaderName,omitnil,omitempty" name:"LimitHeaderName"`

	// 限流方法
	LimitMethod *LimitMethod `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// 限流路径
	LimitPaths *LimitPath `json:"LimitPaths,omitnil,omitempty" name:"LimitPaths"`

	// 限流Headers
	LimitHeaders []*LimitHeader `json:"LimitHeaders,omitnil,omitempty" name:"LimitHeaders"`

	// 限流窗口
	LimitWindow *LimitWindow `json:"LimitWindow,omitnil,omitempty" name:"LimitWindow"`

	// 基于Get参数名限流
	GetParamsName *MatchOption `json:"GetParamsName,omitnil,omitempty" name:"GetParamsName"`

	// 基于Get参数值限流
	GetParamsValue *MatchOption `json:"GetParamsValue,omitnil,omitempty" name:"GetParamsValue"`

	// 基于Post参数名限流
	PostParamsName *MatchOption `json:"PostParamsName,omitnil,omitempty" name:"PostParamsName"`

	// 基于Post参数值限流
	PostParamsValue *MatchOption `json:"PostParamsValue,omitnil,omitempty" name:"PostParamsValue"`

	// 基于IP归属地限流
	IpLocation *MatchOption `json:"IpLocation,omitnil,omitempty" name:"IpLocation"`

	// 重定向信息,当LimitStrategy为重定向时，此字段必填
	RedirectInfo *RedirectInfo `json:"RedirectInfo,omitnil,omitempty" name:"RedirectInfo"`

	// 拦截页面,0表示429，否则填写blockPageID
	BlockPage *int64 `json:"BlockPage,omitnil,omitempty" name:"BlockPage"`

	// 限流对象来源，0：手动填写，1：API资产
	ObjectSrc *int64 `json:"ObjectSrc,omitnil,omitempty" name:"ObjectSrc"`

	// 是否共享配额，只有当对象为URL时有效，false表示URL独享配额，true表示所有URL共享配额
	QuotaShare *bool `json:"QuotaShare,omitnil,omitempty" name:"QuotaShare"`

	// 路径选项,可配置每个路径的请求方法
	PathsOption []*PathItem `json:"PathsOption,omitnil,omitempty" name:"PathsOption"`

	// 限流执行顺序，0：默认情况，限流优先，1：安全防护优先
	Order *int64 `json:"Order,omitnil,omitempty" name:"Order"`

	// 统一匹配条件列表，复用ACL自定义策略结构，条件数量上限10条。MatchConditions非空时引擎只走新字段
	MatchConditions []*Strategy `json:"MatchConditions,omitnil,omitempty" name:"MatchConditions"`

	// 条件间逻辑：and(默认)/or
	ConditionLogic *string `json:"ConditionLogic,omitnil,omitempty" name:"ConditionLogic"`
}

func (r *UpdateRateLimitV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRateLimitV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "LimitRuleId")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Status")
	delete(f, "LimitObject")
	delete(f, "LimitStrategy")
	delete(f, "LimitHeaderName")
	delete(f, "LimitMethod")
	delete(f, "LimitPaths")
	delete(f, "LimitHeaders")
	delete(f, "LimitWindow")
	delete(f, "GetParamsName")
	delete(f, "GetParamsValue")
	delete(f, "PostParamsName")
	delete(f, "PostParamsValue")
	delete(f, "IpLocation")
	delete(f, "RedirectInfo")
	delete(f, "BlockPage")
	delete(f, "ObjectSrc")
	delete(f, "QuotaShare")
	delete(f, "PathsOption")
	delete(f, "Order")
	delete(f, "MatchConditions")
	delete(f, "ConditionLogic")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRateLimitV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRateLimitV2ResponseParams struct {
	// 操作结果
	BaseInfo *RateLimitCommonRsp `json:"BaseInfo,omitnil,omitempty" name:"BaseInfo"`

	// 操作的规则ID
	LimitRuleID *int64 `json:"LimitRuleID,omitnil,omitempty" name:"LimitRuleID"`

	// 所属域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRateLimitV2Response struct {
	*tchttp.BaseResponse
	Response *UpdateRateLimitV2ResponseParams `json:"Response"`
}

func (r *UpdateRateLimitV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRateLimitV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UploadSkillSecScanRequestParams struct {
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>zip压缩包base64编码后的数据（大小不超过10MB），与FileUrl二选一互斥；超过10MB请使用FileUrl传入COS公网下载链接</p>
	FileData *string `json:"FileData,omitnil,omitempty" name:"FileData"`

	// <p>腾讯云COS公网HTTPS预签名下载链接，与FileData二选一互斥</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>skills文件压缩之后的文件名，.zip结尾</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type UploadSkillSecScanRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>zip压缩包base64编码后的数据（大小不超过10MB），与FileUrl二选一互斥；超过10MB请使用FileUrl传入COS公网下载链接</p>
	FileData *string `json:"FileData,omitnil,omitempty" name:"FileData"`

	// <p>腾讯云COS公网HTTPS预签名下载链接，与FileData二选一互斥</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>skills文件压缩之后的文件名，.zip结尾</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

func (r *UploadSkillSecScanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UploadSkillSecScanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "FileData")
	delete(f, "FileUrl")
	delete(f, "FileName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UploadSkillSecScanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UploadSkillSecScanResponseParams struct {
	// <p>上传结果</p>
	Data *SkillScanUploadData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UploadSkillSecScanResponse struct {
	*tchttp.BaseResponse
	Response *UploadSkillSecScanResponseParams `json:"Response"`
}

func (r *UploadSkillSecScanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UploadSkillSecScanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertCCAutoStatusRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 状态值
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 版本：clb-waf, sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

type UpsertCCAutoStatusRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 状态值
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 版本：clb-waf, sparta-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`
}

func (r *UpsertCCAutoStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertCCAutoStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Value")
	delete(f, "Edition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpsertCCAutoStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertCCAutoStatusResponseParams struct {
	// 正常情况为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpsertCCAutoStatusResponse struct {
	*tchttp.BaseResponse
	Response *UpsertCCAutoStatusResponseParams `json:"Response"`
}

func (r *UpsertCCAutoStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertCCAutoStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertCCRuleRequestParams struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// CC规则开关，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 高级模式（是否使用Session检测），0表示不启用，1表示启用
	Advance *string `json:"Advance,omitnil,omitempty" name:"Advance"`

	// CC检测阈值
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`

	// CC检测周期
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，26表示精准人机识别，27表示JS校验
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 动作有效时间，单位：秒，取值范围60~604800（即1分钟~7天）
	ValidTime *int64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 检测Url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 匹配方法，0表示等于，1表示前缀匹配，2表示包含，3表示不等于，6表示后缀匹配，7表示不包含
	MatchFunc *int64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// CC的匹配条件JSON序列化的字符串，示例：[{"key":"Method","args":["=R0VU"],"match":"0","encodeflag":true}] Key可选值为 URL、Method、Post、Referer、Cookie、User-Agent、CustomHeader、IPLocation、CaptchaRisk、CaptchaDeviceRisk、CaptchaScore，match可选值为：当Key为URL的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）。 当Key为Method的时候可选值为0（等于）、3（不等于）。 Key为Post的时候可选值为0（等于）、3（不等于），Key为Cookie的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）， 当Key为Referer的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为User-Agent的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为CustomHeader的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、4（内容为空）、5（不存在）。 Key为IPLocation时，可选值为13（属于）、14（不属于）。 Key为CaptchaRisk时，可选值为15（数值等于）、16（数值不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaDeviceRisk时，可选值为13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaScore时，可选值为15（数值等于）、17（数值大于）、18（数值小于）、19（数值大于等于）、20（数值小于等于）、12（存在）、5（不存在）。args用来表示匹配内容，需要设置encodeflag为true。当匹配字段（Key）为Post、Cookie、CustomHeader时，需要将具体的参数名和参数值分别进行Base64编码并去掉末尾的等号=，然后再用等号=连接起来，类似YWJj=ZGVm；当匹配字段（Key）为Referer、User-Agent时，只需将目标值进行Base64编码并去掉末尾的等号=，然后再在其前面用等号=来串接，类似=YWJj。
	OptionsArr *string `json:"OptionsArr,omitnil,omitempty" name:"OptionsArr"`

	// waf版本，sparta-waf或者clb-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// CC规则类型，0表示基础规则，1表示高级规则
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 添加规则的来源事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则需要启用的SessionID
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 规则ID，新增时填0
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// url长度
	Length *uint64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 限频方式
	LimitMethod *string `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// cel表达式
	CelRule *string `json:"CelRule,omitnil,omitempty" name:"CelRule"`

	// 配置方式的逻辑操作符，and或者or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 动作灰度比例，默认值100
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 规则来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 定时任务类型：forever（永久生效）、TimedJob（定时执行）、CronJob（周期执行）
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时或周期任务时间配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则过期时间（秒级Unix时间戳），0表示永不过期
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 有效性
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`
}

type UpsertCCRuleRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// CC规则开关，0表示关闭，1表示开启
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 高级模式（是否使用Session检测），0表示不启用，1表示启用
	Advance *string `json:"Advance,omitnil,omitempty" name:"Advance"`

	// CC检测阈值
	Limit *string `json:"Limit,omitnil,omitempty" name:"Limit"`

	// CC检测周期
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 动作，20表示观察，21表示人机识别，22表示拦截，23表示精准拦截，26表示精准人机识别，27表示JS校验
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 动作有效时间，单位：秒，取值范围60~604800（即1分钟~7天）
	ValidTime *int64 `json:"ValidTime,omitnil,omitempty" name:"ValidTime"`

	// 检测Url
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 匹配方法，0表示等于，1表示前缀匹配，2表示包含，3表示不等于，6表示后缀匹配，7表示不包含
	MatchFunc *int64 `json:"MatchFunc,omitnil,omitempty" name:"MatchFunc"`

	// CC的匹配条件JSON序列化的字符串，示例：[{"key":"Method","args":["=R0VU"],"match":"0","encodeflag":true}] Key可选值为 URL、Method、Post、Referer、Cookie、User-Agent、CustomHeader、IPLocation、CaptchaRisk、CaptchaDeviceRisk、CaptchaScore，match可选值为：当Key为URL的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）。 当Key为Method的时候可选值为0（等于）、3（不等于）。 Key为Post的时候可选值为0（等于）、3（不等于），Key为Cookie的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）， 当Key为Referer的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为User-Agent的时候可选值为0（等于）、3（不等于）、1（前缀匹配）、6（后缀匹配）、2（包含）、7（不包含）、12（存在）、5（不存在）、4（内容为空）， 当Key为CustomHeader的时候可选值为0（等于）、3（不等于）、2（包含）、7（不包含）、4（内容为空）、5（不存在）。 Key为IPLocation时，可选值为13（属于）、14（不属于）。 Key为CaptchaRisk时，可选值为15（数值等于）、16（数值不等于）、13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaDeviceRisk时，可选值为13（属于）、14（不属于）、12（存在）、5（不存在）。 Key为CaptchaScore时，可选值为15（数值等于）、17（数值大于）、18（数值小于）、19（数值大于等于）、20（数值小于等于）、12（存在）、5（不存在）。args用来表示匹配内容，需要设置encodeflag为true。当匹配字段（Key）为Post、Cookie、CustomHeader时，需要将具体的参数名和参数值分别进行Base64编码并去掉末尾的等号=，然后再用等号=连接起来，类似YWJj=ZGVm；当匹配字段（Key）为Referer、User-Agent时，只需将目标值进行Base64编码并去掉末尾的等号=，然后再在其前面用等号=来串接，类似=YWJj。
	OptionsArr *string `json:"OptionsArr,omitnil,omitempty" name:"OptionsArr"`

	// waf版本，sparta-waf或者clb-waf
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// CC规则类型，0表示基础规则，1表示高级规则
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 添加规则的来源事件id
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 规则需要启用的SessionID
	SessionApplied []*int64 `json:"SessionApplied,omitnil,omitempty" name:"SessionApplied"`

	// 规则ID，新增时填0
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则创建时间
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// url长度
	Length *uint64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 限频方式
	LimitMethod *string `json:"LimitMethod,omitnil,omitempty" name:"LimitMethod"`

	// cel表达式
	CelRule *string `json:"CelRule,omitnil,omitempty" name:"CelRule"`

	// 配置方式的逻辑操作符，and或者or
	LogicalOp *string `json:"LogicalOp,omitnil,omitempty" name:"LogicalOp"`

	// 页面ID
	PageId *string `json:"PageId,omitnil,omitempty" name:"PageId"`

	// 动作灰度比例，默认值100
	ActionRatio *uint64 `json:"ActionRatio,omitnil,omitempty" name:"ActionRatio"`

	// 规则来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 定时任务类型：forever（永久生效）、TimedJob（定时执行）、CronJob（周期执行）
	JobType *string `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 定时或周期任务时间配置
	JobDateTime *JobDateTime `json:"JobDateTime,omitnil,omitempty" name:"JobDateTime"`

	// 规则过期时间（秒级Unix时间戳），0表示永不过期
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 有效性
	ValidStatus *int64 `json:"ValidStatus,omitnil,omitempty" name:"ValidStatus"`
}

func (r *UpsertCCRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertCCRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "Advance")
	delete(f, "Limit")
	delete(f, "Interval")
	delete(f, "ActionType")
	delete(f, "Priority")
	delete(f, "ValidTime")
	delete(f, "Url")
	delete(f, "MatchFunc")
	delete(f, "OptionsArr")
	delete(f, "Edition")
	delete(f, "Type")
	delete(f, "EventId")
	delete(f, "SessionApplied")
	delete(f, "RuleId")
	delete(f, "CreateTime")
	delete(f, "Length")
	delete(f, "LimitMethod")
	delete(f, "CelRule")
	delete(f, "LogicalOp")
	delete(f, "PageId")
	delete(f, "ActionRatio")
	delete(f, "Source")
	delete(f, "JobType")
	delete(f, "JobDateTime")
	delete(f, "ExpireTime")
	delete(f, "ValidStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpsertCCRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertCCRuleResponseParams struct {
	// 一般为null
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 操作的RuleId
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpsertCCRuleResponse struct {
	*tchttp.BaseResponse
	Response *UpsertCCRuleResponseParams `json:"Response"`
}

func (r *UpsertCCRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertCCRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertIpAccessControlRequestParams struct {
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// IP 参数列表，json数组由IP，source，note，action，valid_ts组成。IP对应配置的IP地址，source固定为custom值，note为注释，action值42为黑名单，40为白名单，valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	Items []*string `json:"Items,omitnil,omitempty" name:"Items"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 可选值为：batch（批量添加）、bot、cc、custom（非批量添加时的默认值）
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type UpsertIpAccessControlRequest struct {
	*tchttp.BaseRequest
	
	// 具体域名如：test.qcloudwaf.com
	// 全局域名为：global
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// IP 参数列表，json数组由IP，source，note，action，valid_ts组成。IP对应配置的IP地址，source固定为custom值，note为注释，action值42为黑名单，40为白名单，valid_ts为有效日期，值为秒级时间戳（（如1680570420代表2023-04-04 09:07:00））
	Items []*string `json:"Items,omitnil,omitempty" name:"Items"`

	// 实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// WAF实例类型，sparta-waf表示SAAS型WAF，clb-waf表示负载均衡型WAF
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 可选值为：batch（批量添加）、bot、cc、custom（非批量添加时的默认值）
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *UpsertIpAccessControlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertIpAccessControlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Items")
	delete(f, "InstanceId")
	delete(f, "Edition")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpsertIpAccessControlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertIpAccessControlResponseParams struct {
	// 添加或修改失败的条目
	FailedItems *string `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`

	// 添加或修改失败的数目
	FailedCount *int64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// 添加或修改的IP数据Id列表
	Ids []*string `json:"Ids,omitnil,omitempty" name:"Ids"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpsertIpAccessControlResponse struct {
	*tchttp.BaseResponse
	Response *UpsertIpAccessControlResponseParams `json:"Response"`
}

func (r *UpsertIpAccessControlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertIpAccessControlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertSessionRequestParams struct {
	// 域名
	// 入参限制：必填，必须为合法域名格式
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 会话来源位置
	// 取值说明：get-从URL查询参数中提取，post-从POST Body中提取，cookie-从Cookie中提取，header-从HTTP Header中提取
	// 入参限制：必填，取值范围为get/post/cookie/header
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 提取类别
	// 取值说明：location-按位置提取（使用StartOffset和EndOffset），match-按字符串匹配提取（使用KeyOrStartMat和EndMat），exact_key-按精准Key提取（使用Key字段）
	// 入参限制：必填，取值范围为location/match/exact_key
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 提取key或者起始匹配模式
	// 入参限制：最长32个字符，不允许包含MongoDB注入字符
	// 说明：当Category为match时，表示匹配的起始字符串；当Category为exact_key时，表示精确匹配的key名
	KeyOrStartMat *string `json:"KeyOrStartMat,omitnil,omitempty" name:"KeyOrStartMat"`

	// 结束匹配模式
	// 入参限制：必填，最长32个字符，不允许包含MongoDB注入字符
	// 说明：当Category为match时，表示匹配的结束字符串
	EndMat *string `json:"EndMat,omitnil,omitempty" name:"EndMat"`

	// 起始偏移位置
	// 入参限制：必填，整数字符串
	// 约束条件：EndOffset不能小于StartOffset，且EndOffset-StartOffset+1不能超过256
	// 说明：当Category为location时生效，表示从会话值中提取的起始字节位置
	StartOffset *string `json:"StartOffset,omitnil,omitempty" name:"StartOffset"`

	// 结束偏移位置
	// 入参限制：必填，整数字符串
	// 约束条件：不能小于StartOffset，且EndOffset-StartOffset+1不能超过256
	// 说明：当Category为location时生效，表示从会话值中提取的结束字节位置
	EndOffset *string `json:"EndOffset,omitnil,omitempty" name:"EndOffset"`

	// 版本
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 会话名称
	// 说明：用于标识会话的可读名称
	SessionName *string `json:"SessionName,omitnil,omitempty" name:"SessionName"`

	// 会话ID
	// 说明：传-1表示新增会话（系统自动生成ID），传已有ID表示更新该会话配置
	// 约束条件：新增时每个域名最多10条会话规则
	SessionID *int64 `json:"SessionID,omitnil,omitempty" name:"SessionID"`

	// 会话标识参数（精准匹配key）
	// 入参限制：key中"."分隔的层级不超过2层
	// 说明：当Category为exact_key时使用，表示要精确匹配的参数名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type UpsertSessionRequest struct {
	*tchttp.BaseRequest
	
	// 域名
	// 入参限制：必填，必须为合法域名格式
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 会话来源位置
	// 取值说明：get-从URL查询参数中提取，post-从POST Body中提取，cookie-从Cookie中提取，header-从HTTP Header中提取
	// 入参限制：必填，取值范围为get/post/cookie/header
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 提取类别
	// 取值说明：location-按位置提取（使用StartOffset和EndOffset），match-按字符串匹配提取（使用KeyOrStartMat和EndMat），exact_key-按精准Key提取（使用Key字段）
	// 入参限制：必填，取值范围为location/match/exact_key
	Category *string `json:"Category,omitnil,omitempty" name:"Category"`

	// 提取key或者起始匹配模式
	// 入参限制：最长32个字符，不允许包含MongoDB注入字符
	// 说明：当Category为match时，表示匹配的起始字符串；当Category为exact_key时，表示精确匹配的key名
	KeyOrStartMat *string `json:"KeyOrStartMat,omitnil,omitempty" name:"KeyOrStartMat"`

	// 结束匹配模式
	// 入参限制：必填，最长32个字符，不允许包含MongoDB注入字符
	// 说明：当Category为match时，表示匹配的结束字符串
	EndMat *string `json:"EndMat,omitnil,omitempty" name:"EndMat"`

	// 起始偏移位置
	// 入参限制：必填，整数字符串
	// 约束条件：EndOffset不能小于StartOffset，且EndOffset-StartOffset+1不能超过256
	// 说明：当Category为location时生效，表示从会话值中提取的起始字节位置
	StartOffset *string `json:"StartOffset,omitnil,omitempty" name:"StartOffset"`

	// 结束偏移位置
	// 入参限制：必填，整数字符串
	// 约束条件：不能小于StartOffset，且EndOffset-StartOffset+1不能超过256
	// 说明：当Category为location时生效，表示从会话值中提取的结束字节位置
	EndOffset *string `json:"EndOffset,omitnil,omitempty" name:"EndOffset"`

	// 版本
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// 会话名称
	// 说明：用于标识会话的可读名称
	SessionName *string `json:"SessionName,omitnil,omitempty" name:"SessionName"`

	// 会话ID
	// 说明：传-1表示新增会话（系统自动生成ID），传已有ID表示更新该会话配置
	// 约束条件：新增时每个域名最多10条会话规则
	SessionID *int64 `json:"SessionID,omitnil,omitempty" name:"SessionID"`

	// 会话标识参数（精准匹配key）
	// 入参限制：key中"."分隔的层级不超过2层
	// 说明：当Category为exact_key时使用，表示要精确匹配的参数名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *UpsertSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Domain")
	delete(f, "Source")
	delete(f, "Category")
	delete(f, "KeyOrStartMat")
	delete(f, "EndMat")
	delete(f, "StartOffset")
	delete(f, "EndOffset")
	delete(f, "Edition")
	delete(f, "SessionName")
	delete(f, "SessionID")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpsertSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpsertSessionResponseParams struct {
	// 结果
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 会话ID
	// 说明：新增时返回系统生成的SessionID，更新时返回请求中传入的SessionID
	SessionID *int64 `json:"SessionID,omitnil,omitempty" name:"SessionID"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpsertSessionResponse struct {
	*tchttp.BaseResponse
	Response *UpsertSessionResponseParams `json:"Response"`
}

func (r *UpsertSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpsertSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpstreamRule struct {
	// 匹配的关键字。目前支持host、uri两种
	KeyName *string `json:"KeyName,omitnil,omitempty" name:"KeyName"`

	// 逻辑符号。
	// equal：等于
	// not equal：不等于
	// belong：属于
	// not belong：不属于
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// 匹配的内容。equal和not equal时，数组只能有一个元素
	ContentList []*string `json:"ContentList,omitnil,omitempty" name:"ContentList"`

	// 规则匹配后生效的回源地址。
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// 回源负载均衡类型，仅多个回源地址时生效。
	// 0：轮询
	// 1：IP_HASH
	BalanceType *uint64 `json:"BalanceType,omitnil,omitempty" name:"BalanceType"`
}

type UrlDetectResult struct {
	// <p>命中的恶意URL列表</p>
	HitUrls []*UrlHitInfo `json:"HitUrls,omitnil,omitempty" name:"HitUrls"`
}

type UrlHitInfo struct {
	// <p>命中的URL</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>命中的规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>命中的规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`
}

type UserDomainInfo struct {
	// <p>用户id</p>
	Appid *uint64 `json:"Appid,omitnil,omitempty" name:"Appid"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>waf类型</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>版本</p>
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// <p>指定域名访问日志字段的开关</p>
	WriteConfig *string `json:"WriteConfig,omitnil,omitempty" name:"WriteConfig"`

	// <p>指定域名是否写cls的开关 1:写 0:不写</p>
	Cls *uint64 `json:"Cls,omitnil,omitempty" name:"Cls"`

	// <p>标记是否是混合云接入。hybrid表示混合云接入域名</p>
	CloudType *string `json:"CloudType,omitnil,omitempty" name:"CloudType"`

	// <p>标记clbwaf类型</p>
	AlbType *string `json:"AlbType,omitnil,omitempty" name:"AlbType"`

	// <p>BOT开关状态</p>
	BotStatus *int64 `json:"BotStatus,omitnil,omitempty" name:"BotStatus"`

	// <p>API开关状态</p>
	ApiStatus *int64 `json:"ApiStatus,omitnil,omitempty" name:"ApiStatus"`

	// <p>是否是四层clbwaf域名</p>
	IsREIP *int64 `json:"IsREIP,omitnil,omitempty" name:"IsREIP"`
}

type UserSignatureRule struct {
	// 特征ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 规则开关
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 主类ID
	MainClassID *string `json:"MainClassID,omitnil,omitempty" name:"MainClassID"`

	// 子类ID
	SubClassID *string `json:"SubClassID,omitnil,omitempty" name:"SubClassID"`

	// CVE ID
	CveID *string `json:"CveID,omitnil,omitempty" name:"CveID"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 主类名字，根据Language字段输出中文/英文
	MainClassName *string `json:"MainClassName,omitnil,omitempty" name:"MainClassName"`

	// 子类名字，根据Language字段输出中文/英文，若子类id为00000000，此字段为空
	SubClassName *string `json:"SubClassName,omitnil,omitempty" name:"SubClassName"`

	// 规则描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 0/1
	Reason *int64 `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 1: 高危 2:中危 3:低危
	RiskLevel *int64 `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`
}

type UserWhiteRule struct {
	// 白名单的id
	WhiteRuleId *uint64 `json:"WhiteRuleId,omitnil,omitempty" name:"WhiteRuleId"`

	// 规则id
	SignatureId *string `json:"SignatureId,omitnil,omitempty" name:"SignatureId"`

	// 状态
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 匹配域
	MatchField *string `json:"MatchField,omitnil,omitempty" name:"MatchField"`

	// 匹配参数
	MatchParams *string `json:"MatchParams,omitnil,omitempty" name:"MatchParams"`

	// 匹配方法
	MatchMethod *string `json:"MatchMethod,omitnil,omitempty" name:"MatchMethod"`

	// 匹配内容
	MatchContent *string `json:"MatchContent,omitnil,omitempty" name:"MatchContent"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 规则ID列表
	SignatureIds []*string `json:"SignatureIds,omitnil,omitempty" name:"SignatureIds"`

	// 大类规则ID列表
	TypeIds []*string `json:"TypeIds,omitnil,omitempty" name:"TypeIds"`

	// 大类规则ID
	TypeId *string `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// 0:按照特定规则ID加白, 1:按照规则类型加白
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 规则名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 匹配规则列表
	MatchInfo []*UserWhiteRuleItem `json:"MatchInfo,omitnil,omitempty" name:"MatchInfo"`

	// MatchInfo字符串
	MatchInfoStr *string `json:"MatchInfoStr,omitnil,omitempty" name:"MatchInfoStr"`
}

type UserWhiteRuleItem struct {
	// 匹配域
	MatchField *string `json:"MatchField,omitnil,omitempty" name:"MatchField"`

	// 匹配方法
	MatchMethod *string `json:"MatchMethod,omitnil,omitempty" name:"MatchMethod"`

	// 匹配内容
	MatchContent *string `json:"MatchContent,omitnil,omitempty" name:"MatchContent"`

	// 匹配参数名
	MatchParams *string `json:"MatchParams,omitnil,omitempty" name:"MatchParams"`
}

type ValueLevel struct {
	// 标签，如政治等
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 敏感度
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`
}

type VipInfo struct {
	// VIP地址
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// waf实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 创建时间
	InstanceCreateTime *string `json:"InstanceCreateTime,omitnil,omitempty" name:"InstanceCreateTime"`

	// 地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 地域ID
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// ip运营商类型
	ISP *string `json:"ISP,omitnil,omitempty" name:"ISP"`

	// ip类型
	VipType *string `json:"VipType,omitnil,omitempty" name:"VipType"`

	// 域名信息
	AddressName *string `json:"AddressName,omitnil,omitempty" name:"AddressName"`
}

type WafRuleLimit struct {
	// 自定义CC的规格
	CC *uint64 `json:"CC,omitnil,omitempty" name:"CC"`

	// 自定义策略的规格
	CustomRule *uint64 `json:"CustomRule,omitnil,omitempty" name:"CustomRule"`

	// 黑白名单的规格
	IPControl *uint64 `json:"IPControl,omitnil,omitempty" name:"IPControl"`

	// 信息防泄漏的规格
	AntiLeak *uint64 `json:"AntiLeak,omitnil,omitempty" name:"AntiLeak"`

	// 防篡改的规格
	AntiTamper *uint64 `json:"AntiTamper,omitnil,omitempty" name:"AntiTamper"`

	// 紧急CC的规格
	AutoCC *uint64 `json:"AutoCC,omitnil,omitempty" name:"AutoCC"`

	// 地域封禁的规格
	AreaBan *uint64 `json:"AreaBan,omitnil,omitempty" name:"AreaBan"`

	// 自定义CC中配置session
	CCSession *uint64 `json:"CCSession,omitnil,omitempty" name:"CCSession"`

	// AI的规格
	AI *uint64 `json:"AI,omitnil,omitempty" name:"AI"`

	// 精准白名单的规格
	CustomWhite *uint64 `json:"CustomWhite,omitnil,omitempty" name:"CustomWhite"`

	// api安全的规格
	ApiSecurity *uint64 `json:"ApiSecurity,omitnil,omitempty" name:"ApiSecurity"`

	// 客户端流量标记的规格
	ClientMsg *uint64 `json:"ClientMsg,omitnil,omitempty" name:"ClientMsg"`

	// 流量标记的规格
	TrafficMarking *uint64 `json:"TrafficMarking,omitnil,omitempty" name:"TrafficMarking"`

	// 批量cc
	BatchCC *uint64 `json:"BatchCC,omitnil,omitempty" name:"BatchCC"`

	// 批量session
	BatchSession *uint64 `json:"BatchSession,omitnil,omitempty" name:"BatchSession"`
}

type WafThreatenIntelligenceDetails struct {
	// 封禁属性标签
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 封禁模组启用状态
	DefenseStatus *int64 `json:"DefenseStatus,omitnil,omitempty" name:"DefenseStatus"`

	// 最后更新时间
	LastUpdateTime *string `json:"LastUpdateTime,omitnil,omitempty" name:"LastUpdateTime"`
}

type WebshellStatus struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// webshell开关，1：开。0：关。2：观察
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}