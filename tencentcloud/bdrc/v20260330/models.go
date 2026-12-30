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

package v20260330

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AdvancedRetentionPolicy struct {
	// 保留设定天数中的每天最新的一个备份
	Days *uint64 `json:"Days,omitnil,omitempty" name:"Days"`

	// 保留设置周中的每周最新的一个备份
	Weeks *uint64 `json:"Weeks,omitnil,omitempty" name:"Weeks"`

	// 保留设置月内的每月最新的一个备份
	Months *uint64 `json:"Months,omitnil,omitempty" name:"Months"`

	// 保留设置年内的每年最新的一个备份
	Years *uint64 `json:"Years,omitnil,omitempty" name:"Years"`
}

// Predefined struct for user
type ApplyBackupGroupRequestParams struct {
	// 回滚的备份组ID。
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// 回滚的备份ID、云硬盘ID列表。
	ApplyDisks []*ApplyDisk `json:"ApplyDisks,omitnil,omitempty" name:"ApplyDisks"`

	// 回滚备份前是否执行自动关机，如果回滚的盘挂载在实例上且实例处于运行状态，可传入该参数。
	AutoStopInstance *bool `json:"AutoStopInstance,omitnil,omitempty" name:"AutoStopInstance"`

	// 回滚备份完成后是否执行自动开机。
	AutoStartInstance *bool `json:"AutoStartInstance,omitnil,omitempty" name:"AutoStartInstance"`
}

type ApplyBackupGroupRequest struct {
	*tchttp.BaseRequest
	
	// 回滚的备份组ID。
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// 回滚的备份ID、云硬盘ID列表。
	ApplyDisks []*ApplyDisk `json:"ApplyDisks,omitnil,omitempty" name:"ApplyDisks"`

	// 回滚备份前是否执行自动关机，如果回滚的盘挂载在实例上且实例处于运行状态，可传入该参数。
	AutoStopInstance *bool `json:"AutoStopInstance,omitnil,omitempty" name:"AutoStopInstance"`

	// 回滚备份完成后是否执行自动开机。
	AutoStartInstance *bool `json:"AutoStartInstance,omitnil,omitempty" name:"AutoStartInstance"`
}

