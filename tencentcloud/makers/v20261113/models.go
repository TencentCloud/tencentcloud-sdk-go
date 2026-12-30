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

package v20261113

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AgentMetricChart struct {
	// <p>图表标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>图表标题</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>单位</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>是否多条曲线</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsMultiLine *bool `json:"IsMultiLine,omitnil,omitempty" name:"IsMultiLine"`

	// <p>时序数据点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Series []*AgentMetricPoint `json:"Series,omitnil,omitempty" name:"Series"`
}

type AgentMetricPoint struct {
	// <p>Unix 秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *int64 `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>指标值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *float64 `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>多曲线场景下的序列名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type AgentOverviewItem struct {
	// <p>指标标识，如 agent_call、model_call、model_error_rate、model_avg_latency、token_total、avg_token_per_model</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>指标展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>指标数值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>单位，如 %、s</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>环比/同比变化百分比</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Yoy *float64 `json:"Yoy,omitnil,omitempty" name:"Yoy"`

	// <p>变化语义：higherIsBetter 或 lowerIsBetter</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeltaSemantic *string `json:"DeltaSemantic,omitnil,omitempty" name:"DeltaSemantic"`
}

type AgentZoneProjectMetric struct {
	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>Agent 调用次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AgentCall *int64 `json:"AgentCall,omitnil,omitempty" name:"AgentCall"`

	// <p>模型调用次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelCall *int64 `json:"ModelCall,omitnil,omitempty" name:"ModelCall"`
}

