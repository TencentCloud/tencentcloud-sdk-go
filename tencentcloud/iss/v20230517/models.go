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

package v20230517

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AddDeviceData struct {
	// <p>设备iD</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备编码（国标设备即我们为设备生成的20位国标编码，rtmp 设备为10 位设备编码）</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备接入协议，1:RTMP,2:GB</p><p>枚举值：</p><ul><li>1： RTMP</li><li>2： GB</li><li>6： ISUP</li></ul>
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// <p>设备类型，1:IPC,2:NVR</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>设备接入服务节点ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>设备接入服务节点名称</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>设备流传输协议，1:UDP,2:TCP</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备状态，0:未注册,1:在线,2:离线,3:禁用</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备所属组织ID</p>
	OrganizationId *int64 `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>设备接入网关ID（已不再使用，保留用于兼容，可忽略）</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关接入协议类型（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备Port（已不再使用，保留用于兼容，可忽略）</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>用户ID</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`
}

type AddOrgData struct {
	// 组织 ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 组织名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组织父节点 ID
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 组织层级
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 组织结构
	ParentIds *string `json:"ParentIds,omitnil,omitempty" name:"ParentIds"`

	// 设备总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 设备在线数量
	Online *int64 `json:"Online,omitnil,omitempty" name:"Online"`
}

// Predefined struct for user
type AddOrganizationRequestParams struct {
	// 组织名称（仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过64位，且组织名称不能重复）
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组织父节点 ID（从查询组织接口DescribeOrganization中获取，填0代表根组织）
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`
}

type AddOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// 组织名称（仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过64位，且组织名称不能重复）
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组织父节点 ID（从查询组织接口DescribeOrganization中获取，填0代表根组织）
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`
}

