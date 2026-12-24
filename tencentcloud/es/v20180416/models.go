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

package v20180416

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AutoScaleDiskInfo struct {
	// 节点类型 hotData,warmData
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 0:百分比扩容;1:绝对值扩容
	// 注意：此字段可能返回 null，表示取不到有效值。
	ScaleType *uint64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// 触发阈值,单位%,例如80%
	// 注意：此字段可能返回 null，表示取不到有效值。
	Threshold *uint64 `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 触发持续时间,单位分钟,例如60
	// 注意：此字段可能返回 null，表示取不到有效值。
	Duration *uint64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 每次扩容比例,单位%,例如20%
	// 注意：此字段可能返回 null，表示取不到有效值。
	PercentSize *uint64 `json:"PercentSize,omitnil,omitempty" name:"PercentSize"`

	// 绝对值扩容,单位GB,例如100GB
	// 注意：此字段可能返回 null，表示取不到有效值。
	FixSize *uint64 `json:"FixSize,omitnil,omitempty" name:"FixSize"`

	// 扩容上限,单位GB,例如500GB
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxSize *uint64 `json:"MaxSize,omitnil,omitempty" name:"MaxSize"`
}

type BackingIndexMetaField struct {
	// <p>后备索引名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>后备索引状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`

	// <p>后备索引存储大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStorage *int64 `json:"IndexStorage,omitnil,omitempty" name:"IndexStorage"`

	// <p>后备索引当前生命周期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexPhrase *string `json:"IndexPhrase,omitnil,omitempty" name:"IndexPhrase"`

	// <p>后备索引创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexCreateTime *string `json:"IndexCreateTime,omitnil,omitempty" name:"IndexCreateTime"`

	// <p>索引Uuid</p>
	IndexUuid *string `json:"IndexUuid,omitnil,omitempty" name:"IndexUuid"`
}

type BatchIndexResult struct {
	// <p>索引名</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>该项是否成功</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>失败时的错误码，成功时不返回</p>
	ErrCode *int64 `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>失败时的错误信息，成功时不返回</p>
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

// Predefined struct for user
type CheckMigrateIndexMetaDataRequestParams struct {
	// 索引 id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`

	// 快照名
	Snapshot *string `json:"Snapshot,omitnil,omitempty" name:"Snapshot"`

	// Cos桶名
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// BasePath路径
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// 云上集群名
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// 普通索引名列表
	CommonIndexArr []*string `json:"CommonIndexArr,omitnil,omitempty" name:"CommonIndexArr"`

	// 自治索引名列表
	DataStreamArr []*string `json:"DataStreamArr,omitnil,omitempty" name:"DataStreamArr"`
}

type CheckMigrateIndexMetaDataRequest struct {
	*tchttp.BaseRequest
	
	// 索引 id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`

	// 快照名
	Snapshot *string `json:"Snapshot,omitnil,omitempty" name:"Snapshot"`

	// Cos桶名
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// BasePath路径
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// 云上集群名
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// 普通索引名列表
	CommonIndexArr []*string `json:"CommonIndexArr,omitnil,omitempty" name:"CommonIndexArr"`

	// 自治索引名列表
	DataStreamArr []*string `json:"DataStreamArr,omitnil,omitempty" name:"DataStreamArr"`
}

func (r *CheckMigrateIndexMetaDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckMigrateIndexMetaDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServerlessId")
	delete(f, "Snapshot")
	delete(f, "CosBucket")
	delete(f, "BasePath")
	delete(f, "ClusterInstanceId")
	delete(f, "CommonIndexArr")
	delete(f, "DataStreamArr")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckMigrateIndexMetaDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckMigrateIndexMetaDataResponseParams struct {
	// 不存在于目标索引时间字段相同的字段
	MappingTimeFieldCheckFailedIndexArr []*string `json:"MappingTimeFieldCheckFailedIndexArr,omitnil,omitempty" name:"MappingTimeFieldCheckFailedIndexArr"`

	// @timestamp不为date类型，与目标索引时间字段冲突
	MappingTimeTypeCheckFailedIndexArr []*string `json:"MappingTimeTypeCheckFailedIndexArr,omitnil,omitempty" name:"MappingTimeTypeCheckFailedIndexArr"`

	// 索引的创建时间不在 serverless的存储周期内
	SettingCheckFailedIndexArr []*string `json:"SettingCheckFailedIndexArr,omitnil,omitempty" name:"SettingCheckFailedIndexArr"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckMigrateIndexMetaDataResponse struct {
	*tchttp.BaseResponse
	Response *CheckMigrateIndexMetaDataResponseParams `json:"Response"`
}

func (r *CheckMigrateIndexMetaDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckMigrateIndexMetaDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckUpdateInstanceRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 已废弃，请使用NodeInfoList
	// 变配后的节点个数（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 已废弃，请使用NodeInfoList
	// 变配后的节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 已废弃，请使用NodeInfoList
	// 变配后的磁盘大小（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 已废弃，请使用NodeInfoList
	// 变配后的专用主节点个数（仅支持3个和5个）
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// 已废弃，请使用NodeInfoList
	// 变配后的专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// 节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// 更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>默认值为false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 可视化节点配置
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// COS自动备份信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// 读写分离模式：-1-不开启，1-本地读写分离，2-远端读写分离
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`
}

type CheckUpdateInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 已废弃，请使用NodeInfoList
	// 变配后的节点个数（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 已废弃，请使用NodeInfoList
	// 变配后的节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 已废弃，请使用NodeInfoList
	// 变配后的磁盘大小（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 已废弃，请使用NodeInfoList
	// 变配后的专用主节点个数（仅支持3个和5个）
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// 已废弃，请使用NodeInfoList
	// 变配后的专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// 节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// 更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>默认值为false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 可视化节点配置
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// COS自动备份信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// 读写分离模式：-1-不开启，1-本地读写分离，2-远端读写分离
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`
}

func (r *CheckUpdateInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckUpdateInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "NodeNum")
	delete(f, "NodeType")
	delete(f, "DiskSize")
	delete(f, "MasterNodeNum")
	delete(f, "MasterNodeType")
	delete(f, "NodeInfoList")
	delete(f, "ForceRestart")
	delete(f, "ScaleType")
	delete(f, "MultiZoneInfo")
	delete(f, "WebNodeTypeInfo")
	delete(f, "CosBackup")
	delete(f, "ReadWriteMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckUpdateInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckUpdateInstanceResponseParams struct {
	// 是否允许变配操作
	AllowUpdate *bool `json:"AllowUpdate,omitnil,omitempty" name:"AllowUpdate"`

	// 不允许变配的原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// 是否需要设置分片迁移并发相关参数
	NeedSetShards *bool `json:"NeedSetShards,omitnil,omitempty" name:"NeedSetShards"`

	// 是否需要开启置放群组异步任务
	EnableScheduleRecoverGroupTask *bool `json:"EnableScheduleRecoverGroupTask,omitnil,omitempty" name:"EnableScheduleRecoverGroupTask"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckUpdateInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CheckUpdateInstanceResponseParams `json:"Response"`
}

