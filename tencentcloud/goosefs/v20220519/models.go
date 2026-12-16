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

package v20220519

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type AddCrossVpcSubnetSupportForClientNodeRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 子网信息
	SubnetInfo *SubnetInfo `json:"SubnetInfo,omitnil,omitempty" name:"SubnetInfo"`
}

type AddCrossVpcSubnetSupportForClientNodeRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 子网信息
	SubnetInfo *SubnetInfo `json:"SubnetInfo,omitnil,omitempty" name:"SubnetInfo"`
}

func (r *AddCrossVpcSubnetSupportForClientNodeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCrossVpcSubnetSupportForClientNodeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "SubnetInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCrossVpcSubnetSupportForClientNodeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCrossVpcSubnetSupportForClientNodeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCrossVpcSubnetSupportForClientNodeResponse struct {
	*tchttp.BaseResponse
	Response *AddCrossVpcSubnetSupportForClientNodeResponseParams `json:"Response"`
}

func (r *AddCrossVpcSubnetSupportForClientNodeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCrossVpcSubnetSupportForClientNodeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AttachFileSystemBucketRequestParams struct {
	// 无
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 关联新Bucket
	Bucket *MappedBucket `json:"Bucket,omitnil,omitempty" name:"Bucket"`
}

type AttachFileSystemBucketRequest struct {
	*tchttp.BaseRequest
	
	// 无
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 关联新Bucket
	Bucket *MappedBucket `json:"Bucket,omitnil,omitempty" name:"Bucket"`
}

func (r *AttachFileSystemBucketRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AttachFileSystemBucketRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "Bucket")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AttachFileSystemBucketRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AttachFileSystemBucketResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AttachFileSystemBucketResponse struct {
	*tchttp.BaseResponse
	Response *AttachFileSystemBucketResponseParams `json:"Response"`
}

func (r *AttachFileSystemBucketResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AttachFileSystemBucketResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAddClientNodesRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 添加客户端节点列表
	ClientNodes []*LinuxNodeAttribute `json:"ClientNodes,omitnil,omitempty" name:"ClientNodes"`

	// 是否单集群默认是false	
	SingleClusterFlag *bool `json:"SingleClusterFlag,omitnil,omitempty" name:"SingleClusterFlag"`

	// 客户端集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type BatchAddClientNodesRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 添加客户端节点列表
	ClientNodes []*LinuxNodeAttribute `json:"ClientNodes,omitnil,omitempty" name:"ClientNodes"`

	// 是否单集群默认是false	
	SingleClusterFlag *bool `json:"SingleClusterFlag,omitnil,omitempty" name:"SingleClusterFlag"`

	// 客户端集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *BatchAddClientNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAddClientNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "ClientNodes")
	delete(f, "SingleClusterFlag")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchAddClientNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAddClientNodesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchAddClientNodesResponse struct {
	*tchttp.BaseResponse
	Response *BatchAddClientNodesResponseParams `json:"Response"`
}

func (r *BatchAddClientNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAddClientNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchDeleteClientNodesRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 删除的客户端节点列表
	ClientNodes []*LinuxNodeAttribute `json:"ClientNodes,omitnil,omitempty" name:"ClientNodes"`

	// 是否单集群，默认是false
	SingleClusterFlag *bool `json:"SingleClusterFlag,omitnil,omitempty" name:"SingleClusterFlag"`

	// 客户端集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type BatchDeleteClientNodesRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 删除的客户端节点列表
	ClientNodes []*LinuxNodeAttribute `json:"ClientNodes,omitnil,omitempty" name:"ClientNodes"`

	// 是否单集群，默认是false
	SingleClusterFlag *bool `json:"SingleClusterFlag,omitnil,omitempty" name:"SingleClusterFlag"`

	// 客户端集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *BatchDeleteClientNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchDeleteClientNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "ClientNodes")
	delete(f, "SingleClusterFlag")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchDeleteClientNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchDeleteClientNodesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchDeleteClientNodesResponse struct {
	*tchttp.BaseResponse
	Response *BatchDeleteClientNodesResponseParams `json:"Response"`
}

func (r *BatchDeleteClientNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchDeleteClientNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BuildClientNodeMountCommandRequestParams struct {
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>自定义挂载目录的绝对路径, 如果未指定, 则会使用默认值, 格式/goosefsx/${fs_id}-proxy. 比如/goosefsx/x-c60-a2b3d4-proxy</p>
	CustomMountDir *string `json:"CustomMountDir,omitnil,omitempty" name:"CustomMountDir"`

	// <p>客户端集群ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type BuildClientNodeMountCommandRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>自定义挂载目录的绝对路径, 如果未指定, 则会使用默认值, 格式/goosefsx/${fs_id}-proxy. 比如/goosefsx/x-c60-a2b3d4-proxy</p>
	CustomMountDir *string `json:"CustomMountDir,omitnil,omitempty" name:"CustomMountDir"`

	// <p>客户端集群ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *BuildClientNodeMountCommandRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BuildClientNodeMountCommandRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "CustomMountDir")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BuildClientNodeMountCommandRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BuildClientNodeMountCommandResponseParams struct {
	// <p>挂载命令</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BuildClientNodeMountCommandResponse struct {
	*tchttp.BaseResponse
	Response *BuildClientNodeMountCommandResponseParams `json:"Response"`
}

func (r *BuildClientNodeMountCommandResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BuildClientNodeMountCommandResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BuildCustomerClusterRequestParams struct {
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>vpc网络ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>集群名称</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

type BuildCustomerClusterRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>vpc网络ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>集群名称</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

func (r *BuildCustomerClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BuildCustomerClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "ClusterName")
	delete(f, "Zone")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BuildCustomerClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BuildCustomerClusterResponseParams struct {
	// <p>客户端集群Id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BuildCustomerClusterResponse struct {
	*tchttp.BaseResponse
	Response *BuildCustomerClusterResponseParams `json:"Response"`
}

func (r *BuildCustomerClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BuildCustomerClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelLoadTaskRequestParams struct {
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type CancelLoadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *CancelLoadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelLoadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelLoadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelLoadTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelLoadTaskResponse struct {
	*tchttp.BaseResponse
	Response *CancelLoadTaskResponseParams `json:"Response"`
}

func (r *CancelLoadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelLoadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelPolicyRuleExecuteRecordRequestParams struct {
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>执行记录id</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`
}

type CancelPolicyRuleExecuteRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>执行记录id</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`
}

func (r *CancelPolicyRuleExecuteRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelPolicyRuleExecuteRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "FileSystemId")
	delete(f, "RecordId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelPolicyRuleExecuteRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelPolicyRuleExecuteRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelPolicyRuleExecuteRecordResponse struct {
	*tchttp.BaseResponse
	Response *CancelPolicyRuleExecuteRecordResponseParams `json:"Response"`
}

func (r *CancelPolicyRuleExecuteRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelPolicyRuleExecuteRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ChargeAttribute struct {
	// 到期时间
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// 付费方式
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 自动付费标识：0:默认未设置 1:自动续费 2 不自动续费
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// 资源ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type ClientClusterManagerNodeInfo struct {
	// 客户端节点IP
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`

	// 节点Instance Id
	NodeInstanceId *string `json:"NodeInstanceId,omitnil,omitempty" name:"NodeInstanceId"`

	// 初始密码
	InitialPassword *string `json:"InitialPassword,omitnil,omitempty" name:"InitialPassword"`

	// 所属集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type ClientNodeAttribute struct {
	// <p>客户端节点IP</p>
	ClientNodeIp *string `json:"ClientNodeIp,omitnil,omitempty" name:"ClientNodeIp"`

	// <p>客户端节点服务状态, Active(运行中), Adding(添加中), Destroying(销毁中), Down(已停止)</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>客户端节点类型，extend(扩展节点)，manager(管理节点)</p>
	ClientType *string `json:"ClientType,omitnil,omitempty" name:"ClientType"`

	// <p>节点所属vpcid</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>节点所属子网id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>cvmId</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>自定义挂载点</p>
	MountPoint *string `json:"MountPoint,omitnil,omitempty" name:"MountPoint"`

	// <p>客户端集群id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`


	MountPoints []*MountPointEntry `json:"MountPoints,omitnil,omitempty" name:"MountPoints"`
}

type ClientToken struct {
	// 节点 IP
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`

	// 挂载点
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalDirectory *string `json:"LocalDirectory,omitnil,omitempty" name:"LocalDirectory"`

	// 可以访问的 GooseFS 目录
	// 注意：此字段可能返回 null，表示取不到有效值。
	GooseFSDirectory *string `json:"GooseFSDirectory,omitnil,omitempty" name:"GooseFSDirectory"`

	// token
	// 注意：此字段可能返回 null，表示取不到有效值。
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type ClusterInfo struct {
	// <p>集群ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>集群名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>子网所在的可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>集群类型, 可填goosefs</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>集群状态 ACTIVE(运行中), CREATING(创建中), DESTROYING(销毁中), FAIL(创建失败),Expanding(扩容中)</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>vpc ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新属性时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Tag数组</p>
	Tag []*Tag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>集群版本号</p>
	SoftVersion *string `json:"SoftVersion,omitnil,omitempty" name:"SoftVersion"`

	// <p>集群部署模式</p>
	ClusterDeployType *string `json:"ClusterDeployType,omitnil,omitempty" name:"ClusterDeployType"`

	// <p>集群容量，master 托管模式时=纳管 worker 容量</p>
	DataCapacity *int64 `json:"DataCapacity,omitnil,omitempty" name:"DataCapacity"`

	// <p>master 节点数量</p>
	MasterNodeCount *int64 `json:"MasterNodeCount,omitnil,omitempty" name:"MasterNodeCount"`

	// <p>worker 节点数量</p>
	WorkerNodeCount *int64 `json:"WorkerNodeCount,omitnil,omitempty" name:"WorkerNodeCount"`

	// <p>client 节点数</p>
	ClientNodeCount *int64 `json:"ClientNodeCount,omitnil,omitempty" name:"ClientNodeCount"`

	// <p>拥有者Uin</p>
	OwnerUin *uint64 `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`
}

type ClusterMountAttr struct {
	// 挂载的文件系统Id
	StorageFileSystemId *string `json:"StorageFileSystemId,omitnil,omitempty" name:"StorageFileSystemId"`

	// 客户端集群挂载点。入参是节点的自定义挂载点，出参是集群的默认挂载点
	// 注意：此字段可能返回 null，表示取不到有效值。
	MountPoint *string `json:"MountPoint,omitnil,omitempty" name:"MountPoint"`
}

// Predefined struct for user
type CreateDataRepositoryTaskRequestParams struct {
	// <p>数据流通任务类型, FS_TO_COS(文件系统到COS Bucket),或者COS_TO_FS(COS Bucket到文件系统)</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>COS存储桶名</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>对于FS_TO_COS, TaskPath是Bucket映射目录的相对路径, 对于COS_TO_FS是COS上的路径。如果置为空, 则表示全部数据</p>
	TaskPath *string `json:"TaskPath,omitnil,omitempty" name:"TaskPath"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务路径是否表示绝对路径（暂时仅支持沉降使用）</p>
	IsTaskPathAbsolute *bool `json:"IsTaskPathAbsolute,omitnil,omitempty" name:"IsTaskPathAbsolute"`

	// <p>数据流通方式 MSP_AFM 手动加载  RAW_AFM 按需加载</p>
	RepositoryType *string `json:"RepositoryType,omitnil,omitempty" name:"RepositoryType"`

	// <p>文件列表下载地址，以http开头</p>
	TextLocation *string `json:"TextLocation,omitnil,omitempty" name:"TextLocation"`

	// <p>是否开启自定义路径(暂时仅供预热使用)</p>
	//
	// Deprecated: EnableDataFlowSubPath is deprecated.
	EnableDataFlowSubPath *bool `json:"EnableDataFlowSubPath,omitnil,omitempty" name:"EnableDataFlowSubPath"`

	// <p>自定义路径(暂时仅供预热使用)</p>
	//
	// Deprecated: DataFlowSubPath is deprecated.
	DataFlowSubPath *string `json:"DataFlowSubPath,omitnil,omitempty" name:"DataFlowSubPath"`

	// <p>是否开启自定义目的路径（预热任务表示本地路径，沉降任务表示COS桶前缀）</p>
	EnableCustomDestPath *bool `json:"EnableCustomDestPath,omitnil,omitempty" name:"EnableCustomDestPath"`

	// <p>自定义目的路径（预热任务表示本地路径，沉降任务表示COS桶前缀）</p>
	CustomDestPath *string `json:"CustomDestPath,omitnil,omitempty" name:"CustomDestPath"`

	// <p>输出的COS桶，用于存放任务执行的相关结果（当前用于存放任务失败时的失败文件列表）</p>
	OutputBucket *string `json:"OutputBucket,omitnil,omitempty" name:"OutputBucket"`

	// <p>输出的COS桶的前缀，用于存放任务执行的相关结果（当前用于存放任务失败时的失败文件列表）</p>
	OutputPrefix *string `json:"OutputPrefix,omitnil,omitempty" name:"OutputPrefix"`

	// <p>是否支持自定义数据源路径(暂时仅支持清单过滤使用)</p>
	EnableCustomSrcPath *bool `json:"EnableCustomSrcPath,omitnil,omitempty" name:"EnableCustomSrcPath"`

	// <p>自定义数据源路径(暂时仅支持清单过滤使用)</p>
	CustomSrcPath *string `json:"CustomSrcPath,omitnil,omitempty" name:"CustomSrcPath"`
}

type CreateDataRepositoryTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据流通任务类型, FS_TO_COS(文件系统到COS Bucket),或者COS_TO_FS(COS Bucket到文件系统)</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>COS存储桶名</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>对于FS_TO_COS, TaskPath是Bucket映射目录的相对路径, 对于COS_TO_FS是COS上的路径。如果置为空, 则表示全部数据</p>
	TaskPath *string `json:"TaskPath,omitnil,omitempty" name:"TaskPath"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务路径是否表示绝对路径（暂时仅支持沉降使用）</p>
	IsTaskPathAbsolute *bool `json:"IsTaskPathAbsolute,omitnil,omitempty" name:"IsTaskPathAbsolute"`

	// <p>数据流通方式 MSP_AFM 手动加载  RAW_AFM 按需加载</p>
	RepositoryType *string `json:"RepositoryType,omitnil,omitempty" name:"RepositoryType"`

	// <p>文件列表下载地址，以http开头</p>
	TextLocation *string `json:"TextLocation,omitnil,omitempty" name:"TextLocation"`

	// <p>是否开启自定义路径(暂时仅供预热使用)</p>
	EnableDataFlowSubPath *bool `json:"EnableDataFlowSubPath,omitnil,omitempty" name:"EnableDataFlowSubPath"`

	// <p>自定义路径(暂时仅供预热使用)</p>
	DataFlowSubPath *string `json:"DataFlowSubPath,omitnil,omitempty" name:"DataFlowSubPath"`

	// <p>是否开启自定义目的路径（预热任务表示本地路径，沉降任务表示COS桶前缀）</p>
	EnableCustomDestPath *bool `json:"EnableCustomDestPath,omitnil,omitempty" name:"EnableCustomDestPath"`

	// <p>自定义目的路径（预热任务表示本地路径，沉降任务表示COS桶前缀）</p>
	CustomDestPath *string `json:"CustomDestPath,omitnil,omitempty" name:"CustomDestPath"`

	// <p>输出的COS桶，用于存放任务执行的相关结果（当前用于存放任务失败时的失败文件列表）</p>
	OutputBucket *string `json:"OutputBucket,omitnil,omitempty" name:"OutputBucket"`

	// <p>输出的COS桶的前缀，用于存放任务执行的相关结果（当前用于存放任务失败时的失败文件列表）</p>
	OutputPrefix *string `json:"OutputPrefix,omitnil,omitempty" name:"OutputPrefix"`

	// <p>是否支持自定义数据源路径(暂时仅支持清单过滤使用)</p>
	EnableCustomSrcPath *bool `json:"EnableCustomSrcPath,omitnil,omitempty" name:"EnableCustomSrcPath"`

	// <p>自定义数据源路径(暂时仅支持清单过滤使用)</p>
	CustomSrcPath *string `json:"CustomSrcPath,omitnil,omitempty" name:"CustomSrcPath"`
}

func (r *CreateDataRepositoryTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataRepositoryTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskType")
	delete(f, "Bucket")
	delete(f, "FileSystemId")
	delete(f, "TaskPath")
	delete(f, "TaskName")
	delete(f, "IsTaskPathAbsolute")
	delete(f, "RepositoryType")
	delete(f, "TextLocation")
	delete(f, "EnableDataFlowSubPath")
	delete(f, "DataFlowSubPath")
	delete(f, "EnableCustomDestPath")
	delete(f, "CustomDestPath")
	delete(f, "OutputBucket")
	delete(f, "OutputPrefix")
	delete(f, "EnableCustomSrcPath")
	delete(f, "CustomSrcPath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDataRepositoryTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDataRepositoryTaskResponseParams struct {
	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDataRepositoryTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateDataRepositoryTaskResponseParams `json:"Response"`
}

func (r *CreateDataRepositoryTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDataRepositoryTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileSystemRequestParams struct {
	// 文件系统名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 文件系统备注描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// vpc网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 子网所在的可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 文件系统类型, 可填goosefs和goosefsx
	//
	// Deprecated: Type is deprecated.
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 文件系统关联的tag
	Tag []*Tag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// GooseFSx构建时要传递的参数
	GooseFSxBuildElements *GooseFSxBuildElement `json:"GooseFSxBuildElements,omitnil,omitempty" name:"GooseFSxBuildElements"`

	// 客户端集群所属的安全组
	SecurityGroupId *string `json:"SecurityGroupId,omitnil,omitempty" name:"SecurityGroupId"`

	// 集群ssh通信端口，默认是22
	ClusterPort *uint64 `json:"ClusterPort,omitnil,omitempty" name:"ClusterPort"`
}

type CreateFileSystemRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 文件系统备注描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// vpc网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 子网所在的可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 文件系统类型, 可填goosefs和goosefsx
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 文件系统关联的tag
	Tag []*Tag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// GooseFSx构建时要传递的参数
	GooseFSxBuildElements *GooseFSxBuildElement `json:"GooseFSxBuildElements,omitnil,omitempty" name:"GooseFSxBuildElements"`

	// 客户端集群所属的安全组
	SecurityGroupId *string `json:"SecurityGroupId,omitnil,omitempty" name:"SecurityGroupId"`

	// 集群ssh通信端口，默认是22
	ClusterPort *uint64 `json:"ClusterPort,omitnil,omitempty" name:"ClusterPort"`
}

func (r *CreateFileSystemRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileSystemRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "Zone")
	delete(f, "Type")
	delete(f, "Tag")
	delete(f, "GooseFSxBuildElements")
	delete(f, "SecurityGroupId")
	delete(f, "ClusterPort")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileSystemRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileSystemResponseParams struct {
	// 创建成功返回的文件系统ID：
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileSystemResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileSystemResponseParams `json:"Response"`
}

func (r *CreateFileSystemResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileSystemResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFilesetRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset名称
	FsetName *string `json:"FsetName,omitnil,omitempty" name:"FsetName"`

	// Fileset目录
	FsetDir *string `json:"FsetDir,omitnil,omitempty" name:"FsetDir"`

	// Fileset容量配额（需带单位G）
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// Fileset文件数配额
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// Fileset文件删除操作审计
	AuditState *string `json:"AuditState,omitnil,omitempty" name:"AuditState"`
}

type CreateFilesetRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset名称
	FsetName *string `json:"FsetName,omitnil,omitempty" name:"FsetName"`

	// Fileset目录
	FsetDir *string `json:"FsetDir,omitnil,omitempty" name:"FsetDir"`

	// Fileset容量配额（需带单位G）
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// Fileset文件数配额
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// Fileset文件删除操作审计
	AuditState *string `json:"AuditState,omitnil,omitempty" name:"AuditState"`
}

func (r *CreateFilesetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFilesetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "FsetName")
	delete(f, "FsetDir")
	delete(f, "QuotaSizeLimit")
	delete(f, "QuotaFilesLimit")
	delete(f, "AuditState")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFilesetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFilesetResponseParams struct {
	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFilesetResponse struct {
	*tchttp.BaseResponse
	Response *CreateFilesetResponseParams `json:"Response"`
}

func (r *CreateFilesetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFilesetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLoadTaskRequestParams struct {
	// <p>集群 ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>创建预热任务参数</p>
	LoadTaskCreationAttrs *LoadTaskCreationAttrs `json:"LoadTaskCreationAttrs,omitnil,omitempty" name:"LoadTaskCreationAttrs"`
}

type CreateLoadTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群 ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>创建预热任务参数</p>
	LoadTaskCreationAttrs *LoadTaskCreationAttrs `json:"LoadTaskCreationAttrs,omitnil,omitempty" name:"LoadTaskCreationAttrs"`
}

func (r *CreateLoadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLoadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "LoadTaskCreationAttrs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateLoadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLoadTaskResponseParams struct {
	// <p>预热任务 ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateLoadTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateLoadTaskResponseParams `json:"Response"`
}

func (r *CreateLoadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLoadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePolicyRuleRequestParams struct {
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>扫描目录</p>
	ScanDir *string `json:"ScanDir,omitnil,omitempty" name:"ScanDir"`

	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>执行计划</p>
	Execution *ExecutionPlan `json:"Execution,omitnil,omitempty" name:"Execution"`

	// <p>过滤规则</p>
	PolicyRuleSet []*PolicyRuleOperator `json:"PolicyRuleSet,omitnil,omitempty" name:"PolicyRuleSet"`

	// <p>是否输出清单</p>
	EnableManifest *bool `json:"EnableManifest,omitnil,omitempty" name:"EnableManifest"`

	// <p>清单配置</p>
	Manifest *ManifestAttr `json:"Manifest,omitnil,omitempty" name:"Manifest"`
}

type CreatePolicyRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>扫描目录</p>
	ScanDir *string `json:"ScanDir,omitnil,omitempty" name:"ScanDir"`

	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>执行计划</p>
	Execution *ExecutionPlan `json:"Execution,omitnil,omitempty" name:"Execution"`

	// <p>过滤规则</p>
	PolicyRuleSet []*PolicyRuleOperator `json:"PolicyRuleSet,omitnil,omitempty" name:"PolicyRuleSet"`

	// <p>是否输出清单</p>
	EnableManifest *bool `json:"EnableManifest,omitnil,omitempty" name:"EnableManifest"`

	// <p>清单配置</p>
	Manifest *ManifestAttr `json:"Manifest,omitnil,omitempty" name:"Manifest"`
}

func (r *CreatePolicyRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePolicyRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "ScanDir")
	delete(f, "Name")
	delete(f, "Execution")
	delete(f, "PolicyRuleSet")
	delete(f, "EnableManifest")
	delete(f, "Manifest")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePolicyRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePolicyRuleResponseParams struct {
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePolicyRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreatePolicyRuleResponseParams `json:"Response"`
}

func (r *CreatePolicyRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePolicyRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserQuotaRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额类型，UID或GID
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// 配额对象名称，对应UID或者GID的值
	QuotaObjectName *string `json:"QuotaObjectName,omitnil,omitempty" name:"QuotaObjectName"`

	// 容量配额（需带单位G）
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`
}

type CreateUserQuotaRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额类型，UID或GID
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// 配额对象名称，对应UID或者GID的值
	QuotaObjectName *string `json:"QuotaObjectName,omitnil,omitempty" name:"QuotaObjectName"`

	// 容量配额（需带单位G）
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`
}

func (r *CreateUserQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "QuotaType")
	delete(f, "QuotaObjectName")
	delete(f, "QuotaSizeLimit")
	delete(f, "QuotaFilesLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserQuotaResponseParams struct {
	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserQuotaResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserQuotaResponseParams `json:"Response"`
}

func (r *CreateUserQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomerClusterAttr struct {
	// 集群id
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// vpc网络id
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网id
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 客户端数量
	ClientNum *uint64 `json:"ClientNum,omitnil,omitempty" name:"ClientNum"`

	// 集群名称
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// 集群类型：0: 默认集群（文件系统创建时构建，不可销毁）；1: 扩展集群（客户端数量为0时可销毁）
	ClusterType *uint64 `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// 管理节点信息
	ManagerNodes []*ClientClusterManagerNodeInfo `json:"ManagerNodes,omitnil,omitempty" name:"ManagerNodes"`

	// 集群状态：0:creating 创建中；1: created 创建完成; 2: deleting 删除中； 3: deleted 删除完成； 4:  failed 创建失败 
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 客户端集群挂载存储集合
	ClusterMountSet []*ClusterMountAttr `json:"ClusterMountSet,omitnil,omitempty" name:"ClusterMountSet"`


	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`


	MountStorageNum *uint64 `json:"MountStorageNum,omitnil,omitempty" name:"MountStorageNum"`


	StorageFileSystemId *string `json:"StorageFileSystemId,omitnil,omitempty" name:"StorageFileSystemId"`
}

type DataRepositoryTaskAttribute struct {
	// <p>数据流通任务类型, FS_TO_COS(文件系统到COS Bucket),或者Bucket到文件系统(COS_TO_FS)</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>bucket名</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>bucket路径</p>
	TaskPath *string `json:"TaskPath,omitnil,omitempty" name:"TaskPath"`

	// <p>总的容量(单位Byte)</p>
	TotalCapacity *uint64 `json:"TotalCapacity,omitnil,omitempty" name:"TotalCapacity"`

	// <p>已完成的数据量(单位Byte)</p>
	FinishedCapacity *uint64 `json:"FinishedCapacity,omitnil,omitempty" name:"FinishedCapacity"`

	// <p>任务创建时间</p>
	TaskCreateTime *string `json:"TaskCreateTime,omitnil,omitempty" name:"TaskCreateTime"`

	// <p>任务开始执行时间</p>
	TaskStartTime *string `json:"TaskStartTime,omitnil,omitempty" name:"TaskStartTime"`

	// <p>任务结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskEndTime *string `json:"TaskEndTime,omitnil,omitempty" name:"TaskEndTime"`

	// <p>INIT(任务初始化中) RUNNING(任务执行中) SUCCESS(任务已完成) FAIL(任务失败)</p>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务名</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>任务失败原因</p>
	TaskFailMsg *string `json:"TaskFailMsg,omitnil,omitempty" name:"TaskFailMsg"`

	// <p>总共的文件个数</p>
	TotalFileNumber *uint64 `json:"TotalFileNumber,omitnil,omitempty" name:"TotalFileNumber"`

	// <p>已完成的文件个数</p>
	FinishedFileNumber *uint64 `json:"FinishedFileNumber,omitnil,omitempty" name:"FinishedFileNumber"`

	// <p>列表地址</p>
	TextLocation *string `json:"TextLocation,omitnil,omitempty" name:"TextLocation"`

	// <p>执行器类型</p>
	RepositoryType *string `json:"RepositoryType,omitnil,omitempty" name:"RepositoryType"`

	// <p>是否自定义路径</p>
	//
	// Deprecated: EnableDataFlowSubPath is deprecated.
	EnableDataFlowSubPath *bool `json:"EnableDataFlowSubPath,omitnil,omitempty" name:"EnableDataFlowSubPath"`

	// <p>自定义路径</p>
	//
	// Deprecated: DataFlowSubPath is deprecated.
	DataFlowSubPath *string `json:"DataFlowSubPath,omitnil,omitempty" name:"DataFlowSubPath"`

	// <p>是否支持自定义目的路径（沉降表示桶前缀，预热表示本地路径）</p>
	EnableCustomDestPath *bool `json:"EnableCustomDestPath,omitnil,omitempty" name:"EnableCustomDestPath"`

	// <p>自定义目的路径（沉降表示桶前缀，预热表示本地路径）</p>
	CustomDestPath *string `json:"CustomDestPath,omitnil,omitempty" name:"CustomDestPath"`

	// <p>任务路径是否表示绝对路径（暂时仅支持沉降使用）</p>
	IsTaskPathAbsolute *bool `json:"IsTaskPathAbsolute,omitnil,omitempty" name:"IsTaskPathAbsolute"`

	// <p>任务内容输出桶</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputBucket *string `json:"OutputBucket,omitnil,omitempty" name:"OutputBucket"`

	// <p>任务内容输出桶前缀</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutputPrefix *string `json:"OutputPrefix,omitnil,omitempty" name:"OutputPrefix"`

	// <p>是否支持自定义数据源路径(暂时仅支持清单过滤使用)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableCustomSrcPath *bool `json:"EnableCustomSrcPath,omitnil,omitempty" name:"EnableCustomSrcPath"`

	// <p>自定义数据源路径(暂时仅支持清单过滤使用)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomSrcPath *string `json:"CustomSrcPath,omitnil,omitempty" name:"CustomSrcPath"`

	// <p>每秒完成文件数（非实时速率）</p><p>单位：Count</p>
	FilePerSec *uint64 `json:"FilePerSec,omitnil,omitempty" name:"FilePerSec"`

	// <p>每秒完成字节数（非实时速率）</p><p>单位：B/s</p>
	BytesPerSec *uint64 `json:"BytesPerSec,omitnil,omitempty" name:"BytesPerSec"`
}

// Predefined struct for user
type DeleteCrossVpcSubnetSupportForClientNodeRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 子网信息
	SubnetInfo *SubnetInfo `json:"SubnetInfo,omitnil,omitempty" name:"SubnetInfo"`
}

type DeleteCrossVpcSubnetSupportForClientNodeRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 子网信息
	SubnetInfo *SubnetInfo `json:"SubnetInfo,omitnil,omitempty" name:"SubnetInfo"`
}

func (r *DeleteCrossVpcSubnetSupportForClientNodeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCrossVpcSubnetSupportForClientNodeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "SubnetInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCrossVpcSubnetSupportForClientNodeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCrossVpcSubnetSupportForClientNodeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCrossVpcSubnetSupportForClientNodeResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCrossVpcSubnetSupportForClientNodeResponseParams `json:"Response"`
}

func (r *DeleteCrossVpcSubnetSupportForClientNodeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCrossVpcSubnetSupportForClientNodeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomerClusterRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 客户端集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type DeleteCustomerClusterRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 客户端集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *DeleteCustomerClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomerClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCustomerClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomerClusterResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCustomerClusterResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCustomerClusterResponseParams `json:"Response"`
}

func (r *DeleteCustomerClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomerClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileSystemRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DeleteFileSystemRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DeleteFileSystemRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileSystemRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFileSystemRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileSystemResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFileSystemResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFileSystemResponseParams `json:"Response"`
}

func (r *DeleteFileSystemResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileSystemResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFilesetRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`
}

type DeleteFilesetRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`
}

func (r *DeleteFilesetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFilesetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "FsetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFilesetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFilesetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFilesetResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFilesetResponseParams `json:"Response"`
}

func (r *DeleteFilesetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFilesetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePolicyRuleRequestParams struct {
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DeletePolicyRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DeletePolicyRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePolicyRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePolicyRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePolicyRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePolicyRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeletePolicyRuleResponseParams `json:"Response"`
}

func (r *DeletePolicyRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePolicyRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserQuotaRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`
}

type DeleteUserQuotaRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`
}

func (r *DeleteUserQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "QuotaId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserQuotaResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserQuotaResponseParams `json:"Response"`
}

func (r *DeleteUserQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClientNodesRequestParams struct {
	// 文件系统Id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DescribeClientNodesRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统Id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DescribeClientNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClientNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClientNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClientNodesResponseParams struct {
	// 客户端节点数组
	ClientNodes []*ClientNodeAttribute `json:"ClientNodes,omitnil,omitempty" name:"ClientNodes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClientNodesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClientNodesResponseParams `json:"Response"`
}

func (r *DescribeClientNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClientNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterClientTokenRequestParams struct {
	// 集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type DescribeClusterClientTokenRequest struct {
	*tchttp.BaseRequest
	
	// 集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *DescribeClusterClientTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterClientTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterClientTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterClientTokenResponseParams struct {
	// 客户端凭证
	ClientTokens []*ClientToken `json:"ClientTokens,omitnil,omitempty" name:"ClientTokens"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterClientTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterClientTokenResponseParams `json:"Response"`
}

func (r *DescribeClusterClientTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterClientTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterRoleTokenRequestParams struct {
	// 集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 角色名
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`
}

type DescribeClusterRoleTokenRequest struct {
	*tchttp.BaseRequest
	
	// 集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 角色名
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`
}

func (r *DescribeClusterRoleTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterRoleTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "RoleName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterRoleTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterRoleTokenResponseParams struct {
	// 角色凭证
	RoleTokens []*RoleToken `json:"RoleTokens,omitnil,omitempty" name:"RoleTokens"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterRoleTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterRoleTokenResponseParams `json:"Response"`
}

func (r *DescribeClusterRoleTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterRoleTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomerClusterRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DescribeCustomerClusterRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DescribeCustomerClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomerClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCustomerClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCustomerClusterResponseParams struct {
	// 客户端集群列表
	ClusterSet []*CustomerClusterAttr `json:"ClusterSet,omitnil,omitempty" name:"ClusterSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCustomerClusterResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCustomerClusterResponseParams `json:"Response"`
}

func (r *DescribeCustomerClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCustomerClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataRepositoryTaskStatusRequestParams struct {
	// task id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// file system id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DescribeDataRepositoryTaskStatusRequest struct {
	*tchttp.BaseRequest
	
	// task id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// file system id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DescribeDataRepositoryTaskStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataRepositoryTaskStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDataRepositoryTaskStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataRepositoryTaskStatusResponseParams struct {
	// 任务id
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务状态 0(初始化中), 1(运行中), 2(已完成), 3(任务失败)
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 已完成的文件数量
	FinishedFileNumber *uint64 `json:"FinishedFileNumber,omitnil,omitempty" name:"FinishedFileNumber"`

	// 已完成的数据量
	FinishedCapacity *uint64 `json:"FinishedCapacity,omitnil,omitempty" name:"FinishedCapacity"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDataRepositoryTaskStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDataRepositoryTaskStatusResponseParams `json:"Response"`
}

func (r *DescribeDataRepositoryTaskStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataRepositoryTaskStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataRepositoryTasksRequestParams struct {
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDataRepositoryTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDataRepositoryTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataRepositoryTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDataRepositoryTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDataRepositoryTasksResponseParams struct {
	// <p>数据流动任务列表</p>
	DataRepositoryTaskList []*DataRepositoryTaskAttribute `json:"DataRepositoryTaskList,omitnil,omitempty" name:"DataRepositoryTaskList"`

	// <p>任务总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDataRepositoryTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDataRepositoryTasksResponseParams `json:"Response"`
}

func (r *DescribeDataRepositoryTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDataRepositoryTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileSystemBucketsRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DescribeFileSystemBucketsRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DescribeFileSystemBucketsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileSystemBucketsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileSystemBucketsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileSystemBucketsResponseParams struct {
	// bucket列表
	BucketList []*MappedBucket `json:"BucketList,omitnil,omitempty" name:"BucketList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileSystemBucketsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileSystemBucketsResponseParams `json:"Response"`
}

func (r *DescribeFileSystemBucketsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileSystemBucketsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileSystemsRequestParams struct {
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页的数量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeFileSystemsRequest struct {
	*tchttp.BaseRequest
	
	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页的数量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeFileSystemsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileSystemsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileSystemsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileSystemsResponseParams struct {
	// 文件系统列表
	FSAttributeList []*FSAttribute `json:"FSAttributeList,omitnil,omitempty" name:"FSAttributeList"`

	// 总共的文件系统数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileSystemsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileSystemsResponseParams `json:"Response"`
}

func (r *DescribeFileSystemsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileSystemsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFilesetGeneralConfigRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DescribeFilesetGeneralConfigRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DescribeFilesetGeneralConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFilesetGeneralConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFilesetGeneralConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFilesetGeneralConfigResponseParams struct {
	// 配额对root用户生效
	EnforceQuotaOnRoot *string `json:"EnforceQuotaOnRoot,omitnil,omitempty" name:"EnforceQuotaOnRoot"`

	// 配置状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFilesetGeneralConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFilesetGeneralConfigResponseParams `json:"Response"`
}

func (r *DescribeFilesetGeneralConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFilesetGeneralConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFilesetsRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// FsetId列表
	FilesetIds []*string `json:"FilesetIds,omitnil,omitempty" name:"FilesetIds"`

	// FsetDir列表
	FilesetDirs []*string `json:"FilesetDirs,omitnil,omitempty" name:"FilesetDirs"`
}

type DescribeFilesetsRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// FsetId列表
	FilesetIds []*string `json:"FilesetIds,omitnil,omitempty" name:"FilesetIds"`

	// FsetDir列表
	FilesetDirs []*string `json:"FilesetDirs,omitnil,omitempty" name:"FilesetDirs"`
}

func (r *DescribeFilesetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFilesetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "FilesetIds")
	delete(f, "FilesetDirs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFilesetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFilesetsResponseParams struct {
	// Fileset列表
	FilesetList []*FilesetInfo `json:"FilesetList,omitnil,omitempty" name:"FilesetList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFilesetsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFilesetsResponseParams `json:"Response"`
}

func (r *DescribeFilesetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFilesetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLoadTaskRequestParams struct {
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeLoadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeLoadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLoadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLoadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLoadTaskResponseParams struct {
	// 预热任务参数
	LoadTaskAttrs *LoadTaskAttrs `json:"LoadTaskAttrs,omitnil,omitempty" name:"LoadTaskAttrs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLoadTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLoadTaskResponseParams `json:"Response"`
}

func (r *DescribeLoadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLoadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyRuleExecuteRecordRequestParams struct {
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

type DescribePolicyRuleExecuteRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`
}

func (r *DescribePolicyRuleExecuteRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyRuleExecuteRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "RuleId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePolicyRuleExecuteRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyRuleExecuteRecordResponseParams struct {
	// <p>执行记录详情</p>
	RuleExecuteList []*RuleExecuteAttribute `json:"RuleExecuteList,omitnil,omitempty" name:"RuleExecuteList"`

	// <p>任务总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePolicyRuleExecuteRecordResponse struct {
	*tchttp.BaseResponse
	Response *DescribePolicyRuleExecuteRecordResponseParams `json:"Response"`
}

func (r *DescribePolicyRuleExecuteRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyRuleExecuteRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyRuleRequestParams struct {
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribePolicyRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>最大返回数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribePolicyRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePolicyRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePolicyRuleResponseParams struct {
	// <p>规则任务详情</p>
	PolicyRuleTaskList []*PolicyRuleTaskAttribute `json:"PolicyRuleTaskList,omitnil,omitempty" name:"PolicyRuleTaskList"`

	// <p>任务总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePolicyRuleResponse struct {
	*tchttp.BaseResponse
	Response *DescribePolicyRuleResponseParams `json:"Response"`
}

func (r *DescribePolicyRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePolicyRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserQuotaRequestParams struct {
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>QuotaId列表</p>
	QuotaIds []*string `json:"QuotaIds,omitnil,omitempty" name:"QuotaIds"`

	// <p>配额类型</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额对象名称列表</p>
	QuotaObjectNames []*string `json:"QuotaObjectNames,omitnil,omitempty" name:"QuotaObjectNames"`
}

type DescribeUserQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统id</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>QuotaId列表</p>
	QuotaIds []*string `json:"QuotaIds,omitnil,omitempty" name:"QuotaIds"`

	// <p>配额类型</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额对象名称列表</p>
	QuotaObjectNames []*string `json:"QuotaObjectNames,omitnil,omitempty" name:"QuotaObjectNames"`
}

func (r *DescribeUserQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "QuotaIds")
	delete(f, "QuotaType")
	delete(f, "QuotaObjectNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserQuotaResponseParams struct {
	// <p>配额信息列表</p>
	QuotaList []*UserQuotaInfo `json:"QuotaList,omitnil,omitempty" name:"QuotaList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserQuotaResponseParams `json:"Response"`
}

func (r *DescribeUserQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetachFileSystemBucketRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 要解绑的Bucket名
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`
}

type DetachFileSystemBucketRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 要解绑的Bucket名
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`
}

func (r *DetachFileSystemBucketRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetachFileSystemBucketRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "BucketName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DetachFileSystemBucketRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DetachFileSystemBucketResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DetachFileSystemBucketResponse struct {
	*tchttp.BaseResponse
	Response *DetachFileSystemBucketResponseParams `json:"Response"`
}

func (r *DetachFileSystemBucketResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DetachFileSystemBucketResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisablePolicyRuleRequestParams struct {
	// <p>规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type DisablePolicyRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *DisablePolicyRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisablePolicyRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisablePolicyRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisablePolicyRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisablePolicyRuleResponse struct {
	*tchttp.BaseResponse
	Response *DisablePolicyRuleResponseParams `json:"Response"`
}

func (r *DisablePolicyRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisablePolicyRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DistributedLoadAttrs struct {
	// 预热类型，枚举值 LoadByPath｜LoadByList
	LoadType *string `json:"LoadType,omitnil,omitempty" name:"LoadType"`

	// 是否跳过相同文件，默认为 true
	SkipIfExists *bool `json:"SkipIfExists,omitnil,omitempty" name:"SkipIfExists"`

	// 预热路径，入参单条挂载路径。入参数LoadType为LoadByPath，该参数不应为空
	LoadByPath *string `json:"LoadByPath,omitnil,omitempty" name:"LoadByPath"`

	// 通过文件列表批量预热，入参为 cos://bucket-appid/ 开头的 COS 路径，且仅支持 txt 格式文件，长度不能超过255个字符。入参数LoadType为LoadByList，该参数不应为空
	LoadByList *string `json:"LoadByList,omitnil,omitempty" name:"LoadByList"`

	// 副本数配置，枚举值，可选值 SingleReplica（单副本，默认）｜MaxReplica（最大副本）
	Replica *string `json:"Replica,omitnil,omitempty" name:"Replica"`

	// 同步执行元数据预热，并基于预热后的元数据执行 DistributedLoad。默认为 false
	MetadataSync *bool `json:"MetadataSync,omitnil,omitempty" name:"MetadataSync"`
}

// Predefined struct for user
type EnablePolicyRuleRequestParams struct {
	// <p>规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type EnablePolicyRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则ID</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *EnablePolicyRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnablePolicyRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnablePolicyRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnablePolicyRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnablePolicyRuleResponse struct {
	*tchttp.BaseResponse
	Response *EnablePolicyRuleResponseParams `json:"Response"`
}

func (r *EnablePolicyRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnablePolicyRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExecutePeriodAttribute struct {
	// <p>选择的周期类型</p><p>枚举值：</p><ul><li>DAY： 每天执行 </li><li>WEEK： 每周执行</li><li>MONTH： 每月执行</li></ul>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>选择每周执行时必填，需要选择周几,0-6 分别是周日到周六</p><p>取值范围：[0, 6]</p><p>默认值：0</p>
	StartWeekday *uint64 `json:"StartWeekday,omitnil,omitempty" name:"StartWeekday"`

	// <p>选择每月执行时必填，1-28日选择一天</p><p>取值范围：[1, 28]</p><p>默认值：1</p>
	StartDate *uint64 `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>周期中的时间点，取值0~59</p><p>取值范围：[0, 59]</p>
	StartMinute *uint64 `json:"StartMinute,omitnil,omitempty" name:"StartMinute"`

	// <p>24小时周期开始的小时数，取值0~23</p><p>取值范围：[0, 23]</p><p>默认值：1</p>
	StartHour *uint64 `json:"StartHour,omitnil,omitempty" name:"StartHour"`
}

type ExecutionPlan struct {
	// <p>执行类型</p><p>枚举值：</p><ul><li>scheduled： 指定时间执行</li><li>periodic： 周期执行</li></ul>
	ExecuteMode *string `json:"ExecuteMode,omitnil,omitempty" name:"ExecuteMode"`

	// <p>任务执行时间</p><p>参数格式：2026-07-23 08:30</p><p>入参限制：只有立即执行或者指定时间执行时设置，周期执行不需要设置</p><p>默认值：当前时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecuteAt *string `json:"ExecuteAt,omitnil,omitempty" name:"ExecuteAt"`

	// <p>周期执行的时间设置</p><p>入参限制：选择周期执行时必填</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecutePeriod *ExecutePeriodAttribute `json:"ExecutePeriod,omitnil,omitempty" name:"ExecutePeriod"`

	// <p>任务等待时间</p><p>取值范围：[1, 500]</p><p>单位：H</p><p>默认值：12</p><p>任务执行的等待时间，超过时间任务未启动，自动取消</p>
	WaitTime *int64 `json:"WaitTime,omitnil,omitempty" name:"WaitTime"`
}

// Predefined struct for user
type ExpandCapacityRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 新增扩容的系统容量(单位 GiB)
	ExpandedCapacity *uint64 `json:"ExpandedCapacity,omitnil,omitempty" name:"ExpandedCapacity"`

	// 容量修改类型：add/sub
	ModifyType *string `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`

	// 是否是快速扩容,只针对部分model有效
	RapidExpansion *bool `json:"RapidExpansion,omitnil,omitempty" name:"RapidExpansion"`
}

type ExpandCapacityRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 新增扩容的系统容量(单位 GiB)
	ExpandedCapacity *uint64 `json:"ExpandedCapacity,omitnil,omitempty" name:"ExpandedCapacity"`

	// 容量修改类型：add/sub
	ModifyType *string `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`

	// 是否是快速扩容,只针对部分model有效
	RapidExpansion *bool `json:"RapidExpansion,omitnil,omitempty" name:"RapidExpansion"`
}

func (r *ExpandCapacityRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExpandCapacityRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "ExpandedCapacity")
	delete(f, "ModifyType")
	delete(f, "RapidExpansion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExpandCapacityRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExpandCapacityResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExpandCapacityResponse struct {
	*tchttp.BaseResponse
	Response *ExpandCapacityResponseParams `json:"Response"`
}

func (r *ExpandCapacityResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExpandCapacityResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FSAttribute struct {
	// 文件系统类型, 可填goosefs和goosefsx
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// GooseFSx文件系统属性
	GooseFSxAttribute *GooseFSxAttribute `json:"GooseFSxAttribute,omitnil,omitempty" name:"GooseFSxAttribute"`

	// 文件系统状态 ACTIVE(运行中), CREATING(创建中), DESTROYING(销毁中), FAIL(创建失败),EXPANDING(扩容中),PROBING(容灾中)
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 文件系统名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 文件系统备注描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// vpc ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 子网所在的可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// Tag数组
	Tag []*Tag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// 更新属性时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 文件系统付费信息
	ChargeAttribute *ChargeAttribute `json:"ChargeAttribute,omitnil,omitempty" name:"ChargeAttribute"`
}

type FilesetInfo struct {
	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`

	// Fileset名称
	FsetName *string `json:"FsetName,omitnil,omitempty" name:"FsetName"`

	// Fileset目录
	FsetDir *string `json:"FsetDir,omitnil,omitempty" name:"FsetDir"`

	// Fileset容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 已使用容量配额
	QuotaSizeUsed *string `json:"QuotaSizeUsed,omitnil,omitempty" name:"QuotaSizeUsed"`

	// 容量配额使用占比
	QuotaSizeUsedPercent *string `json:"QuotaSizeUsedPercent,omitnil,omitempty" name:"QuotaSizeUsedPercent"`

	// Fileset文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// 已使用文件数配额
	QuotaFilesUsed *string `json:"QuotaFilesUsed,omitnil,omitempty" name:"QuotaFilesUsed"`

	// 文件数配额使用占比
	QuotaFilesUsedPercent *string `json:"QuotaFilesUsedPercent,omitnil,omitempty" name:"QuotaFilesUsedPercent"`

	// Fileset审计
	AuditState *string `json:"AuditState,omitnil,omitempty" name:"AuditState"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// Fileset状态：creating 配置中 active 已生效 modify 修改中
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type GooseFSxAttribute struct {
	// GooseFSx的型号
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 容量单位是GB, 例如4608(4.5TB)
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 要关联映射的bucket列表
	MappedBucketList []*MappedBucket `json:"MappedBucketList,omitnil,omitempty" name:"MappedBucketList"`

	// 客户侧管理节点信息
	ClientManagerNodeList []*ClientClusterManagerNodeInfo `json:"ClientManagerNodeList,omitnil,omitempty" name:"ClientManagerNodeList"`
}

type GooseFSxBuildElement struct {
	// GooseFSx的型号
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// 容量单位是GB, 例如4608(4.5TB)
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 要关联映射的bucket列表
	//
	// Deprecated: MappedBucketList is deprecated.
	MappedBucketList []*MappedBucket `json:"MappedBucketList,omitnil,omitempty" name:"MappedBucketList"`
}

type LinuxNodeAttribute struct {
	// cvmId
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 节点所属vpcid
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 节点所属子网id
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// linux客户端节点地址
	LinuxClientNodeIp *string `json:"LinuxClientNodeIp,omitnil,omitempty" name:"LinuxClientNodeIp"`

	// 自定义挂载点
	MountPoint *string `json:"MountPoint,omitnil,omitempty" name:"MountPoint"`
}

// Predefined struct for user
type ListClustersRequestParams struct {
	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页的数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type ListClustersRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页的数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *ListClustersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListClustersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListClustersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListClustersResponseParams struct {
	// <p>总共的文件系统数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>集群基本字段列表</p>
	ClusterInfoList []*ClusterInfo `json:"ClusterInfoList,omitnil,omitempty" name:"ClusterInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListClustersResponse struct {
	*tchttp.BaseResponse
	Response *ListClustersResponseParams `json:"Response"`
}

func (r *ListClustersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListClustersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListLoadTasksRequestParams struct {
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 偏移量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务创建起始时间戳，默认为3天前：当前时间戳-86400*3
	StartTimestamp *uint64 `json:"StartTimestamp,omitnil,omitempty" name:"StartTimestamp"`

	// 任务变更时间戳
	EndTimestamp *uint64 `json:"EndTimestamp,omitnil,omitempty" name:"EndTimestamp"`

	// 筛选任务状态，枚举Waiting,Running,Canceled,Completed。默认返回所有任务
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 筛选优先级任务，默认返回所有任务
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ListLoadTasksRequest struct {
	*tchttp.BaseRequest
	
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 偏移量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 任务创建起始时间戳，默认为3天前：当前时间戳-86400*3
	StartTimestamp *uint64 `json:"StartTimestamp,omitnil,omitempty" name:"StartTimestamp"`

	// 任务变更时间戳
	EndTimestamp *uint64 `json:"EndTimestamp,omitnil,omitempty" name:"EndTimestamp"`

	// 筛选任务状态，枚举Waiting,Running,Canceled,Completed。默认返回所有任务
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 筛选优先级任务，默认返回所有任务
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *ListLoadTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListLoadTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "StartTimestamp")
	delete(f, "EndTimestamp")
	delete(f, "State")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListLoadTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListLoadTasksResponseParams struct {
	// 预热任务参数
	LoadTaskList []*LoadTaskAttrs `json:"LoadTaskList,omitnil,omitempty" name:"LoadTaskList"`

	// 任务数总量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListLoadTasksResponse struct {
	*tchttp.BaseResponse
	Response *ListLoadTasksResponseParams `json:"Response"`
}

func (r *ListLoadTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListLoadTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type LoadDataAttrs struct {
	// <p>预热类型，枚举值 LoadByPath｜LoadByList</p>
	LoadType *string `json:"LoadType,omitnil,omitempty" name:"LoadType"`

	// <p>是否跳过相同文件，默认为 true</p>
	SkipIfExists *bool `json:"SkipIfExists,omitnil,omitempty" name:"SkipIfExists"`

	// <p>预热路径，入参单条挂载路径。入参数LoadType为LoadByPath，该参数不应为空</p>
	LoadByPath *string `json:"LoadByPath,omitnil,omitempty" name:"LoadByPath"`

	// <p>通过文件列表批量预热，入参为 cos://bucket-appid/ 开头的 COS 路径，且仅支持 txt 格式文件，长度不能超过255个字符。入参数LoadType为LoadByList，该参数不应为空</p>
	LoadByList *string `json:"LoadByList,omitnil,omitempty" name:"LoadByList"`

	// <p>副本数配置，枚举值，可选值 SingleReplica（单副本，默认）｜MaxReplica（最大副本）</p>
	Replica *string `json:"Replica,omitnil,omitempty" name:"Replica"`
}

type LoadTaskAttrs struct {
	// <p>预热任务 ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>预热任务类型，枚举值，MetadataLoad｜DistributedLoad</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务描述，支持中文</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>任务优先级，数值越高代表优先级越高，边界值 1-9999，默认值为 1</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>元数据预热任务参数，用于仅预热元数据时入参。入参数TaskType为MetadataLoad时，该参数不应为空。</p>
	MetadataLoadAttrs *MetadataLoadAttrs `json:"MetadataLoadAttrs,omitnil,omitempty" name:"MetadataLoadAttrs"`

	// <p>数据预热任务参数。入参数TaskType为DistributedLoad时，该参数不应为空。</p>
	DistributedLoadAttrs *DistributedLoadAttrs `json:"DistributedLoadAttrs,omitnil,omitempty" name:"DistributedLoadAttrs"`

	// <p>仅预热数据参数。入参数TaskType为LoadData时，该参数不应为空。</p>
	LoadDataAttrs *LoadDataAttrs `json:"LoadDataAttrs,omitnil,omitempty" name:"LoadDataAttrs"`

	// <p>将任务执行报告写入 COS 的路径，如果不需要报告则入参空</p>
	ReportPath *string `json:"ReportPath,omitnil,omitempty" name:"ReportPath"`

	// <p>枚举，Completed，Running，Waiting，Cancelled</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>任务执行信息，打印预热文件成功个数，失败个数，预热耗时信息</p>
	TaskMessage *string `json:"TaskMessage,omitnil,omitempty" name:"TaskMessage"`

	// <p>预热任务创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>预热任务变更时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>任务提交账号，子账号或服务角色 ID</p>
	Requester *string `json:"Requester,omitnil,omitempty" name:"Requester"`
}

type LoadTaskCreationAttrs struct {
	// <p>预热任务类型，枚举值，MetadataLoad｜DistributedLoad。</p>
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>任务优先级，数值越高代表优先级越高，边界值 1-9999，默认值为 1</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>任务描述，支持中文</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>元数据预热任务参数，用于仅预热元数据时入参。入参数TaskType为MetadataLoad时，该参数不应为空。</p>
	MetadataLoadAttrs *MetadataLoadAttrs `json:"MetadataLoadAttrs,omitnil,omitempty" name:"MetadataLoadAttrs"`

	// <p>数据预热任务参数。入参数TaskType为DistributedLoad时，该参数不应为空。</p>
	DistributedLoadAttrs *DistributedLoadAttrs `json:"DistributedLoadAttrs,omitnil,omitempty" name:"DistributedLoadAttrs"`

	// <p>将任务执行报告写入 COS 的路径，如果不需要报告则入参空</p>
	ReportPath *string `json:"ReportPath,omitnil,omitempty" name:"ReportPath"`

	// <p>仅预热数据任务参数。入参数TaskType为LoadData时，该参数不应为空。</p>
	LoadDataAttrs *LoadDataAttrs `json:"LoadDataAttrs,omitnil,omitempty" name:"LoadDataAttrs"`
}

type ManifestAttr struct {
	// <p>桶名字</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>目录前缀</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>文件属性</p>
	Attributes []*string `json:"Attributes,omitnil,omitempty" name:"Attributes"`

	// <p>桶所在地域</p><p>桶所在的地域，可以不填，认为是实例所在地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type MappedBucket struct {
	// 对象存储Bucket名
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`

	// 映射到的文件系统路径, 默认为/
	FileSystemPath *string `json:"FileSystemPath,omitnil,omitempty" name:"FileSystemPath"`

	// 数据流动的自动策略, 包含加载与沉降。策略可以是多种的组合
	// 按需加载(OnDemandImport)
	// 自动加载元数据(AutoImportMeta)
	// 自动加载数据(AutoImportData)
	// 周期加载(PeriodImport)
	// 
	// 周期沉降(PeriodExport)
	// 立即沉降(ImmediateExport)
	DataRepositoryTaskAutoStrategy []*string `json:"DataRepositoryTaskAutoStrategy,omitnil,omitempty" name:"DataRepositoryTaskAutoStrategy"`

	// 绑定bucket的数据流动策略ID
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 规则备注与描述
	RuleDescription *string `json:"RuleDescription,omitnil,omitempty" name:"RuleDescription"`

	// 桶关联状态 0：关联中 1：关联完成
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否使用全球加速域名
	AccelerateFlag *bool `json:"AccelerateFlag,omitnil,omitempty" name:"AccelerateFlag"`

	// 桶所在的园区
	BucketRegion *string `json:"BucketRegion,omitnil,omitempty" name:"BucketRegion"`

	// 自定义Endpoint
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`
}

type MetadataLoadAttrs struct {
	// 预热类型，枚举值 LoadByPath｜LoadByList
	LoadType *string `json:"LoadType,omitnil,omitempty" name:"LoadType"`

	// 是否跳过相同文件，默认为 true
	SkipIfExists *bool `json:"SkipIfExists,omitnil,omitempty" name:"SkipIfExists"`

	// 预热路径，入参单条挂载路径，长度不能超过255个字符。入参数LoadType为LoadByPath，该参数不应为空
	LoadByPath *string `json:"LoadByPath,omitnil,omitempty" name:"LoadByPath"`

	// 通过文件列表批量预热，入参为 cos://bucket-appid/ 开头的 COS 路径，且仅支持 txt 格式文件，长度不能超过255个字符。入参数LoadType为LoadByList，该参数不应为空
	LoadByList *string `json:"LoadByList,omitnil,omitempty" name:"LoadByList"`
}

// Predefined struct for user
type ModifyDataRepositoryBandwidthRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 带宽, 单位MB/S
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`
}

type ModifyDataRepositoryBandwidthRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 带宽, 单位MB/S
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`
}

func (r *ModifyDataRepositoryBandwidthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataRepositoryBandwidthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "Bandwidth")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDataRepositoryBandwidthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDataRepositoryBandwidthResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDataRepositoryBandwidthResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDataRepositoryBandwidthResponseParams `json:"Response"`
}

func (r *ModifyDataRepositoryBandwidthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataRepositoryBandwidthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDataRepositoryTaskStatusRequestParams struct {
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>数据流动任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>修改数据流动任务目标状态对应的类型，仅支持任务暂停和恢复（暂停对应pause，恢复对应resume）</p><p>枚举值：</p><ul><li>pause： 暂停</li><li>resume： 恢复</li></ul>
	ModifyType *string `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`
}

type ModifyDataRepositoryTaskStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>文件系统ID</p>
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// <p>数据流动任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>修改数据流动任务目标状态对应的类型，仅支持任务暂停和恢复（暂停对应pause，恢复对应resume）</p><p>枚举值：</p><ul><li>pause： 暂停</li><li>resume： 恢复</li></ul>
	ModifyType *string `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`
}

func (r *ModifyDataRepositoryTaskStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataRepositoryTaskStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "TaskId")
	delete(f, "ModifyType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDataRepositoryTaskStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDataRepositoryTaskStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDataRepositoryTaskStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDataRepositoryTaskStatusResponseParams `json:"Response"`
}

func (r *ModifyDataRepositoryTaskStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDataRepositoryTaskStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MountMultipleStorageFileSystemRequestParams struct {
	// 客户端集群所属的文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 客户端集群Id
	CustomerClusterId *string `json:"CustomerClusterId,omitnil,omitempty" name:"CustomerClusterId"`

	// 挂载的存储集群的id
	StorageFileSystemId *string `json:"StorageFileSystemId,omitnil,omitempty" name:"StorageFileSystemId"`
}

type MountMultipleStorageFileSystemRequest struct {
	*tchttp.BaseRequest
	
	// 客户端集群所属的文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 客户端集群Id
	CustomerClusterId *string `json:"CustomerClusterId,omitnil,omitempty" name:"CustomerClusterId"`

	// 挂载的存储集群的id
	StorageFileSystemId *string `json:"StorageFileSystemId,omitnil,omitempty" name:"StorageFileSystemId"`
}

func (r *MountMultipleStorageFileSystemRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MountMultipleStorageFileSystemRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "CustomerClusterId")
	delete(f, "StorageFileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "MountMultipleStorageFileSystemRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type MountMultipleStorageFileSystemResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type MountMultipleStorageFileSystemResponse struct {
	*tchttp.BaseResponse
	Response *MountMultipleStorageFileSystemResponseParams `json:"Response"`
}

func (r *MountMultipleStorageFileSystemResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *MountMultipleStorageFileSystemResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MountPointEntry struct {

	StorageFileSystemId *string `json:"StorageFileSystemId,omitnil,omitempty" name:"StorageFileSystemId"`


	MountDir *string `json:"MountDir,omitnil,omitempty" name:"MountDir"`
}

type PolicyRuleOperator struct {
	// <p>规则名</p><p>枚举值：</p><ul><li>CREATION_TIME_DAYS： 创建时间，比较的value 是days，数字整数。判断条件均为与“今天”相差。例如 CREATION_TIME &gt; 5，指的是创建时间-今天大于5天，即5天前（以及更早）创建的文件</li><li>CHANGE_TIME_DAYS： 元数据修改时间，比较的value 是days，数字整数。判断条件均为与“今天”相差。例如 CHANGE_TIME &gt; 5，指的是元数据修改时间-今天大于5天，即5天前以及更早修改元数据的文件</li><li>MODIFICATION_TIME_DAYS： 数据修改时间，比较的value 是days，数字整数。判断条件均为与“今天”相差。例如 MODIFICATION_TIME &gt; 5，指的是数据修改时间-今天大于5天，即5天前（以及更早）修改的文件</li><li>ACCESS_TIME_DAYS： 访问时间，比较的value 是days，数字整数。判断条件均为与“今天”相差。例如 ACCESS_TIME &gt; 5，指的是访问时间-今天大于5天，即5天前（以及更早）访问的文件</li><li>CREATION_TIME_DATE： 创建时间，比较的value 是date,日期，格式为YYYY-MM-DD。判断条件均为与value对应的日期的对比。例如 CREATION_TIME &gt; 2026-06-01，指的是创建时间晚于2026年6月1日</li><li>CHANGE_TIME_DATE： 元数据修改时间，比较的value 是date,日期，格式为YYYY-MM-DD。判断条件均为与value对应的日期的对比。例如 CHANGE_TIME &gt; 2026-06-01，指的是元数据修改晚于2026年6月1日</li><li>MODIFICATION_TIME_DATE： 数据修改时间，比较的value 是date,日期，格式为YYYY-MM-DD。判断条件均为与value对应的日期的对比。例如 MODIFICATION_TIME &gt; 2026-06-01，指的是数据修改时间晚于2026年6月1日</li><li>ACCESS_TIME_DATE： 访问时间，比较的value 是date,日期，格式为YYYY-MM-DD。判断条件均为与value对应的日期的对比。例如 ACCESS_TIME &gt; 2026-06-01，指的是访问时间晚于2026年6月1日</li><li>FILE_SIZE： 文件大小，数字，单位byte，整数，0 ～ 64位整数最大值</li></ul>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>比较关系</p><p>枚举值：</p><ul><li>&gt;：  大于</li><li>&gt;=： 大于等于</li><li>=： 相等</li><li>&lt;： 小于</li><li>&lt;=： 小于等于</li></ul>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>比较值</p><p>如果Key是CREATION_TIME_DAYS、CHANGE_TIME_DAYS、MODIFICATION_TIME_DAYS、ACCESS_TIME_DAYS时，值是整数；<br>如果Key是CREATION_TIME_DATE、CHANGE_TIME_DATE、MODIFICATION_TIME_DATE、ACCESS_TIME_DATE时，值是日期，格式是YYYY-MM-DD；<br>如果Key是FILE_SIZE，值是整数，单位是byte</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PolicyRuleTaskAttribute struct {
	// <p>规则id</p>
	RuleId *string `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>扫描目录</p>
	ScanDir *string `json:"ScanDir,omitnil,omitempty" name:"ScanDir"`

	// <p>执行计划</p>
	Execution *ExecutionPlan `json:"Execution,omitnil,omitempty" name:"Execution"`

	// <p>扫描规则</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PolicyRuleSet []*PolicyRuleOperator `json:"PolicyRuleSet,omitnil,omitempty" name:"PolicyRuleSet"`

	// <p>是否输出清单</p>
	EnableManifest *bool `json:"EnableManifest,omitnil,omitempty" name:"EnableManifest"`

	// <p>输出清单配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Manifest *ManifestAttr `json:"Manifest,omitnil,omitempty" name:"Manifest"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>0： 启用（enable）</li><li>1： 禁用（disable）</li></ul><p>默认值：0</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

// Predefined struct for user
type QueryClientNodeMountCommandRequestParams struct {
	// 客户端集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 集群挂载信息
	ClusterMountInfo []*ClusterMountAttr `json:"ClusterMountInfo,omitnil,omitempty" name:"ClusterMountInfo"`

	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type QueryClientNodeMountCommandRequest struct {
	*tchttp.BaseRequest
	
	// 客户端集群ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 集群挂载信息
	ClusterMountInfo []*ClusterMountAttr `json:"ClusterMountInfo,omitnil,omitempty" name:"ClusterMountInfo"`

	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *QueryClientNodeMountCommandRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryClientNodeMountCommandRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "ClusterMountInfo")
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryClientNodeMountCommandRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryClientNodeMountCommandResponseParams struct {
	// 挂载命令
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryClientNodeMountCommandResponse struct {
	*tchttp.BaseResponse
	Response *QueryClientNodeMountCommandResponseParams `json:"Response"`
}

func (r *QueryClientNodeMountCommandResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryClientNodeMountCommandResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryCrossVpcSubnetSupportForClientNodeRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type QueryCrossVpcSubnetSupportForClientNodeRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *QueryCrossVpcSubnetSupportForClientNodeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryCrossVpcSubnetSupportForClientNodeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryCrossVpcSubnetSupportForClientNodeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryCrossVpcSubnetSupportForClientNodeResponseParams struct {
	// 支持的子网信息集合
	SubnetInfoCollection []*SubnetInfo `json:"SubnetInfoCollection,omitnil,omitempty" name:"SubnetInfoCollection"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryCrossVpcSubnetSupportForClientNodeResponse struct {
	*tchttp.BaseResponse
	Response *QueryCrossVpcSubnetSupportForClientNodeResponseParams `json:"Response"`
}

func (r *QueryCrossVpcSubnetSupportForClientNodeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryCrossVpcSubnetSupportForClientNodeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryDataRepositoryBandwidthRequestParams struct {
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

type QueryDataRepositoryBandwidthRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统ID
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`
}

func (r *QueryDataRepositoryBandwidthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryDataRepositoryBandwidthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryDataRepositoryBandwidthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryDataRepositoryBandwidthResponseParams struct {
	// 数据流动带宽, 单位MB/s
	Bandwidth *uint64 `json:"Bandwidth,omitnil,omitempty" name:"Bandwidth"`

	// 带宽状态。1:待扩容;2:运行中;3:扩容中
	BandwidthStatus *uint64 `json:"BandwidthStatus,omitnil,omitempty" name:"BandwidthStatus"`

	// 能设置的最小带宽, 单位MB/s
	MinBandwidth *uint64 `json:"MinBandwidth,omitnil,omitempty" name:"MinBandwidth"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryDataRepositoryBandwidthResponse struct {
	*tchttp.BaseResponse
	Response *QueryDataRepositoryBandwidthResponseParams `json:"Response"`
}

func (r *QueryDataRepositoryBandwidthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryDataRepositoryBandwidthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RoleToken struct {
	// 角色名
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// 用于goosefs client/sdk等
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type RuleExecuteAttribute struct {
	// <p>执行id</p>
	RecordId *string `json:"RecordId,omitnil,omitempty" name:"RecordId"`

	// <p>开始执行时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>执行结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>执行状态</p><p>枚举值：</p><ul><li>0： 等待中</li><li>1： 执行中</li><li>2： 已完成</li><li>3： 已跳过</li></ul><p>默认值：0</p><p>已跳过是指任务排队超过了任务的等待时间会自动跳过</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>存储量</p><p>单位：GB</p><p>默认值：0</p><p>不足1G按照1G 统计</p>
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// <p>文件数</p>
	FileCount *uint64 `json:"FileCount,omitnil,omitempty" name:"FileCount"`

	// <p>文件清单路径</p><p>参数格式：http://xxx/xxx/xx</p>
	ManifestUrl *string `json:"ManifestUrl,omitnil,omitempty" name:"ManifestUrl"`
}

type SubnetInfo struct {
	// vpc id
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 应用的集群；可以是集群id,也可以是All
	UsedCluster *string `json:"UsedCluster,omitnil,omitempty" name:"UsedCluster"`

	// cidr，只有当IsDirectConnect为true时才生效
	CIDR *string `json:"CIDR,omitnil,omitempty" name:"CIDR"`

	// 是否为专线接入场景
	IsDirectConnect *bool `json:"IsDirectConnect,omitnil,omitempty" name:"IsDirectConnect"`
}

type Tag struct {
	// 标签键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type UpdateFilesetGeneralConfigRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额对root用户生效
	EnforceQuotaOnRoot *string `json:"EnforceQuotaOnRoot,omitnil,omitempty" name:"EnforceQuotaOnRoot"`
}

type UpdateFilesetGeneralConfigRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额对root用户生效
	EnforceQuotaOnRoot *string `json:"EnforceQuotaOnRoot,omitnil,omitempty" name:"EnforceQuotaOnRoot"`
}

func (r *UpdateFilesetGeneralConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFilesetGeneralConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "EnforceQuotaOnRoot")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateFilesetGeneralConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFilesetGeneralConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateFilesetGeneralConfigResponse struct {
	*tchttp.BaseResponse
	Response *UpdateFilesetGeneralConfigResponseParams `json:"Response"`
}

func (r *UpdateFilesetGeneralConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFilesetGeneralConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFilesetRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`

	// 容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// Fileset文件删除操作审计
	AuditState *string `json:"AuditState,omitnil,omitempty" name:"AuditState"`
}

type UpdateFilesetRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// Fileset id
	FsetId *string `json:"FsetId,omitnil,omitempty" name:"FsetId"`

	// 容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// Fileset文件删除操作审计
	AuditState *string `json:"AuditState,omitnil,omitempty" name:"AuditState"`
}

func (r *UpdateFilesetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFilesetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "FsetId")
	delete(f, "QuotaSizeLimit")
	delete(f, "QuotaFilesLimit")
	delete(f, "AuditState")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateFilesetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateFilesetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateFilesetResponse struct {
	*tchttp.BaseResponse
	Response *UpdateFilesetResponseParams `json:"Response"`
}

func (r *UpdateFilesetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateFilesetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLoadTaskPriorityRequestParams struct {
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务优先级，数值越高代表优先级越高，边界值 1-9999，默认值为 1
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type UpdateLoadTaskPriorityRequest struct {
	*tchttp.BaseRequest
	
	// 集群 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 预热任务 ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务优先级，数值越高代表优先级越高，边界值 1-9999，默认值为 1
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *UpdateLoadTaskPriorityRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLoadTaskPriorityRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "TaskId")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateLoadTaskPriorityRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLoadTaskPriorityResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateLoadTaskPriorityResponse struct {
	*tchttp.BaseResponse
	Response *UpdateLoadTaskPriorityResponseParams `json:"Response"`
}

func (r *UpdateLoadTaskPriorityResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLoadTaskPriorityResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUserQuotaRequestParams struct {
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`

	// 容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`
}

type UpdateUserQuotaRequest struct {
	*tchttp.BaseRequest
	
	// 文件系统id
	FileSystemId *string `json:"FileSystemId,omitnil,omitempty" name:"FileSystemId"`

	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`

	// 容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`
}

func (r *UpdateUserQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUserQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileSystemId")
	delete(f, "QuotaId")
	delete(f, "QuotaSizeLimit")
	delete(f, "QuotaFilesLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateUserQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUserQuotaResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateUserQuotaResponse struct {
	*tchttp.BaseResponse
	Response *UpdateUserQuotaResponseParams `json:"Response"`
}

func (r *UpdateUserQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUserQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UserQuotaInfo struct {
	// 配额id
	QuotaId *string `json:"QuotaId,omitnil,omitempty" name:"QuotaId"`

	// 配额类型
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// 配额对象名称，对应UID/GID的值
	QuotaObjectName *string `json:"QuotaObjectName,omitnil,omitempty" name:"QuotaObjectName"`

	// 容量配额限定值
	QuotaSizeLimit *string `json:"QuotaSizeLimit,omitnil,omitempty" name:"QuotaSizeLimit"`

	// 已使用容量配额
	QuotaSizeUsed *string `json:"QuotaSizeUsed,omitnil,omitempty" name:"QuotaSizeUsed"`

	// 容量配额使用占比
	QuotaSizeUsedPercent *string `json:"QuotaSizeUsedPercent,omitnil,omitempty" name:"QuotaSizeUsedPercent"`

	// 文件数配额限定值
	QuotaFilesLimit *string `json:"QuotaFilesLimit,omitnil,omitempty" name:"QuotaFilesLimit"`

	// 已使用文件数配额
	QuotaFilesUsed *string `json:"QuotaFilesUsed,omitnil,omitempty" name:"QuotaFilesUsed"`

	// 文件数配额使用占比
	QuotaFilesUsedPercent *string `json:"QuotaFilesUsedPercent,omitnil,omitempty" name:"QuotaFilesUsedPercent"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 配额状态：creating 配置中 active 已生效 modify 修改中
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}