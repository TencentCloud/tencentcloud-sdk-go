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

package v20221128

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type Application struct {
	// <p>应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>类型</p><p>枚举值：</p><ul><li>WDL： WDL</li><li>NEXTFLOW： NEXTFLOW</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>代码入口</p>
	Entrypoint *string `json:"Entrypoint,omitnil,omitempty" name:"Entrypoint"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>创建人</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建人ID</p>
	CreatorId *string `json:"CreatorId,omitnil,omitempty" name:"CreatorId"`

	// <p>版本数量</p>
	VersionCount *int64 `json:"VersionCount,omitnil,omitempty" name:"VersionCount"`

	// <p>版本列表</p>
	Versions []*ApplicationVersion `json:"Versions,omitnil,omitempty" name:"Versions"`

	// <p>GIT信息</p>
	GitSource *GitInfo `json:"GitSource,omitnil,omitempty" name:"GitSource"`

	// <p>运行限制</p>
	RunConstraints *RunConstraints `json:"RunConstraints,omitnil,omitempty" name:"RunConstraints"`

	// <p>应用COS文件信息</p>
	CosSource *CosFileInfo `json:"CosSource,omitnil,omitempty" name:"CosSource"`

	// <p>排序顺序</p>
	SortOrder *int64 `json:"SortOrder,omitnil,omitempty" name:"SortOrder"`
}

type ApplicationVersion struct {
	// 版本类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 版本ID。
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// 发布名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 发布描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 入口文件。
	Entrypoint *string `json:"Entrypoint,omitnil,omitempty" name:"Entrypoint"`

	// 创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建者名称。
	CreatorName *string `json:"CreatorName,omitnil,omitempty" name:"CreatorName"`

	// 创建者ID。
	CreatorId *string `json:"CreatorId,omitnil,omitempty" name:"CreatorId"`

	// Git信息。
	//
	// Deprecated: GitInfo is deprecated.
	GitInfo *string `json:"GitInfo,omitnil,omitempty" name:"GitInfo"`

	// Git信息。
	GitSource *GitInfo `json:"GitSource,omitnil,omitempty" name:"GitSource"`

	// COS信息。
	CosSource *CosFileInfo `json:"CosSource,omitnil,omitempty" name:"CosSource"`
}

type CVMOption struct {
	// <p>云服务器可用区。</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>云服务器实例规格。详情参见<a href="https://cloud.tencent.com/document/product/213/11518">实例规格</a>描述</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`
}

type CacheInfo struct {
	// 缓存清理时间(小时)。
	CacheClearDelay *uint64 `json:"CacheClearDelay,omitnil,omitempty" name:"CacheClearDelay"`

	// 缓存清理计划时间。
	CacheClearTime *string `json:"CacheClearTime,omitnil,omitempty" name:"CacheClearTime"`

	// 缓存是否已被清理。
	CacheCleared *bool `json:"CacheCleared,omitnil,omitempty" name:"CacheCleared"`
}

type ClusterOption struct {
	// <p>计算集群可用区。</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>计算集群类型，取值范围：</p><ul><li>KUBERNETES</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>计算集群Service CIDR，不能与VPC网段重合。</p>
	ServiceCidr *string `json:"ServiceCidr,omitnil,omitempty" name:"ServiceCidr"`

	// <p>资源配额。</p>
	ResourceQuota *ResourceQuota `json:"ResourceQuota,omitnil,omitempty" name:"ResourceQuota"`

	// <p>限制范围。</p>
	LimitRange *LimitRange `json:"LimitRange,omitnil,omitempty" name:"LimitRange"`

	// <p>系统节点池实例规格。详情参见<a href="https://cloud.tencent.com/document/product/213/11518">实例规格</a>描述</p>
	SystemNodeInstanceType *string `json:"SystemNodeInstanceType,omitnil,omitempty" name:"SystemNodeInstanceType"`

	// <p>系统节点池实例数量。</p>
	SystemNodeCount *uint64 `json:"SystemNodeCount,omitnil,omitempty" name:"SystemNodeCount"`

	// <p>纳管环境自动升配</p>
	AutoUpgradeClusterLevel *bool `json:"AutoUpgradeClusterLevel,omitnil,omitempty" name:"AutoUpgradeClusterLevel"`
}