func (r *AddOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ParentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddOrganizationResponseParams struct {
	// 增加组织接口返回数据
	Data *AddOrgData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *AddOrganizationResponseParams `json:"Response"`
}

func (r *AddOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddRecordBackupPlanData struct {
	// 录像上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 录像上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 录像上云计划状态，1:正常使用中，0:删除中，无法使用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// 创建时间
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// 修改时间
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`
}

// Predefined struct for user
type AddRecordBackupPlanRequestParams struct {
	// 录制模板ID（录像计划关联的模板ID，从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像计划名称（仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复）
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像计划描述（仅支持中文、英文、数字、_、-，长度不超过128个字符）
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 生命周期（录像文件生命周期设置，管理文件冷、热存储的时间）
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 通道及通道所属设备（添加录像的设备的通道信息，一次添加通道总数不超过5000个，包括组织目录下的通道数量）
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 添加组织目录下所有设备通道（Json数组，可以为空，通道总数量不超过5000个（包括Channel字段的数量））
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

type AddRecordBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// 录制模板ID（录像计划关联的模板ID，从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像计划名称（仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复）
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像计划描述（仅支持中文、英文、数字、_、-，长度不超过128个字符）
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 生命周期（录像文件生命周期设置，管理文件冷、热存储的时间）
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 通道及通道所属设备（添加录像的设备的通道信息，一次添加通道总数不超过5000个，包括组织目录下的通道数量）
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 添加组织目录下所有设备通道（Json数组，可以为空，通道总数量不超过5000个（包括Channel字段的数量））
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

func (r *AddRecordBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	delete(f, "PlanName")
	delete(f, "Describe")
	delete(f, "LifeCycle")
	delete(f, "Channels")
	delete(f, "OrganizationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddRecordBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordBackupPlanResponseParams struct {
	// 返回数据
	Data *AddRecordBackupPlanData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddRecordBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *AddRecordBackupPlanResponseParams `json:"Response"`
}

func (r *AddRecordBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddRecordBackupTemplateData struct {
	// <p>模板ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>模板名称</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>创建时间</p>
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// <p>更新时间</p>
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`

	// <p>周期偏移量，默认1，表示拉取昨天的设备录像，0表示取去今天的设备录像，3表示拉取前天的设备录像</p><p>默认值：1</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

// Predefined struct for user
type AddRecordBackupTemplateRequestParams struct {
	// <p>模板名称（仅支持中文、英文、数字、_、-，长度不超过32个字符，模板名称全局唯一，不能为空，不能重复）</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>周期偏移量，默认1，表示拉取昨天的设备录像，0表示拉取今天的设备录像，3表示拉取前天的设备录像</p><p>取值范围：[0, 90]</p><p>默认值：1</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

type AddRecordBackupTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板名称（仅支持中文、英文、数字、_、-，长度不超过32个字符，模板名称全局唯一，不能为空，不能重复）</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>周期偏移量，默认1，表示拉取昨天的设备录像，0表示拉取今天的设备录像，3表示拉取前天的设备录像</p><p>取值范围：[0, 90]</p><p>默认值：1</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

func (r *AddRecordBackupTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordBackupTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateName")
	delete(f, "TimeSections")
	delete(f, "DevTimeSections")
	delete(f, "Scale")
	delete(f, "DayOffset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddRecordBackupTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordBackupTemplateResponseParams struct {
	// <p>返回数据</p>
	Data *AddRecordBackupTemplateData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddRecordBackupTemplateResponse struct {
	*tchttp.BaseResponse
	Response *AddRecordBackupTemplateResponseParams `json:"Response"`
}

func (r *AddRecordBackupTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordBackupTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordPlanRequestParams struct {
	// 实时上云计划名称，仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 实时上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 上云计划描述，仅支持中文、英文、数字、_、-，长度不超过128个字符 
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 码流类型，default:不指定码流类型，以设备默认推送类型为主， main:主码流，sub:子码流，其他根据设备能力集自定义，不填按默认类型处理，长度不能超过32个字节
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// 添加录像的设备的通道信息，一次添加通道总数不超过5000个，包括组织目录下的通道数量
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 添加组织目录下所有设备通道，Json数组，可以为空，通道总数量不超过5000个（包括Channel字段的数量）
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 录像补录模式（0:不启用，1:启用），无该字段，默认不启用
	RepairMode *int64 `json:"RepairMode,omitnil,omitempty" name:"RepairMode"`
}

type AddRecordPlanRequest struct {
	*tchttp.BaseRequest
	
	// 实时上云计划名称，仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 实时上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 上云计划描述，仅支持中文、英文、数字、_、-，长度不超过128个字符 
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 码流类型，default:不指定码流类型，以设备默认推送类型为主， main:主码流，sub:子码流，其他根据设备能力集自定义，不填按默认类型处理，长度不能超过32个字节
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// 添加录像的设备的通道信息，一次添加通道总数不超过5000个，包括组织目录下的通道数量
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 添加组织目录下所有设备通道，Json数组，可以为空，通道总数量不超过5000个（包括Channel字段的数量）
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 录像补录模式（0:不启用，1:启用），无该字段，默认不启用
	RepairMode *int64 `json:"RepairMode,omitnil,omitempty" name:"RepairMode"`
}

func (r *AddRecordPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanName")
	delete(f, "TemplateId")
	delete(f, "LifeCycle")
	delete(f, "Describe")
	delete(f, "StreamType")
	delete(f, "Channels")
	delete(f, "OrganizationId")
	delete(f, "RepairMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddRecordPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordPlanResponseParams struct {
	// 返回结果
	Data *RecordPlanOptData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddRecordPlanResponse struct {
	*tchttp.BaseResponse
	Response *AddRecordPlanResponseParams `json:"Response"`
}

func (r *AddRecordPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddRecordRetrieveTaskData struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 取回录像的开始时间
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 取回录像的结束时间
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 取回模式，1:极速模式，其他暂不支持
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 副本有效期
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// 任务状态，0:已取回，1:取回中，2:待取回
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 取回容量，单位MB
	Capacity *float64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 任务描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`
}

// Predefined struct for user
type AddRecordRetrieveTaskRequestParams struct {
	// 任务名称，仅支持中文、英文、数字、_、-，长度不超过32个字符，名称全局唯一，不能为空，不能重复
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 取回录像的开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 取回录像的结束时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 取回模式， 1:极速模式，其他暂不支持
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 取回录像副本有效期，最小为1天，最大为365天
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// 设备通道，一个任务最多32个设备通道
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 取回任务描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`
}

type AddRecordRetrieveTaskRequest struct {
	*tchttp.BaseRequest
	
	// 任务名称，仅支持中文、英文、数字、_、-，长度不超过32个字符，名称全局唯一，不能为空，不能重复
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 取回录像的开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 取回录像的结束时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 取回模式， 1:极速模式，其他暂不支持
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 取回录像副本有效期，最小为1天，最大为365天
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// 设备通道，一个任务最多32个设备通道
	Channels []*ChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 取回任务描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`
}

func (r *AddRecordRetrieveTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordRetrieveTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskName")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Mode")
	delete(f, "Expiration")
	delete(f, "Channels")
	delete(f, "Describe")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddRecordRetrieveTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordRetrieveTaskResponseParams struct {
	// 返回结果
	Data *AddRecordRetrieveTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddRecordRetrieveTaskResponse struct {
	*tchttp.BaseResponse
	Response *AddRecordRetrieveTaskResponseParams `json:"Response"`
}

func (r *AddRecordRetrieveTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordRetrieveTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordTemplateRequestParams struct {
	// 模板名称， 仅支持中文、英文、数字、_、-，长度不超过32个字符，模板名称全局唯一，不能为空，不能重复
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 上云时间段，按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`
}

type AddRecordTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板名称， 仅支持中文、英文、数字、_、-，长度不超过32个字符，模板名称全局唯一，不能为空，不能重复
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 上云时间段，按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`
}

func (r *AddRecordTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateName")
	delete(f, "TimeSections")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddRecordTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddRecordTemplateResponseParams struct {
	// 返回结果
	Data *RecordTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddRecordTemplateResponse struct {
	*tchttp.BaseResponse
	Response *AddRecordTemplateResponseParams `json:"Response"`
}

func (r *AddRecordTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddRecordTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddStreamAuthData struct {
	// <p>鉴权配置ID（uuid）</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开播放鉴权（1:开启,0:关闭）</p>
	PullState *int64 `json:"PullState,omitnil,omitempty" name:"PullState"`

	// <p>播放密钥（仅支持字母数字，长度0-10位）</p>
	PullSecret *string `json:"PullSecret,omitnil,omitempty" name:"PullSecret"`

	// <p>播放过期时间（单位：分钟）</p>
	PullExpired *int64 `json:"PullExpired,omitnil,omitempty" name:"PullExpired"`

	// <p>是否开启推流鉴权（1:开启,0:关闭）</p>
	PushState *int64 `json:"PushState,omitnil,omitempty" name:"PushState"`

	// <p>推流密钥（仅支持字母数字，长度0-10位）</p>
	PushSecret *string `json:"PushSecret,omitnil,omitempty" name:"PushSecret"`

	// <p>推流过期时间（单位：分钟）</p>
	PushExpired *int64 `json:"PushExpired,omitnil,omitempty" name:"PushExpired"`

	// <p>用户ID</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>不生效推流鉴权的域名 ID 列表</p>
	ExcludePushDomainIds []*string `json:"ExcludePushDomainIds,omitnil,omitempty" name:"ExcludePushDomainIds"`
}

// Predefined struct for user
type AddStreamAuthRequestParams struct {
	// <p>鉴权配置ID（uuid）</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开播放鉴权（1:开启,0:关闭）</p>
	PullState *int64 `json:"PullState,omitnil,omitempty" name:"PullState"`

	// <p>播放密钥（仅支持字母数字，长度0-10位）</p>
	PullSecret *string `json:"PullSecret,omitnil,omitempty" name:"PullSecret"`

	// <p>播放过期时间（单位：分钟）</p>
	PullExpired *int64 `json:"PullExpired,omitnil,omitempty" name:"PullExpired"`

	// <p>是否开启推流鉴权（1:开启,0:关闭）</p>
	PushState *int64 `json:"PushState,omitnil,omitempty" name:"PushState"`

	// <p>推流密钥（仅支持字母数字，长度0-10位）</p>
	PushSecret *string `json:"PushSecret,omitnil,omitempty" name:"PushSecret"`

	// <p>推流过期时间（单位：分钟）</p>
	PushExpired *int64 `json:"PushExpired,omitnil,omitempty" name:"PushExpired"`

	// <p>不生效推流鉴权的域名 ID 列表</p>
	ExcludePushDomainIds []*string `json:"ExcludePushDomainIds,omitnil,omitempty" name:"ExcludePushDomainIds"`
}

type AddStreamAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>鉴权配置ID（uuid）</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开播放鉴权（1:开启,0:关闭）</p>
	PullState *int64 `json:"PullState,omitnil,omitempty" name:"PullState"`

	// <p>播放密钥（仅支持字母数字，长度0-10位）</p>
	PullSecret *string `json:"PullSecret,omitnil,omitempty" name:"PullSecret"`

	// <p>播放过期时间（单位：分钟）</p>
	PullExpired *int64 `json:"PullExpired,omitnil,omitempty" name:"PullExpired"`

	// <p>是否开启推流鉴权（1:开启,0:关闭）</p>
	PushState *int64 `json:"PushState,omitnil,omitempty" name:"PushState"`

	// <p>推流密钥（仅支持字母数字，长度0-10位）</p>
	PushSecret *string `json:"PushSecret,omitnil,omitempty" name:"PushSecret"`

	// <p>推流过期时间（单位：分钟）</p>
	PushExpired *int64 `json:"PushExpired,omitnil,omitempty" name:"PushExpired"`

	// <p>不生效推流鉴权的域名 ID 列表</p>
	ExcludePushDomainIds []*string `json:"ExcludePushDomainIds,omitnil,omitempty" name:"ExcludePushDomainIds"`
}

func (r *AddStreamAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddStreamAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "PullState")
	delete(f, "PullSecret")
	delete(f, "PullExpired")
	delete(f, "PushState")
	delete(f, "PushSecret")
	delete(f, "PushExpired")
	delete(f, "ExcludePushDomainIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddStreamAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddStreamAuthResponseParams struct {
	// <p>设置推拉流鉴权返回数据</p>
	Data *AddStreamAuthData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddStreamAuthResponse struct {
	*tchttp.BaseResponse
	Response *AddStreamAuthResponseParams `json:"Response"`
}

func (r *AddStreamAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddStreamAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddUserDeviceRequestParams struct {
	// <p>设备名称，仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过128位；（设备名称无需全局唯一，可以重复）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备接入协议（1:RTMP,2:GB,6:ISUP）</p><p>枚举值：</p><ul><li>1： RTMP</li><li>2： GB</li><li>6： ISUP</li></ul><p>默认值：2</p>
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// <p>设备类型，1:IPC,2:NVR；（若设备接入协议选择RTMP，则设备类型只能选择IPC）</p><p>枚举值：</p><ul><li>1： IPC</li><li>2： NVR</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>设备所属组织ID，从查询组织接口DescribeOrganization中获取</p>
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>设备接入服务节点ID（从查询设备可用服务节点接口DescribeRegionDomain中获取的Value字段）</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>设备流传输协议，1:UDP,2:TCP；(国标设备有效，不填写则默认UDP协议)</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码（国标设备必填，长度为1-64个字符）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述，长度不超过128个字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备接入网关ID（已不再使用，保留用于兼容，可忽略）</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关接入协议类型（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备端口（已不再使用，保留用于兼容，可忽略）</p><p>取值范围：[1, 65535]</p><p>单位： 端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>设备 SN（已不再使用，保留用于兼容，可忽略）</p>
	SNCode *string `json:"SNCode,omitnil,omitempty" name:"SNCode"`

	// <p>RTMP推流地址自定义AppName（仅RTMP需要，支持英文、数字、_、-、.、长度不超过64位）</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>RTMP推流地址自定义StreamName（仅RTMP需要，支持英文、数字、_、-、.、长度不超过64位）</p>
	StreamName *string `json:"StreamName,omitnil,omitempty" name:"StreamName"`
}

type AddUserDeviceRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备名称，仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过128位；（设备名称无需全局唯一，可以重复）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备接入协议（1:RTMP,2:GB,6:ISUP）</p><p>枚举值：</p><ul><li>1： RTMP</li><li>2： GB</li><li>6： ISUP</li></ul><p>默认值：2</p>
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// <p>设备类型，1:IPC,2:NVR；（若设备接入协议选择RTMP，则设备类型只能选择IPC）</p><p>枚举值：</p><ul><li>1： IPC</li><li>2： NVR</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>设备所属组织ID，从查询组织接口DescribeOrganization中获取</p>
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>设备接入服务节点ID（从查询设备可用服务节点接口DescribeRegionDomain中获取的Value字段）</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>设备流传输协议，1:UDP,2:TCP；(国标设备有效，不填写则默认UDP协议)</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码（国标设备必填，长度为1-64个字符）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述，长度不超过128个字符</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备接入网关ID（已不再使用，保留用于兼容，可忽略）</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关接入协议类型（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备端口（已不再使用，保留用于兼容，可忽略）</p><p>取值范围：[1, 65535]</p><p>单位： 端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>设备 SN（已不再使用，保留用于兼容，可忽略）</p>
	SNCode *string `json:"SNCode,omitnil,omitempty" name:"SNCode"`

	// <p>RTMP推流地址自定义AppName（仅RTMP需要，支持英文、数字、_、-、.、长度不超过64位）</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>RTMP推流地址自定义StreamName（仅RTMP需要，支持英文、数字、_、-、.、长度不超过64位）</p>
	StreamName *string `json:"StreamName,omitnil,omitempty" name:"StreamName"`
}

func (r *AddUserDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "AccessProtocol")
	delete(f, "Type")
	delete(f, "OrganizationId")
	delete(f, "ClusterId")
	delete(f, "TransportProtocol")
	delete(f, "Password")
	delete(f, "Description")
	delete(f, "GatewayId")
	delete(f, "ProtocolType")
	delete(f, "Ip")
	delete(f, "Port")
	delete(f, "Username")
	delete(f, "SNCode")
	delete(f, "AppName")
	delete(f, "StreamName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddUserDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddUserDeviceResponseParams struct {
	// <p>增加设备返回数据</p>
	Data *AddDeviceData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddUserDeviceResponse struct {
	*tchttp.BaseResponse
	Response *AddUserDeviceResponseParams `json:"Response"`
}

func (r *AddUserDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAddVideoSnapshotConfigChannelRequestParams struct {
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>通道Id列表</p>
	Channels []*string `json:"Channels,omitnil,omitempty" name:"Channels"`
}

type BatchAddVideoSnapshotConfigChannelRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>通道Id列表</p>
	Channels []*string `json:"Channels,omitnil,omitempty" name:"Channels"`
}

func (r *BatchAddVideoSnapshotConfigChannelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAddVideoSnapshotConfigChannelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	delete(f, "Channels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchAddVideoSnapshotConfigChannelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAddVideoSnapshotConfigChannelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchAddVideoSnapshotConfigChannelResponse struct {
	*tchttp.BaseResponse
	Response *BatchAddVideoSnapshotConfigChannelResponseParams `json:"Response"`
}

func (r *BatchAddVideoSnapshotConfigChannelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAddVideoSnapshotConfigChannelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAssignVLPlanChannelsRequestParams struct {
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>操作命令：1=关联，2=解绑</p>
	Cmd *int64 `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>通道 ID 列表，最多 500 个；与 OrganizationIds 至少传一个（Cmd=1 时）</p>
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`

	// <p>组织 ID 列表（仅 Cmd=1 时有效，Cmd=2 时不允许传入）；展开该组织下所有通道参与关联，与 ChannelIds 取并集去重</p>
	OrganizationIds []*string `json:"OrganizationIds,omitnil,omitempty" name:"OrganizationIds"`
}

type BatchAssignVLPlanChannelsRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>操作命令：1=关联，2=解绑</p>
	Cmd *int64 `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>通道 ID 列表，最多 500 个；与 OrganizationIds 至少传一个（Cmd=1 时）</p>
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`

	// <p>组织 ID 列表（仅 Cmd=1 时有效，Cmd=2 时不允许传入）；展开该组织下所有通道参与关联，与 ChannelIds 取并集去重</p>
	OrganizationIds []*string `json:"OrganizationIds,omitnil,omitempty" name:"OrganizationIds"`
}

func (r *BatchAssignVLPlanChannelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAssignVLPlanChannelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanId")
	delete(f, "Cmd")
	delete(f, "ChannelIds")
	delete(f, "OrganizationIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchAssignVLPlanChannelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchAssignVLPlanChannelsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchAssignVLPlanChannelsResponse struct {
	*tchttp.BaseResponse
	Response *BatchAssignVLPlanChannelsResponseParams `json:"Response"`
}

func (r *BatchAssignVLPlanChannelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchAssignVLPlanChannelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchDeleteVideoDownloadTaskRequestParams struct {
	// 本地录像下载任务 ID 列表
	DownloadTaskIds []*string `json:"DownloadTaskIds,omitnil,omitempty" name:"DownloadTaskIds"`
}

type BatchDeleteVideoDownloadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 本地录像下载任务 ID 列表
	DownloadTaskIds []*string `json:"DownloadTaskIds,omitnil,omitempty" name:"DownloadTaskIds"`
}

func (r *BatchDeleteVideoDownloadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchDeleteVideoDownloadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DownloadTaskIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchDeleteVideoDownloadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchDeleteVideoDownloadTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchDeleteVideoDownloadTaskResponse struct {
	*tchttp.BaseResponse
	Response *BatchDeleteVideoDownloadTaskResponseParams `json:"Response"`
}

func (r *BatchDeleteVideoDownloadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchDeleteVideoDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchGetVLPlanSourceFileURLRequestParams struct {
	// <p>分析结果 ID 列表，最多 200 个</p>
	VLPlanResultIds []*string `json:"VLPlanResultIds,omitnil,omitempty" name:"VLPlanResultIds"`

	// <p>URL 有效期（秒），范围 [60, 86400]，默认 600</p>
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`
}

type BatchGetVLPlanSourceFileURLRequest struct {
	*tchttp.BaseRequest
	
	// <p>分析结果 ID 列表，最多 200 个</p>
	VLPlanResultIds []*string `json:"VLPlanResultIds,omitnil,omitempty" name:"VLPlanResultIds"`

	// <p>URL 有效期（秒），范围 [60, 86400]，默认 600</p>
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`
}

func (r *BatchGetVLPlanSourceFileURLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchGetVLPlanSourceFileURLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanResultIds")
	delete(f, "Expire")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchGetVLPlanSourceFileURLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchGetVLPlanSourceFileURLResponseParams struct {
	// <p>URL 列表</p>
	Data []*VLPlanResultSnapshotImageUrlInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchGetVLPlanSourceFileURLResponse struct {
	*tchttp.BaseResponse
	Response *BatchGetVLPlanSourceFileURLResponseParams `json:"Response"`
}

func (r *BatchGetVLPlanSourceFileURLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchGetVLPlanSourceFileURLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BatchGetVideoSnapshotImageUrlData struct {
	// <p>图片Url信息</p>
	Images []*ImageUrlInfo `json:"Images,omitnil,omitempty" name:"Images"`

	// <p>图片Url有效期</p><p>单位：秒</p><p>默认值：600</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`
}

// Predefined struct for user
type BatchGetVideoSnapshotImageUrlRequestParams struct {
	// <p>图片Id</p>
	ImageIds []*string `json:"ImageIds,omitnil,omitempty" name:"ImageIds"`

	// <p>图片URL有效期，单位：秒</p><p>取值范围：[60, 86400]</p><p>默认值：600</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`
}

type BatchGetVideoSnapshotImageUrlRequest struct {
	*tchttp.BaseRequest
	
	// <p>图片Id</p>
	ImageIds []*string `json:"ImageIds,omitnil,omitempty" name:"ImageIds"`

	// <p>图片URL有效期，单位：秒</p><p>取值范围：[60, 86400]</p><p>默认值：600</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`
}

func (r *BatchGetVideoSnapshotImageUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchGetVideoSnapshotImageUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ImageIds")
	delete(f, "ImageUrlExpires")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchGetVideoSnapshotImageUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchGetVideoSnapshotImageUrlResponseParams struct {
	// <p>截图图片URL结果列表</p>
	Data *BatchGetVideoSnapshotImageUrlData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchGetVideoSnapshotImageUrlResponse struct {
	*tchttp.BaseResponse
	Response *BatchGetVideoSnapshotImageUrlResponseParams `json:"Response"`
}

func (r *BatchGetVideoSnapshotImageUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchGetVideoSnapshotImageUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BatchOperateDeviceData struct {
	// 任务 ID（用于在查询任务的子任务列表接口ListSubTasks中查询任务进度）
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type BatchOperateDeviceRequestParams struct {
	// <p>设备 ID 数组（从获取设备列表接口ListDevices中获取）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1344/95871">ListDevices</a></p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>操作命令</p><p>枚举值：</p><ul><li>enable： 启用</li><li>disable： 禁用</li><li>delete： 删除</li><li>sync： 同步设备通道</li></ul>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`
}

type BatchOperateDeviceRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备 ID 数组（从获取设备列表接口ListDevices中获取）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1344/95871">ListDevices</a></p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>操作命令</p><p>枚举值：</p><ul><li>enable： 启用</li><li>disable： 禁用</li><li>delete： 删除</li><li>sync： 同步设备通道</li></ul>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`
}

func (r *BatchOperateDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchOperateDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	delete(f, "Cmd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BatchOperateDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BatchOperateDeviceResponseParams struct {
	// <p>返回结果</p>
	Data *BatchOperateDeviceData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BatchOperateDeviceResponse struct {
	*tchttp.BaseResponse
	Response *BatchOperateDeviceResponseParams `json:"Response"`
}

func (r *BatchOperateDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BatchOperateDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BitRateInfo struct {
	// 通道Id
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 码率,单位:kbps
	Bitrate *float64 `json:"Bitrate,omitnil,omitempty" name:"Bitrate"`
}

// Predefined struct for user
type CallISAPIRequestParams struct {
	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// url 资源
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 输入参数
	InputData *string `json:"InputData,omitnil,omitempty" name:"InputData"`
}

type CallISAPIRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// url 资源
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 输入参数
	InputData *string `json:"InputData,omitnil,omitempty" name:"InputData"`
}

func (r *CallISAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CallISAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "Url")
	delete(f, "InputData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CallISAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CallISAPIResponseParams struct {
	// 返回数据
	Data *ISAPIOutputData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CallISAPIResponse struct {
	*tchttp.BaseResponse
	Response *CallISAPIResponseParams `json:"Response"`
}

func (r *CallISAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CallISAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CallbackURL struct {
	// <p>图片回调地址</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>Token</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>是否开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type ChannelAttrInfo struct {
	// 设备通道所属的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备通道所属的设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备通道名称
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`
}

type ChannelInfo struct {
	// 通道所属的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备通道ID，一个设备通道只允许被一个上云计划添加
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`
}

// Predefined struct for user
type ControlCloudRecordRequestParams struct {
	// <p>通道 ID。</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>录像会话 ID，取自 Flv 回放地址中的 session 查询参数。</p><p>参数格式：https://domain/playback/{ChannelId}/record.flv?starttime=1727164597&amp;endtime=1727164770&amp;session={SessionId}&amp;token=<strong>****</strong></p>
	Session *string `json:"Session,omitnil,omitempty" name:"Session"`

	// <p>录像控制操作。取值：play（播放）、pause（暂停）、stop（关闭）。</p>
	ControlAction *string `json:"ControlAction,omitnil,omitempty" name:"ControlAction"`

	// <p>跳转位置，单位为秒，表示相对录像开始时间的偏移量。取值范围：≥ 0；0 表示从录像开始时间播放。仅当 ControlAction 为 play 时生效，且不可与 Scale 同时传入。</p>
	Position *int64 `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>播放倍速。可选值：0.25、0.5、1、2、4、8。仅当 ControlAction 为 play 时生效，且不可与 Position 同时传入。</p>
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

type ControlCloudRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>通道 ID。</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>录像会话 ID，取自 Flv 回放地址中的 session 查询参数。</p><p>参数格式：https://domain/playback/{ChannelId}/record.flv?starttime=1727164597&amp;endtime=1727164770&amp;session={SessionId}&amp;token=<strong>****</strong></p>
	Session *string `json:"Session,omitnil,omitempty" name:"Session"`

	// <p>录像控制操作。取值：play（播放）、pause（暂停）、stop（关闭）。</p>
	ControlAction *string `json:"ControlAction,omitnil,omitempty" name:"ControlAction"`

	// <p>跳转位置，单位为秒，表示相对录像开始时间的偏移量。取值范围：≥ 0；0 表示从录像开始时间播放。仅当 ControlAction 为 play 时生效，且不可与 Scale 同时传入。</p>
	Position *int64 `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>播放倍速。可选值：0.25、0.5、1、2、4、8。仅当 ControlAction 为 play 时生效，且不可与 Position 同时传入。</p>
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

func (r *ControlCloudRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlCloudRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Session")
	delete(f, "ControlAction")
	delete(f, "Position")
	delete(f, "Scale")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlCloudRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlCloudRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlCloudRecordResponse struct {
	*tchttp.BaseResponse
	Response *ControlCloudRecordResponseParams `json:"Response"`
}

func (r *ControlCloudRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlCloudRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDevicePTZRequestParams struct {
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 命令类型（上:up,下:down,左:left,右:right
	// 上左:leftup,上右:rightup,下左:leftdown,下右:rightdown
	// 放大:zoomin,缩小:zoomout
	// 聚焦远:focusfar,聚焦近:focusnear
	// 光圈放大:irisin,光圈缩小:irisout）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 命令描述（速度值范围1-8）
	Speed *int64 `json:"Speed,omitnil,omitempty" name:"Speed"`
}

type ControlDevicePTZRequest struct {
	*tchttp.BaseRequest
	
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 命令类型（上:up,下:down,左:left,右:right
	// 上左:leftup,上右:rightup,下左:leftdown,下右:rightdown
	// 放大:zoomin,缩小:zoomout
	// 聚焦远:focusfar,聚焦近:focusnear
	// 光圈放大:irisin,光圈缩小:irisout）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 命令描述（速度值范围1-8）
	Speed *int64 `json:"Speed,omitnil,omitempty" name:"Speed"`
}

func (r *ControlDevicePTZRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDevicePTZRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Type")
	delete(f, "Speed")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlDevicePTZRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDevicePTZResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlDevicePTZResponse struct {
	*tchttp.BaseResponse
	Response *ControlDevicePTZResponseParams `json:"Response"`
}

func (r *ControlDevicePTZResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDevicePTZResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDevicePresetRequestParams struct {
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 命令（goto:预置位调用；
	// set:预置位设置；
	// del:预置位删除）
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 预置位索引（只支持1-10的索引位置，超出报错）
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

type ControlDevicePresetRequest struct {
	*tchttp.BaseRequest
	
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 命令（goto:预置位调用；
	// set:预置位设置；
	// del:预置位删除）
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 预置位索引（只支持1-10的索引位置，超出报错）
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`
}

func (r *ControlDevicePresetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDevicePresetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Cmd")
	delete(f, "Index")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlDevicePresetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDevicePresetResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlDevicePresetResponse struct {
	*tchttp.BaseResponse
	Response *ControlDevicePresetResponseParams `json:"Response"`
}

func (r *ControlDevicePresetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDevicePresetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDeviceSnapshotRequestParams struct {
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 连拍张数，可选值范围1～10
	SnapNum *int64 `json:"SnapNum,omitnil,omitempty" name:"SnapNum"`

	// 抓拍间隔时间，可选值范围1～1800
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 图片存储时间，默认 7 天，仅支持（7, 15, 30, 60, 90, 180, 365）天
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`
}

type ControlDeviceSnapshotRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 连拍张数，可选值范围1～10
	SnapNum *int64 `json:"SnapNum,omitnil,omitempty" name:"SnapNum"`

	// 抓拍间隔时间，可选值范围1～1800
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 图片存储时间，默认 7 天，仅支持（7, 15, 30, 60, 90, 180, 365）天
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`
}

func (r *ControlDeviceSnapshotRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDeviceSnapshotRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "SnapNum")
	delete(f, "Interval")
	delete(f, "Expire")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlDeviceSnapshotRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDeviceSnapshotResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlDeviceSnapshotResponse struct {
	*tchttp.BaseResponse
	Response *ControlDeviceSnapshotResponseParams `json:"Response"`
}

func (r *ControlDeviceSnapshotResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDeviceSnapshotResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ControlDeviceStreamData struct {
	// <p>flv 流地址</p>
	Flv *string `json:"Flv,omitnil,omitempty" name:"Flv"`

	// <p>hls 流地址</p>
	Hls *string `json:"Hls,omitnil,omitempty" name:"Hls"`

	// <p>rtmp 流地址</p>
	Rtmp *string `json:"Rtmp,omitnil,omitempty" name:"Rtmp"`

	// <p>fmp4地址</p>
	FMp4 *string `json:"FMp4,omitnil,omitempty" name:"FMp4"`
}

// Predefined struct for user
type ControlDeviceStreamRequestParams struct {
	// <p>通道 ID（从通道查询接口DescribeDeviceChannel中获取）</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>流类型（1:主码流；<br>2:子码流（不可以和 Resolution 同时下发））</p>
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// <p>分辨率（1:QCIF；<br>2:CIF；<br>3:4CIF；<br>4:D1；<br>5:720P；<br>6:1080P/I；<br>自定义的19201080等等（需设备支持）（不可以和 StreamType 同时下发））</p>
	Resolution *string `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// <p>是否内网</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`
}

type ControlDeviceStreamRequest struct {
	*tchttp.BaseRequest
	
	// <p>通道 ID（从通道查询接口DescribeDeviceChannel中获取）</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>流类型（1:主码流；<br>2:子码流（不可以和 Resolution 同时下发））</p>
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// <p>分辨率（1:QCIF；<br>2:CIF；<br>3:4CIF；<br>4:D1；<br>5:720P；<br>6:1080P/I；<br>自定义的19201080等等（需设备支持）（不可以和 StreamType 同时下发））</p>
	Resolution *string `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// <p>是否内网</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`
}

func (r *ControlDeviceStreamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDeviceStreamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "StreamType")
	delete(f, "Resolution")
	delete(f, "IsInternal")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlDeviceStreamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlDeviceStreamResponseParams struct {
	// <p>返回数据</p>
	Data *ControlDeviceStreamData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlDeviceStreamResponse struct {
	*tchttp.BaseResponse
	Response *ControlDeviceStreamResponseParams `json:"Response"`
}

func (r *ControlDeviceStreamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlDeviceStreamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlRecordRequestParams struct {
	// 通道ID（录像播放地址格式 https://${domain}/live/${ChannelId}@${Session}）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 录像会话 ID （ 录像播放地址格式 https://${domain}/live/${ChannelId}@${Session}）
	Session *string `json:"Session,omitnil,omitempty" name:"Session"`

	// 录像操作类型 （play:播放；pause:暂停 ；stop:关闭）
	ControlAction *string `json:"ControlAction,omitnil,omitempty" name:"ControlAction"`

	// 跳转进度 （ 参数应大于等于0，跳转到录像开始时间的相对时间（单位秒），例如0就是跳转到录像开始的时间,不可以和 Scale 参数同时出现）
	Position *int64 `json:"Position,omitnil,omitempty" name:"Position"`

	// 速度 （ 范围（0.25,0.5,1,2,4,8），不可以和 Pos 参数同时出现）
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

type ControlRecordRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID（录像播放地址格式 https://${domain}/live/${ChannelId}@${Session}）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 录像会话 ID （ 录像播放地址格式 https://${domain}/live/${ChannelId}@${Session}）
	Session *string `json:"Session,omitnil,omitempty" name:"Session"`

	// 录像操作类型 （play:播放；pause:暂停 ；stop:关闭）
	ControlAction *string `json:"ControlAction,omitnil,omitempty" name:"ControlAction"`

	// 跳转进度 （ 参数应大于等于0，跳转到录像开始时间的相对时间（单位秒），例如0就是跳转到录像开始的时间,不可以和 Scale 参数同时出现）
	Position *int64 `json:"Position,omitnil,omitempty" name:"Position"`

	// 速度 （ 范围（0.25,0.5,1,2,4,8），不可以和 Pos 参数同时出现）
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

func (r *ControlRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Session")
	delete(f, "ControlAction")
	delete(f, "Position")
	delete(f, "Scale")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlRecordResponse struct {
	*tchttp.BaseResponse
	Response *ControlRecordResponseParams `json:"Response"`
}

func (r *ControlRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlRecordTimelineRequestParams struct {
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 起始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type ControlRecordTimelineRequest struct {
	*tchttp.BaseRequest
	
	// 通道 ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 起始时间
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

func (r *ControlRecordTimelineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlRecordTimelineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Start")
	delete(f, "End")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ControlRecordTimelineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ControlRecordTimelineResponseParams struct {
	// 返回数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*Timeline `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ControlRecordTimelineResponse struct {
	*tchttp.BaseResponse
	Response *ControlRecordTimelineResponseParams `json:"Response"`
}

func (r *ControlRecordTimelineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ControlRecordTimelineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVLPlanRequestParams struct {
	// <p>计划名称，仅支持中文/英文/数字/_/-，最长 32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>关联的视觉理解模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>计划描述，最长 256 个字符</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>截图文件存储天数，范围 [7, 1080]；图片模式必填，视频模式不传</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>回调通知配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

type CreateVLPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划名称，仅支持中文/英文/数字/_/-，最长 32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>关联的视觉理解模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>计划描述，最长 256 个字符</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>截图文件存储天数，范围 [7, 1080]；图片模式必填，视频模式不传</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>回调通知配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

func (r *CreateVLPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVLPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "VLTemplateId")
	delete(f, "Describe")
	delete(f, "FileExpires")
	delete(f, "Callback")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVLPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVLPlanResponseParams struct {
	// <p>视觉理解计划信息</p>
	Data *VLPlanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVLPlanResponse struct {
	*tchttp.BaseResponse
	Response *CreateVLPlanResponseParams `json:"Response"`
}

func (r *CreateVLPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVLPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVLTemplateRequestParams struct {
	// <p>AI 模型</p><p>枚举值：</p><ul><li>ivc-vl-1.0： 视图大模型</li></ul>
	AIModel *string `json:"AIModel,omitnil,omitempty" name:"AIModel"`

	// <p>模板名称，仅支持中文/英文/数字/_/-，最长 32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>提示词，最大 2MB</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>分析模式</p><p>枚举值：</p><ul><li>image： 图片模式</li><li>video： 视频模式</li></ul>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>生效时段列表，最多 100 条</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>模板描述，最长 256 个字符</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>图片场景配置（AnalysisMode=image 时必填）</p>
	ImageConfig *ImageSceneInfo `json:"ImageConfig,omitnil,omitempty" name:"ImageConfig"`
}

type CreateVLTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>AI 模型</p><p>枚举值：</p><ul><li>ivc-vl-1.0： 视图大模型</li></ul>
	AIModel *string `json:"AIModel,omitnil,omitempty" name:"AIModel"`

	// <p>模板名称，仅支持中文/英文/数字/_/-，最长 32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>提示词，最大 2MB</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>分析模式</p><p>枚举值：</p><ul><li>image： 图片模式</li><li>video： 视频模式</li></ul>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>生效时段列表，最多 100 条</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>模板描述，最长 256 个字符</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>图片场景配置（AnalysisMode=image 时必填）</p>
	ImageConfig *ImageSceneInfo `json:"ImageConfig,omitnil,omitempty" name:"ImageConfig"`
}

func (r *CreateVLTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVLTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AIModel")
	delete(f, "Name")
	delete(f, "Prompt")
	delete(f, "AnalysisMode")
	delete(f, "Times")
	delete(f, "Describe")
	delete(f, "ImageConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVLTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVLTemplateResponseParams struct {
	// <p>视觉理解模板信息</p>
	Data *VLTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVLTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateVLTemplateResponseParams `json:"Response"`
}

func (r *CreateVLTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVLTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoDownloadTaskRequestParams struct {
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 默认1倍速，支持（1,2,4,8）倍速
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// 转码后的mp4文件过期时间（支持7,15,30,60,90,180,365）
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`

	// 下载文件格式，当前仅支持（1：mp4）
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// 完成策略（0：拉流失败但是录像不完整则认为任务失败，不生成 MP4；1：拉流失败但是录像不完整则认为任务成功，生成 mp4）
	CompletionPolicy *int64 `json:"CompletionPolicy,omitnil,omitempty" name:"CompletionPolicy"`
}

type CreateVideoDownloadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 默认1倍速，支持（1,2,4,8）倍速
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// 转码后的mp4文件过期时间（支持7,15,30,60,90,180,365）
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`

	// 下载文件格式，当前仅支持（1：mp4）
	FileType *int64 `json:"FileType,omitnil,omitempty" name:"FileType"`

	// 完成策略（0：拉流失败但是录像不完整则认为任务失败，不生成 MP4；1：拉流失败但是录像不完整则认为任务成功，生成 mp4）
	CompletionPolicy *int64 `json:"CompletionPolicy,omitnil,omitempty" name:"CompletionPolicy"`
}

func (r *CreateVideoDownloadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoDownloadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Scale")
	delete(f, "Expire")
	delete(f, "FileType")
	delete(f, "CompletionPolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVideoDownloadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoDownloadTaskResponseParams struct {
	// 下载任务返回结果
	Data *VideoDownloadTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVideoDownloadTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateVideoDownloadTaskResponseParams `json:"Response"`
}

func (r *CreateVideoDownloadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoSnapshotConfigRequestParams struct {
	// <p>截图配置名称</p><p>入参限制：中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>图片文件的热存储天数</p><p>枚举值：</p><ul><li>7： 7天</li><li>15： 15天</li><li>30： 30天</li><li>60： 60天</li><li>90： 90天</li><li>180： 180天</li><li>270： 270天</li><li>360： 360天</li><li>540： 540天</li><li>720： 720天</li><li>900： 900天</li><li>1080： 1080天</li></ul>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>截图结果回调地址</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

type CreateVideoSnapshotConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图配置名称</p><p>入参限制：中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>图片文件的热存储天数</p><p>枚举值：</p><ul><li>7： 7天</li><li>15： 15天</li><li>30： 30天</li><li>60： 60天</li><li>90： 90天</li><li>180： 180天</li><li>270： 270天</li><li>360： 360天</li><li>540： 540天</li><li>720： 720天</li><li>900： 900天</li><li>1080： 1080天</li></ul>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>截图结果回调地址</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

func (r *CreateVideoSnapshotConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoSnapshotConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "TemplateId")
	delete(f, "FileExpires")
	delete(f, "Callback")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVideoSnapshotConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoSnapshotConfigResponseParams struct {
	// <p>截图配置信息</p>
	Data *VideoSnapshotConfigInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVideoSnapshotConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateVideoSnapshotConfigResponseParams `json:"Response"`
}

func (r *CreateVideoSnapshotConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoSnapshotConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoSnapshotTemplateRequestParams struct {
	// <p>模板名称： 中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图类型： 1-实时截帧 2-低频截帧<br>注意：实时截帧在生效时段期间一直拉取实时流， 低频截帧在生效时段期间按需拉取实时流，每次拉流的最短持续时间不低于1分钟</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>截帧频率： Type = 1时，取值[5, 180]秒 Type = 2时 取值[30, 36000]秒</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>生效时段，注：数组大小不超过100个且每个时间段不低于1分钟</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>多张模式</p>
	MultiMode *MultiVideoSnapshotMode `json:"MultiMode,omitnil,omitempty" name:"MultiMode"`
}

type CreateVideoSnapshotTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板名称： 中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图类型： 1-实时截帧 2-低频截帧<br>注意：实时截帧在生效时段期间一直拉取实时流， 低频截帧在生效时段期间按需拉取实时流，每次拉流的最短持续时间不低于1分钟</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>截帧频率： Type = 1时，取值[5, 180]秒 Type = 2时 取值[30, 36000]秒</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>生效时段，注：数组大小不超过100个且每个时间段不低于1分钟</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>多张模式</p>
	MultiMode *MultiVideoSnapshotMode `json:"MultiMode,omitnil,omitempty" name:"MultiMode"`
}

func (r *CreateVideoSnapshotTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoSnapshotTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Interval")
	delete(f, "Times")
	delete(f, "MultiMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateVideoSnapshotTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateVideoSnapshotTemplateResponseParams struct {
	// <p>截图模板信息</p>
	Data *VideoSnapshotTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateVideoSnapshotTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateVideoSnapshotTemplateResponseParams `json:"Response"`
}

func (r *CreateVideoSnapshotTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateVideoSnapshotTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDomainRequestParams struct {
	// 域名 ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteDomainRequest struct {
	*tchttp.BaseRequest
	
	// 域名 ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDomainResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDomainResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDomainResponseParams `json:"Response"`
}

func (r *DeleteDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOrganizationRequestParams struct {
	// 组织ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

type DeleteOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// 组织ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

func (r *DeleteOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrganizationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOrganizationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteOrganizationResponseParams `json:"Response"`
}

func (r *DeleteOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordBackupPlanRequestParams struct {
	// 录像上云计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

type DeleteRecordBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// 录像上云计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

func (r *DeleteRecordBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordBackupPlanResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordBackupPlanResponseParams `json:"Response"`
}

func (r *DeleteRecordBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordBackupTemplateRequestParams struct {
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteRecordBackupTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteRecordBackupTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordBackupTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordBackupTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordBackupTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordBackupTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordBackupTemplateResponseParams `json:"Response"`
}

func (r *DeleteRecordBackupTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordBackupTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordPlanRequestParams struct {
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

type DeleteRecordPlanRequest struct {
	*tchttp.BaseRequest
	
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

func (r *DeleteRecordPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordPlanResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordPlanResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordPlanResponseParams `json:"Response"`
}

func (r *DeleteRecordPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordRetrieveTaskRequestParams struct {
	// 取回任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteRecordRetrieveTaskRequest struct {
	*tchttp.BaseRequest
	
	// 取回任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteRecordRetrieveTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordRetrieveTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordRetrieveTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordRetrieveTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordRetrieveTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordRetrieveTaskResponseParams `json:"Response"`
}

func (r *DeleteRecordRetrieveTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordRetrieveTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordTemplateRequestParams struct {
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteRecordTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteRecordTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRecordTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRecordTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRecordTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRecordTemplateResponseParams `json:"Response"`
}

func (r *DeleteRecordTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRecordTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTaskRequestParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeleteTaskRequest struct {
	*tchttp.BaseRequest
	
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DeleteTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTaskResponseParams `json:"Response"`
}

func (r *DeleteTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserDeviceRequestParams struct {
	// 设备ID（从获取设备列表ListDevices接口中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type DeleteUserDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID（从获取设备列表ListDevices接口中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *DeleteUserDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserDeviceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserDeviceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserDeviceResponseParams `json:"Response"`
}

func (r *DeleteUserDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVLPlanRequestParams struct {
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`
}

type DeleteVLPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`
}

func (r *DeleteVLPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVLPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVLPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVLPlanResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVLPlanResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVLPlanResponseParams `json:"Response"`
}

func (r *DeleteVLPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVLPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVLTemplateRequestParams struct {
	// <p>模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`
}

type DeleteVLTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`
}

func (r *DeleteVLTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVLTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLTemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVLTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVLTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVLTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVLTemplateResponseParams `json:"Response"`
}

func (r *DeleteVLTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVLTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVideoSnapshotConfigRequestParams struct {
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DeleteVideoSnapshotConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DeleteVideoSnapshotConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVideoSnapshotConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVideoSnapshotConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVideoSnapshotConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVideoSnapshotConfigResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVideoSnapshotConfigResponseParams `json:"Response"`
}

func (r *DeleteVideoSnapshotConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVideoSnapshotConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVideoSnapshotTemplateRequestParams struct {
	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteVideoSnapshotTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteVideoSnapshotTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVideoSnapshotTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteVideoSnapshotTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteVideoSnapshotTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteVideoSnapshotTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteVideoSnapshotTemplateResponseParams `json:"Response"`
}

func (r *DeleteVideoSnapshotTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteVideoSnapshotTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNAMERequestParams struct {
	// 服务节点 ID（从查询域名可绑定服务节点接口DescribeDomainRegion中获取）
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 域名类型，0:拉流域名 1:推流域名
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

type DescribeCNAMERequest struct {
	*tchttp.BaseRequest
	
	// 服务节点 ID（从查询域名可绑定服务节点接口DescribeDomainRegion中获取）
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 域名类型，0:拉流域名 1:推流域名
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

func (r *DescribeCNAMERequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNAMERequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "DomainType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCNAMERequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNAMEResponseParams struct {
	// CNAME 记录值
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCNAMEResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCNAMEResponseParams `json:"Response"`
}

func (r *DescribeCNAMEResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNAMEResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceAddrList struct {
	// 设备地址列表
	RemoteAddrs []*RemoteAddrInfo `json:"RemoteAddrs,omitnil,omitempty" name:"RemoteAddrs"`
}

type DescribeDeviceChannelData struct {
	// 设备 ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 通道 ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 通道编码
	ChannelCode *string `json:"ChannelCode,omitnil,omitempty" name:"ChannelCode"`

	// 通道名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 流状态（0:未传输,1:传输中）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 是否可控 Ptz（0:不可控,1:可控）
	PTZType *int64 `json:"PTZType,omitnil,omitempty" name:"PTZType"`

	// 通道厂商
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// 通道支持分辨率（分辨率列表由‘/’隔开，国标协议样例（6/3），自定义样例（12800960/640480））
	Resolution *string `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// 通道在离线状态（0:离线,1:在线）
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// 所在地域
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

// Predefined struct for user
type DescribeDeviceChannelRequestParams struct {
	// 设备ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type DescribeDeviceChannelRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *DescribeDeviceChannelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceChannelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceChannelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceChannelResponseParams struct {
	// 返回结果
	Data []*DescribeDeviceChannelData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceChannelResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceChannelResponseParams `json:"Response"`
}

func (r *DescribeDeviceChannelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceChannelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceData struct {
	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备编码（国标设备即我们为设备生成的20位国标编码，rtmp 设备为10 位设备编码）</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备接入协议，1:RTMP,2:GB</p><p>枚举值：</p><ul><li>1： RTMP</li><li>2： GB</li></ul>
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// <p>设备类型，1:IPC,2:NVR</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>设备接入服务节点id</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>设备接入服务节点名称</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>设备流传输协议，1:UDP,2:TCP</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>sip服务ID</p>
	SipId *string `json:"SipId,omitnil,omitempty" name:"SipId"`

	// <p>sip服务域</p>
	SipDomain *string `json:"SipDomain,omitnil,omitempty" name:"SipDomain"`

	// <p>sip服务IP地址</p>
	SipIp *string `json:"SipIp,omitnil,omitempty" name:"SipIp"`

	// <p>sip服务端口</p>
	SipPort *int64 `json:"SipPort,omitnil,omitempty" name:"SipPort"`

	// <p>Rtmp设备推流地址(仅rtmp设备有效)</p>
	PushStreamUrl *string `json:"PushStreamUrl,omitnil,omitempty" name:"PushStreamUrl"`

	// <p>设备状态，0:未注册,1:在线,2:离线,3:禁用</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备所属组织ID</p>
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>设备接入网关ID（已不再使用，保留用于兼容，可忽略）</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>设备所属网关名称（已不再使用，保留用于兼容，可忽略）</p>
	GatewayName *string `json:"GatewayName,omitnil,omitempty" name:"GatewayName"`

	// <p>设备网关协议名称（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolTypeName *string `json:"ProtocolTypeName,omitnil,omitempty" name:"ProtocolTypeName"`

	// <p>网关接入协议类型（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备Port（已不再使用，保留用于兼容，可忽略）</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>设备地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>设备厂商</p>
	Manufacturer *string `json:"Manufacturer,omitnil,omitempty" name:"Manufacturer"`

	// <p>音频关开（0：关闭；1：开启）关闭时丢弃音频</p>
	AudioSwitch *int64 `json:"AudioSwitch,omitnil,omitempty" name:"AudioSwitch"`

	// <p>订阅开关（0：关闭；1：开启）默认开启，开启状态下会订阅设备通道变化，仅国标NVR设备有效</p>
	SubscribeSwitch *int64 `json:"SubscribeSwitch,omitnil,omitempty" name:"SubscribeSwitch"`

	// <p>RTMP推流地址自定义appName</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>RTMP推流地址自定义streamName</p>
	StreamName *string `json:"StreamName,omitnil,omitempty" name:"StreamName"`

	// <p>是否开启静音帧（0：关闭；1 开启）</p>
	SilentFrameSwitch *int64 `json:"SilentFrameSwitch,omitnil,omitempty" name:"SilentFrameSwitch"`

	// <p>Rtmp设备安全认证推流地址(仅rtmp设备有效)</p>
	PushStreamSecureUrl *string `json:"PushStreamSecureUrl,omitnil,omitempty" name:"PushStreamSecureUrl"`

	// <p>国标SIP域名</p>
	SipFQDN *string `json:"SipFQDN,omitnil,omitempty" name:"SipFQDN"`

	// <p>国标SIP三网IP地址</p>
	SipCarrierEndpoints *SipCarrierEndpoints `json:"SipCarrierEndpoints,omitnil,omitempty" name:"SipCarrierEndpoints"`

	// <p>国标校时开关</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul><p>默认值： 1</p>
	TimeSyncSwitch *int64 `json:"TimeSyncSwitch,omitnil,omitempty" name:"TimeSyncSwitch"`
}

type DescribeDeviceListData struct {
	// 设备详情列表
	List []*DescribeDeviceData `json:"List,omitnil,omitempty" name:"List"`
}

type DescribeDevicePresetData struct {
	// 预置位索引    只支持1-10的索引
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// 预置位名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

// Predefined struct for user
type DescribeDevicePresetRequestParams struct {
	// 通道ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`
}

type DescribeDevicePresetRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID（从通道查询接口DescribeDeviceChannel中获取）
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`
}

func (r *DescribeDevicePresetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDevicePresetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDevicePresetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDevicePresetResponseParams struct {
	// 返回数据
	Data []*DescribeDevicePresetData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDevicePresetResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDevicePresetResponseParams `json:"Response"`
}

func (r *DescribeDevicePresetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDevicePresetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceRegion struct {
	// 服务节点描述
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 服务节点 ID（对应为其他接口中所需的 ClusterId）
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 地域信息
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

// Predefined struct for user
type DescribeDeviceRegionRequestParams struct {

}

type DescribeDeviceRegionRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDeviceRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceRegionResponseParams struct {
	// 返回数据
	Data []*DescribeDeviceRegion `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceRegionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceRegionResponseParams `json:"Response"`
}

func (r *DescribeDeviceRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDomainData struct {
	// 域名ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 播放域名
	PlayDomain *string `json:"PlayDomain,omitnil,omitempty" name:"PlayDomain"`

	// CNAME 记录值
	InternalDomain *string `json:"InternalDomain,omitnil,omitempty" name:"InternalDomain"`

	// 是否上传证书（0：否，1：是）
	HaveCert *int64 `json:"HaveCert,omitnil,omitempty" name:"HaveCert"`

	// 服务节点 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 服务节点名称
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 证书ID
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// 域名类型 0:拉流域名 1:推流域名
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

type DescribeDomainRegionData struct {
	// 服务节点描述
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 服务节点 ID（对应为其他接口中所需的 ClusterId）
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 地域信息
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

// Predefined struct for user
type DescribeDomainRegionRequestParams struct {

}

type DescribeDomainRegionRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDomainRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainRegionResponseParams struct {
	// 返回数据
	Data []*DescribeDomainRegionData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainRegionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainRegionResponseParams `json:"Response"`
}

func (r *DescribeDomainRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainRequestParams struct {

}

type DescribeDomainRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainResponseParams struct {
	// 返回数据
	Data []*DescribeDomainData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDomainResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDomainResponseParams `json:"Response"`
}

func (r *DescribeDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGBDeviceAddrRequestParams struct {
	// 设备ID列表
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`
}

type DescribeGBDeviceAddrRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID列表
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`
}

func (r *DescribeGBDeviceAddrRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGBDeviceAddrRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGBDeviceAddrRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGBDeviceAddrResponseParams struct {
	// 无
	Data *DescribeDeviceAddrList `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGBDeviceAddrResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGBDeviceAddrResponseParams `json:"Response"`
}

func (r *DescribeGBDeviceAddrResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGBDeviceAddrResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeOrganizationData struct {
	// 组织 ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 组织名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组织父节点 ID
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 组织层级
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 用户id
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 组织结构
	ParentIds *string `json:"ParentIds,omitnil,omitempty" name:"ParentIds"`

	// 设备总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 设备在线数量
	Online *int64 `json:"Online,omitnil,omitempty" name:"Online"`
}

// Predefined struct for user
type DescribeOrganizationRequestParams struct {

}

type DescribeOrganizationRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOrganizationResponseParams struct {
	// 返回数据
	Data []*DescribeOrganizationData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOrganizationResponseParams `json:"Response"`
}

func (r *DescribeOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRecordBackupPlanData struct {
	// 录像上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 录像上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 录像上云计划状态，1:正常使用中，0:删除中，无法使用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// 创建时间
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// 修改时间
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`
}

// Predefined struct for user
type DescribeRecordBackupPlanRequestParams struct {
	// 录像上云计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

type DescribeRecordBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// 录像上云计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

func (r *DescribeRecordBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordBackupPlanResponseParams struct {
	// 返回数据
	Data *DescribeRecordBackupPlanData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordBackupPlanResponseParams `json:"Response"`
}

func (r *DescribeRecordBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRecordBackupTemplateData struct {
	// <p>模板ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>模板名称</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>创建时间</p>
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// <p>更新时间</p>
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`

	// <p>周期偏移量，默认1，表示拉取昨天的设备录像，0表示取去今天的设备录像，3表示拉取前天的设备录像</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

// Predefined struct for user
type DescribeRecordBackupTemplateRequestParams struct {
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DescribeRecordBackupTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DescribeRecordBackupTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordBackupTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordBackupTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordBackupTemplateResponseParams struct {
	// 返回数据
	Data *DescribeRecordBackupTemplateData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordBackupTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordBackupTemplateResponseParams `json:"Response"`
}

func (r *DescribeRecordBackupTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordBackupTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRecordFileData struct {
	// 提示类型，0:时间段内无归档录像，1:时间段内有归档录像
	Tips *int64 `json:"Tips,omitnil,omitempty" name:"Tips"`

	// 存在为数组格式，不存在字段内容为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*RecordTimeLine `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type DescribeRecordFileRequestParams struct {
	// 通道所属设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 检索开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 检索结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否携带每个时间段的播放url
	WithUrl *bool `json:"WithUrl,omitnil,omitempty" name:"WithUrl"`
}

type DescribeRecordFileRequest struct {
	*tchttp.BaseRequest
	
	// 通道所属设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 检索开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 检索结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否携带每个时间段的播放url
	WithUrl *bool `json:"WithUrl,omitnil,omitempty" name:"WithUrl"`
}

func (r *DescribeRecordFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "ChannelId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "WithUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordFileResponseParams struct {
	// 返回结果
	Data *DescribeRecordFileData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordFileResponseParams `json:"Response"`
}

func (r *DescribeRecordFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordPlanRequestParams struct {
	// 实时上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

type DescribeRecordPlanRequest struct {
	*tchttp.BaseRequest
	
	// 实时上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`
}

func (r *DescribeRecordPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordPlanResponseParams struct {
	// 返回结果
	Data *RecordPlanBaseInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordPlanResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordPlanResponseParams `json:"Response"`
}

func (r *DescribeRecordPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordPlaybackUrlRequestParams struct {
	// <p>设备通道ID</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>回放开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>回放结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否获取内网地址</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`

	// <p>云录像回放时，是否需要开启时间戳矫正，主要解决时间戳反转、回退等问题导致无法播放</p>
	CorrectTimestamp *bool `json:"CorrectTimestamp,omitnil,omitempty" name:"CorrectTimestamp"`

	// <p>播放倍速，仅对 flv 地址生效。可选值：0.25、0.5、1、2、4、8。不带默认是 1 倍速</p><p>默认值：1</p>
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

type DescribeRecordPlaybackUrlRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备通道ID</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>回放开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天</p>
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>回放结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天</p>
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否获取内网地址</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`

	// <p>云录像回放时，是否需要开启时间戳矫正，主要解决时间戳反转、回退等问题导致无法播放</p>
	CorrectTimestamp *bool `json:"CorrectTimestamp,omitnil,omitempty" name:"CorrectTimestamp"`

	// <p>播放倍速，仅对 flv 地址生效。可选值：0.25、0.5、1、2、4、8。不带默认是 1 倍速</p><p>默认值：1</p>
	Scale *float64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

func (r *DescribeRecordPlaybackUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordPlaybackUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "IsInternal")
	delete(f, "CorrectTimestamp")
	delete(f, "Scale")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordPlaybackUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordPlaybackUrlResponseParams struct {
	// <p>返回结果</p>
	Data *RecordPlaybackUrl `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordPlaybackUrlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordPlaybackUrlResponseParams `json:"Response"`
}

func (r *DescribeRecordPlaybackUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordPlaybackUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRecordRetrieveTaskData struct {
	// 取回任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 取回任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 取回录像的开始时间
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 取回录像的结束时间
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 取回模式，1:极速模式，其他暂不支持
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 副本有效期
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// 任务状态，0:已取回，1:取回中，2:待取回
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 取回容量，单位MB
	Capacity *float64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 任务的设备通道id
	Channels []*RecordRetrieveTaskChannelInfo `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 任务描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 任务通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`
}

// Predefined struct for user
type DescribeRecordRetrieveTaskRequestParams struct {
	// 云录像取回任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeRecordRetrieveTaskRequest struct {
	*tchttp.BaseRequest
	
	// 云录像取回任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeRecordRetrieveTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordRetrieveTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordRetrieveTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordRetrieveTaskResponseParams struct {
	// 返回结果
	Data *DescribeRecordRetrieveTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordRetrieveTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordRetrieveTaskResponseParams `json:"Response"`
}

func (r *DescribeRecordRetrieveTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordRetrieveTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordSliceRequestParams struct {
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 检索开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 检索结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeRecordSliceRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 检索开始时间，UTC秒数，例如：1662114146，开始和结束时间段最长为一天，且不能跨天
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 检索结束时间，UTC秒数，例如：1662114246，开始和结束时间段最长为一天，且不能跨天
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeRecordSliceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordSliceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordSliceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordSliceResponseParams struct {
	// 云录像切片信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*RecordSliceInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordSliceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordSliceResponseParams `json:"Response"`
}

func (r *DescribeRecordSliceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordSliceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordTemplateRequestParams struct {
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DescribeRecordTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DescribeRecordTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRecordTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRecordTemplateResponseParams struct {
	// 返回结果
	Data *RecordTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRecordTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRecordTemplateResponseParams `json:"Response"`
}

func (r *DescribeRecordTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRecordTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeStreamAuthData struct {
	// <p>鉴权配置ID（uuid）</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开播放鉴权（1:开启,0:关闭）</p>
	PullState *int64 `json:"PullState,omitnil,omitempty" name:"PullState"`

	// <p>播放密钥（仅支持字母数字，长度0-10位）</p>
	PullSecret *string `json:"PullSecret,omitnil,omitempty" name:"PullSecret"`

	// <p>播放过期时间（单位：分钟）</p>
	PullExpired *int64 `json:"PullExpired,omitnil,omitempty" name:"PullExpired"`

	// <p>是否开启推流鉴权（1:开启,0:关闭）</p>
	PushState *int64 `json:"PushState,omitnil,omitempty" name:"PushState"`

	// <p>推流密钥（仅支持字母数字，长度0-10位）</p>
	PushSecret *string `json:"PushSecret,omitnil,omitempty" name:"PushSecret"`

	// <p>推流过期时间（单位：分钟）</p>
	PushExpired *int64 `json:"PushExpired,omitnil,omitempty" name:"PushExpired"`

	// <p>用户ID</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>不生效推流鉴权的域名 ID 列表</p>
	ExcludePushDomainIds []*string `json:"ExcludePushDomainIds,omitnil,omitempty" name:"ExcludePushDomainIds"`
}

// Predefined struct for user
type DescribeStreamAuthRequestParams struct {

}

type DescribeStreamAuthRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeStreamAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeStreamAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeStreamAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeStreamAuthResponseParams struct {
	// 返回结果
	Data *DescribeStreamAuthData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeStreamAuthResponse struct {
	*tchttp.BaseResponse
	Response *DescribeStreamAuthResponseParams `json:"Response"`
}

func (r *DescribeStreamAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeStreamAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskRequestParams struct {
	// 简单任务或复杂任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DescribeTaskRequest struct {
	*tchttp.BaseRequest
	
	// 简单任务或复杂任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *DescribeTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskResponseParams struct {
	// 任务详情
	Data *TaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTaskResponseParams `json:"Response"`
}

func (r *DescribeTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDeviceListRequestParams struct {
	// 设备Id列表
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`
}

type DescribeUserDeviceListRequest struct {
	*tchttp.BaseRequest
	
	// 设备Id列表
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`
}

func (r *DescribeUserDeviceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDeviceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserDeviceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDeviceListResponseParams struct {
	// 返回结果
	Data *DescribeDeviceListData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserDeviceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserDeviceListResponseParams `json:"Response"`
}

func (r *DescribeUserDeviceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDeviceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDeviceRequestParams struct {
	// 设备ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type DescribeUserDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *DescribeUserDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDeviceResponseParams struct {
	// 返回结果
	Data *DescribeDeviceData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserDeviceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserDeviceResponseParams `json:"Response"`
}

func (r *DescribeUserDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLPlanRequestParams struct {
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`
}

type DescribeVLPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`
}

func (r *DescribeVLPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVLPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLPlanResponseParams struct {
	// <p>视觉理解计划信息</p>
	Data *VLPlanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVLPlanResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVLPlanResponseParams `json:"Response"`
}

func (r *DescribeVLPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLPlanResultRequestParams struct {
	// <p>分析结果 ID</p>
	VLPlanResultId *string `json:"VLPlanResultId,omitnil,omitempty" name:"VLPlanResultId"`
}

type DescribeVLPlanResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>分析结果 ID</p>
	VLPlanResultId *string `json:"VLPlanResultId,omitnil,omitempty" name:"VLPlanResultId"`
}

func (r *DescribeVLPlanResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLPlanResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanResultId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVLPlanResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLPlanResultResponseParams struct {
	// <p>分析结果详情</p>
	Data *VLPlanResultDetailInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVLPlanResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVLPlanResultResponseParams `json:"Response"`
}

func (r *DescribeVLPlanResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLPlanResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLTemplateRequestParams struct {
	// <p>模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`
}

type DescribeVLTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`
}

func (r *DescribeVLTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLTemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVLTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVLTemplateResponseParams struct {
	// <p>视觉理解模板信息</p>
	Data *VLTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVLTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVLTemplateResponseParams `json:"Response"`
}

func (r *DescribeVLTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVLTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeVideoBitRateList struct {
	// 通道码率列表
	BitRates []*BitRateInfo `json:"BitRates,omitnil,omitempty" name:"BitRates"`
}

// Predefined struct for user
type DescribeVideoBitRateRequestParams struct {
	// 通道ID列表
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`
}

type DescribeVideoBitRateRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID列表
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`
}

func (r *DescribeVideoBitRateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoBitRateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVideoBitRateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoBitRateResponseParams struct {
	// 无
	Data *DescribeVideoBitRateList `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVideoBitRateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVideoBitRateResponseParams `json:"Response"`
}

func (r *DescribeVideoBitRateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoBitRateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeVideoDownloadUrlData struct {
	// 录像文件下载 URL
	// 注意：
	// URL 有效期是10分钟，过期后将拒绝访问，若需再用请重新获取 
	// 录像文件下载采用分块传输编码，响应头Transfer-Encoding:chunked 
	// 下载文件命名格式为{ChannelId}-{BeginTime}-{EndTime}.{FileType} 
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 实际下载录像的开始时间
	// 注意：当请求中指定IsRespActualTime参数为true时，才有该字段
	ActualBeginTime *string `json:"ActualBeginTime,omitnil,omitempty" name:"ActualBeginTime"`

	// 实际下载录像的结束时间
	// 注意：当请求中指定IsRespActualTime参数为true时，才有该字段
	ActualEndTime *string `json:"ActualEndTime,omitnil,omitempty" name:"ActualEndTime"`
}

// Predefined struct for user
type DescribeVideoDownloadUrlRequestParams struct {
	// 通道 ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 下载的开始时间，UTC 秒数，开始和结束时间段最长为60分钟，且不能跨天。
	// 注意：实际下载的文件时长可能会大于该时段时长，通过指定IsRespActualTime参数可以获取实际下载的开始时间和结束时间。 原因是下载是TS切片对齐的，其目的也是为了保证用户下载数据的完整性，完全包含其指定的时间段。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 下载的结束时间，UTC 秒数，开始和结束时间段最长为60分钟，且不能跨天。
	// 注意：实际下载的文件时长可能会大于该时段时长，通过指定IsRespActualTime参数可以获取实际下载的开始时间和结束时间。 原因是下载是TS切片对齐的，其目的也是为了保证用户下载数据的完整性，完全包含其指定的时间段。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 文件格式，"mp4"：mp4格式，"ts"：ts文件格式
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// 响应data中是否携带实际下载录像的开始时间与结束时间
	IsRespActualTime *bool `json:"IsRespActualTime,omitnil,omitempty" name:"IsRespActualTime"`

	// 是否返回内网下载URL，默认是false，返回公网下载URL，true则返回内网下载URL
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`

	// 设置URL的有效期, 最小值是1秒, 最大值是86400秒, 不设置的话, 默认是600秒
	Expires *int64 `json:"Expires,omitnil,omitempty" name:"Expires"`

	// 下载的MP4文件是否支持G711音频编码. 
	// 注意: 如果云端录像中的音频编码为AAC, 那么下载的MP4默认是支持AAC编码的
	// 如果云端录像中的音频编码为G711且 IsSupportG711设置为true时, 下载的MP4是支持G711音频编码
	// 如果云端录像中的音频编码为G711且 IsSupportG711设置为false时, 下载的MP4是不支持G711音频编码
	// 该参数只对FileType为mp4才有效, 不设置的话, 默认是false
	IsSupportG711 *bool `json:"IsSupportG711,omitnil,omitempty" name:"IsSupportG711"`
}

type DescribeVideoDownloadUrlRequest struct {
	*tchttp.BaseRequest
	
	// 通道 ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 下载的开始时间，UTC 秒数，开始和结束时间段最长为60分钟，且不能跨天。
	// 注意：实际下载的文件时长可能会大于该时段时长，通过指定IsRespActualTime参数可以获取实际下载的开始时间和结束时间。 原因是下载是TS切片对齐的，其目的也是为了保证用户下载数据的完整性，完全包含其指定的时间段。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 下载的结束时间，UTC 秒数，开始和结束时间段最长为60分钟，且不能跨天。
	// 注意：实际下载的文件时长可能会大于该时段时长，通过指定IsRespActualTime参数可以获取实际下载的开始时间和结束时间。 原因是下载是TS切片对齐的，其目的也是为了保证用户下载数据的完整性，完全包含其指定的时间段。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 文件格式，"mp4"：mp4格式，"ts"：ts文件格式
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// 响应data中是否携带实际下载录像的开始时间与结束时间
	IsRespActualTime *bool `json:"IsRespActualTime,omitnil,omitempty" name:"IsRespActualTime"`

	// 是否返回内网下载URL，默认是false，返回公网下载URL，true则返回内网下载URL
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`

	// 设置URL的有效期, 最小值是1秒, 最大值是86400秒, 不设置的话, 默认是600秒
	Expires *int64 `json:"Expires,omitnil,omitempty" name:"Expires"`

	// 下载的MP4文件是否支持G711音频编码. 
	// 注意: 如果云端录像中的音频编码为AAC, 那么下载的MP4默认是支持AAC编码的
	// 如果云端录像中的音频编码为G711且 IsSupportG711设置为true时, 下载的MP4是支持G711音频编码
	// 如果云端录像中的音频编码为G711且 IsSupportG711设置为false时, 下载的MP4是不支持G711音频编码
	// 该参数只对FileType为mp4才有效, 不设置的话, 默认是false
	IsSupportG711 *bool `json:"IsSupportG711,omitnil,omitempty" name:"IsSupportG711"`
}

func (r *DescribeVideoDownloadUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoDownloadUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "FileType")
	delete(f, "IsRespActualTime")
	delete(f, "IsInternal")
	delete(f, "Expires")
	delete(f, "IsSupportG711")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVideoDownloadUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoDownloadUrlResponseParams struct {
	// 返回的数据结构
	Data *DescribeVideoDownloadUrlData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVideoDownloadUrlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVideoDownloadUrlResponseParams `json:"Response"`
}

func (r *DescribeVideoDownloadUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoDownloadUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoSnapshotConfigRequestParams struct {
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DescribeVideoSnapshotConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

func (r *DescribeVideoSnapshotConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoSnapshotConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVideoSnapshotConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoSnapshotConfigResponseParams struct {
	// <p>截图配置详情结果</p>
	Data *VideoSnapshotConfigInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVideoSnapshotConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVideoSnapshotConfigResponseParams `json:"Response"`
}

func (r *DescribeVideoSnapshotConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoSnapshotConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoSnapshotTemplateRequestParams struct {
	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DescribeVideoSnapshotTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DescribeVideoSnapshotTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoSnapshotTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVideoSnapshotTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVideoSnapshotTemplateResponseParams struct {
	// <p>截图模板详情</p>
	Data *VideoSnapshotTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVideoSnapshotTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVideoSnapshotTemplateResponseParams `json:"Response"`
}

func (r *DescribeVideoSnapshotTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVideoSnapshotTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EffectiveTime struct {
	// <p>开始时间</p><p>参数格式：hh:mm:ss</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p><p>参数格式：hh:mm:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>重复周期： 1-周一 2-周二 3-周三 4-周四 5-周五 6-周六 7-周日</p><p>取值范围：[1, 7]</p>
	WeekDay *int64 `json:"WeekDay,omitnil,omitempty" name:"WeekDay"`
}

type GBDeviceSnapInfo struct {
	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 下载地址，空值表示存储图片过期
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 图片大小，单位B
	ImageSize *int64 `json:"ImageSize,omitnil,omitempty" name:"ImageSize"`

	// 文件的创建时间
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// 图片的接收时间
	ReceivedTime *string `json:"ReceivedTime,omitnil,omitempty" name:"ReceivedTime"`

	// 预览地址，空值表示存储图片过期
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`

	// 国标信令会话ID，同时对应控制设备抓拍 ( ControlDeviceSnapshot )接口返回的request_id
	SessionId *string `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

type ISAPIOutputData struct {
	// 输出参数
	OutputData *string `json:"OutputData,omitnil,omitempty" name:"OutputData"`
}

type ImageSceneInfo struct {
	// <p>截图类型</p><p>枚举值：</p><ul><li>1：实时截帧</li><li>2：低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>截帧频率</p><p>Type=1时取值[5, 180]秒，Type=2时取值[30, 36000]秒</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>多张截图模式</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MultiMode *MultiSnapshotMode `json:"MultiMode,omitnil,omitempty" name:"MultiMode"`
}

type ImageUrlInfo struct {
	// <p>图片Id</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>图片Url</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>错误信息</p><p>说明获取图片url失败的原因</p>
	ErrorMessage *string `json:"ErrorMessage,omitnil,omitempty" name:"ErrorMessage"`
}

type LifeCycleData struct {
	// 云文件热存储时长，单位天，最小1天，最大3650天
	Transition *int64 `json:"Transition,omitnil,omitempty" name:"Transition"`

	// 云文件冷存储时长， 单位天，0表示不设置，设置时最小60天，Expiration字段加Transition字段不超过3650天
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`
}

type ListDeviceInfo struct {
	// 设备 ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备编码
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// 设备状态。0:未注册，1:在线，2:离线，3:禁用
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 设备流传输协议。1:UDP,2:TCP
	TransportProtocol *uint64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// 设备名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 设备类型。1:IPC,2:NVR
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 设备密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 设备接入服务节点 ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 服务节点名称
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// 接入协议。1:RTMP,2:GB,3:GW
	AccessProtocol *uint64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// 设备所属组织 ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 通道数量
	ChannelNum *uint64 `json:"ChannelNum,omitnil,omitempty" name:"ChannelNum"`
}

// Predefined struct for user
type ListDeviceSnapshotsRequestParams struct {
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备ID（该字段暂不生效）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 查询开始时间，默认查询当天
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间，默认查询当天
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 分页页码，默认1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小，默认200，最大2000
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListDeviceSnapshotsRequest struct {
	*tchttp.BaseRequest
	
	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备ID（该字段暂不生效）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 查询开始时间，默认查询当天
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 查询结束时间，默认查询当天
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// 分页页码，默认1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小，默认200，最大2000
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListDeviceSnapshotsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListDeviceSnapshotsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "DeviceId")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListDeviceSnapshotsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListDeviceSnapshotsResponseParams struct {
	// 抓拍结果信息列表
	Data []*GBDeviceSnapInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 抓拍结果总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListDeviceSnapshotsResponse struct {
	*tchttp.BaseResponse
	Response *ListDeviceSnapshotsResponseParams `json:"Response"`
}

func (r *ListDeviceSnapshotsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListDeviceSnapshotsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListDevicesRequestParams struct {
	// 组织ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 是否获取当前层级及子层级的设备列表，默认false
	IsContainSubLevel *bool `json:"IsContainSubLevel,omitnil,omitempty" name:"IsContainSubLevel"`

	// 是否包含当前用户已关联的设备，默认false
	IsContainUser *bool `json:"IsContainUser,omitnil,omitempty" name:"IsContainUser"`

	// 设备接入协议。1:RTMP，2:GB，3:GW，4:IVCP(私有协议)
	AccessProtocol *uint64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// 设备类型。1:IPC，2:NVR
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 设备状态。0:未注册，1:在线，2:离线，3:禁用	
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 服务节点ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 模糊搜索设备的关键字
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 当前用户Uin
	CurrentUin *uint64 `json:"CurrentUin,omitnil,omitempty" name:"CurrentUin"`

	// 页码，默认为1。
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为20，单页最大10000条
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 组织ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 是否获取当前层级及子层级的设备列表，默认false
	IsContainSubLevel *bool `json:"IsContainSubLevel,omitnil,omitempty" name:"IsContainSubLevel"`

	// 是否包含当前用户已关联的设备，默认false
	IsContainUser *bool `json:"IsContainUser,omitnil,omitempty" name:"IsContainUser"`

	// 设备接入协议。1:RTMP，2:GB，3:GW，4:IVCP(私有协议)
	AccessProtocol *uint64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// 设备类型。1:IPC，2:NVR
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 设备状态。0:未注册，1:在线，2:离线，3:禁用	
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 服务节点ID
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 模糊搜索设备的关键字
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 当前用户Uin
	CurrentUin *uint64 `json:"CurrentUin,omitnil,omitempty" name:"CurrentUin"`

	// 页码，默认为1。
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为20，单页最大10000条
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrganizationId")
	delete(f, "IsContainSubLevel")
	delete(f, "IsContainUser")
	delete(f, "AccessProtocol")
	delete(f, "Type")
	delete(f, "Status")
	delete(f, "ClusterId")
	delete(f, "Keyword")
	delete(f, "CurrentUin")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListDevicesResponseParams struct {
	// 设备列表详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*ListDeviceInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 设备总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListDevicesResponse struct {
	*tchttp.BaseResponse
	Response *ListDevicesResponseParams `json:"Response"`
}

func (r *ListDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListForbidplayChannelsData struct {
	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页的设备数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 本次查询的设备通道总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 设备通道信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*ChannelAttrInfo `json:"List,omitnil,omitempty" name:"List"`
}

type ListOrganizationChannelNumbersData struct {
	// 组织下通道总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 组织下未添加到计划的通道总数
	NotInPlanCount *int64 `json:"NotInPlanCount,omitnil,omitempty" name:"NotInPlanCount"`
}

// Predefined struct for user
type ListOrganizationChannelNumbersRequestParams struct {
	// 组织ID，json数组格式，最多一次支持10个组织
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

type ListOrganizationChannelNumbersRequest struct {
	*tchttp.BaseRequest
	
	// 组织ID，json数组格式，最多一次支持10个组织
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

func (r *ListOrganizationChannelNumbersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListOrganizationChannelNumbersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrganizationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListOrganizationChannelNumbersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListOrganizationChannelNumbersResponseParams struct {
	// 返回结果
	Data *ListOrganizationChannelNumbersData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListOrganizationChannelNumbersResponse struct {
	*tchttp.BaseResponse
	Response *ListOrganizationChannelNumbersResponseParams `json:"Response"`
}

func (r *ListOrganizationChannelNumbersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListOrganizationChannelNumbersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListOrganizationChannelsData struct {
	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页的设备数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 本次查询的设备通道总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 设备通道信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*OrganizationChannelInfo `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type ListOrganizationChannelsRequestParams struct {
	// 组织ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页 
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 查询条件，则按照设备名称查询
	// 查询条件同时只有一个生效。长度不超过32字节
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 查询条件，则按照通道名称查询
	// 查询条件同时只有一个生效。长度不超过32字节
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`
}

type ListOrganizationChannelsRequest struct {
	*tchttp.BaseRequest
	
	// 组织ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页 
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 查询条件，则按照设备名称查询
	// 查询条件同时只有一个生效。长度不超过32字节
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 查询条件，则按照通道名称查询
	// 查询条件同时只有一个生效。长度不超过32字节
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`
}

func (r *ListOrganizationChannelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListOrganizationChannelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrganizationId")
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "DeviceName")
	delete(f, "ChannelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListOrganizationChannelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListOrganizationChannelsResponseParams struct {
	// 返回结果
	Data *ListOrganizationChannelsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListOrganizationChannelsResponse struct {
	*tchttp.BaseResponse
	Response *ListOrganizationChannelsResponseParams `json:"Response"`
}

func (r *ListOrganizationChannelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListOrganizationChannelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListRecordBackupPlanData struct {
	// 录像上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 录像上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 录像上云计划状态，1:正常使用中，0:删除中，无法使用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// 创建时间
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// 修改时间
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`
}

type ListRecordBackupPlanDevicesData struct {
	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页的设备数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 本次查询的设备通道总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 设备通道信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*RecordPlanChannelInfo `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type ListRecordBackupPlanDevicesRequestParams struct {
	// 录像计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 按照设备名称查询（为空时，不参考该参数）
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 按照通道名称查询（为空时，不参考该参数）
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 按照组织名称查询（为空时，不参考该参数）
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 分页页数
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`
}

type ListRecordBackupPlanDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 录像计划ID（从查询录像上云计划列表接口ListRecordBackupPlans中获取）
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 按照设备名称查询（为空时，不参考该参数）
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 按照通道名称查询（为空时，不参考该参数）
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 按照组织名称查询（为空时，不参考该参数）
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 分页页数
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`
}

func (r *ListRecordBackupPlanDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupPlanDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	delete(f, "DeviceName")
	delete(f, "ChannelName")
	delete(f, "OrganizationName")
	delete(f, "PageSize")
	delete(f, "PageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordBackupPlanDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordBackupPlanDevicesResponseParams struct {
	// 返回数据
	Data *ListRecordBackupPlanDevicesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordBackupPlanDevicesResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordBackupPlanDevicesResponseParams `json:"Response"`
}

func (r *ListRecordBackupPlanDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupPlanDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordBackupPlansRequestParams struct {

}

type ListRecordBackupPlansRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordBackupPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordBackupPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordBackupPlansResponseParams struct {
	// 返回数据
	Data []*ListRecordBackupPlanData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordBackupPlansResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordBackupPlansResponseParams `json:"Response"`
}

func (r *ListRecordBackupPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListRecordBackupTemplatesData struct {
	// <p>模板ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>模板名称</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>创建时间</p>
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// <p>更新时间</p>
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`

	// <p>周期偏移量，默认1，表示拉去昨天的，0表示拉去今天的，3表示拉去前天的</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

// Predefined struct for user
type ListRecordBackupTemplatesRequestParams struct {

}

type ListRecordBackupTemplatesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordBackupTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordBackupTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordBackupTemplatesResponseParams struct {
	// 返回数据
	Data []*ListRecordBackupTemplatesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordBackupTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordBackupTemplatesResponseParams `json:"Response"`
}

func (r *ListRecordBackupTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordBackupTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListRecordPlanChannelsData struct {
	// 用户所有计划下通道id，存在通道是为数组格式，不存在时，字段数据为空 
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*string `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type ListRecordPlanChannelsRequestParams struct {

}

type ListRecordPlanChannelsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordPlanChannelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlanChannelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordPlanChannelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordPlanChannelsResponseParams struct {
	// 返回结果
	Data *ListRecordPlanChannelsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordPlanChannelsResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordPlanChannelsResponseParams `json:"Response"`
}

func (r *ListRecordPlanChannelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlanChannelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListRecordPlanDevicesData struct {
	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 当前页的设备数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 本次查询的设备通道总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 设备通道信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	List []*RecordPlanChannelInfo `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type ListRecordPlanDevicesRequestParams struct {
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 按照设备名称查询，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 按照通道名称查询，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 按照组织名称查询|，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`
}

type ListRecordPlanDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 每页最大数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 按照设备名称查询，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 按照通道名称查询，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 按照组织名称查询|，为空时，不参考该参数
	// 通道名称、设备名称、组织名称同时只有一个有效，如果同时多个字段有值，按照通道名称、设备名称、组织名称的优先级顺序查询，如果都为空，则全量查询。长度不超过32字节
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`
}

func (r *ListRecordPlanDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlanDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "DeviceName")
	delete(f, "ChannelName")
	delete(f, "OrganizationName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordPlanDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordPlanDevicesResponseParams struct {
	// 返回结果
	Data *ListRecordPlanDevicesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordPlanDevicesResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordPlanDevicesResponseParams `json:"Response"`
}

func (r *ListRecordPlanDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlanDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordPlansRequestParams struct {

}

type ListRecordPlansRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordPlansResponseParams struct {
	// 返回结果，存在计划时，为Json数组格式，不存在计划时，字段数据为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*RecordPlanBaseInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordPlansResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordPlansResponseParams `json:"Response"`
}

func (r *ListRecordPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordRetrieveTasksRequestParams struct {

}

type ListRecordRetrieveTasksRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordRetrieveTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordRetrieveTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordRetrieveTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordRetrieveTasksResponseParams struct {
	// 返回结果
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*RecordRetrieveTaskDetailsInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordRetrieveTasksResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordRetrieveTasksResponseParams `json:"Response"`
}

func (r *ListRecordRetrieveTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordRetrieveTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordTemplatesRequestParams struct {

}

type ListRecordTemplatesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *ListRecordTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListRecordTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListRecordTemplatesResponseParams struct {
	// 返回结果，存在模板时，为Json数组格式，不存在模板时，字段数据为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*RecordTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListRecordTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *ListRecordTemplatesResponseParams `json:"Response"`
}

func (r *ListRecordTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListRecordTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSubTasksData struct {
	// 子任务列表
	List []*SubTaskData `json:"List,omitnil,omitempty" name:"List"`

	// 子任务数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type ListSubTasksRequestParams struct {
	// 复杂任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 页码，默认为1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为10
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 默认不对该字段进行筛选，否则根据任务状态进行筛选。状态码：1-NEW，2-RUNNING，3-COMPLETED，4-FAILED
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ListSubTasksRequest struct {
	*tchttp.BaseRequest
	
	// 复杂任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 页码，默认为1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为10
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 默认不对该字段进行筛选，否则根据任务状态进行筛选。状态码：1-NEW，2-RUNNING，3-COMPLETED，4-FAILED
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ListSubTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSubTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSubTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSubTasksResponseParams struct {
	// 返回数据
	Data *ListSubTasksData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSubTasksResponse struct {
	*tchttp.BaseResponse
	Response *ListSubTasksResponseParams `json:"Response"`
}

func (r *ListSubTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSubTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListTasksData struct {
	// 任务列表
	List []*TaskData `json:"List,omitnil,omitempty" name:"List"`

	// 任务数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type ListTasksRequestParams struct {
	// 页码，默认为1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为20
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 默认不根据该字段进行筛选，否则根据设备操作类型进行筛选，目前值有：BatchDeleteUserDevice，BatchDisableDevice，BatchEnableDevice，
	// BatchUpgradeDevice，
	// BatchResetDevice,
	// BatchRebootDevice,
	// BatchRefreshDeviceChannel
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// 默认不根据该字段进行筛选，否则根据任务状态进行筛选。状态码：1-未执行，2-执行中，3-完成，4-取消
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type ListTasksRequest struct {
	*tchttp.BaseRequest
	
	// 页码，默认为1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页数量，默认为20
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 默认不根据该字段进行筛选，否则根据设备操作类型进行筛选，目前值有：BatchDeleteUserDevice，BatchDisableDevice，BatchEnableDevice，
	// BatchUpgradeDevice，
	// BatchResetDevice,
	// BatchRebootDevice,
	// BatchRefreshDeviceChannel
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// 默认不根据该字段进行筛选，否则根据任务状态进行筛选。状态码：1-未执行，2-执行中，3-完成，4-取消
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *ListTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Operation")
	delete(f, "Status")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListTasksResponseParams struct {
	// 返回数据
	Data *ListTasksData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListTasksResponse struct {
	*tchttp.BaseResponse
	Response *ListTasksResponseParams `json:"Response"`
}

func (r *ListTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLPlanResultsRequestParams struct {
	// <p>开始时间戳（秒），不早于 30 天前</p>
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间戳（秒），不超过当前时间，时间范围不超过 30 天</p>
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>分析计划 ID，不传则查询所有计划的结果</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>通道 ID 列表，支持多值（英文逗号分隔），不传则查询所有通道的结果</p>
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>分析模式</p><p>枚举值：</p><ul><li>image： 图片模式</li><li>video： 视频模式</li></ul>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`
}

type ListVLPlanResultsRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间戳（秒），不早于 30 天前</p>
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间戳（秒），不超过当前时间，时间范围不超过 30 天</p>
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>分析计划 ID，不传则查询所有计划的结果</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>通道 ID 列表，支持多值（英文逗号分隔），不传则查询所有通道的结果</p>
	ChannelIds []*string `json:"ChannelIds,omitnil,omitempty" name:"ChannelIds"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>分析模式</p><p>枚举值：</p><ul><li>image： 图片模式</li><li>video： 视频模式</li></ul>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`
}

func (r *ListVLPlanResultsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLPlanResultsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Start")
	delete(f, "End")
	delete(f, "VLPlanId")
	delete(f, "ChannelIds")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "AnalysisMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVLPlanResultsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLPlanResultsResponseParams struct {
	// <p>结果列表</p>
	Data []*VLPlanResultInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVLPlanResultsResponse struct {
	*tchttp.BaseResponse
	Response *ListVLPlanResultsResponseParams `json:"Response"`
}

func (r *ListVLPlanResultsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLPlanResultsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLPlansRequestParams struct {
	// <p>计划名称，精确匹配</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListVLPlansRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划名称，精确匹配</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListVLPlansRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLPlansRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVLPlansRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLPlansResponseParams struct {
	// <p>计划列表</p>
	Data []*VLPlanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVLPlansResponse struct {
	*tchttp.BaseResponse
	Response *ListVLPlansResponseParams `json:"Response"`
}

func (r *ListVLPlansResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLPlansResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLTemplatesRequestParams struct {
	// <p>模板名称，精确匹配</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析模式过滤，image / video</p>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>截图类型过滤（仅 AnalysisMode=image 时生效）：realtime / low</p>
	CaptureType *string `json:"CaptureType,omitnil,omitempty" name:"CaptureType"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListVLTemplatesRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板名称，精确匹配</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分析模式过滤，image / video</p>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>截图类型过滤（仅 AnalysisMode=image 时生效）：realtime / low</p>
	CaptureType *string `json:"CaptureType,omitnil,omitempty" name:"CaptureType"`

	// <p>页码，默认 1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数量，默认 20，最大 200</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListVLTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "AnalysisMode")
	delete(f, "CaptureType")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVLTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVLTemplatesResponseParams struct {
	// <p>模板列表</p>
	Data []*VLTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>总数量</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVLTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *ListVLTemplatesResponseParams `json:"Response"`
}

func (r *ListVLTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVLTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListVideoDownloadTaskData struct {
	// 任务列表
	List []*VideoDownloadTask `json:"List,omitnil,omitempty" name:"List"`

	// 任务总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type ListVideoDownloadTaskRequestParams struct {
	// 设备名称，用于模糊搜索
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 通道名称，用于模糊搜索
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 任务状态（0：准备中，1：执行中，2：已完成，3：失败）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序规则（仅支持 StartTime，倒序为-StartTime）
	SortRule *string `json:"SortRule,omitnil,omitempty" name:"SortRule"`

	// 响应是否携带预览地址(0:不携带；1:携带)
	WithPreviewUrl *int64 `json:"WithPreviewUrl,omitnil,omitempty" name:"WithPreviewUrl"`

	// 分页页数
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 下载任务 ID
	DownloadTaskId *string `json:"DownloadTaskId,omitnil,omitempty" name:"DownloadTaskId"`

	// 下载地址过期时间，单位秒，最大为 1 天， 86400秒
	UrlExpires *int64 `json:"UrlExpires,omitnil,omitempty" name:"UrlExpires"`

	// 任务日期，默认当天
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

type ListVideoDownloadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 设备名称，用于模糊搜索
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 通道名称，用于模糊搜索
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 任务状态（0：准备中，1：执行中，2：已完成，3：失败）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序规则（仅支持 StartTime，倒序为-StartTime）
	SortRule *string `json:"SortRule,omitnil,omitempty" name:"SortRule"`

	// 响应是否携带预览地址(0:不携带；1:携带)
	WithPreviewUrl *int64 `json:"WithPreviewUrl,omitnil,omitempty" name:"WithPreviewUrl"`

	// 分页页数
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 分页大小
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 下载任务 ID
	DownloadTaskId *string `json:"DownloadTaskId,omitnil,omitempty" name:"DownloadTaskId"`

	// 下载地址过期时间，单位秒，最大为 1 天， 86400秒
	UrlExpires *int64 `json:"UrlExpires,omitnil,omitempty" name:"UrlExpires"`

	// 任务日期，默认当天
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`
}

func (r *ListVideoDownloadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoDownloadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "ChannelName")
	delete(f, "Status")
	delete(f, "SortRule")
	delete(f, "WithPreviewUrl")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "DownloadTaskId")
	delete(f, "UrlExpires")
	delete(f, "Date")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVideoDownloadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVideoDownloadTaskResponseParams struct {
	// 本地录像下载任务列表
	Data *ListVideoDownloadTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVideoDownloadTaskResponse struct {
	*tchttp.BaseResponse
	Response *ListVideoDownloadTaskResponseParams `json:"Response"`
}

func (r *ListVideoDownloadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListVideoSnapshotResultData struct {
	// <p>截图信息列表</p>
	List []*VideoSnapshotInfo `json:"List,omitnil,omitempty" name:"List"`

	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

// Predefined struct for user
type ListVideoSnapshotResultRequestParams struct {
	// <p>开始时间</p><p>单位：秒</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>通道Id</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>图片URL有效期，单位：秒</p><p>取值范围：[60, 86400]</p><p>默认值：600</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`

	// <p>页码</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListVideoSnapshotResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间</p><p>单位：秒</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>通道Id</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>图片URL有效期，单位：秒</p><p>取值范围：[60, 86400]</p><p>默认值：600</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`

	// <p>页码</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p><p>取值范围：[1, 200]</p><p>默认值：20</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListVideoSnapshotResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoSnapshotResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "ConfigId")
	delete(f, "ChannelId")
	delete(f, "Type")
	delete(f, "ImageUrlExpires")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVideoSnapshotResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVideoSnapshotResultResponseParams struct {
	// <p>截图结果列表</p>
	Data *ListVideoSnapshotResultData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVideoSnapshotResultResponse struct {
	*tchttp.BaseResponse
	Response *ListVideoSnapshotResultResponseParams `json:"Response"`
}

func (r *ListVideoSnapshotResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoSnapshotResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListVideoSnapshotTemplateData struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>排序参数</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序顺序</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>截图模板列表</p>
	List []*VideoSnapshotTemplateInfo `json:"List,omitnil,omitempty" name:"List"`
}

// Predefined struct for user
type ListVideoSnapshotTemplateRequestParams struct {
	// <p>模板名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>排序参数</p><p>默认值：update_time</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序顺序</p><p>枚举值：</p><ul><li>desc： 降序</li><li>asc： 生序</li></ul><p>默认值：desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>页码</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p><p>默认值：20</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type ListVideoSnapshotTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>模板名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>排序参数</p><p>默认值：update_time</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序顺序</p><p>枚举值：</p><ul><li>desc： 降序</li><li>asc： 生序</li></ul><p>默认值：desc</p>
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`

	// <p>页码</p><p>默认值：1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页数目</p><p>默认值：20</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *ListVideoSnapshotTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoSnapshotTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Sort")
	delete(f, "Order")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListVideoSnapshotTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListVideoSnapshotTemplateResponseParams struct {
	// <p>截图模板结果列表</p>
	Data *ListVideoSnapshotTemplateData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListVideoSnapshotTemplateResponse struct {
	*tchttp.BaseResponse
	Response *ListVideoSnapshotTemplateResponseParams `json:"Response"`
}

func (r *ListVideoSnapshotTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListVideoSnapshotTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVLPlanRequestParams struct {
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>新计划名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>新计划描述</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>新关联视觉理解模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>新存储天数，范围 [7, 1080]，0 表示不修改</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>新回调配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

type ModifyVLPlanRequest struct {
	*tchttp.BaseRequest
	
	// <p>计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>新计划名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>新计划描述</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>新关联视觉理解模板 ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>新存储天数，范围 [7, 1080]，0 表示不修改</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>新回调配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

func (r *ModifyVLPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVLPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VLPlanId")
	delete(f, "Name")
	delete(f, "Describe")
	delete(f, "VLTemplateId")
	delete(f, "FileExpires")
	delete(f, "Callback")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyVLPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVLPlanResponseParams struct {
	// <p>视觉理解计划信息</p>
	Data *VLPlanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyVLPlanResponse struct {
	*tchttp.BaseResponse
	Response *ModifyVLPlanResponseParams `json:"Response"`
}

func (r *ModifyVLPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVLPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVideoSnapshotConfigRequestParams struct {
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>截图配置名称</p><p>入参限制：中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>图片文件的热存储天数</p><p>枚举值：</p><ul><li>7： 7天</li><li>15： 15天</li><li>30： 30天</li><li>60： 60天</li><li>90： 90天</li><li>180： 180天</li><li>270： 270天</li><li>360： 360天</li><li>540： 540天</li><li>720： 720天</li><li>900： 900天</li><li>1080： 1080天</li></ul>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>回调配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

type ModifyVideoSnapshotConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>截图配置名称</p><p>入参限制：中文、英文、数字、“-”、“_” 长度不超过128个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>图片文件的热存储天数</p><p>枚举值：</p><ul><li>7： 7天</li><li>15： 15天</li><li>30： 30天</li><li>60： 60天</li><li>90： 90天</li><li>180： 180天</li><li>270： 270天</li><li>360： 360天</li><li>540： 540天</li><li>720： 720天</li><li>900： 900天</li><li>1080： 1080天</li></ul>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>回调配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`
}

func (r *ModifyVideoSnapshotConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVideoSnapshotConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConfigId")
	delete(f, "Name")
	delete(f, "TemplateId")
	delete(f, "FileExpires")
	delete(f, "Callback")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyVideoSnapshotConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVideoSnapshotConfigResponseParams struct {
	// <p>截图配置信息</p>
	Data *VideoSnapshotConfigInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyVideoSnapshotConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyVideoSnapshotConfigResponseParams `json:"Response"`
}

func (r *ModifyVideoSnapshotConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVideoSnapshotConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MultiSnapshotMode struct {
	// <p>是否启用多张模式</p><p>false时为单张模式，忽略Interval、Total参数</p><p>默认值：false</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>截帧间隔</p><p>取值范围：[10, 600]</p><p>单位：秒</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>截帧张数</p><p>取值范围：[1, 10]</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`
}

type MultiVideoSnapshotMode struct {
	// <p>是否启用多张模式， false时，为单张模式，忽略Interval、Total参数</p><p>默认值：false</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>截帧间隔</p><p>取值范围：[10, 600]</p><p>单位：秒</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>截帧张数</p><p>取值范围：[1, 10]</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`
}

type OrganizationChannelInfo struct {
	// 设备通道所属的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备通道所属的设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备通道名称
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 该通道是否在上云计划中，如果是，则不能在添加到其他上云计划|true：在上云计划中，false：不在上云计划中
	InPlan *bool `json:"InPlan,omitnil,omitempty" name:"InPlan"`
}

type PlayRecordData struct {
	// <p>flv录像播放地址</p>
	Flv *string `json:"Flv,omitnil,omitempty" name:"Flv"`

	// <p>fmp4录像播放地址</p>
	FMp4 *string `json:"FMp4,omitnil,omitempty" name:"FMp4"`
}

// Predefined struct for user
type PlayRecordRequestParams struct {
	// <p>通道 ID（从查询通道DescribeDeviceChannel接口中获取）</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>起始时间</p>
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间</p>
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>流类型（1:主码流；2:子码流（不可以和 Resolution 同时下发））</p>
	StreamType *int64 `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// <p>分辨率（1:QCIF；2:CIF； 3:4CIF； 4:D1； 5:720P； 6:1080P/I； 自定义的19201080等等（需设备支持）（不可以和 StreamType 同时下发））</p>
	Resolution *string `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// <p>是否内网</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`
}

type PlayRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>通道 ID（从查询通道DescribeDeviceChannel接口中获取）</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>起始时间</p>
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间</p>
	End *int64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>流类型（1:主码流；2:子码流（不可以和 Resolution 同时下发））</p>
	StreamType *int64 `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// <p>分辨率（1:QCIF；2:CIF； 3:4CIF； 4:D1； 5:720P； 6:1080P/I； 自定义的19201080等等（需设备支持）（不可以和 StreamType 同时下发））</p>
	Resolution *string `json:"Resolution,omitnil,omitempty" name:"Resolution"`

	// <p>是否内网</p>
	IsInternal *bool `json:"IsInternal,omitnil,omitempty" name:"IsInternal"`
}

func (r *PlayRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PlayRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ChannelId")
	delete(f, "Start")
	delete(f, "End")
	delete(f, "StreamType")
	delete(f, "Resolution")
	delete(f, "IsInternal")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PlayRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PlayRecordResponseParams struct {
	// <p>返回结果</p>
	Data *PlayRecordData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PlayRecordResponse struct {
	*tchttp.BaseResponse
	Response *PlayRecordResponseParams `json:"Response"`
}

func (r *PlayRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PlayRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryForbidPlayChannelListRequestParams struct {
	// 子用户uin，也可以是主用户的uin
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 每页最大数量，最大为200，超过按照200返回
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`
}

type QueryForbidPlayChannelListRequest struct {
	*tchttp.BaseRequest
	
	// 子用户uin，也可以是主用户的uin
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 每页最大数量，最大为200，超过按照200返回
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 第几页
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`
}

func (r *QueryForbidPlayChannelListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryForbidPlayChannelListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserId")
	delete(f, "PageSize")
	delete(f, "PageNumber")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryForbidPlayChannelListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryForbidPlayChannelListResponseParams struct {
	// 返回结果
	Data *ListForbidplayChannelsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryForbidPlayChannelListResponse struct {
	*tchttp.BaseResponse
	Response *QueryForbidPlayChannelListResponseParams `json:"Response"`
}

func (r *QueryForbidPlayChannelListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryForbidPlayChannelListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RecordPlanBaseInfo struct {
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 码流类型，default:设备默认码流类型，main:主码流，sub:子码流，其他根据设备能力集自定义
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 录像计划状态，1:正常使用中，0:删除中，无法使用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 通道总数
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// 录像补录模式（0:不启用，1:启用）
	RepairMode *int64 `json:"RepairMode,omitnil,omitempty" name:"RepairMode"`
}

type RecordPlanChannelInfo struct {
	// 设备通道所属的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备通道所属的设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备通道名称
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 所属组织名称
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`

	// 通道所属设备的接入协议类型
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`
}

type RecordPlanOptData struct {
	// 上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 码流类型，default:设备默认码流类型，main:主码流，sub:子码流，其他根据设备能力集自定义
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// 录像补录模式（0:不启用，1:启用）
	RepairMode *int64 `json:"RepairMode,omitnil,omitempty" name:"RepairMode"`
}

type RecordPlaybackUrl struct {
	// <p>hls回放url</p>
	Hls *string `json:"Hls,omitnil,omitempty" name:"Hls"`

	// <p>flv播放地址</p>
	Flv *string `json:"Flv,omitnil,omitempty" name:"Flv"`
}

type RecordRetrieveTaskChannelInfo struct {
	// 设备通道所属的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备通道所属的设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 设备通道名称 
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// 任务状态，0:已取回，1:取回中，2:待取回, 3:无归档录像
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type RecordRetrieveTaskDetailsInfo struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务名称
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// 取回录像的开始时间 
	StartTime *uint64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 取回录像的结束时间
	EndTime *uint64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 取回模式，1:极速模式，其他暂不支持
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 副本有效期
	Expiration *int64 `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// 任务状态， 0:已取回，1:取回中，2:待取回
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 取回容量，单位MB
	Capacity *int64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// 任务描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 任务通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`
}

type RecordSliceInfo struct {
	// 计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 录像切片开始和结束时间列表
	List []*RecordTimeLine `json:"List,omitnil,omitempty" name:"List"`
}

type RecordTemplateInfo struct {
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 模板名称
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 上云时间段，按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`
}

type RecordTemplateTimeSections struct {
	// 周日期，取值范围1～7（对应周一～周日
	DayOfWeek *int64 `json:"DayOfWeek,omitnil,omitempty" name:"DayOfWeek"`

	// 开始时间，格式：HH:MM:SS，范围：[00:00:00～23:59:59]
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，格式：HH:MM:SS，范围：[00:00:00～23:59:59] 
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type RecordTimeLine struct {
	// <p>时间片段开始时间，UTC秒数，例如：1662114146</p>
	Begin *uint64 `json:"Begin,omitnil,omitempty" name:"Begin"`

	// <p>时间片段结束时间，UTC秒数，例如：1662114146</p>
	End *uint64 `json:"End,omitnil,omitempty" name:"End"`

	// <p>对应时间片段的hls播放url</p>
	HlsUrl *string `json:"HlsUrl,omitnil,omitempty" name:"HlsUrl"`

	// <p>对应时间片段的flv播放url</p>
	FlvUrl *string `json:"FlvUrl,omitnil,omitempty" name:"FlvUrl"`
}

// Predefined struct for user
type RefreshDeviceChannelRequestParams struct {
	// 设备 ID（从获取设备列表ListDevices接口中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type RefreshDeviceChannelRequest struct {
	*tchttp.BaseRequest
	
	// 设备 ID（从获取设备列表ListDevices接口中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *RefreshDeviceChannelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefreshDeviceChannelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RefreshDeviceChannelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RefreshDeviceChannelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RefreshDeviceChannelResponse struct {
	*tchttp.BaseResponse
	Response *RefreshDeviceChannelResponseParams `json:"Response"`
}

func (r *RefreshDeviceChannelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefreshDeviceChannelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoteAddrInfo struct {
	// 设备Id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// IP地址
	Addr *string `json:"Addr,omitnil,omitempty" name:"Addr"`
}

// Predefined struct for user
type SetForbidPlayChannelsRequestParams struct {
	// 要禁播的通道参数，一次最多可以设置200个通道
	Channels []*SetForbidplayChannelParam `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 用户uin，可以是子用户的也可以是主用户的uin
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type SetForbidPlayChannelsRequest struct {
	*tchttp.BaseRequest
	
	// 要禁播的通道参数，一次最多可以设置200个通道
	Channels []*SetForbidplayChannelParam `json:"Channels,omitnil,omitempty" name:"Channels"`

	// 用户uin，可以是子用户的也可以是主用户的uin
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

func (r *SetForbidPlayChannelsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetForbidPlayChannelsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Channels")
	delete(f, "UserId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SetForbidPlayChannelsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetForbidPlayChannelsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SetForbidPlayChannelsResponse struct {
	*tchttp.BaseResponse
	Response *SetForbidPlayChannelsResponseParams `json:"Response"`
}

func (r *SetForbidPlayChannelsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetForbidPlayChannelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetForbidplayChannelParam struct {
	// 通道Id
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 是否禁止通道播流
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type SipCarrierEndpoints struct {
	// <p>电信IP</p>
	CT *string `json:"CT,omitnil,omitempty" name:"CT"`

	// <p>联通IP</p>
	CU *string `json:"CU,omitnil,omitempty" name:"CU"`

	// <p>移动IP</p>
	CMCC *string `json:"CMCC,omitnil,omitempty" name:"CMCC"`

	// <p>腾讯网络IP</p>
	BGP *string `json:"BGP,omitnil,omitempty" name:"BGP"`

	// <p>中小运营商IP</p>
	CAP *string `json:"CAP,omitnil,omitempty" name:"CAP"`
}

type SubTaskData struct {
	// 子任务ID
	SubTaskId *string `json:"SubTaskId,omitnil,omitempty" name:"SubTaskId"`

	// 任务状态1:NEW,2:RUNNING,3:COMPLETED ,4:FAILED
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务失败原因
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`

	// 任务进度
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 操作类型
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 操作类型中文描述
	ActionZhDesc *string `json:"ActionZhDesc,omitnil,omitempty" name:"ActionZhDesc"`

	// 资源ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 启动任务时间
	StartedAt *string `json:"StartedAt,omitnil,omitempty" name:"StartedAt"`

	// 创建任务时间
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// 更新任务时间
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// 任务运行时间，单位ms
	Runtime *int64 `json:"Runtime,omitnil,omitempty" name:"Runtime"`

	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// 通道名称
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`
}

type TaskData struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 任务状态1:NEW,2:RUNNING,3:COMPLETED ,4:FAILED
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 失败原因
	FailReason *string `json:"FailReason,omitnil,omitempty" name:"FailReason"`

	// 进度（0-1）
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 任务操作类型，批量任务类型以Batch开头
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 操作类型中文描述
	ActionZhDesc *string `json:"ActionZhDesc,omitnil,omitempty" name:"ActionZhDesc"`

	// 任务类型 1.简单 2.复杂 3.子任务
	TaskType *int64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// 任务资源id（复杂任务该字段无效）
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 总任务数（仅复杂任务有效）
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 成功任务数（仅复杂任务有效）
	SuccessCount *int64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// 失败任务数（仅复杂任务有效）
	FailCount *int64 `json:"FailCount,omitnil,omitempty" name:"FailCount"`

	// 运行任务数（仅复杂任务有效）
	RunningCount *int64 `json:"RunningCount,omitnil,omitempty" name:"RunningCount"`

	// 启动任务时间
	StartedAt *string `json:"StartedAt,omitnil,omitempty" name:"StartedAt"`

	// 创建任务时间
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// 更新任务时间
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// 任务运行时间，单位ms
	Runtime *int64 `json:"Runtime,omitnil,omitempty" name:"Runtime"`

	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 通道ID
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	//  通道名称
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`
}

type Timeline struct {
	// 分片起始时间
	Begin *int64 `json:"Begin,omitnil,omitempty" name:"Begin"`

	// 分片结束时间
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type UpdateDeviceData struct {
	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备编码（国标设备即我们为设备生成的20位国标编码，rtmp 设备为10 位设备编码）</p>
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备接入协议，1:RTMP,2:GB</p><p>枚举值：</p><ul><li>1： RTMP</li><li>2： GB</li></ul>
	AccessProtocol *int64 `json:"AccessProtocol,omitnil,omitempty" name:"AccessProtocol"`

	// <p>设备类型，1:IPC,2:NVR</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>设备接入服务节点ID</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>设备接入服务节点名称</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>设备流传输协议，1:UDP,2:TCP</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备状态，0:未注册,1:在线,2:离线,3:禁用</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备所属组织ID</p>
	OrganizationId *int64 `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>设备接入网关ID（已不再使用，保留用于兼容，可忽略）</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关接入协议类型（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>设备接入IP</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备Port</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>用户Id</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`
}

// Predefined struct for user
type UpdateDeviceOrganizationRequestParams struct {
	// 设备 ID 数组（从获取设备列表接口ListDevices中获取）
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// 组织 ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

type UpdateDeviceOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// 设备 ID 数组（从获取设备列表接口ListDevices中获取）
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// 组织 ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

func (r *UpdateDeviceOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	delete(f, "OrganizationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDeviceOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDeviceOrganizationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDeviceOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDeviceOrganizationResponseParams `json:"Response"`
}

func (r *UpdateDeviceOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDeviceStatusRequestParams struct {
	// 设备 ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 禁用启用状态码（2：启用，3:禁用）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type UpdateDeviceStatusRequest struct {
	*tchttp.BaseRequest
	
	// 设备 ID（从获取设备列表接口ListDevices中获取）
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 禁用启用状态码（2：启用，3:禁用）
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *UpdateDeviceStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDeviceStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDeviceStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDeviceStatusResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDeviceStatusResponseParams `json:"Response"`
}

func (r *UpdateDeviceStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateOrgData struct {
	// 组织 ID
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 组织名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组织父节点 ID
	ParentId *string `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 组织层级
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 用户ID
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 组织结构
	ParentIds *string `json:"ParentIds,omitnil,omitempty" name:"ParentIds"`

	// 设备总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 设备在线数量
	Online *int64 `json:"Online,omitnil,omitempty" name:"Online"`
}

// Predefined struct for user
type UpdateOrganizationRequestParams struct {
	// 组织ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 组织名称，支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过64位，且组织名称不能重复
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type UpdateOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// 组织ID（从查询组织接口DescribeOrganization中获取）
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 组织名称，支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过64位，且组织名称不能重复
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *UpdateOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrganizationId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateOrganizationResponseParams struct {
	// 返回结果
	Data *UpdateOrgData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *UpdateOrganizationResponseParams `json:"Response"`
}

func (r *UpdateOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRecordBackupPlanData struct {
	// 录像上云计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 录像上云计划名称
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录像上云模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像上云计划描述
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 云文件生命周期
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 录像上云计划状态，1:正常使用中，0:删除中，无法使用
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 通道数量
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// 创建时间
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// 修改时间
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`
}

type UpdateRecordBackupPlanModify struct {
	// 录像上云计划名称（仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复，不修改名称时，不需要该字段）
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 录制模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取，不修改模板ID时，不需要该字段）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 录像上云计划描述（仅支持中文、英文、数字、_、-，长度不超过128个字符， 不修改描述时，不需要该字段）
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 生命周期（录像文件生命周期设置，管理文件冷、热存储的时间，不修改生命周期时，不需要该字段）
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 要新增的设备通道（Json数组，没有新增时，不需要该字段，一次添加通道总数不超过5000个，包括组织目录下的通道数量）
	Add []*ChannelInfo `json:"Add,omitnil,omitempty" name:"Add"`

	// 要删除的设备通道（Json数组，内容为要删除的设备通道id，没有删除设备通道时，不需要该字段）
	Del []*string `json:"Del,omitnil,omitempty" name:"Del"`

	// 添加组织目录下所有设备通道（Json数组，可以为空，并且通道总数量不超过5000个（包括Add字段通道数量））
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`
}

// Predefined struct for user
type UpdateRecordBackupPlanRequestParams struct {
	// 计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 修改的内容
	Mod *UpdateRecordBackupPlanModify `json:"Mod,omitnil,omitempty" name:"Mod"`
}

type UpdateRecordBackupPlanRequest struct {
	*tchttp.BaseRequest
	
	// 计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 修改的内容
	Mod *UpdateRecordBackupPlanModify `json:"Mod,omitnil,omitempty" name:"Mod"`
}

func (r *UpdateRecordBackupPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordBackupPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	delete(f, "Mod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRecordBackupPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRecordBackupPlanResponseParams struct {
	// 返回数据
	Data *UpdateRecordBackupPlanData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRecordBackupPlanResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRecordBackupPlanResponseParams `json:"Response"`
}

func (r *UpdateRecordBackupPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordBackupPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRecordBackupTemplateData struct {
	// <p>模板ID</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>模板名称</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// <p>录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）</p>
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// <p>上云倍速（支持1，2，4倍速）</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>创建时间</p>
	CreateAt *string `json:"CreateAt,omitnil,omitempty" name:"CreateAt"`

	// <p>更新时间</p>
	UpdateAt *string `json:"UpdateAt,omitnil,omitempty" name:"UpdateAt"`

	// <p>周期偏移量，默认1，表示拉取昨天的设备录像，0表示取去今天的设备录像，3表示拉取前天的设备录像</p>
	DayOffset *int64 `json:"DayOffset,omitnil,omitempty" name:"DayOffset"`
}

type UpdateRecordBackupTemplateModify struct {
	// 模板名称（不修改名称时，不需要带该字段）
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 上云时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`

	// 录像时间段（按周进行设置，支持一天设置多个时间段，每个时间段不小于10分钟）
	DevTimeSections []*RecordTemplateTimeSections `json:"DevTimeSections,omitnil,omitempty" name:"DevTimeSections"`

	// 上云倍速（支持1，2，4倍速）
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`
}

// Predefined struct for user
type UpdateRecordBackupTemplateRequestParams struct {
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 修改录像上云模板数据
	Mod *UpdateRecordBackupTemplateModify `json:"Mod,omitnil,omitempty" name:"Mod"`
}

type UpdateRecordBackupTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID（从查询录像上云模板列表接口ListRecordBackupTemplates中获取）
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 修改录像上云模板数据
	Mod *UpdateRecordBackupTemplateModify `json:"Mod,omitnil,omitempty" name:"Mod"`
}

func (r *UpdateRecordBackupTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordBackupTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	delete(f, "Mod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRecordBackupTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRecordBackupTemplateResponseParams struct {
	// 返回数据
	Data *UpdateRecordBackupTemplateData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRecordBackupTemplateResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRecordBackupTemplateResponseParams `json:"Response"`
}

func (r *UpdateRecordBackupTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordBackupTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRecordPlanData struct {
	// 上云计划名称，仅支持中文、英文、数字、_、-，长度不超过32个字符，计划名称全局唯一，不能为空，不能重复，不修改名称时，不需要该字段
	PlanName *string `json:"PlanName,omitnil,omitempty" name:"PlanName"`

	// 上云模板ID，不修改模板ID时，不需要该字段
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 上云计划描述，仅支持中文、英文、数字、_、-，长度不超过128个字符， 不修改描述时，不需要该字段
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// 码流类型，default:不指定码流类型，以设备默认推送类型为主， main:主码流，sub:子码流，其他根据设备能力集自定义，长度不能超过32个字节
	StreamType *string `json:"StreamType,omitnil,omitempty" name:"StreamType"`

	// 生命周期，文件生命周期设置，管理文件冷、热存储的时间，不修改生命周期时，不需要该字段
	LifeCycle *LifeCycleData `json:"LifeCycle,omitnil,omitempty" name:"LifeCycle"`

	// 要新增的设备通道,Json数组，没有新增时，不需要该字段，一次添加通道总数不超过5000个，包括组织目录下的通道数量
	Add []*ChannelInfo `json:"Add,omitnil,omitempty" name:"Add"`

	// 要删除的设备通道，Json数组，内容为要删除的设备通道id，没有删除设备通道时，不需要该字段
	Del []*string `json:"Del,omitnil,omitempty" name:"Del"`

	// 组织目录ID，添加组织目录下所有设备通道，Json数组，可以为空，并且通道总数量不超过5000个（包括Add字段通道数量）
	OrganizationId []*string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// 录像补录模式（0:不启用，1:启用）
	RepairMode *int64 `json:"RepairMode,omitnil,omitempty" name:"RepairMode"`
}

// Predefined struct for user
type UpdateRecordPlanRequestParams struct {
	// 计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 修改计划的内容
	Mod *UpdateRecordPlanData `json:"Mod,omitnil,omitempty" name:"Mod"`
}

type UpdateRecordPlanRequest struct {
	*tchttp.BaseRequest
	
	// 计划ID
	PlanId *string `json:"PlanId,omitnil,omitempty" name:"PlanId"`

	// 修改计划的内容
	Mod *UpdateRecordPlanData `json:"Mod,omitnil,omitempty" name:"Mod"`
}

func (r *UpdateRecordPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlanId")
	delete(f, "Mod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRecordPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRecordPlanResponseParams struct {
	// 返回结果
	Data *RecordPlanOptData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRecordPlanResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRecordPlanResponseParams `json:"Response"`
}

func (r *UpdateRecordPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRecordTemplateData struct {
	// 模板名称， 不修改名称时，不需要带该字段
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 上云时间段，不修改名称时，不需要带该字段
	TimeSections []*RecordTemplateTimeSections `json:"TimeSections,omitnil,omitempty" name:"TimeSections"`
}

// Predefined struct for user
type UpdateRecordTemplateRequestParams struct {
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 修改内容
	Mod *UpdateRecordTemplateData `json:"Mod,omitnil,omitempty" name:"Mod"`
}

type UpdateRecordTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板ID
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 修改内容
	Mod *UpdateRecordTemplateData `json:"Mod,omitnil,omitempty" name:"Mod"`
}

func (r *UpdateRecordTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateId")
	delete(f, "Mod")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRecordTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRecordTemplateResponseParams struct {
	// 返回结果
	Data *RecordTemplateInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRecordTemplateResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRecordTemplateResponseParams `json:"Response"`
}

func (r *UpdateRecordTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRecordTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUserDeviceRequestParams struct {
	// <p>设备ID（从获取设备列表接口ListDevices中获取）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1344/95871">ListDevices</a></p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备名称（仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过128位）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备流传输协议，仅国标设备有效，填0则不做更改（1:UDP,2:TCP）</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码（仅国标设备支持，长度不超过 64 位）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述（长度不超过128位）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备Port（已不再使用，保留用于兼容，可忽略）</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>网关设备接入协议（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>音频关开（0：关闭；1：开启）默认开启，关闭时丢弃音频</p>
	AudioSwitch *int64 `json:"AudioSwitch,omitnil,omitempty" name:"AudioSwitch"`

	// <p>订阅开关（0：关闭；1：开启）默认开启，开启状态下会订阅设备通道变化，仅国标NVR设备有效</p>
	SubscribeSwitch *int64 `json:"SubscribeSwitch,omitnil,omitempty" name:"SubscribeSwitch"`

	// <p>是否开启静音帧（0：关闭；1 开启）</p>
	SilentFrameSwitch *int64 `json:"SilentFrameSwitch,omitnil,omitempty" name:"SilentFrameSwitch"`

	// <p>时钟同步开关（仅国标设备生效）</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul><p>默认值： 1</p>
	TimeSyncSwitch *int64 `json:"TimeSyncSwitch,omitnil,omitempty" name:"TimeSyncSwitch"`
}

type UpdateUserDeviceRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID（从获取设备列表接口ListDevices中获取）</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/1344/95871">ListDevices</a></p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备名称（仅支持中文、英文、数字、空格、中英文括号、_、-, 长度不超过128位）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备流传输协议，仅国标设备有效，填0则不做更改（1:UDP,2:TCP）</p>
	TransportProtocol *int64 `json:"TransportProtocol,omitnil,omitempty" name:"TransportProtocol"`

	// <p>设备密码（仅国标设备支持，长度不超过 64 位）</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>设备描述（长度不超过128位）</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>设备接入IP（已不再使用，保留用于兼容，可忽略）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>设备Port（已不再使用，保留用于兼容，可忽略）</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>设备用户名（已不再使用，保留用于兼容，可忽略）</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>网关设备接入协议（已不再使用，保留用于兼容，可忽略）</p>
	ProtocolType *int64 `json:"ProtocolType,omitnil,omitempty" name:"ProtocolType"`

	// <p>音频关开（0：关闭；1：开启）默认开启，关闭时丢弃音频</p>
	AudioSwitch *int64 `json:"AudioSwitch,omitnil,omitempty" name:"AudioSwitch"`

	// <p>订阅开关（0：关闭；1：开启）默认开启，开启状态下会订阅设备通道变化，仅国标NVR设备有效</p>
	SubscribeSwitch *int64 `json:"SubscribeSwitch,omitnil,omitempty" name:"SubscribeSwitch"`

	// <p>是否开启静音帧（0：关闭；1 开启）</p>
	SilentFrameSwitch *int64 `json:"SilentFrameSwitch,omitnil,omitempty" name:"SilentFrameSwitch"`

	// <p>时钟同步开关（仅国标设备生效）</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul><p>默认值： 1</p>
	TimeSyncSwitch *int64 `json:"TimeSyncSwitch,omitnil,omitempty" name:"TimeSyncSwitch"`
}

func (r *UpdateUserDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUserDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "Name")
	delete(f, "TransportProtocol")
	delete(f, "Password")
	delete(f, "Description")
	delete(f, "Ip")
	delete(f, "Port")
	delete(f, "Username")
	delete(f, "ProtocolType")
	delete(f, "AudioSwitch")
	delete(f, "SubscribeSwitch")
	delete(f, "SilentFrameSwitch")
	delete(f, "TimeSyncSwitch")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateUserDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUserDeviceResponseParams struct {
	// <p>返回数据</p>
	Data *UpdateDeviceData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateUserDeviceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateUserDeviceResponseParams `json:"Response"`
}

func (r *UpdateUserDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUserDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VLPlanInfo struct {
	// <p>计划ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>计划名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>计划描述</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>视觉理解模板ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>回调通知配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`

	// <p>文件过期时间（秒）</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>计划包含的通道数量</p>
	ChannelCount *int64 `json:"ChannelCount,omitnil,omitempty" name:"ChannelCount"`

	// <p>创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>最近一次更新时间</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type VLPlanResultDetailInfo struct {
	// <p>分析结果 ID</p>
	VLPlanResultId *string `json:"VLPlanResultId,omitnil,omitempty" name:"VLPlanResultId"`

	// <p>媒体类型，当前固定为 image</p>
	MediaType *string `json:"MediaType,omitnil,omitempty" name:"MediaType"`

	// <p>所属分析计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>计划名称</p>
	VLPlanName *string `json:"VLPlanName,omitnil,omitempty" name:"VLPlanName"`

	// <p>通道 ID</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>通道名称</p>
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// <p>设备 ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>所属组织 ID</p>
	OrganizationId *string `json:"OrganizationId,omitnil,omitempty" name:"OrganizationId"`

	// <p>所属组织名称</p>
	OrganizationName *string `json:"OrganizationName,omitnil,omitempty" name:"OrganizationName"`

	// <p>分析时间戳（秒）</p>
	VLResultTimestamp *int64 `json:"VLResultTimestamp,omitnil,omitempty" name:"VLResultTimestamp"`

	// <p>图片模式截图时间戳（秒）</p>
	SnapshotTimestamp *int64 `json:"SnapshotTimestamp,omitnil,omitempty" name:"SnapshotTimestamp"`

	// <p>视频片段开始时间戳（秒）</p>
	VideoStartTimestamp *int64 `json:"VideoStartTimestamp,omitnil,omitempty" name:"VideoStartTimestamp"`

	// <p>视频片段结束时间戳（秒）</p>
	VideoEndTimestamp *int64 `json:"VideoEndTimestamp,omitnil,omitempty" name:"VideoEndTimestamp"`

	// <p>视频模式计费帧数</p>
	BilledFrameCount *int64 `json:"BilledFrameCount,omitnil,omitempty" name:"BilledFrameCount"`

	// <p>AI 分析结果内容（JSON 字符串）</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>截图临时下载 URL（有效期 300 秒）</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>截图 URL 有效期（秒）</p>
	ImageUrlExpire *int64 `json:"ImageUrlExpire,omitnil,omitempty" name:"ImageUrlExpire"`

	// <p>创建时间，格式 2006-01-02 15:04:05</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间，格式 2006-01-02 15:04:05</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type VLPlanResultInfo struct {
	// <p>分析结果 ID</p>
	VLPlanResultId *string `json:"VLPlanResultId,omitnil,omitempty" name:"VLPlanResultId"`

	// <p>所属分析计划 ID</p>
	VLPlanId *string `json:"VLPlanId,omitnil,omitempty" name:"VLPlanId"`

	// <p>计划名称</p>
	VLPlanName *string `json:"VLPlanName,omitnil,omitempty" name:"VLPlanName"`

	// <p>通道 ID</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>通道名称</p>
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// <p>分析模式：image=图片模式，video=视频模式（预留）</p>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>分析时间戳（秒）</p>
	VLResultTimestamp *int64 `json:"VLResultTimestamp,omitnil,omitempty" name:"VLResultTimestamp"`

	// <p>截图时间戳</p>
	SnapshotTimestamp *int64 `json:"SnapshotTimestamp,omitnil,omitempty" name:"SnapshotTimestamp"`

	// <p>视频开始时间戳</p>
	VideoStartTimestamp *int64 `json:"VideoStartTimestamp,omitnil,omitempty" name:"VideoStartTimestamp"`

	// <p>视频结束时间戳</p>
	VideoEndTimestamp *int64 `json:"VideoEndTimestamp,omitnil,omitempty" name:"VideoEndTimestamp"`

	// <p>视频模式计费帧数</p>
	BilledFrameCount *int64 `json:"BilledFrameCount,omitnil,omitempty" name:"BilledFrameCount"`

	// <p>AI 分析结果内容（JSON 字符串）</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>创建时间，格式 2006-01-02 15:04:05</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>更新时间，格式 2006-01-02 15:04:05</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type VLPlanResultSnapshotImageUrlInfo struct {
	// <p>分析结果 ID</p>
	VLPlanResultId *string `json:"VLPlanResultId,omitnil,omitempty" name:"VLPlanResultId"`

	// <p>源素材下载 URL（失败时为空）</p>
	SourceFileURL *string `json:"SourceFileURL,omitnil,omitempty" name:"SourceFileURL"`

	// <p>URL 有效期（秒，失败时为 0）</p>
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`

	// <p>错误信息（失败时有值）</p>
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

type VLTemplateInfo struct {
	// <p>模板ID</p>
	VLTemplateId *string `json:"VLTemplateId,omitnil,omitempty" name:"VLTemplateId"`

	// <p>AI 模型</p><p>枚举值：</p><ul><li>IVC-G： 视图默认大模型</li></ul>
	AIModel *string `json:"AIModel,omitnil,omitempty" name:"AIModel"`

	// <p>AI场景名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>AI场景描述</p>
	Describe *string `json:"Describe,omitnil,omitempty" name:"Describe"`

	// <p>提示词</p>
	Prompt *string `json:"Prompt,omitnil,omitempty" name:"Prompt"`

	// <p>分析模式</p><p>枚举值：</p><ul><li>image： 图片模式</li><li>video： 视频模式</li></ul>
	AnalysisMode *string `json:"AnalysisMode,omitnil,omitempty" name:"AnalysisMode"`

	// <p>图片场景配置</p>
	ImageConfig *ImageSceneInfo `json:"ImageConfig,omitnil,omitempty" name:"ImageConfig"`

	// <p>生效时段列表</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>最近一次更新时间</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>是否关联到视觉理解计划</p>
	IsUsed *bool `json:"IsUsed,omitnil,omitempty" name:"IsUsed"`

	// <p>视频场景配置</p>
	VideoConfig *VideoSceneInfo `json:"VideoConfig,omitnil,omitempty" name:"VideoConfig"`
}

type VideoDownloadTask struct {
	// <p>下载任务 ID</p>
	DownloadTaskId *string `json:"DownloadTaskId,omitnil,omitempty" name:"DownloadTaskId"`

	// <p>通道 ID</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>通道名称</p>
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// <p>通道编码</p>
	ChannelCode *string `json:"ChannelCode,omitnil,omitempty" name:"ChannelCode"`

	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>设备编码</p>
	DeviceCode *string `json:"DeviceCode,omitnil,omitempty" name:"DeviceCode"`

	// <p>任务状态（0：未执行；1：执行中；2 任务完成；<br>3：任务失败）</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>下载录像时间段</p>
	VideoTimeSection *string `json:"VideoTimeSection,omitnil,omitempty" name:"VideoTimeSection"`

	// <p>倍速</p>
	Scale *int64 `json:"Scale,omitnil,omitempty" name:"Scale"`

	// <p>下载时长</p><p>单位：秒</p>
	DownloadTime *int64 `json:"DownloadTime,omitnil,omitempty" name:"DownloadTime"`

	// <p>录像大小</p><p>单位：字节（Byte）</p>
	VideoSize *int64 `json:"VideoSize,omitnil,omitempty" name:"VideoSize"`

	// <p>任务开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>文件下载地址</p>
	FileDownloadUrl *string `json:"FileDownloadUrl,omitnil,omitempty" name:"FileDownloadUrl"`

	// <p>失败原因</p>
	FailedReason *string `json:"FailedReason,omitnil,omitempty" name:"FailedReason"`

	// <p>生命周期规则，热存天数</p>
	Expire *int64 `json:"Expire,omitnil,omitempty" name:"Expire"`

	// <p>mp4预览地址</p>
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`
}

type VideoDownloadTaskData struct {
	// 下载任务ID
	DownloadTaskId *string `json:"DownloadTaskId,omitnil,omitempty" name:"DownloadTaskId"`
}

type VideoSceneInfo struct {
	// <p>分析周期（秒）：每隔多少秒从云端录像中截取一个视频片段进行分析。例如 Interval=3600、Duration=600，表示每隔1小时 取一个 10 分钟的视频片段进行分析。需满足 Duration ≤ Interval，否则相邻片段将重叠。取值范围［5,86400］。</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>分析片段时长（秒）：每次分析截取的视频片段长度，即单次分析覆盖的视频时长。取值范围［5,12800］。</p>
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>抽帧率（FPS）：在片段内每隔1/Fps 秒截取一帧进行分析。取值越大，分析越精细，单次分析的帧数越多。默认值1，取值范围［0.1,1</p>
	Fps *float64 `json:"Fps,omitnil,omitempty" name:"Fps"`
}

type VideoSnapshotConfigInfo struct {
	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>截图配置名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>截图模板名称</p>
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>图片存储天数</p><p>单位：天</p>
	FileExpires *int64 `json:"FileExpires,omitnil,omitempty" name:"FileExpires"`

	// <p>回调配置</p>
	Callback *CallbackURL `json:"Callback,omitnil,omitempty" name:"Callback"`

	// <p>截图配置关联的通道数</p>
	RelatedChannelCount *int64 `json:"RelatedChannelCount,omitnil,omitempty" name:"RelatedChannelCount"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近一次更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type VideoSnapshotInfo struct {
	// <p>图片Id</p>
	ImageId *string `json:"ImageId,omitnil,omitempty" name:"ImageId"`

	// <p>截图配置Id</p>
	ConfigId *string `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>截图配置名称</p>
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// <p>通道Id</p>
	ChannelId *string `json:"ChannelId,omitnil,omitempty" name:"ChannelId"`

	// <p>通道名称</p>
	ChannelName *string `json:"ChannelName,omitnil,omitempty" name:"ChannelName"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>图片Url</p>
	ImageUrl *string `json:"ImageUrl,omitnil,omitempty" name:"ImageUrl"`

	// <p>图片Url有效期</p>
	ImageUrlExpires *int64 `json:"ImageUrlExpires,omitnil,omitempty" name:"ImageUrlExpires"`

	// <p>截图时间点</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>图片大小</p><p>单位：字节</p>
	FileSize *int64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`
}

type VideoSnapshotTemplateInfo struct {
	// <p>截图模板Id</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>截图模板名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>截图类型</p><p>枚举值：</p><ul><li>1： 实时截帧</li><li>2： 低频截帧</li></ul>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>截帧频率</p>
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>多张模式</p>
	MultiMode *MultiVideoSnapshotMode `json:"MultiMode,omitnil,omitempty" name:"MultiMode"`

	// <p>生效时段</p>
	Times []*EffectiveTime `json:"Times,omitnil,omitempty" name:"Times"`

	// <p>模板关联的配置数</p>
	RelatedConfigCount *int64 `json:"RelatedConfigCount,omitnil,omitempty" name:"RelatedConfigCount"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最近一次更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}