func (r *ApplyBackupGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyBackupGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupGroupId")
	delete(f, "ApplyDisks")
	delete(f, "AutoStopInstance")
	delete(f, "AutoStartInstance")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApplyBackupGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyBackupGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApplyBackupGroupResponse struct {
	*tchttp.BaseResponse
	Response *ApplyBackupGroupResponseParams `json:"Response"`
}

func (r *ApplyBackupGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyBackupGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ApplyDisk struct {
	// 备份ID
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 云盘ID
	DiskId *string `json:"DiskId,omitnil,omitempty" name:"DiskId"`
}

type AspInfo struct {
	// 备份策略ID
	AspId *string `json:"AspId,omitnil,omitempty" name:"AspId"`

	// 备份策略名称
	AspName *string `json:"AspName,omitnil,omitempty" name:"AspName"`

	// 备份策略状态
	AspState *string `json:"AspState,omitnil,omitempty" name:"AspState"`

	// 备份策略执行详情
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 备份策略是否使能
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// 是否永久保留
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// 保留时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type AutoBackupPolicy struct {
	// <p>定期备份策略是否激活。</p>
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// <p>使用该定期备份策略创建出来的备份是否永久保留。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>使用该定期备份策略创建出来的备份是否永久保留。</p>
	NextTriggerTime *string `json:"NextTriggerTime,omitnil,omitempty" name:"NextTriggerTime"`

	// <p>NORMAL</p>
	AutoBackupPolicyState *string `json:"AutoBackupPolicyState,omitnil,omitempty" name:"AutoBackupPolicyState"`

	// <p>备份策略的名称。</p>
	AutoBackupPolicyName *string `json:"AutoBackupPolicyName,omitnil,omitempty" name:"AutoBackupPolicyName"`

	// <p>定期备份的执行策略。</p>
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>备份策略ID。</p>
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// <p>备份策略的创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>使用该定期备份策略创建出来的备份保留天数。</p>
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// <p>用户AppId。</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>定期备份策略绑定的实例ID列表。</p>
	InstanceIdSet []*string `json:"InstanceIdSet,omitnil,omitempty" name:"InstanceIdSet"`

	// <p>使用该定期备份策略创建的备份最大保留月数</p>
	RetentionMonths *uint64 `json:"RetentionMonths,omitnil,omitempty" name:"RetentionMonths"`

	// <p>使用该定期备份策略创建的备份最大保留数量</p>
	RetentionAmount *uint64 `json:"RetentionAmount,omitnil,omitempty" name:"RetentionAmount"`

	// <p>创建人。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountName *string `json:"AccountName,omitnil,omitempty" name:"AccountName"`

	// <p>主账号uin。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// <p>子账号uin。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// <p>策略存储类型</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>备份库ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// <p>高级保留策略</p>
	AdvancedRetentionPolicy *AdvancedRetentionPolicy `json:"AdvancedRetentionPolicy,omitnil,omitempty" name:"AdvancedRetentionPolicy"`

	// <p>备份资源信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupResourceInfos []*BackupResourceInfo `json:"BackupResourceInfos,omitnil,omitempty" name:"BackupResourceInfos"`
}

type AutomationServiceEnabled struct {
	// 是否开启该服务。取值范围：TRUE（开启）/FALSE（不开启）。默认取值：TRUE。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type BackupDeniedAction struct {
	// 备份ID。
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 具体的备份操作掩码列表。
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type BackupDetail struct {
	// 备份组ID
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 备份策略ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// 备份和云盘绑定关系
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupBindDisk []*ApplyDisk `json:"BackupBindDisk,omitnil,omitempty" name:"BackupBindDisk"`
}

type BackupGroup struct {
	// <p>备份组ID。</p>
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// <p>备份组创建进度。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Percent *uint64 `json:"Percent,omitnil,omitempty" name:"Percent"`

	// <p>备份和云盘绑定关系</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupBindDisk []*ApplyDisk `json:"BackupBindDisk,omitnil,omitempty" name:"BackupBindDisk"`

	// <p>备份组名称。</p>
	BackupGroupName *string `json:"BackupGroupName,omitnil,omitempty" name:"BackupGroupName"`

	// <p>备份组状态。NORMAL: 正常；CREATING: 创建中；ROLLBACKING: 回滚中</p>
	BackupGroupState *string `json:"BackupGroupState,omitnil,omitempty" name:"BackupGroupState"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>用户AppId。</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>是否为永久备份组。</p>
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>备份组的到期时间。如果为永久备份组，则取值为null。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeadlineTime *string `json:"DeadlineTime,omitnil,omitempty" name:"DeadlineTime"`

	// <p>创建备份组的实例ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>创建备份组时刻实例的详情，只包括创建备份成功的盘信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceDetails *string `json:"InstanceDetails,omitnil,omitempty" name:"InstanceDetails"`

	// <p>创建人名称。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountName *string `json:"AccountName,omitnil,omitempty" name:"AccountName"`

	// <p>主账号uin。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// <p>创建备份的子账号uin。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// <p>创建当前备份的定期备份策略ID，为null则为手动创建的备份。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// <p>开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type BackupGroupDeniedAction struct {
	// 备份组ID
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// 拒绝的操作
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type BackupGroupRollbackTask struct {
	// 备份组回滚任务
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 源实例ID
	SourceInstanceId *string `json:"SourceInstanceId,omitnil,omitempty" name:"SourceInstanceId"`

	// 目标实例ID
	TargetInstanceId *string `json:"TargetInstanceId,omitnil,omitempty" name:"TargetInstanceId"`

	// 备份组ID
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// 恢复类型：ORIGINAL-原实例恢复，NEW-新实例恢复
	RollbackType *string `json:"RollbackType,omitnil,omitempty" name:"RollbackType"`

	// 任务状态。取值包括"init"、"migrating"、"done"、"failed"。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Percent *uint64 `json:"Percent,omitnil,omitempty" name:"Percent"`

	// 开始时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// APP ID
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 备份点名称
	BackupGroupName *string `json:"BackupGroupName,omitnil,omitempty" name:"BackupGroupName"`

	// 恢复失败原因
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`
}

type BackupInfo struct {
	// <p>备份点ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>备份名称</p>
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// <p>所属计划ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>策略ID</p>
	AspInstanceId *string `json:"AspInstanceId,omitnil,omitempty" name:"AspInstanceId"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>备份状态，取值如下：<br>0 备份完成<br>1 创建中（备份进行中）<br>2 部分成功（指定的备份路径中部分目录不存在）<br>3 恢复中（该备份点正在被恢复任务使用）<br>92  已取消<br>98 创建失败<br>99 已删除<br>100 删除中<br>101 待回收（欠费隔离，由 life_state=isolated 派生，仅对外展示不落库）</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>备份路径</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID</p>
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// <p>扫描文件数</p>
	ScannedFileCount *int64 `json:"ScannedFileCount,omitnil,omitempty" name:"ScannedFileCount"`

	// <p>扫描大小(字节)</p>
	ScannedSize *int64 `json:"ScannedSize,omitnil,omitempty" name:"ScannedSize"`

	// <p>扫描大小(格式化)</p>
	ScannedSizeFormatted *string `json:"ScannedSizeFormatted,omitnil,omitempty" name:"ScannedSizeFormatted"`

	// <p>已备份文件数量</p>
	BackupFileCount *int64 `json:"BackupFileCount,omitnil,omitempty" name:"BackupFileCount"`

	// <p>已备份大小(字节)</p>
	BackupSize *int64 `json:"BackupSize,omitnil,omitempty" name:"BackupSize"`

	// <p>已备份大小(格式化)</p>
	BackupSizeFormatted *string `json:"BackupSizeFormatted,omitnil,omitempty" name:"BackupSizeFormatted"`

	// <p>备份进度(0-100)</p>
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>任务ID</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>是否为永久保留</p>
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>到期时间</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`

	// <p>不存在的路径信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NonExistSourcePaths []*string `json:"NonExistSourcePaths,omitnil,omitempty" name:"NonExistSourcePaths"`

	// <p>备份失败原因</p>
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`

	// <p>备份所属AppId</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>备份类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>cos备份场景使用，标识是否清单生成中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsInventoryPending *bool `json:"IsInventoryPending,omitnil,omitempty" name:"IsInventoryPending"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`

	// <p>云上资源ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CloudResourceId *string `json:"CloudResourceId,omitnil,omitempty" name:"CloudResourceId"`

	// <p>产品存储类型。CFS 资源返回文件系统存储类型；非 CFS 资源无存储类型，返回资源类型标识。</p><p>枚举值：</p><ul><li>SD： 文件系统通用标准型存储</li><li>HP： 文件系统通用性能性存储</li><li>TB： 文件系统Turbo标准型存储</li><li>TP： 文件系统Turbo性能型存储</li><li>THP： 文件系统Turbo吞吐型存储</li><li>CVM_AGENT： CVM 资源（非 CFS 资源时返回）</li><li>COS_AGENT： COS 资源（非 CFS 资源时返回）</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份（非 CFS 资源时返回）</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份（非 CFS 资源时返回）</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份（非 CFS 资源时返回）</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>备份完成量（归档阶段实际完成的数据量 archive.bytes_done），与 ScannedSize 同量纲。旧备份点（上线前）该值为 0。</p><p>单位：字节（B），未做 MB 换算</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupCompletedSize *int64 `json:"BackupCompletedSize,omitnil,omitempty" name:"BackupCompletedSize"`

	// <p>备份完成量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupCompletedSizeFormatted *string `json:"BackupCompletedSizeFormatted,omitnil,omitempty" name:"BackupCompletedSizeFormatted"`
}

type BackupInstance struct {
	// <p>实例绑定的定期备份策略列表。</p>
	AutoBackupPolicyIdSet []*string `json:"AutoBackupPolicyIdSet,omitnil,omitempty" name:"AutoBackupPolicyIdSet"`

	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>用户AppId。</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>实例最新备份时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestBackupTime *string `json:"LatestBackupTime,omitnil,omitempty" name:"LatestBackupTime"`

	// <p>实例的备份组ID列表。</p>
	BackupGroupIdSet []*string `json:"BackupGroupIdSet,omitnil,omitempty" name:"BackupGroupIdSet"`

	// <p>修改时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例名称</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>备份数据量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupSizeMb *int64 `json:"BackupSizeMb,omitnil,omitempty" name:"BackupSizeMb"`
}

type BackupPlan struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>备份策略ID</p>
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>APP ID。<b>仅运营端查询（AppId=1）时返回</b>；普通租户查询的响应中不包含该字段。</p>
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>备份数量</p>
	BackupCount *uint64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// <p>上次执行时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastTriggerTime *string `json:"LastTriggerTime,omitnil,omitempty" name:"LastTriggerTime"`

	// <p>上次执行错误信息，如果为空表示上次执行成功。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastTriggerError *string `json:"LastTriggerError,omitnil,omitempty" name:"LastTriggerError"`

	// <p>备份计划最近一次备份的执行状态。该字段反映最近一次备份动作的结果，而非当前备份组的状态；备份点被删除不会改变该结果。若该备份计划从未触发过备份，则返回 null。</p><p>枚举值：</p><ul><li>SUCCESS： 最近一次备份成功</li><li>CREATING： 最近一次备份进行中</li><li>FAILED： 最近一次备份失败</li></ul><p>默认值：null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestBackupState *string `json:"LatestBackupState,omitnil,omitempty" name:"LatestBackupState"`
}

type BackupPolicyOverview struct {
	// 自动备份策略总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 已绑定资源的策略数
	BoundCount *int64 `json:"BoundCount,omitnil,omitempty" name:"BoundCount"`

	// 未绑定任何资源的策略数
	UnboundCount *int64 `json:"UnboundCount,omitnil,omitempty" name:"UnboundCount"`
}

type BackupResourceInfo struct {
	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>COS_AGENT： COS备份</li><li>CFS_AGENT： CFS文件备份</li><li>INSTANCE： CVM整机备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机文件备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul><p>注：未登记的存量内部值可能原样返回。</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`
}

type BackupSourceDeniedAction struct {
	// <p>数据源ID</p>
	BackupSourceId *string `json:"BackupSourceId,omitnil,omitempty" name:"BackupSourceId"`

	// <p>操作掩码列表</p>
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type BackupVault struct {
	// 备份库ID
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 备份库名称
	VaultName *string `json:"VaultName,omitnil,omitempty" name:"VaultName"`

	// 备份库描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 备份库状态：READ_WRITE / READ_ONLY / UNAVAILABLE / DELETING
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 加密方式：NONE / SSE-COS / SSE-KMS
	// 注意：此字段可能返回 null，表示取不到有效值。
	EncryptType *string `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// KMS密钥ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// 备份库类型：COMMON
	VaultType *string `json:"VaultType,omitnil,omitempty" name:"VaultType"`

	// 关联的备份策略按类型统计
	BackupPolicySet []*TypeCount `json:"BackupPolicySet,omitnil,omitempty" name:"BackupPolicySet"`

	// 备份点按类型统计（不含已删除）
	BackupSet []*TypeCount `json:"BackupSet,omitnil,omitempty" name:"BackupSet"`

	// 地域信息
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 源端数据量
	SourceDataSize *uint64 `json:"SourceDataSize,omitnil,omitempty" name:"SourceDataSize"`

	// 存储库数据量
	VaultDataSize *uint64 `json:"VaultDataSize,omitnil,omitempty" name:"VaultDataSize"`
}

type BackupVaultOverview struct {
	// 备份库总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 备份库总存储量（已用容量），单位 MB
	TotalSizeMb *int64 `json:"TotalSizeMb,omitnil,omitempty" name:"TotalSizeMb"`
}

type BasicServicesSettings struct {
	// 是否开启基础服务。取值范围：TRUE（开启）/FALSE（不开启）。默认取值：TRUE。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

// Predefined struct for user
type BindAutoBackupPolicyRequestParams struct {
	// <p>备份策略ID</p>
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// <p>实例ID列表</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type BindAutoBackupPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份策略ID</p>
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// <p>实例ID列表</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *BindAutoBackupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindAutoBackupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AutoBackupPolicyId")
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindAutoBackupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindAutoBackupPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindAutoBackupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *BindAutoBackupPolicyResponseParams `json:"Response"`
}

func (r *BindAutoBackupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindAutoBackupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CommonBackupPoint struct {
	// 共同时间点（精确到小时）
	BackupCommonTime *string `json:"BackupCommonTime,omitnil,omitempty" name:"BackupCommonTime"`

	// 共同备份点信息
	BackupDetailSet []*BackupDetail `json:"BackupDetailSet,omitnil,omitempty" name:"BackupDetailSet"`
}

type CopyPair struct {
	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 复制对ID（CVM 类型为 cvmcopypair-xxxxxxxx，DISK/CFS 类型为 copypair-xxxxxxxx）
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// 复制对名称
	CopyPairName *string `json:"CopyPairName,omitnil,omitempty" name:"CopyPairName"`

	// 所属容灾站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 所属容灾站点对名称
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`

	// 保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 保护组名称
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`

	// 复制对状态。可选值：INIT、RUNNING、FULL_COPYING、INC_COPYING、NORMAL、DOWN、DEGRADE 等
	CopyPairState *string `json:"CopyPairState,omitnil,omitempty" name:"CopyPairState"`

	// 复制对类型。可选值：DISK、INSTANCE、CFS
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// 生产地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 生产可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 生产端VPC
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 容灾地域
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 容灾端VPC
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 生产资源ID。CVM 类型为源 InstanceId（ins-xxx）；DISK 类型为源 DiskId（disk-xxx）；CFS 类型为源 FilesystemId（cfs-xxx）
	SourceResourceId *string `json:"SourceResourceId,omitnil,omitempty" name:"SourceResourceId"`

	// 容灾资源ID。语义同 SourceResourceId（CVM/DISK/CFS）。延迟创建模式且 CVM 未真实创建时为占位符 drp-xxx，CVM 创建后为真实 ins-xxx
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// 生产站点盘挂载的实例ID（DISK 类型时为挂载的 CVM ins-xxx；INSTANCE 类型时与 SourceResourceId 一致）
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 所属CVM复制对ID（仅 DISK 类型且其 CVM 复制对存在时返回）
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceCopyPairId *string `json:"InstanceCopyPairId,omitnil,omitempty" name:"InstanceCopyPairId"`

	// 复制进度。CVM 类型为所有挂载磁盘进度的平均值；DISK/CFS 类型为本盘进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Percent *int64 `json:"Percent,omitnil,omitempty" name:"Percent"`

	// 最新保护时间点。当 CopyPairState=FULL_COPYING 时为 null（首次全量未完成）
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestProtectionTime *string `json:"LatestProtectionTime,omitnil,omitempty" name:"LatestProtectionTime"`

	// RPO（秒）
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`

	// 数据方向。可选值：POSITIVE（正向）、REVERSE（反向，failover 后）。后端在 REVERSE 时已自动轮转 src/target 字段
	DataDirection *string `json:"DataDirection,omitnil,omitempty" name:"DataDirection"`

	// 创建来源。可选值：LOCAL（本地侧创建）、PEER（对端创建）
	CreateFrom *string `json:"CreateFrom,omitnil,omitempty" name:"CreateFrom"`

	// 容灾类型。可选值：CROSS_ZONE（跨可用区）、CROSS_REGION（跨地域）、CROSS_CLOUD（跨云）
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 对端云名称（仅跨云场景）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerCloudName *string `json:"PeerCloudName,omitnil,omitempty" name:"PeerCloudName"`

	// 是否在回滚中（0/1）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rollbacking *int64 `json:"Rollbacking,omitnil,omitempty" name:"Rollbacking"`

	// 回滚进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	RollbackPercent *int64 `json:"RollbackPercent,omitnil,omitempty" name:"RollbackPercent"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建账户 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// 创建协作者 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 演练组ID（用于演练组内过滤存量复制对，无演练时为 null）
	// 注意：此字段可能返回 null，表示取不到有效值。
	DrillGroupId *string `json:"DrillGroupId,omitnil,omitempty" name:"DrillGroupId"`

	// 保护时间点列表（仅当 QueryProtectionTime=true 时返回）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProtectionTimeSet []*string `json:"ProtectionTimeSet,omitnil,omitempty" name:"ProtectionTimeSet"`

	// CVM下挂载磁盘的复制对列表（仅 CopyPairType=INSTANCE 时返回）
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskCopyPairSet []*DiskCopyPairForCvm `json:"DiskCopyPairSet,omitnil,omitempty" name:"DiskCopyPairSet"`

	// 是否为延迟创建模式（创建后固定不变）。仅 CVM 复制对返回
	DeferredCreate *bool `json:"DeferredCreate,omitnil,omitempty" name:"DeferredCreate"`

	// 目标 CVM 是否已真实创建（首次 failover 完成后置 true）。仅 CVM 复制对返回
	TargetCvmCreated *bool `json:"TargetCvmCreated,omitnil,omitempty" name:"TargetCvmCreated"`

	// CVM 创建参数（JSON 字符串）。仅当请求传 QueryCvmCreateParams=true 且复制对处于 deferred_create=1 AND target_cvm_created=0 时返回
	// 注意：此字段可能返回 null，表示取不到有效值。
	CvmCreateParams *string `json:"CvmCreateParams,omitnil,omitempty" name:"CvmCreateParams"`
}

type CopyPairDeniedAction struct {
	// 复制对ID
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// 被禁止的操作列表（Action名称数组）
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type CopyPairPrice struct {
	// 后付费每小时原价，单位：元
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPrice *float64 `json:"UnitPrice,omitnil,omitempty" name:"UnitPrice"`

	// 高精度后付费每小时原价，单位：元（字符串形式，避免精度丢失）
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPriceHigh *string `json:"UnitPriceHigh,omitnil,omitempty" name:"UnitPriceHigh"`

	// 后付费每小时折扣价，单位：元
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPriceDiscount *float64 `json:"UnitPriceDiscount,omitnil,omitempty" name:"UnitPriceDiscount"`

	// 高精度后付费每小时折扣价，单位：元（字符串形式，避免精度丢失）
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPriceDiscountHigh *string `json:"UnitPriceDiscountHigh,omitnil,omitempty" name:"UnitPriceDiscountHigh"`

	// 折扣，100 表示无折扣，80 表示 8 折
	// 注意：此字段可能返回 null，表示取不到有效值。
	Discount *int64 `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 计价单元，固定为 HOUR（按小时计费）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChargeUnit *string `json:"ChargeUnit,omitnil,omitempty" name:"ChargeUnit"`

	// 计费项目明细列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	DetailPrices []*CopyPairPriceDetail `json:"DetailPrices,omitnil,omitempty" name:"DetailPrices"`
}

type CopyPairPriceDetail struct {
	// 计费项目标识名称。取值：InstanceCount（容灾CVM实例数）、InstanceDataCapacity（容灾CVM实例数据量）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PriceName *string `json:"PriceName,omitnil,omitempty" name:"PriceName"`

	// 计费项目展示名称（跟随语言环境翻译）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PriceTitle *string `json:"PriceTitle,omitnil,omitempty" name:"PriceTitle"`

	// 该计费项每小时原价，单位：元
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPrice *float64 `json:"UnitPrice,omitnil,omitempty" name:"UnitPrice"`

	// 该计费项每小时折扣价，单位：元
	// 注意：此字段可能返回 null，表示取不到有效值。
	UnitPriceDiscount *float64 `json:"UnitPriceDiscount,omitnil,omitempty" name:"UnitPriceDiscount"`

	// 该计费项的折扣，100 表示无折扣
	// 注意：此字段可能返回 null，表示取不到有效值。
	Discount *int64 `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 计价单元，固定为 HOUR
	ChargeUnit *string `json:"ChargeUnit,omitnil,omitempty" name:"ChargeUnit"`
}

// Predefined struct for user
type CreateAutoBackupPolicyRequestParams struct {
	// <p>定期备份的执行策略。</p>
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>通过该定期备份策略创建的备份是否永久保留。false表示非永久保留，true表示永久保留，默认为false。</p>
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>定期备份策略的名称。</p>
	AutoBackupPolicyName *string `json:"AutoBackupPolicyName,omitnil,omitempty" name:"AutoBackupPolicyName"`

	// <p>是否激活定期备份策略。</p>
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// <p>通过定期备份策略创建出的备份保留时间。本参数与 RetentionMonths、RetentionAmount 互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// <p>该定期备份策略创建的备份可以保留的月数。本参数与 RetentionDays、RetentionAmount 互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionMonths *uint64 `json:"RetentionMonths,omitnil,omitempty" name:"RetentionMonths"`

	// <p>通过该定期备份策略最多保留的备份个数，超过该个数限制后自动删除最先创建的备份。本参数与 RetentionDays、RetentionMonths互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionAmount *uint64 `json:"RetentionAmount,omitnil,omitempty" name:"RetentionAmount"`

	// <p>备份存储类型。COMMON表示走普通模式（不需要备份库），VAULT表示走备份库（必须关联一个备份库）。默认为COMMON</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>备份库ID，创建agent备份策略时必须指定。当StorageType为VAULT时必传。</p>
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// <p>定期备份高级保留策略，该参数不可与 IsPermanent 参数冲突。当 IsPermanent 为 false 或不传、且未传入 RetentionDays / RetentionMonths / RetentionAmount 时，必须传入本参数。</p>
	AdvancedRetentionPolicy *AdvancedRetentionPolicy `json:"AdvancedRetentionPolicy,omitnil,omitempty" name:"AdvancedRetentionPolicy"`
}

type CreateAutoBackupPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>定期备份的执行策略。</p>
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>通过该定期备份策略创建的备份是否永久保留。false表示非永久保留，true表示永久保留，默认为false。</p>
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>定期备份策略的名称。</p>
	AutoBackupPolicyName *string `json:"AutoBackupPolicyName,omitnil,omitempty" name:"AutoBackupPolicyName"`

	// <p>是否激活定期备份策略。</p>
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// <p>通过定期备份策略创建出的备份保留时间。本参数与 RetentionMonths、RetentionAmount 互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// <p>该定期备份策略创建的备份可以保留的月数。本参数与 RetentionDays、RetentionAmount 互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionMonths *uint64 `json:"RetentionMonths,omitnil,omitempty" name:"RetentionMonths"`

	// <p>通过该定期备份策略最多保留的备份个数，超过该个数限制后自动删除最先创建的备份。本参数与 RetentionDays、RetentionMonths互斥，不可同时传入。当 IsPermanent 为 false 或不传时，RetentionDays / RetentionMonths / RetentionAmount / AdvancedRetentionPolicy 必须传入至少一项有效值。</p>
	RetentionAmount *uint64 `json:"RetentionAmount,omitnil,omitempty" name:"RetentionAmount"`

	// <p>备份存储类型。COMMON表示走普通模式（不需要备份库），VAULT表示走备份库（必须关联一个备份库）。默认为COMMON</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>备份库ID，创建agent备份策略时必须指定。当StorageType为VAULT时必传。</p>
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// <p>定期备份高级保留策略，该参数不可与 IsPermanent 参数冲突。当 IsPermanent 为 false 或不传、且未传入 RetentionDays / RetentionMonths / RetentionAmount 时，必须传入本参数。</p>
	AdvancedRetentionPolicy *AdvancedRetentionPolicy `json:"AdvancedRetentionPolicy,omitnil,omitempty" name:"AdvancedRetentionPolicy"`
}

func (r *CreateAutoBackupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoBackupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Policy")
	delete(f, "IsPermanent")
	delete(f, "AutoBackupPolicyName")
	delete(f, "IsActivated")
	delete(f, "RetentionDays")
	delete(f, "RetentionMonths")
	delete(f, "RetentionAmount")
	delete(f, "StorageType")
	delete(f, "VaultId")
	delete(f, "AdvancedRetentionPolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAutoBackupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAutoBackupPolicyResponseParams struct {
	// <p>定期备份策略ID。</p>
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAutoBackupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAutoBackupPolicyResponseParams `json:"Response"`
}

func (r *CreateAutoBackupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoBackupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBackupGroupRequestParams struct {
	// 需要创建备份组的云硬盘ID列表。
	DiskIds []*string `json:"DiskIds,omitnil,omitempty" name:"DiskIds"`

	// 备份组的名称
	BackupGroupName *string `json:"BackupGroupName,omitnil,omitempty" name:"BackupGroupName"`

	// 指定备份组到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。如果未传入该参数，默认为永久保留。
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

type CreateBackupGroupRequest struct {
	*tchttp.BaseRequest
	
	// 需要创建备份组的云硬盘ID列表。
	DiskIds []*string `json:"DiskIds,omitnil,omitempty" name:"DiskIds"`

	// 备份组的名称
	BackupGroupName *string `json:"BackupGroupName,omitnil,omitempty" name:"BackupGroupName"`

	// 指定备份组到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。如果未传入该参数，默认为永久保留。
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

func (r *CreateBackupGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBackupGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DiskIds")
	delete(f, "BackupGroupName")
	delete(f, "Deadline")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBackupGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBackupGroupResponseParams struct {
	// 备份组ID。
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBackupGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateBackupGroupResponseParams `json:"Response"`
}

func (r *CreateBackupGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBackupGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBackupVaultRequestParams struct {
	// 备份库名称
	VaultName *string `json:"VaultName,omitnil,omitempty" name:"VaultName"`

	// 备份库描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 加密方式: NONE/SSE-COS/SSE-KMS
	EncryptType *string `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// KMS密钥ID（SSE-KMS时使用）
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`
}

type CreateBackupVaultRequest struct {
	*tchttp.BaseRequest
	
	// 备份库名称
	VaultName *string `json:"VaultName,omitnil,omitempty" name:"VaultName"`

	// 备份库描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 加密方式: NONE/SSE-COS/SSE-KMS
	EncryptType *string `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// KMS密钥ID（SSE-KMS时使用）
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`
}

func (r *CreateBackupVaultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBackupVaultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VaultName")
	delete(f, "Description")
	delete(f, "EncryptType")
	delete(f, "KmsKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBackupVaultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBackupVaultResponseParams struct {
	// 备份库唯一ID
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBackupVaultResponse struct {
	*tchttp.BaseResponse
	Response *CreateBackupVaultResponseParams `json:"Response"`
}

func (r *CreateBackupVaultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBackupVaultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoveryProtectGroupRequestParams struct {
	// 所属容灾站点对id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 容灾保护组的产品类型
	ProtectGroupType *string `json:"ProtectGroupType,omitnil,omitempty" name:"ProtectGroupType"`

	// 容灾保护组预期rpo, 单位分钟（当前仅支持15分钟）
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`

	// 容灾保护组的名称，最大长度不能超60个字符。
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`

	// 数据复制方向， ['POSITIVE', 'REVERSE']
	DataDirection *string `json:"DataDirection,omitnil,omitempty" name:"DataDirection"`
}

type CreateDisasterRecoveryProtectGroupRequest struct {
	*tchttp.BaseRequest
	
	// 所属容灾站点对id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 容灾保护组的产品类型
	ProtectGroupType *string `json:"ProtectGroupType,omitnil,omitempty" name:"ProtectGroupType"`

	// 容灾保护组预期rpo, 单位分钟（当前仅支持15分钟）
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`

	// 容灾保护组的名称，最大长度不能超60个字符。
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`

	// 数据复制方向， ['POSITIVE', 'REVERSE']
	DataDirection *string `json:"DataDirection,omitnil,omitempty" name:"DataDirection"`
}

func (r *CreateDisasterRecoveryProtectGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoveryProtectGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairId")
	delete(f, "ProtectGroupType")
	delete(f, "RecoveryPointObjective")
	delete(f, "ProtectGroupName")
	delete(f, "DataDirection")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDisasterRecoveryProtectGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoveryProtectGroupResponseParams struct {
	// 创建的容灾保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDisasterRecoveryProtectGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateDisasterRecoveryProtectGroupResponseParams `json:"Response"`
}

func (r *CreateDisasterRecoveryProtectGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoveryProtectGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoverySitePairRequestParams struct {
	// 容灾策略的容灾类型，跨地域：CROSS_REGION，或跨可用区：CROSS_ZONE
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 生产站点地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 容灾策略生产站点可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 容灾站点地域
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾策略容灾站点可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 容灾策略生产vpc
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 容灾策略容灾vpc
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 容灾策略所属产品类型，包括DISK、CFS、INSTANCE
	SitePairProductType *string `json:"SitePairProductType,omitnil,omitempty" name:"SitePairProductType"`

	// 容灾策略的名称，最大长度为60个字符。
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`

	// 容灾策略复制技术SYN/ASY
	CopyType *string `json:"CopyType,omitnil,omitempty" name:"CopyType"`
}

type CreateDisasterRecoverySitePairRequest struct {
	*tchttp.BaseRequest
	
	// 容灾策略的容灾类型，跨地域：CROSS_REGION，或跨可用区：CROSS_ZONE
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 生产站点地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 容灾策略生产站点可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 容灾站点地域
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾策略容灾站点可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 容灾策略生产vpc
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 容灾策略容灾vpc
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 容灾策略所属产品类型，包括DISK、CFS、INSTANCE
	SitePairProductType *string `json:"SitePairProductType,omitnil,omitempty" name:"SitePairProductType"`

	// 容灾策略的名称，最大长度为60个字符。
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`

	// 容灾策略复制技术SYN/ASY
	CopyType *string `json:"CopyType,omitnil,omitempty" name:"CopyType"`
}

func (r *CreateDisasterRecoverySitePairRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoverySitePairRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DisasterRecoveryType")
	delete(f, "SourceRegion")
	delete(f, "SourceZone")
	delete(f, "TargetRegion")
	delete(f, "TargetZone")
	delete(f, "SourceVpc")
	delete(f, "TargetVpc")
	delete(f, "SitePairProductType")
	delete(f, "SitePairName")
	delete(f, "CopyType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDisasterRecoverySitePairRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoverySitePairResponseParams struct {
	// 容灾站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDisasterRecoverySitePairResponse struct {
	*tchttp.BaseResponse
	Response *CreateDisasterRecoverySitePairResponseParams `json:"Response"`
}

func (r *CreateDisasterRecoverySitePairResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoverySitePairResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoveryVpcMappingRequestParams struct {
	// 源端VPC ID
	SourceVpcId *string `json:"SourceVpcId,omitnil,omitempty" name:"SourceVpcId"`

	// 源端子网ID
	SourceSubnetId *string `json:"SourceSubnetId,omitnil,omitempty" name:"SourceSubnetId"`

	// 目标端VPC ID
	TargetVpcId *string `json:"TargetVpcId,omitnil,omitempty" name:"TargetVpcId"`

	// 目标端子网ID
	TargetSubnetId *string `json:"TargetSubnetId,omitnil,omitempty" name:"TargetSubnetId"`

	// 站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`
}

type CreateDisasterRecoveryVpcMappingRequest struct {
	*tchttp.BaseRequest
	
	// 源端VPC ID
	SourceVpcId *string `json:"SourceVpcId,omitnil,omitempty" name:"SourceVpcId"`

	// 源端子网ID
	SourceSubnetId *string `json:"SourceSubnetId,omitnil,omitempty" name:"SourceSubnetId"`

	// 目标端VPC ID
	TargetVpcId *string `json:"TargetVpcId,omitnil,omitempty" name:"TargetVpcId"`

	// 目标端子网ID
	TargetSubnetId *string `json:"TargetSubnetId,omitnil,omitempty" name:"TargetSubnetId"`

	// 站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`
}

func (r *CreateDisasterRecoveryVpcMappingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoveryVpcMappingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SourceVpcId")
	delete(f, "SourceSubnetId")
	delete(f, "TargetVpcId")
	delete(f, "TargetSubnetId")
	delete(f, "SitePairId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDisasterRecoveryVpcMappingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDisasterRecoveryVpcMappingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDisasterRecoveryVpcMappingResponse struct {
	*tchttp.BaseResponse
	Response *CreateDisasterRecoveryVpcMappingResponseParams `json:"Response"`
}

func (r *CreateDisasterRecoveryVpcMappingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDisasterRecoveryVpcMappingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupPlanRequestParams struct {
	// <p>备份策略ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>备份库ID</p>
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>计划名称，最长128个字符；不传时默认为 Untitled</p>
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// <p>实例配置列表，1~20 项，此参数必填。</p>
	Resources []*ResourcePlan `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type CreateFileBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份策略ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>备份库ID</p>
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>计划名称，最长128个字符；不传时默认为 Untitled</p>
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// <p>实例配置列表，1~20 项，此参数必填。</p>
	Resources []*ResourcePlan `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *CreateFileBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PolicyId")
	delete(f, "BackupStorageId")
	delete(f, "PlanName")
	delete(f, "Resources")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupPlanResponseParams struct {
	// <p>备份计划 ID 列表</p>
	PlanIds []*string `json:"PlanIds,omitnil,omitempty" name:"PlanIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileBackupPlanResponseParams `json:"Response"`
}

func (r *CreateFileBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupRequestParams struct {
	// <p>资源ID（单个）：CVM 场景传实例ID（ins-xxx），CFS 场景传文件系统ID（cfs-xxx），COS 场景传源桶名称。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>计划ID</p>
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>备份路径列表，0~20 个。不传或传空数组时，CVM/CFS 默认 ["/"]（根目录），COS 默认整桶；COS 最多 1 个对象前缀。</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型（CVM/CFS/COS 通用）。每项为点开头的扩展名（如 .log、.tar.gz），最长 64 字符，仅允许字母、数字与点，不支持通配符（如 *.log 非法）。传空列表表示不过滤文件类型。</p><p>示例值：[&quot;.log&quot;,&quot;.conf&quot;]</p>
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除文件路径列表，0~20 个</p>
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID，此参数必填。</p>
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>备份到期时间</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`

	// <p>备份名称，最长128个字符；不传或为空时系统自动生成</p>
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul><p>默认值：false</p>
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul><p>默认值：false</p>
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`
}

type CreateFileBackupRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源ID（单个）：CVM 场景传实例ID（ins-xxx），CFS 场景传文件系统ID（cfs-xxx），COS 场景传源桶名称。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>计划ID</p>
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>备份路径列表，0~20 个。不传或传空数组时，CVM/CFS 默认 ["/"]（根目录），COS 默认整桶；COS 最多 1 个对象前缀。</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型（CVM/CFS/COS 通用）。每项为点开头的扩展名（如 .log、.tar.gz），最长 64 字符，仅允许字母、数字与点，不支持通配符（如 *.log 非法）。传空列表表示不过滤文件类型。</p><p>示例值：[&quot;.log&quot;,&quot;.conf&quot;]</p>
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除文件路径列表，0~20 个</p>
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID，此参数必填。</p>
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>备份到期时间</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`

	// <p>备份名称，最长128个字符；不传或为空时系统自动生成</p>
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul><p>默认值：false</p>
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul><p>默认值：false</p>
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`
}

func (r *CreateFileBackupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "PlanId")
	delete(f, "BackupPaths")
	delete(f, "IncludeFileTypes")
	delete(f, "ExcludePatterns")
	delete(f, "ExcludeSystemDirectories")
	delete(f, "BackupStorageId")
	delete(f, "Deadline")
	delete(f, "BackupName")
	delete(f, "ResourceType")
	delete(f, "EnableObjectAcl")
	delete(f, "EnableObjectTags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileBackupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupResponseParams struct {
	// <p>备份Id</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileBackupResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileBackupResponseParams `json:"Response"`
}

func (r *CreateFileBackupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupSourceRequestParams struct {
	// <p>资源类型（值域=BrcProductType）：云上仅 CFS_AGENT；云下 LOCAL_CVM_AGENT / LOCAL_CFS_AGENT / LOCAL_COS_AGENT。本接口不支持 CVM_AGENT/COS_AGENT。</p><p>枚举值：</p><ul><li>CFS_AGENT： 文件系统备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>云上资源 ID：ResourceType=CFS_AGENT 时必填，为 CFS 文件系统 ID（cfs-xxx）；云下资源（LOCAL_*_AGENT）无需传入</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>备份源名称，最长128个字符</p>
	BackupSourceName *string `json:"BackupSourceName,omitnil,omitempty" name:"BackupSourceName"`

	// <p>备份代理与资源网络打通所用 VPC ID：云上 CFS_AGENT 作为网络锚点（可选，缺省经挂载点解析）；云下为代理部署 VPC</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>备份代理与资源网络打通所用子网 ID：云上 CFS_AGENT 作为网络锚点（可选，缺省经挂载点解析）；云下为代理部署子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>云下 NAS 连接配置，ResourceType=LOCAL_CFS_AGENT 时必填；云上 CFS_AGENT 可选，不传则后端自动解析挂载，传入则以自定义挂载命令覆盖挂载段</p>
	FileStorageConfig *FileStorageConfig `json:"FileStorageConfig,omitnil,omitempty" name:"FileStorageConfig"`
}

type CreateFileBackupSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源类型（值域=BrcProductType）：云上仅 CFS_AGENT；云下 LOCAL_CVM_AGENT / LOCAL_CFS_AGENT / LOCAL_COS_AGENT。本接口不支持 CVM_AGENT/COS_AGENT。</p><p>枚举值：</p><ul><li>CFS_AGENT： 文件系统备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>云上资源 ID：ResourceType=CFS_AGENT 时必填，为 CFS 文件系统 ID（cfs-xxx）；云下资源（LOCAL_*_AGENT）无需传入</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>备份源名称，最长128个字符</p>
	BackupSourceName *string `json:"BackupSourceName,omitnil,omitempty" name:"BackupSourceName"`

	// <p>备份代理与资源网络打通所用 VPC ID：云上 CFS_AGENT 作为网络锚点（可选，缺省经挂载点解析）；云下为代理部署 VPC</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>备份代理与资源网络打通所用子网 ID：云上 CFS_AGENT 作为网络锚点（可选，缺省经挂载点解析）；云下为代理部署子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>云下 NAS 连接配置，ResourceType=LOCAL_CFS_AGENT 时必填；云上 CFS_AGENT 可选，不传则后端自动解析挂载，传入则以自定义挂载命令覆盖挂载段</p>
	FileStorageConfig *FileStorageConfig `json:"FileStorageConfig,omitnil,omitempty" name:"FileStorageConfig"`
}

func (r *CreateFileBackupSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "BackupSourceName")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "FileStorageConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileBackupSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileBackupSourceResponseParams struct {
	// <p>备份源 ID（bs-xxx）</p>
	BackupSourceId *string `json:"BackupSourceId,omitnil,omitempty" name:"BackupSourceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileBackupSourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileBackupSourceResponseParams `json:"Response"`
}

func (r *CreateFileBackupSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileBackupSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileRestoreTaskRequestParams struct {
	// <p>待恢复的备份ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>目标实例ID</p>
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// <ol><li>恢复路径列表（1-500项）；2. CVM和CFS文件备份不传则使用备份点中所有路径，COS备份该参数必填；3. 必须是绝对路径；</li></ol>
	RestorePaths []*string `json:"RestorePaths,omitnil,omitempty" name:"RestorePaths"`

	// <p>目标位置</p><ol><li>不传则恢复到原始路径</li><li>cos恢复时不能以【/】开头</li></ol>
	TargetLocation *string `json:"TargetLocation,omitnil,omitempty" name:"TargetLocation"`

	// <p>冲突处理策略：skip-跳过/&quot;         &quot;overwrite-覆盖/newer-保留较新的版本/&quot;         &quot;if_changed-内容变化时覆盖，默认overwrite</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

type CreateFileRestoreTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>待恢复的备份ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>目标实例ID</p>
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// <ol><li>恢复路径列表（1-500项）；2. CVM和CFS文件备份不传则使用备份点中所有路径，COS备份该参数必填；3. 必须是绝对路径；</li></ol>
	RestorePaths []*string `json:"RestorePaths,omitnil,omitempty" name:"RestorePaths"`

	// <p>目标位置</p><ol><li>不传则恢复到原始路径</li><li>cos恢复时不能以【/】开头</li></ol>
	TargetLocation *string `json:"TargetLocation,omitnil,omitempty" name:"TargetLocation"`

	// <p>冲突处理策略：skip-跳过/&quot;         &quot;overwrite-覆盖/newer-保留较新的版本/&quot;         &quot;if_changed-内容变化时覆盖，默认overwrite</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

func (r *CreateFileRestoreTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileRestoreTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupId")
	delete(f, "TargetResourceId")
	delete(f, "RestorePaths")
	delete(f, "TargetLocation")
	delete(f, "ConflictStrategy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateFileRestoreTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateFileRestoreTaskResponseParams struct {
	// <p>恢复任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateFileRestoreTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateFileRestoreTaskResponseParams `json:"Response"`
}

func (r *CreateFileRestoreTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateFileRestoreTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceCopyPairRequestParams struct {
	// <p>所属保护组</p>
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// <p>目标端CVM创建参数列表（1~10 个）</p>
	CreateTargetInstanceParameters []*CreateInstanceModel `json:"CreateTargetInstanceParameters,omitnil,omitempty" name:"CreateTargetInstanceParameters"`

	// <p>复制对名称，不传则新名称为&quot;未命名&quot;</p>
	InstanceCopyPairName *string `json:"InstanceCopyPairName,omitnil,omitempty" name:"InstanceCopyPairName"`

	// <p>用于保证请求幂等性的字符串。该字符串由客户生成，需保证不同请求之间唯一，最大值不超过64个ASCII字符。若不指定该参数，则无法保证请求的幂等性</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>用户期望的RPO，单位分钟，目前仅支持15分钟</p>
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`
}

type CreateInstanceCopyPairRequest struct {
	*tchttp.BaseRequest
	
	// <p>所属保护组</p>
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// <p>目标端CVM创建参数列表（1~10 个）</p>
	CreateTargetInstanceParameters []*CreateInstanceModel `json:"CreateTargetInstanceParameters,omitnil,omitempty" name:"CreateTargetInstanceParameters"`

	// <p>复制对名称，不传则新名称为&quot;未命名&quot;</p>
	InstanceCopyPairName *string `json:"InstanceCopyPairName,omitnil,omitempty" name:"InstanceCopyPairName"`

	// <p>用于保证请求幂等性的字符串。该字符串由客户生成，需保证不同请求之间唯一，最大值不超过64个ASCII字符。若不指定该参数，则无法保证请求的幂等性</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// <p>用户期望的RPO，单位分钟，目前仅支持15分钟</p>
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`
}

func (r *CreateInstanceCopyPairRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceCopyPairRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroupId")
	delete(f, "CreateTargetInstanceParameters")
	delete(f, "InstanceCopyPairName")
	delete(f, "ClientToken")
	delete(f, "RecoveryPointObjective")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstanceCopyPairRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceCopyPairResponseParams struct {
	// <p>创建的CVM复制对ID列表</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstanceCopyPairResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstanceCopyPairResponseParams `json:"Response"`
}

func (r *CreateInstanceCopyPairResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceCopyPairResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceDrillPairsRequestParams struct {
	// 所属容灾保护组
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 演练组vpc
	DrillPairGroupVpc *string `json:"DrillPairGroupVpc,omitnil,omitempty" name:"DrillPairGroupVpc"`

	// 文件系统复制对名称,不传则新名称为“未命名”
	DrillPairGroupName *string `json:"DrillPairGroupName,omitnil,omitempty" name:"DrillPairGroupName"`

	// 用于保证请求幂等性的字符串。该字符串由客户生成，需保证不同请求之间唯一，最大值不超过64个ASCII字符。若不指定该参数，则无法保证请求的幂等性
	CreationToken *string `json:"CreationToken,omitnil,omitempty" name:"CreationToken"`

	// 指定创建入哪个演练组
	DrillPairGroupId *string `json:"DrillPairGroupId,omitnil,omitempty" name:"DrillPairGroupId"`

	// 创建目标演练实例的参数列表
	CreateTargetInstanceParameters []*CreateInstanceModel `json:"CreateTargetInstanceParameters,omitnil,omitempty" name:"CreateTargetInstanceParameters"`
}

type CreateInstanceDrillPairsRequest struct {
	*tchttp.BaseRequest
	
	// 所属容灾保护组
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 演练组vpc
	DrillPairGroupVpc *string `json:"DrillPairGroupVpc,omitnil,omitempty" name:"DrillPairGroupVpc"`

	// 文件系统复制对名称,不传则新名称为“未命名”
	DrillPairGroupName *string `json:"DrillPairGroupName,omitnil,omitempty" name:"DrillPairGroupName"`

	// 用于保证请求幂等性的字符串。该字符串由客户生成，需保证不同请求之间唯一，最大值不超过64个ASCII字符。若不指定该参数，则无法保证请求的幂等性
	CreationToken *string `json:"CreationToken,omitnil,omitempty" name:"CreationToken"`

	// 指定创建入哪个演练组
	DrillPairGroupId *string `json:"DrillPairGroupId,omitnil,omitempty" name:"DrillPairGroupId"`

	// 创建目标演练实例的参数列表
	CreateTargetInstanceParameters []*CreateInstanceModel `json:"CreateTargetInstanceParameters,omitnil,omitempty" name:"CreateTargetInstanceParameters"`
}

func (r *CreateInstanceDrillPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceDrillPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroupId")
	delete(f, "DrillPairGroupVpc")
	delete(f, "DrillPairGroupName")
	delete(f, "CreationToken")
	delete(f, "DrillPairGroupId")
	delete(f, "CreateTargetInstanceParameters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstanceDrillPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceDrillPairsResponseParams struct {
	// 演练对ID列表
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstanceDrillPairsResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstanceDrillPairsResponseParams `json:"Response"`
}

func (r *CreateInstanceDrillPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceDrillPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateInstanceModel struct {
	// <p>源CVM ID</p>
	SourceInstanceId *string `json:"SourceInstanceId,omitnil,omitempty" name:"SourceInstanceId"`

	// <p>实例计费模式</p>
	InstanceChargeType *string `json:"InstanceChargeType,omitnil,omitempty" name:"InstanceChargeType"`

	// <p>实例所在的位置。通过该参数可以指定实例所属可用区，所属项目等属性。</p>
	Placement *Placement `json:"Placement,omitnil,omitempty" name:"Placement"`

	// <p>镜像ID</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>指定系统盘规格</p>
	SystemDisk *DiskModel `json:"SystemDisk,omitnil,omitempty" name:"SystemDisk"`

	// <p>预付费模式，即包年包月相关参数设置。通过该参数可以指定包年包月实例的购买时长、是否设置自动续费等属性。若指定实例的付费模式为预付费则该参数必传。</p>
	InstanceChargePrepaid *InstanceChargePrepaid `json:"InstanceChargePrepaid,omitnil,omitempty" name:"InstanceChargePrepaid"`

	// <p>实例类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>指定数据盘规格列表</p>
	DataDisks []*DiskModel `json:"DataDisks,omitnil,omitempty" name:"DataDisks"`

	// <p>私有网络相关信息配置</p>
	VirtualPrivateCloud *VirtualPrivateCloud `json:"VirtualPrivateCloud,omitnil,omitempty" name:"VirtualPrivateCloud"`

	// <p>公网带宽相关信息设置</p>
	InternetAccessible *InternetAccessible `json:"InternetAccessible,omitnil,omitempty" name:"InternetAccessible"`

	// <p>实例显示名称。不传则新实例名为&quot;未命名&quot;。最大长度不能超60个字节。</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>实例登录设置</p>
	LoginSettings *LoginSettings `json:"LoginSettings,omitnil,omitempty" name:"LoginSettings"`

	// <p>增强服务配置</p>
	EnhancedService *EnhancedService `json:"EnhancedService,omitnil,omitempty" name:"EnhancedService"`

	// <p>竞价实例最高出价</p>
	SpotPrice *string `json:"SpotPrice,omitnil,omitempty" name:"SpotPrice"`

	// <p>实例主机名</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// <p>提供给实例使用的用户数据</p>
	UserData *string `json:"UserData,omitnil,omitempty" name:"UserData"`

	// <p>放置群组ID</p>
	DisasterRecoverGroupIds []*string `json:"DisasterRecoverGroupIds,omitnil,omitempty" name:"DisasterRecoverGroupIds"`

	// <p>关机计费模式，默认关机收费（KEEP_CHARGING / STOP_CHARGING），仅 CreateInstanceCopyPair 场景生效</p>
	StoppedMode *string `json:"StoppedMode,omitnil,omitempty" name:"StoppedMode"`

	// <p>容灾演练使用的复制对ID，仅 CreateInstanceDrillPairs 场景生效</p>
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// <p>容灾演练的恢复时间点，仅 CreateInstanceDrillPairs 场景生效</p>
	RecoveryTime *string `json:"RecoveryTime,omitnil,omitempty" name:"RecoveryTime"`

	// <p>创建复制对场景使用，目标端加密盘使用的 KMS ID 信息，只有生产端 CVM 包含加密盘时需要传。</p>
	DiskKmsInfos []*DiskKmsInfo `json:"DiskKmsInfos,omitnil,omitempty" name:"DiskKmsInfos"`

	// <p>实例所属安全组。若不指定该参数，则绑定指定项目下的默认安全组，如默认安全组不存在则将自动创建。</p>
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`
}

// Predefined struct for user
type CreateSecurityGroupMappingRequestParams struct {
	// 生产端实例绑定的安全组ID
	SrcSecurityGroupId *string `json:"SrcSecurityGroupId,omitnil,omitempty" name:"SrcSecurityGroupId"`

	// 容灾端实例绑定的安全组ID
	TargetSecurityGroupId *string `json:"TargetSecurityGroupId,omitnil,omitempty" name:"TargetSecurityGroupId"`

	// 安全组映射所属的站点对ID。
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`
}

type CreateSecurityGroupMappingRequest struct {
	*tchttp.BaseRequest
	
	// 生产端实例绑定的安全组ID
	SrcSecurityGroupId *string `json:"SrcSecurityGroupId,omitnil,omitempty" name:"SrcSecurityGroupId"`

	// 容灾端实例绑定的安全组ID
	TargetSecurityGroupId *string `json:"TargetSecurityGroupId,omitnil,omitempty" name:"TargetSecurityGroupId"`

	// 安全组映射所属的站点对ID。
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`
}

func (r *CreateSecurityGroupMappingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecurityGroupMappingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SrcSecurityGroupId")
	delete(f, "TargetSecurityGroupId")
	delete(f, "SitePairId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSecurityGroupMappingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSecurityGroupMappingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSecurityGroupMappingResponse struct {
	*tchttp.BaseResponse
	Response *CreateSecurityGroupMappingResponseParams `json:"Response"`
}

func (r *CreateSecurityGroupMappingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecurityGroupMappingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CrossCloudDetails struct {
	// 源端云名称（跨云对端云名称）
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceCloudName *string `json:"SourceCloudName,omitnil,omitempty" name:"SourceCloudName"`

	// 目标端云名称（跨云本端云名称）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetCloudName *string `json:"TargetCloudName,omitnil,omitempty" name:"TargetCloudName"`

	// 源端云AppId
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceAppId *int64 `json:"SourceAppId,omitnil,omitempty" name:"SourceAppId"`

	// 源端云主账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceUin *string `json:"SourceUin,omitnil,omitempty" name:"SourceUin"`

	// 源端云子账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceSubAccountUin *string `json:"SourceSubAccountUin,omitnil,omitempty" name:"SourceSubAccountUin"`

	// 源端云用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceUserName *string `json:"SourceUserName,omitnil,omitempty" name:"SourceUserName"`

	// 目标端云AppId
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetAppId *int64 `json:"TargetAppId,omitnil,omitempty" name:"TargetAppId"`

	// 目标端云主账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetUin *string `json:"TargetUin,omitnil,omitempty" name:"TargetUin"`

	// 目标端云子账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetSubAccountUin *string `json:"TargetSubAccountUin,omitnil,omitempty" name:"TargetSubAccountUin"`

	// 对端云的地域显示名
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerRegionName *string `json:"PeerRegionName,omitnil,omitempty" name:"PeerRegionName"`

	// 对端云的可用区显示名
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerZoneName *string `json:"PeerZoneName,omitnil,omitempty" name:"PeerZoneName"`

	// 对端云的VPC显示名
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerVpcName *string `json:"PeerVpcName,omitnil,omitempty" name:"PeerVpcName"`
}

// Predefined struct for user
type DeleteAutoBackupPoliciesRequestParams struct {
	// 备份策略 ID 列表
	AutoBackupPolicyIds []*string `json:"AutoBackupPolicyIds,omitnil,omitempty" name:"AutoBackupPolicyIds"`
}

type DeleteAutoBackupPoliciesRequest struct {
	*tchttp.BaseRequest
	
	// 备份策略 ID 列表
	AutoBackupPolicyIds []*string `json:"AutoBackupPolicyIds,omitnil,omitempty" name:"AutoBackupPolicyIds"`
}

func (r *DeleteAutoBackupPoliciesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoBackupPoliciesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AutoBackupPolicyIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAutoBackupPoliciesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAutoBackupPoliciesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAutoBackupPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAutoBackupPoliciesResponseParams `json:"Response"`
}

func (r *DeleteAutoBackupPoliciesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoBackupPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBackupGroupsRequestParams struct {
	// 备份组ID列表。
	BackupGroupIds []*string `json:"BackupGroupIds,omitnil,omitempty" name:"BackupGroupIds"`
}

type DeleteBackupGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 备份组ID列表。
	BackupGroupIds []*string `json:"BackupGroupIds,omitnil,omitempty" name:"BackupGroupIds"`
}

func (r *DeleteBackupGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBackupGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBackupGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBackupGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBackupGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBackupGroupsResponseParams `json:"Response"`
}

func (r *DeleteBackupGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBackupGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBackupVaultsRequestParams struct {
	// 备份库 ID 列表
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`
}

type DeleteBackupVaultsRequest struct {
	*tchttp.BaseRequest
	
	// 备份库 ID 列表
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`
}

func (r *DeleteBackupVaultsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBackupVaultsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VaultIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBackupVaultsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBackupVaultsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBackupVaultsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBackupVaultsResponseParams `json:"Response"`
}

func (r *DeleteBackupVaultsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBackupVaultsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCopyPairsRequestParams struct {
	// 要删除的复制对ID列表（长度 1~10）
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要删除复制对的类型，可选值：DISK、INSTANCE、CFS
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// 是否一并删除容灾站点云盘，默认 true（容灾盘数据可能处于中间状态，保留也无法正常使用）
	DeleteTargetResource *bool `json:"DeleteTargetResource,omitnil,omitempty" name:"DeleteTargetResource"`
}

type DeleteCopyPairsRequest struct {
	*tchttp.BaseRequest
	
	// 要删除的复制对ID列表（长度 1~10）
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要删除复制对的类型，可选值：DISK、INSTANCE、CFS
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// 是否一并删除容灾站点云盘，默认 true（容灾盘数据可能处于中间状态，保留也无法正常使用）
	DeleteTargetResource *bool `json:"DeleteTargetResource,omitnil,omitempty" name:"DeleteTargetResource"`
}

func (r *DeleteCopyPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCopyPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	delete(f, "DeleteTargetResource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCopyPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCopyPairsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCopyPairsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCopyPairsResponseParams `json:"Response"`
}

func (r *DeleteCopyPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCopyPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoveryProtectGroupsRequestParams struct {
	// 删除容灾保护组ID列表，最多10个
	ProtectGroups []*string `json:"ProtectGroups,omitnil,omitempty" name:"ProtectGroups"`
}

type DeleteDisasterRecoveryProtectGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 删除容灾保护组ID列表，最多10个
	ProtectGroups []*string `json:"ProtectGroups,omitnil,omitempty" name:"ProtectGroups"`
}

func (r *DeleteDisasterRecoveryProtectGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoveryProtectGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroups")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDisasterRecoveryProtectGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoveryProtectGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDisasterRecoveryProtectGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDisasterRecoveryProtectGroupsResponseParams `json:"Response"`
}

func (r *DeleteDisasterRecoveryProtectGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoveryProtectGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoverySitePairsRequestParams struct {
	// 删除容灾策略ID列表
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`
}

type DeleteDisasterRecoverySitePairsRequest struct {
	*tchttp.BaseRequest
	
	// 删除容灾策略ID列表
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`
}

func (r *DeleteDisasterRecoverySitePairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoverySitePairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDisasterRecoverySitePairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoverySitePairsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDisasterRecoverySitePairsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDisasterRecoverySitePairsResponseParams `json:"Response"`
}

func (r *DeleteDisasterRecoverySitePairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoverySitePairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoveryVpcMappingRequestParams struct {
	// 删除容灾vpc映射主键id列表
	VpcMappingIds []*uint64 `json:"VpcMappingIds,omitnil,omitempty" name:"VpcMappingIds"`
}

type DeleteDisasterRecoveryVpcMappingRequest struct {
	*tchttp.BaseRequest
	
	// 删除容灾vpc映射主键id列表
	VpcMappingIds []*uint64 `json:"VpcMappingIds,omitnil,omitempty" name:"VpcMappingIds"`
}

func (r *DeleteDisasterRecoveryVpcMappingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoveryVpcMappingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VpcMappingIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDisasterRecoveryVpcMappingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDisasterRecoveryVpcMappingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDisasterRecoveryVpcMappingResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDisasterRecoveryVpcMappingResponseParams `json:"Response"`
}

func (r *DeleteDisasterRecoveryVpcMappingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDisasterRecoveryVpcMappingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteDrillPairResult struct {
	// 演练对ID。
	DrillPairId *string `json:"DrillPairId,omitnil,omitempty" name:"DrillPairId"`

	// 删除结果码。成功为 Success，失败为对应错误码（如 InternalError.ComponentError）。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 删除结果描述信息，成功时为空串。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

// Predefined struct for user
type DeleteDrillPairsRequestParams struct {
	// 要删除演练对的类型，其类型枚举跟复制对保持一致。枚举值：DISK / INSTANCE / CFS。
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 要删除的演练对列表。长度范围 [1, 10]。
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`

	// 要删除的演练组id列表。
	DrillGroupIds []*string `json:"DrillGroupIds,omitnil,omitempty" name:"DrillGroupIds"`

	// 是否一并删除演练CFS/CVM/DISK演练资源。
	DeleteDrillResource *bool `json:"DeleteDrillResource,omitnil,omitempty" name:"DeleteDrillResource"`
}

type DeleteDrillPairsRequest struct {
	*tchttp.BaseRequest
	
	// 要删除演练对的类型，其类型枚举跟复制对保持一致。枚举值：DISK / INSTANCE / CFS。
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 要删除的演练对列表。长度范围 [1, 10]。
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`

	// 要删除的演练组id列表。
	DrillGroupIds []*string `json:"DrillGroupIds,omitnil,omitempty" name:"DrillGroupIds"`

	// 是否一并删除演练CFS/CVM/DISK演练资源。
	DeleteDrillResource *bool `json:"DeleteDrillResource,omitnil,omitempty" name:"DeleteDrillResource"`
}

func (r *DeleteDrillPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDrillPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillPairType")
	delete(f, "DrillPairIds")
	delete(f, "DrillGroupIds")
	delete(f, "DeleteDrillResource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDrillPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDrillPairsResponseParams struct {
	// 删除演练对的逐条结果列表。
	DeleteDrillPairResultSet []*DeleteDrillPairResult `json:"DeleteDrillPairResultSet,omitnil,omitempty" name:"DeleteDrillPairResultSet"`

	// 成功标记为删除的演练组ID列表。
	DeleteDrillPairGroupSet []*string `json:"DeleteDrillPairGroupSet,omitnil,omitempty" name:"DeleteDrillPairGroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDrillPairsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDrillPairsResponseParams `json:"Response"`
}

func (r *DeleteDrillPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDrillPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupPlansRequestParams struct {
	// <p>备份计划 ID 列表</p>
	PlanIds []*string `json:"PlanIds,omitnil,omitempty" name:"PlanIds"`
}

type DeleteFileBackupPlansRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份计划 ID 列表</p>
	PlanIds []*string `json:"PlanIds,omitnil,omitempty" name:"PlanIds"`
}

func (r *DeleteFileBackupPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFileBackupPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupPlansResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFileBackupPlansResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFileBackupPlansResponseParams `json:"Response"`
}

func (r *DeleteFileBackupPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupSourcesRequestParams struct {
	// <p>备份源 ID 列表（bs-xxx/cfs-xxx/ins-xxx），单次最多 100 个</p>
	BackupSourceIds []*string `json:"BackupSourceIds,omitnil,omitempty" name:"BackupSourceIds"`
}

type DeleteFileBackupSourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份源 ID 列表（bs-xxx/cfs-xxx/ins-xxx），单次最多 100 个</p>
	BackupSourceIds []*string `json:"BackupSourceIds,omitnil,omitempty" name:"BackupSourceIds"`
}

func (r *DeleteFileBackupSourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupSourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupSourceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFileBackupSourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupSourcesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFileBackupSourcesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFileBackupSourcesResponseParams `json:"Response"`
}

func (r *DeleteFileBackupSourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupSourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupsRequestParams struct {

}

type DeleteFileBackupsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DeleteFileBackupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteFileBackupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteFileBackupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteFileBackupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteFileBackupsResponseParams `json:"Response"`
}

func (r *DeleteFileBackupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteFileBackupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecurityGroupMappingRequestParams struct {
	// 要删除安全组映射所属的站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 要删除的安全组映射ID列表
	SecurityGroupMappingIds []*string `json:"SecurityGroupMappingIds,omitnil,omitempty" name:"SecurityGroupMappingIds"`
}

type DeleteSecurityGroupMappingRequest struct {
	*tchttp.BaseRequest
	
	// 要删除安全组映射所属的站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 要删除的安全组映射ID列表
	SecurityGroupMappingIds []*string `json:"SecurityGroupMappingIds,omitnil,omitempty" name:"SecurityGroupMappingIds"`
}

func (r *DeleteSecurityGroupMappingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecurityGroupMappingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairId")
	delete(f, "SecurityGroupMappingIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSecurityGroupMappingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecurityGroupMappingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSecurityGroupMappingResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSecurityGroupMappingResponseParams `json:"Response"`
}

func (r *DeleteSecurityGroupMappingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecurityGroupMappingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeniedAction struct {
	// 不能操作的接口名。
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 接口不能操作的原因。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 接口不能操作对应提示的错误码。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`
}

// Predefined struct for user
type DescribeAutoBackupPoliciesRequestParams struct {
	// <p>过滤条件，支持以下Name：</p><ul><li>auto-backup-policy-id - 按定期备份策略ID过滤，如abp-xxx。</li><li>auto-backup-policy-state - 按定期备份策略状态过滤，如NORMAL。</li><li>auto-backup-policy-name - 按定期备份策略名称过滤，支持模糊匹配。</li><li>tag - 按标签键值对过滤，需包含Key和/或Value。</li><li>tag-key - 按标签键过滤。</li><li>tag-value - 按标签值过滤。</li><li>tag:tag-key - 按指定标签键的标签值过滤。</li><li>vault-id - 按备份库ID过滤。</li><li>storage-type - 按存储类型过滤：COMMON（普通模式）、VAULT（备份库模式）。</li></ul>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeAutoBackupPoliciesRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件，支持以下Name：</p><ul><li>auto-backup-policy-id - 按定期备份策略ID过滤，如abp-xxx。</li><li>auto-backup-policy-state - 按定期备份策略状态过滤，如NORMAL。</li><li>auto-backup-policy-name - 按定期备份策略名称过滤，支持模糊匹配。</li><li>tag - 按标签键值对过滤，需包含Key和/或Value。</li><li>tag-key - 按标签键过滤。</li><li>tag-value - 按标签值过滤。</li><li>tag:tag-key - 按指定标签键的标签值过滤。</li><li>vault-id - 按备份库ID过滤。</li><li>storage-type - 按存储类型过滤：COMMON（普通模式）、VAULT（备份库模式）。</li></ul>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeAutoBackupPoliciesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoBackupPoliciesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoBackupPoliciesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoBackupPoliciesResponseParams struct {
	// <p>符合条件的总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>备份策略列表详情。</p>
	AutoBackupPolicySet []*AutoBackupPolicy `json:"AutoBackupPolicySet,omitnil,omitempty" name:"AutoBackupPolicySet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoBackupPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoBackupPoliciesResponseParams `json:"Response"`
}

func (r *DescribeAutoBackupPoliciesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoBackupPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupRollbackTasksRequestParams struct {
	// <p>过滤条件。</p><ul><li>task-id - Array of String - 是否必填：否 - 按恢复任务ID过滤。</li><li>backup-group-id - Array of String - 是否必填：否 - 按备份组ID过滤。</li><li>source-instance-id - Array of String - 是否必填：否 - 按源实例ID过滤，如 ins-xxx。</li><li>target-instance-id - Array of String - 是否必填：否 - 按目标实例ID过滤，如 ins-xxx。</li><li>instance-id - Array of String - 是否必填：否 - 按实例ID过滤，同时匹配源实例和目标实例。</li><li>status - Array of String - 是否必填：否 - 按恢复任务状态过滤，取值：init（初始化）、migrating（恢复中）、done（已完成）、failed（失败）、partialSuccess（部分成功）。</li><li>rollback-type - Array of String - 是否必填：否 - 按恢复类型过滤，取值：ORIGINAL（原实例恢复）、NEW（新建实例恢复）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBackupGroupRollbackTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件。</p><ul><li>task-id - Array of String - 是否必填：否 - 按恢复任务ID过滤。</li><li>backup-group-id - Array of String - 是否必填：否 - 按备份组ID过滤。</li><li>source-instance-id - Array of String - 是否必填：否 - 按源实例ID过滤，如 ins-xxx。</li><li>target-instance-id - Array of String - 是否必填：否 - 按目标实例ID过滤，如 ins-xxx。</li><li>instance-id - Array of String - 是否必填：否 - 按实例ID过滤，同时匹配源实例和目标实例。</li><li>status - Array of String - 是否必填：否 - 按恢复任务状态过滤，取值：init（初始化）、migrating（恢复中）、done（已完成）、failed（失败）、partialSuccess（部分成功）。</li><li>rollback-type - Array of String - 是否必填：否 - 按恢复类型过滤，取值：ORIGINAL（原实例恢复）、NEW（新建实例恢复）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBackupGroupRollbackTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupRollbackTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupGroupRollbackTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupRollbackTasksResponseParams struct {
	// <p>符合条件的总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>备份组恢复详情。</p>
	RollbackTaskSet []*BackupGroupRollbackTask `json:"RollbackTaskSet,omitnil,omitempty" name:"RollbackTaskSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupGroupRollbackTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupGroupRollbackTasksResponseParams `json:"Response"`
}

func (r *DescribeBackupGroupRollbackTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupRollbackTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupsDeniedActionsRequestParams struct {
	// 备份组列表
	BackupGroupIds []*string `json:"BackupGroupIds,omitnil,omitempty" name:"BackupGroupIds"`
}

type DescribeBackupGroupsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 备份组列表
	BackupGroupIds []*string `json:"BackupGroupIds,omitnil,omitempty" name:"BackupGroupIds"`
}

func (r *DescribeBackupGroupsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupGroupsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupsDeniedActionsResponseParams struct {
	// 备份组不允许操作信息
	BackupGroupDeniedActionSet []*BackupGroupDeniedAction `json:"BackupGroupDeniedActionSet,omitnil,omitempty" name:"BackupGroupDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupGroupsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupGroupsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeBackupGroupsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupsRequestParams struct {
	// <p>过滤条件。</p><ul><li>backup-group-id - Array of String - 是否必填：否 - 按备份组ID过滤。</li><li>backup-group-name - Array of String - 是否必填：否 - 按备份组名称过滤，支持模糊匹配，多个取值之间为“或”关系。</li><li>backup-group-state - Array of String - 是否必填：否 - 按备份组状态过滤，取值：NORMAL（正常）、CREATING（创建中）、ROLLBACKING（回滚中）、TORECYCLE（待回收）。</li><li>backup-id - Array of String - 是否必填：否 - 按备份组内的备份ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按备份组所属实例ID过滤，如 ins-xxx。</li><li>auto-backup-policy-id - Array of String - 是否必填：否 - 按创建备份组的定期备份策略ID过滤。</li><li>create-time-range - Array of String - 是否必填：否 - 按创建时间范围过滤，需传入 2 个取值（起始时间、结束时间），格式为 YYYY-MM-DD HH:MM:SS。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded；其中 create-time-range 另有特定的取值数量要求，以该过滤条件的说明为准。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBackupGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件。</p><ul><li>backup-group-id - Array of String - 是否必填：否 - 按备份组ID过滤。</li><li>backup-group-name - Array of String - 是否必填：否 - 按备份组名称过滤，支持模糊匹配，多个取值之间为“或”关系。</li><li>backup-group-state - Array of String - 是否必填：否 - 按备份组状态过滤，取值：NORMAL（正常）、CREATING（创建中）、ROLLBACKING（回滚中）、TORECYCLE（待回收）。</li><li>backup-id - Array of String - 是否必填：否 - 按备份组内的备份ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按备份组所属实例ID过滤，如 ins-xxx。</li><li>auto-backup-policy-id - Array of String - 是否必填：否 - 按创建备份组的定期备份策略ID过滤。</li><li>create-time-range - Array of String - 是否必填：否 - 按创建时间范围过滤，需传入 2 个取值（起始时间、结束时间），格式为 YYYY-MM-DD HH:MM:SS。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded；其中 create-time-range 另有特定的取值数量要求，以该过滤条件的说明为准。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBackupGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupGroupsResponseParams struct {
	// 符合条件的总数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 备份列表详情。
	BackupGroupSet []*BackupGroup `json:"BackupGroupSet,omitnil,omitempty" name:"BackupGroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupGroupsResponseParams `json:"Response"`
}

func (r *DescribeBackupGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupInstancesRequestParams struct {
	// <p>过滤条件。;instance-id - Array of String - 是否必填：否 -（过滤条件）按实例ID过滤。;auto-backup-policy-id - Array of String - 是否必填：否 -（过滤条件）按照实例绑定的定期备份策略过滤。;auto-backup-policy-name - Array of String - 是否必填：否 -（过滤条件）按照云硬盘绑定的定期备份策略名称过滤。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBackupInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件。;instance-id - Array of String - 是否必填：否 -（过滤条件）按实例ID过滤。;auto-backup-policy-id - Array of String - 是否必填：否 -（过滤条件）按照实例绑定的定期备份策略过滤。;auto-backup-policy-name - Array of String - 是否必填：否 -（过滤条件）按照云硬盘绑定的定期备份策略名称过滤。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBackupInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupInstancesResponseParams struct {
	// <p>符合条件的受保护实例总数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>符合条件的受保护实例详情</p>
	BackupInstanceSet []*BackupInstance `json:"BackupInstanceSet,omitnil,omitempty" name:"BackupInstanceSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupInstancesResponseParams `json:"Response"`
}

func (r *DescribeBackupInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupOverviewGeneralRequestParams struct {
	// <p>是否查询全部地域。false-仅当前地域（默认），true-全部地域汇总</p>
	AllRegions *bool `json:"AllRegions,omitnil,omitempty" name:"AllRegions"`
}

type DescribeBackupOverviewGeneralRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否查询全部地域。false-仅当前地域（默认），true-全部地域汇总</p>
	AllRegions *bool `json:"AllRegions,omitnil,omitempty" name:"AllRegions"`
}

func (r *DescribeBackupOverviewGeneralRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupOverviewGeneralRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AllRegions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupOverviewGeneralRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupOverviewGeneralResponseParams struct {
	// <p>整机备份（CVM 备份组）概览数据</p>
	InstanceBackupOverview *InstanceBackupOverview `json:"InstanceBackupOverview,omitnil,omitempty" name:"InstanceBackupOverview"`

	// <p>CVM文件备份概览数据</p>
	FileBackupOverview *FileBackupOverview `json:"FileBackupOverview,omitnil,omitempty" name:"FileBackupOverview"`

	// <p>备份策略概览</p>
	BackupPolicyOverview *BackupPolicyOverview `json:"BackupPolicyOverview,omitnil,omitempty" name:"BackupPolicyOverview"`

	// <p>备份库概览</p>
	BackupVaultOverview *BackupVaultOverview `json:"BackupVaultOverview,omitnil,omitempty" name:"BackupVaultOverview"`

	// <p>受保护资源概览</p>
	ProtectedResourceOverview *ProtectedResourceOverview `json:"ProtectedResourceOverview,omitnil,omitempty" name:"ProtectedResourceOverview"`

	// <p>CFS文件备份概览数据</p>
	CFSAgentBackupOverview *FileBackupOverview `json:"CFSAgentBackupOverview,omitnil,omitempty" name:"CFSAgentBackupOverview"`

	// <p>COS备份概览数据</p>
	COSAgentBackupOverview *FileBackupOverview `json:"COSAgentBackupOverview,omitnil,omitempty" name:"COSAgentBackupOverview"`

	// <p>非腾讯云虚拟机备份概览数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalCVMAgentBackupOverview *FileBackupOverview `json:"LocalCVMAgentBackupOverview,omitnil,omitempty" name:"LocalCVMAgentBackupOverview"`

	// <p>非腾讯云文件存储备份概览数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalCFSAgentBackupOverview *FileBackupOverview `json:"LocalCFSAgentBackupOverview,omitnil,omitempty" name:"LocalCFSAgentBackupOverview"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupOverviewGeneralResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupOverviewGeneralResponseParams `json:"Response"`
}

func (r *DescribeBackupOverviewGeneralResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupOverviewGeneralResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupPlansRequestParams struct {
	// 过滤条件，支持instance-id和auto-backup-policy-id
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBackupPlansRequest struct {
	*tchttp.BaseRequest
	
	// 过滤条件，支持instance-id和auto-backup-policy-id
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBackupPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupPlansResponseParams struct {
	// 符合条件的总数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 备份列表详情。
	BackupPlanSet []*BackupPlan `json:"BackupPlanSet,omitnil,omitempty" name:"BackupPlanSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupPlansResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupPlansResponseParams `json:"Response"`
}

func (r *DescribeBackupPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupVaultsDeniedActionsRequestParams struct {
	// 备份库ID列表
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`
}

type DescribeBackupVaultsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 备份库ID列表
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`
}

func (r *DescribeBackupVaultsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupVaultsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VaultIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupVaultsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupVaultsDeniedActionsResponseParams struct {
	// 备份库不允许操作信息
	BackupVaultDeniedActionSet []*VaultDeniedAction `json:"BackupVaultDeniedActionSet,omitnil,omitempty" name:"BackupVaultDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupVaultsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupVaultsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeBackupVaultsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupVaultsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupVaultsRequestParams struct {
	// <p>备份库ID列表</p>
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`

	// <p>过滤条件，支持vault-id、vault-name、status</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p><p>取值范围：[1, 100]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeBackupVaultsRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份库ID列表</p>
	VaultIds []*string `json:"VaultIds,omitnil,omitempty" name:"VaultIds"`

	// <p>过滤条件，支持vault-id、vault-name、status</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p><p>取值范围：[1, 100]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeBackupVaultsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupVaultsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VaultIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBackupVaultsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBackupVaultsResponseParams struct {
	// <p>符合条件的总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>备份库列表详情。</p>
	BackupVaultSet []*BackupVault `json:"BackupVaultSet,omitnil,omitempty" name:"BackupVaultSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBackupVaultsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBackupVaultsResponseParams `json:"Response"`
}

func (r *DescribeBackupVaultsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBackupVaultsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCommonBackupPointsRequestParams struct {
	// 实例列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type DescribeCommonBackupPointsRequest struct {
	*tchttp.BaseRequest
	
	// 实例列表
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *DescribeCommonBackupPointsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCommonBackupPointsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCommonBackupPointsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCommonBackupPointsResponseParams struct {
	// 符合条件的总数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 共同备份点详情。
	CommonBackupPointSet []*CommonBackupPoint `json:"CommonBackupPointSet,omitnil,omitempty" name:"CommonBackupPointSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCommonBackupPointsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCommonBackupPointsResponseParams `json:"Response"`
}

func (r *DescribeCommonBackupPointsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCommonBackupPointsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCopyPairsDeniedActionsRequestParams struct {
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要查询复制对的类型，枚举值：DISK（云硬盘）、INSTANCE（云服务器）、CFS（文件存储）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

type DescribeCopyPairsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要查询复制对的类型，枚举值：DISK（云硬盘）、INSTANCE（云服务器）、CFS（文件存储）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

func (r *DescribeCopyPairsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCopyPairsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCopyPairsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCopyPairsDeniedActionsResponseParams struct {
	// 复制对操作掩码列表，返回每个复制对被禁止执行的操作
	CopyPairDeniedActionSet []*CopyPairDeniedAction `json:"CopyPairDeniedActionSet,omitnil,omitempty" name:"CopyPairDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCopyPairsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCopyPairsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeCopyPairsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCopyPairsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCopyPairsRequestParams struct {
	// <p>要查询复制对的类型，可选值：DISK、INSTANCE、CFS</p>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>要查询复制对ID列表</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>过滤条件。</p><ul><li>copy-pair-id - Array of String - 是否必填：否 - 按复制对ID过滤。实例复制对（入参 CopyPairType 为 INSTANCE）取值格式为 cvmcopypair-xxxxxxxx，云硬盘/文件系统复制对取值格式为 copypair-xxxxxxxx，格式非法将报错。</li><li>copy-pair-name - Array of String - 是否必填：否 - 按复制对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>copy-pair-state - Array of String - 是否必填：否 - 按复制对状态过滤，取值：CREATING（创建中）、INIT（初始化）、RUNNING（启动中）、FULL_COPYING（全量复制中）、INC_COPYING（增量同步中）、COPY_FAILED（复制失败）、STOPPED（已停止）、SWITCHING（故障切换中）、SWITCH_SUCCESS（故障切换成功）、SWITCH_FAILED（故障切换失败）、REVERSE_WATTING（切换方向待启动）、TORECYCLE（待回收）、DELETED（已删除）。传入 TORECYCLE 时额外返回处于隔离状态的复制对；未传 TORECYCLE 时不返回隔离状态的复制对。取值非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按源端资源ID过滤，取值形态由入参 CopyPairType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-resource-id - Array of String - 是否必填：否 - 按目标端资源ID过滤，取值形态同 source-resource-id。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>protected-resource-id - Array of String - 是否必填：否 - 按受保护资源ID过滤，仅在入参 CopyPairType 为 INSTANCE（按源实例ID匹配）或 CFS（按源文件系统ID匹配）时生效。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>create-from - Array of String - 是否必填：否 - 按复制对创建端过滤，取值：LOCAL（本端创建）、PEER（对端创建）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为当前配置支持的地域ID，取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>query-protected-resource - Array of String - 是否必填：否 - 查询本端受保护资源，取值：true、false（不区分大小写）。该过滤条件一经传入即生效，筛选出对端创建的正向复制对、本端创建的反向复制对以及全部跨可用区复制对；传 true 与传 false 效果相同。</li><li>if-can-failover - Array of String - 是否必填：否 - 按是否可执行故障切换过滤，取值：true、false（不区分大小写）。传 true 返回存在保护点且状态为 INC_COPYING、SWITCH_FAILED、STOPPED 的复制对，传 false 返回其余复制对；true 与 false 同时传入时该过滤条件不生效，返回全部复制对。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序，可选值：ASC、DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段，可选值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>是否要查询保护时间点列表，默认 false。当设置为 true 时，必须同时传入 CopyPairIds 参数。</p>
	QueryProtectionTime *bool `json:"QueryProtectionTime,omitnil,omitempty" name:"QueryProtectionTime"`

	// <p>是否查询跨云+非跨云全部复制对，默认 false</p>
	GetAllCopyPair *bool `json:"GetAllCopyPair,omitnil,omitempty" name:"GetAllCopyPair"`

	// <p>是否要查询 CVM 创建参数（仅对延迟创建模式且目标 CVM 未创建的复制对生效），默认为true。为 true 时，每条 deferred_create=1 AND target_cvm_created=0 的 CVM 复制对出参会附带 CvmCreateParams 字段</p>
	QueryCvmCreateParams *bool `json:"QueryCvmCreateParams,omitnil,omitempty" name:"QueryCvmCreateParams"`

	// <p>复制对创建来源过滤。不传则查询所有；传 LOCAL 仅查本端创建的复制对，传 PEER 仅查对端创建的复制对。</p><p>枚举值：</p><ul><li>LOCAL： 仅查本端创建的复制对</li><li>PEER： 仅查对端创建的复制对</li></ul>
	CreateFrom *string `json:"CreateFrom,omitnil,omitempty" name:"CreateFrom"`
}

type DescribeCopyPairsRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询复制对的类型，可选值：DISK、INSTANCE、CFS</p>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>要查询复制对ID列表</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>过滤条件。</p><ul><li>copy-pair-id - Array of String - 是否必填：否 - 按复制对ID过滤。实例复制对（入参 CopyPairType 为 INSTANCE）取值格式为 cvmcopypair-xxxxxxxx，云硬盘/文件系统复制对取值格式为 copypair-xxxxxxxx，格式非法将报错。</li><li>copy-pair-name - Array of String - 是否必填：否 - 按复制对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>copy-pair-state - Array of String - 是否必填：否 - 按复制对状态过滤，取值：CREATING（创建中）、INIT（初始化）、RUNNING（启动中）、FULL_COPYING（全量复制中）、INC_COPYING（增量同步中）、COPY_FAILED（复制失败）、STOPPED（已停止）、SWITCHING（故障切换中）、SWITCH_SUCCESS（故障切换成功）、SWITCH_FAILED（故障切换失败）、REVERSE_WATTING（切换方向待启动）、TORECYCLE（待回收）、DELETED（已删除）。传入 TORECYCLE 时额外返回处于隔离状态的复制对；未传 TORECYCLE 时不返回隔离状态的复制对。取值非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按源端资源ID过滤，取值形态由入参 CopyPairType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-resource-id - Array of String - 是否必填：否 - 按目标端资源ID过滤，取值形态同 source-resource-id。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>protected-resource-id - Array of String - 是否必填：否 - 按受保护资源ID过滤，仅在入参 CopyPairType 为 INSTANCE（按源实例ID匹配）或 CFS（按源文件系统ID匹配）时生效。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>create-from - Array of String - 是否必填：否 - 按复制对创建端过滤，取值：LOCAL（本端创建）、PEER（对端创建）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为当前配置支持的地域ID，取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>query-protected-resource - Array of String - 是否必填：否 - 查询本端受保护资源，取值：true、false（不区分大小写）。该过滤条件一经传入即生效，筛选出对端创建的正向复制对、本端创建的反向复制对以及全部跨可用区复制对；传 true 与传 false 效果相同。</li><li>if-can-failover - Array of String - 是否必填：否 - 按是否可执行故障切换过滤，取值：true、false（不区分大小写）。传 true 返回存在保护点且状态为 INC_COPYING、SWITCH_FAILED、STOPPED 的复制对，传 false 返回其余复制对；true 与 false 同时传入时该过滤条件不生效，返回全部复制对。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序，可选值：ASC、DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段，可选值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>是否要查询保护时间点列表，默认 false。当设置为 true 时，必须同时传入 CopyPairIds 参数。</p>
	QueryProtectionTime *bool `json:"QueryProtectionTime,omitnil,omitempty" name:"QueryProtectionTime"`

	// <p>是否查询跨云+非跨云全部复制对，默认 false</p>
	GetAllCopyPair *bool `json:"GetAllCopyPair,omitnil,omitempty" name:"GetAllCopyPair"`

	// <p>是否要查询 CVM 创建参数（仅对延迟创建模式且目标 CVM 未创建的复制对生效），默认为true。为 true 时，每条 deferred_create=1 AND target_cvm_created=0 的 CVM 复制对出参会附带 CvmCreateParams 字段</p>
	QueryCvmCreateParams *bool `json:"QueryCvmCreateParams,omitnil,omitempty" name:"QueryCvmCreateParams"`

	// <p>复制对创建来源过滤。不传则查询所有；传 LOCAL 仅查本端创建的复制对，传 PEER 仅查对端创建的复制对。</p><p>枚举值：</p><ul><li>LOCAL： 仅查本端创建的复制对</li><li>PEER： 仅查对端创建的复制对</li></ul>
	CreateFrom *string `json:"CreateFrom,omitnil,omitempty" name:"CreateFrom"`
}

func (r *DescribeCopyPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCopyPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairType")
	delete(f, "CopyPairIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "QueryProtectionTime")
	delete(f, "GetAllCopyPair")
	delete(f, "QueryCvmCreateParams")
	delete(f, "CreateFrom")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCopyPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCopyPairsResponseParams struct {
	// <p>符合条件的复制对总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>复制对列表。</p>
	CopyPairSet []*CopyPair `json:"CopyPairSet,omitnil,omitempty" name:"CopyPairSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCopyPairsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCopyPairsResponseParams `json:"Response"`
}

func (r *DescribeCopyPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCopyPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryDrillGroupsRequestParams struct {
	// 要查询的容灾演练组产品类型。枚举值：DISK / INSTANCE / CFS。
	DrillGroupType *string `json:"DrillGroupType,omitnil,omitempty" name:"DrillGroupType"`

	// 要查询的容灾演练组ID列表。
	DrillGroupIds []*string `json:"DrillGroupIds,omitnil,omitempty" name:"DrillGroupIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-drill-group-id - Array of String - 是否必填：否 - 按演练组ID过滤，取值格式为 dg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-drill-group-name - Array of String - 是否必填：否 - 按演练组名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-drill-group-state - Array of String - 是否必填：否 - 按演练组状态过滤，取值：NORMAL（可用）。已删除的演练组不会返回。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序。枚举值：ASC / DESC。
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段。枚举值：CREATE_TIME。
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeDisasterRecoveryDrillGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的容灾演练组产品类型。枚举值：DISK / INSTANCE / CFS。
	DrillGroupType *string `json:"DrillGroupType,omitnil,omitempty" name:"DrillGroupType"`

	// 要查询的容灾演练组ID列表。
	DrillGroupIds []*string `json:"DrillGroupIds,omitnil,omitempty" name:"DrillGroupIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-drill-group-id - Array of String - 是否必填：否 - 按演练组ID过滤，取值格式为 dg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-drill-group-name - Array of String - 是否必填：否 - 按演练组名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-drill-group-state - Array of String - 是否必填：否 - 按演练组状态过滤，取值：NORMAL（可用）。已删除的演练组不会返回。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序。枚举值：ASC / DESC。
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段。枚举值：CREATE_TIME。
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeDisasterRecoveryDrillGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryDrillGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillGroupType")
	delete(f, "DrillGroupIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoveryDrillGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryDrillGroupsResponseParams struct {
	// 有效的容灾演练组数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 容灾演练组列表。
	DrillGroupSet []*DisasterRecoveryDrillGroup `json:"DrillGroupSet,omitnil,omitempty" name:"DrillGroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoveryDrillGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoveryDrillGroupsResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoveryDrillGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryDrillGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryOverviewRequestParams struct {
	// 要查询的产品/复制对的类型，枚举值：• DISK：云硬盘类型复制对• INSTANCE：CVM 实例复制对• CFS：文件存储复制对• ALL：聚合当前支持的类型；默认为CFS
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

type DescribeDisasterRecoveryOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的产品/复制对的类型，枚举值：• DISK：云硬盘类型复制对• INSTANCE：CVM 实例复制对• CFS：文件存储复制对• ALL：聚合当前支持的类型；默认为CFS
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

func (r *DescribeDisasterRecoveryOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoveryOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryOverviewResponseParams struct {
	// 跨所有地域聚合后的容灾总览数据
	DisasterRecoveryOverview *DisasterRecoveryOverview `json:"DisasterRecoveryOverview,omitnil,omitempty" name:"DisasterRecoveryOverview"`

	// 按地域拆分的容灾总览列表
	OverviewInRegionSet []*DisasterRecoveryOverview `json:"OverviewInRegionSet,omitnil,omitempty" name:"OverviewInRegionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoveryOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoveryOverviewResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoveryOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryProtectGroupsRequestParams struct {
	// <p>要查询的容灾保护组产品类型，枚举值：DISK / INSTANCE / CFS。</p>
	ProtectGroupType *string `json:"ProtectGroupType,omitnil,omitempty" name:"ProtectGroupType"`

	// <p>要查询的容灾保护组ID列表。</p>
	ProtectGroupIds []*string `json:"ProtectGroupIds,omitnil,omitempty" name:"ProtectGroupIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-name - Array of String - 是否必填：否 - 按容灾保护组名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按保护组内复制对的源端资源ID过滤，取值形态由入参 ProtectGroupType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-resource-id - Array of String - 是否必填：否 - 按保护组内复制对的目标端资源ID过滤，取值形态同 source-resource-id。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为地域ID；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeDisasterRecoveryProtectGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询的容灾保护组产品类型，枚举值：DISK / INSTANCE / CFS。</p>
	ProtectGroupType *string `json:"ProtectGroupType,omitnil,omitempty" name:"ProtectGroupType"`

	// <p>要查询的容灾保护组ID列表。</p>
	ProtectGroupIds []*string `json:"ProtectGroupIds,omitnil,omitempty" name:"ProtectGroupIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-protect-group-name - Array of String - 是否必填：否 - 按容灾保护组名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按保护组内复制对的源端资源ID过滤，取值形态由入参 ProtectGroupType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-resource-id - Array of String - 是否必填：否 - 按保护组内复制对的目标端资源ID过滤，取值形态同 source-resource-id。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为地域ID；因可能为其他云的地域，不做取值校验。后端自动兼容数据方向：正向复制按源端匹配，反向复制按目标端匹配。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeDisasterRecoveryProtectGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryProtectGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroupType")
	delete(f, "ProtectGroupIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoveryProtectGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoveryProtectGroupsResponseParams struct {
	// <p>符合条件的容灾保护组总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>容灾保护组列表</p>
	ProtectGroupSet []*ProtectGroup `json:"ProtectGroupSet,omitnil,omitempty" name:"ProtectGroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoveryProtectGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoveryProtectGroupsResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoveryProtectGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoveryProtectGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySitePairsDeniedActionsRequestParams struct {
	// 要查询的容灾策略ID列表，单个ID格式为 sitepair-xxxxxxxx
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`
}

type DescribeDisasterRecoverySitePairsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的容灾策略ID列表，单个ID格式为 sitepair-xxxxxxxx
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`
}

func (r *DescribeDisasterRecoverySitePairsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySitePairsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoverySitePairsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySitePairsDeniedActionsResponseParams struct {
	// 每个容灾策略对应的禁止操作集合，返回顺序与入参 SitePairIds 一致
	SitePairDeniedActionSet []*SitePairDeniedAction `json:"SitePairDeniedActionSet,omitnil,omitempty" name:"SitePairDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoverySitePairsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoverySitePairsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoverySitePairsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySitePairsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySitePairsRequestParams struct {
	// <p>要查询的容灾策略产品类型。取值范围：INSTANCE 。</p><p>枚举值：</p><ul><li>INSTANCE： CVM站点对</li></ul>
	SitePairType *string `json:"SitePairType,omitnil,omitempty" name:"SitePairType"`

	// <p>要查询的容灾策略ID列表。</p>
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-site-pair-name - Array of String - 是否必填：否 - 按容灾站点对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-site-pair-state - Array of String - 是否必填：否 - 按容灾站点对状态过滤，取值：NORMAL（可用）。已删除的站点对不会返回。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>create-from - Array of String - 是否必填：否 - 按站点对创建端过滤，取值：LOCAL（本端创建）、PEER（对端创建）。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为可用区ID（如 ap-guangzhou-1）；因可能为其他地域的可用区，不做取值校验。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为地域ID；因可能为其他云的地域，不做取值校验。</li><li>source-cloud-name - Array of String - 是否必填：否 - 按源端云名称过滤，仅在入参 IsCrossCloud 为 true 时支持，其余场景传入将报错。</li><li>target-cloud-name - Array of String - 是否必填：否 - 按目标端云名称过滤，仅在入参 IsCrossCloud 为 true 时支持，其余场景传入将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序，DESC表示降序，ASC表示升序</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeDisasterRecoverySitePairsRequest struct {
	*tchttp.BaseRequest
	
	// <p>要查询的容灾策略产品类型。取值范围：INSTANCE 。</p><p>枚举值：</p><ul><li>INSTANCE： CVM站点对</li></ul>
	SitePairType *string `json:"SitePairType,omitnil,omitempty" name:"SitePairType"`

	// <p>要查询的容灾策略ID列表。</p>
	SitePairIds []*string `json:"SitePairIds,omitnil,omitempty" name:"SitePairIds"`

	// <p>过滤条件。</p><ul><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-site-pair-name - Array of String - 是否必填：否 - 按容灾站点对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>disaster-recovery-site-pair-state - Array of String - 是否必填：否 - 按容灾站点对状态过滤，取值：NORMAL（可用）。已删除的站点对不会返回。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>create-from - Array of String - 是否必填：否 - 按站点对创建端过滤，取值：LOCAL（本端创建）、PEER（对端创建）。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为可用区ID（如 ap-guangzhou-1）；因可能为其他地域的可用区，不做取值校验。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。</li><li>source-region - Array of String - 是否必填：否 - 按源端地域过滤，取值为地域ID（如 ap-guangzhou）；因可能为其他云的地域，不做取值校验。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为地域ID；因可能为其他云的地域，不做取值校验。</li><li>source-cloud-name - Array of String - 是否必填：否 - 按源端云名称过滤，仅在入参 IsCrossCloud 为 true 时支持，其余场景传入将报错。</li><li>target-cloud-name - Array of String - 是否必填：否 - 按目标端云名称过滤，仅在入参 IsCrossCloud 为 true 时支持，其余场景传入将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>输出结果按升序还是降序，DESC表示降序，ASC表示升序</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>输出结果的排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeDisasterRecoverySitePairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySitePairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairType")
	delete(f, "SitePairIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoverySitePairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySitePairsResponseParams struct {
	// <p>有效的容灾策略数量。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>容灾策略列表。</p>
	SitePairSet []*SitePair `json:"SitePairSet,omitnil,omitempty" name:"SitePairSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoverySitePairsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoverySitePairsResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoverySitePairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySitePairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySupportRegionRequestParams struct {
	// <p>状态过滤：valid（生效）/ invalid（停用）；为空则同时返回生效与停用的全部记录。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type DescribeDisasterRecoverySupportRegionRequest struct {
	*tchttp.BaseRequest
	
	// <p>状态过滤：valid（生效）/ invalid（停用）；为空则同时返回生效与停用的全部记录。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *DescribeDisasterRecoverySupportRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySupportRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisasterRecoverySupportRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisasterRecoverySupportRegionResponseParams struct {
	// <p>符合条件的支持的生产地域配置总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>支持的生产地域配置详情列表。</p>
	SupportRegionSet []*SupportRegionInfo `json:"SupportRegionSet,omitnil,omitempty" name:"SupportRegionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisasterRecoverySupportRegionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisasterRecoverySupportRegionResponseParams `json:"Response"`
}

func (r *DescribeDisasterRecoverySupportRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisasterRecoverySupportRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisksRequestParams struct {
	// 要查询信息的云盘ID列表
	DiskIds []*string `json:"DiskIds,omitnil,omitempty" name:"DiskIds"`

	// 云盘所在地域
	DiskRegion *string `json:"DiskRegion,omitnil,omitempty" name:"DiskRegion"`
}

type DescribeDisksRequest struct {
	*tchttp.BaseRequest
	
	// 要查询信息的云盘ID列表
	DiskIds []*string `json:"DiskIds,omitnil,omitempty" name:"DiskIds"`

	// 云盘所在地域
	DiskRegion *string `json:"DiskRegion,omitnil,omitempty" name:"DiskRegion"`
}

func (r *DescribeDisksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DiskIds")
	delete(f, "DiskRegion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDisksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDisksResponseParams struct {
	// 符合条件的云盘总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 云盘详情列表
	DiskInfoSet []*DiskInfo `json:"DiskInfoSet,omitnil,omitempty" name:"DiskInfoSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDisksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDisksResponseParams `json:"Response"`
}

func (r *DescribeDisksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDisksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDrillPairsDeniedActionsRequestParams struct {
	// 要查询演练对的类型，枚举值：DISK（云硬盘）、INSTANCE（云服务器）、CFS（文件存储）
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 演练对ID列表
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`
}

type DescribeDrillPairsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询演练对的类型，枚举值：DISK（云硬盘）、INSTANCE（云服务器）、CFS（文件存储）
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 演练对ID列表
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`
}

func (r *DescribeDrillPairsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDrillPairsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillPairType")
	delete(f, "DrillPairIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDrillPairsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDrillPairsDeniedActionsResponseParams struct {
	// 演练对操作掩码列表，返回每个演练对被禁止执行的操作
	DrillPairDeniedActionSet []*DrillPairDeniedAction `json:"DrillPairDeniedActionSet,omitnil,omitempty" name:"DrillPairDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDrillPairsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDrillPairsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeDrillPairsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDrillPairsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDrillPairsRequestParams struct {
	// 要查询演练对的类型。枚举值：DISK / INSTANCE / CFS。
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 要查询演练对ID列表。
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`

	// <p>过滤条件。</p><ul><li>drill-pair-id - Array of String - 是否必填：否 - 按演练对ID过滤，取值格式为 drillpair-xxxxxxxx，格式非法将报错。</li><li>drill-pair-name - Array of String - 是否必填：否 - 按演练对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>drill-pair-state - Array of String - 是否必填：否 - 按演练对状态过滤，取值：CREATING（演练中）、NORMAL（演练成功）、FAILED（演练失败）。取值非法将报错。</li><li>copy-pair-id - Array of String - 是否必填：否 - 按演练对所属复制对ID过滤，取值格式为 copypair-xxxxxxxx，格式非法将报错。</li><li>drill-group-id - Array of String - 是否必填：否 - 按演练组ID过滤，取值格式为 dg-xxxxxxxx，格式非法将报错。</li><li>protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按源端资源ID过滤，取值形态由入参 DrillPairType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。</li><li>target-resource-id - Array of String - 是否必填：否 - 按演练产生的资源ID过滤，取值形态同 source-resource-id。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为当前配置支持的地域ID，取值非法将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序。枚举值：ASC / DESC。
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段。枚举值：CREATE_TIME / END_TIME。
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeDrillPairsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询演练对的类型。枚举值：DISK / INSTANCE / CFS。
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 要查询演练对ID列表。
	DrillPairIds []*string `json:"DrillPairIds,omitnil,omitempty" name:"DrillPairIds"`

	// <p>过滤条件。</p><ul><li>drill-pair-id - Array of String - 是否必填：否 - 按演练对ID过滤，取值格式为 drillpair-xxxxxxxx，格式非法将报错。</li><li>drill-pair-name - Array of String - 是否必填：否 - 按演练对名称过滤，模糊匹配，多个取值之间为“或”关系。</li><li>drill-pair-state - Array of String - 是否必填：否 - 按演练对状态过滤，取值：CREATING（演练中）、NORMAL（演练成功）、FAILED（演练失败）。取值非法将报错。</li><li>copy-pair-id - Array of String - 是否必填：否 - 按演练对所属复制对ID过滤，取值格式为 copypair-xxxxxxxx，格式非法将报错。</li><li>drill-group-id - Array of String - 是否必填：否 - 按演练组ID过滤，取值格式为 dg-xxxxxxxx，格式非法将报错。</li><li>protect-group-id - Array of String - 是否必填：否 - 按容灾保护组ID过滤，取值格式为 pg-xxxxxxxx，格式非法将报错。</li><li>disaster-recovery-site-pair-id - Array of String - 是否必填：否 - 按容灾站点对ID过滤，取值格式为 sitepair-xxxxxxxx，格式非法将报错。</li><li>source-resource-id - Array of String - 是否必填：否 - 按源端资源ID过滤，取值形态由入参 DrillPairType 决定：DISK 为云硬盘ID、CFS 为文件系统ID、INSTANCE 为实例ID。</li><li>target-resource-id - Array of String - 是否必填：否 - 按演练产生的资源ID过滤，取值形态同 source-resource-id。</li><li>disaster-recovery-type - Array of String - 是否必填：否 - 按容灾类型过滤，取值：CROSS_ZONE（跨可用区容灾）、CROSS_REGION（跨地域容灾）、CROSS_CLOUD（跨云容灾）。取值非法将报错。</li><li>source-zone - Array of String - 是否必填：否 - 按源端可用区过滤，取值为当前地域的可用区ID（如 ap-guangzhou-1），取值非法将报错。</li><li>target-zone - Array of String - 是否必填：否 - 按目标端可用区过滤，取值为可用区ID；因可能为其他地域的可用区，不做取值校验。</li><li>target-region - Array of String - 是否必填：否 - 按目标端地域过滤，取值为当前配置支持的地域ID，取值非法将报错。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序。枚举值：ASC / DESC。
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段。枚举值：CREATE_TIME / END_TIME。
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeDrillPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDrillPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillPairType")
	delete(f, "DrillPairIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDrillPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDrillPairsResponseParams struct {
	// 有效的容灾演练对数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 容灾演练对列表。
	DrillPairSet []*DrillPair `json:"DrillPairSet,omitnil,omitempty" name:"DrillPairSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDrillPairsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDrillPairsResponseParams `json:"Response"`
}

func (r *DescribeDrillPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDrillPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupObjectsRequestParams struct {
	// <p>备份实例ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>浏览路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认50，最大1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>name： 文件名称</li></ul><p>默认值：name</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>asc： 升序排序</li><li>desc： 降序排序</li></ul><p>默认值：asc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>返回模式</p><p>枚举值：</p><ul><li>all： 返回目录和文件</li><li>dir： 仅返回目录</li><li>file： 仅返回文件（含符号连接）</li></ul>
	ObjectType *string `json:"ObjectType,omitnil,omitempty" name:"ObjectType"`
}

type DescribeFileBackupObjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份实例ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>浏览路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认50，最大1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>name： 文件名称</li></ul><p>默认值：name</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>asc： 升序排序</li><li>desc： 降序排序</li></ul><p>默认值：asc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>返回模式</p><p>枚举值：</p><ul><li>all： 返回目录和文件</li><li>dir： 仅返回目录</li><li>file： 仅返回文件（含符号连接）</li></ul>
	ObjectType *string `json:"ObjectType,omitnil,omitempty" name:"ObjectType"`
}

func (r *DescribeFileBackupObjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupObjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupId")
	delete(f, "Path")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "ObjectType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupObjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupObjectsResponseParams struct {
	// <p>当前路径下包含的目录信息</p>
	DirList []*FileInfo `json:"DirList,omitnil,omitempty" name:"DirList"`

	// <p>当前路径下包含的文件信息</p>
	FileList []*FileInfo `json:"FileList,omitnil,omitempty" name:"FileList"`

	// <p>当前路径下包含的目录及文件总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupObjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupObjectsResponseParams `json:"Response"`
}

func (r *DescribeFileBackupObjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupObjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupPlansRequestParams struct {
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。支持: instance-id, plan-id, plan-name, status, auto-backup-policy-id</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM 文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type DescribeFileBackupPlansRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。支持: instance-id, plan-id, plan-name, status, auto-backup-policy-id</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM 文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *DescribeFileBackupPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "Filters")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupPlansResponseParams struct {
	// <p>符合条件的计划总数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>符合条件的计划详情</p>
	PlanSet []*PlanInfo `json:"PlanSet,omitnil,omitempty" name:"PlanSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupPlansResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupPlansResponseParams `json:"Response"`
}

func (r *DescribeFileBackupPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupSourcesDeniedActionsRequestParams struct {
	// <p>数据源ID</p>
	BackupSourceIds []*string `json:"BackupSourceIds,omitnil,omitempty" name:"BackupSourceIds"`
}

type DescribeFileBackupSourcesDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>数据源ID</p>
	BackupSourceIds []*string `json:"BackupSourceIds,omitnil,omitempty" name:"BackupSourceIds"`
}

func (r *DescribeFileBackupSourcesDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupSourcesDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupSourceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupSourcesDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupSourcesDeniedActionsResponseParams struct {
	// <p>数据源操作掩码</p>
	BackupSourceDeniedActionSet []*BackupSourceDeniedAction `json:"BackupSourceDeniedActionSet,omitnil,omitempty" name:"BackupSourceDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupSourcesDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupSourcesDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeFileBackupSourcesDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupSourcesDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupSourcesRequestParams struct {
	// <p>过滤条件容器。支持 Name：backup-source-id（bs-xxx 视图ID 单查详情模式，非 bs- 前缀 PARAM_ERROR，凭证字段一律为空）/ cloud-resource-id（腾讯云资源 ID 精确过滤，如cfs-xxx，命中注册行 cloudResourceId 列）/ resource-type（CFS_AGENT / LOCAL_CVM_AGENT / LOCAL_CFS_AGENT / LOCAL_COS_AGENT，非法值 PARAM_ERROR）/backup-type（备份类型大类综合过滤，CVM/CFS/COS，映 resource-type 组合：CFS→CFS_AGENT+LOCAL_CFS_AGENT与 resource-type 同传取交集，非法值 PARAM_ERROR）/backup-source-name（资源名称模糊匹配，与出 BackupSourceName 对齐；多关键词 OR，每个关键词 LIK 模糊匹配）；非法 Name 一律 PARAM_ERROR。</p><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeFileBackupSourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件容器。支持 Name：backup-source-id（bs-xxx 视图ID 单查详情模式，非 bs- 前缀 PARAM_ERROR，凭证字段一律为空）/ cloud-resource-id（腾讯云资源 ID 精确过滤，如cfs-xxx，命中注册行 cloudResourceId 列）/ resource-type（CFS_AGENT / LOCAL_CVM_AGENT / LOCAL_CFS_AGENT / LOCAL_COS_AGENT，非法值 PARAM_ERROR）/backup-type（备份类型大类综合过滤，CVM/CFS/COS，映 resource-type 组合：CFS→CFS_AGENT+LOCAL_CFS_AGENT与 resource-type 同传取交集，非法值 PARAM_ERROR）/backup-source-name（资源名称模糊匹配，与出 BackupSourceName 对齐；多关键词 OR，每个关键词 LIK 模糊匹配）；非法 Name 一律 PARAM_ERROR。</p><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeFileBackupSourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupSourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupSourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupSourcesResponseParams struct {
	// <p>符合条件的总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>数据源详情</p>
	BackupSourceSet []*FileBackupSource `json:"BackupSourceSet,omitnil,omitempty" name:"BackupSourceSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupSourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupSourcesResponseParams `json:"Response"`
}

func (r *DescribeFileBackupSourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupSourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupsDeniedActionsRequestParams struct {
	// 要查询的文件备份ID列表
	BackupIds []*string `json:"BackupIds,omitnil,omitempty" name:"BackupIds"`
}

type DescribeFileBackupsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的文件备份ID列表
	BackupIds []*string `json:"BackupIds,omitnil,omitempty" name:"BackupIds"`
}

func (r *DescribeFileBackupsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupsDeniedActionsResponseParams struct {
	// 备份的操作掩码。
	BackupDeniedActionSet []*BackupDeniedAction `json:"BackupDeniedActionSet,omitnil,omitempty" name:"BackupDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeFileBackupsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupsRequestParams struct {
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CreatedTime： 创建时间</li><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序排序</li><li>ASC： 升序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。</p><ul><li>backup-id - Array of String - 是否必填：否 - 按备份点ID过滤。</li><li>plan-id - Array of String - 是否必填：否 - 按备份计划ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按备份点所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按备份点创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的备份点；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的备份点均会命中。多个取值之间为“或”关系。</li><li>resource-id - Array of String - 是否必填：否 - 按备份点所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按备份点创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的备份点；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的备份点均会命中。多个取值之间为“或”关系。</li><li>status - Array of String - 是否必填：否 - 按备份点状态过滤，支持状态码或状态名（不区分大小写），取值：0 或 NORMAL/SUCCESS（备份完成）、1 或 CREATING/RUNNING（备份中）、2 或 PARTIAL_SUCCESS（部分成功）、3 或 RESTORING（恢复中）、92 或 CANCELED/CANCELLED（已取消）、98 或 CREATE_FAILED/FAILED（创建失败）、101 或 TORECYCLE（待回收）。</li><li>backup-type - Array of String - 是否必填：否 - 按备份类型过滤，取值：full（全量备份）、inc（增量备份）。</li><li>resource-type - Array of String - 是否必填：否 - 按资源类型过滤，取值：CVM_AGENT（CVM 文件备份）、CFS_AGENT（文件系统备份）、COS_AGENT（COS 备份）。</li><li>backup-storage-id - Array of String - 是否必填：否 - 按备份库ID过滤。</li><li>auto-backup-policy-id - Array of String - 是否必填：否 - 按创建备份点的定期备份策略ID过滤。</li><li>product-type - Array of String - 是否必填：否 - 按产品存储类型过滤，取值：SD、HP、TB、TP、THP（文件系统存储类型），CVM_AGENT、COS_AGENT（非文件系统资源）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type DescribeFileBackupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p><p>取值范围：[1, 100]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CreatedTime： 创建时间</li><li>CREATE_TIME： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序排序</li><li>ASC： 升序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。</p><ul><li>backup-id - Array of String - 是否必填：否 - 按备份点ID过滤。</li><li>plan-id - Array of String - 是否必填：否 - 按备份计划ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按备份点所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按备份点创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的备份点；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的备份点均会命中。多个取值之间为“或”关系。</li><li>resource-id - Array of String - 是否必填：否 - 按备份点所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按备份点创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的备份点；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的备份点均会命中。多个取值之间为“或”关系。</li><li>status - Array of String - 是否必填：否 - 按备份点状态过滤，支持状态码或状态名（不区分大小写），取值：0 或 NORMAL/SUCCESS（备份完成）、1 或 CREATING/RUNNING（备份中）、2 或 PARTIAL_SUCCESS（部分成功）、3 或 RESTORING（恢复中）、92 或 CANCELED/CANCELLED（已取消）、98 或 CREATE_FAILED/FAILED（创建失败）、101 或 TORECYCLE（待回收）。</li><li>backup-type - Array of String - 是否必填：否 - 按备份类型过滤，取值：full（全量备份）、inc（增量备份）。</li><li>resource-type - Array of String - 是否必填：否 - 按资源类型过滤，取值：CVM_AGENT（CVM 文件备份）、CFS_AGENT（文件系统备份）、COS_AGENT（COS 备份）。</li><li>backup-storage-id - Array of String - 是否必填：否 - 按备份库ID过滤。</li><li>auto-backup-policy-id - Array of String - 是否必填：否 - 按创建备份点的定期备份策略ID过滤。</li><li>product-type - Array of String - 是否必填：否 - 按产品存储类型过滤，取值：SD、HP、TB、TP、THP（文件系统存储类型），CVM_AGENT、COS_AGENT（非文件系统资源）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *DescribeFileBackupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "Filters")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileBackupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileBackupsResponseParams struct {
	// <p>符合条件的备份点总数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>符合条件的备份点详情</p>
	BackupSet []*BackupInfo `json:"BackupSet,omitnil,omitempty" name:"BackupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileBackupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileBackupsResponseParams `json:"Response"`
}

func (r *DescribeFileBackupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileBackupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileRestoreTasksRequestParams struct {
	// <p>过滤条件。</p><ul><li>task-id - Array of String - 是否必填：否 - 按恢复任务ID过滤。</li><li>backup-id - Array of String - 是否必填：否 - 按恢复所用的备份点ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按恢复任务的备份源所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按恢复任务创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的恢复任务；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的恢复任务均会命中。多个取值之间为“或”关系。未直接记录来源的存量恢复任务，通过其所使用的备份点反查命中。</li><li>target-instance-id - Array of String - 是否必填：否 - 按恢复目标所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按恢复任务创建时记录的目标数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的恢复任务；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次作为恢复目标所产生的恢复任务均会命中。多个取值之间为“或”关系。</li><li>status - Array of String - 是否必填：否 - 按恢复任务状态过滤，取值：creating（创建中）、running（恢复中）、success（成功）、failed（失败）、cancelled（已取消）、create_failed（创建失败）。</li><li>resource-type - Array of String - 是否必填：否 - 按资源类型过滤，取值：CVM_AGENT（CVM 文件备份）、CFS_AGENT（文件系统备份）、COS_AGENT（COS 备份）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type DescribeFileRestoreTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤条件。</p><ul><li>task-id - Array of String - 是否必填：否 - 按恢复任务ID过滤。</li><li>backup-id - Array of String - 是否必填：否 - 按恢复所用的备份点ID过滤。</li><li>instance-id - Array of String - 是否必填：否 - 按恢复任务的备份源所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按恢复任务创建时记录的数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的恢复任务；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次添加为数据源所产生的恢复任务均会命中。多个取值之间为“或”关系。未直接记录来源的存量恢复任务，通过其所使用的备份点反查命中。</li><li>target-instance-id - Array of String - 是否必填：否 - 按恢复目标所属数据源过滤。支持两类取值：① 数据源ID（如 bs-xxx），按恢复任务创建时记录的目标数据源快照精确匹配，数据源移除后重新添加会生成新的数据源ID，新ID不会匹配到此前已创建的恢复任务；② 云资源ID，支持 CVM 实例ID（如 ins-xxx）、CFS 文件系统ID（如 cfs-xxx）、COS 存储桶名称，按资源匹配，同一资源多次作为恢复目标所产生的恢复任务均会命中。多个取值之间为“或”关系。</li><li>status - Array of String - 是否必填：否 - 按恢复任务状态过滤，取值：creating（创建中）、running（恢复中）、success（成功）、failed（失败）、cancelled（已取消）、create_failed（创建失败）。</li><li>resource-type - Array of String - 是否必填：否 - 按资源类型过滤，取值：CVM_AGENT（CVM 文件备份）、CFS_AGENT（文件系统备份）、COS_AGENT（COS 备份）。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>CVM_AGENT： CVM文件备份</li><li>CFS_AGENT： 文件系统备份</li><li>COS_AGENT： COS备份</li><li>LOCAL_CVM_AGENT： 云下本地虚拟机/物理机备份</li><li>LOCAL_CFS_AGENT： 云下本地NAS备份</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储备份</li></ul><p>默认值：CVM_AGENT</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *DescribeFileRestoreTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileRestoreTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeFileRestoreTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeFileRestoreTasksResponseParams struct {
	// <p>符合条件的总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>恢复任务列表详情。</p>
	RestoreTaskSet []*RestoreTask `json:"RestoreTaskSet,omitnil,omitempty" name:"RestoreTaskSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeFileRestoreTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeFileRestoreTasksResponseParams `json:"Response"`
}

func (r *DescribeFileRestoreTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeFileRestoreTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJobsRequestParams struct {

}

type DescribeJobsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeJobsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJobsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeJobsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeJobsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeJobsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeJobsResponseParams `json:"Response"`
}

func (r *DescribeJobsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeJobsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePriceCreateCopyPairsRequestParams struct {
	// 每个复制对的容量列表，长度 1~10。数组长度即为询价的复制对个数，每个元素对应一个复制对的容量
	DataCapacities []*int64 `json:"DataCapacities,omitnil,omitempty" name:"DataCapacities"`
}

type DescribePriceCreateCopyPairsRequest struct {
	*tchttp.BaseRequest
	
	// 每个复制对的容量列表，长度 1~10。数组长度即为询价的复制对个数，每个元素对应一个复制对的容量
	DataCapacities []*int64 `json:"DataCapacities,omitnil,omitempty" name:"DataCapacities"`
}

func (r *DescribePriceCreateCopyPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePriceCreateCopyPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataCapacities")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePriceCreateCopyPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePriceCreateCopyPairsResponseParams struct {
	// 复制对价格列表，与入参一一对应
	CopyPairPrices []*CopyPairPrice `json:"CopyPairPrices,omitnil,omitempty" name:"CopyPairPrices"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePriceCreateCopyPairsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePriceCreateCopyPairsResponseParams `json:"Response"`
}

func (r *DescribePriceCreateCopyPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePriceCreateCopyPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectGroupsDeniedActionsRequestParams struct {
	// 保护组ID列表
	ProtectGroupIds []*string `json:"ProtectGroupIds,omitnil,omitempty" name:"ProtectGroupIds"`
}

type DescribeProtectGroupsDeniedActionsRequest struct {
	*tchttp.BaseRequest
	
	// 保护组ID列表
	ProtectGroupIds []*string `json:"ProtectGroupIds,omitnil,omitempty" name:"ProtectGroupIds"`
}

func (r *DescribeProtectGroupsDeniedActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectGroupsDeniedActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectGroupsDeniedActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectGroupsDeniedActionsResponseParams struct {
	// 保护组操作掩码列表，返回每个保护组被禁止执行的操作
	ProtectGroupDeniedActionSet []*ProtectGroupDeniedAction `json:"ProtectGroupDeniedActionSet,omitnil,omitempty" name:"ProtectGroupDeniedActionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectGroupsDeniedActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectGroupsDeniedActionsResponseParams `json:"Response"`
}

func (r *DescribeProtectGroupsDeniedActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectGroupsDeniedActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectedInstancesRequestParams struct {
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。支持: instance-id, agent-status</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeProtectedInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>排序字段</p><p>枚举值：</p><ul><li>CREATE_TIME： 创建时间</li><li>CreatedTime： 创建时间</li></ul><p>默认值：CREATE_TIME</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>ASC： 升序排序</li><li>DESC： 降序排序</li></ul><p>默认值：DESC</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>过滤条件。支持: instance-id, agent-status</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeProtectedInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectedInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderField")
	delete(f, "Order")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectedInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectedInstancesResponseParams struct {
	// <p>符合条件的受保护实例总数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>符合条件的受保护实例详情</p>
	InstanceSet []*ProtectInstance `json:"InstanceSet,omitnil,omitempty" name:"InstanceSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectedInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectedInstancesResponseParams `json:"Response"`
}

func (r *DescribeProtectedInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectedInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityGroupMappingsRequestParams struct {
	// 安全组映射所属的站点对ID。
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// <p>过滤条件。</p><ul><li>src-security-group-id - Array of String - 是否必填：否 - 按源端安全组ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-security-group-id - Array of String - 是否必填：否 - 按目标端安全组ID过滤，精确匹配，多个取值之间为“或”关系。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为500。关于Limit的更进一步介绍请参考 API 简介中的相关小节
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序，可选值：ASC、DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段，可选值：CREATE_TIME
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

type DescribeSecurityGroupMappingsRequest struct {
	*tchttp.BaseRequest
	
	// 安全组映射所属的站点对ID。
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// <p>过滤条件。</p><ul><li>src-security-group-id - Array of String - 是否必填：否 - 按源端安全组ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-security-group-id - Array of String - 是否必填：否 - 按目标端安全组ID过滤，精确匹配，多个取值之间为“或”关系。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为500。关于Limit的更进一步介绍请参考 API 简介中的相关小节
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 输出结果按升序还是降序，可选值：ASC、DESC
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// 输出结果的排序字段，可选值：CREATE_TIME
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`
}

func (r *DescribeSecurityGroupMappingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityGroupMappingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Order")
	delete(f, "OrderField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSecurityGroupMappingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityGroupMappingsResponseParams struct {
	// 符合条件的记录总数。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 安全组映射详情。
	SecurityGroupMappingSet []*SecurityGroupMapping `json:"SecurityGroupMappingSet,omitnil,omitempty" name:"SecurityGroupMappingSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSecurityGroupMappingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSecurityGroupMappingsResponseParams `json:"Response"`
}

func (r *DescribeSecurityGroupMappingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityGroupMappingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVpcMappingsRequestParams struct {
	// 要查询的站点对id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// <p>过滤条件。</p><ul><li>source-vpc-id - Array of String - 是否必填：否 - 按源端私有网络ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-vpc-id - Array of String - 是否必填：否 - 按目标端私有网络ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>source-subnet-id - Array of String - 是否必填：否 - 按源端子网ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-subnet-id - Array of String - 是否必填：否 - 按目标端子网ID过滤，精确匹配，多个取值之间为“或”关系。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeVpcMappingsRequest struct {
	*tchttp.BaseRequest
	
	// 要查询的站点对id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// <p>过滤条件。</p><ul><li>source-vpc-id - Array of String - 是否必填：否 - 按源端私有网络ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-vpc-id - Array of String - 是否必填：否 - 按目标端私有网络ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>source-subnet-id - Array of String - 是否必填：否 - 按源端子网ID过滤，精确匹配，多个取值之间为“或”关系。</li><li>target-subnet-id - Array of String - 是否必填：否 - 按目标端子网ID过滤，精确匹配，多个取值之间为“或”关系。</li></ul><p>说明：单个过滤条件的 Values 数量上限为 100，超出将返回 InvalidParameterValue.LimitExceeded。</p>
	Filters []*FilterModel `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 偏移量，默认为0。关于Offset的更进一步介绍请参考 API 简介中的相关小节。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。关于Limit的更进一步介绍请参考 API 简介中的相关小节。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeVpcMappingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVpcMappingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVpcMappingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVpcMappingsResponseParams struct {
	// 符合条件的VPC映射规则总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// VPC映射规则列表
	VpcMappingSet []*VpcMapping `json:"VpcMappingSet,omitnil,omitempty" name:"VpcMappingSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVpcMappingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVpcMappingsResponseParams `json:"Response"`
}

func (r *DescribeVpcMappingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVpcMappingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisasterRecoveryDrillGroup struct {
	// 资源ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 账户uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// 子账户uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 容灾站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 演练组ID
	DrillGroupId *string `json:"DrillGroupId,omitnil,omitempty" name:"DrillGroupId"`

	// 演练组名称
	DrillGroupName *string `json:"DrillGroupName,omitnil,omitempty" name:"DrillGroupName"`

	// 演练组类型。枚举值：DISK / INSTANCE / CFS。
	DrillGroupType *string `json:"DrillGroupType,omitnil,omitempty" name:"DrillGroupType"`

	// 恢复时间点
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecoveryTime *string `json:"RecoveryTime,omitnil,omitempty" name:"RecoveryTime"`

	// 演练VPC
	DrillVpc *string `json:"DrillVpc,omitnil,omitempty" name:"DrillVpc"`

	// 演练安全组
	// 注意：此字段可能返回 null，表示取不到有效值。
	DrillSecurityGroup *string `json:"DrillSecurityGroup,omitnil,omitempty" name:"DrillSecurityGroup"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 生命周期状态。枚举值：NORMAL / DELETED。
	LifeState *string `json:"LifeState,omitnil,omitempty" name:"LifeState"`

	// 容灾类型。枚举值：CROSS_ZONE / CROSS_REGION 等。
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 复制技术。枚举值：SYN（同步）/ ASYN（异步）。
	CopyType *string `json:"CopyType,omitnil,omitempty" name:"CopyType"`

	// 对端云名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerCloudName *string `json:"PeerCloudName,omitnil,omitempty" name:"PeerCloudName"`

	// 本地云名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalCloudName *string `json:"LocalCloudName,omitnil,omitempty" name:"LocalCloudName"`

	// 生产地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 生产可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 生产端VPC
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 演练地域
	DrillRegion *string `json:"DrillRegion,omitnil,omitempty" name:"DrillRegion"`

	// 演练可用区
	DrillZone *string `json:"DrillZone,omitnil,omitempty" name:"DrillZone"`

	// 数据方向。枚举值：POSITIVE（正向）/ REVERSE（反向）。
	DataDirection *string `json:"DataDirection,omitnil,omitempty" name:"DataDirection"`

	// 绑定的演练资源数量。
	BindDrilledResourceCount *int64 `json:"BindDrilledResourceCount,omitnil,omitempty" name:"BindDrilledResourceCount"`

	// 演练资源状态分布（key 为状态名如 FAILED / SUCCESS，value 为该状态数量）。
	DrilledResourceStatusSet []*DrilledResourceStatus `json:"DrilledResourceStatusSet,omitnil,omitempty" name:"DrilledResourceStatusSet"`
}

type DisasterRecoveryOverview struct {
	// 地域 ID
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 站点对总数
	SitePairCount *int64 `json:"SitePairCount,omitnil,omitempty" name:"SitePairCount"`

	// 跨地域站点对数
	SitePairCrossRegionCount *int64 `json:"SitePairCrossRegionCount,omitnil,omitempty" name:"SitePairCrossRegionCount"`

	// 跨可用区站点对数
	SitePairCrossZoneCount *int64 `json:"SitePairCrossZoneCount,omitnil,omitempty" name:"SitePairCrossZoneCount"`

	// 跨云站点对数
	SitePairCrossCloudCount *int64 `json:"SitePairCrossCloudCount,omitnil,omitempty" name:"SitePairCrossCloudCount"`

	// 保护组总数
	ProtectGroupCount *int64 `json:"ProtectGroupCount,omitnil,omitempty" name:"ProtectGroupCount"`

	// 跨地域保护组数
	ProtectGroupCrossRegionCount *int64 `json:"ProtectGroupCrossRegionCount,omitnil,omitempty" name:"ProtectGroupCrossRegionCount"`

	// 跨可用区保护组数
	ProtectGroupCrossZoneCount *int64 `json:"ProtectGroupCrossZoneCount,omitnil,omitempty" name:"ProtectGroupCrossZoneCount"`

	// 跨云保护组数
	ProtectGroupCrossCloudCount *int64 `json:"ProtectGroupCrossCloudCount,omitnil,omitempty" name:"ProtectGroupCrossCloudCount"`

	// 复制对总数
	CopyPairCount *int64 `json:"CopyPairCount,omitnil,omitempty" name:"CopyPairCount"`

	// RPO 正常的复制对数
	CopyPairSuccessRPOCount *int64 `json:"CopyPairSuccessRPOCount,omitnil,omitempty" name:"CopyPairSuccessRPOCount"`

	// RPO 异常的复制对数
	CopyPairErrorRPOCount *int64 `json:"CopyPairErrorRPOCount,omitnil,omitempty" name:"CopyPairErrorRPOCount"`

	// 演练对总数
	DrillPairCount *int64 `json:"DrillPairCount,omitnil,omitempty" name:"DrillPairCount"`

	// 演练中
	DrillPairDrillingCount *int64 `json:"DrillPairDrillingCount,omitnil,omitempty" name:"DrillPairDrillingCount"`

	// 演练失败
	DrillPairFailedCount *int64 `json:"DrillPairFailedCount,omitnil,omitempty" name:"DrillPairFailedCount"`

	// 演练成功
	DrillPairSuccessCount *int64 `json:"DrillPairSuccessCount,omitnil,omitempty" name:"DrillPairSuccessCount"`

	// 受保护资源总数
	ProtectedResourceCount *int64 `json:"ProtectedResourceCount,omitnil,omitempty" name:"ProtectedResourceCount"`

	// 受保护资源-复制中
	ProtectedResourceCopyingCount *int64 `json:"ProtectedResourceCopyingCount,omitnil,omitempty" name:"ProtectedResourceCopyingCount"`

	// 受保护资源-已停止/初始化
	ProtectedResourceStoppedCount *int64 `json:"ProtectedResourceStoppedCount,omitnil,omitempty" name:"ProtectedResourceStoppedCount"`

	// 切换失败
	FailoverFailedCount *int64 `json:"FailoverFailedCount,omitnil,omitempty" name:"FailoverFailedCount"`
}

type DiskCopyPairForCvm struct {
	// 云硬盘复制对ID
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// 云硬盘复制对名称
	CopyPairName *string `json:"CopyPairName,omitnil,omitempty" name:"CopyPairName"`

	// 生产端云硬盘ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceResourceId *string `json:"SourceResourceId,omitnil,omitempty" name:"SourceResourceId"`

	// 容灾端云硬盘ID（延迟创建模式且 CVM 未真实创建时被脱敏为空字符串）
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type DiskInfo struct {
	// 云硬盘ID
	DiskId *string `json:"DiskId,omitnil,omitempty" name:"DiskId"`

	// 云盘的镜像格式。QCOW2:  qcow2格式，这种格式的云盘不能用于容灾；RAW：raw格式，可以用于容灾。
	ImageFormat *string `json:"ImageFormat,omitnil,omitempty" name:"ImageFormat"`
}

type DiskKmsInfo struct {
	// <p>生产端云盘ID</p>
	SourceDiskId *string `json:"SourceDiskId,omitnil,omitempty" name:"SourceDiskId"`

	// <p>目标端云盘使用的 KMS ID，只有生产端为加密盘时需要传，不传使用默认 KMS。</p>
	TargetKmsKeyId *string `json:"TargetKmsKeyId,omitnil,omitempty" name:"TargetKmsKeyId"`
}

type DiskModel struct {
	// <p>云盘类型</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>云盘大小（单位GB，范围 (0, 32000]）</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>是否随实例删除（仅 DataDisks 元素能传）</p>
	DeleteWithInstance *bool `json:"DeleteWithInstance,omitnil,omitempty" name:"DeleteWithInstance"`
}

type DrillPair struct {
	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 演练对ID
	DrillPairId *string `json:"DrillPairId,omitnil,omitempty" name:"DrillPairId"`

	// 演练对名称
	DrillPairName *string `json:"DrillPairName,omitnil,omitempty" name:"DrillPairName"`

	// 演练对状态。枚举值：RUNNING / SUCCESS / FAILED 等。
	DrillPairState *string `json:"DrillPairState,omitnil,omitempty" name:"DrillPairState"`

	// 容灾站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 云硬盘复制对ID
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// 生产地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 生产可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 容灾地域
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 生产站点盘ID
	SourceResourceId *string `json:"SourceResourceId,omitnil,omitempty" name:"SourceResourceId"`

	// 演练资源ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// 演练对的类型。枚举值：DISK / INSTANCE / CFS。
	DrillPairType *string `json:"DrillPairType,omitnil,omitempty" name:"DrillPairType"`

	// 演练资源容量（GB）。
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 演练的容灾点
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecoveryTime *string `json:"RecoveryTime,omitnil,omitempty" name:"RecoveryTime"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 演练结束时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否正在回滚。0 - 未回滚，1 - 回滚中。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rollbacking *int64 `json:"Rollbacking,omitnil,omitempty" name:"Rollbacking"`

	// 回滚进度百分比（0-100）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	RollbackPercent *int64 `json:"RollbackPercent,omitnil,omitempty" name:"RollbackPercent"`

	// 创建定期备份策略的账户uin ID信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// 创建定期备份策略的子账户uin ID信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 演练组ID
	DrillGroupId *string `json:"DrillGroupId,omitnil,omitempty" name:"DrillGroupId"`

	// 复制对名称。
	CopyPairName *string `json:"CopyPairName,omitnil,omitempty" name:"CopyPairName"`

	// 演练组名称。
	DrillGroupName *string `json:"DrillGroupName,omitnil,omitempty" name:"DrillGroupName"`
}

type DrillPairDeniedAction struct {
	// 演练对ID
	DrillPairId *string `json:"DrillPairId,omitnil,omitempty" name:"DrillPairId"`

	// 被禁止的操作列表（Action名称数组）
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type DrilledResourceStatus struct {
	// 演练组关联的演练资源的状态
	ResourceStatus *string `json:"ResourceStatus,omitnil,omitempty" name:"ResourceStatus"`

	// 演练组关联演练资源处于某个状态的数量
	ResourceCount *uint64 `json:"ResourceCount,omitnil,omitempty" name:"ResourceCount"`
}

type EnhancedService struct {
	// 开启云安全服务。若不指定该参数，则默认开启云安全服务。
	SecurityService *RunSecurityServiceEnabled `json:"SecurityService,omitnil,omitempty" name:"SecurityService"`

	// 开启云监控服务。若不指定该参数，则默认开启云监控服务。
	MonitorService *RunSecurityServiceEnabled `json:"MonitorService,omitnil,omitempty" name:"MonitorService"`

	// 安装 tat-agent。若不指定该参数，则默认逻辑与 CVM 控制台一致：境外地域不安装、境内非 GPU 机型默认安装、境内 GPU 机型默认不安装。
	AutomationService *AutomationServiceEnabled `json:"AutomationService,omitnil,omitempty" name:"AutomationService"`

	// 开启基础服务。
	BasicService *BasicServicesSettings `json:"BasicService,omitnil,omitempty" name:"BasicService"`
}

type FileBackupOverview struct {
	// <p>备份点总数</p>
	BackupCount *int64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// <p>创建中数量</p>
	CreatingBackupCount *int64 `json:"CreatingBackupCount,omitnil,omitempty" name:"CreatingBackupCount"`

	// <p>失败数量</p>
	FailedBackupCount *int64 `json:"FailedBackupCount,omitnil,omitempty" name:"FailedBackupCount"`

	// <p>已完成数量</p>
	SuccessBackupCount *int64 `json:"SuccessBackupCount,omitnil,omitempty" name:"SuccessBackupCount"`

	// <p>恢复中的总数量</p>
	RestoringBackupCount *int64 `json:"RestoringBackupCount,omitnil,omitempty" name:"RestoringBackupCount"`

	// <p>备份总容量</p>
	BackupSizeMb *int64 `json:"BackupSizeMb,omitnil,omitempty" name:"BackupSizeMb"`

	// <p>受保护资源数</p>
	BackupResourceCount *int64 `json:"BackupResourceCount,omitnil,omitempty" name:"BackupResourceCount"`
}

type FileBackupSource struct {
	// <p>数据源ID</p>
	BackupSourceId *string `json:"BackupSourceId,omitnil,omitempty" name:"BackupSourceId"`

	// <p>数据源名称</p>
	BackupSourceName *string `json:"BackupSourceName,omitnil,omitempty" name:"BackupSourceName"`

	// <p>数据源类型</p><p>枚举值：</p><ul><li>CFS_AGENT： 腾讯云文件存储</li><li>LOCAL_CVM_AGENT： 本地服务器文件（云下虚拟机/物理机）</li><li>LOCAL_CFS_AGENT： 非腾讯云文件存储（云下本地 NAS）</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>备份客户端状态。仅本地服务器文件（LOCAL_CVM_AGENT）场景有值，其余资源类型为空串。</p><p>枚举值：</p><ul><li>online： 已安装在线</li><li>offline： 已安装离线</li><li>uninstalled： 未安装</li><li>installing： 安装中</li><li>unknown： 未知（agent_status 缺失时兜底）</li></ul>
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// <p>备份点数量</p>
	BackupCount *int64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// <p>最近备份时间</p>
	LatestBackupTime *string `json:"LatestBackupTime,omitnil,omitempty" name:"LatestBackupTime"`

	// <p>数据源注册信息</p>
	MediaConfig *MediaConfig `json:"MediaConfig,omitnil,omitempty" name:"MediaConfig"`

	// <p>数据源对应的腾讯云资源ID</p>
	CloudResourceId *string `json:"CloudResourceId,omitnil,omitempty" name:"CloudResourceId"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>数据源对应的产品类型。CFS 资源返回文件系统存储类型；非 CFS 资源无存储类型，返回资源类型标识（resourceType）。</p><p>枚举值：</p><ul><li>SD： CFS标准型</li><li>HP： CFS性能型</li><li>TB： CFS Turbo标准型</li><li>TP： CFS Turbo性能型</li><li>THP： CFS Turbo吞吐型</li><li>CFS_AGENT： 腾讯云文件存储（非 CFS 存储类型时返回）</li><li>LOCAL_CVM_AGENT： 本地服务器（非 CFS 时返回）</li><li>LOCAL_CFS_AGENT： 非腾讯云文件存储（非 CFS 时返回）</li><li>LOCAL_COS_AGENT： 云下/第三方对象存储（非 CFS 时返回）</li></ul>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type FileInfo struct {
	// 完整路径：浏览路径 + "/" + 名称（浏览根目录时为 "/名称"）
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 文件大小，单位是Bytes
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 文件mtime
	ModifyTime *int64 `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 文件ctime
	ChangeTime *int64 `json:"ChangeTime,omitnil,omitempty" name:"ChangeTime"`

	// 文件类型。取值包含"dir"、"file"、"symlink"
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type FileStorageConfig struct {
	// <p>挂载云下 NAS 的自定义命令（敏感信息，加密存储；LOCAL_CFS_AGENT 的资源定位键）</p>
	MountCommand *string `json:"MountCommand,omitnil,omitempty" name:"MountCommand"`
}

type FilterModel struct {
	// 过滤器名，此参数必填。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 过滤器值，此参数必填。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type FinishFailoverCopyPairsRequestParams struct {
	// <p>复制对ID列表。长度范围 [1, 50]。当 CopyPairType=INSTANCE 时传 CVM 复制对ID，否则传云盘/CFS 复制对ID。</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>要完成切换的复制对类型。枚举值：DISK / INSTANCE / CFS。</p>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

type FinishFailoverCopyPairsRequest struct {
	*tchttp.BaseRequest
	
	// <p>复制对ID列表。长度范围 [1, 50]。当 CopyPairType=INSTANCE 时传 CVM 复制对ID，否则传云盘/CFS 复制对ID。</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>要完成切换的复制对类型。枚举值：DISK / INSTANCE / CFS。</p>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

func (r *FinishFailoverCopyPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *FinishFailoverCopyPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "FinishFailoverCopyPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type FinishFailoverCopyPairsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type FinishFailoverCopyPairsResponse struct {
	*tchttp.BaseResponse
	Response *FinishFailoverCopyPairsResponseParams `json:"Response"`
}

func (r *FinishFailoverCopyPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *FinishFailoverCopyPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FlowControlRule struct {
	// 流控开始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 流控结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 流控规则最大带宽，单位MB/s
	MaxBandwidthMBps *uint64 `json:"MaxBandwidthMBps,omitnil,omitempty" name:"MaxBandwidthMBps"`
}

type InstanceBackupOverview struct {
	// 整机备份点总数
	BackupCount *int64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// 创建中数量
	CreatingBackupCount *int64 `json:"CreatingBackupCount,omitnil,omitempty" name:"CreatingBackupCount"`

	// 失败数量
	FailedBackupCount *int64 `json:"FailedBackupCount,omitnil,omitempty" name:"FailedBackupCount"`

	// 已完成数量
	SuccessBackupCount *int64 `json:"SuccessBackupCount,omitnil,omitempty" name:"SuccessBackupCount"`

	// 恢复中的总数量
	RestoringBackupCount *int64 `json:"RestoringBackupCount,omitnil,omitempty" name:"RestoringBackupCount"`

	// 整机备份总容量
	BackupSizeMb *int64 `json:"BackupSizeMb,omitnil,omitempty" name:"BackupSizeMb"`

	// 受保护 CVM 资源数
	BackupResourceCount *int64 `json:"BackupResourceCount,omitnil,omitempty" name:"BackupResourceCount"`
}

type InstanceChargePrepaid struct {
	// 购买实例的时长，单位：月。取值范围：1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 自动续费标识。取值范围：NOTIFY_AND_AUTO_RENEW（通知过期且自动续费）、NOTIFY_AND_MANUAL_RENEW（通知过期不自动续费）、DISABLE_NOTIFY_AND_MANUAL_RENEW（不通知过期不自动续费）。
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type InternetAccessible struct {
	// <p>网络计费类型。取值范围：BANDWIDTH_PREPAID（预付费按带宽结算）、TRAFFIC_POSTPAID_BY_HOUR（流量按小时后付费）、BANDWIDTH_POSTPAID_BY_HOUR（带宽按小时后付费）、BANDWIDTH_PACKAGE（带宽包用户）。默认取值：非带宽包用户默认与子机付费类型保持一致。</p>
	InternetChargeType *string `json:"InternetChargeType,omitnil,omitempty" name:"InternetChargeType"`

	// <p>公网出带宽上限，单位：Mbps。默认值：0Mbps。不同机型带宽上限范围不一致，具体限制详见购买网络带宽。</p>
	InternetMaxBandwidthOut *int64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>是否分配公网IP。取值范围：true（表示分配公网IP）/false（表示不分配公网IP）。当公网带宽大于0Mbps时，可自由选择开通与否，默认开通公网IP；当公网带宽为0，则不允许分配公网IP。该参数仅在 RunInstances 接口中作为入参使用。</p>
	PublicIpAssigned *bool `json:"PublicIpAssigned,omitnil,omitempty" name:"PublicIpAssigned"`

	// <p>网络模式：常规BGP线路：&quot;BGP&quot;、移动:&quot;CMCC&quot;、电信:&quot;CTCC&quot;、联通:&quot;CUCC&quot;。</p><p>枚举值：</p><ul><li>BGP： 常规BGP线路</li><li>CMCC： 移动线路</li><li>CTCC： 电信线路</li><li>CUCC： 联通线路</li></ul>
	InternetServiceProvider *string `json:"InternetServiceProvider,omitnil,omitempty" name:"InternetServiceProvider"`

	// <p>带宽包 ID，计费类型为 BANDWIDTH_PACKAGE 时必传</p>
	BandwidthPackageId *string `json:"BandwidthPackageId,omitnil,omitempty" name:"BandwidthPackageId"`
}

type LoginSettings struct {
	// 实例登录密码。不同操作系统类型密码复杂度限制不一样，具体如下：Linux 实例密码必须 8-30 位，推荐使用 12 位以上密码，不能以"/"开头，至少包含以下字符中的三种不同字符，字符种类：小写字母 a-z、大写字母 A-Z、数字 0-9、特殊字符 ()`~!@#$%^&*-+=_|{}[]:;'<>,.?/。Windows 实例密码必须 12-30 位，不能以"/"开头且不包括用户名，至少包含以下字符中的三种不同字符，字符种类：小写字母 a-z、大写字母 A-Z、数字 0-9、特殊字符 ()`~!@#$%^&*-+=_|{}[]:;' <>,.?/。若不指定该参数，则由系统随机生成密码，并通过站内信方式通知到用户。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 密钥ID列表。关联密钥后，就可以通过对应的私钥来访问实例；KeyId可通过接口 [DescribeKeyPairs](https://cloud.tencent.com/document/api/213/15699) 获取，密钥与密码不能同时指定，同时Windows操作系统不支持指定密钥。当前仅支持购买的时候指定一个密钥。
	KeyIds []*string `json:"KeyIds,omitnil,omitempty" name:"KeyIds"`

	// 保持镜像的原始设置。该参数与 Password 或 KeyIds.N 不能同时指定。只有使用自定义镜像、共享镜像或外部导入镜像创建实例时才能指定该参数为 TRUE。取值范围：TRUE（表示保持镜像的登录设置）/FALSE（表示不保持镜像的登录设置）。默认取值：FALSE。
	KeepImageLogin *string `json:"KeepImageLogin,omitnil,omitempty" name:"KeepImageLogin"`
}

type MediaConfig struct {
	// <p>所属 VPC ID。云上 CFS 介质为注册期解析的挂载点网络归属，云下介质为注册时落库值。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>所属子网 ID。云上 CFS 介质为注册期解析的挂载点网络归属，云下介质为注册时落库值。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>挂载命令。仅云下 NAS（LOCAL_CFS_AGENT）类型回显完整挂载命令，其余类型为空串。</p><p>默认值：&quot;&quot;</p>
	MountCommand *string `json:"MountCommand,omitnil,omitempty" name:"MountCommand"`

	// <p>可用区。</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>该子网已被占用的 IP 列表（由 VpcId、SubnetId 反查得到的跨租户 ENI 占用 IP）。</p>
	OccupiedSubnetIps []*string `json:"OccupiedSubnetIps,omitnil,omitempty" name:"OccupiedSubnetIps"`

	// <p>CFS 文件系统场景；AgentSandbox 标识 AgentCFS，其余值或空串表示普通 TurboFS。</p><p>参数格式：AgentSandbox</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Scenario *string `json:"Scenario,omitnil,omitempty" name:"Scenario"`

	// <p>挂载点网络形态；CCN 标识挂载点位于 CFS 大账号网络，VPC 或空串表示租户网络。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NetworkInterface *string `json:"NetworkInterface,omitnil,omitempty" name:"NetworkInterface"`

	// <p>CCN 挂载点关联的云联网 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CcnId *string `json:"CcnId,omitnil,omitempty" name:"CcnId"`
}

// Predefined struct for user
type ModifyAutoBackupPolicyAttributeRequestParams struct {
	// 备份策略id
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// 定期备份的执行策略。
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 通过该定期备份策略创建的备份是否永久保留。false表示非永久保留，true表示永久保留，默认为false。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// 定期备份策略的名称。
	AutoBackupPolicyName *string `json:"AutoBackupPolicyName,omitnil,omitempty" name:"AutoBackupPolicyName"`

	// 是否激活定期备份策略。
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// 通过定期备份策略创建出的备份保留时间。
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// 该定期备份策略创建的备份可以保留的月数，该参数不可与IsPermanent/RetentionDays参数冲突。
	RetentionMonths *uint64 `json:"RetentionMonths,omitnil,omitempty" name:"RetentionMonths"`

	// 通过该定期备份策略最多保留的备份个数，超过该个数限制后自动删除最先创建的备份，该参数不可与IsPermanent参数冲突。
	RetentionAmount *uint64 `json:"RetentionAmount,omitnil,omitempty" name:"RetentionAmount"`

	// 备份存储类型。SNAPSHOT表示走快照（不需要备份库），VAULT表示走备份库（必须关联一个备份库）。默认为SNAPSHOT
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 备份库ID，创建agent备份策略时必须指定。当StorageType为VAULT时必传。
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 定期备份高级保留策略，该参数不可与IsPermanent参数冲突。
	AdvancedRetentionPolicy *AdvancedRetentionPolicy `json:"AdvancedRetentionPolicy,omitnil,omitempty" name:"AdvancedRetentionPolicy"`
}

type ModifyAutoBackupPolicyAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 备份策略id
	AutoBackupPolicyId *string `json:"AutoBackupPolicyId,omitnil,omitempty" name:"AutoBackupPolicyId"`

	// 定期备份的执行策略。
	Policy []*Policy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 通过该定期备份策略创建的备份是否永久保留。false表示非永久保留，true表示永久保留，默认为false。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// 定期备份策略的名称。
	AutoBackupPolicyName *string `json:"AutoBackupPolicyName,omitnil,omitempty" name:"AutoBackupPolicyName"`

	// 是否激活定期备份策略。
	IsActivated *bool `json:"IsActivated,omitnil,omitempty" name:"IsActivated"`

	// 通过定期备份策略创建出的备份保留时间。
	RetentionDays *uint64 `json:"RetentionDays,omitnil,omitempty" name:"RetentionDays"`

	// 该定期备份策略创建的备份可以保留的月数，该参数不可与IsPermanent/RetentionDays参数冲突。
	RetentionMonths *uint64 `json:"RetentionMonths,omitnil,omitempty" name:"RetentionMonths"`

	// 通过该定期备份策略最多保留的备份个数，超过该个数限制后自动删除最先创建的备份，该参数不可与IsPermanent参数冲突。
	RetentionAmount *uint64 `json:"RetentionAmount,omitnil,omitempty" name:"RetentionAmount"`

	// 备份存储类型。SNAPSHOT表示走快照（不需要备份库），VAULT表示走备份库（必须关联一个备份库）。默认为SNAPSHOT
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// 备份库ID，创建agent备份策略时必须指定。当StorageType为VAULT时必传。
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 定期备份高级保留策略，该参数不可与IsPermanent参数冲突。
	AdvancedRetentionPolicy *AdvancedRetentionPolicy `json:"AdvancedRetentionPolicy,omitnil,omitempty" name:"AdvancedRetentionPolicy"`
}

func (r *ModifyAutoBackupPolicyAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackupPolicyAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AutoBackupPolicyId")
	delete(f, "Policy")
	delete(f, "IsPermanent")
	delete(f, "AutoBackupPolicyName")
	delete(f, "IsActivated")
	delete(f, "RetentionDays")
	delete(f, "RetentionMonths")
	delete(f, "RetentionAmount")
	delete(f, "StorageType")
	delete(f, "VaultId")
	delete(f, "AdvancedRetentionPolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAutoBackupPolicyAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoBackupPolicyAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAutoBackupPolicyAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAutoBackupPolicyAttributeResponseParams `json:"Response"`
}

func (r *ModifyAutoBackupPolicyAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoBackupPolicyAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBackupAttributeRequestParams struct {
	// 备份ID。该字段的取值取决于ResourceType：当ResourceType=CVM（默认）时，需传入备份组ID（BackupGroupId），可通过DescribeBackupGroups（查询备份组列表）查询
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 备份的名称。
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// 是否为永久保留的备份。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>备份到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。</p><p><b>注意</b>：COS / CSP 类型备份不支持修改到期时间——传入该值后不会生效，备份仍按永久保留处理。</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

type ModifyBackupAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 备份ID。该字段的取值取决于ResourceType：当ResourceType=CVM（默认）时，需传入备份组ID（BackupGroupId），可通过DescribeBackupGroups（查询备份组列表）查询
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// 备份的名称。
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// 是否为永久保留的备份。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// <p>备份到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。</p><p><b>注意</b>：COS / CSP 类型备份不支持修改到期时间——传入该值后不会生效，备份仍按永久保留处理。</p>
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

func (r *ModifyBackupAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBackupAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupId")
	delete(f, "BackupName")
	delete(f, "IsPermanent")
	delete(f, "Deadline")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBackupAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBackupAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBackupAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBackupAttributeResponseParams `json:"Response"`
}

func (r *ModifyBackupAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBackupAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBackupVaultAttributeRequestParams struct {
	// 备份库ID
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 备份库名称
	VaultName *string `json:"VaultName,omitnil,omitempty" name:"VaultName"`

	// 备份库描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyBackupVaultAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 备份库ID
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 备份库名称
	VaultName *string `json:"VaultName,omitnil,omitempty" name:"VaultName"`

	// 备份库描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyBackupVaultAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBackupVaultAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VaultId")
	delete(f, "VaultName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBackupVaultAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBackupVaultAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBackupVaultAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBackupVaultAttributeResponseParams `json:"Response"`
}

func (r *ModifyBackupVaultAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBackupVaultAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCopyPairAttributeRequestParams struct {
	// <p>要修改属性的复制对ID</p>
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// <p>要修改的复制对类型，可选值：INSTANCE。</p><p>枚举值：</p><ul><li>INSTANCE： CVM复制对</li></ul>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>修改复制对名称（长度最大支持 64 个字符）</p>
	CopyPairName *string `json:"CopyPairName,omitnil,omitempty" name:"CopyPairName"`

	// <p>容灾端实例类型（仅容灾端CVM未创建时可修改）</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>容灾端实例VPC IP（仅容灾端CVM未创建时可修改）</p>
	PrivateIpAddress *string `json:"PrivateIpAddress,omitnil,omitempty" name:"PrivateIpAddress"`

	// <p>是否使用默认IP，与PrivateIpAddress互斥，不能同时使用（仅容灾端CVM未创建时可修改）</p>
	UseDefaultPrivateIp *bool `json:"UseDefaultPrivateIp,omitnil,omitempty" name:"UseDefaultPrivateIp"`

	// <p>实例登录设置，需要修改的时候才传（仅容灾端CVM未创建时可修改）</p>
	LoginSettings *LoginSettings `json:"LoginSettings,omitnil,omitempty" name:"LoginSettings"`

	// <p>是否自动生成密码，与LoginSettings互斥，不能同时使用（仅容灾端CVM未创建时可修改）</p>
	UseDefaultPassword *bool `json:"UseDefaultPassword,omitnil,omitempty" name:"UseDefaultPassword"`

	// <p>容灾端 CVM Host Name，传空字符串代表改为默认生成（仅容灾端CVM未创建时可修改）</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`
}

type ModifyCopyPairAttributeRequest struct {
	*tchttp.BaseRequest
	
	// <p>要修改属性的复制对ID</p>
	CopyPairId *string `json:"CopyPairId,omitnil,omitempty" name:"CopyPairId"`

	// <p>要修改的复制对类型，可选值：INSTANCE。</p><p>枚举值：</p><ul><li>INSTANCE： CVM复制对</li></ul>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>修改复制对名称（长度最大支持 64 个字符）</p>
	CopyPairName *string `json:"CopyPairName,omitnil,omitempty" name:"CopyPairName"`

	// <p>容灾端实例类型（仅容灾端CVM未创建时可修改）</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>容灾端实例VPC IP（仅容灾端CVM未创建时可修改）</p>
	PrivateIpAddress *string `json:"PrivateIpAddress,omitnil,omitempty" name:"PrivateIpAddress"`

	// <p>是否使用默认IP，与PrivateIpAddress互斥，不能同时使用（仅容灾端CVM未创建时可修改）</p>
	UseDefaultPrivateIp *bool `json:"UseDefaultPrivateIp,omitnil,omitempty" name:"UseDefaultPrivateIp"`

	// <p>实例登录设置，需要修改的时候才传（仅容灾端CVM未创建时可修改）</p>
	LoginSettings *LoginSettings `json:"LoginSettings,omitnil,omitempty" name:"LoginSettings"`

	// <p>是否自动生成密码，与LoginSettings互斥，不能同时使用（仅容灾端CVM未创建时可修改）</p>
	UseDefaultPassword *bool `json:"UseDefaultPassword,omitnil,omitempty" name:"UseDefaultPassword"`

	// <p>容灾端 CVM Host Name，传空字符串代表改为默认生成（仅容灾端CVM未创建时可修改）</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`
}

func (r *ModifyCopyPairAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCopyPairAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairId")
	delete(f, "CopyPairType")
	delete(f, "CopyPairName")
	delete(f, "InstanceType")
	delete(f, "PrivateIpAddress")
	delete(f, "UseDefaultPrivateIp")
	delete(f, "LoginSettings")
	delete(f, "UseDefaultPassword")
	delete(f, "HostName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCopyPairAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCopyPairAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCopyPairAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCopyPairAttributeResponseParams `json:"Response"`
}

func (r *ModifyCopyPairAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCopyPairAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDrillGroupAttributeRequestParams struct {
	// 要修改属性的容灾演练组id。
	DrillGroupId *string `json:"DrillGroupId,omitnil,omitempty" name:"DrillGroupId"`

	// 修改容灾演练组名称（长度最大支持 64 个字符）
	DrillGroupName *string `json:"DrillGroupName,omitnil,omitempty" name:"DrillGroupName"`
}

type ModifyDrillGroupAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 要修改属性的容灾演练组id。
	DrillGroupId *string `json:"DrillGroupId,omitnil,omitempty" name:"DrillGroupId"`

	// 修改容灾演练组名称（长度最大支持 64 个字符）
	DrillGroupName *string `json:"DrillGroupName,omitnil,omitempty" name:"DrillGroupName"`
}

func (r *ModifyDrillGroupAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDrillGroupAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillGroupId")
	delete(f, "DrillGroupName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDrillGroupAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDrillGroupAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDrillGroupAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDrillGroupAttributeResponseParams `json:"Response"`
}

func (r *ModifyDrillGroupAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDrillGroupAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDrillPairAttributeRequestParams struct {
	// 要修改属性的容灾演练对id
	DrillPairId *string `json:"DrillPairId,omitnil,omitempty" name:"DrillPairId"`

	// 修改容灾演练对名称（长度最大支持 64 个字符）
	DrillPairName *string `json:"DrillPairName,omitnil,omitempty" name:"DrillPairName"`
}

type ModifyDrillPairAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 要修改属性的容灾演练对id
	DrillPairId *string `json:"DrillPairId,omitnil,omitempty" name:"DrillPairId"`

	// 修改容灾演练对名称（长度最大支持 64 个字符）
	DrillPairName *string `json:"DrillPairName,omitnil,omitempty" name:"DrillPairName"`
}

func (r *ModifyDrillPairAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDrillPairAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DrillPairId")
	delete(f, "DrillPairName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDrillPairAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDrillPairAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDrillPairAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDrillPairAttributeResponseParams `json:"Response"`
}

func (r *ModifyDrillPairAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDrillPairAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupAttributeRequestParams struct {
	// 备份ID
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>备份的名称，最长128个字符</p>
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// 是否为永久保留的备份。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// 备份到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

type ModifyFileBackupAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 备份ID
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>备份的名称，最长128个字符</p>
	BackupName *string `json:"BackupName,omitnil,omitempty" name:"BackupName"`

	// 是否为永久保留的备份。
	IsPermanent *bool `json:"IsPermanent,omitnil,omitempty" name:"IsPermanent"`

	// 备份到期时间，ISO 8601 格式字符串，如 2026-01-01T00:00:00+08:00。
	Deadline *string `json:"Deadline,omitnil,omitempty" name:"Deadline"`
}

func (r *ModifyFileBackupAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupId")
	delete(f, "BackupName")
	delete(f, "IsPermanent")
	delete(f, "Deadline")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyFileBackupAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyFileBackupAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyFileBackupAttributeResponseParams `json:"Response"`
}

func (r *ModifyFileBackupAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupPlanRequestParams struct {
	// <p>备份计划ID，此参数必填。</p>
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>备份策略ID</p>
	//
	// Deprecated: PolicyId is deprecated.
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>计划名称，最长128个字符</p>
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// <p>备份路径列表，0~20 个。不传表示不修改；传空数组时 CVM/CFS 计划按 ["/"]（根目录）处理，COS 计划按整桶处理；COS 计划最多 1 个对象前缀。</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型，0~20 个。每项为点开头的扩展名（如 .log、.tar.gz），最长 64 字符，仅允许字母、数字与点，不支持通配符（如 *.log 非法）。</p><p>示例值：[&quot;.log&quot;]</p>
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除文件路径列表，0~20 个</p>
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID</p>
	//
	// Deprecated: BackupStorageId is deprecated.
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>计划状态，可选值：normal（正常）、paused（暂停）</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`
}

type ModifyFileBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份计划ID，此参数必填。</p>
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>备份策略ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>计划名称，最长128个字符</p>
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// <p>备份路径列表，0~20 个。不传表示不修改；传空数组时 CVM/CFS 计划按 ["/"]（根目录）处理，COS 计划按整桶处理；COS 计划最多 1 个对象前缀。</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型，0~20 个。每项为点开头的扩展名（如 .log、.tar.gz），最长 64 字符，仅允许字母、数字与点，不支持通配符（如 *.log 非法）。</p><p>示例值：[&quot;.log&quot;]</p>
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除文件路径列表，0~20 个</p>
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID</p>
	BackupStorageId *string `json:"BackupStorageId,omitnil,omitempty" name:"BackupStorageId"`

	// <p>计划状态，可选值：normal（正常）、paused（暂停）</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`
}

func (r *ModifyFileBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	delete(f, "PolicyId")
	delete(f, "PlanName")
	delete(f, "BackupPaths")
	delete(f, "IncludeFileTypes")
	delete(f, "ExcludePatterns")
	delete(f, "ExcludeSystemDirectories")
	delete(f, "BackupStorageId")
	delete(f, "Status")
	delete(f, "EnableObjectAcl")
	delete(f, "EnableObjectTags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyFileBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupPlanResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyFileBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *ModifyFileBackupPlanResponseParams `json:"Response"`
}

func (r *ModifyFileBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupSourceRequestParams struct {
	// <p>备份源 ID（bs-xxx/cfs-xxx/ins-xxx）</p>
	BackupSourceId *string `json:"BackupSourceId,omitnil,omitempty" name:"BackupSourceId"`

	// <p>备份源新名称，最长128个字符；与 FileStorageConfig 至少传入其一</p>
	BackupSourceName *string `json:"BackupSourceName,omitnil,omitempty" name:"BackupSourceName"`

	// <p>新的云下 NAS 连接配置（结构体，覆盖式更新）；对 LOCAL_CFS_AGENT 与云上 CFS_AGENT 均生效</p>
	FileStorageConfig *FileStorageConfig `json:"FileStorageConfig,omitnil,omitempty" name:"FileStorageConfig"`
}

type ModifyFileBackupSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份源 ID（bs-xxx/cfs-xxx/ins-xxx）</p>
	BackupSourceId *string `json:"BackupSourceId,omitnil,omitempty" name:"BackupSourceId"`

	// <p>备份源新名称，最长128个字符；与 FileStorageConfig 至少传入其一</p>
	BackupSourceName *string `json:"BackupSourceName,omitnil,omitempty" name:"BackupSourceName"`

	// <p>新的云下 NAS 连接配置（结构体，覆盖式更新）；对 LOCAL_CFS_AGENT 与云上 CFS_AGENT 均生效</p>
	FileStorageConfig *FileStorageConfig `json:"FileStorageConfig,omitnil,omitempty" name:"FileStorageConfig"`
}

func (r *ModifyFileBackupSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupSourceId")
	delete(f, "BackupSourceName")
	delete(f, "FileStorageConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyFileBackupSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyFileBackupSourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyFileBackupSourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyFileBackupSourceResponseParams `json:"Response"`
}

func (r *ModifyFileBackupSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyFileBackupSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectGroupAttributeRequestParams struct {
	// 要修改属性的保护组id
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 保护组名称
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`
}

type ModifyProtectGroupAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 要修改属性的保护组id
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 保护组名称
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`
}

func (r *ModifyProtectGroupAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectGroupAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectGroupId")
	delete(f, "ProtectGroupName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectGroupAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectGroupAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectGroupAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectGroupAttributeResponseParams `json:"Response"`
}

func (r *ModifyProtectGroupAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectGroupAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySitePairAttributeRequestParams struct {
	// 要修改属性的容灾站点id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 容灾站点名称
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`
}

type ModifySitePairAttributeRequest struct {
	*tchttp.BaseRequest
	
	// 要修改属性的容灾站点id
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 容灾站点名称
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`
}

func (r *ModifySitePairAttributeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySitePairAttributeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SitePairId")
	delete(f, "SitePairName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySitePairAttributeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySitePairAttributeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySitePairAttributeResponse struct {
	*tchttp.BaseResponse
	Response *ModifySitePairAttributeResponseParams `json:"Response"`
}

func (r *ModifySitePairAttributeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySitePairAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Placement struct {
	// 实例所属的可用区 ID。该参数也可以通过调用 [DescribeZones]的返回值中的Zone字段来获取。
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 实例所属项目ID。
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 实例所属的专用宿主机ID列表。如果您有购买专用宿主机并且指定了该参数，则您购买的实例就会随机的部署在这些专用宿主机上。仅用于出参，当前暂不支持。
	HostId *string `json:"HostId,omitnil,omitempty" name:"HostId"`

	// 实例所属的专用宿主机ID列表，仅用于入参。如果您有购买专用宿主机并且指定了该参数，则您购买的实例就会随机的部署在这些专用宿主机上。
	HostIds []*string `json:"HostIds,omitnil,omitempty" name:"HostIds"`

	// 实例所属项目名。
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`
}

type PlanInfo struct {
	// <p>备份计划ID</p>
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// <p>计划关联的实例ID</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>计划名称</p>
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// <p>备份路径列表，1~20 个</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型，0~20 个</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除文件路径列表，0~20 个</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>备份库ID</p>
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// <p>备份计划状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>策略ID</p>
	AspId *string `json:"AspId,omitnil,omitempty" name:"AspId"`

	// <p>策略名称</p>
	AspName *string `json:"AspName,omitnil,omitempty" name:"AspName"`

	// <p>策略详情</p>
	AspPolicy *AspInfo `json:"AspPolicy,omitnil,omitempty" name:"AspPolicy"`

	// <p>最近一次执行时间</p>
	LastExecuteTime *string `json:"LastExecuteTime,omitnil,omitempty" name:"LastExecuteTime"`

	// <p>下次触发时间</p>
	NextTriggerTime *string `json:"NextTriggerTime,omitnil,omitempty" name:"NextTriggerTime"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>最近一次执行错误信息</p>
	LastTriggerError *string `json:"LastTriggerError,omitnil,omitempty" name:"LastTriggerError"`

	// <p>备份数量</p>
	BackupCount *int64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// <p>流控信息</p>
	FlowControlSettings []*FlowControlRule `json:"FlowControlSettings,omitnil,omitempty" name:"FlowControlSettings"`

	// <p>是否备份对象ACL（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>是否备份对象标签（仅COS备份支持）</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`

	// <p>产品存储类型</p><p>枚举值：</p><ul><li>SD： 文件系统通用标准型存储</li><li>HP： 文件系统通用性能性存储</li><li>TB： 文件系统Turbo标准型存储</li><li>TP： 文件系统Turbo性能型存储</li><li>THP： 文件系统Turbo吞吐型存储</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>备份计划最近一次备份的执行状态。该字段反映最近一次备份动作的结果，而非当前备份组的状态；备份点被删除不会改变该结果。若该备份计划从未触发过备份，则返回 null。</p><p>枚举值：</p><ul><li>SUCCESS： 最近一次备份成功</li><li>CREATING： 最近一次备份进行中</li><li>FAILED： 最近一次备份失败</li></ul><p>默认值：null</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatestBackupState *string `json:"LatestBackupState,omitnil,omitempty" name:"LatestBackupState"`
}

type Policy struct {
	// 选定周一到周日中需要创建备份的日期，取值范围：[0, 6]。0表示周日触发，1表示周一触发，依次类推。
	DayOfWeek []*uint64 `json:"DayOfWeek,omitnil,omitempty" name:"DayOfWeek"`

	// 指定定期备份策略的触发时间。单位为小时，取值范围：[0, 23]。00:00 ~ 23:00 共 24 个时间点可选，1表示 01:00，依此类推。
	Hour []*uint64 `json:"Hour,omitnil,omitempty" name:"Hour"`

	// 指定每月从月初到月底需要触发定期备份的日期,取值范围：[1, 31]，1-31分别表示每月的具体日期，比如5表示每月的5号。注：若设置29、30、31等部分月份不存在的日期，则对应不存在日期的月份会跳过不打定期备份。
	DayOfMonth []*uint64 `json:"DayOfMonth,omitnil,omitempty" name:"DayOfMonth"`

	// 指定创建定期备份的间隔天数，取值范围：[1, 365]，例如设置为5，则间隔5天即触发定期备份创建。注：当选择按天备份时，理论上第一次备份的时间为备份策略创建当天。如果当天备份策略创建的时间已经晚于设置的备份时间，那么将会等到第二个备份周期再进行第一次备份。
	IntervalDays *uint64 `json:"IntervalDays,omitnil,omitempty" name:"IntervalDays"`
}

type ProtectGroup struct {
	// 用户AppId
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 保护组名称
	ProtectGroupName *string `json:"ProtectGroupName,omitnil,omitempty" name:"ProtectGroupName"`

	// 保护组类型（产品类型，如 DISK/CFS/INSTANCE）
	ProtectGroupType *string `json:"ProtectGroupType,omitnil,omitempty" name:"ProtectGroupType"`

	// 所属容灾策略ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 所属容灾策略名称
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`

	// RPO时间（单位秒）
	RecoveryPointObjective *int64 `json:"RecoveryPointObjective,omitnil,omitempty" name:"RecoveryPointObjective"`

	// 生产地域（当 DataDirection=REVERSE 时会与 TargetRegion 自动轮转，保持用户视角一致）
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 生产可用区（REVERSE 时与 TargetZone 自动轮转）
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 生产端VPC（REVERSE 时与 TargetVpc 自动轮转）
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 容灾地域（REVERSE 时与 SourceRegion 自动轮转）
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 容灾端VPC
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 复制技术（SYN 同步 / ASY 异步）
	CopyType *string `json:"CopyType,omitnil,omitempty" name:"CopyType"`

	// 容灾类型（CROSS_ZONE 跨可用区 / CROSS_REGION 跨地域 / CROSS_CLOUD 跨云）
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 数据复制方向（POSITIVE 正向 / REVERSE 反向）
	DataDirection *string `json:"DataDirection,omitnil,omitempty" name:"DataDirection"`

	// 跨云场景对端云名称（仅 DisasterRecoveryType=CROSS_CLOUD 时返回）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeerCloudName *string `json:"PeerCloudName,omitnil,omitempty" name:"PeerCloudName"`

	// 创建来源（LOCAL 本端创建 / PEER 对端创建）
	CreateFrom *string `json:"CreateFrom,omitnil,omitempty" name:"CreateFrom"`

	// 生命周期状态
	LifeState *string `json:"LifeState,omitnil,omitempty" name:"LifeState"`

	// 创建保护组的账户主账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// 创建保护组的子账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 绑定的已保护资源数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindProtectedResourceCount *int64 `json:"BindProtectedResourceCount,omitnil,omitempty" name:"BindProtectedResourceCount"`

	// RPO 异常（超过 15 分钟未同步）的复制对数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorRecoveryPointObjectiveCount *int64 `json:"ErrorRecoveryPointObjectiveCount,omitnil,omitempty" name:"ErrorRecoveryPointObjectiveCount"`

	// 已保护资源状态统计，key 为复制对状态，value 为该状态下的资源数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProtectedResourceStatusSet []*ProtectedResourceStatus `json:"ProtectedResourceStatusSet,omitnil,omitempty" name:"ProtectedResourceStatusSet"`
}

type ProtectGroupDeniedAction struct {
	// 保护组ID
	ProtectGroupId *string `json:"ProtectGroupId,omitnil,omitempty" name:"ProtectGroupId"`

	// 被禁止的操作列表（Action名称数组）
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type ProtectInstance struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>客户端ID</p>
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// <p>客户端版本</p>
	AgentVersion *string `json:"AgentVersion,omitnil,omitempty" name:"AgentVersion"`

	// <p>客户端状态</p>
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// <p>最后心跳时间</p>
	LastHeartbeatTime *string `json:"LastHeartbeatTime,omitnil,omitempty" name:"LastHeartbeatTime"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>最新备份点中记录的 CVM 基础信息</p>
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>该实例可用备份点数量</p>
	BackupCount *uint64 `json:"BackupCount,omitnil,omitempty" name:"BackupCount"`

	// <p>实例名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>最近一次备份时间</p>
	LatestBackupTime *string `json:"LatestBackupTime,omitnil,omitempty" name:"LatestBackupTime"`

	// <p>离线原因</p>
	OfflineReason *string `json:"OfflineReason,omitnil,omitempty" name:"OfflineReason"`

	// <p>备份数据量，单位为字节</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackupSize *int64 `json:"BackupSize,omitnil,omitempty" name:"BackupSize"`

	// <p>产品存储类型。CFS 资源返回文件系统存储类型；非 CFS 资源无存储类型，返回资源类型标识。</p><p>枚举值：</p><ul><li>SD： 文件系统通用标准型存储</li><li>HP： 文件系统通用性能性存储</li><li>TB： 文件系统Turbo标准型存储</li><li>TP： 文件系统Turbo性能型存储</li><li>THP： 文件系统Turbo吞吐型存储</li><li>CVM_AGENT： CVM 资源（非 CFS 资源时返回）</li><li>COS_AGENT： COS 资源（非 CFS 资源时返回）</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type ProtectedResource struct {
	// 资源类型（与请求 SitePairType 一致，如 DISK/CFS/INSTANCE）
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 该类型下被保护的源端资源ID列表（DISK:disk-xxx / CFS:cfs-xxx / INSTANCE:ins-xxx）
	ResourceIdSet []*string `json:"ResourceIdSet,omitnil,omitempty" name:"ResourceIdSet"`
}

type ProtectedResourceOverview struct {
	// <p>受保护资源总数</p>
	TotalProtectedCount *int64 `json:"TotalProtectedCount,omitnil,omitempty" name:"TotalProtectedCount"`

	// <p>总资源数</p>
	TotalResourceCount *int64 `json:"TotalResourceCount,omitnil,omitempty" name:"TotalResourceCount"`

	// <p>CVM整机备份受保护统计</p>
	Cvm *ResourceProtectStat `json:"Cvm,omitnil,omitempty" name:"Cvm"`

	// <p>CVM文件备份受保护统计</p>
	CFS *ResourceProtectStat `json:"CFS,omitnil,omitempty" name:"CFS"`

	// <p>CFS文件备份受保护统计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CFSAgent *ResourceProtectStat `json:"CFSAgent,omitnil,omitempty" name:"CFSAgent"`

	// <p>COS备份受保护统计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	COSAgent *ResourceProtectStat `json:"COSAgent,omitnil,omitempty" name:"COSAgent"`

	// <p>非腾讯云虚拟机备份受保护统计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalCVMAgent *ResourceProtectStat `json:"LocalCVMAgent,omitnil,omitempty" name:"LocalCVMAgent"`

	// <p>非腾讯云文件存储备份受保护统计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalCFSAgent *ResourceProtectStat `json:"LocalCFSAgent,omitnil,omitempty" name:"LocalCFSAgent"`
}

type ProtectedResourceStatus struct {
	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 数量
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`
}

// Predefined struct for user
type ReportAgentMetricsRequestParams struct {

}

type ReportAgentMetricsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ReportAgentMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportAgentMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReportAgentMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportAgentMetricsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReportAgentMetricsResponse struct {
	*tchttp.BaseResponse
	Response *ReportAgentMetricsResponseParams `json:"Response"`
}

func (r *ReportAgentMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportAgentMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportGatewayHeartbeatRequestParams struct {

}

type ReportGatewayHeartbeatRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ReportGatewayHeartbeatRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportGatewayHeartbeatRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReportGatewayHeartbeatRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportGatewayHeartbeatResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReportGatewayHeartbeatResponse struct {
	*tchttp.BaseResponse
	Response *ReportGatewayHeartbeatResponseParams `json:"Response"`
}

func (r *ReportGatewayHeartbeatResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportGatewayHeartbeatResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportJobProgressRequestParams struct {

}

type ReportJobProgressRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ReportJobProgressRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportJobProgressRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReportJobProgressRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportJobProgressResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReportJobProgressResponse struct {
	*tchttp.BaseResponse
	Response *ReportJobProgressResponseParams `json:"Response"`
}

func (r *ReportJobProgressResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportJobProgressResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourcePlan struct {
	// <p>云服务器实例 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>备份路径，[0,20]</p>
	BackupPaths []*string `json:"BackupPaths,omitnil,omitempty" name:"BackupPaths"`

	// <p>包含文件类型，0~20 个。每项为点开头的扩展名（如 .log、.tar.gz），最长 64 字符，仅允许字母、数字与点，不支持通配符（如 *.log 非法）。</p><p>示例值：[&quot;.log&quot;]</p>
	IncludeFileTypes []*string `json:"IncludeFileTypes,omitnil,omitempty" name:"IncludeFileTypes"`

	// <p>排除路径，[0,20]</p>
	ExcludePatterns []*string `json:"ExcludePatterns,omitnil,omitempty" name:"ExcludePatterns"`

	// <p>是否排除系统目录</p>
	ExcludeSystemDirectories *bool `json:"ExcludeSystemDirectories,omitnil,omitempty" name:"ExcludeSystemDirectories"`

	// <p>是否立即触发全量备份</p>
	ExecuteImmediately *bool `json:"ExecuteImmediately,omitnil,omitempty" name:"ExecuteImmediately"`

	// <p>cos备份是否备份ACL</p>
	EnableObjectAcl *bool `json:"EnableObjectAcl,omitnil,omitempty" name:"EnableObjectAcl"`

	// <p>cos备份是否备份tag</p>
	EnableObjectTags *bool `json:"EnableObjectTags,omitnil,omitempty" name:"EnableObjectTags"`
}

type ResourceProtectStat struct {
	// 受保护资源数
	ProtectedCount *int64 `json:"ProtectedCount,omitnil,omitempty" name:"ProtectedCount"`

	// 资源总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type RestoreTask struct {
	// <p>恢复任务 ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>关联备份点 ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`

	// <p>源实例 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>目标实例 ID</p>
	TargetResourceId *string `json:"TargetResourceId,omitnil,omitempty" name:"TargetResourceId"`

	// <p>恢复路径列表</p>
	RestorePaths []*string `json:"RestorePaths,omitnil,omitempty" name:"RestorePaths"`

	// <p>目标恢复位置</p>
	TargetLocation *string `json:"TargetLocation,omitnil,omitempty" name:"TargetLocation"`

	// <p>任务状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>需恢复文件总数</p>
	TotalFileCount *int64 `json:"TotalFileCount,omitnil,omitempty" name:"TotalFileCount"`

	// <p>需恢复数据总量（字节）</p>
	TotalSize *int64 `json:"TotalSize,omitnil,omitempty" name:"TotalSize"`

	// <p>需恢复数据总量（格式化：1024 进制，保留两位小数，单位 B/KiB/MiB/GiB/TiB/PiB，如 &quot;1.50 GiB&quot;）</p>
	TotalSizeFormatted *string `json:"TotalSizeFormatted,omitnil,omitempty" name:"TotalSizeFormatted"`

	// <p>已恢复文件数</p>
	RestoreFileCount *int64 `json:"RestoreFileCount,omitnil,omitempty" name:"RestoreFileCount"`

	// <p>已恢复数据量（字节）</p>
	RestoreSize *int64 `json:"RestoreSize,omitnil,omitempty" name:"RestoreSize"`

	// <p>已恢复数据量（格式化，口径同 TotalSizeFormatted，如 &quot;512.00 MiB&quot;）</p>
	RestoreSizeFormatted *string `json:"RestoreSizeFormatted,omitnil,omitempty" name:"RestoreSizeFormatted"`

	// <p>恢复进度（0-100）</p>
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>关联 Job ID</p>
	JobId *string `json:"JobId,omitnil,omitempty" name:"JobId"`

	// <p>任务开始时间（ISO 格式）</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>任务创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>恢复任务失败原因</p>
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`

	// <p>冲突处理策略：skip-跳过/overwrite-覆盖/newer-保留最新版本/if_changed-内容变化时覆盖</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>是否为原路径恢复</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsOriginalPath *bool `json:"IsOriginalPath,omitnil,omitempty" name:"IsOriginalPath"`

	// <p>源端腾讯云资源ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CloudResourceId *string `json:"CloudResourceId,omitnil,omitempty" name:"CloudResourceId"`

	// <p>目标端腾讯云资源ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetCloudResourceId *string `json:"TargetCloudResourceId,omitnil,omitempty" name:"TargetCloudResourceId"`
}

// Predefined struct for user
type RunCopyPairTasksRequestParams struct {
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要启动复制对的类型（DISK/INSTANCE/CFS）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

type RunCopyPairTasksRequest struct {
	*tchttp.BaseRequest
	
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 要启动复制对的类型（DISK/INSTANCE/CFS）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

func (r *RunCopyPairTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunCopyPairTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunCopyPairTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunCopyPairTasksResponseParams struct {
	// 已启动复制任务的复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunCopyPairTasksResponse struct {
	*tchttp.BaseResponse
	Response *RunCopyPairTasksResponseParams `json:"Response"`
}

func (r *RunCopyPairTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunCopyPairTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunFailoverCopyPairsRequestParams struct {
	// <p>复制对ID列表</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>复制对类型，枚举值：INSTANCE。</p><p>枚举值：</p><ul><li>INSTANCE： CVM复制对</li></ul>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>切换类型，支持WAIT和NOW</p>
	FailoverType *string `json:"FailoverType,omitnil,omitempty" name:"FailoverType"`

	// <p>故障切换成功后是否自动关机生产端实例，默认为true</p>
	StopSourceInstance *bool `json:"StopSourceInstance,omitnil,omitempty" name:"StopSourceInstance"`
}

type RunFailoverCopyPairsRequest struct {
	*tchttp.BaseRequest
	
	// <p>复制对ID列表</p>
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// <p>复制对类型，枚举值：INSTANCE。</p><p>枚举值：</p><ul><li>INSTANCE： CVM复制对</li></ul>
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`

	// <p>切换类型，支持WAIT和NOW</p>
	FailoverType *string `json:"FailoverType,omitnil,omitempty" name:"FailoverType"`

	// <p>故障切换成功后是否自动关机生产端实例，默认为true</p>
	StopSourceInstance *bool `json:"StopSourceInstance,omitnil,omitempty" name:"StopSourceInstance"`
}

func (r *RunFailoverCopyPairsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunFailoverCopyPairsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	delete(f, "FailoverType")
	delete(f, "StopSourceInstance")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunFailoverCopyPairsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunFailoverCopyPairsResponseParams struct {
	// <p>故障切换任务ID</p>
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunFailoverCopyPairsResponse struct {
	*tchttp.BaseResponse
	Response *RunFailoverCopyPairsResponseParams `json:"Response"`
}

func (r *RunFailoverCopyPairsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunFailoverCopyPairsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunInstancesWithBackupGroupRequestParams struct {
	// <p>备份组ID</p>
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// <p>公网带宽相关信息设置</p>
	InternetAccessible *InternetAccessible `json:"InternetAccessible,omitnil,omitempty" name:"InternetAccessible"`
}

type RunInstancesWithBackupGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>备份组ID</p>
	BackupGroupId *string `json:"BackupGroupId,omitnil,omitempty" name:"BackupGroupId"`

	// <p>公网带宽相关信息设置</p>
	InternetAccessible *InternetAccessible `json:"InternetAccessible,omitnil,omitempty" name:"InternetAccessible"`
}

func (r *RunInstancesWithBackupGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunInstancesWithBackupGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BackupGroupId")
	delete(f, "InternetAccessible")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunInstancesWithBackupGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunInstancesWithBackupGroupResponseParams struct {
	// <p>创建的实例ID</p>
	InstanceIdSet []*string `json:"InstanceIdSet,omitnil,omitempty" name:"InstanceIdSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunInstancesWithBackupGroupResponse struct {
	*tchttp.BaseResponse
	Response *RunInstancesWithBackupGroupResponseParams `json:"Response"`
}

func (r *RunInstancesWithBackupGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunInstancesWithBackupGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RunSecurityServiceEnabled struct {
	// 是否开启该服务。取值范围：TRUE（开启）/FALSE（不开启）。默认取值：TRUE。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type SecurityGroupMapping struct {
	// 安全组映射ID
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitnil,omitempty" name:"SecurityGroupMappingId"`

	// 安全组映射所属的站点对ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 生产端安全组ID
	SourceSecurityGroupId *string `json:"SourceSecurityGroupId,omitnil,omitempty" name:"SourceSecurityGroupId"`

	// 容灾端安全组ID
	TargetSecurityGroupId *string `json:"TargetSecurityGroupId,omitnil,omitempty" name:"TargetSecurityGroupId"`

	// 安全组映射的生命状态；NORMAL:正常。
	LifeState *string `json:"LifeState,omitnil,omitempty" name:"LifeState"`
}

type SitePair struct {
	// 用户AppId
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 容灾策略ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 容灾策略名称
	SitePairName *string `json:"SitePairName,omitnil,omitempty" name:"SitePairName"`

	// 容灾策略类型（产品类型，如 DISK/CFS/INSTANCE 等）
	SitePairType *string `json:"SitePairType,omitnil,omitempty" name:"SitePairType"`

	// 容灾策略状态
	SitePairState *string `json:"SitePairState,omitnil,omitempty" name:"SitePairState"`

	// 生产地域
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 生产可用区
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 容灾地域
	TargetRegion *string `json:"TargetRegion,omitnil,omitempty" name:"TargetRegion"`

	// 容灾可用区
	TargetZone *string `json:"TargetZone,omitnil,omitempty" name:"TargetZone"`

	// 生产端VPC
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 容灾端VPC
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 复制技术（SYN 同步 / ASY 异步）
	CopyType *string `json:"CopyType,omitnil,omitempty" name:"CopyType"`

	// 容灾类型（CROSS_ZONE 跨可用区 / CROSS_REGION 跨地域 / CROSS_CLOUD 跨云）
	DisasterRecoveryType *string `json:"DisasterRecoveryType,omitnil,omitempty" name:"DisasterRecoveryType"`

	// 创建来源（LOCAL 本端创建 / PEER 对端创建）
	CreateFrom *string `json:"CreateFrom,omitnil,omitempty" name:"CreateFrom"`

	// 创建容灾策略的账户主账号 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountUin *string `json:"AccountUin,omitnil,omitempty" name:"AccountUin"`

	// 创建容灾策略的子账户 Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 已绑定的保护组数量
	BindProtectGroupCount *int64 `json:"BindProtectGroupCount,omitnil,omitempty" name:"BindProtectGroupCount"`

	// RPO 异常的复制对ID列表（最近一次保护点距今超过15分钟的复制对）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorRecoveryPointObjectiveCopyPairSet []*string `json:"ErrorRecoveryPointObjectiveCopyPairSet,omitnil,omitempty" name:"ErrorRecoveryPointObjectiveCopyPairSet"`

	// 已保护的资源列表（按资源类型分组）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProtectedResourceSet []*ProtectedResource `json:"ProtectedResourceSet,omitnil,omitempty" name:"ProtectedResourceSet"`

	// 已保护资源的状态统计，key 为复制对状态，value 为该状态下的资源数量
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProtectedResourceStatusSet []*ProtectedResourceStatus `json:"ProtectedResourceStatusSet,omitnil,omitempty" name:"ProtectedResourceStatusSet"`

	// 跨云场景下的额外信息（仅 IsCrossCloud=true 时返回，非跨云为 null）
	// 注意：此字段可能返回 null，表示取不到有效值。
	CrossCloudDetails *CrossCloudDetails `json:"CrossCloudDetails,omitnil,omitempty" name:"CrossCloudDetails"`
}

type SitePairDeniedAction struct {
	// 容灾策略ID
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 该容灾策略当前被禁止执行的操作列表
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

// Predefined struct for user
type StopCopyPairTasksRequestParams struct {
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 复制对类型（DISK/INSTANCE/CFS）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

type StopCopyPairTasksRequest struct {
	*tchttp.BaseRequest
	
	// 复制对ID列表
	CopyPairIds []*string `json:"CopyPairIds,omitnil,omitempty" name:"CopyPairIds"`

	// 复制对类型（DISK/INSTANCE/CFS）
	CopyPairType *string `json:"CopyPairType,omitnil,omitempty" name:"CopyPairType"`
}

func (r *StopCopyPairTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopCopyPairTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "CopyPairIds")
	delete(f, "CopyPairType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "StopCopyPairTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type StopCopyPairTasksResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type StopCopyPairTasksResponse struct {
	*tchttp.BaseResponse
	Response *StopCopyPairTasksResponseParams `json:"Response"`
}

func (r *StopCopyPairTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *StopCopyPairTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SupportRegionInfo struct {
	// 生产地域。
	SourceRegion *string `json:"SourceRegion,omitnil,omitempty" name:"SourceRegion"`

	// 支持类型：REGION（地域级，整个生产地域均支持容灾）；ZONE（可用区级，按 SupportZoneRules 控制粒度）。
	SupportType *string `json:"SupportType,omitnil,omitempty" name:"SupportType"`

	// 配置状态：valid（生效）/ invalid（停用）。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 可用区级容灾规则列表。仅当 SupportType=ZONE 时有效；REGION 类型时该字段返回空数组。
	// 注意：此字段可能返回 null，表示取不到有效值。
	SupportZoneRules []*SupportZoneRule `json:"SupportZoneRules,omitnil,omitempty" name:"SupportZoneRules"`
}

type SupportZoneRule struct {
	// 生产可用区。
	SourceZone *string `json:"SourceZone,omitnil,omitempty" name:"SourceZone"`

	// 是否支持容灾到生产地域内的全部可用区。true 时 TargetZones 可忽略。
	IsAllZoneSupport *bool `json:"IsAllZoneSupport,omitnil,omitempty" name:"IsAllZoneSupport"`

	// 目标可用区列表。当 IsAllZoneSupport=false 时枚举具体可容灾到的可用区。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetZones []*string `json:"TargetZones,omitnil,omitempty" name:"TargetZones"`
}

type TypeCount struct {
	// 备份库类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 备份库数量
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

// Predefined struct for user
type UnbindAutoBackupPolicyRequestParams struct {

}

type UnbindAutoBackupPolicyRequest struct {
	*tchttp.BaseRequest
	
}

func (r *UnbindAutoBackupPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindAutoBackupPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindAutoBackupPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindAutoBackupPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindAutoBackupPolicyResponse struct {
	*tchttp.BaseResponse
	Response *UnbindAutoBackupPolicyResponseParams `json:"Response"`
}

func (r *UnbindAutoBackupPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindAutoBackupPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VaultDeniedAction struct {
	// 备份库实例ID
	VaultId *string `json:"VaultId,omitnil,omitempty" name:"VaultId"`

	// 被禁止的操作列表
	DeniedActions []*DeniedAction `json:"DeniedActions,omitnil,omitempty" name:"DeniedActions"`
}

type VirtualPrivateCloud struct {
	// 私有网络ID，形如 vpc-xxxxxxxx。私有网络ID可通过登录控制台查询，也可通过调用接口 [DescribeVpcEx]的返回值中的unVpcId字段获取。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 私有网络子网ID，形如 subnet-xxxxxxxx。私有网络子网ID可通过登录控制台查询，也可通过调用接口 [DescribeSubnets](https://cloud.tencent.com/document/api/215/15784) 的返回值中的 unSubnetId 字段获取。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 私有网络子网名称。
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// 是否用作公网网关。公网网关只有在实例拥有公网IP以及处于私有网络下时才能正常使用。取值范围：true（用作公网网关）/false（不作为公网网关），默认取值：false。
	AsVpcGateway *bool `json:"AsVpcGateway,omitnil,omitempty" name:"AsVpcGateway"`

	// 私有网络子网 IP 数组，在创建实例、修改实例 vpc 属性操作中可使用此参数。当前仅批量创建多台实例时支持传入相同子网的多个 IP。
	PrivateIpAddresses []*string `json:"PrivateIpAddresses,omitnil,omitempty" name:"PrivateIpAddresses"`

	// 私有网络名称，仅做展示用。
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// 为弹性网卡指定随机生成的 IPv6 地址数量。
	Ipv6AddressCount *int64 `json:"Ipv6AddressCount,omitnil,omitempty" name:"Ipv6AddressCount"`
}

type VpcMapping struct {
	// 映射规则主键ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 所属容灾策略ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SitePairId *string `json:"SitePairId,omitnil,omitempty" name:"SitePairId"`

	// 源端VPC ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceVpc *string `json:"SourceVpc,omitnil,omitempty" name:"SourceVpc"`

	// 源端子网ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceSubnet *string `json:"SourceSubnet,omitnil,omitempty" name:"SourceSubnet"`

	// 目标端VPC ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetVpc *string `json:"TargetVpc,omitnil,omitempty" name:"TargetVpc"`

	// 目标端子网ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetSubnet *string `json:"TargetSubnet,omitnil,omitempty" name:"TargetSubnet"`

	// 映射状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 生命周期状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	LifeState *string `json:"LifeState,omitnil,omitempty" name:"LifeState"`
}