func (r *CheckUpdateInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckUpdateInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ClusterView struct {
	// 集群健康状态
	Health *float64 `json:"Health,omitnil,omitempty" name:"Health"`

	// 集群是否可见
	Visible *float64 `json:"Visible,omitnil,omitempty" name:"Visible"`

	// 集群是否熔断
	Break *float64 `json:"Break,omitnil,omitempty" name:"Break"`

	// 平均磁盘使用率
	AvgDiskUsage *float64 `json:"AvgDiskUsage,omitnil,omitempty" name:"AvgDiskUsage"`

	// 平均内存使用率
	AvgMemUsage *float64 `json:"AvgMemUsage,omitnil,omitempty" name:"AvgMemUsage"`

	// 平均cpu使用率
	AvgCpuUsage *float64 `json:"AvgCpuUsage,omitnil,omitempty" name:"AvgCpuUsage"`

	// 集群总存储大小
	TotalDiskSize *uint64 `json:"TotalDiskSize,omitnil,omitempty" name:"TotalDiskSize"`

	// 客户端请求节点
	TargetNodeTypes []*string `json:"TargetNodeTypes,omitnil,omitempty" name:"TargetNodeTypes"`

	// 在线节点数
	NodeNum *int64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 总节点数
	TotalNodeNum *int64 `json:"TotalNodeNum,omitnil,omitempty" name:"TotalNodeNum"`

	// 数据节点数
	DataNodeNum *int64 `json:"DataNodeNum,omitnil,omitempty" name:"DataNodeNum"`

	// 索引数
	IndexNum *int64 `json:"IndexNum,omitnil,omitempty" name:"IndexNum"`

	// 文档数
	DocNum *int64 `json:"DocNum,omitnil,omitempty" name:"DocNum"`

	// 磁盘已使用字节数
	DiskUsedInBytes *int64 `json:"DiskUsedInBytes,omitnil,omitempty" name:"DiskUsedInBytes"`

	// 分片个数
	ShardNum *int64 `json:"ShardNum,omitnil,omitempty" name:"ShardNum"`

	// 主分片个数
	PrimaryShardNum *int64 `json:"PrimaryShardNum,omitnil,omitempty" name:"PrimaryShardNum"`

	// 迁移中的分片个数
	RelocatingShardNum *int64 `json:"RelocatingShardNum,omitnil,omitempty" name:"RelocatingShardNum"`

	// 初始化中的分片个数
	InitializingShardNum *int64 `json:"InitializingShardNum,omitnil,omitempty" name:"InitializingShardNum"`

	// 未分配的分片个数
	UnassignedShardNum *int64 `json:"UnassignedShardNum,omitnil,omitempty" name:"UnassignedShardNum"`

	// 企业版COS存储容量大小，单位GB
	TotalCosStorage *int64 `json:"TotalCosStorage,omitnil,omitempty" name:"TotalCosStorage"`

	// 企业版集群可搜索快照cos存放的bucket名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	SearchableSnapshotCosBucket *string `json:"SearchableSnapshotCosBucket,omitnil,omitempty" name:"SearchableSnapshotCosBucket"`

	// 企业版集群可搜索快照cos所属appid
	// 注意：此字段可能返回 null，表示取不到有效值。
	SearchableSnapshotCosAppId *string `json:"SearchableSnapshotCosAppId,omitnil,omitempty" name:"SearchableSnapshotCosAppId"`
}

type CollectorConfigInfo struct {
	// 采集器的主配置文件名，如filebeat.yml，metricbeat.yml等
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 采集器的主配置文件内容
	FileContent *string `json:"FileContent,omitnil,omitempty" name:"FileContent"`
}

type CollectorOutputInstance struct {
	// <p>采集器输出的实例类型（支持elasticsearch、logstash）</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>采集器输出的实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>采集器输出到的ES实例的用户名</p>
	ESUserName *string `json:"ESUserName,omitnil,omitempty" name:"ESUserName"`

	// <p>采集器输出到的ES实例的密码</p>
	ESUserPasswd *string `json:"ESUserPasswd,omitnil,omitempty" name:"ESUserPasswd"`

	// <p>采集器输出到ES实例时，是否开启监控（1为开启，0为不开启，默认为0）</p>
	EnableMonitoring *int64 `json:"EnableMonitoring,omitnil,omitempty" name:"EnableMonitoring"`

	// <p>采集器输出到ES实例时，是否开启自动在kibana中生成Dashboard（1为开启，0为不开启，默认为0）</p>
	EnableDashboard *int64 `json:"EnableDashboard,omitnil,omitempty" name:"EnableDashboard"`

	// <p>Ckafka实例的vip</p>
	KafkaEndpoint *string `json:"KafkaEndpoint,omitnil,omitempty" name:"KafkaEndpoint"`

	// <p>Ckafka实例中的Topic</p>
	KafkaTopic *string `json:"KafkaTopic,omitnil,omitempty" name:"KafkaTopic"`

	// <p>Ckafka实例的版本号</p>
	KafkaVersion *string `json:"KafkaVersion,omitnil,omitempty" name:"KafkaVersion"`

	// <p>topic id</p>
	SesTopicId *string `json:"SesTopicId,omitnil,omitempty" name:"SesTopicId"`

	// <p>topic name</p>
	SesTopicName *string `json:"SesTopicName,omitnil,omitempty" name:"SesTopicName"`

	// <p>topic address</p>
	SesTopicAddress *string `json:"SesTopicAddress,omitnil,omitempty" name:"SesTopicAddress"`

	// <p>/</p>
	SesTopicUserName *string `json:"SesTopicUserName,omitnil,omitempty" name:"SesTopicUserName"`

	// <p>/</p>
	SesTopicPasswd *string `json:"SesTopicPasswd,omitnil,omitempty" name:"SesTopicPasswd"`

	// <p>/</p>
	LogstashListenPort *uint64 `json:"LogstashListenPort,omitnil,omitempty" name:"LogstashListenPort"`

	// <p>serverless 的 spaceid</p>
	SesSpaceId *string `json:"SesSpaceId,omitnil,omitempty" name:"SesSpaceId"`
}

type CollectorTarget struct {
	// <p>采集配置名称</p>
	TargetName *string `json:"TargetName,omitnil,omitempty" name:"TargetName"`

	// <p>命名空间列表，包括Include包含和Exclude不包含选项，两者都为空时等同于全部命名空间(包含当前所有的以及未来创建的)。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespaces *Namespaces `json:"Namespaces,omitnil,omitempty" name:"Namespaces"`

	// <p>Pod标签列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodLabels []*PodLabel `json:"PodLabels,omitnil,omitempty" name:"PodLabels"`

	// <p>容器名称，支持小写字母、数字、连接符-、下划线_，最多支持63个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainerName *string `json:"ContainerName,omitnil,omitempty" name:"ContainerName"`

	// <p>ES索引名称前缀，如果当前采集配置下的容器日志输出到ES集群，则使用该字段作为ES索引名称的前缀，支持大小写字母、数字、连接符-、下划线_，最多支持50个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexPrefix *string `json:"IndexPrefix,omitnil,omitempty" name:"IndexPrefix"`

	// <p>日志内容过滤，以逗号分隔，支持大小写字母、数字、连接符-、下划线_以及逗号，最多支持50个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogFilters *string `json:"LogFilters,omitnil,omitempty" name:"LogFilters"`

	// <p>高级配置，可自定义采集规则，最多支持2048个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigContent *string `json:"ConfigContent,omitnil,omitempty" name:"ConfigContent"`

	// <p>Ckafka实例的Topic</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KafkaTopic *string `json:"KafkaTopic,omitnil,omitempty" name:"KafkaTopic"`

	// <p>ES索引名称，如果当前采集配置下的容器日志输出到ES集群，则使用该字段作为ES索引名称，支持大小写字母、数字、连接符-、下划线_，最多支持50个字符</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexAlias *string `json:"IndexAlias,omitnil,omitempty" name:"IndexAlias"`

	// <p>/</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`

	// <p>日志采集host路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputPath *string `json:"InputPath,omitnil,omitempty" name:"InputPath"`

	// <p>inputs.tail_files</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsTailFiles *bool `json:"InputsTailFiles,omitnil,omitempty" name:"InputsTailFiles"`

	// <p>开关inputs.multitline</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsMultiLineEnabled *bool `json:"InputsMultiLineEnabled,omitnil,omitempty" name:"InputsMultiLineEnabled"`

	// <p>inputs.multiline.type</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsMultiLineType *string `json:"InputsMultiLineType,omitnil,omitempty" name:"InputsMultiLineType"`

	// <p>inputs.multiline.pattern</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsMultiLinePattern *string `json:"InputsMultiLinePattern,omitnil,omitempty" name:"InputsMultiLinePattern"`

	// <p>inputs.multiline.negate</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsMultiLineNegate *bool `json:"InputsMultiLineNegate,omitnil,omitempty" name:"InputsMultiLineNegate"`

	// <p>inputs.multiline.match</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputsMultiLineMatch *string `json:"InputsMultiLineMatch,omitnil,omitempty" name:"InputsMultiLineMatch"`

	// <p>按空间采集时 tke 的采集类型，默认为 container，支持 container、filestream</p>
	TkeCollectType *string `json:"TkeCollectType,omitnil,omitempty" name:"TkeCollectType"`
}

type CommonIndexInfo struct {
	// 普通索引名
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 分片状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsShardComplete *int64 `json:"IsShardComplete,omitnil,omitempty" name:"IsShardComplete"`
}

type CosBackup struct {
	// <p>是否开启cos自动备份</p>
	IsAutoBackup *bool `json:"IsAutoBackup,omitnil,omitempty" name:"IsAutoBackup"`

	// <p>自动备份执行时间（精确到小时）, e.g. &quot;22:00&quot;</p>
	BackupTime *string `json:"BackupTime,omitnil,omitempty" name:"BackupTime"`

	// <p>备份快照前缀</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>0 腾讯云仓库; 1 客户仓库</p>
	EsRepositoryType *uint64 `json:"EsRepositoryType,omitnil,omitempty" name:"EsRepositoryType"`

	// <p>托管快照仓库名称</p>
	PaasEsRepository *string `json:"PaasEsRepository,omitnil,omitempty" name:"PaasEsRepository"`

	// <p>客户快照仓库名称</p>
	UserEsRepository *string `json:"UserEsRepository,omitnil,omitempty" name:"UserEsRepository"`

	// <p>cos存储文件夹目录</p>
	CosBasePath *string `json:"CosBasePath,omitnil,omitempty" name:"CosBasePath"`

	// <p>快照存储周期 单位天</p>
	StorageDuration *uint64 `json:"StorageDuration,omitnil,omitempty" name:"StorageDuration"`

	// <p>自动备份频率单位小时</p>
	AutoBackupInterval *uint64 `json:"AutoBackupInterval,omitnil,omitempty" name:"AutoBackupInterval"`

	// <p>备份锁定 0 不锁定; 1 锁定</p>
	CosRetention *uint64 `json:"CosRetention,omitnil,omitempty" name:"CosRetention"`

	// <p>锁定截止日期 2022-12-10T08:34:48.000Z</p>
	RetainUntilDate *string `json:"RetainUntilDate,omitnil,omitempty" name:"RetainUntilDate"`

	// <p>锁定宽限期</p>
	RetentionGraceTime *uint64 `json:"RetentionGraceTime,omitnil,omitempty" name:"RetentionGraceTime"`

	// <p>跨地域备份 0 不跨地域; 1 跨地域</p>
	RemoteCos *uint64 `json:"RemoteCos,omitnil,omitempty" name:"RemoteCos"`

	// <p>跨地域备份地域名称 ap-guangzhou</p>
	RemoteCosRegion *string `json:"RemoteCosRegion,omitnil,omitempty" name:"RemoteCosRegion"`

	// <p>策略名称</p>
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// <p>备份索引列表，如果不填表示备份所有索引</p>
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>cos多AZ备份 0 单AZ; 1 多AZ</p>
	MultiAz *uint64 `json:"MultiAz,omitnil,omitempty" name:"MultiAz"`

	// <p>每节点写入仓库的最大速度 max_snapshot_bytes_per_sec, 默认40m</p>
	MaxSnapshotPerSec *string `json:"MaxSnapshotPerSec,omitnil,omitempty" name:"MaxSnapshotPerSec"`

	// <p>每节点读取仓库的最大速度 max_restore_bytes_per_sec, 710前默认40m, 710及以后默认无限制</p>
	MaxRestorePerSec *string `json:"MaxRestorePerSec,omitnil,omitempty" name:"MaxRestorePerSec"`

	// <p>策略创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type CosSnapShotInfo struct {
	// cos 桶名
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// base path
	// 注意：此字段可能返回 null，表示取不到有效值。
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// 快照名
	// 注意：此字段可能返回 null，表示取不到有效值。
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 快照版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 普通[{"DataStreamName":"ilm-history-5","Is索引信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	CommonIndexArr []*CommonIndexInfo `json:"CommonIndexArr,omitnil,omitempty" name:"CommonIndexArr"`

	// 自治索引信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataStreamArr []*DataStreamInfo `json:"DataStreamArr,omitnil,omitempty" name:"DataStreamArr"`
}

// Predefined struct for user
type CreateAutoBackUpStrategyRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 策略信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`
}

type CreateAutoBackUpStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 策略信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`
}

func (r *CreateAutoBackUpStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoBackUpStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "CosBackup")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAutoBackUpStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAutoBackUpStrategyResponseParams struct {
	// true 成功; false 失败
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAutoBackUpStrategyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAutoBackUpStrategyResponseParams `json:"Response"`
}

func (r *CreateAutoBackUpStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoBackUpStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateClusterSnapshotRequestParams struct {
	// <p>实例名称</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>索引名称</p>
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>0 腾讯云仓库; 1 客户仓库</p>
	EsRepositoryType *uint64 `json:"EsRepositoryType,omitnil,omitempty" name:"EsRepositoryType"`

	// <p>客户快照仓库名称</p>
	UserEsRepository *string `json:"UserEsRepository,omitnil,omitempty" name:"UserEsRepository"`

	// <p>快照存储周期 单位天，范围[0, INF), 如果没有设置则默认7天</p>
	StorageDuration *uint64 `json:"StorageDuration,omitnil,omitempty" name:"StorageDuration"`

	// <p>备份锁定 0 不锁定; 1 锁定</p>
	CosRetention *uint64 `json:"CosRetention,omitnil,omitempty" name:"CosRetention"`

	// <p>锁定截止日期 2022-12-10T08:34:48.000Z</p>
	RetainUntilDate *string `json:"RetainUntilDate,omitnil,omitempty" name:"RetainUntilDate"`

	// <p>锁定宽限期,单位天</p>
	RetentionGraceTime *uint64 `json:"RetentionGraceTime,omitnil,omitempty" name:"RetentionGraceTime"`

	// <p>跨地域备份 0 不跨地域; 1 跨地域</p>
	RemoteCos *uint64 `json:"RemoteCos,omitnil,omitempty" name:"RemoteCos"`

	// <p>跨地域备份地域名称 ap-guangzhou</p>
	RemoteCosRegion *string `json:"RemoteCosRegion,omitnil,omitempty" name:"RemoteCosRegion"`

	// <p>cos多AZ备份 0 单AZ; 1 多AZ</p>
	MultiAz *uint64 `json:"MultiAz,omitnil,omitempty" name:"MultiAz"`

	// <p>快照创建速率（单位mb）</p>
	MaxSnapshotPerSec *string `json:"MaxSnapshotPerSec,omitnil,omitempty" name:"MaxSnapshotPerSec"`
}

type CreateClusterSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例名称</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>索引名称</p>
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>0 腾讯云仓库; 1 客户仓库</p>
	EsRepositoryType *uint64 `json:"EsRepositoryType,omitnil,omitempty" name:"EsRepositoryType"`

	// <p>客户快照仓库名称</p>
	UserEsRepository *string `json:"UserEsRepository,omitnil,omitempty" name:"UserEsRepository"`

	// <p>快照存储周期 单位天，范围[0, INF), 如果没有设置则默认7天</p>
	StorageDuration *uint64 `json:"StorageDuration,omitnil,omitempty" name:"StorageDuration"`

	// <p>备份锁定 0 不锁定; 1 锁定</p>
	CosRetention *uint64 `json:"CosRetention,omitnil,omitempty" name:"CosRetention"`

	// <p>锁定截止日期 2022-12-10T08:34:48.000Z</p>
	RetainUntilDate *string `json:"RetainUntilDate,omitnil,omitempty" name:"RetainUntilDate"`

	// <p>锁定宽限期,单位天</p>
	RetentionGraceTime *uint64 `json:"RetentionGraceTime,omitnil,omitempty" name:"RetentionGraceTime"`

	// <p>跨地域备份 0 不跨地域; 1 跨地域</p>
	RemoteCos *uint64 `json:"RemoteCos,omitnil,omitempty" name:"RemoteCos"`

	// <p>跨地域备份地域名称 ap-guangzhou</p>
	RemoteCosRegion *string `json:"RemoteCosRegion,omitnil,omitempty" name:"RemoteCosRegion"`

	// <p>cos多AZ备份 0 单AZ; 1 多AZ</p>
	MultiAz *uint64 `json:"MultiAz,omitnil,omitempty" name:"MultiAz"`

	// <p>快照创建速率（单位mb）</p>
	MaxSnapshotPerSec *string `json:"MaxSnapshotPerSec,omitnil,omitempty" name:"MaxSnapshotPerSec"`
}

func (r *CreateClusterSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateClusterSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SnapshotName")
	delete(f, "Indices")
	delete(f, "EsRepositoryType")
	delete(f, "UserEsRepository")
	delete(f, "StorageDuration")
	delete(f, "CosRetention")
	delete(f, "RetainUntilDate")
	delete(f, "RetentionGraceTime")
	delete(f, "RemoteCos")
	delete(f, "RemoteCosRegion")
	delete(f, "MultiAz")
	delete(f, "MaxSnapshotPerSec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateClusterSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateClusterSnapshotResponseParams struct {
	// <p>实例名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateClusterSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *CreateClusterSnapshotResponseParams `json:"Response"`
}

func (r *CreateClusterSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateClusterSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCollectorRequestParams struct {
	// 采集器名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	CollectorName *string `json:"CollectorName,omitnil,omitempty" name:"CollectorName"`

	// 采集器版本（支持"6.8.15"、"7.10.2"）
	CollectorVersion *string `json:"CollectorVersion,omitnil,omitempty" name:"CollectorVersion"`

	// 采集器类型（支持filebeat、metricbeat、heartbeat、auditbeat、packetbeat）
	CollectorType *string `json:"CollectorType,omitnil,omitempty" name:"CollectorType"`

	// 采集器输出的ES实例信息
	OutputInstance *CollectorOutputInstance `json:"OutputInstance,omitnil,omitempty" name:"OutputInstance"`

	// 采集器配置
	CollectorConfigs []*CollectorConfigInfo `json:"CollectorConfigs,omitnil,omitempty" name:"CollectorConfigs"`

	// 采集器下发的CVM实例ID列表
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// 采集目标类型，CVM或者TKE
	TargetType *string `json:"TargetType,omitnil,omitempty" name:"TargetType"`

	// 容器集群ID，采集目标为TKE时必填
	ContainerClusterId *string `json:"ContainerClusterId,omitnil,omitempty" name:"ContainerClusterId"`

	// 采集器配置，采集目标为TKE时必填
	CollectorTargets []*CollectorTarget `json:"CollectorTargets,omitnil,omitempty" name:"CollectorTargets"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type CreateCollectorRequest struct {
	*tchttp.BaseRequest
	
	// 采集器名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	CollectorName *string `json:"CollectorName,omitnil,omitempty" name:"CollectorName"`

	// 采集器版本（支持"6.8.15"、"7.10.2"）
	CollectorVersion *string `json:"CollectorVersion,omitnil,omitempty" name:"CollectorVersion"`

	// 采集器类型（支持filebeat、metricbeat、heartbeat、auditbeat、packetbeat）
	CollectorType *string `json:"CollectorType,omitnil,omitempty" name:"CollectorType"`

	// 采集器输出的ES实例信息
	OutputInstance *CollectorOutputInstance `json:"OutputInstance,omitnil,omitempty" name:"OutputInstance"`

	// 采集器配置
	CollectorConfigs []*CollectorConfigInfo `json:"CollectorConfigs,omitnil,omitempty" name:"CollectorConfigs"`

	// 采集器下发的CVM实例ID列表
	CVMInstanceIds []*string `json:"CVMInstanceIds,omitnil,omitempty" name:"CVMInstanceIds"`

	// 采集目标类型，CVM或者TKE
	TargetType *string `json:"TargetType,omitnil,omitempty" name:"TargetType"`

	// 容器集群ID，采集目标为TKE时必填
	ContainerClusterId *string `json:"ContainerClusterId,omitnil,omitempty" name:"ContainerClusterId"`

	// 采集器配置，采集目标为TKE时必填
	CollectorTargets []*CollectorTarget `json:"CollectorTargets,omitnil,omitempty" name:"CollectorTargets"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

func (r *CreateCollectorRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCollectorRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CollectorName")
	delete(f, "CollectorVersion")
	delete(f, "CollectorType")
	delete(f, "OutputInstance")
	delete(f, "CollectorConfigs")
	delete(f, "CVMInstanceIds")
	delete(f, "TargetType")
	delete(f, "ContainerClusterId")
	delete(f, "CollectorTargets")
	delete(f, "TagList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCollectorRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCollectorResponseParams struct {
	// 采集器ID
	CollectorId *string `json:"CollectorId,omitnil,omitempty" name:"CollectorId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCollectorResponse struct {
	*tchttp.BaseResponse
	Response *CreateCollectorResponseParams `json:"Response"`
}

func (r *CreateCollectorResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCollectorResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCosMigrateToServerlessInstanceRequestParams struct {
	// 快照名
	Snapshot *string `json:"Snapshot,omitnil,omitempty" name:"Snapshot"`

	// 索引 id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`

	// cos 桶名
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// BasePath 路径
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// 云上集群 id
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// 待迁移普通索引名列表
	CommonIndexArr []*string `json:"CommonIndexArr,omitnil,omitempty" name:"CommonIndexArr"`

	// 待迁移自治索引名列表
	DataStreamArr []*string `json:"DataStreamArr,omitnil,omitempty" name:"DataStreamArr"`
}

type CreateCosMigrateToServerlessInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 快照名
	Snapshot *string `json:"Snapshot,omitnil,omitempty" name:"Snapshot"`

	// 索引 id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`

	// cos 桶名
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// BasePath 路径
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// 云上集群 id
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// 待迁移普通索引名列表
	CommonIndexArr []*string `json:"CommonIndexArr,omitnil,omitempty" name:"CommonIndexArr"`

	// 待迁移自治索引名列表
	DataStreamArr []*string `json:"DataStreamArr,omitnil,omitempty" name:"DataStreamArr"`
}

func (r *CreateCosMigrateToServerlessInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCosMigrateToServerlessInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Snapshot")
	delete(f, "ServerlessId")
	delete(f, "CosBucket")
	delete(f, "BasePath")
	delete(f, "ClusterInstanceId")
	delete(f, "CommonIndexArr")
	delete(f, "DataStreamArr")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCosMigrateToServerlessInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCosMigrateToServerlessInstanceResponseParams struct {
	// 迁移 taskid
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCosMigrateToServerlessInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCosMigrateToServerlessInstanceResponseParams `json:"Response"`
}

func (r *CreateCosMigrateToServerlessInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCosMigrateToServerlessInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIndexRequestParams struct {
	// ES集群ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 创建的索引类型。auto：自治索引；normal：普通索引
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// 创建的索引名
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 【必填】创建的索引元数据JSON，如mappings、settings
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// 集群访问用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 集群访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type CreateIndexRequest struct {
	*tchttp.BaseRequest
	
	// ES集群ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 创建的索引类型。auto：自治索引；normal：普通索引
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// 创建的索引名
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 【必填】创建的索引元数据JSON，如mappings、settings
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// 集群访问用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 集群访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

func (r *CreateIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "IndexType")
	delete(f, "IndexName")
	delete(f, "IndexMetaJson")
	delete(f, "Username")
	delete(f, "Password")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIndexResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateIndexResponse struct {
	*tchttp.BaseResponse
	Response *CreateIndexResponseParams `json:"Response"`
}

func (r *CreateIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceRequestParams struct {
	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>实例版本（支持&quot;5.6.4&quot;、&quot;6.4.3&quot;、&quot;6.8.2&quot;、&quot;7.5.1&quot;、&quot;7.10.1&quot;）</p>
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// <p>私有网络ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>访问密码（密码需8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&amp;^*+=_:;,.?]的特殊符号）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>已废弃请使用NodeInfoList<br>节点数量（2-50个）</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>默认值POSTPAID_BY_HOUR</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>包年包月购买时长（单位由参数TimeUnit决定）</p>
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// <p>自动续费标识<li>RENEW_FLAG_AUTO：自动续费</li><li>RENEW_FLAG_MANUAL：不自动续费，用户手动续费</li>ChargeType为PREPAID时需要设置，如不传递该参数，普通用户默认不自动续费，SVIP用户自动续费</p>
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>已废弃请使用NodeInfoList<br>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>已废弃请使用NodeInfoList<br>节点磁盘类型<li>CLOUD_SSD：SSD云硬盘</li><li>CLOUD_PREMIUM：高性能云硬盘</li><li> CLOUD_HSSD：增强型SSD云硬盘</li><li> CLOUD_BSSD：通用型SSD云硬盘</li>默认值CLOUD_SSD</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>已废弃请使用NodeInfoList<br>节点磁盘容量（单位GB）</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>计费时长单位（ChargeType为PREPAID时需要设置，默认值为“m”，表示月，当前只支持“m”）</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0</p>
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// <p>代金券ID列表（目前仅支持指定一张代金券）</p>
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// <p>已废弃请使用NodeInfoList<br>是否创建专用主节点<li>true：开启专用主节点</li><li>false：不开启专用主节点</li>默认值false</p>
	EnableDedicatedMaster *bool `json:"EnableDedicatedMaster,omitnil,omitempty" name:"EnableDedicatedMaster"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点个数（只支持3个和5个，EnableDedicatedMaster为true时该值必传）</p>
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点类型（EnableDedicatedMaster为true时必传）<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点磁盘大小（单位GB，非必传，若传递则必须为50，暂不支持自定义）</p>
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// <p>集群配置文件中的ClusterName（系统默认配置为实例ID，暂不支持自定义）</p>
	ClusterNameInConf *string `json:"ClusterNameInConf,omitnil,omitempty" name:"ClusterNameInConf"`

	// <p>集群部署方式<li>0：单可用区部署</li><li>1：多可用区部署，北京、上海、上海金融、广州、南京、香港、新加坡、法兰克福（白名单控制）</li>默认为0</p>
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>多可用区部署时可用区的详细信息(DeployMode为1时必传)</p>
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// <p>License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li>默认值platinum</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>节点信息列表， 用于描述集群各类节点的规格信息如节点类型，节点个数，节点规格，磁盘类型，磁盘大小等</p>
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// <p>节点标签信息列表</p>
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li></p>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>场景化模板类型 0：不启用 1：通用 2：日志 3：搜索</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>可视化节点配置</p>
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// <p>创建https集群，默认是http</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>可维护时间段</p>
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// <p>是否开启存算分离</p>
	EnableHybridStorage *bool `json:"EnableHybridStorage,omitnil,omitempty" name:"EnableHybridStorage"`

	// <p>硬盘额外性能</p>
	DiskEnhance *uint64 `json:"DiskEnhance,omitnil,omitempty" name:"DiskEnhance"`

	// <p>是否开启智能巡检</p>
	EnableDiagnose *bool `json:"EnableDiagnose,omitnil,omitempty" name:"EnableDiagnose"`

	// <p>是否开启自动备份</p>
	EnableCosBackup *bool `json:"EnableCosBackup,omitnil,omitempty" name:"EnableCosBackup"`

	// <p>cdcId，使用cdc子网时传递</p>
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`

	// <p>置放群组亲和度，范围[0,10]，0表示不开启</p>
	DisasterRecoverGroupAffinity *uint64 `json:"DisasterRecoverGroupAffinity,omitnil,omitempty" name:"DisasterRecoverGroupAffinity"`

	// <p>子产品ID枚举值： 开源版：&quot;sp_es_io2&quot;， 基础版：&quot;sp_es_basic&quot;，白金版：&quot;sp_es_platinum&quot;，企业版：&quot;sp_es_enterprise&quot;，CDC白金版：&quot;sp_es_cdc_platinum&quot;，日志增强版：&quot;sp_es_enlogging&quot;，tsearch：&quot;sp_tsearch_io2&quot;，logstash：&quot;sp_es_logstash&quot; ，可以为空，为空的时候后台取LicenseType映射该字段</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>读写分离模式：0-不开启，1-本地读写分离，2-远端读写分离</p>
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`

	// <p>置放群组是否开启异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组开启异步任务的可维护时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>自动扩盘参数列表</p>
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// <p>是否开启kibana公网访问，不传默认开启</p>
	EnableKibanaPublicAccess *string `json:"EnableKibanaPublicAccess,omitnil,omitempty" name:"EnableKibanaPublicAccess"`

	// <p>已有的云监控告警策略 ID</p>
	AlarmPolicyIds []*string `json:"AlarmPolicyIds,omitnil,omitempty" name:"AlarmPolicyIds"`

	// <p>LVM 控制台开关，0/不开，1/显式开启</p>
	EnableLvm *int64 `json:"EnableLvm,omitnil,omitempty" name:"EnableLvm"`
}

type CreateInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>实例版本（支持&quot;5.6.4&quot;、&quot;6.4.3&quot;、&quot;6.8.2&quot;、&quot;7.5.1&quot;、&quot;7.10.1&quot;）</p>
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// <p>私有网络ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>访问密码（密码需8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&amp;^*+=_:;,.?]的特殊符号）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>已废弃请使用NodeInfoList<br>节点数量（2-50个）</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>默认值POSTPAID_BY_HOUR</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>包年包月购买时长（单位由参数TimeUnit决定）</p>
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// <p>自动续费标识<li>RENEW_FLAG_AUTO：自动续费</li><li>RENEW_FLAG_MANUAL：不自动续费，用户手动续费</li>ChargeType为PREPAID时需要设置，如不传递该参数，普通用户默认不自动续费，SVIP用户自动续费</p>
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>已废弃请使用NodeInfoList<br>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>已废弃请使用NodeInfoList<br>节点磁盘类型<li>CLOUD_SSD：SSD云硬盘</li><li>CLOUD_PREMIUM：高性能云硬盘</li><li> CLOUD_HSSD：增强型SSD云硬盘</li><li> CLOUD_BSSD：通用型SSD云硬盘</li>默认值CLOUD_SSD</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>已废弃请使用NodeInfoList<br>节点磁盘容量（单位GB）</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>计费时长单位（ChargeType为PREPAID时需要设置，默认值为“m”，表示月，当前只支持“m”）</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0</p>
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// <p>代金券ID列表（目前仅支持指定一张代金券）</p>
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// <p>已废弃请使用NodeInfoList<br>是否创建专用主节点<li>true：开启专用主节点</li><li>false：不开启专用主节点</li>默认值false</p>
	EnableDedicatedMaster *bool `json:"EnableDedicatedMaster,omitnil,omitempty" name:"EnableDedicatedMaster"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点个数（只支持3个和5个，EnableDedicatedMaster为true时该值必传）</p>
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点类型（EnableDedicatedMaster为true时必传）<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点磁盘大小（单位GB，非必传，若传递则必须为50，暂不支持自定义）</p>
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// <p>集群配置文件中的ClusterName（系统默认配置为实例ID，暂不支持自定义）</p>
	ClusterNameInConf *string `json:"ClusterNameInConf,omitnil,omitempty" name:"ClusterNameInConf"`

	// <p>集群部署方式<li>0：单可用区部署</li><li>1：多可用区部署，北京、上海、上海金融、广州、南京、香港、新加坡、法兰克福（白名单控制）</li>默认为0</p>
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>多可用区部署时可用区的详细信息(DeployMode为1时必传)</p>
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// <p>License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li>默认值platinum</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>节点信息列表， 用于描述集群各类节点的规格信息如节点类型，节点个数，节点规格，磁盘类型，磁盘大小等</p>
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// <p>节点标签信息列表</p>
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li></p>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>场景化模板类型 0：不启用 1：通用 2：日志 3：搜索</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>可视化节点配置</p>
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// <p>创建https集群，默认是http</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>可维护时间段</p>
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// <p>是否开启存算分离</p>
	EnableHybridStorage *bool `json:"EnableHybridStorage,omitnil,omitempty" name:"EnableHybridStorage"`

	// <p>硬盘额外性能</p>
	DiskEnhance *uint64 `json:"DiskEnhance,omitnil,omitempty" name:"DiskEnhance"`

	// <p>是否开启智能巡检</p>
	EnableDiagnose *bool `json:"EnableDiagnose,omitnil,omitempty" name:"EnableDiagnose"`

	// <p>是否开启自动备份</p>
	EnableCosBackup *bool `json:"EnableCosBackup,omitnil,omitempty" name:"EnableCosBackup"`

	// <p>cdcId，使用cdc子网时传递</p>
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`

	// <p>置放群组亲和度，范围[0,10]，0表示不开启</p>
	DisasterRecoverGroupAffinity *uint64 `json:"DisasterRecoverGroupAffinity,omitnil,omitempty" name:"DisasterRecoverGroupAffinity"`

	// <p>子产品ID枚举值： 开源版：&quot;sp_es_io2&quot;， 基础版：&quot;sp_es_basic&quot;，白金版：&quot;sp_es_platinum&quot;，企业版：&quot;sp_es_enterprise&quot;，CDC白金版：&quot;sp_es_cdc_platinum&quot;，日志增强版：&quot;sp_es_enlogging&quot;，tsearch：&quot;sp_tsearch_io2&quot;，logstash：&quot;sp_es_logstash&quot; ，可以为空，为空的时候后台取LicenseType映射该字段</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>读写分离模式：0-不开启，1-本地读写分离，2-远端读写分离</p>
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`

	// <p>置放群组是否开启异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组开启异步任务的可维护时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>自动扩盘参数列表</p>
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// <p>是否开启kibana公网访问，不传默认开启</p>
	EnableKibanaPublicAccess *string `json:"EnableKibanaPublicAccess,omitnil,omitempty" name:"EnableKibanaPublicAccess"`

	// <p>已有的云监控告警策略 ID</p>
	AlarmPolicyIds []*string `json:"AlarmPolicyIds,omitnil,omitempty" name:"AlarmPolicyIds"`

	// <p>LVM 控制台开关，0/不开，1/显式开启</p>
	EnableLvm *int64 `json:"EnableLvm,omitnil,omitempty" name:"EnableLvm"`
}

func (r *CreateInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Zone")
	delete(f, "EsVersion")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "Password")
	delete(f, "InstanceName")
	delete(f, "NodeNum")
	delete(f, "ChargeType")
	delete(f, "ChargePeriod")
	delete(f, "RenewFlag")
	delete(f, "NodeType")
	delete(f, "DiskType")
	delete(f, "DiskSize")
	delete(f, "TimeUnit")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	delete(f, "EnableDedicatedMaster")
	delete(f, "MasterNodeNum")
	delete(f, "MasterNodeType")
	delete(f, "MasterNodeDiskSize")
	delete(f, "ClusterNameInConf")
	delete(f, "DeployMode")
	delete(f, "MultiZoneInfo")
	delete(f, "LicenseType")
	delete(f, "NodeInfoList")
	delete(f, "TagList")
	delete(f, "BasicSecurityType")
	delete(f, "SceneType")
	delete(f, "WebNodeTypeInfo")
	delete(f, "Protocol")
	delete(f, "OperationDuration")
	delete(f, "EnableHybridStorage")
	delete(f, "DiskEnhance")
	delete(f, "EnableDiagnose")
	delete(f, "EnableCosBackup")
	delete(f, "CdcId")
	delete(f, "DisasterRecoverGroupAffinity")
	delete(f, "SubProductCode")
	delete(f, "ReadWriteMode")
	delete(f, "EnableScheduleRecoverGroup")
	delete(f, "EnableScheduleOperationDuration")
	delete(f, "AutoScaleDiskInfoList")
	delete(f, "EnableKibanaPublicAccess")
	delete(f, "AlarmPolicyIds")
	delete(f, "EnableLvm")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceResponseParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>订单号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DealName *string `json:"DealName,omitnil,omitempty" name:"DealName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstanceResponseParams `json:"Response"`
}

func (r *CreateInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogstashInstanceRequestParams struct {
	// 实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 实例版本（支持"6.8.13"、"7.10.1"）
	LogstashVersion *string `json:"LogstashVersion,omitnil,omitempty" name:"LogstashVersion"`

	// 私有网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 节点数量（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>默认值POSTPAID_BY_HOUR
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 包年包月购买时长（单位由参数TimeUnit决定）
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// 计费时长单位（ChargeType为PREPAID时需要设置，默认值为“m”，表示月，当前只支持“m”）
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表（目前仅支持指定一张代金券）
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 自动续费标识<li>RENEW_FLAG_AUTO：自动续费</li><li>RENEW_FLAG_MANUAL：不自动续费，用户手动续费</li>ChargeType为PREPAID时需要设置，如不传递该参数，普通用户默认不自动续费，SVIP用户自动续费
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 节点规格<li>LOGSTASH.S1.SMALL2：1核2G</li><li>LOGSTASH.S1.MEDIUM4：2核4G</li><li>LOGSTASH.S1.MEDIUM8：2核8G</li><li>LOGSTASH.S1.LARGE16：4核16G</li><li>LOGSTASH.S1.2XLARGE32：8核32G</li><li>LOGSTASH.S1.4XLARGE32：16核32G</li><li>LOGSTASH.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点磁盘类型<li>CLOUD_SSD：SSD云硬盘</li><li>CLOUD_PREMIUM：高硬能云硬盘</li>默认值CLOUD_SSD
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 节点磁盘容量（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// License类型<li>oss：开源版</li><li>xpack：xpack版</li>默认值xpack
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// 标签信息列表
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// 可维护时间段
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 多可用区部署时可用区的详细信息
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 部署模式，0：单可用区、1：多可用区
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`
}

type CreateLogstashInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 实例版本（支持"6.8.13"、"7.10.1"）
	LogstashVersion *string `json:"LogstashVersion,omitnil,omitempty" name:"LogstashVersion"`

	// 私有网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 节点数量（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>默认值POSTPAID_BY_HOUR
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 包年包月购买时长（单位由参数TimeUnit决定）
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// 计费时长单位（ChargeType为PREPAID时需要设置，默认值为“m”，表示月，当前只支持“m”）
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表（目前仅支持指定一张代金券）
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 自动续费标识<li>RENEW_FLAG_AUTO：自动续费</li><li>RENEW_FLAG_MANUAL：不自动续费，用户手动续费</li>ChargeType为PREPAID时需要设置，如不传递该参数，普通用户默认不自动续费，SVIP用户自动续费
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 节点规格<li>LOGSTASH.S1.SMALL2：1核2G</li><li>LOGSTASH.S1.MEDIUM4：2核4G</li><li>LOGSTASH.S1.MEDIUM8：2核8G</li><li>LOGSTASH.S1.LARGE16：4核16G</li><li>LOGSTASH.S1.2XLARGE32：8核32G</li><li>LOGSTASH.S1.4XLARGE32：16核32G</li><li>LOGSTASH.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点磁盘类型<li>CLOUD_SSD：SSD云硬盘</li><li>CLOUD_PREMIUM：高硬能云硬盘</li>默认值CLOUD_SSD
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 节点磁盘容量（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// License类型<li>oss：开源版</li><li>xpack：xpack版</li>默认值xpack
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// 标签信息列表
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// 可维护时间段
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 多可用区部署时可用区的详细信息
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 部署模式，0：单可用区、1：多可用区
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`
}

func (r *CreateLogstashInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogstashInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceName")
	delete(f, "Zone")
	delete(f, "LogstashVersion")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "NodeNum")
	delete(f, "ChargeType")
	delete(f, "ChargePeriod")
	delete(f, "TimeUnit")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	delete(f, "RenewFlag")
	delete(f, "NodeType")
	delete(f, "DiskType")
	delete(f, "DiskSize")
	delete(f, "LicenseType")
	delete(f, "TagList")
	delete(f, "OperationDuration")
	delete(f, "MultiZoneInfo")
	delete(f, "DeployMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateLogstashInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateLogstashInstanceResponseParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateLogstashInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateLogstashInstanceResponseParams `json:"Response"`
}

func (r *CreateLogstashInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateLogstashInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessInstanceRequestParams struct {
	// 索引名，需以-AppId结尾
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 私有网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 创建的索引元数据JSON，如mappings、settings
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// 创建索引的空间ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 创建索引的用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 创建索引的密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 创建数据接入
	ServerlessDi *ServerlessDi `json:"ServerlessDi,omitnil,omitempty" name:"ServerlessDi"`

	// 是否自行添加白名单ip
	AutoGetIp *uint64 `json:"AutoGetIp,omitnil,omitempty" name:"AutoGetIp"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// kibana公网白名单
	KibanaWhiteIpList []*string `json:"KibanaWhiteIpList,omitnil,omitempty" name:"KibanaWhiteIpList"`
}

type CreateServerlessInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 索引名，需以-AppId结尾
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 私有网络ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 创建的索引元数据JSON，如mappings、settings
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// 创建索引的空间ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 创建索引的用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 创建索引的密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 创建数据接入
	ServerlessDi *ServerlessDi `json:"ServerlessDi,omitnil,omitempty" name:"ServerlessDi"`

	// 是否自行添加白名单ip
	AutoGetIp *uint64 `json:"AutoGetIp,omitnil,omitempty" name:"AutoGetIp"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// kibana公网白名单
	KibanaWhiteIpList []*string `json:"KibanaWhiteIpList,omitnil,omitempty" name:"KibanaWhiteIpList"`
}

func (r *CreateServerlessInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IndexName")
	delete(f, "Zone")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "IndexMetaJson")
	delete(f, "SpaceId")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "ServerlessDi")
	delete(f, "AutoGetIp")
	delete(f, "TagList")
	delete(f, "KibanaWhiteIpList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateServerlessInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessInstanceResponseParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 订单号
	// 注意：此字段可能返回 null，表示取不到有效值。
	DealName *string `json:"DealName,omitnil,omitempty" name:"DealName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateServerlessInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateServerlessInstanceResponseParams `json:"Response"`
}

func (r *CreateServerlessInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessSpaceUserRequestParams struct {
	// <p>空间的ID</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>创建索引的用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>创建索引的密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>索引权限</p>
	PrivilegeType *int64 `json:"PrivilegeType,omitnil,omitempty" name:"PrivilegeType"`

	// <p>子用户角色类型</p><p>枚举值：</p><ul><li>0： 指定索引 / 部分索引（用户设置）</li><li>1： 所有索引（当前及未来创建的，用户设置）</li></ul>
	RoleType *int64 `json:"RoleType,omitnil,omitempty" name:"RoleType"`

	// <p>索引名称数组</p>
	IndicesScope []*string `json:"IndicesScope,omitnil,omitempty" name:"IndicesScope"`
}

type CreateServerlessSpaceUserRequest struct {
	*tchttp.BaseRequest
	
	// <p>空间的ID</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>创建索引的用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>创建索引的密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>索引权限</p>
	PrivilegeType *int64 `json:"PrivilegeType,omitnil,omitempty" name:"PrivilegeType"`

	// <p>子用户角色类型</p><p>枚举值：</p><ul><li>0： 指定索引 / 部分索引（用户设置）</li><li>1： 所有索引（当前及未来创建的，用户设置）</li></ul>
	RoleType *int64 `json:"RoleType,omitnil,omitempty" name:"RoleType"`

	// <p>索引名称数组</p>
	IndicesScope []*string `json:"IndicesScope,omitnil,omitempty" name:"IndicesScope"`
}

func (r *CreateServerlessSpaceUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessSpaceUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "PrivilegeType")
	delete(f, "RoleType")
	delete(f, "IndicesScope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateServerlessSpaceUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessSpaceUserResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateServerlessSpaceUserResponse struct {
	*tchttp.BaseResponse
	Response *CreateServerlessSpaceUserResponseParams `json:"Response"`
}

func (r *CreateServerlessSpaceUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessSpaceUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessSpaceV2RequestParams struct {
	// vpc信息
	VpcInfo []*VpcInfo `json:"VpcInfo,omitnil,omitempty" name:"VpcInfo"`

	// 索引空间名
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// 空间名称
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 白名单列表
	KibanaWhiteIpList []*string `json:"KibanaWhiteIpList,omitnil,omitempty" name:"KibanaWhiteIpList"`

	// 空间id
	ZoneId *uint64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type CreateServerlessSpaceV2Request struct {
	*tchttp.BaseRequest
	
	// vpc信息
	VpcInfo []*VpcInfo `json:"VpcInfo,omitnil,omitempty" name:"VpcInfo"`

	// 索引空间名
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// 空间名称
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 白名单列表
	KibanaWhiteIpList []*string `json:"KibanaWhiteIpList,omitnil,omitempty" name:"KibanaWhiteIpList"`

	// 空间id
	ZoneId *uint64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

func (r *CreateServerlessSpaceV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessSpaceV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VpcInfo")
	delete(f, "SpaceName")
	delete(f, "Zone")
	delete(f, "KibanaWhiteIpList")
	delete(f, "ZoneId")
	delete(f, "TagList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateServerlessSpaceV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServerlessSpaceV2ResponseParams struct {
	// 空间ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateServerlessSpaceV2Response struct {
	*tchttp.BaseResponse
	Response *CreateServerlessSpaceV2ResponseParams `json:"Response"`
}

func (r *CreateServerlessSpaceV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServerlessSpaceV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CrontabTaskInfo struct {
	// forcemerge任务id
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskId *uint64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 集群地域
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 集群id
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *uint64 `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// forcemerge任务名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 任务类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskType *string `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 任务执行时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskTime *string `json:"TaskTime,omitnil,omitempty" name:"TaskTime"`

	// 执行forcemerge的索引
	// 注意：此字段可能返回 null，表示取不到有效值。
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// 上次执行时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastExecTime *string `json:"LastExecTime,omitnil,omitempty" name:"LastExecTime"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 任务状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskStatus *int64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// 创建任务时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务更新时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 任务详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskDetail *string `json:"TaskDetail,omitnil,omitempty" name:"TaskDetail"`

	// 是否只合并有deleted标记的索引，对应ES _forcemerge API中的only_expunge_deletes参数,默认值false
	// 注意：此字段可能返回 null，表示取不到有效值。
	OnlyExpungeDeletes *bool `json:"OnlyExpungeDeletes,omitnil,omitempty" name:"OnlyExpungeDeletes"`

	// 最大合并Segment数量，对应ES _forcemerge API中的max_num_segments参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxMumSegments *uint64 `json:"MaxMumSegments,omitnil,omitempty" name:"MaxMumSegments"`
}

type DataStreamInfo struct {
	// 自治索引名
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataStreamName *string `json:"DataStreamName,omitnil,omitempty" name:"DataStreamName"`

	// 分片状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsShardComplete *int64 `json:"IsShardComplete,omitnil,omitempty" name:"IsShardComplete"`
}

// Predefined struct for user
type DeleteAutoBackUpStrategyRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 策略名称
	StrategyName []*string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`
}

type DeleteAutoBackUpStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 策略名称
	StrategyName []*string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`
}

func (r *DeleteAutoBackUpStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoBackUpStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StrategyName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAutoBackUpStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAutoBackUpStrategyResponseParams struct {
	// true 成功; false 失败
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAutoBackUpStrategyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAutoBackUpStrategyResponseParams `json:"Response"`
}

func (r *DeleteAutoBackUpStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoBackUpStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteClusterSnapshotRequestParams struct {
	// 集群实例Id，格式：es-xxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 快照仓库名称
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// 集群快照名称
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`
}

type DeleteClusterSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例Id，格式：es-xxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 快照仓库名称
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// 集群快照名称
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`
}

func (r *DeleteClusterSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteClusterSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RepositoryName")
	delete(f, "SnapshotName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteClusterSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteClusterSnapshotResponseParams struct {
	// 集群id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteClusterSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *DeleteClusterSnapshotResponseParams `json:"Response"`
}

func (r *DeleteClusterSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteClusterSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIndexRequestParams struct {
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>删除的索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>删除的索引名</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>后备索引名</p>
	BackingIndexName *string `json:"BackingIndexName,omitnil,omitempty" name:"BackingIndexName"`

	// <p>索引生命阶段</p>
	IndexPhrase *string `json:"IndexPhrase,omitnil,omitempty" name:"IndexPhrase"`

	// <p>索引列表</p>
	IndexNames []*string `json:"IndexNames,omitnil,omitempty" name:"IndexNames"`
}

type DeleteIndexRequest struct {
	*tchttp.BaseRequest
	
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>删除的索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>删除的索引名</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>后备索引名</p>
	BackingIndexName *string `json:"BackingIndexName,omitnil,omitempty" name:"BackingIndexName"`

	// <p>索引生命阶段</p>
	IndexPhrase *string `json:"IndexPhrase,omitnil,omitempty" name:"IndexPhrase"`

	// <p>索引列表</p>
	IndexNames []*string `json:"IndexNames,omitnil,omitempty" name:"IndexNames"`
}

func (r *DeleteIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "IndexType")
	delete(f, "IndexName")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "BackingIndexName")
	delete(f, "IndexPhrase")
	delete(f, "IndexNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteIndexResponseParams struct {
	// <p>索引数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>成功数量</p>
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// <p>失败数量</p>
	FailedCount *int64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// <p>无</p>
	Results []*BatchIndexResult `json:"Results,omitnil,omitempty" name:"Results"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteIndexResponse struct {
	*tchttp.BaseResponse
	Response *DeleteIndexResponseParams `json:"Response"`
}

func (r *DeleteIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteInstanceRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>回收站锁定设置，true时不可手动销毁，到预设时间后自动销毁</p><p>默认值：false</p>
	LockEnabled *bool `json:"LockEnabled,omitnil,omitempty" name:"LockEnabled"`

	// <p>放入回收站的锁定时间</p><p>取值范围：[1, 7]</p><p>单位：天</p><p>默认值：1</p>
	LockDuration *int64 `json:"LockDuration,omitnil,omitempty" name:"LockDuration"`
}

type DeleteInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>回收站锁定设置，true时不可手动销毁，到预设时间后自动销毁</p><p>默认值：false</p>
	LockEnabled *bool `json:"LockEnabled,omitnil,omitempty" name:"LockEnabled"`

	// <p>放入回收站的锁定时间</p><p>取值范围：[1, 7]</p><p>单位：天</p><p>默认值：1</p>
	LockDuration *int64 `json:"LockDuration,omitnil,omitempty" name:"LockDuration"`
}

func (r *DeleteInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LockEnabled")
	delete(f, "LockDuration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteInstanceResponseParams `json:"Response"`
}

func (r *DeleteInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogstashInstanceRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DeleteLogstashInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DeleteLogstashInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogstashInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLogstashInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogstashInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLogstashInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLogstashInstanceResponseParams `json:"Response"`
}

func (r *DeleteLogstashInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogstashInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogstashPipelinesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

type DeleteLogstashPipelinesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

func (r *DeleteLogstashPipelinesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogstashPipelinesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "PipelineIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteLogstashPipelinesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteLogstashPipelinesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteLogstashPipelinesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteLogstashPipelinesResponseParams `json:"Response"`
}

func (r *DeleteLogstashPipelinesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteLogstashPipelinesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteServerlessInstanceRequestParams struct {
	// serverless实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DeleteServerlessInstanceRequest struct {
	*tchttp.BaseRequest
	
	// serverless实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DeleteServerlessInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteServerlessInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteServerlessInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteServerlessInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteServerlessInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteServerlessInstanceResponseParams `json:"Response"`
}

func (r *DeleteServerlessInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteServerlessInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteServerlessSpaceUserRequestParams struct {
	// 空间的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 创建索引的用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`
}

type DeleteServerlessSpaceUserRequest struct {
	*tchttp.BaseRequest
	
	// 空间的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 创建索引的用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`
}

func (r *DeleteServerlessSpaceUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteServerlessSpaceUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Username")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteServerlessSpaceUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteServerlessSpaceUserResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteServerlessSpaceUserResponse struct {
	*tchttp.BaseResponse
	Response *DeleteServerlessSpaceUserResponseParams `json:"Response"`
}

func (r *DeleteServerlessSpaceUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteServerlessSpaceUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoBackUpStrategyRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeAutoBackUpStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeAutoBackUpStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoBackUpStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoBackUpStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoBackUpStrategyResponseParams struct {
	// 策略信息
	CosBackupList []*CosBackup `json:"CosBackupList,omitnil,omitempty" name:"CosBackupList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoBackUpStrategyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoBackUpStrategyResponseParams `json:"Response"`
}

func (r *DescribeAutoBackUpStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoBackUpStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScaleDiskInfoRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeAutoScaleDiskInfoRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeAutoScaleDiskInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScaleDiskInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoScaleDiskInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScaleDiskInfoResponseParams struct {
	// 自动扩盘参数列表
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// 0 修改中; 1 正常
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoScaleDiskInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoScaleDiskInfoResponseParams `json:"Response"`
}

func (r *DescribeAutoScaleDiskInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScaleDiskInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterDiskRangeRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeClusterDiskRangeRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeClusterDiskRangeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterDiskRangeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterDiskRangeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterDiskRangeResponseParams struct {
	// 节点磁盘大小上下限
	NodeTypeDiskSizeRangeList []*NodeTypeDiskSizeRange `json:"NodeTypeDiskSizeRangeList,omitnil,omitempty" name:"NodeTypeDiskSizeRangeList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterDiskRangeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterDiskRangeResponseParams `json:"Response"`
}

func (r *DescribeClusterDiskRangeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterDiskRangeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterSnapshotRequestParams struct {
	// 集群实例Id，格式：es-xxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 快照仓库名称
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// 集群快照名称
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`
}

type DescribeClusterSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例Id，格式：es-xxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 快照仓库名称
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// 集群快照名称
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`
}

func (r *DescribeClusterSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RepositoryName")
	delete(f, "SnapshotName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeClusterSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeClusterSnapshotResponseParams struct {
	// 集群实例Id，格式：es-xxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 快照备份详情列表
	Snapshots []*Snapshots `json:"Snapshots,omitnil,omitempty" name:"Snapshots"`

	// 快照仓库名称
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeClusterSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *DescribeClusterSnapshotResponseParams `json:"Response"`
}

func (r *DescribeClusterSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeClusterSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosBackupStrategyViewsRequestParams struct {
	// <p>集群实例ID</p>
	InstanceId []*string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeCosBackupStrategyViewsRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群实例ID</p>
	InstanceId []*string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeCosBackupStrategyViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosBackupStrategyViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCosBackupStrategyViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosBackupStrategyViewsResponseParams struct {
	// <p>自动备份策略列表</p>
	CosBackupList []*CosBackup `json:"CosBackupList,omitnil,omitempty" name:"CosBackupList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCosBackupStrategyViewsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCosBackupStrategyViewsResponseParams `json:"Response"`
}

func (r *DescribeCosBackupStrategyViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosBackupStrategyViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDiagnoseRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 报告日期，格式20210301
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 报告返回份数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDiagnoseRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 报告日期，格式20210301
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 报告返回份数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDiagnoseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDiagnoseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Date")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDiagnoseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDiagnoseResponseParams struct {
	// 诊断报告个数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 诊断报告列表
	DiagnoseResults []*DiagnoseResult `json:"DiagnoseResults,omitnil,omitempty" name:"DiagnoseResults"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDiagnoseResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDiagnoseResponseParams `json:"Response"`
}

func (r *DescribeDiagnoseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDiagnoseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsInstanceEventListsRequestParams struct {
	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 集群id，非必填，查询集群相关的事件
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 查询的类型，包括：硬件异常、用户变更和智能运维等，默认查询所有。1：硬件异常；2：用户变更；3：智能运维
	EventTypes []*int64 `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// 事件状态
	EventStatus []*int64 `json:"EventStatus,omitnil,omitempty" name:"EventStatus"`
}

type DescribeEsInstanceEventListsRequest struct {
	*tchttp.BaseRequest
	
	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 集群id，非必填，查询集群相关的事件
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 查询的类型，包括：硬件异常、用户变更和智能运维等，默认查询所有。1：硬件异常；2：用户变更；3：智能运维
	EventTypes []*int64 `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// 事件状态
	EventStatus []*int64 `json:"EventStatus,omitnil,omitempty" name:"EventStatus"`
}

func (r *DescribeEsInstanceEventListsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsInstanceEventListsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceIds")
	delete(f, "EventTypes")
	delete(f, "EventStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEsInstanceEventListsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEsInstanceEventListsResponseParams struct {
	// 事件中心记录总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 事件中心记录信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	EventDataInfoList []*EventDataInfoOverview `json:"EventDataInfoList,omitnil,omitempty" name:"EventDataInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEsInstanceEventListsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEsInstanceEventListsResponseParams `json:"Response"`
}

func (r *DescribeEsInstanceEventListsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEsInstanceEventListsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventDataDetailRequestParams struct {
	// ES集群Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 事件类型,1：硬件异常；2：用户变更；3：智能运维
	EventType *int64 `json:"EventType,omitnil,omitempty" name:"EventType"`

	// 异常事件任务id
	EventTaskId *int64 `json:"EventTaskId,omitnil,omitempty" name:"EventTaskId"`
}

type DescribeEventDataDetailRequest struct {
	*tchttp.BaseRequest
	
	// ES集群Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 事件类型,1：硬件异常；2：用户变更；3：智能运维
	EventType *int64 `json:"EventType,omitnil,omitempty" name:"EventType"`

	// 异常事件任务id
	EventTaskId *int64 `json:"EventTaskId,omitnil,omitempty" name:"EventTaskId"`
}

func (r *DescribeEventDataDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventDataDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EventType")
	delete(f, "EventTaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventDataDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventDataDetailResponseParams struct {
	// 异常事件详情
	EventDataDetail *EventDataDetail `json:"EventDataDetail,omitnil,omitempty" name:"EventDataDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventDataDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventDataDetailResponseParams `json:"Response"`
}

func (r *DescribeEventDataDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventDataDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventInfoListRequestParams struct {

}

type DescribeEventInfoListRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeEventInfoListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventInfoListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventInfoListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventInfoListResponseParams struct {
	// <p>事件类型详情</p>
	EventTypeInfoList []*EventTypeInfo `json:"EventTypeInfoList,omitnil,omitempty" name:"EventTypeInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventInfoListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventInfoListResponseParams `json:"Response"`
}

func (r *DescribeEventInfoListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventInfoListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForceMergeTaskRequestParams struct {
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页页数
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页展示记录条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeForceMergeTaskRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页页数
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页展示记录条数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeForceMergeTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForceMergeTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeForceMergeTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeForceMergeTaskResponseParams struct {
	// 新增的forcemerge任务列表
	// Uin
	CrontabTaskInfo []*CrontabTaskInfo `json:"CrontabTaskInfo,omitnil,omitempty" name:"CrontabTaskInfo"`

	// 记录总条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeForceMergeTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeForceMergeTaskResponseParams `json:"Response"`
}

func (r *DescribeForceMergeTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeForceMergeTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexListRequestParams struct {
	// <p>索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>索引名，若填空则获取所有索引</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>分页起始位置</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>一页展示数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段，支持索引名：IndexName、索引存储量：IndexStorage、索引创建时间：IndexCreateTime</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>过滤索引状态</p>
	IndexStatusList []*string `json:"IndexStatusList,omitnil,omitempty" name:"IndexStatusList"`

	// <p>排序顺序，支持asc、desc，默认为desc 数据格式&quot;asc&quot;,&quot;desc&quot;</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>索引名称过滤列表。仅返回列表中指定的索引，常用于事件中心跳转时筛选受影响的索引；不填返回全部索引。单次最多支持100个索引名称。</p>
	FilterIndexNames []*string `json:"FilterIndexNames,omitnil,omitempty" name:"FilterIndexNames"`
}

type DescribeIndexListRequest struct {
	*tchttp.BaseRequest
	
	// <p>索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>索引名，若填空则获取所有索引</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>分页起始位置</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>一页展示数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段，支持索引名：IndexName、索引存储量：IndexStorage、索引创建时间：IndexCreateTime</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>过滤索引状态</p>
	IndexStatusList []*string `json:"IndexStatusList,omitnil,omitempty" name:"IndexStatusList"`

	// <p>排序顺序，支持asc、desc，默认为desc 数据格式&quot;asc&quot;,&quot;desc&quot;</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>索引名称过滤列表。仅返回列表中指定的索引，常用于事件中心跳转时筛选受影响的索引；不填返回全部索引。单次最多支持100个索引名称。</p>
	FilterIndexNames []*string `json:"FilterIndexNames,omitnil,omitempty" name:"FilterIndexNames"`
}

func (r *DescribeIndexListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IndexType")
	delete(f, "InstanceId")
	delete(f, "IndexName")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderBy")
	delete(f, "IndexStatusList")
	delete(f, "Order")
	delete(f, "FilterIndexNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIndexListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexListResponseParams struct {
	// <p>索引元数据字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexMetaFields []*IndexMetaField `json:"IndexMetaFields,omitnil,omitempty" name:"IndexMetaFields"`

	// <p>查询总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIndexListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIndexListResponseParams `json:"Response"`
}

func (r *DescribeIndexListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexMetaRequestParams struct {
	// ES集群ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 索引类型。auto：自治索引；normal：普通索引
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// 索引名，若填空则获取所有索引
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 集群访问用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 集群访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type DescribeIndexMetaRequest struct {
	*tchttp.BaseRequest
	
	// ES集群ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 索引类型。auto：自治索引；normal：普通索引
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// 索引名，若填空则获取所有索引
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 集群访问用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 集群访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

func (r *DescribeIndexMetaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexMetaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "IndexType")
	delete(f, "IndexName")
	delete(f, "Username")
	delete(f, "Password")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIndexMetaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexMetaResponseParams struct {
	// 索引元数据字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexMetaField *IndexMetaField `json:"IndexMetaField,omitnil,omitempty" name:"IndexMetaField"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIndexMetaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIndexMetaResponseParams `json:"Response"`
}

func (r *DescribeIndexMetaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexMetaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceLogsRequestParams struct {
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型，默认值为1
	// <li>1, 主日志</li>
	// <li>2, 搜索慢日志</li>
	// <li>3, 索引慢日志</li>
	// <li>4, GC日志</li>
	LogType *uint64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 搜索词，支持LUCENE语法，如 level:WARN、ip:1.1.1.1、message:test-index等
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// 日志开始时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志结束时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值, 默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值为100，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 时间排序方式，默认值为0
	// <li>0, 降序</li>
	// <li>1, 升序</li>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// 日志级别
	LogLevels []*string `json:"LogLevels,omitnil,omitempty" name:"LogLevels"`

	// 节点ID
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// 慢日志索引名
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 慢日志索引分片
	ShardId *string `json:"ShardId,omitnil,omitempty" name:"ShardId"`

	// 慢日志查询耗时
	QueryCost *uint64 `json:"QueryCost,omitnil,omitempty" name:"QueryCost"`
}

type DescribeInstanceLogsRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型，默认值为1
	// <li>1, 主日志</li>
	// <li>2, 搜索慢日志</li>
	// <li>3, 索引慢日志</li>
	// <li>4, GC日志</li>
	LogType *uint64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 搜索词，支持LUCENE语法，如 level:WARN、ip:1.1.1.1、message:test-index等
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// 日志开始时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志结束时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值, 默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值为100，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 时间排序方式，默认值为0
	// <li>0, 降序</li>
	// <li>1, 升序</li>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// 日志级别
	LogLevels []*string `json:"LogLevels,omitnil,omitempty" name:"LogLevels"`

	// 节点ID
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// 慢日志索引名
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 慢日志索引分片
	ShardId *string `json:"ShardId,omitnil,omitempty" name:"ShardId"`

	// 慢日志查询耗时
	QueryCost *uint64 `json:"QueryCost,omitnil,omitempty" name:"QueryCost"`
}

func (r *DescribeInstanceLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LogType")
	delete(f, "SearchKey")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderByType")
	delete(f, "LogLevels")
	delete(f, "NodeIds")
	delete(f, "IndexName")
	delete(f, "ShardId")
	delete(f, "QueryCost")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceLogsResponseParams struct {
	// 返回的日志条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 日志详细信息列表
	InstanceLogList []*InstanceLog `json:"InstanceLogList,omitnil,omitempty" name:"InstanceLogList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceLogsResponseParams `json:"Response"`
}

func (r *DescribeInstanceLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceOperationsRequestParams struct {
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeInstanceOperationsRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeInstanceOperationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceOperationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceOperationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceOperationsResponseParams struct {
	// 操作记录总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 操作记录
	Operations []*Operation `json:"Operations,omitnil,omitempty" name:"Operations"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceOperationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceOperationsResponseParams `json:"Response"`
}

func (r *DescribeInstanceOperationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceOperationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInstancePluginInfo struct {
	// 插件名
	PluginName *string `json:"PluginName,omitnil,omitempty" name:"PluginName"`

	// 插件版本
	PluginVersion *string `json:"PluginVersion,omitnil,omitempty" name:"PluginVersion"`

	// 插件描述
	PluginDesc *string `json:"PluginDesc,omitnil,omitempty" name:"PluginDesc"`

	// 插件状态：-2 已卸载 -1 卸载中 0 安装中 1 已安装
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 插件是否可卸载
	Removable *bool `json:"Removable,omitnil,omitempty" name:"Removable"`

	// 0：系统插件
	PluginType *int64 `json:"PluginType,omitnil,omitempty" name:"PluginType"`

	// 插件变更时间
	PluginUpdateTime *string `json:"PluginUpdateTime,omitnil,omitempty" name:"PluginUpdateTime"`
}

// Predefined struct for user
type DescribeInstancePluginListRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页起始值, 默认值0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段<li>1：插件名 pluginName</li>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 排序方式<li>0：升序 asc</li><li>1：降序 desc</li>
	OrderByType *string `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// 0：系统插件
	PluginType *int64 `json:"PluginType,omitnil,omitempty" name:"PluginType"`
}

type DescribeInstancePluginListRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页起始值, 默认值0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值10
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段<li>1：插件名 pluginName</li>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 排序方式<li>0：升序 asc</li><li>1：降序 desc</li>
	OrderByType *string `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// 0：系统插件
	PluginType *int64 `json:"PluginType,omitnil,omitempty" name:"PluginType"`
}

func (r *DescribeInstancePluginListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstancePluginListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderBy")
	delete(f, "OrderByType")
	delete(f, "PluginType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstancePluginListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancePluginListResponseParams struct {
	// 返回的插件个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 插件信息列表
	PluginList []*DescribeInstancePluginInfo `json:"PluginList,omitnil,omitempty" name:"PluginList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstancePluginListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstancePluginListResponseParams `json:"Response"`
}

func (r *DescribeInstancePluginListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstancePluginListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesRequestParams struct {
	// <p>集群实例所属可用区，不传则默认所有可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>集群实例ID列表</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>集群实例名称列表</p>
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// <p>分页起始值, 默认值0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小，默认值20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段<li>1：实例ID</li><li>2：实例名称</li><li>3：可用区</li><li>4：创建时间</li>若orderByKey未传递则按创建时间降序排序</p>
	OrderByKey *uint64 `json:"OrderByKey,omitnil,omitempty" name:"OrderByKey"`

	// <p>排序方式<li>0：升序</li><li>1：降序</li>若传递了orderByKey未传递orderByType, 则默认升序</p>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// <p>节点标签信息列表</p>
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>私有网络vip列表</p>
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// <p>集群节点IP列表</p>
	NodeIps []*string `json:"NodeIps,omitnil,omitempty" name:"NodeIps"`

	// <p>可用区列表</p>
	ZoneList []*string `json:"ZoneList,omitnil,omitempty" name:"ZoneList"`

	// <p>健康状态筛列表:0表示绿色，1表示黄色，2表示红色,-1表示未知</p>
	HealthStatus []*int64 `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>Vpc列表 筛选项</p>
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// <p>cdc集群id</p>
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`
}

type DescribeInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群实例所属可用区，不传则默认所有可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>集群实例ID列表</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>集群实例名称列表</p>
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// <p>分页起始值, 默认值0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小，默认值20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段<li>1：实例ID</li><li>2：实例名称</li><li>3：可用区</li><li>4：创建时间</li>若orderByKey未传递则按创建时间降序排序</p>
	OrderByKey *uint64 `json:"OrderByKey,omitnil,omitempty" name:"OrderByKey"`

	// <p>排序方式<li>0：升序</li><li>1：降序</li>若传递了orderByKey未传递orderByType, 则默认升序</p>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// <p>节点标签信息列表</p>
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>私有网络vip列表</p>
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`

	// <p>集群节点IP列表</p>
	NodeIps []*string `json:"NodeIps,omitnil,omitempty" name:"NodeIps"`

	// <p>可用区列表</p>
	ZoneList []*string `json:"ZoneList,omitnil,omitempty" name:"ZoneList"`

	// <p>健康状态筛列表:0表示绿色，1表示黄色，2表示红色,-1表示未知</p>
	HealthStatus []*int64 `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>Vpc列表 筛选项</p>
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// <p>cdc集群id</p>
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`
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
	delete(f, "Zone")
	delete(f, "InstanceIds")
	delete(f, "InstanceNames")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderByKey")
	delete(f, "OrderByType")
	delete(f, "TagList")
	delete(f, "IpList")
	delete(f, "NodeIps")
	delete(f, "ZoneList")
	delete(f, "HealthStatus")
	delete(f, "VpcIds")
	delete(f, "CdcId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesResponseParams struct {
	// <p>返回的实例个数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>实例详细信息列表</p>
	InstanceList []*InstanceInfo `json:"InstanceList,omitnil,omitempty" name:"InstanceList"`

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
type DescribeLogstashInstanceLogsRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型，默认值为1
	// <li>1, 主日志</li>
	// <li>2, 慢日志</li>
	// <li>3, GC日志</li>
	LogType *uint64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 搜索词，支持LUCENE语法，如 level:WARN、ip:1.1.1.1、message:test-index等
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// 日志开始时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志结束时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值, 默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值为100，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 时间排序方式，默认值为0
	// <li>0, 降序</li>
	// <li>1, 升序</li>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`
}

type DescribeLogstashInstanceLogsRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志类型，默认值为1
	// <li>1, 主日志</li>
	// <li>2, 慢日志</li>
	// <li>3, GC日志</li>
	LogType *uint64 `json:"LogType,omitnil,omitempty" name:"LogType"`

	// 搜索词，支持LUCENE语法，如 level:WARN、ip:1.1.1.1、message:test-index等
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// 日志开始时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 日志结束时间，格式为YYYY-MM-DD HH:MM:SS, 如2019-01-22 20:15:53
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值, 默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值为100，最大值100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 时间排序方式，默认值为0
	// <li>0, 降序</li>
	// <li>1, 升序</li>
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`
}

func (r *DescribeLogstashInstanceLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstanceLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LogType")
	delete(f, "SearchKey")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderByType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogstashInstanceLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashInstanceLogsResponseParams struct {
	// 返回的日志条数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 日志详细信息列表
	InstanceLogList []*InstanceLog `json:"InstanceLogList,omitnil,omitempty" name:"InstanceLogList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogstashInstanceLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogstashInstanceLogsResponseParams `json:"Response"`
}

func (r *DescribeLogstashInstanceLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstanceLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashInstanceOperationsRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeLogstashInstanceOperationsRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 起始时间, e.g. "2019-03-07 16:30:39"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间, e.g. "2019-03-30 20:18:03"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页起始值
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeLogstashInstanceOperationsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstanceOperationsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogstashInstanceOperationsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashInstanceOperationsResponseParams struct {
	// 操作记录总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 操作记录
	Operations []*Operation `json:"Operations,omitnil,omitempty" name:"Operations"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogstashInstanceOperationsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogstashInstanceOperationsResponseParams `json:"Response"`
}

func (r *DescribeLogstashInstanceOperationsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstanceOperationsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashInstancesRequestParams struct {
	// 实例所属可用区，不传则默认所有可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 实例ID列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 实例名称列表
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// 分页起始值, 默认值0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段<li>1：实例ID</li><li>2：实例名称</li><li>3：可用区</li><li>4：创建时间</li>若orderKey未传递则按创建时间降序排序
	OrderByKey *uint64 `json:"OrderByKey,omitnil,omitempty" name:"OrderByKey"`

	// 排序方式<li>0：升序</li><li>1：降序</li>若传递了orderByKey未传递orderByType, 则默认升序
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// VpcId 筛选项
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// 标签信息列表
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type DescribeLogstashInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 实例所属可用区，不传则默认所有可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 实例ID列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 实例名称列表
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// 分页起始值, 默认值0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页大小，默认值20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段<li>1：实例ID</li><li>2：实例名称</li><li>3：可用区</li><li>4：创建时间</li>若orderKey未传递则按创建时间降序排序
	OrderByKey *uint64 `json:"OrderByKey,omitnil,omitempty" name:"OrderByKey"`

	// 排序方式<li>0：升序</li><li>1：降序</li>若传递了orderByKey未传递orderByType, 则默认升序
	OrderByType *uint64 `json:"OrderByType,omitnil,omitempty" name:"OrderByType"`

	// VpcId 筛选项
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// 标签信息列表
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

func (r *DescribeLogstashInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Zone")
	delete(f, "InstanceIds")
	delete(f, "InstanceNames")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderByKey")
	delete(f, "OrderByType")
	delete(f, "VpcIds")
	delete(f, "TagList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogstashInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashInstancesResponseParams struct {
	// 返回的实例个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 实例详细信息列表
	InstanceList []*LogstashInstanceInfo `json:"InstanceList,omitnil,omitempty" name:"InstanceList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogstashInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogstashInstancesResponseParams `json:"Response"`
}

func (r *DescribeLogstashInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashPipelinesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeLogstashPipelinesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeLogstashPipelinesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashPipelinesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogstashPipelinesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashPipelinesResponseParams struct {
	// 管道总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 管道列表
	LogstashPipelineList []*LogstashPipelineInfo `json:"LogstashPipelineList,omitnil,omitempty" name:"LogstashPipelineList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogstashPipelinesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogstashPipelinesResponseParams `json:"Response"`
}

func (r *DescribeLogstashPipelinesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashPipelinesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashViewsRequestParams struct {
	// longstash集群ID
	LogstashInstanceId *string `json:"LogstashInstanceId,omitnil,omitempty" name:"LogstashInstanceId"`
}

type DescribeLogstashViewsRequest struct {
	*tchttp.BaseRequest
	
	// longstash集群ID
	LogstashInstanceId *string `json:"LogstashInstanceId,omitnil,omitempty" name:"LogstashInstanceId"`
}

func (r *DescribeLogstashViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "LogstashInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLogstashViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLogstashViewsResponseParams struct {
	// Logstash节点维度视图
	NodesView []*LogstashNodeView `json:"NodesView,omitnil,omitempty" name:"NodesView"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLogstashViewsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLogstashViewsResponseParams `json:"Response"`
}

func (r *DescribeLogstashViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLogstashViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegionsRequestParams struct {

}

type DescribeRegionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRegionsResponseParams struct {
	// 地域总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 地域详细信息
	RegionSet []*RegionsData `json:"RegionSet,omitnil,omitempty" name:"RegionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRegionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRegionsResponseParams `json:"Response"`
}

func (r *DescribeRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRequestInstancePolicyRequestParams struct {
	// <p>集群id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeRequestInstancePolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeRequestInstancePolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRequestInstancePolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRequestInstancePolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRequestInstancePolicyResponseParams struct {
	// <p>GET路径可请求的命令合集</p>
	GetPaths []*string `json:"GetPaths,omitnil,omitempty" name:"GetPaths"`

	// <p>POST路径可请求的命令合集</p>
	PostPaths []*string `json:"PostPaths,omitnil,omitempty" name:"PostPaths"`

	// <p>PUT路径可请求的命令合集</p>
	PutPaths []*string `json:"PutPaths,omitnil,omitempty" name:"PutPaths"`

	// <p>是否是默认的参数</p>
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// <p>变更时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>变更人</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRequestInstancePolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRequestInstancePolicyResponseParams `json:"Response"`
}

func (r *DescribeRequestInstancePolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRequestInstancePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessInstancesRequestParams struct {
	// 索引集群ID
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 索引名
	IndexNames []*string `json:"IndexNames,omitnil,omitempty" name:"IndexNames"`

	// 分页起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 一页展示数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持索引名：IndexName、索引存储量：IndexStorage、索引创建时间：IndexCreateTime
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 过滤索引状态
	IndexStatusList []*string `json:"IndexStatusList,omitnil,omitempty" name:"IndexStatusList"`

	// 排序顺序，支持asc、desc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 索引空间ID列表
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// 数据链路数据源类型
	DiSourceTypes []*string `json:"DiSourceTypes,omitnil,omitempty" name:"DiSourceTypes"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type DescribeServerlessInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 索引集群ID
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 索引名
	IndexNames []*string `json:"IndexNames,omitnil,omitempty" name:"IndexNames"`

	// 分页起始位置
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 一页展示数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 排序字段，支持索引名：IndexName、索引存储量：IndexStorage、索引创建时间：IndexCreateTime
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 过滤索引状态
	IndexStatusList []*string `json:"IndexStatusList,omitnil,omitempty" name:"IndexStatusList"`

	// 排序顺序，支持asc、desc，默认为desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 索引空间ID列表
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// 数据链路数据源类型
	DiSourceTypes []*string `json:"DiSourceTypes,omitnil,omitempty" name:"DiSourceTypes"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

func (r *DescribeServerlessInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	delete(f, "IndexNames")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderBy")
	delete(f, "IndexStatusList")
	delete(f, "Order")
	delete(f, "SpaceIds")
	delete(f, "DiSourceTypes")
	delete(f, "TagList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServerlessInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessInstancesResponseParams struct {
	// 索引元数据字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexMetaFields []*ServerlessIndexMetaField `json:"IndexMetaFields,omitnil,omitempty" name:"IndexMetaFields"`

	// 查询总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServerlessInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServerlessInstancesResponseParams `json:"Response"`
}

func (r *DescribeServerlessInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessMetricsRequestParams struct {
	// space空间id
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// index索引id
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// 指标类型，暂时只支持Storage(存储大小),AllMetric(所有存储指标：索引流量、存储大小、文档数量、读请求和写请求)
	MetricType []*string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// 时间长度类型DurationType(1: 3小时, 2: 昨天1天,3: 今日0点到现在)
	DurationType *int64 `json:"DurationType,omitnil,omitempty" name:"DurationType"`

	// 索引数据
	BatchIndexList []*string `json:"BatchIndexList,omitnil,omitempty" name:"BatchIndexList"`
}

type DescribeServerlessMetricsRequest struct {
	*tchttp.BaseRequest
	
	// space空间id
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// index索引id
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// 指标类型，暂时只支持Storage(存储大小),AllMetric(所有存储指标：索引流量、存储大小、文档数量、读请求和写请求)
	MetricType []*string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// 时间长度类型DurationType(1: 3小时, 2: 昨天1天,3: 今日0点到现在)
	DurationType *int64 `json:"DurationType,omitnil,omitempty" name:"DurationType"`

	// 索引数据
	BatchIndexList []*string `json:"BatchIndexList,omitnil,omitempty" name:"BatchIndexList"`
}

func (r *DescribeServerlessMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "IndexId")
	delete(f, "MetricType")
	delete(f, "DurationType")
	delete(f, "BatchIndexList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServerlessMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessMetricsResponseParams struct {
	// storage指标值，单位byte
	Storage *float64 `json:"Storage,omitnil,omitempty" name:"Storage"`

	// IndexTraffic指标值，单位byte
	IndexTraffic *float64 `json:"IndexTraffic,omitnil,omitempty" name:"IndexTraffic"`

	// 读请求数，单位次数
	ReadReqTimes *int64 `json:"ReadReqTimes,omitnil,omitempty" name:"ReadReqTimes"`

	// 写请求数，单位次数
	WriteReqTimes *int64 `json:"WriteReqTimes,omitnil,omitempty" name:"WriteReqTimes"`

	// 文档数量，单位个数
	DocCount *int64 `json:"DocCount,omitnil,omitempty" name:"DocCount"`

	// 指标数据数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricMapList []*MetricMapByIndexId `json:"MetricMapList,omitnil,omitempty" name:"MetricMapList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServerlessMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServerlessMetricsResponseParams `json:"Response"`
}

func (r *DescribeServerlessMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessSpaceUserRequestParams struct {
	// 空间的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 游标
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 用户名列表过滤
	UserNames []*string `json:"UserNames,omitnil,omitempty" name:"UserNames"`

	// 用户类型
	UserTypes []*int64 `json:"UserTypes,omitnil,omitempty" name:"UserTypes"`

	// 权限类型
	PrivilegeTypes []*int64 `json:"PrivilegeTypes,omitnil,omitempty" name:"PrivilegeTypes"`
}

type DescribeServerlessSpaceUserRequest struct {
	*tchttp.BaseRequest
	
	// 空间的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 游标
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 用户名列表过滤
	UserNames []*string `json:"UserNames,omitnil,omitempty" name:"UserNames"`

	// 用户类型
	UserTypes []*int64 `json:"UserTypes,omitnil,omitempty" name:"UserTypes"`

	// 权限类型
	PrivilegeTypes []*int64 `json:"PrivilegeTypes,omitnil,omitempty" name:"PrivilegeTypes"`
}

func (r *DescribeServerlessSpaceUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessSpaceUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "UserNames")
	delete(f, "UserTypes")
	delete(f, "PrivilegeTypes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServerlessSpaceUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessSpaceUserResponseParams struct {
	// 用户数组
	ServerlessSpaceUsers []*ServerlessSpaceUser `json:"ServerlessSpaceUsers,omitnil,omitempty" name:"ServerlessSpaceUsers"`

	// 用户总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServerlessSpaceUserResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServerlessSpaceUserResponseParams `json:"Response"`
}

func (r *DescribeServerlessSpaceUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessSpaceUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessSpacesRequestParams struct {
	// 过滤的空间ID
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// 过滤的空间名
	SpaceNames []*string `json:"SpaceNames,omitnil,omitempty" name:"SpaceNames"`

	// 排序顺序，支持升序asc、降序desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段，支持空间创建时间SpaceCreateTime
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// vpcId信息数组
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// 分页起始
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

type DescribeServerlessSpacesRequest struct {
	*tchttp.BaseRequest
	
	// 过滤的空间ID
	SpaceIds []*string `json:"SpaceIds,omitnil,omitempty" name:"SpaceIds"`

	// 过滤的空间名
	SpaceNames []*string `json:"SpaceNames,omitnil,omitempty" name:"SpaceNames"`

	// 排序顺序，支持升序asc、降序desc
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 排序字段，支持空间创建时间SpaceCreateTime
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// vpcId信息数组
	VpcIds []*string `json:"VpcIds,omitnil,omitempty" name:"VpcIds"`

	// 分页起始
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`
}

func (r *DescribeServerlessSpacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessSpacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceIds")
	delete(f, "SpaceNames")
	delete(f, "Order")
	delete(f, "OrderBy")
	delete(f, "VpcIds")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "TagList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeServerlessSpacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeServerlessSpacesResponseParams struct {
	// 查询总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Serverless空间信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServerlessSpaces []*ServerlessSpace `json:"ServerlessSpaces,omitnil,omitempty" name:"ServerlessSpaces"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeServerlessSpacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeServerlessSpacesResponseParams `json:"Response"`
}

func (r *DescribeServerlessSpacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeServerlessSpacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSnapshotViewsRequestParams struct {
	// <p>集群实例ID</p>
	InstanceId []*string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照状态，IN_PROGRESS,SUCCESS,FAILED,PARTIAL</p>
	State []*string `json:"State,omitnil,omitempty" name:"State"`

	// <p>创建方式: true(手动备份); false(自动备份); 空字符串表示全部</p>
	UserBackUp *string `json:"UserBackUp,omitnil,omitempty" name:"UserBackUp"`

	// <p>时间范围, 最近多少天, 0表示查询所有时间范围</p>
	Duration *uint64 `json:"Duration,omitnil,omitempty" name:"Duration"`
}

type DescribeSnapshotViewsRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群实例ID</p>
	InstanceId []*string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>快照状态，IN_PROGRESS,SUCCESS,FAILED,PARTIAL</p>
	State []*string `json:"State,omitnil,omitempty" name:"State"`

	// <p>创建方式: true(手动备份); false(自动备份); 空字符串表示全部</p>
	UserBackUp *string `json:"UserBackUp,omitnil,omitempty" name:"UserBackUp"`

	// <p>时间范围, 最近多少天, 0表示查询所有时间范围</p>
	Duration *uint64 `json:"Duration,omitnil,omitempty" name:"Duration"`
}

func (r *DescribeSnapshotViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSnapshotViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "State")
	delete(f, "UserBackUp")
	delete(f, "Duration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSnapshotViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSnapshotViewsResponseParams struct {
	// <p>快照信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Snapshots []*Snapshots `json:"Snapshots,omitnil,omitempty" name:"Snapshots"`

	// <p>集群快照获取失败信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedMsgs []*string `json:"FailedMsgs,omitnil,omitempty" name:"FailedMsgs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSnapshotViewsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSnapshotViewsResponseParams `json:"Response"`
}

func (r *DescribeSnapshotViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSnapshotViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpaceKibanaToolsRequestParams struct {
	// space的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

type DescribeSpaceKibanaToolsRequest struct {
	*tchttp.BaseRequest
	
	// space的ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`
}

func (r *DescribeSpaceKibanaToolsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpaceKibanaToolsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSpaceKibanaToolsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpaceKibanaToolsResponseParams struct {
	// 该token用于登录内嵌kibana
	KibanaToken *string `json:"KibanaToken,omitnil,omitempty" name:"KibanaToken"`

	// token的过期时间
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSpaceKibanaToolsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSpaceKibanaToolsResponseParams `json:"Response"`
}

func (r *DescribeSpaceKibanaToolsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpaceKibanaToolsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUpgradeRequestParams struct {
	// <p>需要升级的实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeUpgradeRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要升级的实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeUpgradeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUpgradeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUpgradeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUpgradeResponseParams struct {
	// <p>可以升级到的大版本</p>
	EsVersions []*string `json:"EsVersions,omitnil,omitempty" name:"EsVersions"`

	// <p>可以升级到的商业特性</p>
	EsLicenses []*string `json:"EsLicenses,omitnil,omitempty" name:"EsLicenses"`

	// <p>可以升级到的子产品</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsSubProducts []*string `json:"EsSubProducts,omitnil,omitempty" name:"EsSubProducts"`

	// <p>可以升级到的商业特性</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsRealLicenses []*string `json:"EsRealLicenses,omitnil,omitempty" name:"EsRealLicenses"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUpgradeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUpgradeResponseParams `json:"Response"`
}

func (r *DescribeUpgradeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUpgradeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserCosSnapshotListRequestParams struct {
	// <p>cos桶名</p>
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// <p>bucket 桶下的备份路径</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>云上集群迁移集群名</p>
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// <p>es 集群仓库</p>
	PaasEsRepository *string `json:"PaasEsRepository,omitnil,omitempty" name:"PaasEsRepository"`
}

type DescribeUserCosSnapshotListRequest struct {
	*tchttp.BaseRequest
	
	// <p>cos桶名</p>
	CosBucket *string `json:"CosBucket,omitnil,omitempty" name:"CosBucket"`

	// <p>bucket 桶下的备份路径</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>云上集群迁移集群名</p>
	ClusterInstanceId *string `json:"ClusterInstanceId,omitnil,omitempty" name:"ClusterInstanceId"`

	// <p>es 集群仓库</p>
	PaasEsRepository *string `json:"PaasEsRepository,omitnil,omitempty" name:"PaasEsRepository"`
}

func (r *DescribeUserCosSnapshotListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserCosSnapshotListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CosBucket")
	delete(f, "BasePath")
	delete(f, "ClusterInstanceId")
	delete(f, "PaasEsRepository")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserCosSnapshotListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserCosSnapshotListResponseParams struct {
	// <p>cos 快照信息列表</p>
	CosSnapshotInfoList []*CosSnapShotInfo `json:"CosSnapshotInfoList,omitnil,omitempty" name:"CosSnapshotInfoList"`

	// <p>cos 快照数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserCosSnapshotListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserCosSnapshotListResponseParams `json:"Response"`
}

func (r *DescribeUserCosSnapshotListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserCosSnapshotListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeViewsRequestParams struct {
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeViewsRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeViewsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeViewsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeViewsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeViewsResponseParams struct {
	// 集群维度视图
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterView *ClusterView `json:"ClusterView,omitnil,omitempty" name:"ClusterView"`

	// 节点维度视图
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodesView []*NodeView `json:"NodesView,omitnil,omitempty" name:"NodesView"`

	// Kibana维度视图
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanasView []*KibanaView `json:"KibanasView,omitnil,omitempty" name:"KibanasView"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeViewsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeViewsResponseParams `json:"Response"`
}

func (r *DescribeViewsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeViewsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DiData struct {
	// 数据接入id
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiId *string `json:"DiId,omitnil,omitempty" name:"DiId"`

	// 数据接入创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 数据接入状态，0处理中，1正常，-2删除中，-3已删除
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// cvm数据源信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiDataSourceCvm *DiDataSourceCvm `json:"DiDataSourceCvm,omitnil,omitempty" name:"DiDataSourceCvm"`

	// tke数据源信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiDataSourceTke *DiDataSourceTke `json:"DiDataSourceTke,omitnil,omitempty" name:"DiDataSourceTke"`

	// serverless目的端信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiDataSinkServerless *DiDataSinkServerless `json:"DiDataSinkServerless,omitnil,omitempty" name:"DiDataSinkServerless"`

	// 数据接入类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiDataSourceType *string `json:"DiDataSourceType,omitnil,omitempty" name:"DiDataSourceType"`
}

type DiDataSinkServerless struct {
	// serverless实例id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`
}

type DiDataSourceCvm struct {
	// vpc id
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 采集路径列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogPaths []*string `json:"LogPaths,omitnil,omitempty" name:"LogPaths"`

	// cvm实例信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	CvmInstances []*DiDataSourceCvmInstance `json:"CvmInstances,omitnil,omitempty" name:"CvmInstances"`

	// 采集器id
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectorId *string `json:"CollectorId,omitnil,omitempty" name:"CollectorId"`
}

type DiDataSourceCvmInstance struct {
	// cvm实例id
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// vpc id
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 错误信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

type DiDataSourceTke struct {
	// vpc id
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// tke实例id
	// 注意：此字段可能返回 null，表示取不到有效值。
	TkeId *string `json:"TkeId,omitnil,omitempty" name:"TkeId"`

	// 采集器id
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectorId *string `json:"CollectorId,omitnil,omitempty" name:"CollectorId"`

	// 采集源名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectorName *string `json:"CollectorName,omitnil,omitempty" name:"CollectorName"`

	// 采集器类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectorType *string `json:"CollectorType,omitnil,omitempty" name:"CollectorType"`

	// 采集器版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectorVersion *string `json:"CollectorVersion,omitnil,omitempty" name:"CollectorVersion"`

	// tke包含的命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeNamespaces []*string `json:"IncludeNamespaces,omitnil,omitempty" name:"IncludeNamespaces"`

	// tke不包含的命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludeNamespaces []*string `json:"ExcludeNamespaces,omitnil,omitempty" name:"ExcludeNamespaces"`

	// tke pod标签名
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodLabelKeys []*string `json:"PodLabelKeys,omitnil,omitempty" name:"PodLabelKeys"`

	// tke pod标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	PodLabelValues []*string `json:"PodLabelValues,omitnil,omitempty" name:"PodLabelValues"`

	// tke容器名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ContainerName *string `json:"ContainerName,omitnil,omitempty" name:"ContainerName"`

	// tke采集器beat配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigContent *string `json:"ConfigContent,omitnil,omitempty" name:"ConfigContent"`

	// /
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`

	// TKE 日志采集路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	InputPath *string `json:"InputPath,omitnil,omitempty" name:"InputPath"`
}

type DiSinkServerless struct {
	// serverless实例ID
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`
}

type DiSourceCvm struct {
	// <p>数据源所属vpc id，创建后不允许修改</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>cvm列表</p>
	CvmIds []*string `json:"CvmIds,omitnil,omitempty" name:"CvmIds"`

	// <p>采集路径列表，支持通配符</p>
	LogPaths []*string `json:"LogPaths,omitnil,omitempty" name:"LogPaths"`
}

type DiSourceTke struct {
	// <p>数据源所属vpc id，创建后不允许修改</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>tke实例id，创建后不允许修改</p>
	TkeId *string `json:"TkeId,omitnil,omitempty" name:"TkeId"`

	// <p>tke包含的命名空间</p>
	IncludeNamespaces []*string `json:"IncludeNamespaces,omitnil,omitempty" name:"IncludeNamespaces"`

	// <p>tke不包含的命名空间</p>
	ExcludeNamespaces []*string `json:"ExcludeNamespaces,omitnil,omitempty" name:"ExcludeNamespaces"`

	// <p>tke容器名称</p>
	ContainerName *string `json:"ContainerName,omitnil,omitempty" name:"ContainerName"`

	// <p>tke日志内容过滤</p>
	LogFilters *string `json:"LogFilters,omitnil,omitempty" name:"LogFilters"`

	// <p>tke beats配置项</p>
	ConfigContent *string `json:"ConfigContent,omitnil,omitempty" name:"ConfigContent"`

	// <p>tke pod标签</p>
	PodLabel []*DiSourceTkePodLabel `json:"PodLabel,omitnil,omitempty" name:"PodLabel"`

	// <p>/</p>
	InputType *string `json:"InputType,omitnil,omitempty" name:"InputType"`

	// <p>tke 日志采集路径</p>
	InputPath *string `json:"InputPath,omitnil,omitempty" name:"InputPath"`
}

type DiSourceTkePodLabel struct {
	// 标签key
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签value
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type DiagnoseInstanceRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要触发的诊断项
	DiagnoseJobs []*string `json:"DiagnoseJobs,omitnil,omitempty" name:"DiagnoseJobs"`

	// 需要诊断的索引，支持通配符
	DiagnoseIndices *string `json:"DiagnoseIndices,omitnil,omitempty" name:"DiagnoseIndices"`
}

type DiagnoseInstanceRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要触发的诊断项
	DiagnoseJobs []*string `json:"DiagnoseJobs,omitnil,omitempty" name:"DiagnoseJobs"`

	// 需要诊断的索引，支持通配符
	DiagnoseIndices *string `json:"DiagnoseIndices,omitnil,omitempty" name:"DiagnoseIndices"`
}

func (r *DiagnoseInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DiagnoseInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "DiagnoseJobs")
	delete(f, "DiagnoseIndices")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DiagnoseInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DiagnoseInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DiagnoseInstanceResponse struct {
	*tchttp.BaseResponse
	Response *DiagnoseInstanceResponseParams `json:"Response"`
}

func (r *DiagnoseInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DiagnoseInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DiagnoseJobMeta struct {
	// 智能运维诊断项英文名
	JobName *string `json:"JobName,omitnil,omitempty" name:"JobName"`

	// 智能运维诊断项中文名
	JobZhName *string `json:"JobZhName,omitnil,omitempty" name:"JobZhName"`

	// 智能运维诊断项描述
	JobDescription *string `json:"JobDescription,omitnil,omitempty" name:"JobDescription"`
}

type DiagnoseJobResult struct {
	// 诊断项名
	JobName *string `json:"JobName,omitnil,omitempty" name:"JobName"`

	// 诊断项状态：-2失败，-1待重试，0运行中，1成功
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 诊断项得分
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 诊断摘要
	Summary *string `json:"Summary,omitnil,omitempty" name:"Summary"`

	// 诊断建议
	Advise *string `json:"Advise,omitnil,omitempty" name:"Advise"`

	// 诊断详情
	Detail *string `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 诊断指标详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetricDetails []*MetricDetail `json:"MetricDetails,omitnil,omitempty" name:"MetricDetails"`

	// 诊断日志详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogDetails []*LogDetail `json:"LogDetails,omitnil,omitempty" name:"LogDetails"`

	// 诊断配置详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	SettingDetails []*SettingDetail `json:"SettingDetails,omitnil,omitempty" name:"SettingDetails"`
}

type DiagnoseResult struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 诊断报告ID
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// 诊断触发时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 诊断是否完成
	Completed *bool `json:"Completed,omitnil,omitempty" name:"Completed"`

	// 诊断总得分
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 诊断类型，2 定时诊断，3 客户手动触发诊断
	JobType *int64 `json:"JobType,omitnil,omitempty" name:"JobType"`

	// 诊断参数，如诊断时间，诊断索引等
	JobParam *JobParam `json:"JobParam,omitnil,omitempty" name:"JobParam"`

	// 诊断项结果列表
	JobResults []*DiagnoseJobResult `json:"JobResults,omitnil,omitempty" name:"JobResults"`
}

type DictInfo struct {
	// 词典键值
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 词典名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 词典大小，单位B
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`
}

type Dimension struct {
	// 智能运维指标维度Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 智能运维指标维度值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type DiskCountRange struct {
	// 云盘块数下限
	Min *uint64 `json:"Min,omitnil,omitempty" name:"Min"`

	// 云盘块数上限
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`
}

type DiskSizeRange struct {
	// 最小值
	Min *uint64 `json:"Min,omitnil,omitempty" name:"Min"`

	// 小刻度值
	Sml *uint64 `json:"Sml,omitnil,omitempty" name:"Sml"`

	// 中刻度值
	Med *uint64 `json:"Med,omitnil,omitempty" name:"Med"`

	// 最大值
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`

	// 磁盘块数最小值
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskCountMin *uint64 `json:"DiskCountMin,omitnil,omitempty" name:"DiskCountMin"`

	// 磁盘块数最大值
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskCountMax *uint64 `json:"DiskCountMax,omitnil,omitempty" name:"DiskCountMax"`
}

type EnableScheduleOperationDuration struct {
	// 支持开启异步任务的日期
	// 注意：此字段可能返回 null，表示取不到有效值。
	Periods []*string `json:"Periods,omitnil,omitempty" name:"Periods"`

	// 支持开启异步的开始时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeStart *string `json:"TimeStart,omitnil,omitempty" name:"TimeStart"`

	// 支持开启异步的结束时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// 支持开启异步的时区
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type EsAcl struct {
	// kibana访问黑名单
	BlackIpList []*string `json:"BlackIpList,omitnil,omitempty" name:"BlackIpList"`

	// kibana访问白名单
	WhiteIpList []*string `json:"WhiteIpList,omitnil,omitempty" name:"WhiteIpList"`
}

type EsConfigSetInfo struct {
	// 配置组类型，如ldap,ad等
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// "{\"order\":0,\"url\":\"ldap://10.0.1.72:389\",\"bind_dn\":\"cn=admin,dc=tencent,dc=com\",\"user_search.base_dn\":\"dc=tencent,dc=com\",\"user_search.filter\":\"(cn={0})\",\"group_search.base_dn\":\"dc=tencent,dc=com\"}"
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`
}

type EsDictionaryInfo struct {
	// 启用词词典列表
	MainDict []*DictInfo `json:"MainDict,omitnil,omitempty" name:"MainDict"`

	// 停用词词典列表
	Stopwords []*DictInfo `json:"Stopwords,omitnil,omitempty" name:"Stopwords"`

	// QQ分词词典列表
	QQDict []*DictInfo `json:"QQDict,omitnil,omitempty" name:"QQDict"`

	// 同义词词典列表
	Synonym []*DictInfo `json:"Synonym,omitnil,omitempty" name:"Synonym"`

	// 更新词典类型
	UpdateType *string `json:"UpdateType,omitnil,omitempty" name:"UpdateType"`

	// ansj启用词词典列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnsjMain []*DictInfo `json:"AnsjMain,omitnil,omitempty" name:"AnsjMain"`

	// ansj停用词词典列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnsjStop []*DictInfo `json:"AnsjStop,omitnil,omitempty" name:"AnsjStop"`

	// ansj歧义词库列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnsjAmbiguity []*DictInfo `json:"AnsjAmbiguity,omitnil,omitempty" name:"AnsjAmbiguity"`

	// ansj同义词词典列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	AnsjSynonyms []*DictInfo `json:"AnsjSynonyms,omitnil,omitempty" name:"AnsjSynonyms"`
}

type EsPublicAcl struct {
	// 访问黑名单
	BlackIpList []*string `json:"BlackIpList,omitnil,omitempty" name:"BlackIpList"`

	// 访问白名单
	WhiteIpList []*string `json:"WhiteIpList,omitnil,omitempty" name:"WhiteIpList"`
}

type EventDataDetail struct {
	// <p>事件名称</p>
	EventName *string `json:"EventName,omitnil,omitempty" name:"EventName"`

	// <p>事件重要程度;0: 一般  1: 重要</p>
	EventImportance *int64 `json:"EventImportance,omitnil,omitempty" name:"EventImportance"`

	// <p>事件内容</p>
	EventContent *string `json:"EventContent,omitnil,omitempty" name:"EventContent"`

	// <p>ES集群id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>集群名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>节点Id</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>节点类型</p>
	NodeRole *string `json:"NodeRole,omitnil,omitempty" name:"NodeRole"`

	// <p>事件状态,0:待处理，1:处理中，2:处理完成</p>
	EventStatus *int64 `json:"EventStatus,omitnil,omitempty" name:"EventStatus"`

	// <p>事件类型;1：硬件异常；2：用户变更；3：智能运维</p>
	EventType *int64 `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>事件任务id</p>
	EventTaskId *int64 `json:"EventTaskId,omitnil,omitempty" name:"EventTaskId"`

	// <p>节点隔离状态，0:未隔离；1:已隔离</p>
	EventIsolationStatus *int64 `json:"EventIsolationStatus,omitnil,omitempty" name:"EventIsolationStatus"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>子事件异常类型</p>
	SubEventType *int64 `json:"SubEventType,omitnil,omitempty" name:"SubEventType"`

	// <p>cvm维修任务Id</p>
	CvmRepairId *string `json:"CvmRepairId,omitnil,omitempty" name:"CvmRepairId"`

	// <p>处理类型</p>
	ProcessType *string `json:"ProcessType,omitnil,omitempty" name:"ProcessType"`

	// <p>子事件名称</p>
	SubEventName *string `json:"SubEventName,omitnil,omitempty" name:"SubEventName"`
}

type EventDataInfoOverview struct {
	// <p>1：硬件异常；2：用户变更；3：智能运维</p>
	EventType *int64 `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>事件任务Id</p>
	EventTaskId *int64 `json:"EventTaskId,omitnil,omitempty" name:"EventTaskId"`

	// <p>事件名称</p>
	EventName *string `json:"EventName,omitnil,omitempty" name:"EventName"`

	// <p>事件重要程度;0: 一般  1: 重要</p>
	EventImportance *int64 `json:"EventImportance,omitnil,omitempty" name:"EventImportance"`

	// <p>事件内容</p>
	EventContent *string `json:"EventContent,omitnil,omitempty" name:"EventContent"`

	// <p>ES集群Id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>集群名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>ES集群节点id</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>节点类型</p>
	NodeRole *string `json:"NodeRole,omitnil,omitempty" name:"NodeRole"`

	// <p>事件状态：0:待处理，1:处理中，2:处理完成</p>
	EventStatus *int64 `json:"EventStatus,omitnil,omitempty" name:"EventStatus"`

	// <p>事件发生时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>事件结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>子事件类型</p>
	SubEventType *int64 `json:"SubEventType,omitnil,omitempty" name:"SubEventType"`

	// <p>子事件名称</p>
	SubEventName *string `json:"SubEventName,omitnil,omitempty" name:"SubEventName"`

	// <p>事件范围</p><p>枚举值：</p><ul><li>0： 实例级</li><li>1： 账号级</li></ul>
	EventScope *uint64 `json:"EventScope,omitnil,omitempty" name:"EventScope"`

	// <p>展开详情</p>
	ExpandDetail *string `json:"ExpandDetail,omitnil,omitempty" name:"ExpandDetail"`
}

type EventTypeInfo struct {
	// <p>事件类型</p>
	EventType *int64 `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>事件名称</p>
	EventTypeName *string `json:"EventTypeName,omitnil,omitempty" name:"EventTypeName"`
}

// Predefined struct for user
type ExportIpTraceLogRequestParams struct {
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>起始偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>访问IP</p>
	RemoteIp []*string `json:"RemoteIp,omitnil,omitempty" name:"RemoteIp"`

	// <p>Request/Response 请求/返回, 非必填</p>
	TraceType []*string `json:"TraceType,omitnil,omitempty" name:"TraceType"`

	// <p>Public/Private 公网访问/内网访问, 非必填</p>
	NetType []*string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>POST/GET/PUT/DELETE/HEAD/OPTIONS/PATCH/CONNECT/TRACE/CONNECT等, 非必填</p>
	ReqTypeOrRspStatus []*string `json:"ReqTypeOrRspStatus,omitnil,omitempty" name:"ReqTypeOrRspStatus"`

	// <p>关键字模糊查询，支持Lucene Query String</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>uri搜索</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>集群节点IP</p>
	NodeIp []*string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

type ExportIpTraceLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>起始偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>访问IP</p>
	RemoteIp []*string `json:"RemoteIp,omitnil,omitempty" name:"RemoteIp"`

	// <p>Request/Response 请求/返回, 非必填</p>
	TraceType []*string `json:"TraceType,omitnil,omitempty" name:"TraceType"`

	// <p>Public/Private 公网访问/内网访问, 非必填</p>
	NetType []*string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>POST/GET/PUT/DELETE/HEAD/OPTIONS/PATCH/CONNECT/TRACE/CONNECT等, 非必填</p>
	ReqTypeOrRspStatus []*string `json:"ReqTypeOrRspStatus,omitnil,omitempty" name:"ReqTypeOrRspStatus"`

	// <p>关键字模糊查询，支持Lucene Query String</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>uri搜索</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>集群节点IP</p>
	NodeIp []*string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

func (r *ExportIpTraceLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportIpTraceLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "RemoteIp")
	delete(f, "TraceType")
	delete(f, "NetType")
	delete(f, "ReqTypeOrRspStatus")
	delete(f, "SearchKey")
	delete(f, "Uri")
	delete(f, "NodeIp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportIpTraceLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportIpTraceLogResponseParams struct {
	// <p>IP时间列表</p>
	IpTraceList []*IpTimePair `json:"IpTraceList,omitnil,omitempty" name:"IpTraceList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportIpTraceLogResponse struct {
	*tchttp.BaseResponse
	Response *ExportIpTraceLogResponseParams `json:"Response"`
}

func (r *ExportIpTraceLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportIpTraceLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Failures struct {
	// 备份失败的索引名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Index *string `json:"Index,omitnil,omitempty" name:"Index"`

	// 快照失败的分片号
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShardId *int64 `json:"ShardId,omitnil,omitempty" name:"ShardId"`

	// 快照失败的原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 快照失败的状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type FamilyResourceStat struct {
	// <p>机型族，如 &quot;SA5&quot;</p>
	InsFamily *string `json:"InsFamily,omitnil,omitempty" name:"InsFamily"`

	// <p>CVM资源是否有货</p>
	CvmAvailable *bool `json:"CvmAvailable,omitnil,omitempty" name:"CvmAvailable"`

	// <p>系统盘资源是否有货</p>
	SysDiskAvailable *bool `json:"SysDiskAvailable,omitnil,omitempty" name:"SysDiskAvailable"`

	// <p>该盘型数据盘资源是否有货</p>
	DiskAvailable *bool `json:"DiskAvailable,omitnil,omitempty" name:"DiskAvailable"`

	// <p>三类资源是否全部有货(可直接购买)</p>
	Purchasable *bool `json:"Purchasable,omitnil,omitempty" name:"Purchasable"`

	// <p>缺少的资源，取值 CVM/SYSDISK/DISK；为空表示不缺</p>
	MissingResources []*string `json:"MissingResources,omitnil,omitempty" name:"MissingResources"`
}

// Predefined struct for user
type GetDiagnoseSettingsRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type GetDiagnoseSettingsRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *GetDiagnoseSettingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDiagnoseSettingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDiagnoseSettingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDiagnoseSettingsResponseParams struct {
	// 智能运维诊断项和元信息
	DiagnoseJobMetas []*DiagnoseJobMeta `json:"DiagnoseJobMetas,omitnil,omitempty" name:"DiagnoseJobMetas"`

	// 0：开启智能运维；-1：关闭智能运维
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 智能运维每天定时巡检时间
	CronTime *string `json:"CronTime,omitnil,omitempty" name:"CronTime"`

	// 智能运维当天已手动触发诊断次数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 智能运维每天最大可手动触发次数
	MaxCount *int64 `json:"MaxCount,omitnil,omitempty" name:"MaxCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDiagnoseSettingsResponse struct {
	*tchttp.BaseResponse
	Response *GetDiagnoseSettingsResponseParams `json:"Response"`
}

func (r *GetDiagnoseSettingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDiagnoseSettingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetIpTraceStatusRequestParams struct {
	// <p>集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type GetIpTraceStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *GetIpTraceStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetIpTraceStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetIpTraceStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetIpTraceStatusResponseParams struct {
	// <p>是否开启IP溯源</p>
	OpenIpTrace *bool `json:"OpenIpTrace,omitnil,omitempty" name:"OpenIpTrace"`

	// <p>IP溯源开启持续时间，单位：秒</p>
	DurationTime *int64 `json:"DurationTime,omitnil,omitempty" name:"DurationTime"`

	// <p>IP溯源配置</p>
	IpTraceConfig *IpTraceConfig `json:"IpTraceConfig,omitnil,omitempty" name:"IpTraceConfig"`

	// <p>上次执行时间</p>
	LastStartTime *string `json:"LastStartTime,omitnil,omitempty" name:"LastStartTime"`

	// <p>上次关闭时间</p>
	LastEndTime *string `json:"LastEndTime,omitnil,omitempty" name:"LastEndTime"`

	// <p>是否过滤Kibana节点IP</p>
	FilterKibanaIp *bool `json:"FilterKibanaIp,omitnil,omitempty" name:"FilterKibanaIp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetIpTraceStatusResponse struct {
	*tchttp.BaseResponse
	Response *GetIpTraceStatusResponseParams `json:"Response"`
}

func (r *GetIpTraceStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetIpTraceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRequestTargetNodeTypesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type GetRequestTargetNodeTypesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *GetRequestTargetNodeTypesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRequestTargetNodeTypesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRequestTargetNodeTypesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRequestTargetNodeTypesResponseParams struct {
	// 接收请求的目标节点类型列表
	TargetNodeTypes []*string `json:"TargetNodeTypes,omitnil,omitempty" name:"TargetNodeTypes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRequestTargetNodeTypesResponse struct {
	*tchttp.BaseResponse
	Response *GetRequestTargetNodeTypesResponseParams `json:"Response"`
}

func (r *GetRequestTargetNodeTypesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRequestTargetNodeTypesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GpuInfo struct {
	// Gpu块数
	GpuCount *int64 `json:"GpuCount,omitnil,omitempty" name:"GpuCount"`

	// Gpu类型
	GpuType *string `json:"GpuType,omitnil,omitempty" name:"GpuType"`
}

type GrayBatch struct {
	// <p>灰度批次</p>
	BatchIndex *int64 `json:"BatchIndex,omitnil,omitempty" name:"BatchIndex"`

	// <p>节点灰度状态</p>
	Nodes []*GrayNodeState `json:"Nodes,omitnil,omitempty" name:"Nodes"`
}

type GrayNodeState struct {
	// <p>节点ID</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>节点灰度状态</p><p>枚举值：</p><ul><li>todo： 待开始</li><li>running： 进行中</li><li>done： 已完成</li><li>failed： 失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type GrayUpgradeOperation struct {
	// <p>灰度升级流程状态</p><p>枚举值：</p><ul><li>rolling： 滚动中</li><li>waiting_decision： 待决策</li><li>rolling_back： 回滚中</li><li>succeeded： 已成功</li><li>rolled_back： 已回滚</li><li>failed： 失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>灰度流程当前节点可执行动作</p><p>枚举值：</p><ul><li>continue： 继续</li><li>replace： 下线并补扩恢复</li><li>pause： 暂停</li></ul>
	AvailableActions []*string `json:"AvailableActions,omitnil,omitempty" name:"AvailableActions"`

	// <p>灰度批次详情</p>
	Batches []*GrayBatch `json:"Batches,omitnil,omitempty" name:"Batches"`
}

type IndexMetaField struct {
	// <p>索引类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>索引名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>索引元数据JSON</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// <p>索引状态</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStatus *string `json:"IndexStatus,omitnil,omitempty" name:"IndexStatus"`

	// <p>索引存储大小，单位Byte</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStorage *int64 `json:"IndexStorage,omitnil,omitempty" name:"IndexStorage"`

	// <p>索引创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexCreateTime *string `json:"IndexCreateTime,omitnil,omitempty" name:"IndexCreateTime"`

	// <p>后备索引</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackingIndices []*BackingIndexMetaField `json:"BackingIndices,omitnil,omitempty" name:"BackingIndices"`

	// <p>索引所属集群ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>索引所属集群名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>索引所属集群版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterVersion *string `json:"ClusterVersion,omitnil,omitempty" name:"ClusterVersion"`

	// <p>索引生命周期字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexPolicyField *IndexPolicyField `json:"IndexPolicyField,omitnil,omitempty" name:"IndexPolicyField"`

	// <p>索引自治字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexOptionsField *IndexOptionsField `json:"IndexOptionsField,omitnil,omitempty" name:"IndexOptionsField"`

	// <p>索引配置字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexSettingsField *IndexSettingsField `json:"IndexSettingsField,omitnil,omitempty" name:"IndexSettingsField"`

	// <p>索引别名字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexAliasesField []*string `json:"IndexAliasesField,omitnil,omitempty" name:"IndexAliasesField"`

	// <p>索引所属集群APP ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>索引文档数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexDocs *uint64 `json:"IndexDocs,omitnil,omitempty" name:"IndexDocs"`

	// <p>当前字段数</p>
	FieldCount *int64 `json:"FieldCount,omitnil,omitempty" name:"FieldCount"`

	// <p>当前上限</p>
	FieldLimit *int64 `json:"FieldLimit,omitnil,omitempty" name:"FieldLimit"`

	// <p>使用率</p>
	FieldUsageRatio *string `json:"FieldUsageRatio,omitnil,omitempty" name:"FieldUsageRatio"`

	// <p>占用分片数</p>
	OccupiedShards *int64 `json:"OccupiedShards,omitnil,omitempty" name:"OccupiedShards"`

	// <p>索引开启状态</p>
	IndexOpenStatus *string `json:"IndexOpenStatus,omitnil,omitempty" name:"IndexOpenStatus"`

	// <p>索引字段数硬上限</p>
	FieldLimitHardCap *int64 `json:"FieldLimitHardCap,omitnil,omitempty" name:"FieldLimitHardCap"`

	// <p>上限可调整最小值</p>
	FieldLimitMin *int64 `json:"FieldLimitMin,omitnil,omitempty" name:"FieldLimitMin"`

	// <p>剩余调整次数</p>
	FieldAutoAdjustRemaining *int64 `json:"FieldAutoAdjustRemaining,omitnil,omitempty" name:"FieldAutoAdjustRemaining"`
}

type IndexOptionsField struct {
	// <p>过期时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireMaxAge *string `json:"ExpireMaxAge,omitnil,omitempty" name:"ExpireMaxAge"`

	// <p>过期大小</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireMaxSize *string `json:"ExpireMaxSize,omitnil,omitempty" name:"ExpireMaxSize"`

	// <p>滚动周期</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RolloverMaxAge *string `json:"RolloverMaxAge,omitnil,omitempty" name:"RolloverMaxAge"`

	// <p>是否开启动态滚动</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RolloverDynamic *string `json:"RolloverDynamic,omitnil,omitempty" name:"RolloverDynamic"`

	// <p>是否开启动态分片</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShardNumDynamic *string `json:"ShardNumDynamic,omitnil,omitempty" name:"ShardNumDynamic"`

	// <p>时间分区字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimestampField *string `json:"TimestampField,omitnil,omitempty" name:"TimestampField"`

	// <p>写入模式</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WriteMode *string `json:"WriteMode,omitnil,omitempty" name:"WriteMode"`

	// <p>是否开启完全卸载</p><p>枚举值：</p><ul><li>true： 开启完全卸载</li><li>false： 关闭完全卸载</li></ul>
	FullOffloadedEnable *string `json:"FullOffloadedEnable,omitnil,omitempty" name:"FullOffloadedEnable"`

	// <p>完全卸载生命周期</p>
	FullOffloadedMaxAge *string `json:"FullOffloadedMaxAge,omitnil,omitempty" name:"FullOffloadedMaxAge"`

	// <p>完全卸载后备索引取回后生命周期</p>
	FullOffloadedRetrieveMaxAge *string `json:"FullOffloadedRetrieveMaxAge,omitnil,omitempty" name:"FullOffloadedRetrieveMaxAge"`
}

type IndexPolicyField struct {
	// 是否开启warm阶段
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmEnable *string `json:"WarmEnable,omitnil,omitempty" name:"WarmEnable"`

	// warm阶段转入时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmMinAge *string `json:"WarmMinAge,omitnil,omitempty" name:"WarmMinAge"`

	// 是否开启cold阶段
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdEnable *string `json:"ColdEnable,omitnil,omitempty" name:"ColdEnable"`

	// cold阶段转入时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdMinAge *string `json:"ColdMinAge,omitnil,omitempty" name:"ColdMinAge"`

	// 是否开启frozen阶段
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenEnable *string `json:"FrozenEnable,omitnil,omitempty" name:"FrozenEnable"`

	// frozen阶段转入时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenMinAge *string `json:"FrozenMinAge,omitnil,omitempty" name:"FrozenMinAge"`

	// /
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdAction *string `json:"ColdAction,omitnil,omitempty" name:"ColdAction"`
}

type IndexSettingsField struct {
	// <p>索引主分片数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NumberOfShards *string `json:"NumberOfShards,omitnil,omitempty" name:"NumberOfShards"`

	// <p>索引副本分片数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NumberOfReplicas *string `json:"NumberOfReplicas,omitnil,omitempty" name:"NumberOfReplicas"`

	// <p>索引刷新频率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RefreshInterval *string `json:"RefreshInterval,omitnil,omitempty" name:"RefreshInterval"`

	// <p>动态字段识别开关</p>
	Dynamic *string `json:"Dynamic,omitnil,omitempty" name:"Dynamic"`

	// <p>索引字段数上限</p>
	TotalFieldsLimit *string `json:"TotalFieldsLimit,omitnil,omitempty" name:"TotalFieldsLimit"`
}

// Predefined struct for user
type InquirePriceRenewInstanceRequestParams struct {
	// 集群实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type InquirePriceRenewInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *InquirePriceRenewInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InquirePriceRenewInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "InquirePriceRenewInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type InquirePriceRenewInstanceResponseParams struct {
	// 刊例价，即集群原始价格
	OriginalPrice *float64 `json:"OriginalPrice,omitnil,omitempty" name:"OriginalPrice"`

	// 折后价
	DiscountPrice *float64 `json:"DiscountPrice,omitnil,omitempty" name:"DiscountPrice"`

	// 折扣，如65折
	Discount *float64 `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 货币，如CNY代表人民币
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type InquirePriceRenewInstanceResponse struct {
	*tchttp.BaseResponse
	Response *InquirePriceRenewInstanceResponseParams `json:"Response"`
}

func (r *InquirePriceRenewInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InquirePriceRenewInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type InstallInstanceModelRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 客户上传到cos的模型地址，单次请求限制一个。cos文件为压缩文件，格式包括：zip、tgz和tar.gz
	UsrCosModelUrlList []*string `json:"UsrCosModelUrlList,omitnil,omitempty" name:"UsrCosModelUrlList"`

	// 客户指定安装的模型名称，可为空，默认为模型文件名
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// 模型使用的任务类型，包括：fill_mask, ner, question_answering, text_classification, text_embedding, text_expansion, text_similarity和zero_shot_classification，默认为text_embedding
	TaskTypes []*string `json:"TaskTypes,omitnil,omitempty" name:"TaskTypes"`

	// HuggingFace模型名称
	HuggingFaceModelNames []*string `json:"HuggingFaceModelNames,omitnil,omitempty" name:"HuggingFaceModelNames"`

	// 模型描述
	ModelDescription *string `json:"ModelDescription,omitnil,omitempty" name:"ModelDescription"`

	// 模型来源：UserModel、HuggingFace和PlatformModel
	ModelSourceType *string `json:"ModelSourceType,omitnil,omitempty" name:"ModelSourceType"`

	// 已上传的模型路径
	UploadedCosPaths []*string `json:"UploadedCosPaths,omitnil,omitempty" name:"UploadedCosPaths"`
}

type InstallInstanceModelRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 客户上传到cos的模型地址，单次请求限制一个。cos文件为压缩文件，格式包括：zip、tgz和tar.gz
	UsrCosModelUrlList []*string `json:"UsrCosModelUrlList,omitnil,omitempty" name:"UsrCosModelUrlList"`

	// 客户指定安装的模型名称，可为空，默认为模型文件名
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// 模型使用的任务类型，包括：fill_mask, ner, question_answering, text_classification, text_embedding, text_expansion, text_similarity和zero_shot_classification，默认为text_embedding
	TaskTypes []*string `json:"TaskTypes,omitnil,omitempty" name:"TaskTypes"`

	// HuggingFace模型名称
	HuggingFaceModelNames []*string `json:"HuggingFaceModelNames,omitnil,omitempty" name:"HuggingFaceModelNames"`

	// 模型描述
	ModelDescription *string `json:"ModelDescription,omitnil,omitempty" name:"ModelDescription"`

	// 模型来源：UserModel、HuggingFace和PlatformModel
	ModelSourceType *string `json:"ModelSourceType,omitnil,omitempty" name:"ModelSourceType"`

	// 已上传的模型路径
	UploadedCosPaths []*string `json:"UploadedCosPaths,omitnil,omitempty" name:"UploadedCosPaths"`
}

func (r *InstallInstanceModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InstallInstanceModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "UsrCosModelUrlList")
	delete(f, "ModelNames")
	delete(f, "TaskTypes")
	delete(f, "HuggingFaceModelNames")
	delete(f, "ModelDescription")
	delete(f, "ModelSourceType")
	delete(f, "UploadedCosPaths")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "InstallInstanceModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type InstallInstanceModelResponseParams struct {
	// 发起异步流程的flowId
	FlowId *string `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 调用接口的错误信息
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type InstallInstanceModelResponse struct {
	*tchttp.BaseResponse
	Response *InstallInstanceModelResponseParams `json:"Response"`
}

func (r *InstallInstanceModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *InstallInstanceModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type InstanceInfo struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>用户ID</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>用户UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>实例所属VPC的UID</p>
	VpcUid *string `json:"VpcUid,omitnil,omitempty" name:"VpcUid"`

	// <p>实例所属子网的UID</p>
	SubnetUid *string `json:"SubnetUid,omitnil,omitempty" name:"SubnetUid"`

	// <p>实例状态，0:处理中,1:正常,-1:停止,-2:销毁中,-3:已销毁, -4:隔离中,2:创建集群时初始化中</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>自动续费标识。取值范围：<br>RENEW_FLAG_AUTO：自动续费<br>RENEW_FLAG_MANUAL：不自动续费<br>默认取值：<br>RENEW_FLAG_DEFAULT：不自动续费<br>若该参数指定为 RENEW_FLAG_AUTO，在账户余额充足的情况下，实例到期后将按月自动续费。</p>
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>实例计费模式。取值范围：  PREPAID：表示预付费，即包年包月  POSTPAID_BY_HOUR：表示后付费，即按量计费  CDHPAID：CDH付费，即只对CDH计费，不对CDH上的实例计费。</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>包年包月购买时长,单位:月</p>
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// <p>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>节点个数</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>节点CPU核数</p>
	CpuNum *uint64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// <p>节点内存大小，单位GB</p>
	MemSize *uint64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// <p>节点磁盘类型</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>节点磁盘大小，单位GB</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>ES域名</p>
	EsDomain *string `json:"EsDomain,omitnil,omitempty" name:"EsDomain"`

	// <p>ES VIP</p>
	EsVip *string `json:"EsVip,omitnil,omitempty" name:"EsVip"`

	// <p>ES端口</p>
	EsPort *uint64 `json:"EsPort,omitnil,omitempty" name:"EsPort"`

	// <p>Kibana访问url</p>
	KibanaUrl *string `json:"KibanaUrl,omitnil,omitempty" name:"KibanaUrl"`

	// <p>ES版本号</p>
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// <p>ES配置项</p>
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// <p>Kibana访问控制配置</p>
	EsAcl *EsAcl `json:"EsAcl,omitnil,omitempty" name:"EsAcl"`

	// <p>实例创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例最后修改操作时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>实例到期时间</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`

	// <p>实例类型（实例类型标识，当前只有1,2两种）</p>
	InstanceType *uint64 `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>Ik分词器配置</p>
	IkConfig *EsDictionaryInfo `json:"IkConfig,omitnil,omitempty" name:"IkConfig"`

	// <p>专用主节点配置</p>
	MasterNodeInfo *MasterNodeInfo `json:"MasterNodeInfo,omitnil,omitempty" name:"MasterNodeInfo"`

	// <p>cos自动备份配置</p>
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// <p>是否允许cos自动备份</p>
	AllowCosBackup *bool `json:"AllowCosBackup,omitnil,omitempty" name:"AllowCosBackup"`

	// <p>实例拥有的标签列表</p>
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li>默认值platinum</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li><li>enterprise：企业版</li>默认值platinum</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RealLicenseType *string `json:"RealLicenseType,omitnil,omitempty" name:"RealLicenseType"`

	// <p>是否为冷热集群<li>true: 冷热集群</li><li>false: 非冷热集群</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableHotWarmMode *bool `json:"EnableHotWarmMode,omitnil,omitempty" name:"EnableHotWarmMode"`

	// <p>温节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmNodeType *string `json:"WarmNodeType,omitnil,omitempty" name:"WarmNodeType"`

	// <p>温节点个数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmNodeNum *uint64 `json:"WarmNodeNum,omitnil,omitempty" name:"WarmNodeNum"`

	// <p>温节点CPU核数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmCpuNum *uint64 `json:"WarmCpuNum,omitnil,omitempty" name:"WarmCpuNum"`

	// <p>温节点内存内存大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmMemSize *uint64 `json:"WarmMemSize,omitnil,omitempty" name:"WarmMemSize"`

	// <p>温节点磁盘类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmDiskType *string `json:"WarmDiskType,omitnil,omitempty" name:"WarmDiskType"`

	// <p>温节点磁盘大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarmDiskSize *uint64 `json:"WarmDiskSize,omitnil,omitempty" name:"WarmDiskSize"`

	// <p>集群节点信息列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// <p>Es公网地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsPublicUrl *string `json:"EsPublicUrl,omitnil,omitempty" name:"EsPublicUrl"`

	// <p>多可用区网络信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// <p>部署模式<li>0：单可用区</li><li>1：多可用区，北京、上海、上海金融、广州、南京、香港、新加坡、法兰克福（白名单控制）</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>ES公网访问状态<li>OPEN：开启</li><li>CLOSE：关闭</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// <p>ES公网访问控制配置</p>
	EsPublicAcl *EsAcl `json:"EsPublicAcl,omitnil,omitempty" name:"EsPublicAcl"`

	// <p>Kibana内网地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPrivateUrl *string `json:"KibanaPrivateUrl,omitnil,omitempty" name:"KibanaPrivateUrl"`

	// <p>Kibana公网访问状态<li>OPEN：开启</li><li>CLOSE：关闭</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// <p>Kibana内网访问状态<li>OPEN：开启</li><li>CLOSE：关闭</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// <p>6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecurityType *uint64 `json:"SecurityType,omitnil,omitempty" name:"SecurityType"`

	// <p>场景化模板类型：0、不开启；1、通用场景；2、日志场景；3、搜索场景</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Kibana配置项</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaConfig *string `json:"KibanaConfig,omitnil,omitempty" name:"KibanaConfig"`

	// <p>Kibana节点信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaNodeInfo *KibanaNodeInfo `json:"KibanaNodeInfo,omitnil,omitempty" name:"KibanaNodeInfo"`

	// <p>可视化节点配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// <p>JDK类型，oracle或kona</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Jdk *string `json:"Jdk,omitnil,omitempty" name:"Jdk"`

	// <p>集群网络通讯协议</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>安全组id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SecurityGroups []*string `json:"SecurityGroups,omitnil,omitempty" name:"SecurityGroups"`

	// <p>冷节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdNodeType *string `json:"ColdNodeType,omitnil,omitempty" name:"ColdNodeType"`

	// <p>冷节点个数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdNodeNum *uint64 `json:"ColdNodeNum,omitnil,omitempty" name:"ColdNodeNum"`

	// <p>冷节点CPU核数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdCpuNum *uint64 `json:"ColdCpuNum,omitnil,omitempty" name:"ColdCpuNum"`

	// <p>冷节点内存大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdMemSize *uint64 `json:"ColdMemSize,omitnil,omitempty" name:"ColdMemSize"`

	// <p>冷节点磁盘类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdDiskType *string `json:"ColdDiskType,omitnil,omitempty" name:"ColdDiskType"`

	// <p>冷节点磁盘大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ColdDiskSize *uint64 `json:"ColdDiskSize,omitnil,omitempty" name:"ColdDiskSize"`

	// <p>冻节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenNodeType *string `json:"FrozenNodeType,omitnil,omitempty" name:"FrozenNodeType"`

	// <p>冻节点个数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenNodeNum *uint64 `json:"FrozenNodeNum,omitnil,omitempty" name:"FrozenNodeNum"`

	// <p>冻节点CPU核数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenCpuNum *uint64 `json:"FrozenCpuNum,omitnil,omitempty" name:"FrozenCpuNum"`

	// <p>冻节点内存大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenMemSize *uint64 `json:"FrozenMemSize,omitnil,omitempty" name:"FrozenMemSize"`

	// <p>冻节点磁盘类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenDiskType *string `json:"FrozenDiskType,omitnil,omitempty" name:"FrozenDiskType"`

	// <p>冻节点磁盘大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrozenDiskSize *uint64 `json:"FrozenDiskSize,omitnil,omitempty" name:"FrozenDiskSize"`

	// <p>集群健康状态 -1 未知；0 Green; 1 Yellow; 2 Red</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HealthStatus *int64 `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>https集群内网url</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsPrivateUrl *string `json:"EsPrivateUrl,omitnil,omitempty" name:"EsPrivateUrl"`

	// <p>https集群内网域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsPrivateDomain *string `json:"EsPrivateDomain,omitnil,omitempty" name:"EsPrivateDomain"`

	// <p>集群的配置组信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsConfigSets []*EsConfigSetInfo `json:"EsConfigSets,omitnil,omitempty" name:"EsConfigSets"`

	// <p>集群可维护时间段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// <p>web节点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OptionalWebServiceInfos []*OptionalWebServiceInfo `json:"OptionalWebServiceInfos,omitnil,omitempty" name:"OptionalWebServiceInfos"`

	// <p>自治索引开关</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoIndexEnabled *bool `json:"AutoIndexEnabled,omitnil,omitempty" name:"AutoIndexEnabled"`

	// <p>是否支持存储计算分离</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableHybridStorage *bool `json:"EnableHybridStorage,omitnil,omitempty" name:"EnableHybridStorage"`

	// <p>流程进度</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessPercent *float64 `json:"ProcessPercent,omitnil,omitempty" name:"ProcessPercent"`

	// <p>Kibana的alerting外网告警策略<li>OPEN：开启</li><li>CLOSE：关闭</li></p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaAlteringPublicAccess *string `json:"KibanaAlteringPublicAccess,omitnil,omitempty" name:"KibanaAlteringPublicAccess"`

	// <p>本月是否有内核可以更新：false-无，true-有</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HasKernelUpgrade *bool `json:"HasKernelUpgrade,omitnil,omitempty" name:"HasKernelUpgrade"`

	// <p>cdcId，使用cdc子网时传递</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`

	// <p>kibana内网vip</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPrivateVip *string `json:"KibanaPrivateVip,omitnil,omitempty" name:"KibanaPrivateVip"`

	// <p>自定义kibana内网url</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomKibanaPrivateUrl *string `json:"CustomKibanaPrivateUrl,omitnil,omitempty" name:"CustomKibanaPrivateUrl"`

	// <p>节点出站访问详细信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OutboundPublicAcls []*OutboundPublicAcl `json:"OutboundPublicAcls,omitnil,omitempty" name:"OutboundPublicAcls"`

	// <p>网络连接方案</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NetConnectScheme *string `json:"NetConnectScheme,omitnil,omitempty" name:"NetConnectScheme"`

	// <p>置放群组相关参数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisasterRecoverGroupAffinity *uint64 `json:"DisasterRecoverGroupAffinity,omitnil,omitempty" name:"DisasterRecoverGroupAffinity"`

	// <p>子产品ID枚举值： 开源版：&quot;sp_es_io2&quot;， 基础版：&quot;sp_es_basic&quot;，白金版：&quot;sp_es_platinum&quot;，AI搜索增强版：&quot;sp_es_aisearch&quot;，企业版：&quot;sp_es_enterprise&quot;，CDC白金版：&quot;sp_es_cdc_platinum&quot;，日志增强版：&quot;sp_es_enlogging&quot;，tsearch：&quot;sp_tsearch_io2&quot;，logstash：&quot;sp_es_logstash&quot; ，可以为空，为空的时候后台取LicenseType映射该字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>存算分离cos用量，单位M</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosBucketStorageSize *uint64 `json:"CosBucketStorageSize,omitnil,omitempty" name:"CosBucketStorageSize"`

	// <p>读写分离模式：0-不开启，1-本地读写分离，2-远端读写分离</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`

	// <p>是否有置放群组异步调度任务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>异步调度任务的时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>开启集群保护：OPEN-开启，CLOSE-关闭</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableDestroyProtection *string `json:"EnableDestroyProtection,omitnil,omitempty" name:"EnableDestroyProtection"`

	// <p>kibana内网访问地址</p>
	ShowKibanaIpPort *string `json:"ShowKibanaIpPort,omitnil,omitempty" name:"ShowKibanaIpPort"`

	// <p>是否为CDZLite可用区</p>
	IsCdzLite *bool `json:"IsCdzLite,omitnil,omitempty" name:"IsCdzLite"`

	// <p>集群内网tcp地址</p>
	EsPrivateTcpUrl *string `json:"EsPrivateTcpUrl,omitnil,omitempty" name:"EsPrivateTcpUrl"`

	// <p>是否在回收站内</p><p>默认值：false</p>
	IsInRecycleBin *bool `json:"IsInRecycleBin,omitnil,omitempty" name:"IsInRecycleBin"`

	// <p>回收站内是否锁定</p><p>默认值：false</p>
	RecycleLockEnabled *bool `json:"RecycleLockEnabled,omitnil,omitempty" name:"RecycleLockEnabled"`

	// <p>预计销毁的时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	MayDestroyPoint *string `json:"MayDestroyPoint,omitnil,omitempty" name:"MayDestroyPoint"`

	// <p>延迟销毁的时间</p><p>单位：天</p>
	DelayDestroyInterval *int64 `json:"DelayDestroyInterval,omitnil,omitempty" name:"DelayDestroyInterval"`

	// <p>开启异常节点自动替换，0关闭，1开启</p>
	EnableAutoReplace *int64 `json:"EnableAutoReplace,omitnil,omitempty" name:"EnableAutoReplace"`

	// <p>开启mtls，0关闭，1开启</p>
	OpenMTLS *uint64 `json:"OpenMTLS,omitnil,omitempty" name:"OpenMTLS"`

	// <p>证书类型</p>
	ServerCertSource *string `json:"ServerCertSource,omitnil,omitempty" name:"ServerCertSource"`

	// <p>集群待迁移的VIP</p>
	OldEsVip *string `json:"OldEsVip,omitnil,omitempty" name:"OldEsVip"`

	// <p>集群待迁移的TCP地址</p>
	OldEsPrivateTcpUrl *string `json:"OldEsPrivateTcpUrl,omitnil,omitempty" name:"OldEsPrivateTcpUrl"`

	// <p>是否需要从VIP下线旧节点</p>
	NeedOfflineOldNodesNotify *bool `json:"NeedOfflineOldNodesNotify,omitnil,omitempty" name:"NeedOfflineOldNodesNotify"`

	// <p>0 未开启 / 1 已开启 / 2 切换中</p>
	LvmStatus *int64 `json:"LvmStatus,omitnil,omitempty" name:"LvmStatus"`

	// <p>仅 LvmStatus=2 时返回，值为流程id</p>
	LvmSwitchFlowId *int64 `json:"LvmSwitchFlowId,omitnil,omitempty" name:"LvmSwitchFlowId"`

	// <p>TLS版本</p>
	TlsVersion *string `json:"TlsVersion,omitnil,omitempty" name:"TlsVersion"`
}

type InstanceLog struct {
	// 日志时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 日志级别
	Level *string `json:"Level,omitnil,omitempty" name:"Level"`

	// 集群节点ip
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 日志内容
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 集群节点ID
	NodeID *string `json:"NodeID,omitnil,omitempty" name:"NodeID"`

	// 慢日志索引名
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 慢日志索引分片
	Shard *string `json:"Shard,omitnil,omitempty" name:"Shard"`

	// 慢日志索引查询耗时
	QueryCost *string `json:"QueryCost,omitnil,omitempty" name:"QueryCost"`
}

type IpTimePair struct {
	// IP地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 时间戳，毫秒
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 集群节点IP
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

type IpTraceConfig struct {
	// 请求溯源开关
	EnableRequest *bool `json:"EnableRequest,omitnil,omitempty" name:"EnableRequest"`

	// 返回溯源开关
	EnableResponse *bool `json:"EnableResponse,omitnil,omitempty" name:"EnableResponse"`

	// 请求消息体溯源开关
	EnableRequestBody *bool `json:"EnableRequestBody,omitnil,omitempty" name:"EnableRequestBody"`

	// 返回消息体溯源开关
	EnableResponseBody *bool `json:"EnableResponseBody,omitnil,omitempty" name:"EnableResponseBody"`

	// 排除IP
	RemoteIpInclude []*string `json:"RemoteIpInclude,omitnil,omitempty" name:"RemoteIpInclude"`

	// 包含IP
	RemoteIpExclude []*string `json:"RemoteIpExclude,omitnil,omitempty" name:"RemoteIpExclude"`

	// 排除uri
	UriInclude []*string `json:"UriInclude,omitnil,omitempty" name:"UriInclude"`

	// 包含uri
	UriExclude []*string `json:"UriExclude,omitnil,omitempty" name:"UriExclude"`
}

type IpTraceLogEntry struct {
	// 时间
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 访问IP
	RemoteIp *string `json:"RemoteIp,omitnil,omitempty" name:"RemoteIp"`

	// 溯源类型rsp/req
	TraceType *string `json:"TraceType,omitnil,omitempty" name:"TraceType"`

	// 访问网络类型，公网/私网
	NetType *string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// 原始消息
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 访问uri
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// 公网IP
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// 请求类型或返回状态
	ReqTypeOrRspStatus *string `json:"ReqTypeOrRspStatus,omitnil,omitempty" name:"ReqTypeOrRspStatus"`

	// 集群节点IP
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

type JobParam struct {
	// 诊断项列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Jobs []*string `json:"Jobs,omitnil,omitempty" name:"Jobs"`

	// 诊断索引
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// 历史诊断时间
	Interval *uint64 `json:"Interval,omitnil,omitempty" name:"Interval"`
}

type KeyValue struct {
	// 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KibanaNodeInfo struct {
	// Kibana节点规格
	KibanaNodeType *string `json:"KibanaNodeType,omitnil,omitempty" name:"KibanaNodeType"`

	// Kibana节点个数
	KibanaNodeNum *uint64 `json:"KibanaNodeNum,omitnil,omitempty" name:"KibanaNodeNum"`

	// Kibana节点CPU数
	KibanaNodeCpuNum *uint64 `json:"KibanaNodeCpuNum,omitnil,omitempty" name:"KibanaNodeCpuNum"`

	// Kibana节点内存GB
	KibanaNodeMemSize *uint64 `json:"KibanaNodeMemSize,omitnil,omitempty" name:"KibanaNodeMemSize"`

	// Kibana节点磁盘类型
	KibanaNodeDiskType *string `json:"KibanaNodeDiskType,omitnil,omitempty" name:"KibanaNodeDiskType"`

	// Kibana节点磁盘大小
	KibanaNodeDiskSize *uint64 `json:"KibanaNodeDiskSize,omitnil,omitempty" name:"KibanaNodeDiskSize"`
}

type KibanaPublicAcl struct {
	// kibana访问白名单
	WhiteIpList []*string `json:"WhiteIpList,omitnil,omitempty" name:"WhiteIpList"`
}

type KibanaView struct {
	// <p>Kibana节点IP</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>节点总磁盘大小</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>磁盘使用率</p>
	DiskUsage *float64 `json:"DiskUsage,omitnil,omitempty" name:"DiskUsage"`

	// <p>节点内存大小</p>
	MemSize *int64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// <p>内存使用率</p>
	MemUsage *float64 `json:"MemUsage,omitnil,omitempty" name:"MemUsage"`

	// <p>节点cpu个数</p>
	CpuNum *int64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// <p>cpu使用率</p>
	CpuUsage *float64 `json:"CpuUsage,omitnil,omitempty" name:"CpuUsage"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>ts-0noqayxu-az6-hot-03222010-0</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>客户侧Ip信息</p>
	UserIp *string `json:"UserIp,omitnil,omitempty" name:"UserIp"`
}

type LocalDiskInfo struct {
	// 本地盘类型<li>LOCAL_SATA：大数据型</li><li>NVME_SSD：高IO型</li>
	LocalDiskType *string `json:"LocalDiskType,omitnil,omitempty" name:"LocalDiskType"`

	// 本地盘单盘大小
	LocalDiskSize *uint64 `json:"LocalDiskSize,omitnil,omitempty" name:"LocalDiskSize"`

	// 本地盘块数
	LocalDiskCount *uint64 `json:"LocalDiskCount,omitnil,omitempty" name:"LocalDiskCount"`
}

type LogDetail struct {
	// 日志异常名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 日志异常处理建议
	Advise *string `json:"Advise,omitnil,omitempty" name:"Advise"`

	// 日志异常名出现次数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type LogstashBindedES struct {
	// ES集群ID
	ESInstanceId *string `json:"ESInstanceId,omitnil,omitempty" name:"ESInstanceId"`

	// ES集群用户名
	ESUserName *string `json:"ESUserName,omitnil,omitempty" name:"ESUserName"`

	// ES集群密码
	ESPassword *string `json:"ESPassword,omitnil,omitempty" name:"ESPassword"`
}

type LogstashExtendedFile struct {
	// 扩展文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 扩展文件大小，单位B
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`
}

type LogstashInstanceInfo struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 用户ID
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 用户UIN
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 实例所属VPC的ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 实例所属子网的ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 实例状态，0:处理中,1:正常,-1停止,-2:销毁中,-3:已销毁
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 实例计费模式。取值范围：  PREPAID：表示预付费，即包年包月  POSTPAID_BY_HOUR：表示后付费，即按量计费  CDHPAID：CDH付费，即只对CDH计费，不对CDH上的实例计费。
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// 包年包月购买时长,单位:月
	ChargePeriod *uint64 `json:"ChargePeriod,omitnil,omitempty" name:"ChargePeriod"`

	// 自动续费标识。取值范围：  NOTIFY_AND_AUTO_RENEW：通知过期且自动续费  NOTIFY_AND_MANUAL_RENEW：通知过期不自动续费  DISABLE_NOTIFY_AND_MANUAL_RENEW：不通知过期不自动续费  默认取值：NOTIFY_AND_AUTO_RENEW。若该参数指定为NOTIFY_AND_AUTO_RENEW，在账户余额充足的情况下，实例到期后将按月自动续费。
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 节点规格<li>LOGSTASH.S1.SMALL2：1核2G</li><li>LOGSTASH.S1.MEDIUM4：2核4G</li><li>LOGSTASH.S1.MEDIUM8：2核8G</li><li>LOGSTASH.S1.LARGE16：4核16G</li><li>LOGSTASH.S1.2XLARGE32：8核32G</li><li>LOGSTASH.S1.4XLARGE32：16核32G</li><li>LOGSTASH.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点个数
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 节点磁盘类型
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 节点磁盘大小，单位GB
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// Logstash版本号
	LogstashVersion *string `json:"LogstashVersion,omitnil,omitempty" name:"LogstashVersion"`

	// License类型<li>oss：开源版</li><li>xpack：基础版</li>默认值xpack
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// 实例创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 实例最后修改操作时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 实例到期时间
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`

	// 实例节点类型
	Nodes []*LogstashNodeInfo `json:"Nodes,omitnil,omitempty" name:"Nodes"`

	// 实例绑定的ES集群ID
	BindedESInstanceId *string `json:"BindedESInstanceId,omitnil,omitempty" name:"BindedESInstanceId"`

	// 实例的YML配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	YMLConfig *string `json:"YMLConfig,omitnil,omitempty" name:"YMLConfig"`

	// 扩展文件列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtendedFiles []*LogstashExtendedFile `json:"ExtendedFiles,omitnil,omitempty" name:"ExtendedFiles"`

	// 可维护时间段
	// 注意：此字段可能返回 null，表示取不到有效值。
	OperationDuration *OperationDuration `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// CPU数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuNum *uint64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// 实例标签信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// 内存大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemSize *uint64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// 部署模式，0：单可用区、1：多可用区
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// 多可用区部署时可用区的详细信息
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 客户自定义dns配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserDnsIp *string `json:"UserDnsIp,omitnil,omitempty" name:"UserDnsIp"`
}

type LogstashNodeInfo struct {
	// 节点ID
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 节点IP
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 节点端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 节点所在zone
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`
}

type LogstashNodeTypeResource struct {
	// <p>规格名称</p>
	NodeTypeName *string `json:"NodeTypeName,omitnil,omitempty" name:"NodeTypeName"`

	// <p>是否可售</p>
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// <p>规格信息</p>
	NodeTypeInfo *NodeTypeInfo `json:"NodeTypeInfo,omitnil,omitempty" name:"NodeTypeInfo"`

	// <p>SSD盘是否可售</p>
	SsdAvailable *bool `json:"SsdAvailable,omitnil,omitempty" name:"SsdAvailable"`

	// <p>SSD磁盘取值范围</p>
	SsdDiskSizeRange *DiskSizeRange `json:"SsdDiskSizeRange,omitnil,omitempty" name:"SsdDiskSizeRange"`

	// <p>SSD云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SsdSoldOutDetail []*FamilyResourceStat `json:"SsdSoldOutDetail,omitnil,omitempty" name:"SsdSoldOutDetail"`

	// <p>SATA盘是否可售</p>
	SataAvailable *bool `json:"SataAvailable,omitnil,omitempty" name:"SataAvailable"`

	// <p>SATA磁盘取值范围</p>
	SataDiskSizeRange *DiskSizeRange `json:"SataDiskSizeRange,omitnil,omitempty" name:"SataDiskSizeRange"`

	// <p>SSD机型售罄原因</p>
	SsdSoldOutReason *string `json:"SsdSoldOutReason,omitnil,omitempty" name:"SsdSoldOutReason"`

	// <p>SATA机型售罄原因</p>
	SataSoldOutReason *string `json:"SataSoldOutReason,omitnil,omitempty" name:"SataSoldOutReason"`

	// <p>高性能云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SataSoldOutDetail []*FamilyResourceStat `json:"SataSoldOutDetail,omitnil,omitempty" name:"SataSoldOutDetail"`

	// <p>本地盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalDiskInfo *LocalDiskInfo `json:"LocalDiskInfo,omitnil,omitempty" name:"LocalDiskInfo"`

	// <p>云盘块数取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskCountRange *DiskCountRange `json:"DiskCountRange,omitnil,omitempty" name:"DiskCountRange"`

	// <p>增强型SSD是否可用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HSsdAvailable *bool `json:"HSsdAvailable,omitnil,omitempty" name:"HSsdAvailable"`

	// <p>增强型SSD机型售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HSsdSoldOutReason *string `json:"HSsdSoldOutReason,omitnil,omitempty" name:"HSsdSoldOutReason"`

	// <p>增强型SSD售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HSsdSoldOutDetail []*FamilyResourceStat `json:"HSsdSoldOutDetail,omitnil,omitempty" name:"HSsdSoldOutDetail"`

	// <p>增强型SSD磁盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HSsdDiskSizeRange *DiskSizeRange `json:"HSsdDiskSizeRange,omitnil,omitempty" name:"HSsdDiskSizeRange"`

	// <p>吞吐型云盘是否可用</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputAvailable *bool `json:"ThroughputAvailable,omitnil,omitempty" name:"ThroughputAvailable"`

	// <p>吞吐型云盘售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputSoldOutReason *string `json:"ThroughputSoldOutReason,omitnil,omitempty" name:"ThroughputSoldOutReason"`

	// <p>吞吐型云硬盘售罄</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputSoldOutDetail []*FamilyResourceStat `json:"ThroughputSoldOutDetail,omitnil,omitempty" name:"ThroughputSoldOutDetail"`

	// <p>吞吐型云盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputDiskSizeRange *DiskSizeRange `json:"ThroughputDiskSizeRange,omitnil,omitempty" name:"ThroughputDiskSizeRange"`

	// <p>BigData盘是否可售</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BigDataAvailable *bool `json:"BigDataAvailable,omitnil,omitempty" name:"BigDataAvailable"`

	// <p>BigData盘售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BigDataSoldOutReason *string `json:"BigDataSoldOutReason,omitnil,omitempty" name:"BigDataSoldOutReason"`

	// <p>大数据型云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BigDataSoldOutDetail []*FamilyResourceStat `json:"BigDataSoldOutDetail,omitnil,omitempty" name:"BigDataSoldOutDetail"`

	// <p>BigData磁盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BigDataDiskSizeRange *DiskSizeRange `json:"BigDataDiskSizeRange,omitnil,omitempty" name:"BigDataDiskSizeRange"`

	// <p>HighIO盘是否可售</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighIOAvailable *bool `json:"HighIOAvailable,omitnil,omitempty" name:"HighIOAvailable"`

	// <p>HighIO盘售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighIOSoldOutReason *string `json:"HighIOSoldOutReason,omitnil,omitempty" name:"HighIOSoldOutReason"`

	// <p>高IO型云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighIOSoldOutDetail []*FamilyResourceStat `json:"HighIOSoldOutDetail,omitnil,omitempty" name:"HighIOSoldOutDetail"`

	// <p>HighIO磁盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighIODiskSizeRange *DiskSizeRange `json:"HighIODiskSizeRange,omitnil,omitempty" name:"HighIODiskSizeRange"`

	// <p>Bssd盘是否可售</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdAvailable *bool `json:"BssdAvailable,omitnil,omitempty" name:"BssdAvailable"`

	// <p>Bssd盘售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdSoldOutReason *string `json:"BssdSoldOutReason,omitnil,omitempty" name:"BssdSoldOutReason"`

	// <p>Bssd盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdDiskSizeRange *DiskSizeRange `json:"BssdDiskSizeRange,omitnil,omitempty" name:"BssdDiskSizeRange"`

	// <p>通用型SSD云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdSoldOutDetail []*FamilyResourceStat `json:"BssdSoldOutDetail,omitnil,omitempty" name:"BssdSoldOutDetail"`

	// <p>GpuInfo</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuInfo *GpuInfo `json:"GpuInfo,omitnil,omitempty" name:"GpuInfo"`
}

type LogstashNodeView struct {
	// 节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 节点IP	
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`

	// 节点HTTP IP
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeHttpIp *string `json:"NodeHttpIp,omitnil,omitempty" name:"NodeHttpIp"`

	// 可用区
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 节点总磁盘大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 磁盘使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskUsage *float64 `json:"DiskUsage,omitnil,omitempty" name:"DiskUsage"`

	// 节点内存大小，单位GB
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemSize *int64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// 内存使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemUsage *float64 `json:"MemUsage,omitnil,omitempty" name:"MemUsage"`

	// JVM内存使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	JvmMemUsage *float64 `json:"JvmMemUsage,omitnil,omitempty" name:"JvmMemUsage"`

	// 节点cpu个数
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuNum *int64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// cpu使用率
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuUsage *float64 `json:"CpuUsage,omitnil,omitempty" name:"CpuUsage"`
}

type LogstashPipeline struct {
	// 管道ID
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// 管道描述信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PipelineDesc *string `json:"PipelineDesc,omitnil,omitempty" name:"PipelineDesc"`

	// 管道配置内容
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// 管道的Worker数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Workers *uint64 `json:"Workers,omitnil,omitempty" name:"Workers"`

	// 管道批处理大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	BatchSize *uint64 `json:"BatchSize,omitnil,omitempty" name:"BatchSize"`

	// 管道批处理延迟
	// 注意：此字段可能返回 null，表示取不到有效值。
	BatchDelay *uint64 `json:"BatchDelay,omitnil,omitempty" name:"BatchDelay"`

	// 管道缓冲队列类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueType *string `json:"QueueType,omitnil,omitempty" name:"QueueType"`

	// 管道缓冲队列大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueMaxBytes *string `json:"QueueMaxBytes,omitnil,omitempty" name:"QueueMaxBytes"`

	// 管道缓冲队列检查点写入数
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueCheckPointWrites *uint64 `json:"QueueCheckPointWrites,omitnil,omitempty" name:"QueueCheckPointWrites"`
}

type LogstashPipelineInfo struct {
	// 管道ID
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// 管道描述信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	PipelineDesc *string `json:"PipelineDesc,omitnil,omitempty" name:"PipelineDesc"`

	// 管道配置内容
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// 管道状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 管道的Worker数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Workers *uint64 `json:"Workers,omitnil,omitempty" name:"Workers"`

	// 管道批处理大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	BatchSize *uint64 `json:"BatchSize,omitnil,omitempty" name:"BatchSize"`

	// 管道批处理延迟
	// 注意：此字段可能返回 null，表示取不到有效值。
	BatchDelay *uint64 `json:"BatchDelay,omitnil,omitempty" name:"BatchDelay"`

	// 管道缓冲队列类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueType *string `json:"QueueType,omitnil,omitempty" name:"QueueType"`

	// 管道缓冲队列大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueMaxBytes *string `json:"QueueMaxBytes,omitnil,omitempty" name:"QueueMaxBytes"`

	// 管道缓冲队列检查点写入数
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueueCheckPointWrites *uint64 `json:"QueueCheckPointWrites,omitnil,omitempty" name:"QueueCheckPointWrites"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type LogstashZoneResource struct {
	// 可用区名称
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 是否可售
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// 节点规格资源列表
	NodeTypeList []*LogstashNodeTypeResource `json:"NodeTypeList,omitnil,omitempty" name:"NodeTypeList"`

	// 可用节点机型族列表
	AvailNodeFamilies []*string `json:"AvailNodeFamilies,omitnil,omitempty" name:"AvailNodeFamilies"`
}

type MasterNodeInfo struct {
	// 是否启用了专用主节点
	EnableDedicatedMaster *bool `json:"EnableDedicatedMaster,omitnil,omitempty" name:"EnableDedicatedMaster"`

	// 专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// 专用主节点个数
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// 专用主节点CPU核数
	MasterNodeCpuNum *uint64 `json:"MasterNodeCpuNum,omitnil,omitempty" name:"MasterNodeCpuNum"`

	// 专用主节点内存大小，单位GB
	MasterNodeMemSize *uint64 `json:"MasterNodeMemSize,omitnil,omitempty" name:"MasterNodeMemSize"`

	// 专用主节点磁盘大小，单位GB
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// 专用主节点磁盘类型
	MasterNodeDiskType *string `json:"MasterNodeDiskType,omitnil,omitempty" name:"MasterNodeDiskType"`
}

type Metric struct {
	// 指标维度族
	Dimensions []*Dimension `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// 指标值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type MetricAllData struct {
	// 索引流量
	IndexTraffic *float64 `json:"IndexTraffic,omitnil,omitempty" name:"IndexTraffic"`

	// 存储大小
	Storage *float64 `json:"Storage,omitnil,omitempty" name:"Storage"`

	// 读请求次数
	ReadReqTimes *int64 `json:"ReadReqTimes,omitnil,omitempty" name:"ReadReqTimes"`

	// 写请求次数
	WriteReqTimes *int64 `json:"WriteReqTimes,omitnil,omitempty" name:"WriteReqTimes"`

	// 文档数量
	DocCount *int64 `json:"DocCount,omitnil,omitempty" name:"DocCount"`
}

type MetricDetail struct {
	// 指标详情名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 指标详情值
	Metrics []*Metric `json:"Metrics,omitnil,omitempty" name:"Metrics"`
}

type MetricMapByIndexId struct {
	// 实例id
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// 指标数据
	MetricAllData *MetricAllData `json:"MetricAllData,omitnil,omitempty" name:"MetricAllData"`
}

// Predefined struct for user
type ModifyAutoBackUpCommonInfoRequestParams struct {

}

type ModifyAutoBackUpCommonInfoRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ModifyAutoBackUpCommonInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackUpCommonInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAutoBackUpCommonInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoBackUpCommonInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAutoBackUpCommonInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAutoBackUpCommonInfoResponseParams `json:"Response"`
}

func (r *ModifyAutoBackUpCommonInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackUpCommonInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoBackUpStrategyRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 当前策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`
}

type ModifyAutoBackUpStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 当前策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`
}

func (r *ModifyAutoBackUpStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackUpStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StrategyName")
	delete(f, "CosBackup")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAutoBackUpStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoBackUpStrategyResponseParams struct {
	// true 成功; false 失败
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAutoBackUpStrategyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAutoBackUpStrategyResponseParams `json:"Response"`
}

func (r *ModifyAutoBackUpStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackUpStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoScaleDiskInfoRequestParams struct {
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 自动扩盘参数列表
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// 需要删除的自动扩盘节点类型
	DeleteNodeTypeList []*string `json:"DeleteNodeTypeList,omitnil,omitempty" name:"DeleteNodeTypeList"`
}

type ModifyAutoScaleDiskInfoRequest struct {
	*tchttp.BaseRequest
	
	// 实例名称
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 自动扩盘参数列表
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// 需要删除的自动扩盘节点类型
	DeleteNodeTypeList []*string `json:"DeleteNodeTypeList,omitnil,omitempty" name:"DeleteNodeTypeList"`
}

func (r *ModifyAutoScaleDiskInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoScaleDiskInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AutoScaleDiskInfoList")
	delete(f, "DeleteNodeTypeList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAutoScaleDiskInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoScaleDiskInfoResponseParams struct {
	// true 成功; false 失败
	Status *bool `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAutoScaleDiskInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAutoScaleDiskInfoResponseParams `json:"Response"`
}

func (r *ModifyAutoScaleDiskInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoScaleDiskInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEsVipSecurityGroupRequestParams struct {
	// es集群的实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 安全组id列表
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`
}

type ModifyEsVipSecurityGroupRequest struct {
	*tchttp.BaseRequest
	
	// es集群的实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 安全组id列表
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`
}

func (r *ModifyEsVipSecurityGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEsVipSecurityGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SecurityGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEsVipSecurityGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEsVipSecurityGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEsVipSecurityGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEsVipSecurityGroupResponseParams `json:"Response"`
}

func (r *ModifyEsVipSecurityGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEsVipSecurityGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Namespaces struct {
	// 包含的命名空间的列表，单个命名空间支持小写字母、数字、连接符-、下划线_，最多支持63个字符
	Include []*string `json:"Include,omitnil,omitempty" name:"Include"`

	// 不包含的命名空间列表，单个命名空间支持小写字母、数字、连接符-、下划线_，最多支持63个字符
	Exclude []*string `json:"Exclude,omitnil,omitempty" name:"Exclude"`
}

type NodeInfo struct {
	// <p>节点数量</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>节点类型</p><p>枚举值：</p><ul><li>hotData： 热数据节点</li><li>warmData： 冷数据节点</li><li>dedicatedMaster： 专用主节点</li><li>dedicatedCoordinating： 专用协调节点</li><li>dedicatedMl： 专用机器学习节点</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>节点磁盘类型<li>CLOUD_SSD：SSD云硬盘</li><li>CLOUD_PREMIUM：高硬能云硬盘</li>默认值CLOUD_SSD</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>节点磁盘容量（单位GB）</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>节点本地盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalDiskInfo *LocalDiskInfo `json:"LocalDiskInfo,omitnil,omitempty" name:"LocalDiskInfo"`

	// <p>节点磁盘块数</p>
	DiskCount *uint64 `json:"DiskCount,omitnil,omitempty" name:"DiskCount"`

	// <p>节点磁盘是否加密 0: 不加密，1: 加密；默认不加密</p>
	DiskEncrypt *uint64 `json:"DiskEncrypt,omitnil,omitempty" name:"DiskEncrypt"`

	// <p>自定义加密密钥id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>自定义加密密钥name</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>cpu数目</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuNum *uint64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// <p>内存大小，单位GB</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MemSize *int64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// <p>硬盘额外性能</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskEnhance *int64 `json:"DiskEnhance,omitnil,omitempty" name:"DiskEnhance"`

	// <p>节点Gpu信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuInfo *GpuInfo `json:"GpuInfo,omitnil,omitempty" name:"GpuInfo"`
}

type NodeTypeDiskSizeRange struct {
	// 机器类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 磁盘类型
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// 磁盘最小值
	Min *uint64 `json:"Min,omitnil,omitempty" name:"Min"`

	// 中刻度值
	Med *uint64 `json:"Med,omitnil,omitempty" name:"Med"`

	// 磁盘最大值
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`

	// 磁盘最小个数
	DiskCountMin *uint64 `json:"DiskCountMin,omitnil,omitempty" name:"DiskCountMin"`

	// 磁盘最大个数
	DiskCountMax *uint64 `json:"DiskCountMax,omitnil,omitempty" name:"DiskCountMax"`

	// 是否加密盘
	DiskEncrypt *uint64 `json:"DiskEncrypt,omitnil,omitempty" name:"DiskEncrypt"`

	// 是否增强
	DiskEnhance *uint64 `json:"DiskEnhance,omitnil,omitempty" name:"DiskEnhance"`

	// 是否lvm
	IsLvm *uint64 `json:"IsLvm,omitnil,omitempty" name:"IsLvm"`

	// 是否本地盘
	IsLocalDiskType *bool `json:"IsLocalDiskType,omitnil,omitempty" name:"IsLocalDiskType"`
}

type NodeTypeInfo struct {
	// CPU核数
	Cpu *uint64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// 内存大小，单位GB
	Mem *uint64 `json:"Mem,omitnil,omitempty" name:"Mem"`

	// 规格描述
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`
}

type NodeTypeResource struct {
	// <p>规格名称</p>
	NodeTypeName *string `json:"NodeTypeName,omitnil,omitempty" name:"NodeTypeName"`

	// <p>是否可售</p>
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// <p>规格信息</p>
	NodeTypeInfo *NodeTypeInfo `json:"NodeTypeInfo,omitnil,omitempty" name:"NodeTypeInfo"`

	// <p>SSD盘是否可售</p>
	SsdAvailable *bool `json:"SsdAvailable,omitnil,omitempty" name:"SsdAvailable"`

	// <p>SSD磁盘取值范围</p>
	SsdDiskSizeRange *DiskSizeRange `json:"SsdDiskSizeRange,omitnil,omitempty" name:"SsdDiskSizeRange"`

	// <p>SSD机型售罄原因</p>
	SsdSoldOutReason *string `json:"SsdSoldOutReason,omitnil,omitempty" name:"SsdSoldOutReason"`

	// <p>SSD云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SsdSoldOutDetail []*FamilyResourceStat `json:"SsdSoldOutDetail,omitnil,omitempty" name:"SsdSoldOutDetail"`

	// <p>SATA盘是否可售</p>
	SataAvailable *bool `json:"SataAvailable,omitnil,omitempty" name:"SataAvailable"`

	// <p>SATA磁盘取值范围</p>
	SataDiskSizeRange *DiskSizeRange `json:"SataDiskSizeRange,omitnil,omitempty" name:"SataDiskSizeRange"`

	// <p>SATA机型售罄原因</p>
	SataSoldOutReason *string `json:"SataSoldOutReason,omitnil,omitempty" name:"SataSoldOutReason"`

	// <p>高性能云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SataSoldOutDetail []*FamilyResourceStat `json:"SataSoldOutDetail,omitnil,omitempty" name:"SataSoldOutDetail"`

	// <p>本地盘信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalDiskInfo *LocalDiskInfo `json:"LocalDiskInfo,omitnil,omitempty" name:"LocalDiskInfo"`

	// <p>云盘块数取值范围</p>
	DiskCountRange *DiskCountRange `json:"DiskCountRange,omitnil,omitempty" name:"DiskCountRange"`

	// <p>HSSD盘是否可售</p>
	HSsdAvailable *bool `json:"HSsdAvailable,omitnil,omitempty" name:"HSsdAvailable"`

	// <p>HSSD磁盘取值范围</p>
	HSsdDiskSizeRange *DiskSizeRange `json:"HSsdDiskSizeRange,omitnil,omitempty" name:"HSsdDiskSizeRange"`

	// <p>HSSD机型售罄原因</p>
	HSsdSoldOutReason *string `json:"HSsdSoldOutReason,omitnil,omitempty" name:"HSsdSoldOutReason"`

	// <p>增强型SSD售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HSsdSoldOutDetail []*FamilyResourceStat `json:"HSsdSoldOutDetail,omitnil,omitempty" name:"HSsdSoldOutDetail"`

	// <p>Throughput盘是否可售</p>
	ThroughputAvailable *bool `json:"ThroughputAvailable,omitnil,omitempty" name:"ThroughputAvailable"`

	// <p>Throughput磁盘取值范围</p>
	ThroughputDiskSizeRange *DiskSizeRange `json:"ThroughputDiskSizeRange,omitnil,omitempty" name:"ThroughputDiskSizeRange"`

	// <p>Throughput机型售罄原因</p>
	ThroughputSoldOutReason *string `json:"ThroughputSoldOutReason,omitnil,omitempty" name:"ThroughputSoldOutReason"`

	// <p>吞吐型云硬盘售罄</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThroughputSoldOutDetail []*FamilyResourceStat `json:"ThroughputSoldOutDetail,omitnil,omitempty" name:"ThroughputSoldOutDetail"`

	// <p>BigData盘是否可售</p>
	BigDataAvailable *bool `json:"BigDataAvailable,omitnil,omitempty" name:"BigDataAvailable"`

	// <p>BigData磁盘取值范围</p>
	BigDataDiskSizeRange *DiskSizeRange `json:"BigDataDiskSizeRange,omitnil,omitempty" name:"BigDataDiskSizeRange"`

	// <p>BigData盘售罄原因</p>
	BigDataSoldOutReason *string `json:"BigDataSoldOutReason,omitnil,omitempty" name:"BigDataSoldOutReason"`

	// <p>大数据型云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BigDataSoldOutDetail []*FamilyResourceStat `json:"BigDataSoldOutDetail,omitnil,omitempty" name:"BigDataSoldOutDetail"`

	// <p>HighIO盘是否可售</p>
	HighIOAvailable *bool `json:"HighIOAvailable,omitnil,omitempty" name:"HighIOAvailable"`

	// <p>HighIO盘售罄原因</p>
	HighIOSoldOutReason *string `json:"HighIOSoldOutReason,omitnil,omitempty" name:"HighIOSoldOutReason"`

	// <p>HighIO磁盘取值范围</p>
	HighIODiskSizeRange *DiskSizeRange `json:"HighIODiskSizeRange,omitnil,omitempty" name:"HighIODiskSizeRange"`

	// <p>高IO型云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HighIOSoldOutDetail []*FamilyResourceStat `json:"HighIOSoldOutDetail,omitnil,omitempty" name:"HighIOSoldOutDetail"`

	// <p>Bssd盘是否可售</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdAvailable *bool `json:"BssdAvailable,omitnil,omitempty" name:"BssdAvailable"`

	// <p>Bssd盘取值范围</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdDiskSizeRange *DiskSizeRange `json:"BssdDiskSizeRange,omitnil,omitempty" name:"BssdDiskSizeRange"`

	// <p>Bssd盘售罄原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdSoldOutReason *string `json:"BssdSoldOutReason,omitnil,omitempty" name:"BssdSoldOutReason"`

	// <p>通用型SSD云硬盘售罄明细</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BssdSoldOutDetail []*FamilyResourceStat `json:"BssdSoldOutDetail,omitnil,omitempty" name:"BssdSoldOutDetail"`

	// <p>节点Gpu信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GpuInfo *GpuInfo `json:"GpuInfo,omitnil,omitempty" name:"GpuInfo"`
}

type NodeView struct {
	// 节点ID
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 节点IP
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`

	// 节点是否可见
	Visible *float64 `json:"Visible,omitnil,omitempty" name:"Visible"`

	// 是否熔断
	Break *float64 `json:"Break,omitnil,omitempty" name:"Break"`

	// 节点总磁盘大小
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 磁盘使用率
	DiskUsage *float64 `json:"DiskUsage,omitnil,omitempty" name:"DiskUsage"`

	// 节点内存大小，单位GB
	MemSize *int64 `json:"MemSize,omitnil,omitempty" name:"MemSize"`

	// 内存使用率
	MemUsage *float64 `json:"MemUsage,omitnil,omitempty" name:"MemUsage"`

	// 节点cpu个数
	CpuNum *int64 `json:"CpuNum,omitnil,omitempty" name:"CpuNum"`

	// cpu使用率
	CpuUsage *float64 `json:"CpuUsage,omitnil,omitempty" name:"CpuUsage"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 节点角色
	NodeRole *string `json:"NodeRole,omitnil,omitempty" name:"NodeRole"`

	// 节点HTTP IP
	NodeHttpIp *string `json:"NodeHttpIp,omitnil,omitempty" name:"NodeHttpIp"`

	// JVM内存使用率
	JvmMemUsage *float64 `json:"JvmMemUsage,omitnil,omitempty" name:"JvmMemUsage"`

	// 节点分片数
	ShardNum *int64 `json:"ShardNum,omitnil,omitempty" name:"ShardNum"`

	// 节点上磁盘ID列表
	DiskIds []*string `json:"DiskIds,omitnil,omitempty" name:"DiskIds"`

	// 是否为隐藏可用区
	Hidden *bool `json:"Hidden,omitnil,omitempty" name:"Hidden"`

	// 是否充当协调节点的角色
	IsCoordinationNode *bool `json:"IsCoordinationNode,omitnil,omitempty" name:"IsCoordinationNode"`

	// CVM运行状态
	CVMStatus *string `json:"CVMStatus,omitnil,omitempty" name:"CVMStatus"`

	// cvm绑定的置放群组的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	CVMDisasterRecoverGroupId *string `json:"CVMDisasterRecoverGroupId,omitnil,omitempty" name:"CVMDisasterRecoverGroupId"`

	// cvm绑定置放群组的状态。2: 已绑定；1: 绑定中；0: 未开启
	// 注意：此字段可能返回 null，表示取不到有效值。
	CVMDisasterRecoverGroupStatus *int64 `json:"CVMDisasterRecoverGroupStatus,omitnil,omitempty" name:"CVMDisasterRecoverGroupStatus"`
}

type Operation struct {
	// <p>操作唯一id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>操作开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>操作类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>操作详情</p>
	Detail *OperationDetail `json:"Detail,omitnil,omitempty" name:"Detail"`

	// <p>操作结果</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>流程任务信息</p>
	Tasks []*TaskDetail `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>操作进度</p>
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>回滚标记， 0未回滚 ，1回滚中，2已回滚</p>
	RollbackTag *int64 `json:"RollbackTag,omitnil,omitempty" name:"RollbackTag"`

	// <p>操作者Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// <p>自动扩容标识：0-非自动，1-自动</p>
	AutoScaleTag *uint64 `json:"AutoScaleTag,omitnil,omitempty" name:"AutoScaleTag"`

	// <p>流程异常原因</p>
	SuspendedReason *string `json:"SuspendedReason,omitnil,omitempty" name:"SuspendedReason"`

	// <p>灰度升级详情</p>
	GrayUpgrade *GrayUpgradeOperation `json:"GrayUpgrade,omitnil,omitempty" name:"GrayUpgrade"`
}

type OperationDetail struct {
	// 实例原始配置信息
	OldInfo []*KeyValue `json:"OldInfo,omitnil,omitempty" name:"OldInfo"`

	// 实例更新后配置信息
	NewInfo []*KeyValue `json:"NewInfo,omitnil,omitempty" name:"NewInfo"`
}

type OperationDuration struct {
	// 维护周期，表示周一到周日，可取值[0, 6]
	// 注意：此字段可能返回 null，表示取不到有效值。
	Periods []*uint64 `json:"Periods,omitnil,omitempty" name:"Periods"`

	// 维护开始时间
	TimeStart *string `json:"TimeStart,omitnil,omitempty" name:"TimeStart"`

	// 维护结束时间
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// 时区，以UTC形式表示
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`
}

type OperationDurationUpdated struct {
	// 维护周期，表示周一到周日，可取值[0, 6]
	Periods []*uint64 `json:"Periods,omitnil,omitempty" name:"Periods"`

	// 维护开始时间
	TimeStart *string `json:"TimeStart,omitnil,omitempty" name:"TimeStart"`

	// 维护结束时间
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// 时区，以UTC形式表示
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// ES集群ID数组
	MoreInstances []*string `json:"MoreInstances,omitnil,omitempty" name:"MoreInstances"`
}

type OptionalWebServiceInfo struct {
	// 类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 公网url
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicUrl *string `json:"PublicUrl,omitnil,omitempty" name:"PublicUrl"`

	// 内网url
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateUrl *string `json:"PrivateUrl,omitnil,omitempty" name:"PrivateUrl"`

	// 公网访问权限
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// 内网访问权限
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateAccess *string `json:"PrivateAccess,omitnil,omitempty" name:"PrivateAccess"`

	// 版本号
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// web服务内网vip
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivateVip *string `json:"PrivateVip,omitnil,omitempty" name:"PrivateVip"`

	// 自定义cerebro内网url
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomPrivateUrl *string `json:"CustomPrivateUrl,omitnil,omitempty" name:"CustomPrivateUrl"`
}

type OtherConfig struct {
	// es的yml额外配置
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// es的jvm heap config
	JvmHeapConfig *string `json:"JvmHeapConfig,omitnil,omitempty" name:"JvmHeapConfig"`
}

type OutboundPublicAcl struct {
	// 允许节点出站访问的节点类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 允许节点出站访问的白名单
	// 注意：此字段可能返回 null，表示取不到有效值。
	WhiteHostList []*string `json:"WhiteHostList,omitnil,omitempty" name:"WhiteHostList"`
}

type PodLabel struct {
	// 标签键，支持大小写字母、数字、以及-_./，最多支持63个字符
	LabelKey *string `json:"LabelKey,omitnil,omitempty" name:"LabelKey"`

	// 标签值，支持大小写字母、数字、以及-_./，最多支持63个字符
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`
}

type ProcessDetail struct {
	// <p>已完成数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Completed *int64 `json:"Completed,omitnil,omitempty" name:"Completed"`

	// <p>剩余数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remain *int64 `json:"Remain,omitnil,omitempty" name:"Remain"`

	// <p>总数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>任务类型：<br>60：重启型任务<br>70：分片迁移型任务<br>80：节点变配任务</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>预估剩余时间</p><p>单位：秒</p>
	EstimatedTimeRemaining *int64 `json:"EstimatedTimeRemaining,omitnil,omitempty" name:"EstimatedTimeRemaining"`
}

// Predefined struct for user
type QueryIpTraceLogRequestParams struct {
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>起始偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>访问IP</p>
	RemoteIp []*string `json:"RemoteIp,omitnil,omitempty" name:"RemoteIp"`

	// <p>Request/Response 请求/返回, 非必填</p>
	TraceType []*string `json:"TraceType,omitnil,omitempty" name:"TraceType"`

	// <p>Public/Private 公网访问/内网访问, 非必填</p>
	NetType []*string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>POST/GET/PUT/DELETE/HEAD/OPTIONS/PATCH/CONNECT/TRACE/CONNECT等, 非必填</p>
	ReqTypeOrRspStatus []*string `json:"ReqTypeOrRspStatus,omitnil,omitempty" name:"ReqTypeOrRspStatus"`

	// <p>关键字模糊查询，支持Lucene Query String</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>Uri搜索</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>集群节点IP</p>
	NodeIp []*string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

type QueryIpTraceLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>起始偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据条数</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>访问IP</p>
	RemoteIp []*string `json:"RemoteIp,omitnil,omitempty" name:"RemoteIp"`

	// <p>Request/Response 请求/返回, 非必填</p>
	TraceType []*string `json:"TraceType,omitnil,omitempty" name:"TraceType"`

	// <p>Public/Private 公网访问/内网访问, 非必填</p>
	NetType []*string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>POST/GET/PUT/DELETE/HEAD/OPTIONS/PATCH/CONNECT/TRACE/CONNECT等, 非必填</p>
	ReqTypeOrRspStatus []*string `json:"ReqTypeOrRspStatus,omitnil,omitempty" name:"ReqTypeOrRspStatus"`

	// <p>关键字模糊查询，支持Lucene Query String</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>Uri搜索</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>集群节点IP</p>
	NodeIp []*string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`
}

func (r *QueryIpTraceLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryIpTraceLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "RemoteIp")
	delete(f, "TraceType")
	delete(f, "NetType")
	delete(f, "ReqTypeOrRspStatus")
	delete(f, "SearchKey")
	delete(f, "Uri")
	delete(f, "NodeIp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryIpTraceLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryIpTraceLogResponseParams struct {
	// <p>总数</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>IP溯源日志列表</p>
	IpTraceLogList []*IpTraceLogEntry `json:"IpTraceLogList,omitnil,omitempty" name:"IpTraceLogList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryIpTraceLogResponse struct {
	*tchttp.BaseResponse
	Response *QueryIpTraceLogResponseParams `json:"Response"`
}

func (r *QueryIpTraceLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryIpTraceLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryZoneResourceForLogstashRequestParams struct {
	// 要检查的可用区
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`
}

type QueryZoneResourceForLogstashRequest struct {
	*tchttp.BaseRequest
	
	// 要检查的可用区
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`
}

func (r *QueryZoneResourceForLogstashRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryZoneResourceForLogstashRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Zones")
	delete(f, "ChargeType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryZoneResourceForLogstashRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryZoneResourceForLogstashResponseParams struct {
	// 可用区资源描述列表
	ZoneResources []*LogstashZoneResource `json:"ZoneResources,omitnil,omitempty" name:"ZoneResources"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryZoneResourceForLogstashResponse struct {
	*tchttp.BaseResponse
	Response *QueryZoneResourceForLogstashResponseParams `json:"Response"`
}

func (r *QueryZoneResourceForLogstashResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryZoneResourceForLogstashResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryZoneResourceRequestParams struct {
	// 要检查的可用区
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// 操作类型（create数据节点创建，masterCreate专用主节点创建，scaleUp数据节点纵向扩容，masterAdd添加专用主节点，masterScaleUp专用主节点纵向扩容）
	OptType *string `json:"OptType,omitnil,omitempty" name:"OptType"`

	// 实例ID(变配检查需要传递)
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 集群部署方式
	// <li>0, 单可用区部署</li>
	// <li>1, 多可用区部署</li>
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// ES版本号如5.6.4，6.4.3，6.8.2，7.5.1
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// cdcId，使用cdc子网时传递
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`
}

type QueryZoneResourceRequest struct {
	*tchttp.BaseRequest
	
	// 要检查的可用区
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// 操作类型（create数据节点创建，masterCreate专用主节点创建，scaleUp数据节点纵向扩容，masterAdd添加专用主节点，masterScaleUp专用主节点纵向扩容）
	OptType *string `json:"OptType,omitnil,omitempty" name:"OptType"`

	// 实例ID(变配检查需要传递)
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 集群部署方式
	// <li>0, 单可用区部署</li>
	// <li>1, 多可用区部署</li>
	DeployMode *uint64 `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// 计费类型<li>PREPAID：预付费，即包年包月</li><li>POSTPAID_BY_HOUR：按小时后付费</li>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// ES版本号如5.6.4，6.4.3，6.8.2，7.5.1
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// cdcId，使用cdc子网时传递
	CdcId *string `json:"CdcId,omitnil,omitempty" name:"CdcId"`
}

func (r *QueryZoneResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryZoneResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Zones")
	delete(f, "OptType")
	delete(f, "InstanceId")
	delete(f, "DeployMode")
	delete(f, "ChargeType")
	delete(f, "EsVersion")
	delete(f, "CdcId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryZoneResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryZoneResourceResponseParams struct {
	// 可用区资源描述列表
	ZoneResources []*ZoneResource `json:"ZoneResources,omitnil,omitempty" name:"ZoneResources"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryZoneResourceResponse struct {
	*tchttp.BaseResponse
	Response *QueryZoneResourceResponseParams `json:"Response"`
}

func (r *QueryZoneResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryZoneResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RegionsData struct {
	// 地域英文名
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 地域中文名
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`
}

// Predefined struct for user
type RequestInstancesByGetRequestParams struct {
	// <p>集群id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>请求路径</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>调用方</p>
	Caller *string `json:"Caller,omitnil,omitempty" name:"Caller"`
}

type RequestInstancesByGetRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>请求路径</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>调用方</p>
	Caller *string `json:"Caller,omitnil,omitempty" name:"Caller"`
}

func (r *RequestInstancesByGetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestInstancesByGetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Uri")
	delete(f, "Caller")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RequestInstancesByGetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestInstancesByGetResponseParams struct {
	// <p>集群返回信息</p>
	Detail *string `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RequestInstancesByGetResponse struct {
	*tchttp.BaseResponse
	Response *RequestInstancesByGetResponseParams `json:"Response"`
}

func (r *RequestInstancesByGetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestInstancesByGetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestInstancesRequestParams struct {

}

type RequestInstancesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *RequestInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RequestInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestInstancesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RequestInstancesResponse struct {
	*tchttp.BaseResponse
	Response *RequestInstancesResponseParams `json:"Response"`
}

func (r *RequestInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartInstanceRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否强制重启<li>true：强制重启</li><li>false：不强制重启</li>默认false</p>
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// <p>重启模式：0 滚动重启； 1 全量重启</p>
	RestartMode *int64 `json:"RestartMode,omitnil,omitempty" name:"RestartMode"`

	// <p>重启时选择是否升级内核patch版本</p>
	UpgradeKernel *bool `json:"UpgradeKernel,omitnil,omitempty" name:"UpgradeKernel"`

	// <p>是否启用灰度升级功能</p>
	EnableGrayUpgrade *bool `json:"EnableGrayUpgrade,omitnil,omitempty" name:"EnableGrayUpgrade"`

	// <p>是否接受灰度流程导致集群不健康风险，如yellow状态</p>
	AcceptUnhealthyRisk *bool `json:"AcceptUnhealthyRisk,omitnil,omitempty" name:"AcceptUnhealthyRisk"`
}

type RestartInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>是否强制重启<li>true：强制重启</li><li>false：不强制重启</li>默认false</p>
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// <p>重启模式：0 滚动重启； 1 全量重启</p>
	RestartMode *int64 `json:"RestartMode,omitnil,omitempty" name:"RestartMode"`

	// <p>重启时选择是否升级内核patch版本</p>
	UpgradeKernel *bool `json:"UpgradeKernel,omitnil,omitempty" name:"UpgradeKernel"`

	// <p>是否启用灰度升级功能</p>
	EnableGrayUpgrade *bool `json:"EnableGrayUpgrade,omitnil,omitempty" name:"EnableGrayUpgrade"`

	// <p>是否接受灰度流程导致集群不健康风险，如yellow状态</p>
	AcceptUnhealthyRisk *bool `json:"AcceptUnhealthyRisk,omitnil,omitempty" name:"AcceptUnhealthyRisk"`
}

func (r *RestartInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ForceRestart")
	delete(f, "RestartMode")
	delete(f, "UpgradeKernel")
	delete(f, "EnableGrayUpgrade")
	delete(f, "AcceptUnhealthyRisk")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestartInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestartInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RestartInstanceResponseParams `json:"Response"`
}

func (r *RestartInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartKibanaRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type RestartKibanaRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *RestartKibanaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartKibanaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestartKibanaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartKibanaResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestartKibanaResponse struct {
	*tchttp.BaseResponse
	Response *RestartKibanaResponseParams `json:"Response"`
}

func (r *RestartKibanaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartKibanaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartLogstashInstanceRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 重启类型，0全量重启，1滚动重启
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type RestartLogstashInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 重启类型，0全量重启，1滚动重启
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *RestartLogstashInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartLogstashInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestartLogstashInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartLogstashInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestartLogstashInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RestartLogstashInstanceResponseParams `json:"Response"`
}

func (r *RestartLogstashInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartLogstashInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartNodesRequestParams struct {
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 节点名称列表
	NodeNames []*string `json:"NodeNames,omitnil,omitempty" name:"NodeNames"`

	// 是否强制重启
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 可选重启模式"in-place","blue-green"，分别表示重启，蓝绿重启；默认值为"in-place"
	RestartMode *string `json:"RestartMode,omitnil,omitempty" name:"RestartMode"`

	// 节点状态，在蓝绿模式中使用；离线节点蓝绿有风险
	IsOffline *bool `json:"IsOffline,omitnil,omitempty" name:"IsOffline"`

	// cvm延迟上架时间
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// 分片迁移并发数
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// 分片迁移并发速度
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// 是否开启置放群组异步任务
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// 置放群组异步任务时间段
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// 事件id列表
	EventTypeIds []*string `json:"EventTypeIds,omitnil,omitempty" name:"EventTypeIds"`
}

type RestartNodesRequest struct {
	*tchttp.BaseRequest
	
	// 集群实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 节点名称列表
	NodeNames []*string `json:"NodeNames,omitnil,omitempty" name:"NodeNames"`

	// 是否强制重启
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 可选重启模式"in-place","blue-green"，分别表示重启，蓝绿重启；默认值为"in-place"
	RestartMode *string `json:"RestartMode,omitnil,omitempty" name:"RestartMode"`

	// 节点状态，在蓝绿模式中使用；离线节点蓝绿有风险
	IsOffline *bool `json:"IsOffline,omitnil,omitempty" name:"IsOffline"`

	// cvm延迟上架时间
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// 分片迁移并发数
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// 分片迁移并发速度
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// 是否开启置放群组异步任务
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// 置放群组异步任务时间段
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// 事件id列表
	EventTypeIds []*string `json:"EventTypeIds,omitnil,omitempty" name:"EventTypeIds"`
}

func (r *RestartNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "NodeNames")
	delete(f, "ForceRestart")
	delete(f, "RestartMode")
	delete(f, "IsOffline")
	delete(f, "CvmDelayOnlineTime")
	delete(f, "ShardAllocationConcurrents")
	delete(f, "ShardAllocationBytes")
	delete(f, "EnableScheduleRecoverGroup")
	delete(f, "EnableScheduleOperationDuration")
	delete(f, "EventTypeIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestartNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartNodesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestartNodesResponse struct {
	*tchttp.BaseResponse
	Response *RestartNodesResponseParams `json:"Response"`
}

func (r *RestartNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestoreClusterSnapshotRequestParams struct {
	// <p>集群实例Id，格式：es-xxxx</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>仓库名称</p>
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// <p>集群快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>目标集群实例Id，格式：es-xxxx，如果是恢复到本地，则和InstanceId一致</p>
	TargetInstanceId *string `json:"TargetInstanceId,omitnil,omitempty" name:"TargetInstanceId"`

	// <p>elastic用户名对应的密码信息</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>要在所有恢复的索引中添加或更改的设置的逗号分隔列表。使用此参数可以在恢复快照时覆盖索引设置。</p>
	IndexSettings *string `json:"IndexSettings,omitnil,omitempty" name:"IndexSettings"`

	// <p>不应从快照还原的以逗号分隔的索引设置列表。</p>
	IncludeGlobalState []*string `json:"IncludeGlobalState,omitnil,omitempty" name:"IncludeGlobalState"`

	// <p>需要恢复的索引名称，非必填，为空则表示恢复所有</p><p>支持传多个索引名称</p>
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>如果为 false，则如果快照中包含的一个或多个索引没有所有主分片可用，则整个恢复操作将失败。默认为 false,</p><p>如果为 true，则允许恢复具有不可用分片的索引的部分快照。只有成功包含在快照中的分片才会被恢复。所有丢失的碎片将被重新创建为空</p>
	Partial *string `json:"Partial,omitnil,omitempty" name:"Partial"`

	// <p>快照恢复速率（单位mb）</p>
	MaxRestorePerSec *string `json:"MaxRestorePerSec,omitnil,omitempty" name:"MaxRestorePerSec"`
}

type RestoreClusterSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群实例Id，格式：es-xxxx</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>仓库名称</p>
	RepositoryName *string `json:"RepositoryName,omitnil,omitempty" name:"RepositoryName"`

	// <p>集群快照名称</p>
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>目标集群实例Id，格式：es-xxxx，如果是恢复到本地，则和InstanceId一致</p>
	TargetInstanceId *string `json:"TargetInstanceId,omitnil,omitempty" name:"TargetInstanceId"`

	// <p>elastic用户名对应的密码信息</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>要在所有恢复的索引中添加或更改的设置的逗号分隔列表。使用此参数可以在恢复快照时覆盖索引设置。</p>
	IndexSettings *string `json:"IndexSettings,omitnil,omitempty" name:"IndexSettings"`

	// <p>不应从快照还原的以逗号分隔的索引设置列表。</p>
	IncludeGlobalState []*string `json:"IncludeGlobalState,omitnil,omitempty" name:"IncludeGlobalState"`

	// <p>需要恢复的索引名称，非必填，为空则表示恢复所有</p><p>支持传多个索引名称</p>
	Indices *string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>如果为 false，则如果快照中包含的一个或多个索引没有所有主分片可用，则整个恢复操作将失败。默认为 false,</p><p>如果为 true，则允许恢复具有不可用分片的索引的部分快照。只有成功包含在快照中的分片才会被恢复。所有丢失的碎片将被重新创建为空</p>
	Partial *string `json:"Partial,omitnil,omitempty" name:"Partial"`

	// <p>快照恢复速率（单位mb）</p>
	MaxRestorePerSec *string `json:"MaxRestorePerSec,omitnil,omitempty" name:"MaxRestorePerSec"`
}

func (r *RestoreClusterSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestoreClusterSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RepositoryName")
	delete(f, "SnapshotName")
	delete(f, "TargetInstanceId")
	delete(f, "Password")
	delete(f, "IndexSettings")
	delete(f, "IncludeGlobalState")
	delete(f, "Indices")
	delete(f, "Partial")
	delete(f, "MaxRestorePerSec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestoreClusterSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestoreClusterSnapshotResponseParams struct {
	// <p>集群实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestoreClusterSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *RestoreClusterSnapshotResponseParams `json:"Response"`
}

func (r *RestoreClusterSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestoreClusterSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SaveAndDeployLogstashPipelineRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例管道信息
	Pipeline *LogstashPipeline `json:"Pipeline,omitnil,omitempty" name:"Pipeline"`

	// 操作类型<li>1：只保存</li><li>2：保存并部署</li>
	OpType *uint64 `json:"OpType,omitnil,omitempty" name:"OpType"`
}

type SaveAndDeployLogstashPipelineRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例管道信息
	Pipeline *LogstashPipeline `json:"Pipeline,omitnil,omitempty" name:"Pipeline"`

	// 操作类型<li>1：只保存</li><li>2：保存并部署</li>
	OpType *uint64 `json:"OpType,omitnil,omitempty" name:"OpType"`
}

func (r *SaveAndDeployLogstashPipelineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SaveAndDeployLogstashPipelineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Pipeline")
	delete(f, "OpType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SaveAndDeployLogstashPipelineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SaveAndDeployLogstashPipelineResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SaveAndDeployLogstashPipelineResponse struct {
	*tchttp.BaseResponse
	Response *SaveAndDeployLogstashPipelineResponseParams `json:"Response"`
}

func (r *SaveAndDeployLogstashPipelineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SaveAndDeployLogstashPipelineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchServerlessSpaceDataRequestParams struct {
	// <p>space空间id</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>请求url</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>method</p><p>枚举值：</p><ul><li>GET： get请求</li><li>POST： post请求</li><li>PUT： put请求</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>请求体</p>
	Body *string `json:"Body,omitnil,omitempty" name:"Body"`
}

type SearchServerlessSpaceDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>space空间id</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>请求url</p>
	Uri *string `json:"Uri,omitnil,omitempty" name:"Uri"`

	// <p>method</p><p>枚举值：</p><ul><li>GET： get请求</li><li>POST： post请求</li><li>PUT： put请求</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>请求体</p>
	Body *string `json:"Body,omitnil,omitempty" name:"Body"`
}

func (r *SearchServerlessSpaceDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchServerlessSpaceDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "Uri")
	delete(f, "Method")
	delete(f, "Body")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchServerlessSpaceDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchServerlessSpaceDataResponseParams struct {
	// <p>请求状态</p>
	HttpStatus *int64 `json:"HttpStatus,omitnil,omitempty" name:"HttpStatus"`

	// <p>返回结果</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchServerlessSpaceDataResponse struct {
	*tchttp.BaseResponse
	Response *SearchServerlessSpaceDataResponseParams `json:"Response"`
}

func (r *SearchServerlessSpaceDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchServerlessSpaceDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ServerlessDi struct {
	// 数据链路采集源类型，如cvm_collector、tke_collector
	DiSourceType *string `json:"DiSourceType,omitnil,omitempty" name:"DiSourceType"`

	// cvm数据源
	DiSourceCvm *DiSourceCvm `json:"DiSourceCvm,omitnil,omitempty" name:"DiSourceCvm"`

	// tke数据源
	DiSourceTke *DiSourceTke `json:"DiSourceTke,omitnil,omitempty" name:"DiSourceTke"`
}

type ServerlessIndexMetaField struct {
	// 索引所属集群APP ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 索引名
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// 索引元数据JSON
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexMetaJson *string `json:"IndexMetaJson,omitnil,omitempty" name:"IndexMetaJson"`

	// 索引文档数
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexDocs *int64 `json:"IndexDocs,omitnil,omitempty" name:"IndexDocs"`

	// 索引存储大小，单位Byte
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexStorage *int64 `json:"IndexStorage,omitnil,omitempty" name:"IndexStorage"`

	// 索引创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexCreateTime *string `json:"IndexCreateTime,omitnil,omitempty" name:"IndexCreateTime"`

	// 索引实例ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 索引自治字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexOptionsField *ServerlessIndexOptionsField `json:"IndexOptionsField,omitnil,omitempty" name:"IndexOptionsField"`

	// 索引配置字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexSettingsField *ServerlessIndexSettingsField `json:"IndexSettingsField,omitnil,omitempty" name:"IndexSettingsField"`

	// 索引所属连接相关信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexNetworkField *ServerlessIndexNetworkField `json:"IndexNetworkField,omitnil,omitempty" name:"IndexNetworkField"`

	// Kibana公网域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaUrl *string `json:"KibanaUrl,omitnil,omitempty" name:"KibanaUrl"`

	// Kibana内网域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPrivateUrl *string `json:"KibanaPrivateUrl,omitnil,omitempty" name:"KibanaPrivateUrl"`

	// 索引内网访问地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexAccessUrl *string `json:"IndexAccessUrl,omitnil,omitempty" name:"IndexAccessUrl"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 索引空间ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// 索引空间名
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// 存储类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageType *int64 `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 标签信息
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// 索引流量，单位byte
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexTraffic *float64 `json:"IndexTraffic,omitnil,omitempty" name:"IndexTraffic"`
}

type ServerlessIndexNetworkField struct {
	// 地域
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 区域
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// vpc唯一ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcUid *string `json:"VpcUid,omitnil,omitempty" name:"VpcUid"`

	// 子网唯一ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetUid *string `json:"SubnetUid,omitnil,omitempty" name:"SubnetUid"`

	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 密码
	// 注意：此字段可能返回 null，表示取不到有效值。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type ServerlessIndexOptionsField struct {
	// 过期时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireMaxAge *string `json:"ExpireMaxAge,omitnil,omitempty" name:"ExpireMaxAge"`

	// 时间分区字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimestampField *string `json:"TimestampField,omitnil,omitempty" name:"TimestampField"`

	// 标准存储时长
	// 注意：此字段可能返回 null，表示取不到有效值。
	SinkCycleAge *string `json:"SinkCycleAge,omitnil,omitempty" name:"SinkCycleAge"`

	// 标准存储时长
	// 注意：此字段可能返回 null，表示取不到有效值。
	StandardStorageAge *string `json:"StandardStorageAge,omitnil,omitempty" name:"StandardStorageAge"`
}

type ServerlessIndexSettingsField struct {
	// 索引主分片数
	// 注意：此字段可能返回 null，表示取不到有效值。
	NumberOfShards *string `json:"NumberOfShards,omitnil,omitempty" name:"NumberOfShards"`

	// 索引刷新频率
	// 注意：此字段可能返回 null，表示取不到有效值。
	RefreshInterval *string `json:"RefreshInterval,omitnil,omitempty" name:"RefreshInterval"`

	// 自定义参数
	CustomSetting *string `json:"CustomSetting,omitnil,omitempty" name:"CustomSetting"`
}

type ServerlessSpace struct {
	// <p>Serverless索引空间ID</p>
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// <p>Serverless索引空间名</p>
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// <p>Serverless索引空间状态</p><p>枚举值：</p><ul><li>0： 创建中</li><li>1： 正常</li><li>2： 流程中</li><li>-3： 已删除</li><li>-4： 隔离中</li></ul>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>创建日期</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>空间内索引数量</p>
	IndexCount *int64 `json:"IndexCount,omitnil,omitempty" name:"IndexCount"`

	// <p>kibana公网uri</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaUrl *string `json:"KibanaUrl,omitnil,omitempty" name:"KibanaUrl"`

	// <p>kibana内网url</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPrivateUrl *string `json:"KibanaPrivateUrl,omitnil,omitempty" name:"KibanaPrivateUrl"`

	// <p>空间内网访问地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexAccessUrl *string `json:"IndexAccessUrl,omitnil,omitempty" name:"IndexAccessUrl"`

	// <p>空间白名单</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaPublicAcl *EsAcl `json:"KibanaPublicAcl,omitnil,omitempty" name:"KibanaPublicAcl"`

	// <p>空间检索分析域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaEmbedUrl *string `json:"KibanaEmbedUrl,omitnil,omitempty" name:"KibanaEmbedUrl"`

	// <p>数据联路</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiDataList *DiData `json:"DiDataList,omitnil,omitempty" name:"DiDataList"`

	// <p>空间vpc信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcInfo []*VpcInfo `json:"VpcInfo,omitnil,omitempty" name:"VpcInfo"`

	// <p>地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>可用区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>kibana公网开关，0关闭，1开启</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableKibanaPublicAccess *int64 `json:"EnableKibanaPublicAccess,omitnil,omitempty" name:"EnableKibanaPublicAccess"`

	// <p>kibana内网开关，0关闭，1开启</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableKibanaPrivateAccess *int64 `json:"EnableKibanaPrivateAccess,omitnil,omitempty" name:"EnableKibanaPrivateAccess"`

	// <p>空间所属appid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>//默认en， 可选zh-CN</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KibanaLanguage *string `json:"KibanaLanguage,omitnil,omitempty" name:"KibanaLanguage"`

	// <p>0</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterType *int64 `json:"ClusterType,omitnil,omitempty" name:"ClusterType"`

	// <p>空间标签信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagList []*TagInfo `json:"TagList,omitnil,omitempty" name:"TagList"`

	// <p>是否开启mcp服务</p>
	EnableMcpAccess *int64 `json:"EnableMcpAccess,omitnil,omitempty" name:"EnableMcpAccess"`

	// <p>mcp的访问地址</p>
	McpAccess *string `json:"McpAccess,omitnil,omitempty" name:"McpAccess"`
}

type ServerlessSpaceUser struct {
	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 用户密码
	// 注意：此字段可能返回 null，表示取不到有效值。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 用户状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 有权限的索引数组
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndicesScope []*string `json:"IndicesScope,omitnil,omitempty" name:"IndicesScope"`

	// 权限类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	PrivilegeType *int64 `json:"PrivilegeType,omitnil,omitempty" name:"PrivilegeType"`
}

type SettingDetail struct {
	// 配置key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 配置当前值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 配置处理建议
	Advise *string `json:"Advise,omitnil,omitempty" name:"Advise"`
}

type Snapshots struct {
	// <p>快照名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SnapshotName *string `json:"SnapshotName,omitnil,omitempty" name:"SnapshotName"`

	// <p>快照Uuid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uuid *string `json:"Uuid,omitnil,omitempty" name:"Uuid"`

	// <p>仓库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Repository *string `json:"Repository,omitnil,omitempty" name:"Repository"`

	// <p>该快照所属集群的版本号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>备份的索引列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Indices []*string `json:"Indices,omitnil,omitempty" name:"Indices"`

	// <p>备份的datastream列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataStreams []*string `json:"DataStreams,omitnil,omitempty" name:"DataStreams"`

	// <p>备份的状态</p><p>FAILED            备份失败</p><p>IN_PROGRESS 备份执行中</p><p>PARTIAL          备份部分成功，部分失败，备份失败的索引和原因会在Failures字段中展示</p><p>SUCCESS     备份成功</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>快照备份的开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>快照备份的结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>快照备份的耗时时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DurationInMillis *int64 `json:"DurationInMillis,omitnil,omitempty" name:"DurationInMillis"`

	// <p>备份的总分片数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalShards *int64 `json:"TotalShards,omitnil,omitempty" name:"TotalShards"`

	// <p>备份失败的分片数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedShards *int64 `json:"FailedShards,omitnil,omitempty" name:"FailedShards"`

	// <p>备份成功的分片数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SuccessfulShards *int64 `json:"SuccessfulShards,omitnil,omitempty" name:"SuccessfulShards"`

	// <p>备份失败的索引分片和失败原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Failures []*Failures `json:"Failures,omitnil,omitempty" name:"Failures"`

	// <p>是否用户备份</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserBackUp *string `json:"UserBackUp,omitnil,omitempty" name:"UserBackUp"`

	// <p>0 腾讯云仓库; 1 客户仓库</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EsRepositoryType *uint64 `json:"EsRepositoryType,omitnil,omitempty" name:"EsRepositoryType"`

	// <p>托管快照仓库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PaasEsRepository *string `json:"PaasEsRepository,omitnil,omitempty" name:"PaasEsRepository"`

	// <p>客户快照仓库名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserEsRepository *string `json:"UserEsRepository,omitnil,omitempty" name:"UserEsRepository"`

	// <p>快照存储周期 单位天，范围[0, INF), 如果没有设置则默认7天</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageDuration *uint64 `json:"StorageDuration,omitnil,omitempty" name:"StorageDuration"`

	// <p>自动备份频率, 如果是0,则等效24</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoBackupInterval *uint64 `json:"AutoBackupInterval,omitnil,omitempty" name:"AutoBackupInterval"`

	// <p>备份锁定 0 不锁定; 1 锁定</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosRetention *uint64 `json:"CosRetention,omitnil,omitempty" name:"CosRetention"`

	// <p>锁定截止日期 2022-12-10T08:34:48.000Z</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetainUntilDate *string `json:"RetainUntilDate,omitnil,omitempty" name:"RetainUntilDate"`

	// <p>锁定宽限期,单位天</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetentionGraceTime *uint64 `json:"RetentionGraceTime,omitnil,omitempty" name:"RetentionGraceTime"`

	// <p>是否已经备份锁定 0 不锁定; 1 锁定</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsLocked *uint64 `json:"IsLocked,omitnil,omitempty" name:"IsLocked"`

	// <p>跨地域备份 0 不跨地域; 1 跨地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RemoteCos *uint64 `json:"RemoteCos,omitnil,omitempty" name:"RemoteCos"`

	// <p>跨地域备份地域名称 ap-guangzhou</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RemoteCosRegion *string `json:"RemoteCosRegion,omitnil,omitempty" name:"RemoteCosRegion"`

	// <p>备份加密 0 不加密; 1 加密</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CosEncryption *uint64 `json:"CosEncryption,omitnil,omitempty" name:"CosEncryption"`

	// <p>kms密钥</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKey *string `json:"KmsKey,omitnil,omitempty" name:"KmsKey"`

	// <p>策略名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// <p>cos多AZ备份 0 单AZ; 1 多AZ</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MultiAz *uint64 `json:"MultiAz,omitnil,omitempty" name:"MultiAz"`

	// <p>每节点写入仓库的最大速度 max_snapshot_bytes_per_sec, 默认40m</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxSnapshotPerSec *string `json:"MaxSnapshotPerSec,omitnil,omitempty" name:"MaxSnapshotPerSec"`

	// <p>实例ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

// Predefined struct for user
type StartLogstashPipelinesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

type StartLogstashPipelinesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

func (r *StartLogstashPipelinesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartLogstashPipelinesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "PipelineIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StartLogstashPipelinesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StartLogstashPipelinesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StartLogstashPipelinesResponse struct {
	*tchttp.BaseResponse
	Response *StartLogstashPipelinesResponseParams `json:"Response"`
}

func (r *StartLogstashPipelinesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StartLogstashPipelinesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopLogstashPipelinesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

type StopLogstashPipelinesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 管道ID列表
	PipelineIds []*string `json:"PipelineIds,omitnil,omitempty" name:"PipelineIds"`
}

func (r *StopLogstashPipelinesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopLogstashPipelinesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "PipelineIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopLogstashPipelinesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopLogstashPipelinesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopLogstashPipelinesResponse struct {
	*tchttp.BaseResponse
	Response *StopLogstashPipelinesResponseParams `json:"Response"`
}

func (r *StopLogstashPipelinesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopLogstashPipelinesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SubTaskDetail struct {
	// 子任务名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 子任务结果
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 子任务错误信息
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// 子任务类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 子任务状态，0处理中 1成功 -1失败
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 升级检查失败的索引名
	FailedIndices []*string `json:"FailedIndices,omitnil,omitempty" name:"FailedIndices"`

	// 子任务结束时间
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// 子任务等级，1警告 2失败
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`
}

type TagInfo struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TaskDetail struct {
	// 任务名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务进度
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 任务完成时间
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// 子任务
	SubTasks []*SubTaskDetail `json:"SubTasks,omitnil,omitempty" name:"SubTasks"`

	// 任务花费时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ElapsedTime *int64 `json:"ElapsedTime,omitnil,omitempty" name:"ElapsedTime"`

	// 任务进度详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessInfo *ProcessDetail `json:"ProcessInfo,omitnil,omitempty" name:"ProcessInfo"`
}

// Predefined struct for user
type UpdateDiagnoseSettingsRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 0：开启智能运维；-1：关闭智能运维
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 智能运维每天定时巡检时间，时间格式为HH:00:00，例如15:00:00
	CronTime *string `json:"CronTime,omitnil,omitempty" name:"CronTime"`
}

type UpdateDiagnoseSettingsRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 0：开启智能运维；-1：关闭智能运维
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 智能运维每天定时巡检时间，时间格式为HH:00:00，例如15:00:00
	CronTime *string `json:"CronTime,omitnil,omitempty" name:"CronTime"`
}

func (r *UpdateDiagnoseSettingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDiagnoseSettingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Status")
	delete(f, "CronTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDiagnoseSettingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDiagnoseSettingsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDiagnoseSettingsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDiagnoseSettingsResponseParams `json:"Response"`
}

func (r *UpdateDiagnoseSettingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDiagnoseSettingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDictionariesRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 安装时填IK分词主词典COS地址，删除时填词典名如test.dic
	IkMainDicts []*string `json:"IkMainDicts,omitnil,omitempty" name:"IkMainDicts"`

	// 安装时填IK分词停用词词典COS地址，删除时填词典名如test.dic
	IkStopwords []*string `json:"IkStopwords,omitnil,omitempty" name:"IkStopwords"`

	// 安装时填同义词词典COS地址，删除时填词典名如test.dic
	Synonym []*string `json:"Synonym,omitnil,omitempty" name:"Synonym"`

	// 安装时填QQ分词词典COS地址，删除时填词典名如test.dic
	QQDict []*string `json:"QQDict,omitnil,omitempty" name:"QQDict"`

	// 0：安装；1：删除。默认值0
	UpdateType *int64 `json:"UpdateType,omitnil,omitempty" name:"UpdateType"`

	// 是否强制重启集群。默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

type UpdateDictionariesRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 安装时填IK分词主词典COS地址，删除时填词典名如test.dic
	IkMainDicts []*string `json:"IkMainDicts,omitnil,omitempty" name:"IkMainDicts"`

	// 安装时填IK分词停用词词典COS地址，删除时填词典名如test.dic
	IkStopwords []*string `json:"IkStopwords,omitnil,omitempty" name:"IkStopwords"`

	// 安装时填同义词词典COS地址，删除时填词典名如test.dic
	Synonym []*string `json:"Synonym,omitnil,omitempty" name:"Synonym"`

	// 安装时填QQ分词词典COS地址，删除时填词典名如test.dic
	QQDict []*string `json:"QQDict,omitnil,omitempty" name:"QQDict"`

	// 0：安装；1：删除。默认值0
	UpdateType *int64 `json:"UpdateType,omitnil,omitempty" name:"UpdateType"`

	// 是否强制重启集群。默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

func (r *UpdateDictionariesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDictionariesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "IkMainDicts")
	delete(f, "IkStopwords")
	delete(f, "Synonym")
	delete(f, "QQDict")
	delete(f, "UpdateType")
	delete(f, "ForceRestart")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDictionariesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDictionariesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDictionariesResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDictionariesResponseParams `json:"Response"`
}

func (r *UpdateDictionariesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDictionariesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateIndexRequestParams struct {
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>更新的索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>更新的索引名</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>更新的索引元数据JSON，如mappings、settings</p>
	UpdateMetaJson *string `json:"UpdateMetaJson,omitnil,omitempty" name:"UpdateMetaJson"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>是否滚动后备索引</p>
	RolloverBackingIndex *bool `json:"RolloverBackingIndex,omitnil,omitempty" name:"RolloverBackingIndex"`

	// <p>是否为取回完全卸载索引</p>
	MountIndex *bool `json:"MountIndex,omitnil,omitempty" name:"MountIndex"`

	// <p>索引Uuid</p>
	IndexUuid *string `json:"IndexUuid,omitnil,omitempty" name:"IndexUuid"`

	// <p>后备索引名</p>
	BackingIndexName *string `json:"BackingIndexName,omitnil,omitempty" name:"BackingIndexName"`
}

type UpdateIndexRequest struct {
	*tchttp.BaseRequest
	
	// <p>ES集群ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>更新的索引类型。auto：自治索引；normal：普通索引</p>
	IndexType *string `json:"IndexType,omitnil,omitempty" name:"IndexType"`

	// <p>更新的索引名</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>更新的索引元数据JSON，如mappings、settings</p>
	UpdateMetaJson *string `json:"UpdateMetaJson,omitnil,omitempty" name:"UpdateMetaJson"`

	// <p>集群访问用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>集群访问密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>是否滚动后备索引</p>
	RolloverBackingIndex *bool `json:"RolloverBackingIndex,omitnil,omitempty" name:"RolloverBackingIndex"`

	// <p>是否为取回完全卸载索引</p>
	MountIndex *bool `json:"MountIndex,omitnil,omitempty" name:"MountIndex"`

	// <p>索引Uuid</p>
	IndexUuid *string `json:"IndexUuid,omitnil,omitempty" name:"IndexUuid"`

	// <p>后备索引名</p>
	BackingIndexName *string `json:"BackingIndexName,omitnil,omitempty" name:"BackingIndexName"`
}

func (r *UpdateIndexRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateIndexRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "IndexType")
	delete(f, "IndexName")
	delete(f, "UpdateMetaJson")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "RolloverBackingIndex")
	delete(f, "MountIndex")
	delete(f, "IndexUuid")
	delete(f, "BackingIndexName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateIndexRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateIndexResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateIndexResponse struct {
	*tchttp.BaseResponse
	Response *UpdateIndexResponseParams `json:"Response"`
}

func (r *UpdateIndexResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateIndexResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateInstancePublicAccessRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 已废弃请使用NodeInfoList
	// 节点个数（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// ES配置项（JSON格式字符串）
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// 默认用户elastic的密码（8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&^*+=_:;,.?]的特殊符号）
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 访问控制列表
	EsAcl *EsAcl `json:"EsAcl,omitnil,omitempty" name:"EsAcl"`

	// 已废弃请使用NodeInfoList
	// 磁盘大小（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 已废弃请使用NodeInfoList
	// 节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 已废弃请使用NodeInfoList
	// 专用主节点个数（只支持3个或5个）
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// 已废弃请使用NodeInfoList
	// 专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// 已废弃请使用NodeInfoList
	// 专用主节点磁盘大小（单位GB系统默认配置为50GB,暂不支持自定义）
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// 更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>当前仅更新EsConfig时需要设置，默认值为false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// COS自动备份信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// 节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// 公网访问状态
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// 公网访问控制列表
	EsPublicAcl *EsPublicAcl `json:"EsPublicAcl,omitnil,omitempty" name:"EsPublicAcl"`

	// Kibana公网访问状态
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// Kibana内网访问状态
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// ES 6.8及以上版本基础版开启或关闭用户认证
	BasicSecurityType *int64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// Kibana内网端口
	KibanaPrivatePort *uint64 `json:"KibanaPrivatePort,omitnil,omitempty" name:"KibanaPrivatePort"`

	// 0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 场景化模板类型 -1：不启用 1：通用 2：日志 3：搜索
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// Kibana配置项（JSON格式字符串）
	KibanaConfig *string `json:"KibanaConfig,omitnil,omitempty" name:"KibanaConfig"`

	// 可视化节点配置
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// 切换到新网络架构
	SwitchPrivateLink *string `json:"SwitchPrivateLink,omitnil,omitempty" name:"SwitchPrivateLink"`

	// 启用Cerebro
	EnableCerebro *bool `json:"EnableCerebro,omitnil,omitempty" name:"EnableCerebro"`

	// Cerebro公网访问状态
	CerebroPublicAccess *string `json:"CerebroPublicAccess,omitnil,omitempty" name:"CerebroPublicAccess"`

	// Cerebro内网访问状态
	CerebroPrivateAccess *string `json:"CerebroPrivateAccess,omitnil,omitempty" name:"CerebroPrivateAccess"`

	// 新增或修改的配置组信息
	EsConfigSet *EsConfigSetInfo `json:"EsConfigSet,omitnil,omitempty" name:"EsConfigSet"`

	// 可维护时间段
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 是否开启Altering 外网告警输出
	KibanaAlteringPublicAccess []*string `json:"KibanaAlteringPublicAccess,omitnil,omitempty" name:"KibanaAlteringPublicAccess"`
}

type UpdateInstancePublicAccessRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 已废弃请使用NodeInfoList
	// 节点个数（2-50个）
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// ES配置项（JSON格式字符串）
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// 默认用户elastic的密码（8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&^*+=_:;,.?]的特殊符号）
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 访问控制列表
	EsAcl *EsAcl `json:"EsAcl,omitnil,omitempty" name:"EsAcl"`

	// 已废弃请使用NodeInfoList
	// 磁盘大小（单位GB）
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 已废弃请使用NodeInfoList
	// 节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 已废弃请使用NodeInfoList
	// 专用主节点个数（只支持3个或5个）
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// 已废弃请使用NodeInfoList
	// 专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// 已废弃请使用NodeInfoList
	// 专用主节点磁盘大小（单位GB系统默认配置为50GB,暂不支持自定义）
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// 更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>当前仅更新EsConfig时需要设置，默认值为false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// COS自动备份信息
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// 节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// 公网访问状态
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// 公网访问控制列表
	EsPublicAcl *EsPublicAcl `json:"EsPublicAcl,omitnil,omitempty" name:"EsPublicAcl"`

	// Kibana公网访问状态
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// Kibana内网访问状态
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// ES 6.8及以上版本基础版开启或关闭用户认证
	BasicSecurityType *int64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// Kibana内网端口
	KibanaPrivatePort *uint64 `json:"KibanaPrivatePort,omitnil,omitempty" name:"KibanaPrivatePort"`

	// 0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// 场景化模板类型 -1：不启用 1：通用 2：日志 3：搜索
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// Kibana配置项（JSON格式字符串）
	KibanaConfig *string `json:"KibanaConfig,omitnil,omitempty" name:"KibanaConfig"`

	// 可视化节点配置
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// 切换到新网络架构
	SwitchPrivateLink *string `json:"SwitchPrivateLink,omitnil,omitempty" name:"SwitchPrivateLink"`

	// 启用Cerebro
	EnableCerebro *bool `json:"EnableCerebro,omitnil,omitempty" name:"EnableCerebro"`

	// Cerebro公网访问状态
	CerebroPublicAccess *string `json:"CerebroPublicAccess,omitnil,omitempty" name:"CerebroPublicAccess"`

	// Cerebro内网访问状态
	CerebroPrivateAccess *string `json:"CerebroPrivateAccess,omitnil,omitempty" name:"CerebroPrivateAccess"`

	// 新增或修改的配置组信息
	EsConfigSet *EsConfigSetInfo `json:"EsConfigSet,omitnil,omitempty" name:"EsConfigSet"`

	// 可维护时间段
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 是否开启Altering 外网告警输出
	KibanaAlteringPublicAccess []*string `json:"KibanaAlteringPublicAccess,omitnil,omitempty" name:"KibanaAlteringPublicAccess"`
}

func (r *UpdateInstancePublicAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateInstancePublicAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "InstanceName")
	delete(f, "NodeNum")
	delete(f, "EsConfig")
	delete(f, "Password")
	delete(f, "EsAcl")
	delete(f, "DiskSize")
	delete(f, "NodeType")
	delete(f, "MasterNodeNum")
	delete(f, "MasterNodeType")
	delete(f, "MasterNodeDiskSize")
	delete(f, "ForceRestart")
	delete(f, "CosBackup")
	delete(f, "NodeInfoList")
	delete(f, "PublicAccess")
	delete(f, "EsPublicAcl")
	delete(f, "KibanaPublicAccess")
	delete(f, "KibanaPrivateAccess")
	delete(f, "BasicSecurityType")
	delete(f, "KibanaPrivatePort")
	delete(f, "ScaleType")
	delete(f, "MultiZoneInfo")
	delete(f, "SceneType")
	delete(f, "KibanaConfig")
	delete(f, "WebNodeTypeInfo")
	delete(f, "SwitchPrivateLink")
	delete(f, "EnableCerebro")
	delete(f, "CerebroPublicAccess")
	delete(f, "CerebroPrivateAccess")
	delete(f, "EsConfigSet")
	delete(f, "OperationDuration")
	delete(f, "KibanaAlteringPublicAccess")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateInstancePublicAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateInstancePublicAccessResponseParams struct {
	// 订单号
	// 注意：此字段可能返回 null，表示取不到有效值。
	DealName *string `json:"DealName,omitnil,omitempty" name:"DealName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateInstancePublicAccessResponse struct {
	*tchttp.BaseResponse
	Response *UpdateInstancePublicAccessResponseParams `json:"Response"`
}

func (r *UpdateInstancePublicAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateInstancePublicAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateInstanceRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>已废弃请使用NodeInfoList<br>节点个数（2-50个）</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>ES配置项（JSON格式字符串）</p>
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// <p>默认用户elastic的密码（8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&amp;^*+=_:;,.?]的特殊符号）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可视化组件（Kibana、Cerebro）的公网访问策略</p>
	EsAcl *EsAcl `json:"EsAcl,omitnil,omitempty" name:"EsAcl"`

	// <p>已废弃请使用NodeInfoList<br>磁盘大小（单位GB）</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>已废弃请使用NodeInfoList<br>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点个数（只支持3个或5个）</p>
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点磁盘大小（单位GB系统默认配置为50GB,暂不支持自定义）</p>
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// <p>更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>当前仅更新EsConfig时需要设置，默认值为false</p>
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// <p>COS自动备份信息</p>
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// <p>节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改</p>
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// <p>ES集群公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// <p>公网访问控制列表</p>
	EsPublicAcl *EsPublicAcl `json:"EsPublicAcl,omitnil,omitempty" name:"EsPublicAcl"`

	// <p>Kibana公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// <p>Kibana内网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// <p>ES 6.8及以上版本基础版开启或关闭用户认证</p>
	BasicSecurityType *int64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>Kibana内网端口</p>
	KibanaPrivatePort *uint64 `json:"KibanaPrivatePort,omitnil,omitempty" name:"KibanaPrivatePort"`

	// <p>0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启</p>
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// <p>多可用区部署</p>
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// <p>场景化模板类型 -1：不启用 1：通用 2：日志 3：搜索</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Kibana配置项（JSON格式字符串）</p>
	KibanaConfig *string `json:"KibanaConfig,omitnil,omitempty" name:"KibanaConfig"`

	// <p>可视化节点配置</p>
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// <p>切换到新网络架构</p>
	SwitchPrivateLink *string `json:"SwitchPrivateLink,omitnil,omitempty" name:"SwitchPrivateLink"`

	// <p>启用Cerebro</p>
	EnableCerebro *bool `json:"EnableCerebro,omitnil,omitempty" name:"EnableCerebro"`

	// <p>Cerebro公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	CerebroPublicAccess *string `json:"CerebroPublicAccess,omitnil,omitempty" name:"CerebroPublicAccess"`

	// <p>Cerebro内网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	CerebroPrivateAccess *string `json:"CerebroPrivateAccess,omitnil,omitempty" name:"CerebroPrivateAccess"`

	// <p>新增或修改的配置组信息</p>
	EsConfigSet *EsConfigSetInfo `json:"EsConfigSet,omitnil,omitempty" name:"EsConfigSet"`

	// <p>可维护时间段</p>
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// <p>是否开启Alerting 外网告警输出：<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaAlteringPublicAccess *string `json:"KibanaAlteringPublicAccess,omitnil,omitempty" name:"KibanaAlteringPublicAccess"`

	// <p>kibana内网自定义域名</p>
	KibanaPrivateDomain *string `json:"KibanaPrivateDomain,omitnil,omitempty" name:"KibanaPrivateDomain"`

	// <p>cerebro内网自定义域名</p>
	CerebroPrivateDomain *string `json:"CerebroPrivateDomain,omitnil,omitempty" name:"CerebroPrivateDomain"`

	// <p>变更为https集群，默认是http</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>节点出站访问详细信息</p>
	OutboundPublicAcls []*OutboundPublicAcl `json:"OutboundPublicAcls,omitnil,omitempty" name:"OutboundPublicAcls"`

	// <p>节点出站访问操作<br>OPEN 开启<br>CLOSE 关闭</p>
	OutboundPublicAccess *string `json:"OutboundPublicAccess,omitnil,omitempty" name:"OutboundPublicAccess"`

	// <p>cvm延迟上架参数</p>
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// <p>分片迁移并发数</p>
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// <p>分片迁移并发速度</p>
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// <p>读写分离模式：-1-不开启，1-本地读写分离，2-远端读写分离</p>
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`

	// <p>是否开启置放群组异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组异步任务可维护时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>开启集群保护：OPEN-开启，CLOSE-关闭</p>
	EnableDestroyProtection *string `json:"EnableDestroyProtection,omitnil,omitempty" name:"EnableDestroyProtection"`

	// <p>自动扩盘参数</p>
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// <p>自动扩盘删除参数</p>
	AutoScaleDiskDeleteNodeTypeList []*string `json:"AutoScaleDiskDeleteNodeTypeList,omitnil,omitempty" name:"AutoScaleDiskDeleteNodeTypeList"`

	// <p>其他附加配置，jvm或者yml</p>
	OtherConfig *OtherConfig `json:"OtherConfig,omitnil,omitempty" name:"OtherConfig"`

	// <p>滚动升降配时是否等待集群恢复Green再滚动下一个节点</p>
	WaitGreen *string `json:"WaitGreen,omitnil,omitempty" name:"WaitGreen"`
}

type UpdateInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称（1-50 个英文、汉字、数字、连接线-或下划线_）</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>已废弃请使用NodeInfoList<br>节点个数（2-50个）</p>
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// <p>ES配置项（JSON格式字符串）</p>
	EsConfig *string `json:"EsConfig,omitnil,omitempty" name:"EsConfig"`

	// <p>默认用户elastic的密码（8到16位，至少包括两项（[a-z,A-Z],[0-9]和[-!@#$%&amp;^*+=_:;,.?]的特殊符号）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可视化组件（Kibana、Cerebro）的公网访问策略</p>
	EsAcl *EsAcl `json:"EsAcl,omitnil,omitempty" name:"EsAcl"`

	// <p>已废弃请使用NodeInfoList<br>磁盘大小（单位GB）</p>
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>已废弃请使用NodeInfoList<br>节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点个数（只支持3个或5个）</p>
	MasterNodeNum *uint64 `json:"MasterNodeNum,omitnil,omitempty" name:"MasterNodeNum"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点规格<li>ES.S1.SMALL2：1核2G</li><li>ES.S1.MEDIUM4：2核4G</li><li>ES.S1.MEDIUM8：2核8G</li><li>ES.S1.LARGE16：4核16G</li><li>ES.S1.2XLARGE32：8核32G</li><li>ES.S1.4XLARGE32：16核32G</li><li>ES.S1.4XLARGE64：16核64G</li></p>
	MasterNodeType *string `json:"MasterNodeType,omitnil,omitempty" name:"MasterNodeType"`

	// <p>已废弃请使用NodeInfoList<br>专用主节点磁盘大小（单位GB系统默认配置为50GB,暂不支持自定义）</p>
	MasterNodeDiskSize *uint64 `json:"MasterNodeDiskSize,omitnil,omitempty" name:"MasterNodeDiskSize"`

	// <p>更新配置时是否强制重启<li>true强制重启</li><li>false不强制重启</li>当前仅更新EsConfig时需要设置，默认值为false</p>
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// <p>COS自动备份信息</p>
	CosBackup *CosBackup `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// <p>节点信息列表，可以只传递要更新的节点及其对应的规格信息。支持的操作包括<li>修改一种节点的个数</li><li>修改一种节点的节点规格及磁盘大小</li><li>增加一种节点类型（需要同时指定该节点的类型，个数，规格，磁盘等信息）</li>上述操作一次只能进行一种，且磁盘类型不支持修改</p>
	NodeInfoList []*NodeInfo `json:"NodeInfoList,omitnil,omitempty" name:"NodeInfoList"`

	// <p>ES集群公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	PublicAccess *string `json:"PublicAccess,omitnil,omitempty" name:"PublicAccess"`

	// <p>公网访问控制列表</p>
	EsPublicAcl *EsPublicAcl `json:"EsPublicAcl,omitnil,omitempty" name:"EsPublicAcl"`

	// <p>Kibana公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// <p>Kibana内网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// <p>ES 6.8及以上版本基础版开启或关闭用户认证</p>
	BasicSecurityType *int64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>Kibana内网端口</p>
	KibanaPrivatePort *uint64 `json:"KibanaPrivatePort,omitnil,omitempty" name:"KibanaPrivatePort"`

	// <p>0: 蓝绿变更方式扩容，集群不重启 （默认） 1: 磁盘解挂载扩容，集群滚动重启</p>
	ScaleType *int64 `json:"ScaleType,omitnil,omitempty" name:"ScaleType"`

	// <p>多可用区部署</p>
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`

	// <p>场景化模板类型 -1：不启用 1：通用 2：日志 3：搜索</p>
	SceneType *int64 `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Kibana配置项（JSON格式字符串）</p>
	KibanaConfig *string `json:"KibanaConfig,omitnil,omitempty" name:"KibanaConfig"`

	// <p>可视化节点配置</p>
	WebNodeTypeInfo *WebNodeTypeInfo `json:"WebNodeTypeInfo,omitnil,omitempty" name:"WebNodeTypeInfo"`

	// <p>切换到新网络架构</p>
	SwitchPrivateLink *string `json:"SwitchPrivateLink,omitnil,omitempty" name:"SwitchPrivateLink"`

	// <p>启用Cerebro</p>
	EnableCerebro *bool `json:"EnableCerebro,omitnil,omitempty" name:"EnableCerebro"`

	// <p>Cerebro公网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	CerebroPublicAccess *string `json:"CerebroPublicAccess,omitnil,omitempty" name:"CerebroPublicAccess"`

	// <p>Cerebro内网访问状态<br>OPEN 开启<br>CLOSE 关闭</p>
	CerebroPrivateAccess *string `json:"CerebroPrivateAccess,omitnil,omitempty" name:"CerebroPrivateAccess"`

	// <p>新增或修改的配置组信息</p>
	EsConfigSet *EsConfigSetInfo `json:"EsConfigSet,omitnil,omitempty" name:"EsConfigSet"`

	// <p>可维护时间段</p>
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// <p>是否开启Alerting 外网告警输出：<br>OPEN 开启<br>CLOSE 关闭</p>
	KibanaAlteringPublicAccess *string `json:"KibanaAlteringPublicAccess,omitnil,omitempty" name:"KibanaAlteringPublicAccess"`

	// <p>kibana内网自定义域名</p>
	KibanaPrivateDomain *string `json:"KibanaPrivateDomain,omitnil,omitempty" name:"KibanaPrivateDomain"`

	// <p>cerebro内网自定义域名</p>
	CerebroPrivateDomain *string `json:"CerebroPrivateDomain,omitnil,omitempty" name:"CerebroPrivateDomain"`

	// <p>变更为https集群，默认是http</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>节点出站访问详细信息</p>
	OutboundPublicAcls []*OutboundPublicAcl `json:"OutboundPublicAcls,omitnil,omitempty" name:"OutboundPublicAcls"`

	// <p>节点出站访问操作<br>OPEN 开启<br>CLOSE 关闭</p>
	OutboundPublicAccess *string `json:"OutboundPublicAccess,omitnil,omitempty" name:"OutboundPublicAccess"`

	// <p>cvm延迟上架参数</p>
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// <p>分片迁移并发数</p>
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// <p>分片迁移并发速度</p>
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// <p>读写分离模式：-1-不开启，1-本地读写分离，2-远端读写分离</p>
	ReadWriteMode *int64 `json:"ReadWriteMode,omitnil,omitempty" name:"ReadWriteMode"`

	// <p>是否开启置放群组异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组异步任务可维护时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>开启集群保护：OPEN-开启，CLOSE-关闭</p>
	EnableDestroyProtection *string `json:"EnableDestroyProtection,omitnil,omitempty" name:"EnableDestroyProtection"`

	// <p>自动扩盘参数</p>
	AutoScaleDiskInfoList []*AutoScaleDiskInfo `json:"AutoScaleDiskInfoList,omitnil,omitempty" name:"AutoScaleDiskInfoList"`

	// <p>自动扩盘删除参数</p>
	AutoScaleDiskDeleteNodeTypeList []*string `json:"AutoScaleDiskDeleteNodeTypeList,omitnil,omitempty" name:"AutoScaleDiskDeleteNodeTypeList"`

	// <p>其他附加配置，jvm或者yml</p>
	OtherConfig *OtherConfig `json:"OtherConfig,omitnil,omitempty" name:"OtherConfig"`

	// <p>滚动升降配时是否等待集群恢复Green再滚动下一个节点</p>
	WaitGreen *string `json:"WaitGreen,omitnil,omitempty" name:"WaitGreen"`
}

func (r *UpdateInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "InstanceName")
	delete(f, "NodeNum")
	delete(f, "EsConfig")
	delete(f, "Password")
	delete(f, "EsAcl")
	delete(f, "DiskSize")
	delete(f, "NodeType")
	delete(f, "MasterNodeNum")
	delete(f, "MasterNodeType")
	delete(f, "MasterNodeDiskSize")
	delete(f, "ForceRestart")
	delete(f, "CosBackup")
	delete(f, "NodeInfoList")
	delete(f, "PublicAccess")
	delete(f, "EsPublicAcl")
	delete(f, "KibanaPublicAccess")
	delete(f, "KibanaPrivateAccess")
	delete(f, "BasicSecurityType")
	delete(f, "KibanaPrivatePort")
	delete(f, "ScaleType")
	delete(f, "MultiZoneInfo")
	delete(f, "SceneType")
	delete(f, "KibanaConfig")
	delete(f, "WebNodeTypeInfo")
	delete(f, "SwitchPrivateLink")
	delete(f, "EnableCerebro")
	delete(f, "CerebroPublicAccess")
	delete(f, "CerebroPrivateAccess")
	delete(f, "EsConfigSet")
	delete(f, "OperationDuration")
	delete(f, "KibanaAlteringPublicAccess")
	delete(f, "KibanaPrivateDomain")
	delete(f, "CerebroPrivateDomain")
	delete(f, "Protocol")
	delete(f, "OutboundPublicAcls")
	delete(f, "OutboundPublicAccess")
	delete(f, "CvmDelayOnlineTime")
	delete(f, "ShardAllocationConcurrents")
	delete(f, "ShardAllocationBytes")
	delete(f, "ReadWriteMode")
	delete(f, "EnableScheduleRecoverGroup")
	delete(f, "EnableScheduleOperationDuration")
	delete(f, "EnableDestroyProtection")
	delete(f, "AutoScaleDiskInfoList")
	delete(f, "AutoScaleDiskDeleteNodeTypeList")
	delete(f, "OtherConfig")
	delete(f, "WaitGreen")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateInstanceResponseParams struct {
	// <p>订单号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DealName *string `json:"DealName,omitnil,omitempty" name:"DealName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateInstanceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateInstanceResponseParams `json:"Response"`
}

func (r *UpdateInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateIpTraceStatusRequestParams struct {
	// <p>集群ID。该字段为必填字段。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>IP溯源配置开关。该字段为必填字段。</p>
	OpenIpTrace *bool `json:"OpenIpTrace,omitnil,omitempty" name:"OpenIpTrace"`

	// <p>IP溯源开启持续时间，单位：秒。该字段为必填字段。</p>
	DurationTime *int64 `json:"DurationTime,omitnil,omitempty" name:"DurationTime"`

	// <p>IP溯源配置。该字段为必填字段。</p>
	IpTraceConfig *IpTraceConfig `json:"IpTraceConfig,omitnil,omitempty" name:"IpTraceConfig"`

	// <p>是否过滤kibana节点IP。</p>
	FilterKibanaIp *bool `json:"FilterKibanaIp,omitnil,omitempty" name:"FilterKibanaIp"`
}

type UpdateIpTraceStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群ID。该字段为必填字段。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>IP溯源配置开关。该字段为必填字段。</p>
	OpenIpTrace *bool `json:"OpenIpTrace,omitnil,omitempty" name:"OpenIpTrace"`

	// <p>IP溯源开启持续时间，单位：秒。该字段为必填字段。</p>
	DurationTime *int64 `json:"DurationTime,omitnil,omitempty" name:"DurationTime"`

	// <p>IP溯源配置。该字段为必填字段。</p>
	IpTraceConfig *IpTraceConfig `json:"IpTraceConfig,omitnil,omitempty" name:"IpTraceConfig"`

	// <p>是否过滤kibana节点IP。</p>
	FilterKibanaIp *bool `json:"FilterKibanaIp,omitnil,omitempty" name:"FilterKibanaIp"`
}

func (r *UpdateIpTraceStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateIpTraceStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "OpenIpTrace")
	delete(f, "DurationTime")
	delete(f, "IpTraceConfig")
	delete(f, "FilterKibanaIp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateIpTraceStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateIpTraceStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateIpTraceStatusResponse struct {
	*tchttp.BaseResponse
	Response *UpdateIpTraceStatusResponseParams `json:"Response"`
}

func (r *UpdateIpTraceStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateIpTraceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateJdkRequestParams struct {
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Jdk类型，支持kona和oracle
	Jdk *string `json:"Jdk,omitnil,omitempty" name:"Jdk"`

	// Gc类型，支持g1和cms
	Gc *string `json:"Gc,omitnil,omitempty" name:"Gc"`

	// 是否强制重启
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

type UpdateJdkRequest struct {
	*tchttp.BaseRequest
	
	// ES实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// Jdk类型，支持kona和oracle
	Jdk *string `json:"Jdk,omitnil,omitempty" name:"Jdk"`

	// Gc类型，支持g1和cms
	Gc *string `json:"Gc,omitnil,omitempty" name:"Gc"`

	// 是否强制重启
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

func (r *UpdateJdkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateJdkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Jdk")
	delete(f, "Gc")
	delete(f, "ForceRestart")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateJdkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateJdkResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateJdkResponse struct {
	*tchttp.BaseResponse
	Response *UpdateJdkResponseParams `json:"Response"`
}

func (r *UpdateJdkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateJdkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLogstashInstanceRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例节点数量
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 实例YML配置
	YMLConfig *string `json:"YMLConfig,omitnil,omitempty" name:"YMLConfig"`

	// 客户自定义dns配置
	UserDnsIp *string `json:"UserDnsIp,omitnil,omitempty" name:"UserDnsIp"`

	// 实例绑定的ES集群信息
	BindedES *LogstashBindedES `json:"BindedES,omitnil,omitempty" name:"BindedES"`

	// 实例名称
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 扩展文件列表
	ExtendedFiles []*LogstashExtendedFile `json:"ExtendedFiles,omitnil,omitempty" name:"ExtendedFiles"`

	// 实例规格
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点磁盘容量
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 可维护时间段
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`
}

type UpdateLogstashInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例节点数量
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 实例YML配置
	YMLConfig *string `json:"YMLConfig,omitnil,omitempty" name:"YMLConfig"`

	// 客户自定义dns配置
	UserDnsIp *string `json:"UserDnsIp,omitnil,omitempty" name:"UserDnsIp"`

	// 实例绑定的ES集群信息
	BindedES *LogstashBindedES `json:"BindedES,omitnil,omitempty" name:"BindedES"`

	// 实例名称
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 扩展文件列表
	ExtendedFiles []*LogstashExtendedFile `json:"ExtendedFiles,omitnil,omitempty" name:"ExtendedFiles"`

	// 实例规格
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`

	// 节点磁盘容量
	DiskSize *uint64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// 可维护时间段
	OperationDuration *OperationDurationUpdated `json:"OperationDuration,omitnil,omitempty" name:"OperationDuration"`

	// 多可用区部署
	MultiZoneInfo []*ZoneDetail `json:"MultiZoneInfo,omitnil,omitempty" name:"MultiZoneInfo"`
}

func (r *UpdateLogstashInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLogstashInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "NodeNum")
	delete(f, "YMLConfig")
	delete(f, "UserDnsIp")
	delete(f, "BindedES")
	delete(f, "InstanceName")
	delete(f, "ExtendedFiles")
	delete(f, "NodeType")
	delete(f, "DiskSize")
	delete(f, "OperationDuration")
	delete(f, "MultiZoneInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateLogstashInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLogstashInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateLogstashInstanceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateLogstashInstanceResponseParams `json:"Response"`
}

func (r *UpdateLogstashInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLogstashInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLogstashPipelineDescRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例管道ID
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// 管道描述信息
	PipelineDesc *string `json:"PipelineDesc,omitnil,omitempty" name:"PipelineDesc"`
}

type UpdateLogstashPipelineDescRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例管道ID
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// 管道描述信息
	PipelineDesc *string `json:"PipelineDesc,omitnil,omitempty" name:"PipelineDesc"`
}

func (r *UpdateLogstashPipelineDescRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLogstashPipelineDescRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "PipelineId")
	delete(f, "PipelineDesc")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateLogstashPipelineDescRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateLogstashPipelineDescResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateLogstashPipelineDescResponse struct {
	*tchttp.BaseResponse
	Response *UpdateLogstashPipelineDescResponseParams `json:"Response"`
}

func (r *UpdateLogstashPipelineDescResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateLogstashPipelineDescResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdatePluginsRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要安装的插件名列表
	InstallPluginList []*string `json:"InstallPluginList,omitnil,omitempty" name:"InstallPluginList"`

	// 需要卸载的插件名列表
	RemovePluginList []*string `json:"RemovePluginList,omitnil,omitempty" name:"RemovePluginList"`

	// 是否强制重启，默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 是否重新安装，默认值false
	ForceUpdate *bool `json:"ForceUpdate,omitnil,omitempty" name:"ForceUpdate"`

	// 0：系统插件
	PluginType *uint64 `json:"PluginType,omitnil,omitempty" name:"PluginType"`
}

type UpdatePluginsRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 需要安装的插件名列表
	InstallPluginList []*string `json:"InstallPluginList,omitnil,omitempty" name:"InstallPluginList"`

	// 需要卸载的插件名列表
	RemovePluginList []*string `json:"RemovePluginList,omitnil,omitempty" name:"RemovePluginList"`

	// 是否强制重启，默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`

	// 是否重新安装，默认值false
	ForceUpdate *bool `json:"ForceUpdate,omitnil,omitempty" name:"ForceUpdate"`

	// 0：系统插件
	PluginType *uint64 `json:"PluginType,omitnil,omitempty" name:"PluginType"`
}

func (r *UpdatePluginsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdatePluginsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "InstallPluginList")
	delete(f, "RemovePluginList")
	delete(f, "ForceRestart")
	delete(f, "ForceUpdate")
	delete(f, "PluginType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdatePluginsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdatePluginsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdatePluginsResponse struct {
	*tchttp.BaseResponse
	Response *UpdatePluginsResponseParams `json:"Response"`
}

func (r *UpdatePluginsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdatePluginsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRequestTargetNodeTypesRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 接收请求的目标节点类型列表
	TargetNodeTypes []*string `json:"TargetNodeTypes,omitnil,omitempty" name:"TargetNodeTypes"`
}

type UpdateRequestTargetNodeTypesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 接收请求的目标节点类型列表
	TargetNodeTypes []*string `json:"TargetNodeTypes,omitnil,omitempty" name:"TargetNodeTypes"`
}

func (r *UpdateRequestTargetNodeTypesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRequestTargetNodeTypesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "TargetNodeTypes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRequestTargetNodeTypesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRequestTargetNodeTypesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRequestTargetNodeTypesResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRequestTargetNodeTypesResponseParams `json:"Response"`
}

func (r *UpdateRequestTargetNodeTypesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRequestTargetNodeTypesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessDiRequestParams struct {
	// 数据接入id
	DiId *string `json:"DiId,omitnil,omitempty" name:"DiId"`

	// 变更cvm数据源配置
	DiSourceCvm *DiSourceCvm `json:"DiSourceCvm,omitnil,omitempty" name:"DiSourceCvm"`

	// 变更tke数据源配置
	DiSourceTke *DiSourceTke `json:"DiSourceTke,omitnil,omitempty" name:"DiSourceTke"`

	// 目的端serverless
	DiSinkServerless *DiSinkServerless `json:"DiSinkServerless,omitnil,omitempty" name:"DiSinkServerless"`

	// 目的端serverless索引id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`
}

type UpdateServerlessDiRequest struct {
	*tchttp.BaseRequest
	
	// 数据接入id
	DiId *string `json:"DiId,omitnil,omitempty" name:"DiId"`

	// 变更cvm数据源配置
	DiSourceCvm *DiSourceCvm `json:"DiSourceCvm,omitnil,omitempty" name:"DiSourceCvm"`

	// 变更tke数据源配置
	DiSourceTke *DiSourceTke `json:"DiSourceTke,omitnil,omitempty" name:"DiSourceTke"`

	// 目的端serverless
	DiSinkServerless *DiSinkServerless `json:"DiSinkServerless,omitnil,omitempty" name:"DiSinkServerless"`

	// 目的端serverless索引id
	ServerlessId *string `json:"ServerlessId,omitnil,omitempty" name:"ServerlessId"`
}

func (r *UpdateServerlessDiRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessDiRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DiId")
	delete(f, "DiSourceCvm")
	delete(f, "DiSourceTke")
	delete(f, "DiSinkServerless")
	delete(f, "ServerlessId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateServerlessDiRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessDiResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateServerlessDiResponse struct {
	*tchttp.BaseResponse
	Response *UpdateServerlessDiResponseParams `json:"Response"`
}

func (r *UpdateServerlessDiResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessDiResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessInstanceRequestParams struct {
	// Serveless实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 更新的索引元数据JSON，如mappings、settings
	UpdateMetaJson *string `json:"UpdateMetaJson,omitnil,omitempty" name:"UpdateMetaJson"`

	// 实例访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 开启kibana内网访问，如OPEN、CLOSE
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// 开启kibana外网访问，如OPEN、CLOSE
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// 访问控制列表
	KibanaPublicAcl *KibanaPublicAcl `json:"KibanaPublicAcl,omitnil,omitempty" name:"KibanaPublicAcl"`
}

type UpdateServerlessInstanceRequest struct {
	*tchttp.BaseRequest
	
	// Serveless实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 更新的索引元数据JSON，如mappings、settings
	UpdateMetaJson *string `json:"UpdateMetaJson,omitnil,omitempty" name:"UpdateMetaJson"`

	// 实例访问密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 开启kibana内网访问，如OPEN、CLOSE
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// 开启kibana外网访问，如OPEN、CLOSE
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// 访问控制列表
	KibanaPublicAcl *KibanaPublicAcl `json:"KibanaPublicAcl,omitnil,omitempty" name:"KibanaPublicAcl"`
}

func (r *UpdateServerlessInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "UpdateMetaJson")
	delete(f, "Password")
	delete(f, "KibanaPrivateAccess")
	delete(f, "KibanaPublicAccess")
	delete(f, "KibanaPublicAcl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateServerlessInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateServerlessInstanceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateServerlessInstanceResponseParams `json:"Response"`
}

func (r *UpdateServerlessInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessSpaceRequestParams struct {
	// Serveless索引空间ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// Serveless索引空间名
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// kibana内网开关
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// kibana公网开关
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// kibana公网白名单
	KibanaPublicAcl *EsAcl `json:"KibanaPublicAcl,omitnil,omitempty" name:"KibanaPublicAcl"`
}

type UpdateServerlessSpaceRequest struct {
	*tchttp.BaseRequest
	
	// Serveless索引空间ID
	SpaceId *string `json:"SpaceId,omitnil,omitempty" name:"SpaceId"`

	// Serveless索引空间名
	SpaceName *string `json:"SpaceName,omitnil,omitempty" name:"SpaceName"`

	// kibana内网开关
	KibanaPrivateAccess *string `json:"KibanaPrivateAccess,omitnil,omitempty" name:"KibanaPrivateAccess"`

	// kibana公网开关
	KibanaPublicAccess *string `json:"KibanaPublicAccess,omitnil,omitempty" name:"KibanaPublicAccess"`

	// kibana公网白名单
	KibanaPublicAcl *EsAcl `json:"KibanaPublicAcl,omitnil,omitempty" name:"KibanaPublicAcl"`
}

func (r *UpdateServerlessSpaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessSpaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SpaceId")
	delete(f, "SpaceName")
	delete(f, "KibanaPrivateAccess")
	delete(f, "KibanaPublicAccess")
	delete(f, "KibanaPublicAcl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateServerlessSpaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateServerlessSpaceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateServerlessSpaceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateServerlessSpaceResponseParams `json:"Response"`
}

func (r *UpdateServerlessSpaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateServerlessSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeInstanceRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>目标ES版本，支持：”6.4.3“, &quot;6.8.2&quot;，&quot;7.5.1&quot;, &quot;7.10.1&quot;, &quot;7.14.2&quot;</p>
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// <p>是否只做升级检查，默认值为false</p>
	CheckOnly *bool `json:"CheckOnly,omitnil,omitempty" name:"CheckOnly"`

	// <p>目标商业特性版本：<li>oss 开源版</li><li>basic 基础版</li>当前仅在5.6.4升级6.x版本时使用，默认值为basic</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li></p>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>升级方式：<li>scale 蓝绿变更</li><li>restart 滚动重启</li>默认值为scale</p>
	UpgradeMode *string `json:"UpgradeMode,omitnil,omitempty" name:"UpgradeMode"`

	// <p>升级版本前是否对集群进行备份，默认不备份</p>
	CosBackup *bool `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// <p>滚动模式时，是否跳过检查，进行强制重启。默认值为false</p>
	SkipCheckForceRestart *bool `json:"SkipCheckForceRestart,omitnil,omitempty" name:"SkipCheckForceRestart"`

	// <p>cvm延迟上架参数</p>
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// <p>分片迁移并发数</p>
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// <p>分片迁移并发速度</p>
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// <p>是否开启置放群组异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组异步任务时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>是否启用灰度升级功能</p>
	EnableGrayUpgrade *bool `json:"EnableGrayUpgrade,omitnil,omitempty" name:"EnableGrayUpgrade"`

	// <p>是否接受灰度流程导致集群不健康风险，如yellow状态</p>
	AcceptUnhealthyRisk *bool `json:"AcceptUnhealthyRisk,omitnil,omitempty" name:"AcceptUnhealthyRisk"`
}

type UpgradeInstanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>目标ES版本，支持：”6.4.3“, &quot;6.8.2&quot;，&quot;7.5.1&quot;, &quot;7.10.1&quot;, &quot;7.14.2&quot;</p>
	EsVersion *string `json:"EsVersion,omitnil,omitempty" name:"EsVersion"`

	// <p>是否只做升级检查，默认值为false</p>
	CheckOnly *bool `json:"CheckOnly,omitnil,omitempty" name:"CheckOnly"`

	// <p>目标商业特性版本：<li>oss 开源版</li><li>basic 基础版</li>当前仅在5.6.4升级6.x版本时使用，默认值为basic</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li></p>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// <p>升级方式：<li>scale 蓝绿变更</li><li>restart 滚动重启</li>默认值为scale</p>
	UpgradeMode *string `json:"UpgradeMode,omitnil,omitempty" name:"UpgradeMode"`

	// <p>升级版本前是否对集群进行备份，默认不备份</p>
	CosBackup *bool `json:"CosBackup,omitnil,omitempty" name:"CosBackup"`

	// <p>滚动模式时，是否跳过检查，进行强制重启。默认值为false</p>
	SkipCheckForceRestart *bool `json:"SkipCheckForceRestart,omitnil,omitempty" name:"SkipCheckForceRestart"`

	// <p>cvm延迟上架参数</p>
	CvmDelayOnlineTime *uint64 `json:"CvmDelayOnlineTime,omitnil,omitempty" name:"CvmDelayOnlineTime"`

	// <p>分片迁移并发数</p>
	ShardAllocationConcurrents *uint64 `json:"ShardAllocationConcurrents,omitnil,omitempty" name:"ShardAllocationConcurrents"`

	// <p>分片迁移并发速度</p>
	ShardAllocationBytes *uint64 `json:"ShardAllocationBytes,omitnil,omitempty" name:"ShardAllocationBytes"`

	// <p>是否开启置放群组异步任务</p>
	EnableScheduleRecoverGroup *bool `json:"EnableScheduleRecoverGroup,omitnil,omitempty" name:"EnableScheduleRecoverGroup"`

	// <p>置放群组异步任务时间段</p>
	EnableScheduleOperationDuration *EnableScheduleOperationDuration `json:"EnableScheduleOperationDuration,omitnil,omitempty" name:"EnableScheduleOperationDuration"`

	// <p>是否启用灰度升级功能</p>
	EnableGrayUpgrade *bool `json:"EnableGrayUpgrade,omitnil,omitempty" name:"EnableGrayUpgrade"`

	// <p>是否接受灰度流程导致集群不健康风险，如yellow状态</p>
	AcceptUnhealthyRisk *bool `json:"AcceptUnhealthyRisk,omitnil,omitempty" name:"AcceptUnhealthyRisk"`
}

func (r *UpgradeInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EsVersion")
	delete(f, "CheckOnly")
	delete(f, "LicenseType")
	delete(f, "BasicSecurityType")
	delete(f, "UpgradeMode")
	delete(f, "CosBackup")
	delete(f, "SkipCheckForceRestart")
	delete(f, "CvmDelayOnlineTime")
	delete(f, "ShardAllocationConcurrents")
	delete(f, "ShardAllocationBytes")
	delete(f, "EnableScheduleRecoverGroup")
	delete(f, "EnableScheduleOperationDuration")
	delete(f, "EnableGrayUpgrade")
	delete(f, "AcceptUnhealthyRisk")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpgradeInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeInstanceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpgradeInstanceResponse struct {
	*tchttp.BaseResponse
	Response *UpgradeInstanceResponseParams `json:"Response"`
}

func (r *UpgradeInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeLicenseRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li>默认值platinum
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// 是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表（目前仅支持指定一张代金券）
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li><li>不传参时会默认维持原状，传参时需注意只能由不开启变为开启，无法由开启变为不开启</li>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// 是否强制重启<li>true强制重启</li><li>false不强制重启</li> 默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

type UpgradeLicenseRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// License类型<li>oss：开源版</li><li>basic：基础版</li><li>platinum：白金版</li>默认值platinum
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// 是否自动使用代金券<li>0：不自动使用</li><li>1：自动使用</li>默认值0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表（目前仅支持指定一张代金券）
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 6.8（及以上版本）基础版是否开启xpack security认证<li>1：不开启</li><li>2：开启</li><li>不传参时会默认维持原状，传参时需注意只能由不开启变为开启，无法由开启变为不开启</li>
	BasicSecurityType *uint64 `json:"BasicSecurityType,omitnil,omitempty" name:"BasicSecurityType"`

	// 是否强制重启<li>true强制重启</li><li>false不强制重启</li> 默认值false
	ForceRestart *bool `json:"ForceRestart,omitnil,omitempty" name:"ForceRestart"`
}

func (r *UpgradeLicenseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeLicenseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LicenseType")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	delete(f, "BasicSecurityType")
	delete(f, "ForceRestart")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpgradeLicenseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeLicenseResponseParams struct {
	// 订单号
	// 注意：此字段可能返回 null，表示取不到有效值。
	DealName *string `json:"DealName,omitnil,omitempty" name:"DealName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpgradeLicenseResponse struct {
	*tchttp.BaseResponse
	Response *UpgradeLicenseResponseParams `json:"Response"`
}

func (r *UpgradeLicenseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeLicenseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VpcInfo struct {
	// vpcId信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// SubnetId信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// VpcUid信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	VpcUid *uint64 `json:"VpcUid,omitnil,omitempty" name:"VpcUid"`

	// SubnetUid 信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubnetUid *uint64 `json:"SubnetUid,omitnil,omitempty" name:"SubnetUid"`

	// 可用ip数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvailableIpAddressCount *int64 `json:"AvailableIpAddressCount,omitnil,omitempty" name:"AvailableIpAddressCount"`
}

type WebNodeTypeInfo struct {
	// 可视化节点个数，固定为1
	NodeNum *uint64 `json:"NodeNum,omitnil,omitempty" name:"NodeNum"`

	// 可视化节点规格
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

type ZoneDetail struct {
	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 是否为隐藏可用区
	Hidden *bool `json:"Hidden,omitnil,omitempty" name:"Hidden"`
}

type ZoneResource struct {
	// 可用区名称
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 是否可售
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// 节点规格资源列表
	NodeTypeList []*NodeTypeResource `json:"NodeTypeList,omitnil,omitempty" name:"NodeTypeList"`

	// 可用节点机型族列表
	AvailNodeFamilies []*string `json:"AvailNodeFamilies,omitnil,omitempty" name:"AvailNodeFamilies"`
}