type AnalysisFilter struct {
	// <p>过滤字段名，如 domain、host、functionName</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>运算符：equals、notEquals、include、notInclude、startWith、notStartWith、endWith、notEndWith</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>过滤值列表</p>
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type BindDatabaseRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p><p>库 ID。只有 READY 可以绑</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID。与库须在同一站点</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境变量前缀，以字母开头，仅含字母、数字和下划线，最长 63 个字符；同一项目内唯一。 默认为 MY_PG。</p><p>环境变量前缀，默认 MY_PG。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

type BindDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p><p>库 ID。只有 READY 可以绑</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID。与库须在同一站点</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境变量前缀，以字母开头，仅含字母、数字和下划线，最长 63 个字符；同一项目内唯一。 默认为 MY_PG。</p><p>环境变量前缀，默认 MY_PG。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

func (r *BindDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	delete(f, "Alias")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDatabaseResponseParams struct {
	// <p>绑定记录 ID，以 pgbind- 开头。</p><p>绑定记录 ID，pgbind- 开头</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定的环境变量前缀。</p><p>别名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>创建时间。</p><p>创建时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *BindDatabaseResponseParams `json:"Response"`
}

func (r *BindDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindKVNamespaceToProjectRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>同一站点下的项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定变量名，1–63 位字母、数字或下划线，不能以数字开头；精确名称 MAKERS_KV_CACHE 为缓存保留名（区分大小写）</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type BindKVNamespaceToProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>同一站点下的项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定变量名，1–63 位字母、数字或下划线，不能以数字开头；精确名称 MAKERS_KV_CACHE 为缓存保留名（区分大小写）</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

func (r *BindKVNamespaceToProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindKVNamespaceToProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	delete(f, "VarName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindKVNamespaceToProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindKVNamespaceToProjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindKVNamespaceToProjectResponse struct {
	*tchttp.BaseResponse
	Response *BindKVNamespaceToProjectResponseParams `json:"Response"`
}

func (r *BindKVNamespaceToProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindKVNamespaceToProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BlobStoragePoint struct {
	// <p>快照时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SnapshotTime *string `json:"SnapshotTime,omitnil,omitempty" name:"SnapshotTime"`

	// <p>存储总大小（字节）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalSizeBytes *int64 `json:"TotalSizeBytes,omitnil,omitempty" name:"TotalSizeBytes"`

	// <p>对象总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ObjectCount *int64 `json:"ObjectCount,omitnil,omitempty" name:"ObjectCount"`
}

type BlobTimeSeriesItem struct {
	// <p>时间桶标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeBucket *string `json:"TimeBucket,omitnil,omitempty" name:"TimeBucket"`

	// <p>简单操作（读）次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SimpleOps *int64 `json:"SimpleOps,omitnil,omitempty" name:"SimpleOps"`

	// <p>复杂操作（写）次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ComplexOps *int64 `json:"ComplexOps,omitnil,omitempty" name:"ComplexOps"`

	// <p>外网出流量（字节）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EgressBytes *int64 `json:"EgressBytes,omitnil,omitempty" name:"EgressBytes"`

	// <p>入流量（字节）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IngressBytes *int64 `json:"IngressBytes,omitnil,omitempty" name:"IngressBytes"`
}

// Predefined struct for user
type BlockProjectRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>操作类型，目前支持 Ban表示封禁项目， Normal表示解封项目。</p><p>枚举值：</p><ul><li>Ban： 表示封禁项目</li><li>Normal： 表示解封项目</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type BlockProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>操作类型，目前支持 Ban表示封禁项目， Normal表示解封项目。</p><p>枚举值：</p><ul><li>Ban： 表示封禁项目</li><li>Normal： 表示解封项目</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *BlockProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BlockProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BlockProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BlockProjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BlockProjectResponse struct {
	*tchttp.BaseResponse
	Response *BlockProjectResponseParams `json:"Response"`
}

func (r *BlockProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BlockProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDeploymentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署 ID。只能取消 Pending 或 Process 状态的部署</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type CancelDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署 ID。只能取消 Pending 或 Process 状态的部署</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *CancelDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDeploymentResponseParams struct {
	// <p>已取消的部署 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *CancelDeploymentResponseParams `json:"Response"`
}

func (r *CancelDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CloudFunctionErrorRatePoint struct {
	// <p>桶起点 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>错误请求数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorCount *int64 `json:"ErrorCount,omitnil,omitempty" name:"ErrorCount"`

	// <p>总请求数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>错误率（0~1）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorRate *float64 `json:"ErrorRate,omitnil,omitempty" name:"ErrorRate"`
}

type CloudFunctionMaxAvgPoint struct {
	// <p>桶起点 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>区间峰值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Max *float64 `json:"Max,omitnil,omitempty" name:"Max"`

	// <p>区间均值，无调用时为 null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Avg *float64 `json:"Avg,omitnil,omitempty" name:"Avg"`
}

type CloudFunctionMemDurationPoint struct {
	// <p>桶起点 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>资源使用量（MB·ms）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sum *float64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// <p>计费口径 GB·s</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GbSeconds *float64 `json:"GbSeconds,omitnil,omitempty" name:"GbSeconds"`
}

type CloudFunctionMetricsData struct {
	// <p>聚合粒度：5min、hour、day</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>站点大区：mainland、intl</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>项目类型回显：cloud_function 或 agent，未传为 null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>查询作用域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Scope *CloudFunctionMetricsScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>对齐后的查询起始 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>对齐后的查询结束 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>各指标时序数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Series *CloudFunctionMetricsSeries `json:"Series,omitnil,omitempty" name:"Series"`
}

type CloudFunctionMetricsScope struct {
	// <p>账号 AppId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>站点 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type CloudFunctionMetricsSeries struct {
	// <p>调用次数时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestCount []*CloudFunctionRequestCountPoint `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>执行时长（ms）时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Duration []*CloudFunctionMaxAvgPoint `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>内存占用时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemUsage []*CloudFunctionMaxAvgPoint `json:"MemUsage,omitnil,omitempty" name:"MemUsage"`

	// <p>资源使用量时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemDuration []*CloudFunctionMemDurationPoint `json:"MemDuration,omitnil,omitempty" name:"MemDuration"`

	// <p>状态码分布时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StatusCode []*CloudFunctionStatusCodePoint `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// <p>请求路径 Top 列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PathTop []*CloudFunctionPathTopItem `json:"PathTop,omitnil,omitempty" name:"PathTop"`

	// <p>错误率时序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorRate []*CloudFunctionErrorRatePoint `json:"ErrorRate,omitnil,omitempty" name:"ErrorRate"`
}

type CloudFunctionPathTopItem struct {
	// <p>请求路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>调用次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Calls *int64 `json:"Calls,omitnil,omitempty" name:"Calls"`
}

type CloudFunctionProjectRequestCountData struct {
	// <p>站点大区：mainland、intl</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>查询作用域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Scope *CloudFunctionProjectRequestCountScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>对齐后的查询起始 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>对齐后的查询结束 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>按请求数倒序的项目列表，最多 1000 条</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*CloudFunctionProjectRequestCountItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type CloudFunctionProjectRequestCountItem struct {
	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>时间范围内总请求数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`
}

type CloudFunctionProjectRequestCountScope struct {
	// <p>账号 AppId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>站点 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目类型：cloud_function 或 agent</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

type CloudFunctionRequestCountPoint struct {
	// <p>桶起点 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>调用次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type CloudFunctionStatusCodePoint struct {
	// <p>桶起点 UTC 毫秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>2xx 次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code2xx *int64 `json:"Code2xx,omitnil,omitempty" name:"Code2xx"`

	// <p>3xx 次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code3xx *int64 `json:"Code3xx,omitnil,omitempty" name:"Code3xx"`

	// <p>4xx 次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code4xx *int64 `json:"Code4xx,omitnil,omitempty" name:"Code4xx"`

	// <p>5xx 次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code5xx *int64 `json:"Code5xx,omitnil,omitempty" name:"Code5xx"`
}

type CosCredentials struct {
	// <p>临时 SecretId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TmpSecretId *string `json:"TmpSecretId,omitnil,omitempty" name:"TmpSecretId"`

	// <p>临时 SecretKey</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TmpSecretKey *string `json:"TmpSecretKey,omitnil,omitempty" name:"TmpSecretKey"`

	// <p>临时 Token</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

// Predefined struct for user
type CreateDatabaseRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库名 1–31 字符，小写字母开头，仅含小写字母、数字或下划线，不允许保留字。</p><p>数据库名称。最长 31，^[a-z][a-z0-9_]{0,30}$，且不能是保留字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据库地域：ap-guangzhou 或 ap-singapore。不能用公共参数 Region 替代。</p><p>库所在地域。ap-guangzhou、ap-singapore</p>
	DatabaseRegion *string `json:"DatabaseRegion,omitnil,omitempty" name:"DatabaseRegion"`

	// <p>要绑定的项目 ID。省略则不绑定。</p><p>项目 ID。缺省不绑定；传入则库 READY 后绑定，别名缺省为 Name</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定别名，只在指定 ProjectId 时生效；默认为 Name，同一项目内唯一。</p><p>只在同时传入 ProjectId 时生效。缺省为 Name。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>展示名，最长 128，默认等于 Name。</p><p>展示名。最长 128，默认等于 Name</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

type CreateDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库名 1–31 字符，小写字母开头，仅含小写字母、数字或下划线，不允许保留字。</p><p>数据库名称。最长 31，^[a-z][a-z0-9_]{0,30}$，且不能是保留字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据库地域：ap-guangzhou 或 ap-singapore。不能用公共参数 Region 替代。</p><p>库所在地域。ap-guangzhou、ap-singapore</p>
	DatabaseRegion *string `json:"DatabaseRegion,omitnil,omitempty" name:"DatabaseRegion"`

	// <p>要绑定的项目 ID。省略则不绑定。</p><p>项目 ID。缺省不绑定；传入则库 READY 后绑定，别名缺省为 Name</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定别名，只在指定 ProjectId 时生效；默认为 Name，同一项目内唯一。</p><p>只在同时传入 ProjectId 时生效。缺省为 Name。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>展示名，最长 128，默认等于 Name。</p><p>展示名。最长 128，默认等于 Name</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

func (r *CreateDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "DatabaseRegion")
	delete(f, "ProjectId")
	delete(f, "Alias")
	delete(f, "DisplayName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDatabaseResponseParams struct {
	// <p>平台托管 PostgreSQL 的库 ID。</p><p>平台托管 PostgreSQL 的库 ID，makers- 加 8 位小写字母或数字</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>数据库名称。</p><p>数据库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据库展示名称。</p><p>展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>生效套餐，配额按此套餐计算。</p><p>按站点推导的套餐。plan-free、plan-makers-pro、plan-makers-business。库数上限按这个套餐算</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>数据库所在地域，不是公共请求接入地域。</p><p>库所在地域。ap-guangzhou、ap-singapore。这是库地域，不是公共参数 Region</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>数据库归属工作空间。</p><p>库归属站点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库状态：CREATING、READY、MIGRATING、DELETING、DELETED 或 FAILED。</p><p>库状态。CREATING、READY、MIGRATING、DELETING、DELETED、FAILED</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>建库失败码，例如 ProvisionFailed；成功时为 null。</p><p>失败码。成功时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>是否因存储超限被设为只读；读取失败时为 false。</p><p>存储达到配额、库已被设为只读时为 true。查询失败按 false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API 主机名；不可用时不返回。</p><p>Data API 主机名。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API 地址；不可用时不返回。</p><p>Data API 地址，https://{DataApiHost}/rest/v1。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Data API 可公开密钥，以 pk_ 开头；没有时不返回。</p><p>Data API 可公开密钥，pk_ 开头。台账里没有时不返回。sk_ 只在 RevealDatabaseCredential 下发</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>创建时间。</p><p>创建时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>最后修改时间。</p><p>最后修改时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *CreateDatabaseResponseParams `json:"Response"`
}

func (r *CreateDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>触发来源。Github、ReDeploy、Api、Webhook、Upload、Coding、Gitee、Gitlab</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>环境 slug。Production、Preview 或自定义环境</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>代码来源。上传制品传 Upload</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>制品类型。Zip 或 Folder</p>
	DistType *string `json:"DistType,omitnil,omitempty" name:"DistType"`

	// <p>已上传制品在临时桶中的对象路径</p>
	TempBucketPath *string `json:"TempBucketPath,omitnil,omitempty" name:"TempBucketPath"`

	// <p>构建分支</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>提交哈希</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>提交说明</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>构建来源</p>
	BuildFrom *string `json:"BuildFrom,omitnil,omitempty" name:"BuildFrom"`

	// <p>模板 ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>构建规格。当前服务端仍从 edgeone.json 读取，此字段先保留</p>
	CiSpec *string `json:"CiSpec,omitnil,omitempty" name:"CiSpec"`
}

type CreateDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>触发来源。Github、ReDeploy、Api、Webhook、Upload、Coding、Gitee、Gitlab</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>环境 slug。Production、Preview 或自定义环境</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>代码来源。上传制品传 Upload</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>制品类型。Zip 或 Folder</p>
	DistType *string `json:"DistType,omitnil,omitempty" name:"DistType"`

	// <p>已上传制品在临时桶中的对象路径</p>
	TempBucketPath *string `json:"TempBucketPath,omitnil,omitempty" name:"TempBucketPath"`

	// <p>构建分支</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>提交哈希</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>提交说明</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>构建来源</p>
	BuildFrom *string `json:"BuildFrom,omitnil,omitempty" name:"BuildFrom"`

	// <p>模板 ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>构建规格。当前服务端仍从 edgeone.json 读取，此字段先保留</p>
	CiSpec *string `json:"CiSpec,omitnil,omitempty" name:"CiSpec"`
}

func (r *CreateDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "ViaMeta")
	delete(f, "Env")
	delete(f, "Provider")
	delete(f, "DistType")
	delete(f, "TempBucketPath")
	delete(f, "RepoBranch")
	delete(f, "RepoCommitHash")
	delete(f, "RepoCommitMsg")
	delete(f, "BuildFrom")
	delete(f, "TemplateId")
	delete(f, "CiSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentResponseParams struct {
	// <p>部署 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeploymentResponseParams `json:"Response"`
}

func (r *CreateDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEnvironmentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境名称，2~32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>环境标识，2~32 个字符，仅支持字母、数字和中划线，且必须以字母或数字开头和结尾；项目内唯一（不区分大小写）。不传时由 Name 自动生成</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>关联的 Git 分支规则列表，支持 glob 通配符，单条最长 255 个字符；不能与项目内其他环境的分支规则重叠。不传默认为空</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>推送关联分支时是否自动部署，默认 false</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>环境专属环境变量，创建后作用域固定为当前环境</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type CreateEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境名称，2~32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>环境标识，2~32 个字符，仅支持字母、数字和中划线，且必须以字母或数字开头和结尾；项目内唯一（不区分大小写）。不传时由 Name 自动生成</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>关联的 Git 分支规则列表，支持 glob 通配符，单条最长 255 个字符；不能与项目内其他环境的分支规则重叠。不传默认为空</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>推送关联分支时是否自动部署，默认 false</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>环境专属环境变量，创建后作用域固定为当前环境</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *CreateEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Name")
	delete(f, "Slug")
	delete(f, "Branches")
	delete(f, "AutoDeploy")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEnvironmentResponseParams struct {
	// <p>创建成功的环境标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *CreateEnvironmentResponseParams `json:"Response"`
}

func (r *CreateEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEventSubscriptionsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>订阅的事件类型列表，至少 1 个。取值：deployment.created（部署创建）、deployment.building（部署构建中）、deployment.succeeded（部署成功）、deployment.failed（部署失败）、deployment.promoted（部署发布）、project.created（项目创建）、project.deleted（项目删除）、project.updated（项目更新）、domain.added（域名添加）、domain.verified（域名验证通过）、domain.ssl.issued（域名证书签发）</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>通知方式。取值：webhook（Webhook 推送）、internal（站内信）</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>订阅的项目 ID 列表，单个 ID 长度 6~64。不传表示订阅站点下全部项目（含后续新建项目）</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Webhook 推送地址，必须以 http:// 或 https:// 开头，最长 500 个字符。NotificationType 为 webhook 时必填</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook 鉴权 Token，长度 8~128，推送时携带供接收方校验来源。不传时自动生成并在出参中返回</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>是否启用订阅，默认 true</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type CreateEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>订阅的事件类型列表，至少 1 个。取值：deployment.created（部署创建）、deployment.building（部署构建中）、deployment.succeeded（部署成功）、deployment.failed（部署失败）、deployment.promoted（部署发布）、project.created（项目创建）、project.deleted（项目删除）、project.updated（项目更新）、domain.added（域名添加）、domain.verified（域名验证通过）、domain.ssl.issued（域名证书签发）</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>通知方式。取值：webhook（Webhook 推送）、internal（站内信）</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>订阅的项目 ID 列表，单个 ID 长度 6~64。不传表示订阅站点下全部项目（含后续新建项目）</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Webhook 推送地址，必须以 http:// 或 https:// 开头，最长 500 个字符。NotificationType 为 webhook 时必填</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook 鉴权 Token，长度 8~128，推送时携带供接收方校验来源。不传时自动生成并在出参中返回</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>是否启用订阅，默认 true</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *CreateEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "EventTypes")
	delete(f, "NotificationType")
	delete(f, "ProjectIds")
	delete(f, "TargetUrl")
	delete(f, "WebhookToken")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEventSubscriptionsResponseParams struct {
	// <p>订阅 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>Webhook 鉴权 Token。请妥善保存，查询接口不会再返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *CreateEventSubscriptionsResponseParams `json:"Response"`
}

func (r *CreateEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKVNamespaceRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>命名空间名称，1–50 位 ASCII 字母、数字、下划线或短横线；短横线不能位于首尾，也不能连续</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type CreateKVNamespaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>命名空间名称，1–50 位 ASCII 字母、数字、下划线或短横线；短横线不能位于首尾，也不能连续</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *CreateKVNamespaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKVNamespaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateKVNamespaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKVNamespaceResponseParams struct {
	// <p>新创建命名空间的 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateKVNamespaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateKVNamespaceResponseParams `json:"Response"`
}

func (r *CreateKVNamespaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKVNamespaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProjectRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建来源。Template、Custom、CLI、Guest</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>代码来源。Upload、Github、Gitee、Gitlab、Coding</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>接入方标识</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>加速区域。mainland、overseas、global</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Node.js 版本。14.21.3、16.20.2、18.20.4、20.18.0、22.11.0、22.17.1、22.21.1、24.5.0、24.11.0、24.18.0</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>项目根目录</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>构建产物目录</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>构建命令</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>安装命令</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>框架</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>模板 ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>仓库地址</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>仓库所有者</p>
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>仓库名称</p>
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>生产分支</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>初始环境变量</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Coding 命名空间。Provider 为 Coding 时使用</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Coding 项目 ID。Provider 为 Coding 时使用</p>
	CodingProjectId *int64 `json:"CodingProjectId,omitnil,omitempty" name:"CodingProjectId"`

	// <p>构建规格</p><p>枚举值：</p><ul><li>standard： 4C6G，默认档，所有套餐可用</li><li>enhanced： 8C14G，专业版及以上可用；低配套餐声明时按 standard 处理并提示升级</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type CreateProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建来源。Template、Custom、CLI、Guest</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>代码来源。Upload、Github、Gitee、Gitlab、Coding</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>接入方标识</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>加速区域。mainland、overseas、global</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Node.js 版本。14.21.3、16.20.2、18.20.4、20.18.0、22.11.0、22.17.1、22.21.1、24.5.0、24.11.0、24.18.0</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>项目根目录</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>构建产物目录</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>构建命令</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>安装命令</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>框架</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>模板 ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>仓库地址</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>仓库所有者</p>
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>仓库名称</p>
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>生产分支</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>初始环境变量</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Coding 命名空间。Provider 为 Coding 时使用</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Coding 项目 ID。Provider 为 Coding 时使用</p>
	CodingProjectId *int64 `json:"CodingProjectId,omitnil,omitempty" name:"CodingProjectId"`

	// <p>构建规格</p><p>枚举值：</p><ul><li>standard： 4C6G，默认档，所有套餐可用</li><li>enhanced： 8C14G，专业版及以上可用；低配套餐声明时按 standard 处理并提示升级</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

func (r *CreateProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "Channel")
	delete(f, "Provider")
	delete(f, "Source")
	delete(f, "Area")
	delete(f, "NodeJsVersion")
	delete(f, "RootDir")
	delete(f, "OutputDir")
	delete(f, "BuildCmd")
	delete(f, "InstallCmd")
	delete(f, "Framework")
	delete(f, "TemplateId")
	delete(f, "RepoUrl")
	delete(f, "RepoOwner")
	delete(f, "RepoName")
	delete(f, "RepoBranch")
	delete(f, "EnvVars")
	delete(f, "Namespace")
	delete(f, "CodingProjectId")
	delete(f, "BuildMachine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProjectResponseParams struct {
	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProjectResponse struct {
	*tchttp.BaseResponse
	Response *CreateProjectResponseParams `json:"Response"`
}

func (r *CreateProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTenantTokenRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Token 名称，1 到 128 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>租户 ID，最长 64 个字符。子 Token 只能访问用同一 TenantId 创建的项目</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`

	// <p>有效期，从签发时起算</p><p>取值范围：[10, 315360000]</p><p>单位：秒</p>
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`
}

type CreateTenantTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Token 名称，1 到 128 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>租户 ID，最长 64 个字符。子 Token 只能访问用同一 TenantId 创建的项目</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`

	// <p>有效期，从签发时起算</p><p>取值范围：[10, 315360000]</p><p>单位：秒</p>
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`
}

func (r *CreateTenantTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTenantTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "TenantId")
	delete(f, "Expired")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTenantTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTenantTokenResponseParams struct {
	// <p>签发的子 Token</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TokenData *TenantTokenData `json:"TokenData,omitnil,omitempty" name:"TokenData"`

	// <p>账号 AppId</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>主账号 Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>调用方子账号 Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTenantTokenResponse struct {
	*tchttp.BaseResponse
	Response *CreateTenantTokenResponseParams `json:"Response"`
}

func (r *CreateTenantTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTenantTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateZoneCustomDomainRequestParams struct {
	// <p>站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>自定义域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>环境 slug。不传时由后端决定</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type CreateZoneCustomDomainRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>自定义域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>环境 slug。不传时由后端决定</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *CreateZoneCustomDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateZoneCustomDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Domain")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateZoneCustomDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateZoneCustomDomainResponseParams struct {
	// <p>域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名配置 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateZoneCustomDomainResponse struct {
	*tchttp.BaseResponse
	Response *CreateZoneCustomDomainResponseParams `json:"Response"`
}

func (r *CreateZoneCustomDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateZoneCustomDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomDomainInput struct {
	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>证书 ID</p>
	CertificateId *string `json:"CertificateId,omitnil,omitempty" name:"CertificateId"`

	// <p>校验状态。Verify、Pass、Fail</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否不申请证书</p>
	NoCertificate *bool `json:"NoCertificate,omitnil,omitempty" name:"NoCertificate"`
}

type CustomDomainItem struct {
	// <p>域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type Database struct {
	// <p>平台托管 PostgreSQL 的库 ID，makers- 加 8 位小写字母或数字</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>数据库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>按站点推导的套餐。plan-free、plan-makers-pro、plan-makers-business。库数上限按这个套餐算</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>库所在地域。ap-guangzhou、ap-singapore。这是库地域，不是公共参数 Region</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>库归属站点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库状态。CREATING、READY、MIGRATING、DELETING、DELETED、FAILED</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>失败码。成功时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>存储达到配额、库已被设为只读时为 true。查询失败按 false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API 主机名。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API 地址，https://{DataApiHost}/rest/v1。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Data API 可公开密钥，pk_ 开头。台账里没有时不返回。sk_ 只在 RevealDatabaseCredential 下发</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>创建时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>最后修改时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type DatabaseBinding struct {
	// <p>绑定记录 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境变量前缀</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>绑定时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`
}

type DatabaseFilter struct {
	// <p>库名前缀匹配，LIKE 通配符已转义。最长 64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>精确匹配。CREATING、READY、MIGRATING、DELETING、FAILED。不接受 DELETED</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>库地域精确匹配。ap-guangzhou、ap-singapore</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>站点精确匹配。最长 64</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DatabaseTable struct {
	// <p>表名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>BASE TABLE、VIEW 等</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

// Predefined struct for user
type DeleteDatabaseRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DeleteDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DeleteDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDatabaseResponseParams struct {
	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>成功时为 DELETED。</p><p>成功为 DELETED</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDatabaseResponseParams `json:"Response"`
}

func (r *DeleteDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要删除的环境标识（不区分大小写）</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`
}

type DeleteEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要删除的环境标识（不区分大小写）</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`
}

func (r *DeleteEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Slug")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEnvironmentResponseParams `json:"Response"`
}

func (r *DeleteEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEventSubscriptionsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要删除的订阅 ID 列表，每项为数字字符串，最多 100 个</p>
	SubscriptionIds []*string `json:"SubscriptionIds,omitnil,omitempty" name:"SubscriptionIds"`
}

type DeleteEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要删除的订阅 ID 列表，每项为数字字符串，最多 100 个</p>
	SubscriptionIds []*string `json:"SubscriptionIds,omitnil,omitempty" name:"SubscriptionIds"`
}

func (r *DeleteEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "SubscriptionIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEventSubscriptionsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEventSubscriptionsResponseParams `json:"Response"`
}

func (r *DeleteEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVNamespaceRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`
}

type DeleteKVNamespaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`
}

func (r *DeleteKVNamespaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVNamespaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteKVNamespaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVNamespaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteKVNamespaceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteKVNamespaceResponseParams `json:"Response"`
}

func (r *DeleteKVNamespaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVNamespaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVRecordRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type DeleteKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *DeleteKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *DeleteKVRecordResponseParams `json:"Response"`
}

func (r *DeleteKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePlatformMiddlewareRequestParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DeletePlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DeletePlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePlatformMiddlewareResponseParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>中间件生效状态。false为中间件已下线。</p>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *DeletePlatformMiddlewareResponseParams `json:"Response"`
}

func (r *DeletePlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectCustomDomainsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要解绑的域名</p>
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

type DeleteProjectCustomDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要解绑的域名</p>
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

func (r *DeleteProjectCustomDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectCustomDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "CustomDomains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectCustomDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectCustomDomainsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectCustomDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectCustomDomainsResponseParams `json:"Response"`
}

func (r *DeleteProjectCustomDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectCustomDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectEnvsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要删除的环境变量。传 Key（或 Id），Value 必填但不参与匹配</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type DeleteProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要删除的环境变量。传 Key（或 Id），Value 必填但不参与匹配</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *DeleteProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectEnvsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectEnvsResponseParams `json:"Response"`
}

func (r *DeleteProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DeleteProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DeleteProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectResponseParams `json:"Response"`
}

func (r *DeleteProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokensRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要删除的 Token ID 列表</p>
	TokenIds []*string `json:"TokenIds,omitnil,omitempty" name:"TokenIds"`

	// <p>租户 ID。传了就作废该租户下的全部子 Token</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`
}

type DeleteTokensRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要删除的 Token ID 列表</p>
	TokenIds []*string `json:"TokenIds,omitnil,omitempty" name:"TokenIds"`

	// <p>租户 ID。传了就作废该租户下的全部子 Token</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`
}

func (r *DeleteTokensRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokensRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "TokenIds")
	delete(f, "TenantId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTokensRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokensResponseParams struct {
	// <p>删除的 Token 数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeleteCount *int64 `json:"DeleteCount,omitnil,omitempty" name:"DeleteCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTokensResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTokensResponseParams `json:"Response"`
}

func (r *DeleteTokensResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokensResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Deployment struct {
	// <p>部署 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Success、Failed、Process、Invalid、Pending、Timeout、Cancelled</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>部署被移除前的原始状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OriginalStatus *string `json:"OriginalStatus,omitnil,omitempty" name:"OriginalStatus"`

	// <p>构建退出码，0 表示成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>构建耗时，单位毫秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuildCost *string `json:"BuildCost,omitnil,omitempty" name:"BuildCost"`

	// <p>触发来源。Github、ReDeploy、Api、Coding、Gitee、Upload、Gitlab</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>环境 slug</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>分支</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>提交哈希</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>提交说明</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>本次部署的访问地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`

	// <p>项目默认域名地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectUrl *string `json:"ProjectUrl,omitnil,omitempty" name:"ProjectUrl"`

	// <p>是否为当前生产版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedInProd *bool `json:"UsedInProd,omitnil,omitempty" name:"UsedInProd"`

	// <p>封面地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>路由配置，JSON 字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaData *string `json:"MetaData,omitnil,omitempty" name:"MetaData"`

	// <p>本次部署使用的仓库地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DplRepoUrl *string `json:"DplRepoUrl,omitnil,omitempty" name:"DplRepoUrl"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type DeploymentFilter struct {
	// <p>过滤字段。ProjectId、DeploymentId、Name、Status、StartTime、EndTime、RepoBranch</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type DescribeAgentMetricsByZoneRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，Unix 秒（与 EndTime 配合；不传时按 TimeRange 生效）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，Unix 秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>快捷时间范围：15min、30min、1hour、6hour、24hour、3day、7day、14day、30day，默认 24hour</p>
	TimeRange *string `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// <p>环境过滤：all、production、preview，默认 all</p>
	Environment *string `json:"Environment,omitnil,omitempty" name:"Environment"`

	// <p>页号（从 0 起，跳过条数 = Offset × Limit），仅作用于 Projects 明细</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页项目数上限（1~100，默认 10），仅作用于 Projects 明细</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAgentMetricsByZoneRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，Unix 秒（与 EndTime 配合；不传时按 TimeRange 生效）</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，Unix 秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>快捷时间范围：15min、30min、1hour、6hour、24hour、3day、7day、14day、30day，默认 24hour</p>
	TimeRange *string `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// <p>环境过滤：all、production、preview，默认 all</p>
	Environment *string `json:"Environment,omitnil,omitempty" name:"Environment"`

	// <p>页号（从 0 起，跳过条数 = Offset × Limit），仅作用于 Projects 明细</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页项目数上限（1~100，默认 10），仅作用于 Projects 明细</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAgentMetricsByZoneRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentMetricsByZoneRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "TimeRange")
	delete(f, "Environment")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentMetricsByZoneRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentMetricsByZoneResponseParams struct {
	// <p>概览 KPI 指标列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Overview []*AgentOverviewItem `json:"Overview,omitnil,omitempty" name:"Overview"`

	// <p>时序图表列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Charts []*AgentMetricChart `json:"Charts,omitnil,omitempty" name:"Charts"`

	// <p>站点下全量 Agent 项目数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>当前页按项目拆分的明细列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Projects []*AgentZoneProjectMetric `json:"Projects,omitnil,omitempty" name:"Projects"`

	// <p>是否触达 APM 单次返回上限</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HitLimit *bool `json:"HitLimit,omitnil,omitempty" name:"HitLimit"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentMetricsByZoneResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentMetricsByZoneResponseParams `json:"Response"`
}

func (r *DescribeAgentMetricsByZoneResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentMetricsByZoneResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlobStatsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>聚合粒度：5min、1hour、1day</p>
	Granularity *string `json:"Granularity,omitnil,omitempty" name:"Granularity"`

	// <p>UTC 开始时间，格式 YYYY-MM-DD HH:mm:ss</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>UTC 结束时间，格式 YYYY-MM-DD HH:mm:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>项目 ID，不传则按站点汇总</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>时区偏移（分钟，UTC 以东为正，如 UTC+8 为 480）</p>
	TimezoneOffset *int64 `json:"TimezoneOffset,omitnil,omitempty" name:"TimezoneOffset"`
}

type DescribeBlobStatsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>聚合粒度：5min、1hour、1day</p>
	Granularity *string `json:"Granularity,omitnil,omitempty" name:"Granularity"`

	// <p>UTC 开始时间，格式 YYYY-MM-DD HH:mm:ss</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>UTC 结束时间，格式 YYYY-MM-DD HH:mm:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>项目 ID，不传则按站点汇总</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>时区偏移（分钟，UTC 以东为正，如 UTC+8 为 480）</p>
	TimezoneOffset *int64 `json:"TimezoneOffset,omitnil,omitempty" name:"TimezoneOffset"`
}

func (r *DescribeBlobStatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlobStatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Granularity")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ProjectId")
	delete(f, "TimezoneOffset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBlobStatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlobStatsResponseParams struct {
	// <p>请求与流量时序列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSeries []*BlobTimeSeriesItem `json:"TimeSeries,omitnil,omitempty" name:"TimeSeries"`

	// <p>存储容量快照曲线</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Storage []*BlobStoragePoint `json:"Storage,omitnil,omitempty" name:"Storage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBlobStatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBlobStatsResponseParams `json:"Response"`
}

func (r *DescribeBlobStatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlobStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionMetricsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，带显式时区的严格 ISO 8601（Z 或 ±HH:mm）</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式同 StartTime</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合粒度：5min（跨度 ≤ 3 天）、hour（≤ 8 天）、day（≤ 32 天）</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>非空指标列表：request_count、duration、mem_usage、mem_duration、status_code、path_top、error_rate</p>
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>项目 ID，按单项目过滤</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目类型：cloud_function、agent</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>部署环境 slug（大小写敏感）：Production、Preview</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type DescribeCloudFunctionMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，带显式时区的严格 ISO 8601（Z 或 ±HH:mm）</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式同 StartTime</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合粒度：5min（跨度 ≤ 3 天）、hour（≤ 8 天）、day（≤ 32 天）</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>非空指标列表：request_count、duration、mem_usage、mem_duration、status_code、path_top、error_rate</p>
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>项目 ID，按单项目过滤</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目类型：cloud_function、agent</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>部署环境 slug（大小写敏感）：Production、Preview</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *DescribeCloudFunctionMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Metrics")
	delete(f, "ProjectId")
	delete(f, "ProjectType")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudFunctionMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionMetricsResponseParams struct {
	// <p>时序指标数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CloudFunctionMetricsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudFunctionMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudFunctionMetricsResponseParams `json:"Response"`
}

func (r *DescribeCloudFunctionMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionProjectRequestCountRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，带显式时区的严格 ISO 8601；跨度上限 32 天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式同 StartTime</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>项目类型：cloud_function、agent</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

type DescribeCloudFunctionProjectRequestCountRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，带显式时区的严格 ISO 8601；跨度上限 32 天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式同 StartTime</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>项目类型：cloud_function、agent</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

func (r *DescribeCloudFunctionProjectRequestCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionProjectRequestCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ProjectType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudFunctionProjectRequestCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionProjectRequestCountResponseParams struct {
	// <p>项目请求数聚合结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *CloudFunctionProjectRequestCountData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudFunctionProjectRequestCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudFunctionProjectRequestCountResponseParams `json:"Response"`
}

func (r *DescribeCloudFunctionProjectRequestCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionProjectRequestCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosTempTokenRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目名称。临时路径按它拼接</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>项目 ID。不传 ProjectName 时用来反查项目名</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeCosTempTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目名称。临时路径按它拼接</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>项目 ID。不传 ProjectName 时用来反查项目名</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeCosTempTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosTempTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectName")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCosTempTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosTempTokenResponseParams struct {
	// <p>COS 桶</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>COS 地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>上传路径，格式 appId/projectName/时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetPath *string `json:"TargetPath,omitnil,omitempty" name:"TargetPath"`

	// <p>临时密钥过期时间，Unix 秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpiredTime *int64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// <p>临时密钥过期时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Expiration *string `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// <p>临时密钥</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Credentials *CosCredentials `json:"Credentials,omitnil,omitempty" name:"Credentials"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCosTempTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCosTempTokenResponseParams `json:"Response"`
}

func (r *DescribeCosTempTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosTempTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseBindingsRequestParams struct {
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseBindingsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseBindingsResponseParams struct {
	// <p>绑定列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Bindings []*DatabaseBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>总条数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseBindingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseBindingsResponseParams `json:"Response"`
}

func (r *DescribeDatabaseBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseDetailRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID，makers- 加 8 位小写字母或数字</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID，makers- 加 8 位小写字母或数字</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseDetailResponseParams struct {
	// <p>平台托管 PostgreSQL 的库 ID。</p><p>平台托管 PostgreSQL 的库 ID，makers- 加 8 位小写字母或数字</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>数据库名称。</p><p>数据库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据库展示名称。</p><p>展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>生效套餐，配额按此套餐计算。</p><p>按站点推导的套餐。plan-free、plan-makers-pro、plan-makers-business。库数上限按这个套餐算</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>数据库所在地域，不是公共请求接入地域。</p><p>库所在地域。ap-guangzhou、ap-singapore。这是库地域，不是公共参数 Region</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>数据库归属工作空间。</p><p>库归属站点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库状态：CREATING、READY、MIGRATING、DELETING、DELETED 或 FAILED。</p><p>库状态。CREATING、READY、MIGRATING、DELETING、DELETED、FAILED</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>建库失败码，例如 ProvisionFailed；成功时为 null。</p><p>失败码。成功时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>是否因存储超限被设为只读；读取失败时为 false。</p><p>存储达到配额、库已被设为只读时为 true。查询失败按 false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API 主机名；不可用时不返回。</p><p>Data API 主机名。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API 地址；不可用时不返回。</p><p>Data API 地址，https://{DataApiHost}/rest/v1。未知地域时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Data API 可公开密钥，以 pk_ 开头；没有时不返回。</p><p>Data API 可公开密钥，pk_ 开头。台账里没有时不返回。sk_ 只在 RevealDatabaseCredential 下发</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>创建时间。</p><p>创建时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>最后修改时间。</p><p>最后修改时间，ISO 8601</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>数据库实际磁盘用量（字节）；仅 READY 且读到用量时返回，缺省不等于 0。</p>
	StorageUsedBytes *int64 `json:"StorageUsedBytes,omitnil,omitempty" name:"StorageUsedBytes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseDetailResponseParams `json:"Response"`
}

func (r *DescribeDatabaseDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectsRequestParams struct {
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库 ID。库必须 READY</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseObjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>库 ID。库必须 READY</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseObjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseObjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectsResponseParams struct {
	// <p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>public 下的表和视图</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tables []*DatabaseTable `json:"Tables,omitnil,omitempty" name:"Tables"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseObjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseObjectsResponseParams `json:"Response"`
}

func (r *DescribeDatabaseObjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseQuotaRequestParams struct {
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribeDatabaseQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribeDatabaseQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseQuotaResponseParams struct {
	// <p>回显入参套餐。缺省 plan-free</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>该套餐的库数上限。白名单 AppId 为 9007199254740991，表示不封顶</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>该 AppId 下未删除的库数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>套餐单库存储上限（MB）</p><p>默认值：100</p><p>Free 100、Pro 8192、Business 153600。</p>
	StorageQuotaMb *uint64 `json:"StorageQuotaMb,omitnil,omitempty" name:"StorageQuotaMb"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseQuotaResponseParams `json:"Response"`
}

func (r *DescribeDatabaseQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabasesRequestParams struct {
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码，从 1 起。不传 PageSize 时被忽略</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，1~100。不传则返回全部</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>过滤条件。一个对象</p>
	Filters *DatabaseFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeDatabasesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码，从 1 起。不传 PageSize 时被忽略</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，1~100。不传则返回全部</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>过滤条件。一个对象</p>
	Filters *DatabaseFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeDatabasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabasesResponseParams struct {
	// <p>数据库列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Databases []*Database `json:"Databases,omitnil,omitempty" name:"Databases"`

	// <p>过滤后的总条数，忽略分页</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabasesResponseParams `json:"Response"`
}

func (r *DescribeDatabasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentLogRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署 ID</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type DescribeDeploymentLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署 ID</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *DescribeDeploymentLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentLogResponseParams struct {
	// <p>构建日志地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogUrl *string `json:"LogUrl,omitnil,omitempty" name:"LogUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentLogResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentLogResponseParams `json:"Response"`
}

func (r *DescribeDeploymentLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>按部署 ID 查询</p>
	DeploymentIds []*string `json:"DeploymentIds,omitnil,omitempty" name:"DeploymentIds"`

	// <p>过滤条件</p>
	Filters []*DeploymentFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页数量，最大 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>CreatedOn 或 ModifiedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Asc 或 Desc</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeDeploymentsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>按部署 ID 查询</p>
	DeploymentIds []*string `json:"DeploymentIds,omitnil,omitempty" name:"DeploymentIds"`

	// <p>过滤条件</p>
	Filters []*DeploymentFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页数量，最大 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>CreatedOn 或 ModifiedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Asc 或 Desc</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeDeploymentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderBy")
	delete(f, "OrderType")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentsResponseParams struct {
	// <p>总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>部署列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Deployments []*Deployment `json:"Deployments,omitnil,omitempty" name:"Deployments"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentsResponseParams `json:"Response"`
}

func (r *DescribeDeploymentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeEnvironmentsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeEnvironmentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEnvironmentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEnvironmentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsResponseParams struct {
	// <p>总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>环境列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Environments []*Environment `json:"Environments,omitnil,omitempty" name:"Environments"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEnvironmentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEnvironmentsResponseParams `json:"Response"`
}

func (r *DescribeEnvironmentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEnvironmentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventSubscriptionsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码，从 1 开始</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，取值 1~100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>按项目 ID 筛选，返回订阅了该项目或订阅了全部项目的记录</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>按事件类型筛选，返回包含该事件类型的订阅。取值同 CreateEventSubscriptions 的 EventTypes</p>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>按通知方式筛选。取值：webhook（Webhook 推送）、internal（站内信）</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>按启用状态筛选</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type DescribeEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码，从 1 开始</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页条数，取值 1~100</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>按项目 ID 筛选，返回订阅了该项目或订阅了全部项目的记录</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>按事件类型筛选，返回包含该事件类型的订阅。取值同 CreateEventSubscriptions 的 EventTypes</p>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>按通知方式筛选。取值：webhook（Webhook 推送）、internal（站内信）</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>按启用状态筛选</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *DescribeEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "ProjectId")
	delete(f, "EventType")
	delete(f, "NotificationType")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventSubscriptionsResponseParams struct {
	// <p>符合条件的订阅总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>订阅列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubscriptionList []*EventSubscription `json:"SubscriptionList,omitnil,omitempty" name:"SubscriptionList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventSubscriptionsResponseParams `json:"Response"`
}

func (r *DescribeEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVBindingsRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>精确筛选命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>精确筛选本站项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>从第几行开始返回（从 0 计，不是页码）。仅接受非负安全整数，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页最多返回的行数，取值为 1–100 的整数，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVBindingsRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>精确筛选命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>精确筛选本站项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>从第几行开始返回（从 0 计，不是页码）。仅接受非负安全整数，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页最多返回的行数，取值为 1–100 的整数，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVBindingsResponseParams struct {
	// <p>同时满足所有过滤条件的总行数，不受 Offset 和 Limit 影响</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>本页的绑定列表；本页无结果时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Bindings []*KVBindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVBindingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVBindingsResponseParams `json:"Response"`
}

func (r *DescribeKVBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVKeysRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>按键前缀过滤，不过滤时省略。提供时为 1–512 字节 UTF-8 文本，保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>不透明分页游标，1–4096 字节 UTF-8 文本，不允许未配对的 UTF-16 代理项。首页省略；后续页原样传入上页非空的 NextCursor，不要传空字符串</p>
	Cursor *string `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// <p>每页最多返回的键数；省略时为 20；范围 1–1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>按键前缀过滤，不过滤时省略。提供时为 1–512 字节 UTF-8 文本，保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>不透明分页游标，1–4096 字节 UTF-8 文本，不允许未配对的 UTF-16 代理项。首页省略；后续页原样传入上页非空的 NextCursor，不要传空字符串</p>
	Cursor *string `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// <p>每页最多返回的键数；省略时为 20；范围 1–1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Prefix")
	delete(f, "Cursor")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVKeysResponseParams struct {
	// <p>匹配的键名列表，不含值；没有匹配项时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>还有下一页时，作为下次请求的 Cursor 原样传入；末页为空字符串</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextCursor *string `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVKeysResponseParams `json:"Response"`
}

func (r *DescribeKVKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVNamespacesRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>精确筛选命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>按名称精确相等过滤，不支持 LIKE 模糊匹配。限 1–63 个 ASCII 字母、数字、下划线或短横线</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>从第几行开始返回（从 0 计，不是页码）。仅接受非负安全整数，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页最多返回的行数，取值为 1–100 的整数，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>精确筛选命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>按名称精确相等过滤，不支持 LIKE 模糊匹配。限 1–63 个 ASCII 字母、数字、下划线或短横线</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>从第几行开始返回（从 0 计，不是页码）。仅接受非负安全整数，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页最多返回的行数，取值为 1–100 的整数，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVNamespacesResponseParams struct {
	// <p>同时满足所有过滤条件的总行数，不受 Offset 和 Limit 影响</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>本页的命名空间列表；本页无结果时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespaces []*KVNamespaceItem `json:"Namespaces,omitnil,omitempty" name:"Namespaces"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVNamespacesResponseParams `json:"Response"`
}

func (r *DescribeKVNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVRecordRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type DescribeKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *DescribeKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVRecordResponseParams struct {
	// <p>键存在时为 true；仅在已确认该键不存在时为 false</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Found *bool `json:"Found,omitnil,omitempty" name:"Found"`

	// <p>键存在时为文本，空文本也算命中；仅在已确认缺键时为 null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVRecordResponseParams `json:"Response"`
}

func (r *DescribeKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareEnvsRequestParams struct {
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareEnvsRequest struct {
	*tchttp.BaseRequest
	
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareEnvsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareEnvsResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareKvBindsRequestParams struct {
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareKvBindsRequest struct {
	*tchttp.BaseRequest
	
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareKvBindsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareKvBindsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareKvBindsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareKvBindsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareKvBindsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareKvBindsResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareKvBindsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareKvBindsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareRequestParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareResponseParams struct {
	// <p>中间件列表。</p>
	Scripts []*MiddlewareScript `json:"Scripts,omitnil,omitempty" name:"Scripts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareTokenRequestParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type DescribePlatformMiddlewareTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

func (r *DescribePlatformMiddlewareTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "FileName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareTokenResponseParams struct {
	// <p>腾讯云 COS 桶。</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>腾讯云 COS 地域。</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实际上传路径，调用ModifyPlatformMiddleware时传入。</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`

	// <p>腾讯云 COS 桶临时密钥ID。</p>
	TmpSecretId *string `json:"TmpSecretId,omitnil,omitempty" name:"TmpSecretId"`

	// <p>腾讯云 COS 桶临时密钥Key。</p>
	TmpSecretKey *string `json:"TmpSecretKey,omitnil,omitempty" name:"TmpSecretKey"`

	// <p>腾讯云 COS Token。</p>
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// <p>临时秘钥过期时间戳。</p><p>单位：秒</p>
	ExpiredTime *uint64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// <p>可上传最大文件大小。</p><p>单位：字节</p>
	MaxFileSizeBytes *uint64 `json:"MaxFileSizeBytes,omitnil,omitempty" name:"MaxFileSizeBytes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareTokenResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectDatabasesRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeProjectDatabasesRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeProjectDatabasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectDatabasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectDatabasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectDatabasesResponseParams struct {
	// <p>项目绑定的未删除数据库。</p><p>已绑定的库</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Databases []*ProjectDatabase `json:"Databases,omitnil,omitempty" name:"Databases"`

	// <p>匹配的总条数。</p><p>总条数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectDatabasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectDatabasesResponseParams `json:"Response"`
}

func (r *DescribeProjectDatabasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectDatabasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectEnvsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>只返回该环境 slug 的变量</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type DescribeProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>只返回该环境 slug 的变量</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *DescribeProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectEnvsResponseParams struct {
	// <p>环境变量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectEnvsResponseParams `json:"Response"`
}

func (r *DescribeProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码偏移，从 0 开始。后端跳过 Offset * Limit 条</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页数量，最大 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。Name 取值 ProjectId、Name、Status、Provider</p>
	Filters []*ProjectFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>按项目 ID 查询</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>排序字段。CreatedOn、ModifiedOn。默认 CreatedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向。Asc、Desc、ASC、DESC。默认 DESC</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>来源。drop 时只返回 Upload 项目</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>按项目名称模糊搜索</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`
}

type DescribeProjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>页码偏移，从 0 开始。后端跳过 Offset * Limit 条</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页数量，最大 100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>过滤条件。Name 取值 ProjectId、Name、Status、Provider</p>
	Filters []*ProjectFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>按项目 ID 查询</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>排序字段。CreatedOn、ModifiedOn。默认 CreatedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向。Asc、Desc、ASC、DESC。默认 DESC</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>来源。drop 时只返回 Upload 项目</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>按项目名称模糊搜索</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`
}

func (r *DescribeProjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "ProjectIds")
	delete(f, "OrderBy")
	delete(f, "OrderType")
	delete(f, "Source")
	delete(f, "Query")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsResponseParams struct {
	// <p>总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>项目列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Projects []*Project `json:"Projects,omitnil,omitempty" name:"Projects"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectsResponseParams `json:"Response"`
}

func (r *DescribeProjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionAnalysisDataRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>指标名列表：function_requestCount、function_cpuCostTime、function_wallClockTime 及 p50/p90/p99 分位指标</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// <p>过滤条件列表</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingFunctionAnalysisDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>指标名列表：function_requestCount、function_cpuCostTime、function_wallClockTime 及 p50/p90/p99 分位指标</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// <p>过滤条件列表</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingFunctionAnalysisDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionAnalysisDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "MetricNames")
	delete(f, "Filters")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingFunctionAnalysisDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionAnalysisDataResponseParams struct {
	// <p>边缘函数时序数据列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*L7AnalysisDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingFunctionAnalysisDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingFunctionAnalysisDataResponseParams `json:"Response"`
}

func (r *DescribeTimingFunctionAnalysisDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionAnalysisDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionRequestCountDataRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingFunctionRequestCountDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingFunctionRequestCountDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionRequestCountDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingFunctionRequestCountDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionRequestCountDataResponseParams struct {
	// <p>总请求数/执行成功/执行异常三条曲线</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*GroupedTypeValueItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingFunctionRequestCountDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingFunctionRequestCountDataResponseParams `json:"Response"`
}

func (r *DescribeTimingFunctionRequestCountDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionRequestCountDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingL7StatusCategoryDataRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>过滤条件列表</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID，按单项目过滤</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表（优先于 ProjectId 自动查域名）</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingL7StatusCategoryDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>过滤条件列表</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>统计地域：global、mainland、overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>项目 ID，按单项目过滤</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>指定域名列表（优先于 ProjectId 自动查域名）</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingL7StatusCategoryDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingL7StatusCategoryDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Filters")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingL7StatusCategoryDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingL7StatusCategoryDataResponseParams struct {
	// <p>按状态码分类的 5 条时序曲线</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*GroupedTypeValueItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingL7StatusCategoryDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingL7StatusCategoryDataResponseParams `json:"Response"`
}

func (r *DescribeTimingL7StatusCategoryDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingL7StatusCategoryDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneCustomDomainsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>只查询这些域名。不传则返回项目下的域名</p>
	CustomDomains []*CustomDomainInput `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

type DescribeZoneCustomDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>只查询这些域名。不传则返回项目下的域名</p>
	CustomDomains []*CustomDomainInput `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

func (r *DescribeZoneCustomDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneCustomDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "CustomDomains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZoneCustomDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneCustomDomainsResponseParams struct {
	// <p>总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>域名列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PagesDomains []*ZoneDomain `json:"PagesDomains,omitnil,omitempty" name:"PagesDomains"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZoneCustomDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZoneCustomDomainsResponseParams `json:"Response"`
}

func (r *DescribeZoneCustomDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneCustomDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneL7AnalysisDataRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区，如 2026-12-08T15:00:00+08:00；跨度上限 32 天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>指标名列表，如 l7Flow_flux、l7Flow_request、l7Flow_bandwidth</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

type DescribeZoneL7AnalysisDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>开始时间，ISO 8601 带时区，如 2026-12-08T15:00:00+08:00；跨度上限 32 天</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，ISO 8601 带时区</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度：min、5min、hour、day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>指标名列表，如 l7Flow_flux、l7Flow_request、l7Flow_bandwidth</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

func (r *DescribeZoneL7AnalysisDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneL7AnalysisDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "MetricNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZoneL7AnalysisDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneL7AnalysisDataResponseParams struct {
	// <p>L7 访问时序数据列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*L7AnalysisDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZoneL7AnalysisDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZoneL7AnalysisDataResponseParams `json:"Response"`
}

func (r *DescribeZoneL7AnalysisDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneL7AnalysisDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DnsVerification struct {
	// <p>记录类型，TXT</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordType *string `json:"RecordType,omitnil,omitempty" name:"RecordType"`

	// <p>主机记录</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Subdomain *string `json:"Subdomain,omitnil,omitempty" name:"Subdomain"`

	// <p>记录值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordValue *string `json:"RecordValue,omitnil,omitempty" name:"RecordValue"`
}

type EnvVar struct {
	// <p>变量名，最长 255</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>变量值，最长 1000</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>变量 ID。创建时不传</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>备注，最长 255</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>生效环境 slug，例如 Production、Preview。同 Key 的多行环境不能重叠</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env []*string `json:"Env,omitnil,omitempty" name:"Env"`
}

type Environment struct {
	// <p>环境标识，创建后不可改</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>环境名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Production、Preview、Custom</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>关联分支，支持通配</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>是否自动部署。Production 恒为 true</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>绑定的自定义域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`

	// <p>环境变量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnvVars []*EnvironmentEnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type EnvironmentEnvVar struct {
	// <p>变量 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>变量名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>变量值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>备注</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>生效环境 slug</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env []*string `json:"Env,omitnil,omitempty" name:"Env"`
}

type EnvironmentVariableInput struct {
	// <p>环境变量 ID。仅 ModifyEnvironment 使用：传入已有变量的 ID 表示按 ID 修改该变量（可改 Key）；CreateEnvironment 忽略此字段</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>变量名，最长 255 个字符，同一请求内不可重复</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>变量值，最长 1000 个字符</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>备注，最长 255 个字符</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type EventSubscription struct {
	// <p>订阅 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>站点 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>订阅的项目 ID 列表；为 null 表示订阅站点下全部项目</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>订阅的事件类型列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>通知方式：webhook（Webhook 推送）、internal（站内信）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>Webhook 推送地址；非 webhook 方式为 null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>是否启用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// <p>创建时间，ISO 8601 格式（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间，ISO 8601 格式（UTC）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

// Predefined struct for user
type ExecuteDatabaseStatementRequestParams struct {
	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>仅支持 ADMIN，兼容历史小写 admin。</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>待执行 SQL，最长 10000 字符；控制台代执行，每条 15 秒、最多返回 200 行。</p>
	SQL *string `json:"SQL,omitnil,omitempty" name:"SQL"`

	// <p>绑定参数，JSON 数组字符串。使用时仅允许一条 SQL。</p>
	Parameters *string `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>工作空间 ID，必须属于当前账号。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type ExecuteDatabaseStatementRequest struct {
	*tchttp.BaseRequest
	
	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>仅支持 ADMIN，兼容历史小写 admin。</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>待执行 SQL，最长 10000 字符；控制台代执行，每条 15 秒、最多返回 200 行。</p>
	SQL *string `json:"SQL,omitnil,omitempty" name:"SQL"`

	// <p>绑定参数，JSON 数组字符串。使用时仅允许一条 SQL。</p>
	Parameters *string `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>工作空间 ID，必须属于当前账号。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *ExecuteDatabaseStatementRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExecuteDatabaseStatementRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DatabaseId")
	delete(f, "Scope")
	delete(f, "SQL")
	delete(f, "Parameters")
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExecuteDatabaseStatementRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExecuteDatabaseStatementResponseParams struct {
	// <p>平台托管 PostgreSQL 的库 ID。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>实际执行范围，回显 ADMIN。</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>最后一条语句的 PostgreSQL 命令标签。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>最后一条语句影响或返回的行数。</p>
	RowCount *uint64 `json:"RowCount,omitnil,omitempty" name:"RowCount"`

	// <p>最后一条语句的行结果，JSON 数组字符串。</p>
	Rows *string `json:"Rows,omitnil,omitempty" name:"Rows"`

	// <p>最后一条语句的结果是否截断。</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`

	// <p>逐条结果的 JSON 数组字符串；解码后的 Rows 是数组。</p>
	Results *string `json:"Results,omitnil,omitempty" name:"Results"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExecuteDatabaseStatementResponse struct {
	*tchttp.BaseResponse
	Response *ExecuteDatabaseStatementResponseParams `json:"Response"`
}

func (r *ExecuteDatabaseStatementResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExecuteDatabaseStatementResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FileVerification struct {
	// <p>校验文件路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>校验文件内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type ForceRedirectConfig struct {
	// on 或 off
	// 注意：此字段可能返回 null，表示取不到有效值。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 301、302、307、308
	// 注意：此字段可能返回 null，表示取不到有效值。
	RedirectStatusCode *int64 `json:"RedirectStatusCode,omitnil,omitempty" name:"RedirectStatusCode"`
}

type GroupedTypeValueItem struct {
	// <p>分组标识，如 1XX~5XX 或 total/ok/exception</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>曲线图例名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Legend *string `json:"Legend,omitnil,omitempty" name:"Legend"`

	// <p>该分组下的指标时序列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TypeValue []*MetricTypeValue `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`
}

type HstsConfig struct {
	// on 或 off
	// 注意：此字段可能返回 null，表示取不到有效值。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 有效期，秒
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxAge *int64 `json:"MaxAge,omitnil,omitempty" name:"MaxAge"`

	// on 或 off
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeSubDomains *string `json:"IncludeSubDomains,omitnil,omitempty" name:"IncludeSubDomains"`

	// on 或 off
	// 注意：此字段可能返回 null，表示取不到有效值。
	Preload *string `json:"Preload,omitnil,omitempty" name:"Preload"`
}

type KVBindingItem struct {
	// <p>命名空间 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目中绑定此命名空间的变量名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type KVNamespaceItem struct {
	// <p>命名空间 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>命名空间名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type L7AnalysisDataItem struct {
	// <p>各指标时序数据列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TypeValue []*MetricTypeValue `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`
}

type MetricTypeValue struct {
	// <p>指标名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>区间累计值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sum *float64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// <p>区间最大值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Max *float64 `json:"Max,omitnil,omitempty" name:"Max"`

	// <p>区间均值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Avg *float64 `json:"Avg,omitnil,omitempty" name:"Avg"`

	// <p>时序明细点</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Detail []*TimingDetail `json:"Detail,omitnil,omitempty" name:"Detail"`
}

type MiddlewareScript struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>中间件文件大小。</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>最后一次上传时间。</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>中间件生效状态。</p>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`
}

// Predefined struct for user
type ModifyDatabaseBindingRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境变量前缀，以字母开头，仅含字母、数字和下划线，最长 63 个字符；同一项目内唯一。</p><p>新的环境变量前缀。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

type ModifyDatabaseBindingRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>环境变量前缀，以字母开头，仅含字母、数字和下划线，最长 63 个字符；同一项目内唯一。</p><p>新的环境变量前缀。^[A-Za-z][A-Za-z0-9_]{0,62}$，同一项目内唯一</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

func (r *ModifyDatabaseBindingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDatabaseBindingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	delete(f, "Alias")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDatabaseBindingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDatabaseBindingResponseParams struct {
	// <p>绑定记录 ID，以 pgbind- 开头。</p><p>绑定记录 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>绑定的环境变量前缀。</p><p>别名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDatabaseBindingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDatabaseBindingResponseParams `json:"Response"`
}

func (r *ModifyDatabaseBindingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDatabaseBindingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainHttpConfigRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要修改 HTTP 配置的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>IPv6 开关</p>
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2 开关</p>
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP 装订开关</p>
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>强制 HTTPS 跳转</p>
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS 配置</p>
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`
}

type ModifyDomainHttpConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要修改 HTTP 配置的域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>IPv6 开关</p>
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2 开关</p>
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP 装订开关</p>
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>强制 HTTPS 跳转</p>
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS 配置</p>
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`
}

func (r *ModifyDomainHttpConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainHttpConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Domain")
	delete(f, "Ipv6")
	delete(f, "Http2")
	delete(f, "OcspStapling")
	delete(f, "ForceRedirect")
	delete(f, "Hsts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainHttpConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainHttpConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainHttpConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainHttpConfigResponseParams `json:"Response"`
}

func (r *ModifyDomainHttpConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainHttpConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEnvironmentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要修改的环境标识（不区分大小写），内置环境为 Production、Preview</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>环境名称，2~32 个字符；内置环境不允许修改</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>关联的 Git 分支规则列表，支持 glob 通配符，单条最长 255 个字符；传入即整体替换，不能与项目内其他环境重叠</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>推送关联分支时是否自动部署；对 Production 环境不生效</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>环境专属环境变量。不传则保持不变；传入（包括空数组）则全量替换：未出现在列表中的变量会被删除，新 Key 会新增</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type ModifyEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要修改的环境标识（不区分大小写），内置环境为 Production、Preview</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>环境名称，2~32 个字符；内置环境不允许修改</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>关联的 Git 分支规则列表，支持 glob 通配符，单条最长 255 个字符；传入即整体替换，不能与项目内其他环境重叠</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>推送关联分支时是否自动部署；对 Production 环境不生效</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>环境专属环境变量。不传则保持不变；传入（包括空数组）则全量替换：未出现在列表中的变量会被删除，新 Key 会新增</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *ModifyEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Slug")
	delete(f, "Name")
	delete(f, "Branches")
	delete(f, "AutoDeploy")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEnvironmentResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEnvironmentResponseParams `json:"Response"`
}

func (r *ModifyEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEventSubscriptionsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要修改的订阅 ID，即 CreateEventSubscriptions / DescribeEventSubscriptions 返回的 SubscriptionId</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>订阅的项目 ID 列表，单个 ID 长度 6~64。传入即整体替换，不传则保持不变</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>订阅的事件类型列表，传入时至少 1 个，整体替换；不传则保持不变。取值：deployment.created（部署创建）、deployment.building（部署构建中）、deployment.succeeded（部署成功）、deployment.failed（部署失败）、deployment.promoted（部署发布）、project.created（项目创建）、project.deleted（项目删除）、project.updated（项目更新）、domain.added（域名添加）、domain.verified（域名验证通过）、domain.ssl.issued（域名证书签发）</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Webhook 推送地址，最长 500 个字符；不传则保持不变</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook 鉴权 Token，长度 8~128；不传则保持不变</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>是否启用订阅；不传则保持不变</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type ModifyEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>要修改的订阅 ID，即 CreateEventSubscriptions / DescribeEventSubscriptions 返回的 SubscriptionId</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>订阅的项目 ID 列表，单个 ID 长度 6~64。传入即整体替换，不传则保持不变</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>订阅的事件类型列表，传入时至少 1 个，整体替换；不传则保持不变。取值：deployment.created（部署创建）、deployment.building（部署构建中）、deployment.succeeded（部署成功）、deployment.failed（部署失败）、deployment.promoted（部署发布）、project.created（项目创建）、project.deleted（项目删除）、project.updated（项目更新）、domain.added（域名添加）、domain.verified（域名验证通过）、domain.ssl.issued（域名证书签发）</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Webhook 推送地址，最长 500 个字符；不传则保持不变</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook 鉴权 Token，长度 8~128；不传则保持不变</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>是否启用订阅；不传则保持不变</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *ModifyEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "SubscriptionId")
	delete(f, "ProjectIds")
	delete(f, "EventTypes")
	delete(f, "TargetUrl")
	delete(f, "WebhookToken")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEventSubscriptionsResponseParams struct {
	// <p>被修改的订阅 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEventSubscriptionsResponseParams `json:"Response"`
}

func (r *ModifyEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareEnvsRequestParams struct {
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 完整目标环境变量列表，最多 64 项；传空数组清空全部变量。
	Envs []*PlatformMiddlewareEnvItem `json:"Envs,omitnil,omitempty" name:"Envs"`
}

type ModifyPlatformMiddlewareEnvsRequest struct {
	*tchttp.BaseRequest
	
	// 站点 ID，须显式指定，至少包含一个非空白字符。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 完整目标环境变量列表，最多 64 项；传空数组清空全部变量。
	Envs []*PlatformMiddlewareEnvItem `json:"Envs,omitnil,omitempty" name:"Envs"`
}

func (r *ModifyPlatformMiddlewareEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Envs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareEnvsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareEnvsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareEnvsResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareKvBindsRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>完整目标绑定列表；传空数组清空全部绑定。</p>
	Binds []*PlatformMiddlewareKvBindItem `json:"Binds,omitnil,omitempty" name:"Binds"`
}

type ModifyPlatformMiddlewareKvBindsRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>完整目标绑定列表；传空数组清空全部绑定。</p>
	Binds []*PlatformMiddlewareKvBindItem `json:"Binds,omitnil,omitempty" name:"Binds"`
}

func (r *ModifyPlatformMiddlewareKvBindsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareKvBindsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Binds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareKvBindsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareKvBindsResponseParams struct {
	// <p>完整绑定列表。</p>
	Binds []*PlatformMiddlewareKvBind `json:"Binds,omitnil,omitempty" name:"Binds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareKvBindsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareKvBindsResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareKvBindsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareKvBindsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareRequestParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>上传的中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>DescribePlatformMiddlewareToken 返回的 SourceKey。<br>调用此接口前请务必先使用上述接口查询COS临时秘钥后再将中间件内容传至平台COS桶。</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

type ModifyPlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>上传的中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>DescribePlatformMiddlewareToken 返回的 SourceKey。<br>调用此接口前请务必先使用上述接口查询COS临时秘钥后再将中间件内容传至平台COS桶。</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

func (r *ModifyPlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "FileName")
	delete(f, "SourceKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareResponseParams struct {
	// <p>工作空间ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>上传的中间件文件名。</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>文件大小。</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>最后一次上传时间。</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>平台中间件生效状态。</p><p>枚举值：</p><ul><li>true： 已生效</li><li>false： 未生效</li></ul>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectEnvsRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要写入的环境变量</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type ModifyProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>要写入的环境变量</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *ModifyProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectEnvsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProjectEnvsResponseParams `json:"Response"`
}

func (r *ModifyProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>项目根目录</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>构建产物目录</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>构建命令</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>安装命令</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>框架</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>封面地址</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Node.js 版本</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>构建规格</p><p>枚举值：</p><ul><li>standard： 4C6G，默认档，所有套餐可用</li><li>enhanced： 8C14G，专业版及以上可用；低配套餐声明时按 standard 处理并提示升级</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type ModifyProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>项目根目录</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>构建产物目录</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>构建命令</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>安装命令</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>框架</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>封面地址</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Node.js 版本</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>构建规格</p><p>枚举值：</p><ul><li>standard： 4C6G，默认档，所有套餐可用</li><li>enhanced： 8C14G，专业版及以上可用；低配套餐声明时按 standard 处理并提示升级</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

func (r *ModifyProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Name")
	delete(f, "RootDir")
	delete(f, "OutputDir")
	delete(f, "BuildCmd")
	delete(f, "InstallCmd")
	delete(f, "Framework")
	delete(f, "CoverUrl")
	delete(f, "NodeJsVersion")
	delete(f, "BuildMachine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProjectResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProjectResponseParams `json:"Response"`
}

func (r *ModifyProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyZoneCustomDomainEnvRequestParams struct {
	// <p>站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>目标环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type ModifyZoneCustomDomainEnvRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>域名</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>目标环境 slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *ModifyZoneCustomDomainEnvRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyZoneCustomDomainEnvRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Domain")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyZoneCustomDomainEnvRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyZoneCustomDomainEnvResponseParams struct {
	// <p>域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>切换后的环境 slug</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyZoneCustomDomainEnvResponse struct {
	*tchttp.BaseResponse
	Response *ModifyZoneCustomDomainEnvResponseParams `json:"Response"`
}

func (r *ModifyZoneCustomDomainEnvResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyZoneCustomDomainEnvResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NsVerification struct {
	// <p>NS 服务器</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NameServers []*string `json:"NameServers,omitnil,omitempty" name:"NameServers"`
}

type OwnershipVerification struct {
	// <p>DNS 校验</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DnsVerification *DnsVerification `json:"DnsVerification,omitnil,omitempty" name:"DnsVerification"`

	// <p>文件校验</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileVerification *FileVerification `json:"FileVerification,omitnil,omitempty" name:"FileVerification"`

	// <p>NS 校验</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NsVerification *NsVerification `json:"NsVerification,omitnil,omitempty" name:"NsVerification"`
}

type PlatformMiddlewareEnvItem struct {
	// <p>变量名，1–63 位字母、数字、下划线，且不能以数字开头。</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>变量值。明文必填且非空；加密变量新建时必填，更新时可省略或留空以沿用原密文。单个值最多 5 KB（UTF-8 字节）。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>是否加密存储。创建后不可修改，需删除后按新类型重建。</p>
	IsSecret *bool `json:"IsSecret,omitnil,omitempty" name:"IsSecret"`

	// <p>加密变量改名时填原来的变量名，用于沿用原密文。</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

type PlatformMiddlewareKvBind struct {
	// <p>绑定记录 ID。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>所属站点 ID。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>命名空间 ID，与其它 KV 接口里的 OeKvNsId 相同。</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>脚本里使用的全局变量名。</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`

	// <p>命名空间名称。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>创建时间。</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>最近修改时间。</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type PlatformMiddlewareKvBindItem struct {
	// <p>本站点 KV 命名空间 ID，用于指定请求中间件 KV 绑定关联的命名空间。</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>脚本里使用的全局变量名，不能为 MAKERS_KV_CACHE。</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type Project struct {
	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>项目状态。Normal、Ban、Unlink、Process、Pending、Offline</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>站点 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>加速区域。mainland、overseas、global</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>代码来源。Github、Gitee、Coding、Upload、Gitlab、Bitbucket、Cnb</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>创建来源。Template、Custom、CLI、Guest</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>预设域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetDomain *string `json:"PresetDomain,omitnil,omitempty" name:"PresetDomain"`

	// <p>预设域名状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PresetDomainStatus *string `json:"PresetDomainStatus,omitnil,omitempty" name:"PresetDomainStatus"`

	// <p>项目根目录</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>构建产物目录</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>构建命令</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>安装命令</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>框架</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Node.js 版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodejsVersion *string `json:"NodejsVersion,omitnil,omitempty" name:"NodejsVersion"`

	// <p>仓库地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>仓库所有者</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>仓库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>生产分支</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>预览分支</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoPreBranches []*string `json:"RepoPreBranches,omitnil,omitempty" name:"RepoPreBranches"`

	// <p>部署地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Regions *Regions `json:"Regions,omitnil,omitempty" name:"Regions"`

	// <p>环境变量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnvVars []*ProjectEnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>自定义域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomDomains []*CustomDomainItem `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`

	// <p>最近一次部署</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Deployment *ProjectDeployment `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// <p>是否 Agent 项目。1 是，0 否</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsAgent *int64 `json:"IsAgent,omitnil,omitempty" name:"IsAgent"`

	// <p>Agent 框架。非 Agent 项目为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AgentFramework *string `json:"AgentFramework,omitnil,omitempty" name:"AgentFramework"`

	// <p>是否命中用户级泛域名。1 是，0 否</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsTld *int64 `json:"IsTld,omitnil,omitempty" name:"IsTld"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>构建规格客户契约</p><p>枚举值：</p><ul><li>standard： 4C6G，默认档，所有套餐可用</li><li>enhanced： 8C14G，专业版及以上可用；低配套餐声明时按 standard 处理并提示升级</li></ul><p>默认值：standard</p>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type ProjectDatabase struct {
	// <p>绑定记录 ID，pgbind- 开头</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>数据库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>展示名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>库状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>存储是否已超限被设为只读</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>环境变量前缀</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Data API 地址。没有时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`
}

type ProjectDeployment struct {
	// <p>部署 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>部署状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>构建耗时，单位毫秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BuildCost *string `json:"BuildCost,omitnil,omitempty" name:"BuildCost"`

	// <p>触发来源</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>环境 slug</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>分支</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>提交哈希</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>提交说明</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>预览地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`

	// <p>封面地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>本次部署使用的仓库地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DplRepoUrl *string `json:"DplRepoUrl,omitnil,omitempty" name:"DplRepoUrl"`
}

type ProjectEnvVar struct {
	// <p>变量名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>变量值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ProjectFilter struct {
	// <p>过滤字段。ProjectId、Name、Status、Provider</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type PutKVRecordRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>非空 UTF-8 文本，1–1048576 字节（1 MiB）；不允许未配对的 UTF-16 代理项。直接提交文本，不做 Base64 编码</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PutKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 文本，1–512 字节；保留空格，不允许 C0/C1 控制字符（含 DEL）或未配对的 UTF-16 代理项</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>非空 UTF-8 文本，1–1048576 字节（1 MiB）；不允许未配对的 UTF-16 代理项。直接提交文本，不做 Base64 编码</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

func (r *PutKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	delete(f, "Value")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PutKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PutKVRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PutKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *PutKVRecordResponseParams `json:"Response"`
}

func (r *PutKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Regions struct {
	// <p>中国大陆地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mainland []*string `json:"Mainland,omitnil,omitempty" name:"Mainland"`

	// <p>海外地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Overseas []*string `json:"Overseas,omitnil,omitempty" name:"Overseas"`
}

// Predefined struct for user
type RevealDatabaseCredentialRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p><p>库 ID。库必须 READY</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>凭据范围，仅接受 authenticator；缺省也是 authenticator。</p><p>只接受 authenticator。不传等同 authenticator</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type RevealDatabaseCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID，数据库必须处于 READY 状态。</p><p>库 ID。库必须 READY</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>凭据范围，仅接受 authenticator；缺省也是 authenticator。</p><p>只接受 authenticator。不传等同 authenticator</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

func (r *RevealDatabaseCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevealDatabaseCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "Scope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RevealDatabaseCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevealDatabaseCredentialResponseParams struct {
	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>固定为 authenticator。</p><p>固定 authenticator</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Data API 可公开密钥，以 pk_ 开头；没有时不返回。</p><p>pk_ 开头。台账里没有时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>只在服务端使用，以 sk_ 开头；没有时不返回。</p><p>sk_ 开头。只能放服务端。台账里没有时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// <p>Data API 主机名；不可用时不返回。</p><p>Data API 主机名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API 地址；不可用时不返回。</p><p>https://{DataApiHost}/rest/v1</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RevealDatabaseCredentialResponse struct {
	*tchttp.BaseResponse
	Response *RevealDatabaseCredentialResponseParams `json:"Response"`
}

func (r *RevealDatabaseCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevealDatabaseCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevertDeploymentRequestParams struct {
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>目标部署 ID。必须是 Env 为 Production、Status 为 Success 的部署</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type RevertDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers 站点 ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>目标部署 ID。必须是 Env 为 Production、Status 为 Success 的部署</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *RevertDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevertDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RevertDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevertDeploymentResponseParams struct {
	// <p>切换后的生产部署 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RevertDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *RevertDeploymentResponseParams `json:"Response"`
}

func (r *RevertDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevertDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateDatabaseCredentialRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。库必须处于 READY 状态。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>PUBLISHABLE_KEY：只轮换 PublishableKey；SECRET_KEY：只轮换 SecretKey；ALL：同时轮换两把。无默认值。</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`
}

type RotateDatabaseCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。库必须处于 READY 状态。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>PUBLISHABLE_KEY：只轮换 PublishableKey；SECRET_KEY：只轮换 SecretKey；ALL：同时轮换两把。无默认值。</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`
}

func (r *RotateDatabaseCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateDatabaseCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "CredentialType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RotateDatabaseCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateDatabaseCredentialResponseParams struct {
	// <p>已轮换密钥的数据库 ID。</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>本次轮换的范围，与请求值一致。</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RotateDatabaseCredentialResponse struct {
	*tchttp.BaseResponse
	Response *RotateDatabaseCredentialResponseParams `json:"Response"`
}

func (r *RotateDatabaseCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateDatabaseCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SwitchConfig struct {
	// on 或 off
	// 注意：此字段可能返回 null，表示取不到有效值。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`
}

type TenantTokenData struct {
	// <p>Token ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TokenId *string `json:"TokenId,omitnil,omitempty" name:"TokenId"`

	// <p>Token 明文。沙箱里的 CLI 用它调 Token 网关</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>Token 名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Token 类型，恒为 tenant</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>最近活跃时间，Unix 秒。从未使用时为空</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Active *int64 `json:"Active,omitnil,omitempty" name:"Active"`

	// <p>过期时间，Unix 秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`
}

type TimingDetail struct {
	// <p>Unix 秒时间戳</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>该时间点指标值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type UnbindDatabaseRequestParams struct {
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type UnbindDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>工作空间 ID，必须属于当前账号。</p><p>Makers 站点 ID。站点守卫用来确认站点属于当前账号</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *UnbindDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindDatabaseResponseParams struct {
	// <p>绑定记录 ID，以 pgbind- 开头。</p><p>绑定记录 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>平台托管 PostgreSQL 的库 ID。</p><p>库 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>项目 ID。</p><p>项目 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *UnbindDatabaseResponseParams `json:"Response"`
}

func (r *UnbindDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindKVNamespaceFromProjectRequestParams struct {
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>同一站点下的项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type UnbindKVNamespaceFromProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>站点 ID，须显式指定，至少包含一个非空白字符</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>该站点下的 KV 命名空间 ID，至少包含一个非空白字符</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>同一站点下的项目 ID，至少包含一个非空白字符</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *UnbindKVNamespaceFromProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindKVNamespaceFromProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindKVNamespaceFromProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindKVNamespaceFromProjectResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindKVNamespaceFromProjectResponse struct {
	*tchttp.BaseResponse
	Response *UnbindKVNamespaceFromProjectResponseParams `json:"Response"`
}

func (r *UnbindKVNamespaceFromProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindKVNamespaceFromProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ZoneDomain struct {
	// <p>Custom 或 Preset</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>域名状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>绑定的环境 slug，默认 Production</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>站点 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>加速区域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>CNAME</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// <p>主域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MainDomain *string `json:"MainDomain,omitnil,omitempty" name:"MainDomain"`

	// <p>IPv6</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>强制 HTTPS</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`

	// <p>归属校验</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnershipVerification *OwnershipVerification `json:"OwnershipVerification,omitnil,omitempty" name:"OwnershipVerification"`
}