type CosFileInfo struct {
	// 存储桶。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// COS文件地址。
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// 地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

// Predefined struct for user
type CreateEnvironmentRequestParams struct {
	// 环境名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境配置信息。
	Config *EnvironmentConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 环境描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否为默认环境。
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
}

type CreateEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// 环境名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境配置信息。
	Config *EnvironmentConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 环境描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否为默认环境。
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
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
	delete(f, "Name")
	delete(f, "Config")
	delete(f, "Description")
	delete(f, "IsDefault")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEnvironmentResponseParams struct {
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 工作流UUID。
	WorkflowUuid *string `json:"WorkflowUuid,omitnil,omitempty" name:"WorkflowUuid"`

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
type CreateVolumeRequestParams struct {
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 缓存卷类型，取值范围：
	// * SHARED：多点挂载共享存储
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 缓存卷规格，取值范围：
	// 
	// - SD：通用标准型
	// - HP：通用性能型
	// - TB：turbo标准型
	// - TP：turbo性能型
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 缓存卷大小（GB），Turbo系列需要指定。
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 是否开启默认扩容，仅turbo类型文件存储支持
	EnableAutoScaleUp *bool `json:"EnableAutoScaleUp,omitnil,omitempty" name:"EnableAutoScaleUp"`

	// turbo文件系统元数据属性，basic：标准型元数据；enhanced：增强型元数据
	MetaType *string `json:"MetaType,omitnil,omitempty" name:"MetaType"`
}

type CreateVolumeRequest struct {
	*tchttp.BaseRequest
	
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 缓存卷类型，取值范围：
	// * SHARED：多点挂载共享存储
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 缓存卷规格，取值范围：
	// 
	// - SD：通用标准型
	// - HP：通用性能型
	// - TB：turbo标准型
	// - TP：turbo性能型
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 缓存卷大小（GB），Turbo系列需要指定。
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 是否开启默认扩容，仅turbo类型文件存储支持
	EnableAutoScaleUp *bool `json:"EnableAutoScaleUp,omitnil,omitempty" name:"EnableAutoScaleUp"`

	// turbo文件系统元数据属性，basic：标准型元数据；enhanced：增强型元数据
	MetaType *string `json:"MetaType,omitnil,omitempty" name:"MetaType"`
}

func (r *CreateVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EnvironmentId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Spec")
	delete(f, "Description")
	delete(f, "Capacity")
	delete(f, "EnableAutoScaleUp")
	delete(f, "MetaType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVolumeResponseParams struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVolumeResponse struct {
	*tchttp.BaseResponse
	Response *CreateVolumeResponseParams `json:"Response"`
}

func (r *CreateVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CromwellConfig struct {
	// 工作流并发数
	MaxConcurrentWorkflows *uint64 `json:"MaxConcurrentWorkflows,omitnil,omitempty" name:"MaxConcurrentWorkflows"`

	// 作业并发数
	ConcurrentJobLimit *uint64 `json:"ConcurrentJobLimit,omitnil,omitempty" name:"ConcurrentJobLimit"`
}

type DatabaseOption struct {
	// 数据库可用区。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

// Predefined struct for user
type DeleteEnvironmentCacheRequestParams struct {
	// <p>环境ID。</p>
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// <p>缓存类型</p><p>枚举值：</p><ul><li>RUNTIME： 清理默认缓存卷的运行缓存目录</li><li>INPUT： 清理默认缓存卷的输入缓存目录</li><li>ALL： 清空环境下全部有效缓存卷</li><li>PATH： 指定缓存卷下指定路径，需要在Path中填入实际绝对路径</li></ul>
	CacheType *string `json:"CacheType,omitnil,omitempty" name:"CacheType"`

	// <p>指定路径删除</p><p>入参限制：以盘符开头的绝对路径地址</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type DeleteEnvironmentCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>环境ID。</p>
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// <p>缓存类型</p><p>枚举值：</p><ul><li>RUNTIME： 清理默认缓存卷的运行缓存目录</li><li>INPUT： 清理默认缓存卷的输入缓存目录</li><li>ALL： 清空环境下全部有效缓存卷</li><li>PATH： 指定缓存卷下指定路径，需要在Path中填入实际绝对路径</li></ul>
	CacheType *string `json:"CacheType,omitnil,omitempty" name:"CacheType"`

	// <p>指定路径删除</p><p>入参限制：以盘符开头的绝对路径地址</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

func (r *DeleteEnvironmentCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EnvironmentId")
	delete(f, "CacheType")
	delete(f, "Path")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEnvironmentCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentCacheResponseParams struct {
	// <p>工作流UUID。</p>
	WorkflowUuid *string `json:"WorkflowUuid,omitnil,omitempty" name:"WorkflowUuid"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEnvironmentCacheResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEnvironmentCacheResponseParams `json:"Response"`
}

func (r *DeleteEnvironmentCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentRequestParams struct {
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`
}

type DeleteEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`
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
	delete(f, "EnvironmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentResponseParams struct {
	// 工作流UUID。
	WorkflowUuid *string `json:"WorkflowUuid,omitnil,omitempty" name:"WorkflowUuid"`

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
type DeleteVolumeDataRequestParams struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 需要删除的路径。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type DeleteVolumeDataRequest struct {
	*tchttp.BaseRequest
	
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 需要删除的路径。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

func (r *DeleteVolumeDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeId")
	delete(f, "Path")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVolumeDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeDataResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVolumeDataResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVolumeDataResponseParams `json:"Response"`
}

func (r *DeleteVolumeDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeRequestParams struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`
}

type DeleteVolumeRequest struct {
	*tchttp.BaseRequest
	
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`
}

func (r *DeleteVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVolumeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVolumeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVolumeResponseParams `json:"Response"`
}

func (r *DeleteVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationVersionsRequestParams struct {
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>翻页入参</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>翻页入参</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeApplicationVersionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>翻页入参</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>翻页入参</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeApplicationVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "ApplicationId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationVersionsResponseParams struct {
	// <p>应用运行版本列表</p>
	ApplicationVersions []*ApplicationVersion `json:"ApplicationVersions,omitnil,omitempty" name:"ApplicationVersions"`

	// <p>应用运行版本列表总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationVersionsResponseParams `json:"Response"`
}

func (r *DescribeApplicationVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationsRequestParams struct {
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：应用名称</li><li>ApplicationId：应用ID</li><li>HasRun</li><li>CreatorId：创建人ID</li><li>Type：应用类型</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`
}

type DescribeApplicationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：应用名称</li><li>ApplicationId：应用ID</li><li>HasRun</li><li>CreatorId：创建人ID</li><li>Type：应用类型</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`
}

func (r *DescribeApplicationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "OrderBy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationsResponseParams struct {
	// <p>应用列表总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>应用列表</p>
	Applications []*Application `json:"Applications,omitnil,omitempty" name:"Applications"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationsResponseParams `json:"Response"`
}

func (r *DescribeApplicationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsRequestParams struct {
	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器，支持过滤字段：
	// - EnvironmentId：环境ID
	// - Name：名称
	// - Status：环境状态
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeEnvironmentsRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤器，支持过滤字段：
	// - EnvironmentId：环境ID
	// - Name：名称
	// - Status：环境状态
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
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
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEnvironmentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsResponseParams struct {
	// 符合条件的数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 环境详情列表。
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
type DescribeHPCClustersRequestParams struct {
	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - ClusterId：集群ID
	// - Name：名称
	// - Status：状态
	// - ConfirmDeadlineLt: 交付确认截止日期小于给定值的集群，如2026-01-13T16:00:00+08:00
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeHPCClustersRequest struct {
	*tchttp.BaseRequest
	
	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - ClusterId：集群ID
	// - Name：名称
	// - Status：状态
	// - ConfirmDeadlineLt: 交付确认截止日期小于给定值的集群，如2026-01-13T16:00:00+08:00
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeHPCClustersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHPCClustersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHPCClustersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHPCClustersResponseParams struct {
	// HPC集群。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Clusters []*HPCCluster `json:"Clusters,omitnil,omitempty" name:"Clusters"`

	// 符合条件的数量。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHPCClustersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHPCClustersResponseParams `json:"Response"`
}

func (r *DescribeHPCClustersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHPCClustersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHPCNodesRequestParams struct {
	// 集群ID。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - ClusterId：集群ID
	// - QueueId：队列ID
	// - NodeId：节点ID
	// - Name：名称
	// - Role：角色
	// - Type：类型
	// - Zone：可用区
	// - InstanceState：实例状态
	// - InstanceType：实例机型
	// - InstanceFamily：实例机型族
	// - InstanceChargeType：实例计费类型
	// - Tag：标签，Value格式为tagKey:tagValue
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeHPCNodesRequest struct {
	*tchttp.BaseRequest
	
	// 集群ID。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - ClusterId：集群ID
	// - QueueId：队列ID
	// - NodeId：节点ID
	// - Name：名称
	// - Role：角色
	// - Type：类型
	// - Zone：可用区
	// - InstanceState：实例状态
	// - InstanceType：实例机型
	// - InstanceFamily：实例机型族
	// - InstanceChargeType：实例计费类型
	// - Tag：标签，Value格式为tagKey:tagValue
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeHPCNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHPCNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHPCNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHPCNodesResponseParams struct {
	// HPC节点。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nodes []*HPCNode `json:"Nodes,omitnil,omitempty" name:"Nodes"`

	// 符合条件的数量。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHPCNodesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHPCNodesResponseParams `json:"Response"`
}

func (r *DescribeHPCNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHPCNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInputTemplatesRequestParams struct {
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：模板名称</li><li>InputTemplateId：模板ID</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>运行应用版本ID</p>
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type DescribeInputTemplatesRequest struct {
	*tchttp.BaseRequest
	
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：模板名称</li><li>InputTemplateId：模板ID</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>运行应用版本ID</p>
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

func (r *DescribeInputTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInputTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "ApplicationVersionId")
	delete(f, "ApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInputTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInputTemplatesResponseParams struct {
	// <p>运行应用参数模板列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputTemplates []*InputTemplate `json:"InputTemplates,omitnil,omitempty" name:"InputTemplates"`

	// <p>运行参数模板列表总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInputTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInputTemplatesResponseParams `json:"Response"`
}

func (r *DescribeInputTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInputTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsRequestParams struct {
	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：项目名称</li><li>ProjectId：项目ID</li><li>Region：地域</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeProjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>翻页入参</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页入参</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤器，支持过滤字段：</p><ul><li>Name：项目名称</li><li>ProjectId：项目ID</li><li>Region：地域</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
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
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsResponseParams struct {
	// <p>项目列表总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>项目列表</p>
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
type DescribePublicApplicationsRequestParams struct {
	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>父应用ID</p>
	ParentAppId *string `json:"ParentAppId,omitnil,omitempty" name:"ParentAppId"`

	// <p>应用类型</p><p>枚举值：</p><ul><li>WDL： WDL</li><li>NEXTFLOW： NEXTFLOW</li></ul>
	AppType *string `json:"AppType,omitnil,omitempty" name:"AppType"`
}

type DescribePublicApplicationsRequest struct {
	*tchttp.BaseRequest
	
	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>父应用ID</p>
	ParentAppId *string `json:"ParentAppId,omitnil,omitempty" name:"ParentAppId"`

	// <p>应用类型</p><p>枚举值：</p><ul><li>WDL： WDL</li><li>NEXTFLOW： NEXTFLOW</li></ul>
	AppType *string `json:"AppType,omitnil,omitempty" name:"AppType"`
}

func (r *DescribePublicApplicationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicApplicationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "ParentAppId")
	delete(f, "AppType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePublicApplicationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicApplicationsResponseParams struct {
	// <p>公共应用。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Applications []*PublicApplication `json:"Applications,omitnil,omitempty" name:"Applications"`

	// <p>符合条件的数量。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePublicApplicationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePublicApplicationsResponseParams `json:"Response"`
}

func (r *DescribePublicApplicationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicApplicationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRunGroupsRequestParams struct {
	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：任务批次名称
	// - RunGroupId：任务批次ID
	// - Status：任务批次状态
	// - ApplicationId：应用ID
	// - Type：类型（支持WDL，NEXTFLOW）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRunGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：任务批次名称
	// - RunGroupId：任务批次ID
	// - Status：任务批次状态
	// - ApplicationId：应用ID
	// - Type：类型（支持WDL，NEXTFLOW）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRunGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRunGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRunGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRunGroupsResponseParams struct {
	// 符合条件的数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 任务批次列表。
	RunGroups []*RunGroup `json:"RunGroups,omitnil,omitempty" name:"RunGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRunGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRunGroupsResponseParams `json:"Response"`
}

func (r *DescribeRunGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRunGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRunsRequestParams struct {
	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - RunGroupId：任务批次ID
	// - Status：任务状态
	// - RunUuid：任务UUID
	// - ApplicationId：应用ID
	// - UserDefinedId：用户定义ID（批量运行表格第一列）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeRunsRequest struct {
	*tchttp.BaseRequest
	
	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - RunGroupId：任务批次ID
	// - Status：任务状态
	// - RunUuid：任务UUID
	// - ApplicationId：应用ID
	// - UserDefinedId：用户定义ID（批量运行表格第一列）
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeRunsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRunsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRunsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRunsResponseParams struct {
	// 符合条件的数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 任务列表。
	Runs []*Run `json:"Runs,omitnil,omitempty" name:"Runs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRunsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRunsResponseParams `json:"Response"`
}

func (r *DescribeRunsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRunsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTablesRequestParams struct {
	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：表格名称
	// - TableId：表格ID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeTablesRequest struct {
	*tchttp.BaseRequest
	
	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：表格名称
	// - TableId：表格ID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTablesResponseParams struct {
	// 结果总数。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 表格列表。
	Tables []*Table `json:"Tables,omitnil,omitempty" name:"Tables"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTablesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTablesResponseParams `json:"Response"`
}

func (r *DescribeTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTablesRowsRequestParams struct {
	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 表格ID。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Tr：表格数据，支持模糊查询
	// - TableRowUuid：表格行UUID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeTablesRowsRequest struct {
	*tchttp.BaseRequest
	
	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 表格ID。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 返回数量，默认为10，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Tr：表格数据，支持模糊查询
	// - TableRowUuid：表格行UUID
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeTablesRowsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTablesRowsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "TableId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTablesRowsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTablesRowsResponseParams struct {
	// 结果总数。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 表格行列表。
	Rows []*TableRow `json:"Rows,omitnil,omitempty" name:"Rows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTablesRowsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTablesRowsResponseParams `json:"Response"`
}

func (r *DescribeTablesRowsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTablesRowsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumesRequestParams struct {
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：名称
	// - IsDefault：是否为默认
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeVolumesRequest struct {
	*tchttp.BaseRequest
	
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤器，支持过滤字段：
	// - Name：名称
	// - IsDefault：是否为默认
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeVolumesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EnvironmentId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVolumesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVolumesResponseParams struct {
	// 缓存卷。
	Volumes []*Volume `json:"Volumes,omitnil,omitempty" name:"Volumes"`

	// 符合条件的数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVolumesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVolumesResponseParams `json:"Response"`
}

func (r *DescribeVolumesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVolumesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Environment struct {
	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 环境名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境描述信息。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 环境地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 环境类型，取值范围：
	// - KUBERNETES：Kubernetes容器集群
	// - HPC：HPC高性能计算集群
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 环境状态，取值范围：
	// - INITIALIZING：创建中
	// - INITIALIZATION_ERROR：创建失败
	// - RUNNING：运行中
	// - ERROR：异常
	// - DELETING：正在删除
	// - DELETE_ERROR：删除失败
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 环境是否可用。环境需要可用才能投递计算任务。
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// 环境是否为默认环境。
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// 环境是否为托管环境。
	IsManaged *bool `json:"IsManaged,omitnil,omitempty" name:"IsManaged"`

	// 环境信息。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 云资源ID。
	ResourceIds *ResourceIds `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 上个工作流UUID。
	LastWorkflowUuid *string `json:"LastWorkflowUuid,omitnil,omitempty" name:"LastWorkflowUuid"`

	// 创建时间。
	CreationTime *string `json:"CreationTime,omitnil,omitempty" name:"CreationTime"`

	// 运行时配置。
	RuntimeConfig *EnvironmentRuntimeConfig `json:"RuntimeConfig,omitnil,omitempty" name:"RuntimeConfig"`
}

type EnvironmentConfig struct {
	// 私有网络配置。
	VPCOption *VPCOption `json:"VPCOption,omitnil,omitempty" name:"VPCOption"`

	// 计算集群配置。
	ClusterOption *ClusterOption `json:"ClusterOption,omitnil,omitempty" name:"ClusterOption"`

	// 数据库配置。
	DatabaseOption *DatabaseOption `json:"DatabaseOption,omitnil,omitempty" name:"DatabaseOption"`

	// 存储配置。
	StorageOption *StorageOption `json:"StorageOption,omitnil,omitempty" name:"StorageOption"`

	// 云服务器配置。
	CVMOption *CVMOption `json:"CVMOption,omitnil,omitempty" name:"CVMOption"`

	// 安全组配置。
	SecurityGroupOption *SecurityGroupOption `json:"SecurityGroupOption,omitnil,omitempty" name:"SecurityGroupOption"`
}

type EnvironmentRuntimeConfig struct {
	// Cromwell工作流引擎设置
	CromwellConfig *CromwellConfig `json:"CromwellConfig,omitnil,omitempty" name:"CromwellConfig"`

	// Nextflow工作流引擎设置
	NextflowConfig *NextflowConfig `json:"NextflowConfig,omitnil,omitempty" name:"NextflowConfig"`
}

type ExecutionTime struct {
	// 提交时间。
	SubmitTime *string `json:"SubmitTime,omitnil,omitempty" name:"SubmitTime"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type Filter struct {
	// 过滤字段。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 过滤字段值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type GetInputTemplateFileRequestParams struct {
	// <p>运行参数模板ID</p>
	InputTemplateId *string `json:"InputTemplateId,omitnil,omitempty" name:"InputTemplateId"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>运行应用版本ID</p>
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type GetInputTemplateFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>运行参数模板ID</p>
	InputTemplateId *string `json:"InputTemplateId,omitnil,omitempty" name:"InputTemplateId"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>运行应用版本ID</p>
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// <p>运行应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

func (r *GetInputTemplateFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetInputTemplateFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InputTemplateId")
	delete(f, "ProjectId")
	delete(f, "ApplicationVersionId")
	delete(f, "ApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetInputTemplateFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetInputTemplateFileResponseParams struct {
	// <p>COS签名url</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosSignedUrl *string `json:"CosSignedUrl,omitnil,omitempty" name:"CosSignedUrl"`

	// <p>模板内容</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetInputTemplateFileResponse struct {
	*tchttp.BaseResponse
	Response *GetInputTemplateFileResponseParams `json:"Response"`
}

func (r *GetInputTemplateFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetInputTemplateFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunCallsRequestParams struct {
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 作业路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type GetRunCallsRequest struct {
	*tchttp.BaseRequest
	
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 作业路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *GetRunCallsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunCallsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RunUuid")
	delete(f, "Path")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRunCallsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunCallsResponseParams struct {
	// 作业详情。
	Calls []*RunMetadata `json:"Calls,omitnil,omitempty" name:"Calls"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRunCallsResponse struct {
	*tchttp.BaseResponse
	Response *GetRunCallsResponseParams `json:"Response"`
}

func (r *GetRunCallsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunCallsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunJobLogRequestParams struct {
	// <p>任务Uuid。</p>
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// <p>子任务id</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>日志类型</p><p>枚举值：</p><ul><li>stdout： 标准输出</li><li>stderr： 标准错误</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>项目ID。<br>（不填使用指定地域下的默认项目）</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>子任务路径，无子任务可填空</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type GetRunJobLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务Uuid。</p>
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// <p>子任务id</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>日志类型</p><p>枚举值：</p><ul><li>stdout： 标准输出</li><li>stderr： 标准错误</li></ul>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>项目ID。<br>（不填使用指定地域下的默认项目）</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>子任务路径，无子任务可填空</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

func (r *GetRunJobLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunJobLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RunUuid")
	delete(f, "JobId")
	delete(f, "LogType")
	delete(f, "ProjectId")
	delete(f, "Path")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRunJobLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunJobLogResponseParams struct {
	// <p>日志内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRunJobLogResponse struct {
	*tchttp.BaseResponse
	Response *GetRunJobLogResponseParams `json:"Response"`
}

func (r *GetRunJobLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunJobLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunMetadataFileRequestParams struct {
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 需要获取的文件名。
	// 
	// 默认支持以下文件：
	// - nextflow.log
	// 
	// 提交时NFOption中report指定为true时，额外支持以下文件：
	// - execution_report.html
	// - execution_timeline.html
	// - execution_trace.txt
	// - pipeline_dag.html
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 需要批量获取的文件名。
	// 
	// 默认支持以下文件：
	// - nextflow.log
	// 
	// 提交时NFOption中report指定为true时，额外支持以下文件：
	// - execution_report.html
	// - execution_timeline.html
	// - execution_trace.txt
	// - pipeline_dag.html
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`
}

type GetRunMetadataFileRequest struct {
	*tchttp.BaseRequest
	
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 需要获取的文件名。
	// 
	// 默认支持以下文件：
	// - nextflow.log
	// 
	// 提交时NFOption中report指定为true时，额外支持以下文件：
	// - execution_report.html
	// - execution_timeline.html
	// - execution_trace.txt
	// - pipeline_dag.html
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 需要批量获取的文件名。
	// 
	// 默认支持以下文件：
	// - nextflow.log
	// 
	// 提交时NFOption中report指定为true时，额外支持以下文件：
	// - execution_report.html
	// - execution_timeline.html
	// - execution_trace.txt
	// - pipeline_dag.html
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`
}

func (r *GetRunMetadataFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunMetadataFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RunUuid")
	delete(f, "ProjectId")
	delete(f, "Key")
	delete(f, "Keys")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRunMetadataFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunMetadataFileResponseParams struct {
	// 文件预签名链接，一分钟内有效。
	CosSignedUrl *string `json:"CosSignedUrl,omitnil,omitempty" name:"CosSignedUrl"`

	// 批量文件预签名链接，一分钟内有效。
	CosSignedUrls []*string `json:"CosSignedUrls,omitnil,omitempty" name:"CosSignedUrls"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRunMetadataFileResponse struct {
	*tchttp.BaseResponse
	Response *GetRunMetadataFileResponseParams `json:"Response"`
}

func (r *GetRunMetadataFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunMetadataFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunStatusRequestParams struct {
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type GetRunStatusRequest struct {
	*tchttp.BaseRequest
	
	// 任务Uuid。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *GetRunStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RunUuid")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRunStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRunStatusResponseParams struct {
	// 作业详情。
	Metadata *RunMetadata `json:"Metadata,omitnil,omitempty" name:"Metadata"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRunStatusResponse struct {
	*tchttp.BaseResponse
	Response *GetRunStatusResponseParams `json:"Response"`
}

func (r *GetRunStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRunStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GitInfo struct {
	// Git地址。
	GitHttpPath *string `json:"GitHttpPath,omitnil,omitempty" name:"GitHttpPath"`

	// Git用户名。
	GitUserName *string `json:"GitUserName,omitnil,omitempty" name:"GitUserName"`

	// Git密码或者Token。
	GitTokenOrPassword *string `json:"GitTokenOrPassword,omitnil,omitempty" name:"GitTokenOrPassword"`

	// 分支。
	Branch *string `json:"Branch,omitnil,omitempty" name:"Branch"`

	// 标签。
	Tag *string `json:"Tag,omitnil,omitempty" name:"Tag"`
}

type HPCCluster struct {
	// <p>集群ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>调度器</p>
	Scheduler *string `json:"Scheduler,omitnil,omitempty" name:"Scheduler"`

	// <p>VPC ID</p>
	VPCId *string `json:"VPCId,omitnil,omitempty" name:"VPCId"`

	// <p>节点数量</p>
	NodeCount *uint64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>集群类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>系统名称</p>
	OsName *string `json:"OsName,omitnil,omitempty" name:"OsName"`

	// <p>调度器版本</p>
	SchedulerVersion *string `json:"SchedulerVersion,omitnil,omitempty" name:"SchedulerVersion"`

	// <p>集群VPC CIDR</p>
	VPCCIDRBlock *string `json:"VPCCIDRBlock,omitnil,omitempty" name:"VPCCIDRBlock"`

	// <p>集群确认交付截止日期</p>
	ConfirmDeadline *string `json:"ConfirmDeadline,omitnil,omitempty" name:"ConfirmDeadline"`

	// <p>状态原因</p>
	StatusReason *string `json:"StatusReason,omitnil,omitempty" name:"StatusReason"`

	// <p>隔离时间</p>
	IsolateTime *string `json:"IsolateTime,omitnil,omitempty" name:"IsolateTime"`

	// <p>消息</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// <p>是否开启删除保护</p>
	DeleteProtected *bool `json:"DeleteProtected,omitnil,omitempty" name:"DeleteProtected"`
}

type HPCDisk struct {
	// 硬盘ID。仅作为出参。
	DiskId *string `json:"DiskId,omitnil,omitempty" name:"DiskId"`

	// 硬盘大小
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type HPCGPUInfo struct {
	// GPU类型
	GPUType *string `json:"GPUType,omitnil,omitempty" name:"GPUType"`

	// GPU数量
	GPUCount *float64 `json:"GPUCount,omitnil,omitempty" name:"GPUCount"`
}

type HPCInstance struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// CPU数量
	CPU *int64 `json:"CPU,omitnil,omitempty" name:"CPU"`

	// 内存
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 状态
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 计费类型
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 系统名称
	OSName *string `json:"OSName,omitnil,omitempty" name:"OSName"`

	// 系统盘
	SystemDisk *HPCDisk `json:"SystemDisk,omitnil,omitempty" name:"SystemDisk"`

	// GPU
	GPUInfo *HPCGPUInfo `json:"GPUInfo,omitnil,omitempty" name:"GPUInfo"`

	// 内网IP地址
	PrivateIPAddresses []*string `json:"PrivateIPAddresses,omitnil,omitempty" name:"PrivateIPAddresses"`

	// 公网IP地址
	PublicIPAddresses []*string `json:"PublicIPAddresses,omitnil,omitempty" name:"PublicIPAddresses"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 到期时间
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// Uuid
	Uuid *string `json:"Uuid,omitnil,omitempty" name:"Uuid"`

	// 节点网络信息
	InternetInfo *HPCInternetInfo `json:"InternetInfo,omitnil,omitempty" name:"InternetInfo"`
}

type HPCInternetInfo struct {
	// <p>网络出口带宽，单位Mbps</p>
	InternetMaxBandwidthOut *int64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>网络收费类型</p><p>枚举值：</p><ul><li>BANDWIDTH_PREPAID： 预付费按带宽结算</li><li>TRAFFIC_POSTPAID_BY_HOUR： 流量按小时后付费</li><li>BANDWIDTH_POSTPAID_BY_HOUR： 带宽按小时后付费</li></ul>
	InternetChargeType *string `json:"InternetChargeType,omitnil,omitempty" name:"InternetChargeType"`
}

type HPCNode struct {
	// <p>节点ID</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>队列ID</p>
	QueueId *string `json:"QueueId,omitnil,omitempty" name:"QueueId"`

	// <p>集群ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>角色</p>
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// <p>类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>镜像ID</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>实例信息</p>
	Instance *HPCInstance `json:"Instance,omitnil,omitempty" name:"Instance"`

	// <p>标签</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>节点名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>队列名称</p>
	QueueName *string `json:"QueueName,omitnil,omitempty" name:"QueueName"`

	// <p>节点状态。取值范围：<br>IDLE 空闲<br>DOWN 节点下线<br>MIXED 节点部分使用<br>ALLOC  节点完全分配<br>DRAIN 排空，不接受新任务</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否存量节点</p>
	IsExistingNode *bool `json:"IsExistingNode,omitnil,omitempty" name:"IsExistingNode"`
}

// Predefined struct for user
type ImportCommonApplicationRequestParams struct {
	// <p>公共应用ID</p>
	CommonAppUuid *string `json:"CommonAppUuid,omitnil,omitempty" name:"CommonAppUuid"`

	// <p>公共应用重命名</p>
	CommonAppNewName *string `json:"CommonAppNewName,omitnil,omitempty" name:"CommonAppNewName"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>公共应用类型</p><p>枚举值：</p><ul><li>WDL： WDL</li><li>NEXTFLOW： NEXTFLOW</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>NEXTFLOW版本</p>
	NextflowVersion *string `json:"NextflowVersion,omitnil,omitempty" name:"NextflowVersion"`

	// <p>是否内部应用</p>
	Internal *bool `json:"Internal,omitnil,omitempty" name:"Internal"`
}

type ImportCommonApplicationRequest struct {
	*tchttp.BaseRequest
	
	// <p>公共应用ID</p>
	CommonAppUuid *string `json:"CommonAppUuid,omitnil,omitempty" name:"CommonAppUuid"`

	// <p>公共应用重命名</p>
	CommonAppNewName *string `json:"CommonAppNewName,omitnil,omitempty" name:"CommonAppNewName"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>公共应用类型</p><p>枚举值：</p><ul><li>WDL： WDL</li><li>NEXTFLOW： NEXTFLOW</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>NEXTFLOW版本</p>
	NextflowVersion *string `json:"NextflowVersion,omitnil,omitempty" name:"NextflowVersion"`

	// <p>是否内部应用</p>
	Internal *bool `json:"Internal,omitnil,omitempty" name:"Internal"`
}

func (r *ImportCommonApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportCommonApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CommonAppUuid")
	delete(f, "CommonAppNewName")
	delete(f, "ProjectId")
	delete(f, "Type")
	delete(f, "NextflowVersion")
	delete(f, "Internal")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImportCommonApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImportCommonApplicationResponseParams struct {
	// <p>应用ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImportCommonApplicationResponse struct {
	*tchttp.BaseResponse
	Response *ImportCommonApplicationResponseParams `json:"Response"`
}

func (r *ImportCommonApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportCommonApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImportTableFileRequestParams struct {
	// 表格关联的项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 表格名称。最多支持200个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 表格文件Cos对象路径。
	CosUri *string `json:"CosUri,omitnil,omitempty" name:"CosUri"`

	// 表格文件中每列的数据类型，支持的类型包括：Int、Float、String、File、Boolean、Array[Int]、Array[Float]、Array[String]、Array[File]、Array[Boolean]
	DataType []*string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 表格描述。最多支持500个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ImportTableFileRequest struct {
	*tchttp.BaseRequest
	
	// 表格关联的项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 表格名称。最多支持200个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 表格文件Cos对象路径。
	CosUri *string `json:"CosUri,omitnil,omitempty" name:"CosUri"`

	// 表格文件中每列的数据类型，支持的类型包括：Int、Float、String、File、Boolean、Array[Int]、Array[Float]、Array[String]、Array[File]、Array[Boolean]
	DataType []*string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// 表格描述。最多支持500个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ImportTableFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportTableFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "Name")
	delete(f, "CosUri")
	delete(f, "DataType")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImportTableFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImportTableFileResponseParams struct {
	// 表格ID。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImportTableFileResponse struct {
	*tchttp.BaseResponse
	Response *ImportTableFileResponseParams `json:"Response"`
}

func (r *ImportTableFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportTableFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type InputTemplate struct {
	// <p>唯一ID</p>
	Uuid *string `json:"Uuid,omitnil,omitempty" name:"Uuid"`

	// <p>应用输入模板ID</p>
	InputTemplateId *string `json:"InputTemplateId,omitnil,omitempty" name:"InputTemplateId"`

	// <p>关联项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>关联应用ID</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>关联应用版本</p>
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建人</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>创建人ID</p>
	CreatorId *string `json:"CreatorId,omitnil,omitempty" name:"CreatorId"`
}

type LimitRange struct {
	// 最大CPU设置
	MaxCPU *string `json:"MaxCPU,omitnil,omitempty" name:"MaxCPU"`

	// 最大内存设置（单位：Mi，Gi，Ti，M，G，T）
	MaxMemory *string `json:"MaxMemory,omitnil,omitempty" name:"MaxMemory"`
}

// Predefined struct for user
type ModifyVolumeRequestParams struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyVolumeRequest struct {
	*tchttp.BaseRequest
	
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyVolumeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVolumeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VolumeId")
	delete(f, "Name")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyVolumeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVolumeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyVolumeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyVolumeResponseParams `json:"Response"`
}

func (r *ModifyVolumeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVolumeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NFOption struct {
	// Config。
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// Profile。
	Profile *string `json:"Profile,omitnil,omitempty" name:"Profile"`

	// Report。
	Report *bool `json:"Report,omitnil,omitempty" name:"Report"`

	// Resume。
	Resume *bool `json:"Resume,omitnil,omitempty" name:"Resume"`

	// Nextflow引擎版本，取值范围：
	// - 22.10.7
	// - 23.10.1
	NFVersion *string `json:"NFVersion,omitnil,omitempty" name:"NFVersion"`

	// 启动路径。可填写指定缓存卷内的绝对路径，nextflow run 命令将在此路径执行。当WorkDir为COS路径时必填；当WorkDir为缓存卷路径时选填，不填默认使用WorkDir作为LaunchDir。
	LaunchDir *string `json:"LaunchDir,omitnil,omitempty" name:"LaunchDir"`
}

type NextflowConfig struct {
	// 工作流任务并发数
	ExecutorQueueSize *uint64 `json:"ExecutorQueueSize,omitnil,omitempty" name:"ExecutorQueueSize"`
}

type NotificationType struct {
	// 腾讯健康组学平台站点信息。
	StationMessage *bool `json:"StationMessage,omitnil,omitempty" name:"StationMessage"`

	// 邮箱列表。
	Email []*string `json:"Email,omitnil,omitempty" name:"Email"`

	// 当前用户邮箱。
	CurrentUserEmail *bool `json:"CurrentUserEmail,omitnil,omitempty" name:"CurrentUserEmail"`
}

type Project struct {
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>创建人</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>是否默认项目</p>
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`
}

type PublicApplication struct {
	// <p>应用ID。</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>类型。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>应用标记</p><p>枚举值：</p><ul><li>SUB_APP： 子应用</li><li>APP_COLLECTION： 合集</li><li>STANDALONE_APP： 独立应用</li></ul>
	AppGroupType *string `json:"AppGroupType,omitnil,omitempty" name:"AppGroupType"`

	// <p>Nextflow版本</p>
	NextflowVersion []*string `json:"NextflowVersion,omitnil,omitempty" name:"NextflowVersion"`

	// <p>应用分类</p>
	AppTags []*ToolRepoTag `json:"AppTags,omitnil,omitempty" name:"AppTags"`

	// <p>应用标识</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`
}

// Predefined struct for user
type RebootHPCNodesRequestParams struct {
	// <p>集群Id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>节点Id，例如ins-d1fc42ss</p>
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// <p>重启的关机类型。</p><p>枚举值：</p><ul><li>SOFT： 软关机</li><li>HARD： 硬关机</li><li>SOFT_FIRST： 优先软关机，失败再执行硬关机</li></ul><p>默认值：SOFT</p>
	StopType *string `json:"StopType,omitnil,omitempty" name:"StopType"`
}

type RebootHPCNodesRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群Id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>节点Id，例如ins-d1fc42ss</p>
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// <p>重启的关机类型。</p><p>枚举值：</p><ul><li>SOFT： 软关机</li><li>HARD： 硬关机</li><li>SOFT_FIRST： 优先软关机，失败再执行硬关机</li></ul><p>默认值：SOFT</p>
	StopType *string `json:"StopType,omitnil,omitempty" name:"StopType"`
}

func (r *RebootHPCNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RebootHPCNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "NodeIds")
	delete(f, "StopType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RebootHPCNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RebootHPCNodesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RebootHPCNodesResponse struct {
	*tchttp.BaseResponse
	Response *RebootHPCNodesResponseParams `json:"Response"`
}

func (r *RebootHPCNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RebootHPCNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourceIds struct {
	// 私有网络ID。
	VPCId *string `json:"VPCId,omitnil,omitempty" name:"VPCId"`

	// 子网ID。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 安全组ID。
	SecurityGroupId *string `json:"SecurityGroupId,omitnil,omitempty" name:"SecurityGroupId"`

	// TDSQL-C Mysql版数据库ID。
	TDSQLCId *string `json:"TDSQLCId,omitnil,omitempty" name:"TDSQLCId"`

	// 文件存储ID。
	CFSId *string `json:"CFSId,omitnil,omitempty" name:"CFSId"`

	// 文件存储类型：取值范围：
	// - SD：通用标准型
	// - HP：通用性能型
	// - TB：turbo标准型
	// - TP：turbo性能型
	CFSStorageType *string `json:"CFSStorageType,omitnil,omitempty" name:"CFSStorageType"`

	// 云服务器ID。
	CVMId *string `json:"CVMId,omitnil,omitempty" name:"CVMId"`

	// 弹性容器集群ID。
	EKSId *string `json:"EKSId,omitnil,omitempty" name:"EKSId"`

	// TKE容器集群ID。
	TKEId *string `json:"TKEId,omitnil,omitempty" name:"TKEId"`

	// TKE系统节点池ID。
	TKESystemNodePoolId *string `json:"TKESystemNodePoolId,omitnil,omitempty" name:"TKESystemNodePoolId"`
}

type ResourceQuota struct {
	// CPU Limit设置。
	CPULimit *string `json:"CPULimit,omitnil,omitempty" name:"CPULimit"`

	// 内存Limit设置（单位：Mi，Gi，Ti，M，G，T）
	MemoryLimit *string `json:"MemoryLimit,omitnil,omitempty" name:"MemoryLimit"`

	// Pods数量设置
	Pods *string `json:"Pods,omitnil,omitempty" name:"Pods"`
}

// Predefined struct for user
type RetryRunsRequestParams struct {
	// 项目ID。（不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 需要重试的任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 需要重试的任务UUID。
	RunUuids []*string `json:"RunUuids,omitnil,omitempty" name:"RunUuids"`

	// WDL运行选项，不填使用被重试的任务批次运行选项。
	WDLOption *RunOption `json:"WDLOption,omitnil,omitempty" name:"WDLOption"`

	// Nextflow运行选项，不填使用被重试的任务批次运行选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`
}

type RetryRunsRequest struct {
	*tchttp.BaseRequest
	
	// 项目ID。（不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 需要重试的任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 需要重试的任务UUID。
	RunUuids []*string `json:"RunUuids,omitnil,omitempty" name:"RunUuids"`

	// WDL运行选项，不填使用被重试的任务批次运行选项。
	WDLOption *RunOption `json:"WDLOption,omitnil,omitempty" name:"WDLOption"`

	// Nextflow运行选项，不填使用被重试的任务批次运行选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`
}

func (r *RetryRunsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryRunsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProjectId")
	delete(f, "RunGroupId")
	delete(f, "RunUuids")
	delete(f, "WDLOption")
	delete(f, "NFOption")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RetryRunsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RetryRunsResponseParams struct {
	// 新的任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RetryRunsResponse struct {
	*tchttp.BaseResponse
	Response *RetryRunsResponseParams `json:"Response"`
}

func (r *RetryRunsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RetryRunsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Run struct {
	// 任务UUID。
	RunUuid *string `json:"RunUuid,omitnil,omitempty" name:"RunUuid"`

	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 应用ID。
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 用户定义ID，单例运行为空。
	UserDefinedId *string `json:"UserDefinedId,omitnil,omitempty" name:"UserDefinedId"`

	// 表格ID，单例运行为空。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 表格行UUID，单例运行为空。
	TableRowUuid *string `json:"TableRowUuid,omitnil,omitempty" name:"TableRowUuid"`

	// 任务状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务输入。
	Input *string `json:"Input,omitnil,omitempty" name:"Input"`

	// 运行选项。
	//
	// Deprecated: Option is deprecated.
	Option *RunOption `json:"Option,omitnil,omitempty" name:"Option"`

	// 执行时间。
	ExecutionTime *ExecutionTime `json:"ExecutionTime,omitnil,omitempty" name:"ExecutionTime"`

	// 缓存信息。
	Cache *CacheInfo `json:"Cache,omitnil,omitempty" name:"Cache"`

	// 错误信息。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type RunApplicationRequestParams struct {
	// 应用ID。
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// 任务批次名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 投递环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 项目ID。（不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 任务批次描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 任务输入COS地址。（InputBase64和InputCosUri必选其一）
	InputCosUri *string `json:"InputCosUri,omitnil,omitempty" name:"InputCosUri"`

	// 任务输入JSON。需要进行base64编码。（InputBase64和InputCosUri必选其一）
	InputBase64 *string `json:"InputBase64,omitnil,omitempty" name:"InputBase64"`

	// 批量投递表格ID，不填表示单例投递。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 批量投递表格行UUID。不填表示表格全部行。
	TableRowUuids []*string `json:"TableRowUuids,omitnil,omitempty" name:"TableRowUuids"`

	// 任务缓存清理时间（小时）。不填或0表示不清理。
	CacheClearDelay *uint64 `json:"CacheClearDelay,omitnil,omitempty" name:"CacheClearDelay"`

	// 应用版本ID。不填表示使用当前最新版本。
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// WDL运行选项。
	Option *RunOption `json:"Option,omitnil,omitempty" name:"Option"`

	// Nextflow运行选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`

	// 工作目录，当前仅支持Nextflow。可填写指定缓存卷内的绝对路径或者COS路径，不填使用默认缓存卷内的默认路径。如果使用COS路径，NFOption中LaunchDir需填写指定缓存卷内的绝对路径作为启动路径。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 访问模式，不填默认私有。取值范围
	// - PRIVATE：私有应用
	// - PUBLIC：公共应用
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// 缓存卷ID，不填使用默认缓存卷，暂时仅支持Nextflow。
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// 是否开启结果通知。
	ResultNotification *bool `json:"ResultNotification,omitnil,omitempty" name:"ResultNotification"`

	// 是否开启超时通知。
	TimeoutNotification *bool `json:"TimeoutNotification,omitnil,omitempty" name:"TimeoutNotification"`

	// 任务超时通知时间（单位：分钟），支持5到2880分钟。
	TimeoutNotificationMinutes *uint64 `json:"TimeoutNotificationMinutes,omitnil,omitempty" name:"TimeoutNotificationMinutes"`

	// 接受通知邮件地址列表。
	EmailForNotification []*string `json:"EmailForNotification,omitnil,omitempty" name:"EmailForNotification"`
}

type RunApplicationRequest struct {
	*tchttp.BaseRequest
	
	// 应用ID。
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// 任务批次名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 投递环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 项目ID。（不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 任务批次描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 任务输入COS地址。（InputBase64和InputCosUri必选其一）
	InputCosUri *string `json:"InputCosUri,omitnil,omitempty" name:"InputCosUri"`

	// 任务输入JSON。需要进行base64编码。（InputBase64和InputCosUri必选其一）
	InputBase64 *string `json:"InputBase64,omitnil,omitempty" name:"InputBase64"`

	// 批量投递表格ID，不填表示单例投递。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 批量投递表格行UUID。不填表示表格全部行。
	TableRowUuids []*string `json:"TableRowUuids,omitnil,omitempty" name:"TableRowUuids"`

	// 任务缓存清理时间（小时）。不填或0表示不清理。
	CacheClearDelay *uint64 `json:"CacheClearDelay,omitnil,omitempty" name:"CacheClearDelay"`

	// 应用版本ID。不填表示使用当前最新版本。
	ApplicationVersionId *string `json:"ApplicationVersionId,omitnil,omitempty" name:"ApplicationVersionId"`

	// WDL运行选项。
	Option *RunOption `json:"Option,omitnil,omitempty" name:"Option"`

	// Nextflow运行选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`

	// 工作目录，当前仅支持Nextflow。可填写指定缓存卷内的绝对路径或者COS路径，不填使用默认缓存卷内的默认路径。如果使用COS路径，NFOption中LaunchDir需填写指定缓存卷内的绝对路径作为启动路径。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 访问模式，不填默认私有。取值范围
	// - PRIVATE：私有应用
	// - PUBLIC：公共应用
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// 缓存卷ID，不填使用默认缓存卷，暂时仅支持Nextflow。
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// 是否开启结果通知。
	ResultNotification *bool `json:"ResultNotification,omitnil,omitempty" name:"ResultNotification"`

	// 是否开启超时通知。
	TimeoutNotification *bool `json:"TimeoutNotification,omitnil,omitempty" name:"TimeoutNotification"`

	// 任务超时通知时间（单位：分钟），支持5到2880分钟。
	TimeoutNotificationMinutes *uint64 `json:"TimeoutNotificationMinutes,omitnil,omitempty" name:"TimeoutNotificationMinutes"`

	// 接受通知邮件地址列表。
	EmailForNotification []*string `json:"EmailForNotification,omitnil,omitempty" name:"EmailForNotification"`
}

func (r *RunApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "Name")
	delete(f, "EnvironmentId")
	delete(f, "ProjectId")
	delete(f, "Description")
	delete(f, "InputCosUri")
	delete(f, "InputBase64")
	delete(f, "TableId")
	delete(f, "TableRowUuids")
	delete(f, "CacheClearDelay")
	delete(f, "ApplicationVersionId")
	delete(f, "Option")
	delete(f, "NFOption")
	delete(f, "WorkDir")
	delete(f, "AccessMode")
	delete(f, "VolumeIds")
	delete(f, "ResultNotification")
	delete(f, "TimeoutNotification")
	delete(f, "TimeoutNotificationMinutes")
	delete(f, "EmailForNotification")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunApplicationResponseParams struct {
	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunApplicationResponse struct {
	*tchttp.BaseResponse
	Response *RunApplicationResponseParams `json:"Response"`
}

func (r *RunApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RunConstraints struct {
	// <p>运行时可选的Nextflow版本</p>
	NextflowVersion []*string `json:"NextflowVersion,omitnil,omitempty" name:"NextflowVersion"`
}

type RunGroup struct {
	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 项目ID。
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称。
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 应用ID。
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// 应用名称。
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// 应用类型。
	ApplicationType *string `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// 应用版本。
	ApplicationVersion *ApplicationVersion `json:"ApplicationVersion,omitnil,omitempty" name:"ApplicationVersion"`

	// 应用访问类型：
	// - PRIVATE 私有应用
	// - PUBLIC 公共应用
	AccessMode *string `json:"AccessMode,omitnil,omitempty" name:"AccessMode"`

	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 环境名称。
	EnvironmentName *string `json:"EnvironmentName,omitnil,omitempty" name:"EnvironmentName"`

	// 表格ID，单例运行为空。
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 任务名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 任务状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务批次类型 ：
	// - WDL
	// - NEXTFLOW
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 工作目录。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 任务输入。
	Input *string `json:"Input,omitnil,omitempty" name:"Input"`

	// 任务输入类型：
	// - JSON: 导入JSON
	// - MANUAL: 手动输入
	// - COS: COS文件
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`

	// 输入COS地址。
	InputCosUri *string `json:"InputCosUri,omitnil,omitempty" name:"InputCosUri"`

	// 输入模板ID。
	InputTemplateId *string `json:"InputTemplateId,omitnil,omitempty" name:"InputTemplateId"`

	// WDL运行选项。
	Option *RunOption `json:"Option,omitnil,omitempty" name:"Option"`

	// Nextflow运行选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`

	// 使用的缓存卷。
	Volumes []*VolumeInfo `json:"Volumes,omitnil,omitempty" name:"Volumes"`

	// 任务总数量。
	TotalRun *uint64 `json:"TotalRun,omitnil,omitempty" name:"TotalRun"`

	// 各状态任务的数量。
	RunStatusCounts []*RunStatusCount `json:"RunStatusCounts,omitnil,omitempty" name:"RunStatusCounts"`

	// 执行时间。
	ExecutionTime *ExecutionTime `json:"ExecutionTime,omitnil,omitempty" name:"ExecutionTime"`

	// 错误信息。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 任务批次通知。
	Notification *RunGroupNotification `json:"Notification,omitnil,omitempty" name:"Notification"`

	// 创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 创建者。
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建者ID。
	CreatorId *string `json:"CreatorId,omitnil,omitempty" name:"CreatorId"`

	// 运行结果通知方式。
	ResultNotify *string `json:"ResultNotify,omitnil,omitempty" name:"ResultNotify"`
}

type RunGroupNotification struct {
	// 结果通知。
	ResultNotification *RunGroupResultNotification `json:"ResultNotification,omitnil,omitempty" name:"ResultNotification"`

	// 超时通知。
	TimeoutNotification *RunGroupTimeoutNotification `json:"TimeoutNotification,omitnil,omitempty" name:"TimeoutNotification"`
}

type RunGroupResultNotification struct {
	// 通知类型。
	NotificationType *NotificationType `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`
}

type RunGroupTimeoutNotification struct {
	// 任务批次超时时间，单位分钟。
	TimeoutMinutes *uint64 `json:"TimeoutMinutes,omitnil,omitempty" name:"TimeoutMinutes"`

	// 通知类型。
	NotificationType *NotificationType `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`
}

type RunMetadata struct {
	// 任务类型。
	RunType *string `json:"RunType,omitnil,omitempty" name:"RunType"`

	// 任务ID。
	RunId *string `json:"RunId,omitnil,omitempty" name:"RunId"`

	// 父层ID。
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 作业ID。
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// 作业名称。
	CallName *string `json:"CallName,omitnil,omitempty" name:"CallName"`

	// Scatter索引。
	ScatterIndex *string `json:"ScatterIndex,omitnil,omitempty" name:"ScatterIndex"`

	// 输入。
	Input *string `json:"Input,omitnil,omitempty" name:"Input"`

	// 输出。
	Output *string `json:"Output,omitnil,omitempty" name:"Output"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 错误信息。
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`

	// 开始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 提交时间。
	SubmitTime *string `json:"SubmitTime,omitnil,omitempty" name:"SubmitTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 命令行。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 运行时。
	Runtime *string `json:"Runtime,omitnil,omitempty" name:"Runtime"`

	// 预处理。
	Preprocess *bool `json:"Preprocess,omitnil,omitempty" name:"Preprocess"`

	// 后处理。
	PostProcess *bool `json:"PostProcess,omitnil,omitempty" name:"PostProcess"`

	// Cache命中
	CallCached *bool `json:"CallCached,omitnil,omitempty" name:"CallCached"`

	// 工作目录。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 标准输出。
	Stdout *string `json:"Stdout,omitnil,omitempty" name:"Stdout"`

	// 错误输出。
	Stderr *string `json:"Stderr,omitnil,omitempty" name:"Stderr"`

	// 其他信息。
	Meta *string `json:"Meta,omitnil,omitempty" name:"Meta"`
}

type RunOption struct {
	// 运行失败模式，取值范围：
	// - ContinueWhilePossible
	// - NoNewCalls
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`

	// 是否使用Call-Caching功能。
	UseCallCache *bool `json:"UseCallCache,omitnil,omitempty" name:"UseCallCache"`

	// 是否使用错误挂起功能。
	UseErrorOnHold *bool `json:"UseErrorOnHold,omitnil,omitempty" name:"UseErrorOnHold"`

	// 输出归档COS路径。
	FinalWorkflowOutputsDir *string `json:"FinalWorkflowOutputsDir,omitnil,omitempty" name:"FinalWorkflowOutputsDir"`

	// 是否使用相对目录归档输出。
	UseRelativeOutputPaths *bool `json:"UseRelativeOutputPaths,omitnil,omitempty" name:"UseRelativeOutputPaths"`

	// 是否添加运行信息到输出目录中
	AddRunInfoToOutputDir *bool `json:"AddRunInfoToOutputDir,omitnil,omitempty" name:"AddRunInfoToOutputDir"`
}

type RunStatusCount struct {
	// 状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 数量。
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`
}

// Predefined struct for user
type RunWorkflowRequestParams struct {
	// 任务批次名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 投递环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 工作流Git仓库信息。
	GitSource *GitInfo `json:"GitSource,omitnil,omitempty" name:"GitSource"`

	// 工作流类型。
	// 
	// 支持类型：
	// - NEXTFLOW
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Nextflow选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 任务批次描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 任务输入JSON。需要进行base64编码。
	// （InputBase64和InputCosUri必选其一）
	InputBase64 *string `json:"InputBase64,omitnil,omitempty" name:"InputBase64"`

	// 任务输入COS地址。
	// （InputBase64和InputCosUri必选其一）
	InputCosUri *string `json:"InputCosUri,omitnil,omitempty" name:"InputCosUri"`

	// 任务缓存清理时间（小时）。不填或0表示不清理。
	CacheClearDelay *uint64 `json:"CacheClearDelay,omitnil,omitempty" name:"CacheClearDelay"`

	// 工作目录，可填写指定缓存卷内的绝对路径，不填使用默认缓存卷内的默认路径，暂时仅支持Nextflow。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 缓存卷ID，不填使用默认缓存卷，暂时仅支持Nextflow。
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// 工作流入口文件，不填使用默认入口文件。
	Entrypoint *string `json:"Entrypoint,omitnil,omitempty" name:"Entrypoint"`
}

type RunWorkflowRequest struct {
	*tchttp.BaseRequest
	
	// 任务批次名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 投递环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 工作流Git仓库信息。
	GitSource *GitInfo `json:"GitSource,omitnil,omitempty" name:"GitSource"`

	// 工作流类型。
	// 
	// 支持类型：
	// - NEXTFLOW
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Nextflow选项。
	NFOption *NFOption `json:"NFOption,omitnil,omitempty" name:"NFOption"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 任务批次描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 任务输入JSON。需要进行base64编码。
	// （InputBase64和InputCosUri必选其一）
	InputBase64 *string `json:"InputBase64,omitnil,omitempty" name:"InputBase64"`

	// 任务输入COS地址。
	// （InputBase64和InputCosUri必选其一）
	InputCosUri *string `json:"InputCosUri,omitnil,omitempty" name:"InputCosUri"`

	// 任务缓存清理时间（小时）。不填或0表示不清理。
	CacheClearDelay *uint64 `json:"CacheClearDelay,omitnil,omitempty" name:"CacheClearDelay"`

	// 工作目录，可填写指定缓存卷内的绝对路径，不填使用默认缓存卷内的默认路径，暂时仅支持Nextflow。
	WorkDir *string `json:"WorkDir,omitnil,omitempty" name:"WorkDir"`

	// 缓存卷ID，不填使用默认缓存卷，暂时仅支持Nextflow。
	VolumeIds []*string `json:"VolumeIds,omitnil,omitempty" name:"VolumeIds"`

	// 工作流入口文件，不填使用默认入口文件。
	Entrypoint *string `json:"Entrypoint,omitnil,omitempty" name:"Entrypoint"`
}

func (r *RunWorkflowRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunWorkflowRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "EnvironmentId")
	delete(f, "GitSource")
	delete(f, "Type")
	delete(f, "NFOption")
	delete(f, "ProjectId")
	delete(f, "Description")
	delete(f, "InputBase64")
	delete(f, "InputCosUri")
	delete(f, "CacheClearDelay")
	delete(f, "WorkDir")
	delete(f, "VolumeIds")
	delete(f, "Entrypoint")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunWorkflowRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunWorkflowResponseParams struct {
	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunWorkflowResponse struct {
	*tchttp.BaseResponse
	Response *RunWorkflowResponseParams `json:"Response"`
}

func (r *RunWorkflowResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunWorkflowResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SecurityGroupOption struct {
	// 安全组ID。
	SecurityGroupId *string `json:"SecurityGroupId,omitnil,omitempty" name:"SecurityGroupId"`
}

type StorageOption struct {
	// 文件存储类型，取值范围：
	// - SD：通用标准型
	// - HP：通用性能型
	// - TB：turbo标准型
	// - TP：turbo性能型
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 文件存储可用区。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 文件系统容量，turbo系列必填，单位为GiB。 
	// - turbo标准型起售40TiB，即40960GiB；扩容步长20TiB，即20480 GiB。
	// - turbo性能型起售20TiB，即20480 GiB；扩容步长10TiB，即10240 GiB。
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 是否开启默认扩容，仅turbo类型文件存储支持
	EnableAutoScaleUp *bool `json:"EnableAutoScaleUp,omitnil,omitempty" name:"EnableAutoScaleUp"`

	// turbo文件系统元数据属性，basic：标准型元数据；enhanced：增强型元数据
	MetaType *string `json:"MetaType,omitnil,omitempty" name:"MetaType"`
}

type Table struct {
	// 表格ID
	TableId *string `json:"TableId,omitnil,omitempty" name:"TableId"`

	// 关联项目ID
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 表格名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 表格描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 表格列
	Columns []*TableColumn `json:"Columns,omitnil,omitempty" name:"Columns"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建人
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 创建人ID
	CreatorId *string `json:"CreatorId,omitnil,omitempty" name:"CreatorId"`
}

type TableColumn struct {
	// 列名称
	Header *string `json:"Header,omitnil,omitempty" name:"Header"`

	// 列数据类型
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`
}

type TableRow struct {
	// 表格行UUID。
	TableRowUuid *string `json:"TableRowUuid,omitnil,omitempty" name:"TableRowUuid"`

	// 表格行内容。
	Content []*string `json:"Content,omitnil,omitempty" name:"Content"`
}

type Tag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type TerminateRunGroupRequestParams struct {
	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type TerminateRunGroupRequest struct {
	*tchttp.BaseRequest
	
	// 任务批次ID。
	RunGroupId *string `json:"RunGroupId,omitnil,omitempty" name:"RunGroupId"`

	// 项目ID。
	// （不填使用指定地域下的默认项目）
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *TerminateRunGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateRunGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RunGroupId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "TerminateRunGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type TerminateRunGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type TerminateRunGroupResponse struct {
	*tchttp.BaseResponse
	Response *TerminateRunGroupResponseParams `json:"Response"`
}

func (r *TerminateRunGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *TerminateRunGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ToolRepoTag struct {
	// <p>应用分类标签ID</p>
	TagId *string `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>应用分类标签名称</p>
	TagName *string `json:"TagName,omitnil,omitempty" name:"TagName"`
}

type VPCOption struct {
	// <p>私有网络ID（VPCId和VPCCIDRBlock必选其一。若使用VPCId，则使用现用私有网络；若使用VPCCIDRBlock，则创建新的私有网络）</p>
	VPCId *string `json:"VPCId,omitnil,omitempty" name:"VPCId"`

	// <p>子网ID（SubnetId和SubnetZone&amp;SubnetCIDRBlock必选其一。若使用SubnetId，则使用现用子网；若使用SubnetZone&amp;SubnetCIDRBlock，则创建新的子网）</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>子网可用区。</p>
	SubnetZone *string `json:"SubnetZone,omitnil,omitempty" name:"SubnetZone"`

	// <p>私有网络CIDR。</p>
	VPCCIDRBlock *string `json:"VPCCIDRBlock,omitnil,omitempty" name:"VPCCIDRBlock"`

	// <p>子网CIDR。</p>
	SubnetCIDRBlock *string `json:"SubnetCIDRBlock,omitnil,omitempty" name:"SubnetCIDRBlock"`
}

type Volume struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 环境ID。
	EnvironmentId *string `json:"EnvironmentId,omitnil,omitempty" name:"EnvironmentId"`

	// 缓存卷类型，取值范围：
	// * SHARED：多点挂载共享存储
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 缓存卷规格，取值范围：
	// 
	// - SD：通用标准型
	// - HP：通用性能型
	// - TB：turbo标准型
	// - TP：turbo性能型
	Spec *string `json:"Spec,omitnil,omitempty" name:"Spec"`

	// 缓存卷大小（GB）。
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 缓存卷使用量（Byte）。
	Usage *uint64 `json:"Usage,omitnil,omitempty" name:"Usage"`

	// 缓存卷吞吐上限（MiB/s）。
	BandwidthLimit *float64 `json:"BandwidthLimit,omitnil,omitempty" name:"BandwidthLimit"`

	// 默认挂载路径。
	DefaultMountPath *string `json:"DefaultMountPath,omitnil,omitempty" name:"DefaultMountPath"`

	// 是否为默认缓存卷。
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// 状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// turbo自动扩容策略
	AutoScaleUpRule *VolumeAutoScaleUpRule `json:"AutoScaleUpRule,omitnil,omitempty" name:"AutoScaleUpRule"`

	// turbo元数据属性
	MetaType *string `json:"MetaType,omitnil,omitempty" name:"MetaType"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

type VolumeAutoScaleUpRule struct {
	// 自动扩容策略开启，关闭
	// 示例值：open,close
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 集群用量占比，到达这个值后开始扩容,范围[10-90]
	ScaleThreshold *int64 `json:"ScaleThreshold,omitnil,omitempty" name:"ScaleThreshold"`

	// 扩容后使用量跟集群总量比例,范围[10-90]
	TargetThreshold *int64 `json:"TargetThreshold,omitnil,omitempty" name:"TargetThreshold"`
}

type VolumeInfo struct {
	// 缓存卷ID。
	VolumeId *string `json:"VolumeId,omitnil,omitempty" name:"VolumeId"`

	// 名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 挂载路径。
	MountPath *string `json:"MountPath,omitnil,omitempty" name:"MountPath"`
}