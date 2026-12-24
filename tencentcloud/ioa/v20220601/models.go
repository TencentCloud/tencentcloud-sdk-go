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

package v20220601

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AccountUserIdItem struct {
	// <p>Comment: 账号所在目录ID(MenuId)，与accounts表menu_id一致，用于同一登录账号在不同目录下去重;Required:true</p>
	MenuId *uint64 `json:"MenuId,omitnil,omitempty" name:"MenuId"`

	// <p>Comment: 登录账号(UserId)，对应DescribeLocalAccount -&gt; UserId;Required:true</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AggrCategorySoftDetailRow struct {
	// <p>软件列表行序号（从 0 开始递增）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *int64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>软件名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>盗版风险</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyRisk *int64 `json:"PiracyRisk,omitnil,omitempty" name:"PiracyRisk"`

	// <p>系统平台</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>企业名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CorpName *string `json:"CorpName,omitnil,omitempty" name:"CorpName"`

	// <p>安装设备数量(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstalledDeviceNum *int64 `json:"InstalledDeviceNum,omitnil,omitempty" name:"InstalledDeviceNum"`

	// <p>盗版安装设备数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyInstalledDeviceNum *int64 `json:"PiracyInstalledDeviceNum,omitnil,omitempty" name:"PiracyInstalledDeviceNum"`

	// <p>已安装用户数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstalledUserNum *int64 `json:"InstalledUserNum,omitnil,omitempty" name:"InstalledUserNum"`

	// <p>盗版软件用户数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyInstalledUserNum *int64 `json:"PiracyInstalledUserNum,omitnil,omitempty" name:"PiracyInstalledUserNum"`

	// <p>授权总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthNum *int64 `json:"AuthNum,omitnil,omitempty" name:"AuthNum"`

	// <p>正版率</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GenuineRate *float64 `json:"GenuineRate,omitnil,omitempty" name:"GenuineRate"`

	// <p>有新版本可升级的设备数量</p>
	UpgradableDeviceNum *int64 `json:"UpgradableDeviceNum,omitnil,omitempty" name:"UpgradableDeviceNum"`

	// <p>有新版本可升级的设备数量（下线废弃）</p>
	UpgradeDeviceNum *int64 `json:"UpgradeDeviceNum,omitnil,omitempty" name:"UpgradeDeviceNum"`
}

type AggrSoftDeviceRow struct {
	// <p>终端名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>最近登录账号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastLoginAccount *string `json:"LastLoginAccount,omitnil,omitempty" name:"LastLoginAccount"`

	// <p>终端用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceUserName *string `json:"DeviceUserName,omitnil,omitempty" name:"DeviceUserName"`

	// <p>软件版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>是否盗版</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyRisk *int64 `json:"PiracyRisk,omitnil,omitempty" name:"PiracyRisk"`

	// <p>盗版原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyReason *string `json:"PiracyReason,omitnil,omitempty" name:"PiracyReason"`

	// <p>安装时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstallTime *string `json:"InstallTime,omitnil,omitempty" name:"InstallTime"`

	// <p>用户目录</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserPath *string `json:"UserPath,omitnil,omitempty" name:"UserPath"`

	// <p>所在分组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserGroup *string `json:"UserGroup,omitnil,omitempty" name:"UserGroup"`

	// <p>IP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IP *string `json:"IP,omitnil,omitempty" name:"IP"`

	// <p>MAC</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MAC *string `json:"MAC,omitnil,omitempty" name:"MAC"`

	// <p>使用时长</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UseTime *int64 `json:"UseTime,omitnil,omitempty" name:"UseTime"`

	// <p>设备ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeviceId *int64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>软件全名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FullSoftName *string `json:"FullSoftName,omitnil,omitempty" name:"FullSoftName"`

	// <p>数据ID（唯一）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>该终端此款软件可升级到的目标版本号</p>
	NewVersion *string `json:"NewVersion,omitnil,omitempty" name:"NewVersion"`

	// <p>该软件对应运营配置的可升级id</p>
	UpgradeSoftId *int64 `json:"UpgradeSoftId,omitnil,omitempty" name:"UpgradeSoftId"`

	// <p>终端备注名</p>
	RemarkName *string `json:"RemarkName,omitnil,omitempty" name:"RemarkName"`

	// <p>软件id</p>
	SoftwareId *int64 `json:"SoftwareId,omitnil,omitempty" name:"SoftwareId"`

	// <p>0:win 2:mac</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>所有权</p>
	AssetType *string `json:"AssetType,omitnil,omitempty" name:"AssetType"`
}

// Predefined struct for user
type BindBusinessResourceConnectorGroupRequestParams struct {
	// <p>要绑定连接器的业务资源id，创建时候响应会返回，修改调用端自己获取传递</p>
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>业务资源要绑定的连接器 ID，可通过查询连接器分组列表接口获取，或在控制台查看</p>
	ConnectorGroupId *string `json:"ConnectorGroupId,omitnil,omitempty" name:"ConnectorGroupId"`
}

type BindBusinessResourceConnectorGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>要绑定连接器的业务资源id，创建时候响应会返回，修改调用端自己获取传递</p>
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>业务资源要绑定的连接器 ID，可通过查询连接器分组列表接口获取，或在控制台查看</p>
	ConnectorGroupId *string `json:"ConnectorGroupId,omitnil,omitempty" name:"ConnectorGroupId"`
}

func (r *BindBusinessResourceConnectorGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindBusinessResourceConnectorGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	delete(f, "ConnectorGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindBusinessResourceConnectorGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindBusinessResourceConnectorGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindBusinessResourceConnectorGroupResponse struct {
	*tchttp.BaseResponse
	Response *BindBusinessResourceConnectorGroupResponseParams `json:"Response"`
}

func (r *BindBusinessResourceConnectorGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindBusinessResourceConnectorGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BindVirtualAccountData struct {
	// <p>绑定失败明细（含失败原因）</p>
	FailItems []*BindVirtualAccountResultData `json:"FailItems,omitnil,omitempty" name:"FailItems"`

	// <p>绑定成功明细（含幂等场景：已存在绑定的账号也归入成功）</p>
	SuccessItems []*BindVirtualAccountResultData `json:"SuccessItems,omitnil,omitempty" name:"SuccessItems"`
}

type BindVirtualAccountResultData struct {
	// <p>账号Id（通过AccountIdList传入时回显）</p>
	AccountId *int64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`

	// <p>目录ID（通过AccountUserList传入时回显，否则为0）</p>
	MenuId *uint64 `json:"MenuId,omitnil,omitempty" name:"MenuId"`

	// <p>失败原因，仅失败项有值：ACCOUNT_NOT_FOUND / ACCOUNT_NOT_IN_GROUP / DB_ERROR</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// <p>登录账号（通过AccountUserList传入时回显，否则为空）</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

// Predefined struct for user
type BindVirtualAccountsRequestParams struct {
	// <p>Comment: 虚拟组id;Required:true</p>
	VirtualGroupId *int64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>Comment: 要绑定的账户Id集合，这里的Id指的是DescribeLocalAccountsData结构体里返回的Id;Required:true</p>
	AccountIdList []*int64 `json:"AccountIdList,omitnil,omitempty" name:"AccountIdList"`

	// <p>Comment: 要绑定的账户(目录MenuId+登录账号UserId)集合，与AccountIdList二选一或并用，查不到的账号会被跳过;Required:false</p>
	AccountUserList []*AccountUserIdItem `json:"AccountUserList,omitnil,omitempty" name:"AccountUserList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

type BindVirtualAccountsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Comment: 虚拟组id;Required:true</p>
	VirtualGroupId *int64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>Comment: 要绑定的账户Id集合，这里的Id指的是DescribeLocalAccountsData结构体里返回的Id;Required:true</p>
	AccountIdList []*int64 `json:"AccountIdList,omitnil,omitempty" name:"AccountIdList"`

	// <p>Comment: 要绑定的账户(目录MenuId+登录账号UserId)集合，与AccountIdList二选一或并用，查不到的账号会被跳过;Required:false</p>
	AccountUserList []*AccountUserIdItem `json:"AccountUserList,omitnil,omitempty" name:"AccountUserList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

func (r *BindVirtualAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindVirtualAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VirtualGroupId")
	delete(f, "AccountIdList")
	delete(f, "AccountUserList")
	delete(f, "DomainInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindVirtualAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindVirtualAccountsResponseParams struct {
	// <p>业务响应数据</p>
	Data *BindVirtualAccountData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindVirtualAccountsResponse struct {
	*tchttp.BaseResponse
	Response *BindVirtualAccountsResponseParams `json:"Response"`
}

func (r *BindVirtualAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindVirtualAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ComplexRule struct {
	// 简单规则表达式
	SimpleRules []*SimpleRule `json:"SimpleRules,omitnil,omitempty" name:"SimpleRules"`

	// 表达式间逻辑关系
	Relation *string `json:"Relation,omitnil,omitempty" name:"Relation"`
}

type Condition struct {
	// Filters 条件过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// FilterGroups 条件过滤组
	FilterGroups []*FilterGroup `json:"FilterGroups,omitnil,omitempty" name:"FilterGroups"`

	// Sort 排序字段
	Sort *Sort `json:"Sort,omitnil,omitempty" name:"Sort"`

	// PageSize 每页获取数(只支持32位)
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// PageNum 获取第几页(只支持32位)
	PageNum *int64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`

	// 复杂查询规则条件查询项（支持任意层级AND/OR组合）
	// 注意：此字段可能返回 null，表示取不到有效值。
	RulePayload *RulePayload `json:"RulePayload,omitnil,omitempty" name:"RulePayload"`

	// 规则模式：0-使用旧的FilterGroups，1-使用新的RulePayload
	// 注意：此字段可能返回 null，表示取不到有效值。
	RulePayloadMode *int64 `json:"RulePayloadMode,omitnil,omitempty" name:"RulePayloadMode"`
}

type CreateBusinessResourceData struct {
	// 创建成功的业务资源数据id
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

// Predefined struct for user
type CreateBusinessResourceRequestParams struct {
	// <p>业务资源所在的模块id，没有资源模块先创建资源模块(只支持32位)</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>业务资源优先级 1-65535(只支持32位)</p>
	Levels *int64 `json:"Levels,omitnil,omitempty" name:"Levels"`

	// <p>业务资源协议类型, 1:UDP, 2:TCP, 3:所有协议(只支持32位)</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>业务资源地址(ip、域名、ip段)</p>
	ServiceAddress *string `json:"ServiceAddress,omitnil,omitempty" name:"ServiceAddress"`

	// <p>业务资源名称，同一个资源模块下面不可重复</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务资源端口 all,1-65535</p>
	ServicePort *string `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>业务资源类型:ip,domain,ip_section，对应ip、域名、ip段</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>连通性检查测试间隔数值，最小为1，默认1(只支持32位)</p>
	ConnectivityCheckInterval *int64 `json:"ConnectivityCheckInterval,omitnil,omitempty" name:"ConnectivityCheckInterval"`

	// <p>连通性检查测试间隔单位 minutes/hours/days，默认hours</p>
	ConnectivityCheckIntervalUnit *string `json:"ConnectivityCheckIntervalUnit,omitnil,omitempty" name:"ConnectivityCheckIntervalUnit"`

	// <p>连通性检查开关，0-关闭 1-开启，默认1(只支持32位)</p>
	ConnectivityCheckSwitch *int64 `json:"ConnectivityCheckSwitch,omitnil,omitempty" name:"ConnectivityCheckSwitch"`

	// <p>资源描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否走代理,该参数不传，默认为0, 2：内外网直连，1：内网直连， 0：不启用代理配置(只支持32位)</p>
	DirectConn *int64 `json:"DirectConn,omitnil,omitempty" name:"DirectConn"`

	// <p>证书Id</p>
	SSLCertId *string `json:"SSLCertId,omitnil,omitempty" name:"SSLCertId"`

	// <p>资源网络类型：1-内网资源 2-外网资源，默认1</p>
	ServiceNetwork *int64 `json:"ServiceNetwork,omitnil,omitempty" name:"ServiceNetwork"`

	// <p>URL审计证书ID列表，多个用分号分隔</p>
	URLAuditId *string `json:"URLAuditId,omitnil,omitempty" name:"URLAuditId"`

	// <p>URL审计开关：0-关闭 1-开启，默认0</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul>
	URLAuditState *int64 `json:"URLAuditState,omitnil,omitempty" name:"URLAuditState"`

	// <p>URL审计路径，多个用分号分隔</p>
	URLPath *string `json:"URLPath,omitnil,omitempty" name:"URLPath"`

	// <p>是否启用L3网络：1-不启用 2-启用，默认1</p>
	WireGuardTunnel *int64 `json:"WireGuardTunnel,omitnil,omitempty" name:"WireGuardTunnel"`
}

type CreateBusinessResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务资源所在的模块id，没有资源模块先创建资源模块(只支持32位)</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>业务资源优先级 1-65535(只支持32位)</p>
	Levels *int64 `json:"Levels,omitnil,omitempty" name:"Levels"`

	// <p>业务资源协议类型, 1:UDP, 2:TCP, 3:所有协议(只支持32位)</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>业务资源地址(ip、域名、ip段)</p>
	ServiceAddress *string `json:"ServiceAddress,omitnil,omitempty" name:"ServiceAddress"`

	// <p>业务资源名称，同一个资源模块下面不可重复</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务资源端口 all,1-65535</p>
	ServicePort *string `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>业务资源类型:ip,domain,ip_section，对应ip、域名、ip段</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>连通性检查测试间隔数值，最小为1，默认1(只支持32位)</p>
	ConnectivityCheckInterval *int64 `json:"ConnectivityCheckInterval,omitnil,omitempty" name:"ConnectivityCheckInterval"`

	// <p>连通性检查测试间隔单位 minutes/hours/days，默认hours</p>
	ConnectivityCheckIntervalUnit *string `json:"ConnectivityCheckIntervalUnit,omitnil,omitempty" name:"ConnectivityCheckIntervalUnit"`

	// <p>连通性检查开关，0-关闭 1-开启，默认1(只支持32位)</p>
	ConnectivityCheckSwitch *int64 `json:"ConnectivityCheckSwitch,omitnil,omitempty" name:"ConnectivityCheckSwitch"`

	// <p>资源描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否走代理,该参数不传，默认为0, 2：内外网直连，1：内网直连， 0：不启用代理配置(只支持32位)</p>
	DirectConn *int64 `json:"DirectConn,omitnil,omitempty" name:"DirectConn"`

	// <p>证书Id</p>
	SSLCertId *string `json:"SSLCertId,omitnil,omitempty" name:"SSLCertId"`

	// <p>资源网络类型：1-内网资源 2-外网资源，默认1</p>
	ServiceNetwork *int64 `json:"ServiceNetwork,omitnil,omitempty" name:"ServiceNetwork"`

	// <p>URL审计证书ID列表，多个用分号分隔</p>
	URLAuditId *string `json:"URLAuditId,omitnil,omitempty" name:"URLAuditId"`

	// <p>URL审计开关：0-关闭 1-开启，默认0</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul>
	URLAuditState *int64 `json:"URLAuditState,omitnil,omitempty" name:"URLAuditState"`

	// <p>URL审计路径，多个用分号分隔</p>
	URLPath *string `json:"URLPath,omitnil,omitempty" name:"URLPath"`

	// <p>是否启用L3网络：1-不启用 2-启用，默认1</p>
	WireGuardTunnel *int64 `json:"WireGuardTunnel,omitnil,omitempty" name:"WireGuardTunnel"`
}

func (r *CreateBusinessResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBusinessResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AreaId")
	delete(f, "Levels")
	delete(f, "Protocol")
	delete(f, "ServiceAddress")
	delete(f, "ServiceName")
	delete(f, "ServicePort")
	delete(f, "ServiceType")
	delete(f, "ConnectivityCheckInterval")
	delete(f, "ConnectivityCheckIntervalUnit")
	delete(f, "ConnectivityCheckSwitch")
	delete(f, "Description")
	delete(f, "DirectConn")
	delete(f, "SSLCertId")
	delete(f, "ServiceNetwork")
	delete(f, "URLAuditId")
	delete(f, "URLAuditState")
	delete(f, "URLPath")
	delete(f, "WireGuardTunnel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBusinessResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBusinessResourceResponseParams struct {
	// <p>创建业务资源响应的数据</p>
	Data *CreateBusinessResourceData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBusinessResourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateBusinessResourceResponseParams `json:"Response"`
}

func (r *CreateBusinessResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBusinessResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCompanyDirectoryConfigRequestParams struct {
	// <p>企业目录类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>企业目录名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置是通过 SM2 加密再 Hex 之后的数据</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否开启定时同步</p>
	SyncEnable *bool `json:"SyncEnable,omitnil,omitempty" name:"SyncEnable"`

	// <p>定时同步的策略，枚举值：支持每4小时（4hours）/每日定时（daily）/每周定时（weekly）</p>
	SyncPolicy *string `json:"SyncPolicy,omitnil,omitempty" name:"SyncPolicy"`

	// <p>JSON 字符串，针对不同类型的同步策略，提取对应不同的值</p>
	SyncPolicyParams *string `json:"SyncPolicyParams,omitnil,omitempty" name:"SyncPolicyParams"`

	// <p>是否同步创建认证源</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>是否在登录页展示</p>
	DisplayOnLoginPage *bool `json:"DisplayOnLoginPage,omitnil,omitempty" name:"DisplayOnLoginPage"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>使用场景：API 创建，快速上手，普通配置等</p>
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// <p>名称多语言</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

type CreateCompanyDirectoryConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>企业目录类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>企业目录名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置是通过 SM2 加密再 Hex 之后的数据</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否开启定时同步</p>
	SyncEnable *bool `json:"SyncEnable,omitnil,omitempty" name:"SyncEnable"`

	// <p>定时同步的策略，枚举值：支持每4小时（4hours）/每日定时（daily）/每周定时（weekly）</p>
	SyncPolicy *string `json:"SyncPolicy,omitnil,omitempty" name:"SyncPolicy"`

	// <p>JSON 字符串，针对不同类型的同步策略，提取对应不同的值</p>
	SyncPolicyParams *string `json:"SyncPolicyParams,omitnil,omitempty" name:"SyncPolicyParams"`

	// <p>是否同步创建认证源</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>是否在登录页展示</p>
	DisplayOnLoginPage *bool `json:"DisplayOnLoginPage,omitnil,omitempty" name:"DisplayOnLoginPage"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>使用场景：API 创建，快速上手，普通配置等</p>
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// <p>名称多语言</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

func (r *CreateCompanyDirectoryConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCompanyDirectoryConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "Name")
	delete(f, "Config")
	delete(f, "SyncEnable")
	delete(f, "SyncPolicy")
	delete(f, "SyncPolicyParams")
	delete(f, "CreateAuthConfig")
	delete(f, "DisplayOnLoginPage")
	delete(f, "Description")
	delete(f, "Scene")
	delete(f, "NameI18n")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCompanyDirectoryConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCompanyDirectoryConfigResponseParams struct {
	// <p>创建企业目录配置的结果</p>
	Data *DirectoryConfigResultData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCompanyDirectoryConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateCompanyDirectoryConfigResponseParams `json:"Response"`
}

func (r *CreateCompanyDirectoryConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCompanyDirectoryConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateDLPFileDetectTaskData struct {
	// 任务请求唯一Id
	TaskRequestId []*string `json:"TaskRequestId,omitnil,omitempty" name:"TaskRequestId"`
}

// Predefined struct for user
type CreateDLPFileDetectTaskRequestParams struct {
	// 文件下载Url
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 文件Md5
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 负载类型  1 从GroupId中选一节点 鉴定  2使用所有SelectNodeIds节点鉴定
	BalanceType *int64 `json:"BalanceType,omitnil,omitempty" name:"BalanceType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 选中节点唯一Id列表,BalanceType=2时必填
	SelectNodeIds []*string `json:"SelectNodeIds,omitnil,omitempty" name:"SelectNodeIds"`

	// 节点组唯一Id,BalanceType=1时必填
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type CreateDLPFileDetectTaskRequest struct {
	*tchttp.BaseRequest
	
	// 文件下载Url
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 文件Md5
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 负载类型  1 从GroupId中选一节点 鉴定  2使用所有SelectNodeIds节点鉴定
	BalanceType *int64 `json:"BalanceType,omitnil,omitempty" name:"BalanceType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 选中节点唯一Id列表,BalanceType=2时必填
	SelectNodeIds []*string `json:"SelectNodeIds,omitnil,omitempty" name:"SelectNodeIds"`

	// 节点组唯一Id,BalanceType=1时必填
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *CreateDLPFileDetectTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDLPFileDetectTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DownloadUrl")
	delete(f, "FileName")
	delete(f, "FileMd5")
	delete(f, "BalanceType")
	delete(f, "DomainInstanceId")
	delete(f, "SelectNodeIds")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDLPFileDetectTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDLPFileDetectTaskResponseParams struct {
	// 创建文件鉴定任务数据
	Data *CreateDLPFileDetectTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDLPFileDetectTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateDLPFileDetectTaskResponseParams `json:"Response"`
}

func (r *CreateDLPFileDetectTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDLPFileDetectTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateDLPFileDetectionTaskData struct {
	// 提交任务生成的id，也即requestID。用于后续查询
	DLPFileDetectionTaskID *string `json:"DLPFileDetectionTaskID,omitnil,omitempty" name:"DLPFileDetectionTaskID"`
}

// Predefined struct for user
type CreateDLPFileDetectionTaskRequestParams struct {
	// 文件下载链接，要求公网可访问，GET方式访问后为文件
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 文件名，带后缀
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	//  文件md5，传入相同md5会直接使用之前缓存的结果。
	// 
	// > 请注意：不同文件使用相同md5送检，会命中缓存得到旧的检测结果
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 管理域实例ID，用于CAM管理域权限分配
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 回调地址，暂时未使用
	CallBackUrl *string `json:"CallBackUrl,omitnil,omitempty" name:"CallBackUrl"`
}

type CreateDLPFileDetectionTaskRequest struct {
	*tchttp.BaseRequest
	
	// 文件下载链接，要求公网可访问，GET方式访问后为文件
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 文件名，带后缀
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	//  文件md5，传入相同md5会直接使用之前缓存的结果。
	// 
	// > 请注意：不同文件使用相同md5送检，会命中缓存得到旧的检测结果
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 管理域实例ID，用于CAM管理域权限分配
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 回调地址，暂时未使用
	CallBackUrl *string `json:"CallBackUrl,omitnil,omitempty" name:"CallBackUrl"`
}

func (r *CreateDLPFileDetectionTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDLPFileDetectionTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Url")
	delete(f, "FileName")
	delete(f, "FileMd5")
	delete(f, "DomainInstanceId")
	delete(f, "CallBackUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDLPFileDetectionTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDLPFileDetectionTaskResponseParams struct {
	// 创建送检任务响应数据
	Data *CreateDLPFileDetectionTaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDLPFileDetectionTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateDLPFileDetectionTaskResponseParams `json:"Response"`
}

func (r *CreateDLPFileDetectionTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDLPFileDetectionTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceTaskRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 终端id
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`
}

type CreateDeviceTaskRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 终端id
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`
}

func (r *CreateDeviceTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Mid")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeviceTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeviceTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeviceTaskResponseParams `json:"Response"`
}

func (r *CreateDeviceTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceVirtualGroupRequestParams struct {
	// 必填，终端自定义分组名
	DeviceVirtualGroupName *string `json:"DeviceVirtualGroupName,omitnil,omitempty" name:"DeviceVirtualGroupName"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 详情
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 分组类型（0:手动分组；非0为自动划分分组；具体枚举值为：1:自动每小时划分分组、2:自动每天划分分组、3:自定义时间划分分组； 默认值0）(只支持32位)
	TimeType *int64 `json:"TimeType,omitnil,omitempty" name:"TimeType"`

	// 选填，TimeType=3时的自动划分时间，其他情况为0（单位min）(只支持32位)
	AutoMinute *int64 `json:"AutoMinute,omitnil,omitempty" name:"AutoMinute"`

	// 选填，手动分组不填，自动划分分组的划分规则数据
	AutoRules *ComplexRule `json:"AutoRules,omitnil,omitempty" name:"AutoRules"`
}

type CreateDeviceVirtualGroupRequest struct {
	*tchttp.BaseRequest
	
	// 必填，终端自定义分组名
	DeviceVirtualGroupName *string `json:"DeviceVirtualGroupName,omitnil,omitempty" name:"DeviceVirtualGroupName"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 详情
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 分组类型（0:手动分组；非0为自动划分分组；具体枚举值为：1:自动每小时划分分组、2:自动每天划分分组、3:自定义时间划分分组； 默认值0）(只支持32位)
	TimeType *int64 `json:"TimeType,omitnil,omitempty" name:"TimeType"`

	// 选填，TimeType=3时的自动划分时间，其他情况为0（单位min）(只支持32位)
	AutoMinute *int64 `json:"AutoMinute,omitnil,omitempty" name:"AutoMinute"`

	// 选填，手动分组不填，自动划分分组的划分规则数据
	AutoRules *ComplexRule `json:"AutoRules,omitnil,omitempty" name:"AutoRules"`
}

func (r *CreateDeviceVirtualGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceVirtualGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceVirtualGroupName")
	delete(f, "DomainInstanceId")
	delete(f, "Description")
	delete(f, "OsType")
	delete(f, "TimeType")
	delete(f, "AutoMinute")
	delete(f, "AutoRules")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeviceVirtualGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceVirtualGroupResponseParams struct {
	// 响应返回的data
	Data *CreateDeviceVirtualGroupRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeviceVirtualGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeviceVirtualGroupResponseParams `json:"Response"`
}

func (r *CreateDeviceVirtualGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceVirtualGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateDeviceVirtualGroupRspData struct {
	// 返回的自定义分组id
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type CreateINacNetDevData struct {
	// <p>新建设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

// Predefined struct for user
type CreateINacNetDevRequestParams struct {
	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>品牌</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>CoA端口</p>
	CoAPort *int64 `json:"CoAPort,omitnil,omitempty" name:"CoAPort"`

	// <p>开启能力类型（1:访客wifi, 2:员工wifi, 3:有线）</p>
	UseType []*int64 `json:"UseType,omitnil,omitempty" name:"UseType"`

	// <p>认证地址</p>
	AuthAddress *string `json:"AuthAddress,omitnil,omitempty" name:"AuthAddress"`

	// <p>用户名字段</p>
	UsernameField *string `json:"UsernameField,omitnil,omitempty" name:"UsernameField"`

	// <p>密码字段</p>
	PasswordField *string `json:"PasswordField,omitnil,omitempty" name:"PasswordField"`

	// <p>自定义字段</p>
	CustomField *string `json:"CustomField,omitnil,omitempty" name:"CustomField"`
}

type CreateINacNetDevRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>品牌</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>CoA端口</p>
	CoAPort *int64 `json:"CoAPort,omitnil,omitempty" name:"CoAPort"`

	// <p>开启能力类型（1:访客wifi, 2:员工wifi, 3:有线）</p>
	UseType []*int64 `json:"UseType,omitnil,omitempty" name:"UseType"`

	// <p>认证地址</p>
	AuthAddress *string `json:"AuthAddress,omitnil,omitempty" name:"AuthAddress"`

	// <p>用户名字段</p>
	UsernameField *string `json:"UsernameField,omitnil,omitempty" name:"UsernameField"`

	// <p>密码字段</p>
	PasswordField *string `json:"PasswordField,omitnil,omitempty" name:"PasswordField"`

	// <p>自定义字段</p>
	CustomField *string `json:"CustomField,omitnil,omitempty" name:"CustomField"`
}

func (r *CreateINacNetDevRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateINacNetDevRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Brand")
	delete(f, "Ip")
	delete(f, "Mac")
	delete(f, "CoAPort")
	delete(f, "UseType")
	delete(f, "AuthAddress")
	delete(f, "UsernameField")
	delete(f, "PasswordField")
	delete(f, "CustomField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateINacNetDevRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateINacNetDevResponseParams struct {
	// <p>返回数据</p>
	Data *CreateINacNetDevData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateINacNetDevResponse struct {
	*tchttp.BaseResponse
	Response *CreateINacNetDevResponseParams `json:"Response"`
}

func (r *CreateINacNetDevResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateINacNetDevResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePrivilegeCodeRequestParams struct {
	// 必填；设备唯一标识符;
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type CreatePrivilegeCodeRequest struct {
	*tchttp.BaseRequest
	
	// 必填；设备唯一标识符;
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *CreatePrivilegeCodeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePrivilegeCodeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mid")
	delete(f, "DomainInstanceId")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePrivilegeCodeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePrivilegeCodeResponseParams struct {
	// 业务响应数据
	Data *CreatePrivilegeCodeRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePrivilegeCodeResponse struct {
	*tchttp.BaseResponse
	Response *CreatePrivilegeCodeResponseParams `json:"Response"`
}

func (r *CreatePrivilegeCodeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePrivilegeCodeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreatePrivilegeCodeRspData struct {
	// 特权码数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`
}

// Predefined struct for user
type DeleteAccountGroupRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>分组或者目录id(只支持32位)</p>
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type DeleteAccountGroupRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>分组或者目录id(只支持32位)</p>
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

func (r *DeleteAccountGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccountGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "AccountGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAccountGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccountGroupResourcesRequestParams struct {
	// 资源集
	ResourceList []*DeleteResourceData `json:"ResourceList,omitnil,omitempty" name:"ResourceList"`

	// 账户组Id(只支持32位)
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type DeleteAccountGroupResourcesRequest struct {
	*tchttp.BaseRequest
	
	// 资源集
	ResourceList []*DeleteResourceData `json:"ResourceList,omitnil,omitempty" name:"ResourceList"`

	// 账户组Id(只支持32位)
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

func (r *DeleteAccountGroupResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccountGroupResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceList")
	delete(f, "AccountGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAccountGroupResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccountGroupResourcesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAccountGroupResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAccountGroupResourcesResponseParams `json:"Response"`
}

func (r *DeleteAccountGroupResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccountGroupResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccountGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAccountGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAccountGroupResponseParams `json:"Response"`
}

func (r *DeleteAccountGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccountGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBusinessResourceRequestParams struct {
	// <p>删除的业务资源id数组(只支持32位)</p>
	ServiceId []*int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

type DeleteBusinessResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>删除的业务资源id数组(只支持32位)</p>
	ServiceId []*int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

func (r *DeleteBusinessResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBusinessResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBusinessResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBusinessResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBusinessResourceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBusinessResourceResponseParams `json:"Response"`
}

func (r *DeleteBusinessResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBusinessResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeliveryServerRequestParams struct {
	// <p>服务器id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type DeleteDeliveryServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务器id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *DeleteDeliveryServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeliveryServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeliveryServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeliveryServerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeliveryServerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeliveryServerResponseParams `json:"Response"`
}

func (r *DeleteDeliveryServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeliveryServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeliveryStrategyRequestParams struct {
	// <p>转发策略id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type DeleteDeliveryStrategyRequest struct {
	*tchttp.BaseRequest
	
	// <p>转发策略id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *DeleteDeliveryStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeliveryStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeliveryStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeliveryStrategyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeliveryStrategyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeliveryStrategyResponseParams `json:"Response"`
}

func (r *DeleteDeliveryStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeliveryStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceVirtualGroupRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 必填，终端自定义分组id
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 必填，系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type DeleteDeviceVirtualGroupRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 必填，终端自定义分组id
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 必填，系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *DeleteDeviceVirtualGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceVirtualGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "DeviceVirtualGroupId")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeviceVirtualGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceVirtualGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeviceVirtualGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeviceVirtualGroupResponseParams `json:"Response"`
}

func (r *DeleteDeviceVirtualGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceVirtualGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteINacNetDevRequestParams struct {
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteINacNetDevRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteINacNetDevRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteINacNetDevRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteINacNetDevRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteINacNetDevResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteINacNetDevResponse struct {
	*tchttp.BaseResponse
	Response *DeleteINacNetDevResponseParams `json:"Response"`
}

func (r *DeleteINacNetDevResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteINacNetDevResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteResourceData struct {
	// 资源类型 ,1:资源 2:资源组(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源或资源组Id(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DeliverServerItem struct {
	// <p>服务器id  (创建时忽略)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>服务器名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>转发服务器地址类型 4:syslog, 2:kafka, 3:http(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>服务器描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>syslog服务器地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetSyslogAddress *string `json:"TargetSyslogAddress,omitnil,omitempty" name:"TargetSyslogAddress"`

	// <p>syslog协议类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetSyslogProtocol *string `json:"TargetSyslogProtocol,omitnil,omitempty" name:"TargetSyslogProtocol"`

	// <p>syslog协议端口(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetSyslogPort *uint64 `json:"TargetSyslogPort,omitnil,omitempty" name:"TargetSyslogPort"`

	// <p>syslog设备/Facility</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SyslogFacility *string `json:"SyslogFacility,omitnil,omitempty" name:"SyslogFacility"`

	// <p>Kafka服务器地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetKafkaAddress *string `json:"TargetKafkaAddress,omitnil,omitempty" name:"TargetKafkaAddress"`

	// <p>Kafka主题</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetKafkaTopic *string `json:"TargetKafkaTopic,omitnil,omitempty" name:"TargetKafkaTopic"`

	// <p>Kafka版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KafkaVersion *string `json:"KafkaVersion,omitnil,omitempty" name:"KafkaVersion"`

	// <p>Kafka sasl用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KafkaSaslUserName *string `json:"KafkaSaslUserName,omitnil,omitempty" name:"KafkaSaslUserName"`

	// <p>Kafka sasl密码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KafkaSaslPassword *string `json:"KafkaSaslPassword,omitnil,omitempty" name:"KafkaSaslPassword"`

	// <p>http服务器地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetHttpUrl *string `json:"TargetHttpUrl,omitnil,omitempty" name:"TargetHttpUrl"`

	// <p>http服务超时时间(只支持32位)</p><p>单位：毫秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TargetHttpTimeout *uint64 `json:"TargetHttpTimeout,omitnil,omitempty" name:"TargetHttpTimeout"`

	// <p>连接器分组ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectorGroupId *string `json:"ConnectorGroupId,omitnil,omitempty" name:"ConnectorGroupId"`

	// <p>连接器分组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectorGroupName *string `json:"ConnectorGroupName,omitnil,omitempty" name:"ConnectorGroupName"`

	// <p>KAFKA是否启用SSL</p>
	KafkaSSLEnable *bool `json:"KafkaSSLEnable,omitnil,omitempty" name:"KafkaSSLEnable"`

	// <p>跳过证书检查</p>
	SSLSkipVerify *bool `json:"SSLSkipVerify,omitnil,omitempty" name:"SSLSkipVerify"`
}

type DeliveryStrategyData struct {
	// <p>数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeliveryStrategyItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type DeliveryStrategyItem struct {
	// <p>策略名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>转发方式 0:syslog, 2:kafka, 3:http(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>转发日志类型列表 身份安全:&quot;040201000000&quot;,资源访问日志:&quot;040203000000&quot;,客户端操作日志:&quot;040202000000&quot;,终端安全日志:&quot;040205000000&quot;,终端管控日志:&quot;040206000000&quot;,终端合规日志:&quot;040207000000&quot;,license授权日志:&quot;040212000000&quot;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogTypes []*string `json:"LogTypes,omitnil,omitempty" name:"LogTypes"`

	// <p>转发配置服务器名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// <p>策略描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>转发策略id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>转发服务器id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigId *uint64 `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`
}

type DescribeAccountAccountGroupsData struct {
	// <p>组Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupName *string `json:"AccountGroupName,omitnil,omitempty" name:"AccountGroupName"`

	// <p>主组标识(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MasterFlag *int64 `json:"MasterFlag,omitnil,omitempty" name:"MasterFlag"`

	// <p>组路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupNamePaths []*string `json:"AccountGroupNamePaths,omitnil,omitempty" name:"AccountGroupNamePaths"`

	// <p>组路径Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupPathIds []*int64 `json:"AccountGroupPathIds,omitnil,omitempty" name:"AccountGroupPathIds"`
}

type DescribeAccountGroupsData struct {
	// <p>账号分组名全路径，点分格式</p>
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// <p>账号分组ID全路径，数组格式</p>
	IdPathArr []*int64 `json:"IdPathArr,omitnil,omitempty" name:"IdPathArr"`

	// <p>扩展信息</p>
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>最后更新时间</p>
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`

	// <p>父分组ID</p>
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>源账号组织ID。使用第三方导入用户源时，记录该分组在源组织架构下的分组ID</p>
	OrgId *string `json:"OrgId,omitnil,omitempty" name:"OrgId"`

	// <p>分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分组ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>同步数据源</p>
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>账号分组ID全路径，点分格式</p>
	IdPath *string `json:"IdPath,omitnil,omitempty" name:"IdPath"`

	// <p>创建时间</p>
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>父源账号组织ID。使用第三方导入用户源时，记录该分组在源组织架构下的分组ID</p>
	ParentOrgId *string `json:"ParentOrgId,omitnil,omitempty" name:"ParentOrgId"`

	// <p>导入类型</p>
	ImportType *string `json:"ImportType,omitnil,omitempty" name:"ImportType"`

	// <p>miniIAM id</p>
	MiniIamId *string `json:"MiniIamId,omitnil,omitempty" name:"MiniIamId"`

	// <p>该分组下含子组的所有用户总数</p>
	UserTotal *int64 `json:"UserTotal,omitnil,omitempty" name:"UserTotal"`

	// <p>是否叶子节点</p>
	IsLeaf *bool `json:"IsLeaf,omitnil,omitempty" name:"IsLeaf"`

	// <p>是否该账户的直接权限</p>
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`

	// <p>最新一次同步任务的结果</p>
	LatestSyncResult *string `json:"LatestSyncResult,omitnil,omitempty" name:"LatestSyncResult"`

	// <p>最新一次同步任务的结束时间</p>
	LatestSyncTime *string `json:"LatestSyncTime,omitnil,omitempty" name:"LatestSyncTime"`

	// <p>分组名称数组</p>
	NamePathArr []*string `json:"NamePathArr,omitnil,omitempty" name:"NamePathArr"`
}

type DescribeAccountGroupsPageResp struct {
	// <p>账户分组响应对象集合</p>
	Items []*DescribeAccountGroupsData `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页公共对象
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`
}

// Predefined struct for user
type DescribeAccountGroupsRequestParams struct {
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// （仅SaaS版本适用）搜索范围：0-仅当前分组的直接子组，1-当前分组的所有子组。默认为0。
	Deepin *int64 `json:"Deepin,omitnil,omitempty" name:"Deepin"`

	// 查询条件
	// 
	// 过滤参数
	// 1、Name，string类型，按分组名过滤
	// 是否必填：否
	// 操作符: like
	// 
	// 排序条件
	// 1、Itime，string类型，按分组创建时间排序
	// 是否必填：否
	// 2、Utime，string类型，按分组更新时间排序
	// 是否必填：否
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 父分组ID，获取该分组下的子组信息。默认查询全网根分组下子组信息。
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`
}

type DescribeAccountGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// （仅SaaS版本适用）搜索范围：0-仅当前分组的直接子组，1-当前分组的所有子组。默认为0。
	Deepin *int64 `json:"Deepin,omitnil,omitempty" name:"Deepin"`

	// 查询条件
	// 
	// 过滤参数
	// 1、Name，string类型，按分组名过滤
	// 是否必填：否
	// 操作符: like
	// 
	// 排序条件
	// 1、Itime，string类型，按分组创建时间排序
	// 是否必填：否
	// 2、Utime，string类型，按分组更新时间排序
	// 是否必填：否
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 父分组ID，获取该分组下的子组信息。默认查询全网根分组下子组信息。
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`
}

func (r *DescribeAccountGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Deepin")
	delete(f, "Condition")
	delete(f, "ParentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccountGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountGroupsResponseParams struct {
	// 账号分组详情响应数据
	Data *DescribeAccountGroupsPageResp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccountGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccountGroupsResponseParams `json:"Response"`
}

func (r *DescribeAccountGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAccountResourcesData struct {
	// 资源对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeAccountResourcesItems `json:"Items,omitnil,omitempty" name:"Items"`
}

type DescribeAccountResourcesItems struct {
	// 资源组id(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	AreaId *uint64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 资源类型(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源id(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 一般同id字段相同(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	FromSourceId *uint64 `json:"FromSourceId,omitnil,omitempty" name:"FromSourceId"`

	// 是否继承过来的资源
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsInherited *bool `json:"IsInherited,omitnil,omitempty" name:"IsInherited"`

	// 资源过期时间(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 账户组的namepath
	// 注意：此字段可能返回 null，表示取不到有效值。
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// 访问类型:0-NGN 1-web(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessType *int64 `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// 资源名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 继承开关状态(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsInheritedSwitch *uint64 `json:"IsInheritedSwitch,omitnil,omitempty" name:"IsInheritedSwitch"`

	// 关系id(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>所属资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AreaName *string `json:"AreaName,omitnil,omitempty" name:"AreaName"`
}

type DescribeAccountVirtualGroupsData struct {
	// <p>id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分组id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>账户虚拟组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>源类型，手动、自动(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceType *int64 `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>扩展信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>用户总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserTotal *int64 `json:"UserTotal,omitnil,omitempty" name:"UserTotal"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>最后更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`
}

type DescribeAccountVirtualGroupsPageData struct {
	// <p>分页公共对象</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// <p>列表账户虚拟组分页数据集</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeAccountVirtualGroupsData `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeAccountVirtualGroupsRequestParams struct {
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件、分页参数</p><li>Name - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按账号虚拟组名称过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>顶层目录分组ID，表示要查询哪个目录下的虚拟组</p>
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type DescribeAccountVirtualGroupsRequest struct {
	*tchttp.BaseRequest
	
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件、分页参数</p><li>Name - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按账号虚拟组名称过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>顶层目录分组ID，表示要查询哪个目录下的虚拟组</p>
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

func (r *DescribeAccountVirtualGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountVirtualGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "AccountGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccountVirtualGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountVirtualGroupsResponseParams struct {
	// <p>业务响应数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeAccountVirtualGroupsPageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccountVirtualGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccountVirtualGroupsResponseParams `json:"Response"`
}

func (r *DescribeAccountVirtualGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountVirtualGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAggrSoftCategorySoftListData struct {
	// 分页公共对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 总数(只支持32位)
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 行数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	AggrSoftCategorySoftList []*AggrCategorySoftDetailRow `json:"AggrSoftCategorySoftList,omitnil,omitempty" name:"AggrSoftCategorySoftList"`
}

// Predefined struct for user
type DescribeAggrSoftCategorySoftListRequestParams struct {
	// 过滤条件、分页参数<li>Name - String - 过滤支持：是 - 操作符:eq,neq,like,ilike,nlike - 排序支持：是 - 按类别名称过滤或排序。</li><li>CorpName - String - 过滤支持：是 - 操作符:eq,neq,like,ilike,nlike - 排序支持：是 - 按CorpName过滤或排序。</li><li>Version - String - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按版本排序。</li><li>InstalledDeviceCount - int - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按安装设备数量排序。</li><li>GenuineRate - float - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按正版率排序。</li><li>AuthNum - int - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按授权数量排序。</li><li>CategoryNamePath - String - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按类别路径名排序。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 操作系统类型（0: win，1：linux，2: mac，4：android，5：ios 默认值0）
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type DescribeAggrSoftCategorySoftListRequest struct {
	*tchttp.BaseRequest
	
	// 过滤条件、分页参数<li>Name - String - 过滤支持：是 - 操作符:eq,neq,like,ilike,nlike - 排序支持：是 - 按类别名称过滤或排序。</li><li>CorpName - String - 过滤支持：是 - 操作符:eq,neq,like,ilike,nlike - 排序支持：是 - 按CorpName过滤或排序。</li><li>Version - String - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按版本排序。</li><li>InstalledDeviceCount - int - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按安装设备数量排序。</li><li>GenuineRate - float - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按正版率排序。</li><li>AuthNum - int - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按授权数量排序。</li><li>CategoryNamePath - String - 过滤支持：否 - 操作符:eq,like - 排序支持：是 - 按类别路径名排序。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 操作系统类型（0: win，1：linux，2: mac，4：android，5：ios 默认值0）
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *DescribeAggrSoftCategorySoftListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftCategorySoftListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Condition")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggrSoftCategorySoftListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggrSoftCategorySoftListResponseParams struct {
	// 数据
	Data *DescribeAggrSoftCategorySoftListData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggrSoftCategorySoftListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggrSoftCategorySoftListResponseParams `json:"Response"`
}

func (r *DescribeAggrSoftCategorySoftListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftCategorySoftListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAggrSoftDetailData struct {
	// 软件名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 平台
	// 注意：此字段可能返回 null，表示取不到有效值。
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 盗版风险
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyRisk *int64 `json:"PiracyRisk,omitnil,omitempty" name:"PiracyRisk"`

	// 厂商
	// 注意：此字段可能返回 null，表示取不到有效值。
	Corp *string `json:"Corp,omitnil,omitempty" name:"Corp"`

	// 已安装版本分布
	// 注意：此字段可能返回 null，表示取不到有效值。
	SoftVersionDist []*SoftVersionAndNum `json:"SoftVersionDist,omitnil,omitempty" name:"SoftVersionDist"`

	// 盗版版本安装
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyVersionDist []*SoftVersionAndNum `json:"PiracyVersionDist,omitnil,omitempty" name:"PiracyVersionDist"`

	// 安装设备数
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstalledDeviceNum *int64 `json:"InstalledDeviceNum,omitnil,omitempty" name:"InstalledDeviceNum"`

	// 盗版安装设备数
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyInstalledDeviceNum *int64 `json:"PiracyInstalledDeviceNum,omitnil,omitempty" name:"PiracyInstalledDeviceNum"`

	// 安装用户数
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstalledUserNum *int64 `json:"InstalledUserNum,omitnil,omitempty" name:"InstalledUserNum"`

	// 盗版安装用户数
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyInstalledUserNum *int64 `json:"PiracyInstalledUserNum,omitnil,omitempty" name:"PiracyInstalledUserNum"`

	// 授权数
	// 注意：此字段可能返回 null，表示取不到有效值。
	AuthNum *int64 `json:"AuthNum,omitnil,omitempty" name:"AuthNum"`

	// 正版率
	// 注意：此字段可能返回 null，表示取不到有效值。
	GenuineRate *float64 `json:"GenuineRate,omitnil,omitempty" name:"GenuineRate"`

	// 有新版本可升级的设备数量
	UpgradableDeviceNum *int64 `json:"UpgradableDeviceNum,omitnil,omitempty" name:"UpgradableDeviceNum"`

	// 当前可升级的最新版本信息, 每一项均为json字符串
	UpgradableVersions []*string `json:"UpgradableVersions,omitnil,omitempty" name:"UpgradableVersions"`
}

// Predefined struct for user
type DescribeAggrSoftDetailRequestParams struct {
	// 软件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 操作系统
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type DescribeAggrSoftDetailRequest struct {
	*tchttp.BaseRequest
	
	// 软件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 操作系统
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *DescribeAggrSoftDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggrSoftDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggrSoftDetailResponseParams struct {
	// 数据
	Data *DescribeAggrSoftDetailData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggrSoftDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggrSoftDetailResponseParams `json:"Response"`
}

func (r *DescribeAggrSoftDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAggrSoftDeviceListData struct {
	// 分页公共对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 总数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	AggrSoftDeviceList []*AggrSoftDeviceRow `json:"AggrSoftDeviceList,omitnil,omitempty" name:"AggrSoftDeviceList"`
}

// Predefined struct for user
type DescribeAggrSoftDeviceListRequestParams struct {
	// 过滤条件
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 软件名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 0:win 2:mac
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 分组ID
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组类型 1-终端分组 2-组织架构(账号分组) 3/4-虚拟分组
	GroupType *int64 `json:"GroupType,omitnil,omitempty" name:"GroupType"`
}

type DescribeAggrSoftDeviceListRequest struct {
	*tchttp.BaseRequest
	
	// 过滤条件
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 软件名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 0:win 2:mac
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 分组ID
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组类型 1-终端分组 2-组织架构(账号分组) 3/4-虚拟分组
	GroupType *int64 `json:"GroupType,omitnil,omitempty" name:"GroupType"`
}

func (r *DescribeAggrSoftDeviceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftDeviceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Condition")
	delete(f, "Name")
	delete(f, "OsType")
	delete(f, "GroupId")
	delete(f, "GroupType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAggrSoftDeviceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAggrSoftDeviceListResponseParams struct {
	// 已安装终端列表
	Data *DescribeAggrSoftDeviceListData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAggrSoftDeviceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAggrSoftDeviceListResponseParams `json:"Response"`
}

func (r *DescribeAggrSoftDeviceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAggrSoftDeviceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeBusinessResourceData struct {
	// <p>业务资源id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>业务资源名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>资源类型:ip,domain,ip_section，对应ip，域名，ip段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>业务资源地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceAddress *string `json:"ServiceAddress,omitnil,omitempty" name:"ServiceAddress"`

	// <p>业务资源端口 all,1-65535</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServicePort *string `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>业务资源创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>业务资源最后修改时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>说明字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>资源模块ID(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>零信任网关id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SmartGateIds []*int64 `json:"SmartGateIds,omitnil,omitempty" name:"SmartGateIds"`

	// <p>业务资源协议类型,3：所有,2：UDP，1：TCP(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>业务资源等级(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Levels *int64 `json:"Levels,omitnil,omitempty" name:"Levels"`

	// <p>零信任网关名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SmartGateNames *string `json:"SmartGateNames,omitnil,omitempty" name:"SmartGateNames"`

	// <p>网关连通性(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DirectConn *int64 `json:"DirectConn,omitnil,omitempty" name:"DirectConn"`

	// <p>网关连通性状态(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DetectState *int64 `json:"DetectState,omitnil,omitempty" name:"DetectState"`

	// <p>网关连通性信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DetectInfo *string `json:"DetectInfo,omitnil,omitempty" name:"DetectInfo"`

	// <p>网关连通性创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DetectTime *string `json:"DetectTime,omitnil,omitempty" name:"DetectTime"`

	// <p>绑定的连接器组Id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectorGroupId *string `json:"ConnectorGroupId,omitnil,omitempty" name:"ConnectorGroupId"`

	// <p>绑定的连接器组的名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnectorGroupName *string `json:"ConnectorGroupName,omitnil,omitempty" name:"ConnectorGroupName"`

	// <p>资源连通性可达最后的检测时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReachableTime *string `json:"ReachableTime,omitnil,omitempty" name:"ReachableTime"`

	// <p>资源连通性可达状态,0：未检测，1：未连通，2：已连通</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReachableState *int64 `json:"ReachableState,omitnil,omitempty" name:"ReachableState"`

	// <p>访问类型:0-NGN 1-web(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessType *int64 `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>web资源-后端协议</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackendScheme *string `json:"BackendScheme,omitnil,omitempty" name:"BackendScheme"`

	// <p>web资源-后端路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BackendPath *string `json:"BackendPath,omitnil,omitempty" name:"BackendPath"`

	// <p>web资源-前端协议</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrontScheme *string `json:"FrontScheme,omitnil,omitempty" name:"FrontScheme"`

	// <p>web资源-前端host</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrontHost *string `json:"FrontHost,omitnil,omitempty" name:"FrontHost"`

	// <p>web资源-前端host(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrontPort *int64 `json:"FrontPort,omitnil,omitempty" name:"FrontPort"`

	// <p>web资源-前端路径 默认&quot;/&quot;</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FrontPath *string `json:"FrontPath,omitnil,omitempty" name:"FrontPath"`

	// <p>web资源-是否禁用外网访问：0-可通过外网访问 1-不能通过外网访问(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DisableFront *int64 `json:"DisableFront,omitnil,omitempty" name:"DisableFront"`

	// <p>web资源-租户自定义域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomDomain *string `json:"CustomDomain,omitnil,omitempty" name:"CustomDomain"`

	// <p>web资源-自定义host</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CustomHost *string `json:"CustomHost,omitnil,omitempty" name:"CustomHost"`

	// <p>web资源-Cname状态(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CnameStatus *int64 `json:"CnameStatus,omitnil,omitempty" name:"CnameStatus"`

	// <p>web资源-关联证书ID(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CertificateId *int64 `json:"CertificateId,omitnil,omitempty" name:"CertificateId"`

	// <p>web资源类型：0-应用 1-API(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WebGwResourceType *int64 `json:"WebGwResourceType,omitnil,omitempty" name:"WebGwResourceType"`

	// <p>web资源-如果选择API类型资源，则需要配置密钥(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	APISecretId *int64 `json:"APISecretId,omitnil,omitempty" name:"APISecretId"`

	// <p>所属资源组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AreaName *string `json:"AreaName,omitnil,omitempty" name:"AreaName"`

	// <p>web资源-前端协议是HTTPS类型，需要配置证书</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SSLCertId *string `json:"SSLCertId,omitnil,omitempty" name:"SSLCertId"`

	// <p>web资源-是否启用依赖地址：0-不启用 1-启用(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableDependentAddr *int64 `json:"EnableDependentAddr,omitnil,omitempty" name:"EnableDependentAddr"`

	// <p>web资源-依赖地址的后端服务器地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependentAddr *string `json:"DependentAddr,omitnil,omitempty" name:"DependentAddr"`

	// <p>web免鉴权：1-鉴权 2-免鉴权</p>
	WebGwNoAuth *int64 `json:"WebGwNoAuth,omitnil,omitempty" name:"WebGwNoAuth"`

	// <p>通道类型</p><p>枚举值：</p><ul><li>vpc： vpc类型</li><li>native： 专线类型</li></ul><p>默认值：native</p>
	ConnectorGroupType *string `json:"ConnectorGroupType,omitnil,omitempty" name:"ConnectorGroupType"`

	// <p>域名后缀</p>
	DomainSuffix *string `json:"DomainSuffix,omitnil,omitempty" name:"DomainSuffix"`

	// <p>连通性检查开关，0-关闭 1-开启，默认1(只支持32位)</p>
	ConnectivityCheckSwitch *int64 `json:"ConnectivityCheckSwitch,omitnil,omitempty" name:"ConnectivityCheckSwitch"`

	// <p>连通性检查测试间隔数值，最小为1，默认1(只支持32位)</p>
	ConnectivityCheckInterval *int64 `json:"ConnectivityCheckInterval,omitnil,omitempty" name:"ConnectivityCheckInterval"`

	// <p>连通性检查测试间隔单位 minutes/hours/days，默认hours</p>
	ConnectivityCheckIntervalUnit *string `json:"ConnectivityCheckIntervalUnit,omitnil,omitempty" name:"ConnectivityCheckIntervalUnit"`

	// <p>URL审计开关：0-关闭 1-开启，默认0</p>
	URLAuditState *int64 `json:"URLAuditState,omitnil,omitempty" name:"URLAuditState"`

	// <p>URL审计证书ID列表，多个用分号分隔</p>
	URLAuditId *string `json:"URLAuditId,omitnil,omitempty" name:"URLAuditId"`

	// <p>URL审计路径，多个用分号分隔</p>
	URLPath *string `json:"URLPath,omitnil,omitempty" name:"URLPath"`

	// <p>检测方式：0-未检测 1-主动 2-流量</p>
	ReachableType *int64 `json:"ReachableType,omitnil,omitempty" name:"ReachableType"`

	// <p>API密钥名称</p>
	APISecretName *string `json:"APISecretName,omitnil,omitempty" name:"APISecretName"`

	// <p>API密钥Key</p>
	APISecretKey *string `json:"APISecretKey,omitnil,omitempty" name:"APISecretKey"`

	// <p>是否为敏感资源：0-否 1-是</p>
	EnableSensitiveRes *int64 `json:"EnableSensitiveRes,omitnil,omitempty" name:"EnableSensitiveRes"`

	// <p>用户接入IP限制开关：0-不启用 1-启用</p>
	EnableIPPolicy *int64 `json:"EnableIPPolicy,omitnil,omitempty" name:"EnableIPPolicy"`

	// <p>IP分组属性：0-白名单 1-黑名单</p>
	IPPolicyAttr *int64 `json:"IPPolicyAttr,omitnil,omitempty" name:"IPPolicyAttr"`

	// <p>IP分组ID列表</p>
	IPPolicyIds []*int64 `json:"IPPolicyIds,omitnil,omitempty" name:"IPPolicyIds"`

	// <p>IP分组名称（分号分隔）</p>
	IPPolicyNames *string `json:"IPPolicyNames,omitnil,omitempty" name:"IPPolicyNames"`

	// <p>访问浏览器规则开关：0-不启用 1-启用</p>
	EnableUserAgent *int64 `json:"EnableUserAgent,omitnil,omitempty" name:"EnableUserAgent"`

	// <p>浏览器规则属性：0-白名单 1-黑名单</p>
	UserAgentAttr *int64 `json:"UserAgentAttr,omitnil,omitempty" name:"UserAgentAttr"`

	// <p>浏览器规则ID列表</p>
	UserAgentIds []*string `json:"UserAgentIds,omitnil,omitempty" name:"UserAgentIds"`

	// <p>浏览器规则名称（分号分隔）</p>
	UserAgentNames *string `json:"UserAgentNames,omitnil,omitempty" name:"UserAgentNames"`
}

type DescribeBusinessResourcePageRsp struct {
	// 分页公共对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 业务资源列表数据对象集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeBusinessResourceData `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeBusinessResourcesRequestParams struct {
	// <p>滤条件、分页参数。分页内容不传，默认获取第1页，10条数据<br>排序条件</p><li>CreateTime - string - 是否必填：否 - 排序支持：是 - 按业务资源创建时间排序。</li><li>Levels - int - 是否必填：否 - 排序支持：是 - 按业务资源优先级排序。</li><li>ReachableState - int - 是否必填：否 - 排序支持：是 - 按业务资源连通性排序(私有化版本不支持)。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>资源模块Id</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>服务名称</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>搜索关键字</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>获取业务资源列表的开始时间，时间格式：2006-01-02</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>获取业务资源列表的结束时间，时间格式：2006-01-02</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>资源类型</p>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>web资源前端地址</p>
	FrontAddr *string `json:"FrontAddr,omitnil,omitempty" name:"FrontAddr"`
}

type DescribeBusinessResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>滤条件、分页参数。分页内容不传，默认获取第1页，10条数据<br>排序条件</p><li>CreateTime - string - 是否必填：否 - 排序支持：是 - 按业务资源创建时间排序。</li><li>Levels - int - 是否必填：否 - 排序支持：是 - 按业务资源优先级排序。</li><li>ReachableState - int - 是否必填：否 - 排序支持：是 - 按业务资源连通性排序(私有化版本不支持)。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>资源模块Id</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>服务名称</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>搜索关键字</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>获取业务资源列表的开始时间，时间格式：2006-01-02</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>获取业务资源列表的结束时间，时间格式：2006-01-02</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>资源类型</p>
	AccessType *string `json:"AccessType,omitnil,omitempty" name:"AccessType"`

	// <p>web资源前端地址</p>
	FrontAddr *string `json:"FrontAddr,omitnil,omitempty" name:"FrontAddr"`
}

func (r *DescribeBusinessResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBusinessResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Condition")
	delete(f, "AreaId")
	delete(f, "ServiceName")
	delete(f, "Keywords")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "AccessType")
	delete(f, "FrontAddr")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBusinessResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBusinessResourcesResponseParams struct {
	// <p>业务资源分页返回对象</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeBusinessResourcePageRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBusinessResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBusinessResourcesResponseParams `json:"Response"`
}

func (r *DescribeBusinessResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBusinessResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCompanyDirectoryConfigRequestParams struct {
	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeCompanyDirectoryConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeCompanyDirectoryConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCompanyDirectoryConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCompanyDirectoryConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCompanyDirectoryConfigResponseParams struct {
	// <p>企业目录配置详情</p>
	Data *DirectoryConfigData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCompanyDirectoryConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCompanyDirectoryConfigResponseParams `json:"Response"`
}

func (r *DescribeCompanyDirectoryConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCompanyDirectoryConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDLPEdgeNodeGroupsRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeDLPEdgeNodeGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeDLPEdgeNodeGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPEdgeNodeGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDLPEdgeNodeGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDLPEdgeNodeGroupsResponseParams struct {
	// 业务响应数据
	Data *DescribeDLPEdgeNodeGroupsRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDLPEdgeNodeGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDLPEdgeNodeGroupsResponseParams `json:"Response"`
}

func (r *DescribeDLPEdgeNodeGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPEdgeNodeGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDLPEdgeNodeGroupsRspData struct {
	// 分组信息
	Items []*DescribeDLPEdgeNodeGroupsRspItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页信息
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`
}

type DescribeDLPEdgeNodeGroupsRspItem struct {
	// <p>自增id，数据库中唯一</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>节点分组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>节点分组id</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>包含边缘节点数量</p>
	EdgeCount *int64 `json:"EdgeCount,omitnil,omitempty" name:"EdgeCount"`

	// <p>分组中英文</p>
	GroupNameI18n []*I18nString `json:"GroupNameI18n,omitnil,omitempty" name:"GroupNameI18n"`
}

type DescribeDLPEdgeNodesPageData struct {
	// 分页信息
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 节点列表
	Items []*DescribeDLPEdgeNodesRspItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeDLPEdgeNodesRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件、分页参数<li>EdgeNodeName - string - 是否必填：否 - 操作符: ilike  - 排序支持：否- 按节点名称过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeDLPEdgeNodesRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件、分页参数<li>EdgeNodeName - string - 是否必填：否 - 操作符: ilike  - 排序支持：否- 按节点名称过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeDLPEdgeNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPEdgeNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDLPEdgeNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDLPEdgeNodesResponseParams struct {
	// 业务响应数据
	Data *DescribeDLPEdgeNodesPageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDLPEdgeNodesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDLPEdgeNodesResponseParams `json:"Response"`
}

func (r *DescribeDLPEdgeNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPEdgeNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDLPEdgeNodesRspItem struct {
	// 自增id，数据库中唯一
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 节点分组唯一id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 节点id
	EdgeNodeId *string `json:"EdgeNodeId,omitnil,omitempty" name:"EdgeNodeId"`

	// 节点名称
	EdgeNodeName *string `json:"EdgeNodeName,omitnil,omitempty" name:"EdgeNodeName"`

	// 是否活跃/连通
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// 节点分组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 节点IP
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 节点版本
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 是否支持升级连接器
	IsUpgradeEnable *bool `json:"IsUpgradeEnable,omitnil,omitempty" name:"IsUpgradeEnable"`

	// 升级状态: 0(升级中) , 1(升级失败) 或 2(升级成功)
	UpgradeStatus *int64 `json:"UpgradeStatus,omitnil,omitempty" name:"UpgradeStatus"`

	// 升级状态描述
	UpgradeDescription *string `json:"UpgradeDescription,omitnil,omitempty" name:"UpgradeDescription"`

	// 规则版本
	RuleVersion *string `json:"RuleVersion,omitnil,omitempty" name:"RuleVersion"`
}

type DescribeDLPFileDetectResultData struct {
	// 提交任务时的文件md5
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 提交任务时的文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 状态：等待检测->正在检测->检测失败/检测成功。或任务不存在
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 文件检测结果，json字符串。包含文件基本信息如type，path，md5以及命中的信息。其中State为检测状态，0为待解析文件，1为检测中，2为检测完成；FileAbstract为命中的上下文摘要信息，HitRuleid是命中的规则唯一ID，HitRuleCategoryId是规则分类唯一id，HitLevel是文件的等级，HitRuleDesc是规则的名称，HitContent是具体命中的规则以及词库信息，以及命中的内容。EngineConfigVersion是当前词库版本号
	DetectResult *string `json:"DetectResult,omitnil,omitempty" name:"DetectResult"`
}

// Predefined struct for user
type DescribeDLPFileDetectResultRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>查询ID，即提交送检任务接口（CreateDLPFileDetectionTask）返回的任务ID（DLPFileDetectionTaskID）</p>
	QueryID *string `json:"QueryID,omitnil,omitempty" name:"QueryID"`
}

type DescribeDLPFileDetectResultRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>查询ID，即提交送检任务接口（CreateDLPFileDetectionTask）返回的任务ID（DLPFileDetectionTaskID）</p>
	QueryID *string `json:"QueryID,omitnil,omitempty" name:"QueryID"`
}

func (r *DescribeDLPFileDetectResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPFileDetectResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "QueryID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDLPFileDetectResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDLPFileDetectResultResponseParams struct {
	// <p>文件鉴定任务结果数据。详情查看具体数据结构</p>
	Data *DescribeDLPFileDetectResultData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDLPFileDetectResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDLPFileDetectResultResponseParams `json:"Response"`
}

func (r *DescribeDLPFileDetectResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPFileDetectResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDLPFileDetectTaskResult struct {
	// 提交任务时的文件md5
	FileMd5 *string `json:"FileMd5,omitnil,omitempty" name:"FileMd5"`

	// 提交任务时的文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 检测执行状态：0未执行 1等待执行 2执行中 3执行失败 4执行完成 
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>FileAbstract:文件摘要<br>    FileAttr:文件属性<br>    FileCategory:命中分级分类 array<br>    FileContent:命中信息json(array)<br>                RuleId:规则Id<br>                RuleName:规则名称<br>                RuleLevel:规则等级<br>                Hits：命中词库内容<br>                    LibraryId：词库Id<br>                    LibraryType:词库类型<br>                    LibraryName:词库名称<br>                    Attribute: 命中属性 doc.Content文件内容|doc.FileSize文件大小|doc.Name文件名|doc.Type文件类型<br>                    String  待匹配内容<br>                    Content 命中内容<br>                HitsTotal 规则命中次数<br>    FileMd5 文件MD5<br>    FileName 文件名<br>    FileSize 文件大小<br>    FileType 文件后缀<br>    FileTypeName 文件类型名称<br>    FinalDataLevel 命中最高等级<br>    NodeId 节点唯一Id<br>    NodeIp 节点IP<br>    NodeName 节点名称<br>    OperateTime 文件操作时间<br>    Url 文件下载Url</p>
	DetectResult *string `json:"DetectResult,omitnil,omitempty" name:"DetectResult"`

	// 检测执行状态描述
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

// Predefined struct for user
type DescribeDLPFileDetectTaskResultRequestParams struct {
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 任务请求Id
	TaskRequestId *string `json:"TaskRequestId,omitnil,omitempty" name:"TaskRequestId"`
}

type DescribeDLPFileDetectTaskResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 任务请求Id
	TaskRequestId *string `json:"TaskRequestId,omitnil,omitempty" name:"TaskRequestId"`
}

func (r *DescribeDLPFileDetectTaskResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPFileDetectTaskResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "TaskRequestId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDLPFileDetectTaskResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDLPFileDetectTaskResultResponseParams struct {
	// 文件鉴定任务结果数据。详情查看具体数据结构
	Data *DescribeDLPFileDetectTaskResult `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDLPFileDetectTaskResultResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDLPFileDetectTaskResultResponseParams `json:"Response"`
}

func (r *DescribeDLPFileDetectTaskResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDLPFileDetectTaskResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeliveryServerRequestParams struct {
	// <p>服务器id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type DescribeDeliveryServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务器id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *DescribeDeliveryServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeliveryServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeliveryServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeliveryServerResponseParams struct {
	// <p>数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeliverServerItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeliveryServerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeliveryServerResponseParams `json:"Response"`
}

func (r *DescribeDeliveryServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeliveryServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeliveryStrategyRequestParams struct {
	// <p>转发策略id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type DescribeDeliveryStrategyRequest struct {
	*tchttp.BaseRequest
	
	// <p>转发策略id</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *DescribeDeliveryStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeliveryStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeliveryStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeliveryStrategyResponseParams struct {
	// <p>数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DeliveryStrategyData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeliveryStrategyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeliveryStrategyResponseParams `json:"Response"`
}

func (r *DescribeDeliveryStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeliveryStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceChildGroupsRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件参数（字段含义请参考接口返回值）
	// - Name, 类型String，支持操作：【like，ilike】，支持排序
	// 
	// 
	// 
	// 
	// 分页参数
	// - PageNum 从1开始，小于等于0时使用默认参数
	// - PageSize 最大值5000，最好不超过100
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 父分组id，默认0：表示获取全网终端分组
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type DescribeDeviceChildGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件参数（字段含义请参考接口返回值）
	// - Name, 类型String，支持操作：【like，ilike】，支持排序
	// 
	// 
	// 
	// 
	// 分页参数
	// - PageNum 从1开始，小于等于0时使用默认参数
	// - PageSize 最大值5000，最好不超过100
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 父分组id，默认0：表示获取全网终端分组
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *DescribeDeviceChildGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceChildGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "ParentId")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceChildGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceChildGroupsResponseParams struct {
	// 查询设备组子分组详情响应结构
	Data *DescribeDeviceChildGroupsRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceChildGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceChildGroupsResponseParams `json:"Response"`
}

func (r *DescribeDeviceChildGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceChildGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceChildGroupsRspData struct {
	// 返回的数组列表
	Items []*DeviceGroupDetail `json:"Items,omitnil,omitempty" name:"Items"`
}

type DescribeDeviceDetailListData struct {
	// <p>账号名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>计算机名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ComputerName *string `json:"ComputerName,omitnil,omitempty" name:"ComputerName"`

	// <p>名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户组IdPath</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupIdPath *string `json:"AccountGroupIdPath,omitnil,omitempty" name:"AccountGroupIdPath"`

	// <p>用户组id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>终端组名path</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupNamePath *string `json:"GroupNamePath,omitnil,omitempty" name:"GroupNamePath"`

	// <p>Ip地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>用户组名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupName *string `json:"AccountGroupName,omitnil,omitempty" name:"AccountGroupName"`

	// <p>终端组IdPath</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupIdPath *string `json:"GroupIdPath,omitnil,omitempty" name:"GroupIdPath"`

	// <p>唯一标识Mid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>IOA账号名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoaUserName *string `json:"IoaUserName,omitnil,omitempty" name:"IoaUserName"`

	// <p>所在分组Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>所在分组Name</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>Mac地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>软件版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>用户组名Path</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupNamePath *string `json:"AccountGroupNamePath,omitnil,omitempty" name:"AccountGroupNamePath"`

	// <p>列表Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeDeviceDetailListPageData struct {
	// 终端详情响应对象集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeDeviceDetailListData `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页公共对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`
}

// Predefined struct for user
type DescribeDeviceDetailListRequestParams struct {
	// 系统类型(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 终端分组id(只支持32位)
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 过滤条件、分页参数
	// <li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeDeviceDetailListRequest struct {
	*tchttp.BaseRequest
	
	// 系统类型(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 终端分组id(只支持32位)
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 过滤条件、分页参数
	// <li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeDeviceDetailListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceDetailListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OsType")
	delete(f, "GroupId")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceDetailListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceDetailListResponseParams struct {
	// 业务响应数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeDeviceDetailListPageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceDetailListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceDetailListResponseParams `json:"Response"`
}

func (r *DescribeDeviceDetailListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceDetailListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceHardwareInfoItem struct {
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备唯一标识符</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>OS平台 0 Windows 1 Linux 2 macOS 4 Android 5 iOS</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>终端名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>终端用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>授权状态（ 4未授权 5已授权）</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备所属分组ID</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>设备所属分组名</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备所属分组路径</p>
	GroupNamePath *string `json:"GroupNamePath,omitnil,omitempty" name:"GroupNamePath"`

	// <p>最近登录账户的姓名</p>
	AccountName *string `json:"AccountName,omitnil,omitempty" name:"AccountName"`

	// <p>出口IP</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	MacAddr *string `json:"MacAddr,omitnil,omitempty" name:"MacAddr"`

	// <p>CPU品牌型号</p>
	Cpu *string `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存信息</p>
	Memory *string `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>硬盘信息</p>
	HardDiskSize *string `json:"HardDiskSize,omitnil,omitempty" name:"HardDiskSize"`

	// <p>显示器品牌型号</p>
	Monitor *string `json:"Monitor,omitnil,omitempty" name:"Monitor"`

	// <p>终端备注名</p>
	RemarkName *string `json:"RemarkName,omitnil,omitempty" name:"RemarkName"`

	// <p>BiosUUID（启动盘标识符）</p>
	BiosUuid *string `json:"BiosUuid,omitnil,omitempty" name:"BiosUuid"`

	// <p>多网卡数据</p>
	NetworkCards []*DeviceNetworkCardBrief `json:"NetworkCards,omitnil,omitempty" name:"NetworkCards"`

	// <p>多显卡数据</p>
	VideoCards []*DeviceVideoCardBrief `json:"VideoCards,omitnil,omitempty" name:"VideoCards"`

	// <p>主板型号</p>
	MainBoard *string `json:"MainBoard,omitnil,omitempty" name:"MainBoard"`

	// <p>主板序列号</p>
	BaseBoardSn *string `json:"BaseBoardSn,omitnil,omitempty" name:"BaseBoardSn"`

	// <p>主板制造商</p>
	BaseBoardManufacturer *string `json:"BaseBoardManufacturer,omitnil,omitempty" name:"BaseBoardManufacturer"`

	// <p>声卡</p>
	AudioCard *string `json:"AudioCard,omitnil,omitempty" name:"AudioCard"`
}

// Predefined struct for user
type DescribeDeviceHardwareInfoListRequestParams struct {
	// <p>【必填】设备分组id（需要和OsType匹配），下面是私有化场景下默认id：id-名称-操作系统1    全网终端    Win2    未分组终端    Win30000000    服务器    Win40000101    全网终端    Linux40000102    未分组终端    Linux40000103    服务器    Linux40000201    全网终端    macOS40000202    未分组终端    macOS40000203    服务器    macOS40000401    全网终端    Android40000402    未分组终端    Android40000501    全网终端    iOS40000502    未分组终端    iOSSaaS需要调用分组接口DescribeDeviceChildGroups获取对应分组id</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>【必填】系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本））(只支持32位)，需要和GroupId或者GroupIds匹配</p><p>枚举值：</p><ul><li>0： Windows</li><li>1： Linux</li><li>2： macOS</li><li>4： Android</li><li>5： iOS</li><li>-1： 全系统（SaaS一体化版本）</li></ul>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件参数（字段含义请参考接口返回值）  - Name, 类型String，支持操作：【eq，like，ilike】，支持排序  - UserName, 类型String，支持操作：【eq，like，ilike】，支持排序  - IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序  - MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序  - Ip, 类型String，支持操作：【eq，like，ilike】，支持排序  - Mid, 类型String，支持操作：【eq，like，ilike】，支持排序  ，支持排序分页参数  - PageNum 从1开始，小于等于0时使用默认参数 - PageSize 最大值5000，最好不超过100</p>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeDeviceHardwareInfoListRequest struct {
	*tchttp.BaseRequest
	
	// <p>【必填】设备分组id（需要和OsType匹配），下面是私有化场景下默认id：id-名称-操作系统1    全网终端    Win2    未分组终端    Win30000000    服务器    Win40000101    全网终端    Linux40000102    未分组终端    Linux40000103    服务器    Linux40000201    全网终端    macOS40000202    未分组终端    macOS40000203    服务器    macOS40000401    全网终端    Android40000402    未分组终端    Android40000501    全网终端    iOS40000502    未分组终端    iOSSaaS需要调用分组接口DescribeDeviceChildGroups获取对应分组id</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>【必填】系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本））(只支持32位)，需要和GroupId或者GroupIds匹配</p><p>枚举值：</p><ul><li>0： Windows</li><li>1： Linux</li><li>2： macOS</li><li>4： Android</li><li>5： iOS</li><li>-1： 全系统（SaaS一体化版本）</li></ul>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件参数（字段含义请参考接口返回值）  - Name, 类型String，支持操作：【eq，like，ilike】，支持排序  - UserName, 类型String，支持操作：【eq，like，ilike】，支持排序  - IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序  - MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序  - Ip, 类型String，支持操作：【eq，like，ilike】，支持排序  - Mid, 类型String，支持操作：【eq，like，ilike】，支持排序  ，支持排序分页参数  - PageNum 从1开始，小于等于0时使用默认参数 - PageSize 最大值5000，最好不超过100</p>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeDeviceHardwareInfoListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceHardwareInfoListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "OsType")
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceHardwareInfoListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceHardwareInfoListResponseParams struct {
	// <p>分页的data数据</p>
	Data *DescribeDeviceHardwareInfoListRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceHardwareInfoListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceHardwareInfoListResponseParams `json:"Response"`
}

func (r *DescribeDeviceHardwareInfoListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceHardwareInfoListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceHardwareInfoListRspData struct {
	// 分页数据
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 终端硬件信息数据数组
	Items []*DescribeDeviceHardwareInfoItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeDeviceInfoRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 终端id
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 查询类型  process_list network_list service_list
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeDeviceInfoRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 终端id
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 查询类型  process_list network_list service_list
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeDeviceInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Mid")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceInfoResponseParams struct {
	// 业务响应数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeDeviceInfoRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceInfoResponseParams `json:"Response"`
}

func (r *DescribeDeviceInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceInfoRspData struct {
	// 分页的具体数据对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList []*DeviceProcessInfo `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// 分页的具体数据对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	NetworkList []*DeviceNetworkInfo `json:"NetworkList,omitnil,omitempty" name:"NetworkList"`

	// 分页的具体数据对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceList []*DeviceServiceInfo `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`
}

type DescribeDeviceSecurityInfoData struct {
	// <p>防火墙状态</p><p>枚举值：</p><ul><li>0：未开启</li><li>1：已开启</li></ul>
	FirewallStatus *int64 `json:"FirewallStatus,omitnil,omitempty" name:"FirewallStatus"`

	// <p>实时防护状态</p><p>枚举值：</p><ul><li>0：未开启</li><li>1：部分开启</li><li>2：已开启</li><li>-1：未知</li></ul>
	RealTimeProtectionStatus *int64 `json:"RealTimeProtectionStatus,omitnil,omitempty" name:"RealTimeProtectionStatus"`

	// <p>系统修复引擎版本</p>
	SysRepVersion *string `json:"SysRepVersion,omitnil,omitempty" name:"SysRepVersion"`

	// <p>病毒库版本</p>
	VirusVer *string `json:"VirusVer,omitnil,omitempty" name:"VirusVer"`

	// <p>漏洞库版本</p>
	VulVersion *string `json:"VulVersion,omitnil,omitempty" name:"VulVersion"`
}

// Predefined struct for user
type DescribeDeviceSecurityInfoRequestParams struct {
	// <p>设备唯一标识符</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

type DescribeDeviceSecurityInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备唯一标识符</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

func (r *DescribeDeviceSecurityInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceSecurityInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mid")
	delete(f, "DomainInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceSecurityInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceSecurityInfoResponseParams struct {
	// <p>终端安全信息</p>
	Data *DescribeDeviceSecurityInfoData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceSecurityInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceSecurityInfoResponseParams `json:"Response"`
}

func (r *DescribeDeviceSecurityInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceSecurityInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceVirtualGroupsPageRsp struct {
	// 分页公共对象
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 终端自定义分组列表数据
	Items []*DeviceVirtualDeviceGroupsDetail `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeDeviceVirtualGroupsRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 滤条件、分页参数 <li>Name - String - 是否必填：否 - 操作符: like  - 排序支持：否- 按终端自定义分组过滤。</li> <li>DeviceVirtualGroupName - String - 是否必填：否 - 操作符: like  - 排序支持：否- 按终端自定义分组过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 非必填，自定义分组ids
	VirtualGroupIds []*int64 `json:"VirtualGroupIds,omitnil,omitempty" name:"VirtualGroupIds"`
}

type DescribeDeviceVirtualGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 滤条件、分页参数 <li>Name - String - 是否必填：否 - 操作符: like  - 排序支持：否- 按终端自定义分组过滤。</li> <li>DeviceVirtualGroupName - String - 是否必填：否 - 操作符: like  - 排序支持：否- 按终端自定义分组过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 非必填，自定义分组ids
	VirtualGroupIds []*int64 `json:"VirtualGroupIds,omitnil,omitempty" name:"VirtualGroupIds"`
}

func (r *DescribeDeviceVirtualGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceVirtualGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "OsType")
	delete(f, "VirtualGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceVirtualGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceVirtualGroupsResponseParams struct {
	// 查询终端自定义分组的Data数据
	Data *DescribeDeviceVirtualGroupsPageRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceVirtualGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceVirtualGroupsResponseParams `json:"Response"`
}

func (r *DescribeDeviceVirtualGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceVirtualGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDevicesPageRsp struct {
	// 数据分页信息
	Paging *Paging `json:"Paging,omitnil,omitempty" name:"Paging"`

	// 业务响应数据
	Items []*DeviceDetail `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeDevicesRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件参数（字段含义请参考接口返回值）</p><ul><li>Mid, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Name, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Itime, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>UserName, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>UserId, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Ip, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Tags，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>LocalIpList，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>SerialNum，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Version，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>StrVersion，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>RtpStatus，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>HostName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>GroupName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>CriticalVulListCount，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>RiskCount，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>VulVersion，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>Virusver，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>SysRepver，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>BaseBoardSn，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Os，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>ConnActiveTime，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>FirewallStatus，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>DomainName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>SysRepVersion，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>VirusVer，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Cpu，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Memory，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>HardDiskSize，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>AccountName，类型String，支持操作：【like.ilike】，支持排序</li><li>AccountGroupName，类型String，支持操作：【like.ilike】，支持排序</li><li>profile_{FieldId}，类型String，支持操作：【eq,like,ilike】，不支持排序，根据信息登记数据查询，其中{FieldId}为信息登记的id，可通过DescribeProfileFieldsMenu接口获取</li></ul><p>分页参数</p><ul><li>PageNum 从1开始，小于等于0时使用默认参数</li><li>PageSize 最大值5000，最好不超过100</li></ul>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>【和GroupIds必须有一个填写】设备分组id（需要和OsType匹配），下面是私有化场景下默认id：<br>id-名称-操作系统<br>1    全网终端    Win<br>2    未分组终端    Win<br>30000000    服务器    Win<br>40000101    全网终端    Linux<br>40000102    未分组终端    Linux<br>40000103    服务器    Linux<br>40000201    全网终端    macOS<br>40000202    未分组终端    macOS<br>40000203    服务器    macOS<br>40000401    全网终端    Android<br>40000402    未分组终端    Android<br>40000501    全网终端    iOS<br>40000502    未分组终端    iOS</p><p>SaaS需要调用分组接口DescribeDeviceChildGroups获取对应分组id</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)，需要和GroupId或者GroupIds匹配</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>在线状态 （2表示在线，0或者1表示离线）</p>
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// <p>过滤条件--兼容旧接口,参数同Condition</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序字段--兼容旧接口,参数同Condition</p>
	Sort *Sort `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>获取第几页--兼容旧接口,参数同Condition</p>
	PageNum *int64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`

	// <p>每页获取数--兼容旧接口,参数同Condition</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>授权状态： 4基础授权 5高级授权</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>【和GroupId必须有一个填写】设备分组id列表（需要和OsType匹配）</p>
	GroupIds []*int64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type DescribeDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件参数（字段含义请参考接口返回值）</p><ul><li>Mid, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Name, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Itime, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>UserName, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>UserId, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Ip, 类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Tags，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>LocalIpList，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>SerialNum，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Version，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>StrVersion，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>RtpStatus，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>HostName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>GroupName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>CriticalVulListCount，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>RiskCount，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>VulVersion，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>Virusver，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>SysRepver，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>BaseBoardSn，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Os，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>ConnActiveTime，类型String，支持操作：【eq，like，ilike】，<strong>不支持排序</strong></li><li>FirewallStatus，<strong>类型Int</strong>，支持操作：【eq】，<strong>不支持排序</strong></li><li>DomainName，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>SysRepVersion，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>VirusVer，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Cpu，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>Memory，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>HardDiskSize，类型String，支持操作：【eq，like，ilike】，支持排序</li><li>AccountName，类型String，支持操作：【like.ilike】，支持排序</li><li>AccountGroupName，类型String，支持操作：【like.ilike】，支持排序</li><li>profile_{FieldId}，类型String，支持操作：【eq,like,ilike】，不支持排序，根据信息登记数据查询，其中{FieldId}为信息登记的id，可通过DescribeProfileFieldsMenu接口获取</li></ul><p>分页参数</p><ul><li>PageNum 从1开始，小于等于0时使用默认参数</li><li>PageSize 最大值5000，最好不超过100</li></ul>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>【和GroupIds必须有一个填写】设备分组id（需要和OsType匹配），下面是私有化场景下默认id：<br>id-名称-操作系统<br>1    全网终端    Win<br>2    未分组终端    Win<br>30000000    服务器    Win<br>40000101    全网终端    Linux<br>40000102    未分组终端    Linux<br>40000103    服务器    Linux<br>40000201    全网终端    macOS<br>40000202    未分组终端    macOS<br>40000203    服务器    macOS<br>40000401    全网终端    Android<br>40000402    未分组终端    Android<br>40000501    全网终端    iOS<br>40000502    未分组终端    iOS</p><p>SaaS需要调用分组接口DescribeDeviceChildGroups获取对应分组id</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)，需要和GroupId或者GroupIds匹配</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>在线状态 （2表示在线，0或者1表示离线）</p>
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// <p>过滤条件--兼容旧接口,参数同Condition</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序字段--兼容旧接口,参数同Condition</p>
	Sort *Sort `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>获取第几页--兼容旧接口,参数同Condition</p>
	PageNum *int64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`

	// <p>每页获取数--兼容旧接口,参数同Condition</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>授权状态： 4基础授权 5高级授权</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>【和GroupId必须有一个填写】设备分组id列表（需要和OsType匹配）</p>
	GroupIds []*int64 `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

func (r *DescribeDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "GroupId")
	delete(f, "OsType")
	delete(f, "OnlineStatus")
	delete(f, "Filters")
	delete(f, "Sort")
	delete(f, "PageNum")
	delete(f, "PageSize")
	delete(f, "Status")
	delete(f, "GroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDevicesResponseParams struct {
	// <p>分页的data数据</p>
	Data *DescribeDevicesPageRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDevicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDevicesResponseParams `json:"Response"`
}

func (r *DescribeDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDirectAccountGroupResourcesRequestParams struct {
	// 账户组Id(只支持32位)
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type DescribeDirectAccountGroupResourcesRequest struct {
	*tchttp.BaseRequest
	
	// 账户组Id(只支持32位)
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

func (r *DescribeDirectAccountGroupResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDirectAccountGroupResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AccountGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDirectAccountGroupResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDirectAccountGroupResourcesResponseParams struct {
	// 查询的数据集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeAccountResourcesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDirectAccountGroupResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDirectAccountGroupResourcesResponseParams `json:"Response"`
}

func (r *DescribeDirectAccountGroupResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDirectAccountGroupResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeINacNetDeviceListData struct {
	// <p>总数</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>网络设备列表</p>
	NetDeviceList []*NetDeviceDetail `json:"NetDeviceList,omitnil,omitempty" name:"NetDeviceList"`

	// <p>Radius列表</p>
	RadiusList []*NetDevRadiusInfo `json:"RadiusList,omitnil,omitempty" name:"RadiusList"`
}

// Predefined struct for user
type DescribeINacNetDeviceListRequestParams struct {
	// <p>分页查询条件</p>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeINacNetDeviceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页查询条件</p>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeINacNetDeviceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeINacNetDeviceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeINacNetDeviceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeINacNetDeviceListResponseParams struct {
	// <p>返回数据</p>
	Data *DescribeINacNetDeviceListData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeINacNetDeviceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeINacNetDeviceListResponseParams `json:"Response"`
}

func (r *DescribeINacNetDeviceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeINacNetDeviceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeLocalAccountAccountGroupsData struct {
	// <p>组Id(只支持32位)</p>
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type DescribeLocalAccountsData struct {
	// <p>uid，数据库中唯一</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>账号，登录账号</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>账号id，同Id字段</p>
	AccountId *int64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`

	// <p>账号所在的分组id</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>账号所在的分组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>账号所在的分组名称路径，用英文.分割</p>
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// <p>账号来源,0表示本地账号(只支持32位)</p>
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>账号状态,0禁用，1启用(只支持32位)</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>账号的创建时间</p>
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>账号的最后更新时间</p>
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`

	// <p>账号的扩展信息，包含邮箱、手机号、身份证、职位等信息</p>
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>用户风险等级，枚举：none, low, middle, high</p>
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// <p>所属组</p>
	AccountGroups []*DescribeLocalAccountAccountGroupsData `json:"AccountGroups,omitnil,omitempty" name:"AccountGroups"`

	// <p>绑定手机端设备数</p>
	MobileBindNum *int64 `json:"MobileBindNum,omitnil,omitempty" name:"MobileBindNum"`

	// <p>绑定Pc端设备数</p>
	PcBindNum *int64 `json:"PcBindNum,omitnil,omitempty" name:"PcBindNum"`

	// <p>账号在线状态 1：在线 2：离线</p>
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// <p>账号活跃状态 1：活跃 2：非活跃</p>
	ActiveStatus *int64 `json:"ActiveStatus,omitnil,omitempty" name:"ActiveStatus"`

	// <p>账号登录时间</p>
	LoginTime *string `json:"LoginTime,omitnil,omitempty" name:"LoginTime"`

	// <p>账号登出时间</p>
	LogoutTime *string `json:"LogoutTime,omitnil,omitempty" name:"LogoutTime"`
}

type DescribeLocalAccountsPage struct {
	// 公共分页对象
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// 获取账号列表响应的单个对象
	Items []*DescribeLocalAccountsData `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeLocalAccountsRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 查询条件：过滤或排序
	// 1、UserName，string类型，姓名
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 2、UserId，string类型，账户
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 3、Phone，string类型，手机号
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 4、Email，string类型，邮箱
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 获取账号的分组ID，不传默认获取全网根账号组
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// 是否仅展示当前目录下用户 1： 递归显示 2：仅显示当前目录下用户
	ShowFlag *int64 `json:"ShowFlag,omitnil,omitempty" name:"ShowFlag"`
}

type DescribeLocalAccountsRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 查询条件：过滤或排序
	// 1、UserName，string类型，姓名
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 2、UserId，string类型，账户
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 3、Phone，string类型，手机号
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	// 4、Email，string类型，邮箱
	// 是否必填：否
	// 过滤支持：是，支持eq、like、ilike
	// 排序支持：否
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 获取账号的分组ID，不传默认获取全网根账号组
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// 是否仅展示当前目录下用户 1： 递归显示 2：仅显示当前目录下用户
	ShowFlag *int64 `json:"ShowFlag,omitnil,omitempty" name:"ShowFlag"`
}

func (r *DescribeLocalAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLocalAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "AccountGroupId")
	delete(f, "ShowFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLocalAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLocalAccountsResponseParams struct {
	// 获取账号列表响应的分页对象
	Data *DescribeLocalAccountsPage `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLocalAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLocalAccountsResponseParams `json:"Response"`
}

func (r *DescribeLocalAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLocalAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProfileFieldsMenuRequestParams struct {
	// <p>查找自动填写字段</p>
	OnlyRule *bool `json:"OnlyRule,omitnil,omitempty" name:"OnlyRule"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

type DescribeProfileFieldsMenuRequest struct {
	*tchttp.BaseRequest
	
	// <p>查找自动填写字段</p>
	OnlyRule *bool `json:"OnlyRule,omitnil,omitempty" name:"OnlyRule"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

func (r *DescribeProfileFieldsMenuRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProfileFieldsMenuRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OnlyRule")
	delete(f, "DomainInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProfileFieldsMenuRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProfileFieldsMenuResponseParams struct {
	// <p>描述字段数据</p>
	Data *DescribeProfileFieldsRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProfileFieldsMenuResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProfileFieldsMenuResponseParams `json:"Response"`
}

func (r *DescribeProfileFieldsMenuResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProfileFieldsMenuResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeProfileFieldsRspData struct {
	// <p>详情item</p>
	Item []*ProfileFieldItem `json:"Item,omitnil,omitempty" name:"Item"`

	// <p>profile开关配置</p>
	ProfileTips *ProfileTips `json:"ProfileTips,omitnil,omitempty" name:"ProfileTips"`
}

type DescribePublicEncryptKeyData struct {
	// <p>返回公钥，base64编码后返回，使用需要base64解码</p>
	PublicEncryptKey *string `json:"PublicEncryptKey,omitnil,omitempty" name:"PublicEncryptKey"`
}

// Predefined struct for user
type DescribePublicEncryptKeyRequestParams struct {

}

type DescribePublicEncryptKeyRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribePublicEncryptKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicEncryptKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePublicEncryptKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicEncryptKeyResponseParams struct {
	// 获取公钥加密的key数据
	Data *DescribePublicEncryptKeyData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePublicEncryptKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribePublicEncryptKeyResponseParams `json:"Response"`
}

func (r *DescribePublicEncryptKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicEncryptKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourceGrantedAccountGroupsData struct {
	// <p>授权信息</p>
	Items []*GrantedAccountGroupItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeResourceGrantedAccountGroupsRequestParams struct {
	// 资源或资源组Id;
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeResourceGrantedAccountGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 资源或资源组Id;
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeResourceGrantedAccountGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedAccountGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGrantedAccountGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGrantedAccountGroupsResponseParams struct {
	// 查询的数据集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeResourceGrantedAccountGroupsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGrantedAccountGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGrantedAccountGroupsResponseParams `json:"Response"`
}

func (r *DescribeResourceGrantedAccountGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedAccountGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourceGrantedAccountsData struct {
	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>授权信息</p>
	Items []*GrantedAccountItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeResourceGrantedAccountsRequestParams struct {
	// 账户组Id(只支持32位)
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeResourceGrantedAccountsRequest struct {
	*tchttp.BaseRequest
	
	// 账户组Id(只支持32位)
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeResourceGrantedAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGrantedAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGrantedAccountsResponseParams struct {
	// 查询的数据集合
	Data *DescribeResourceGrantedAccountsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGrantedAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGrantedAccountsResponseParams `json:"Response"`
}

func (r *DescribeResourceGrantedAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourceGrantedVirtualGroupsData struct {
	// <p>授权信息</p>
	Items []*GrantedVirtualGroupItem `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeResourceGrantedVirtualGroupsRequestParams struct {
	// 资源ID
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源类型
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type DescribeResourceGrantedVirtualGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 资源ID
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源类型
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *DescribeResourceGrantedVirtualGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedVirtualGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceGrantedVirtualGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceGrantedVirtualGroupsResponseParams struct {
	// 查询的数据集合
	Data *DescribeResourceGrantedVirtualGroupsData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceGrantedVirtualGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceGrantedVirtualGroupsResponseParams `json:"Response"`
}

func (r *DescribeResourceGrantedVirtualGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceGrantedVirtualGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRootAccountGroupRequestParams struct {

}

type DescribeRootAccountGroupRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeRootAccountGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRootAccountGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRootAccountGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRootAccountGroupResponseParams struct {
	// 账号根分组响应详情
	Data *GetAccountGroupData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRootAccountGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRootAccountGroupResponseParams `json:"Response"`
}

func (r *DescribeRootAccountGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRootAccountGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSoftCensusListByDeviceData struct {
	// <p>终端用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>mac地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MacAddr *string `json:"MacAddr,omitnil,omitempty" name:"MacAddr"`

	// <p>终端计算机名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>终端组路径名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupNamePath *string `json:"GroupNamePath,omitnil,omitempty" name:"GroupNamePath"`

	// <p>IP地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>唯一标识Mid</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>企业账户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoaUserName *string `json:"IoaUserName,omitnil,omitempty" name:"IoaUserName"`

	// <p>终端分组Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>终端组名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>终端列表Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>软件数量(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SoftNum *int64 `json:"SoftNum,omitnil,omitempty" name:"SoftNum"`

	// <p>盗版风险（1=风险;2=未知）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PiracyRisk *int64 `json:"PiracyRisk,omitnil,omitempty" name:"PiracyRisk"`

	// <p>终端备注名</p>
	RemarkName *string `json:"RemarkName,omitnil,omitempty" name:"RemarkName"`
}

type DescribeSoftCensusListByDevicePageData struct {
	// 软件统计响应对象集合
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeSoftCensusListByDeviceData `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页公共对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`
}

// Predefined struct for user
type DescribeSoftCensusListByDeviceRequestParams struct {
	// 必填，终端分组ID
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios  ）；默认值0
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 过滤条件、分页参数   <li>Name - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，终端名。</li> 	<li>UserName - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，终端用户名。</li> 	<li>IoaUserName - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，最近登录账号。</li> 	<li>Ip - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，IP地址。</li> 	<li>MacAddr - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，MAC地址。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeSoftCensusListByDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 必填，终端分组ID
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios  ）；默认值0
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 过滤条件、分页参数   <li>Name - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，终端名。</li> 	<li>UserName - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，终端用户名。</li> 	<li>IoaUserName - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，最近登录账号。</li> 	<li>Ip - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，IP地址。</li> 	<li>MacAddr - String - 是否必填：否 - 操作符: eq,like,ilike  - 排序支持：否 - 备注：字段含义，MAC地址。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeSoftCensusListByDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSoftCensusListByDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "DomainInstanceId")
	delete(f, "OsType")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSoftCensusListByDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSoftCensusListByDeviceResponseParams struct {
	// 业务响应数据
	Data *DescribeSoftCensusListByDevicePageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSoftCensusListByDeviceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSoftCensusListByDeviceResponseParams `json:"Response"`
}

func (r *DescribeSoftCensusListByDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSoftCensusListByDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSoftwareInformationPageData struct {
	// 软件详情响应对象集合
	Items []*SoftwareInformationData `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页公共对象
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`
}

// Predefined struct for user
type DescribeSoftwareInformationRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>终端唯一标识Mid</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>过滤条件、分页参数</p><li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>0:win 2:mac</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type DescribeSoftwareInformationRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>终端唯一标识Mid</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>过滤条件、分页参数</p><li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// <p>0:win 2:mac</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *DescribeSoftwareInformationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSoftwareInformationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Mid")
	delete(f, "Condition")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSoftwareInformationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSoftwareInformationResponseParams struct {
	// <p>业务响应数据</p>
	Data *DescribeSoftwareInformationPageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSoftwareInformationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSoftwareInformationResponseParams `json:"Response"`
}

func (r *DescribeSoftwareInformationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSoftwareInformationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeVirtualAccountsData struct {
	// <p>Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>用户账号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>用户名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>账户分组Id(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>账户组名称</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>账户 ID（只支持 32 位）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountId *uint64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`

	// <p>账户源(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>状态(只支持32位)</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>账户namepath</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// <p>账户扩展信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>创建时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`

	// <p>多OU组信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccountGroups []*DescribeAccountAccountGroupsData `json:"AccountGroups,omitnil,omitempty" name:"AccountGroups"`

	// <p>绑定PC端数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PcBindNum *int64 `json:"PcBindNum,omitnil,omitempty" name:"PcBindNum"`

	// <p>绑定移动端数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MobileBindNum *int64 `json:"MobileBindNum,omitnil,omitempty" name:"MobileBindNum"`
}

type DescribeVirtualAccountsPageData struct {
	// <p>分页公共对象</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Page *Paging `json:"Page,omitnil,omitempty" name:"Page"`

	// <p>列表虚拟组的账户分页数据集合</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DescribeVirtualAccountsData `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeVirtualAccountsRequestParams struct {
	// <p>账户虚拟组Id(只支持32位)</p>
	VirtualGroupId *uint64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件、分页参数</p><li>UserName - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按用户名称过滤。</li><li>UserId - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按用户账号过滤。</li><li>Phone - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按电话过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type DescribeVirtualAccountsRequest struct {
	*tchttp.BaseRequest
	
	// <p>账户虚拟组Id(只支持32位)</p>
	VirtualGroupId *uint64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// <p>过滤条件、分页参数</p><li>UserName - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按用户名称过滤。</li><li>UserId - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按用户账号过滤。</li><li>Phone - String - 是否必填：否 - 操作符: eq,like  - 排序支持：否- 按电话过滤。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *DescribeVirtualAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVirtualAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VirtualGroupId")
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVirtualAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVirtualAccountsResponseParams struct {
	// <p>业务响应数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data *DescribeVirtualAccountsPageData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVirtualAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVirtualAccountsResponseParams `json:"Response"`
}

func (r *DescribeVirtualAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVirtualAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeVirtualDevicesPageRsp struct {
	// 数据分页信息
	Paging *Paging `json:"Paging,omitnil,omitempty" name:"Paging"`

	// 设备列表
	Items []*DeviceDetail `json:"Items,omitnil,omitempty" name:"Items"`
}

// Predefined struct for user
type DescribeVirtualDevicesRequestParams struct {
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件参数（字段含义请参考接口返回值）- Mid, 类型String，支持操作：【eq，like，ilike】，支持排序- Name, 类型String，支持操作：【eq，like，ilike】，支持排序- Itime, 类型String，支持操作：【eq，like，ilike】，支持排序- UserName, 类型String，支持操作：【eq，like，ilike】，支持排序- MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序- UserId, 类型String，支持操作：【eq，like，ilike】，支持排序- Ip, 类型String，支持操作：【eq，like，ilike】，支持排序- Tags，类型String，支持操作：【eq，like，ilike】，支持排序- LocalIpList，类型String，支持操作：【eq，like，ilike】，支持排序- SerialNum，类型String，支持操作：【eq，like，ilike】，支持排序- Version，类型String，支持操作：【eq，like，ilike】，支持排序- StrVersion，类型String，支持操作：【eq，like，ilike】，支持排序- RtpStatus，类型String，支持操作：【eq，like，ilike】，**不支持排序**- HostName，类型String，支持操作：【eq，like，ilike】，支持排序- IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序- GroupName，类型String，支持操作：【eq，like，ilike】，支持排序- CriticalVulListCount，**类型Int**，支持操作：【eq】，**不支持排序**- RiskCount，**类型Int**，支持操作：【eq】，**不支持排序**- VulVersion，类型String，支持操作：【eq，like，ilike】，**不支持排序**- Virusver，类型String，支持操作：【eq，like，ilike】，**不支持排序**- SysRepver，类型String，支持操作：【eq，like，ilike】，**不支持排序**- BaseBoardSn，类型String，支持操作：【eq，like，ilike】，支持排序- Os，类型String，支持操作：【eq，like，ilike】，支持排序- ConnActiveTime，类型String，支持操作：【eq，like，ilike】，**不支持排序**- FirewallStatus，**类型Int**，支持操作：【eq】，**不支持排序**- ProfileName，类型String，支持操作：【eq，like，ilike】，支持排序- DomainName，类型String，支持操作：【eq，like，ilike】，支持排序- SysRepVersion，类型String，支持操作：【eq，like，ilike】，支持排序- VirusVer，类型String，支持操作：【eq，like，ilike】，支持排序- Cpu，类型String，支持操作：【eq，like，ilike】，支持排序- Memory，类型String，支持操作：【eq，like，ilike】，支持排序- HardDiskSize，类型String，支持操作：【eq，like，ilike】，支持排序- HardwareChangeCount，**类型Int**，支持操作：【eq】，支持排序- AccountName，类型String，支持操作：【like.ilike】，支持排序- AccountGroupName，类型String，支持操作：【like.ilike】，支持排序- ScreenRecordingPermission，**类型Int**，支持操作：【eq】，支持排序- DiskAccessPermission，**类型Int**，支持操作：【eq】，支持排序分页参数- PageNum 从1开始，小于等于0时使用默认参数- PageSize 最大值5000，最好不超过100
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 终端自定义分组ID（0：获取租户全部自定义分组下的终端数据；其他值：获取具体ID分组下的终端数据）
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 选填，在线状态 （2表示在线，0或者1表示离线）
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`
}

type DescribeVirtualDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 过滤条件参数（字段含义请参考接口返回值）- Mid, 类型String，支持操作：【eq，like，ilike】，支持排序- Name, 类型String，支持操作：【eq，like，ilike】，支持排序- Itime, 类型String，支持操作：【eq，like，ilike】，支持排序- UserName, 类型String，支持操作：【eq，like，ilike】，支持排序- MacAddr, 类型String，支持操作：【eq，like，ilike】，支持排序- UserId, 类型String，支持操作：【eq，like，ilike】，支持排序- Ip, 类型String，支持操作：【eq，like，ilike】，支持排序- Tags，类型String，支持操作：【eq，like，ilike】，支持排序- LocalIpList，类型String，支持操作：【eq，like，ilike】，支持排序- SerialNum，类型String，支持操作：【eq，like，ilike】，支持排序- Version，类型String，支持操作：【eq，like，ilike】，支持排序- StrVersion，类型String，支持操作：【eq，like，ilike】，支持排序- RtpStatus，类型String，支持操作：【eq，like，ilike】，**不支持排序**- HostName，类型String，支持操作：【eq，like，ilike】，支持排序- IoaUserName，类型String，支持操作：【eq，like，ilike】，支持排序- GroupName，类型String，支持操作：【eq，like，ilike】，支持排序- CriticalVulListCount，**类型Int**，支持操作：【eq】，**不支持排序**- RiskCount，**类型Int**，支持操作：【eq】，**不支持排序**- VulVersion，类型String，支持操作：【eq，like，ilike】，**不支持排序**- Virusver，类型String，支持操作：【eq，like，ilike】，**不支持排序**- SysRepver，类型String，支持操作：【eq，like，ilike】，**不支持排序**- BaseBoardSn，类型String，支持操作：【eq，like，ilike】，支持排序- Os，类型String，支持操作：【eq，like，ilike】，支持排序- ConnActiveTime，类型String，支持操作：【eq，like，ilike】，**不支持排序**- FirewallStatus，**类型Int**，支持操作：【eq】，**不支持排序**- ProfileName，类型String，支持操作：【eq，like，ilike】，支持排序- DomainName，类型String，支持操作：【eq，like，ilike】，支持排序- SysRepVersion，类型String，支持操作：【eq，like，ilike】，支持排序- VirusVer，类型String，支持操作：【eq，like，ilike】，支持排序- Cpu，类型String，支持操作：【eq，like，ilike】，支持排序- Memory，类型String，支持操作：【eq，like，ilike】，支持排序- HardDiskSize，类型String，支持操作：【eq，like，ilike】，支持排序- HardwareChangeCount，**类型Int**，支持操作：【eq】，支持排序- AccountName，类型String，支持操作：【like.ilike】，支持排序- AccountGroupName，类型String，支持操作：【like.ilike】，支持排序- ScreenRecordingPermission，**类型Int**，支持操作：【eq】，支持排序- DiskAccessPermission，**类型Int**，支持操作：【eq】，支持排序分页参数- PageNum 从1开始，小于等于0时使用默认参数- PageSize 最大值5000，最好不超过100
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 终端自定义分组ID（0：获取租户全部自定义分组下的终端数据；其他值：获取具体ID分组下的终端数据）
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 选填，在线状态 （2表示在线，0或者1表示离线）
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`
}

func (r *DescribeVirtualDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVirtualDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainInstanceId")
	delete(f, "Condition")
	delete(f, "DeviceVirtualGroupId")
	delete(f, "OsType")
	delete(f, "OnlineStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVirtualDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVirtualDevicesResponseParams struct {
	// 返回的具体Data数据
	Data *DescribeVirtualDevicesPageRsp `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVirtualDevicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVirtualDevicesResponseParams `json:"Response"`
}

func (r *DescribeVirtualDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVirtualDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeviceDetail struct {
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备唯一标识码，在ioa中每个设备有唯一标识码</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>终端名（设备名）</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备所在分组ID</p>
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>OS平台，0：Windows 、1： Linux、 2：macOS 、4： Android、 5: iOS。默认是0</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>设备IP地址（出口IP）</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>在线状态，2：在线、0或者1:离线</p>
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// <p>客户端版本号-大整数</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>客户端版本号-点分字符串</p>
	StrVersion *string `json:"StrVersion,omitnil,omitempty" name:"StrVersion"`

	// <p>首次在线时间</p>
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>最后一次在线时间</p>
	ConnActiveTime *string `json:"ConnActiveTime,omitnil,omitempty" name:"ConnActiveTime"`

	// <p>设备是否加锁 ，1：锁定 0或者2：未锁定。</p>
	Locked *int64 `json:"Locked,omitnil,omitempty" name:"Locked"`

	// <p>设备本地IP列表, 包括IP</p>
	LocalIpList *string `json:"LocalIpList,omitnil,omitempty" name:"LocalIpList"`

	// <p>宿主机id（需要宿主机也安装iOA才能显示）</p>
	HostId *int64 `json:"HostId,omitnil,omitempty" name:"HostId"`

	// <p>设备所属分组名</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备所属分组路径</p>
	GroupNamePath *string `json:"GroupNamePath,omitnil,omitempty" name:"GroupNamePath"`

	// <p>未修复高危漏洞数(只支持32位)</p>
	CriticalVulListCount *int64 `json:"CriticalVulListCount,omitnil,omitempty" name:"CriticalVulListCount"`

	// <p>操作系统名称</p>
	Os *string `json:"Os,omitnil,omitempty" name:"Os"`

	// <p>操作系统位数</p>
	OsBits *int64 `json:"OsBits,omitnil,omitempty" name:"OsBits"`

	// <p>操作系统版本</p>
	OsVersion *string `json:"OsVersion,omitnil,omitempty" name:"OsVersion"`

	// <p>操作系统语言</p>
	OsLanguage *string `json:"OsLanguage,omitnil,omitempty" name:"OsLanguage"`

	// <p>操作系统安装时间</p>
	OsInstallDate *string `json:"OsInstallDate,omitnil,omitempty" name:"OsInstallDate"`

	// <p>设备名，和Name相同</p>
	ComputerName *string `json:"ComputerName,omitnil,omitempty" name:"ComputerName"`

	// <p>登录域名</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>MAC地址</p>
	MacAddr *string `json:"MacAddr,omitnil,omitempty" name:"MacAddr"`

	// <p>漏洞数</p>
	VulCount *int64 `json:"VulCount,omitnil,omitempty" name:"VulCount"`

	// <p>病毒风险数</p>
	RiskCount *int64 `json:"RiskCount,omitnil,omitempty" name:"RiskCount"`

	// <p>病毒库版本</p>
	VirusVer *string `json:"VirusVer,omitnil,omitempty" name:"VirusVer"`

	// <p>漏洞库版本</p>
	VulVersion *string `json:"VulVersion,omitnil,omitempty" name:"VulVersion"`

	// <p>系统修复引擎版本</p>
	SysRepVersion *string `json:"SysRepVersion,omitnil,omitempty" name:"SysRepVersion"`

	// <p>高危补丁列表</p>
	VulCriticalList []*string `json:"VulCriticalList,omitnil,omitempty" name:"VulCriticalList"`

	// <p>标签</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>终端用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>防火墙状态，不等于0表示开启</p>
	FirewallStatus *int64 `json:"FirewallStatus,omitnil,omitempty" name:"FirewallStatus"`

	// <p>SN序列号</p>
	SerialNum *string `json:"SerialNum,omitnil,omitempty" name:"SerialNum"`

	// <p>设备管控策略版本</p>
	DeviceStrategyVer *string `json:"DeviceStrategyVer,omitnil,omitempty" name:"DeviceStrategyVer"`

	// <p>NGN策略版本</p>
	NGNStrategyVer *string `json:"NGNStrategyVer,omitnil,omitempty" name:"NGNStrategyVer"`

	// <p>最近登录账户的账号(账号系统用户账号)</p>
	IOAUserName *string `json:"IOAUserName,omitnil,omitempty" name:"IOAUserName"`

	// <p>设备管控新策略</p>
	DeviceNewStrategyVer *string `json:"DeviceNewStrategyVer,omitnil,omitempty" name:"DeviceNewStrategyVer"`

	// <p>NGN策略新版本</p>
	NGNNewStrategyVer *string `json:"NGNNewStrategyVer,omitnil,omitempty" name:"NGNNewStrategyVer"`

	// <p>宿主机名称（需要宿主机也安装iOA才能显示）</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// <p>信息登记数据</p>
	Profiles []*DeviceProfile `json:"Profiles,omitnil,omitempty" name:"Profiles"`

	// <p>主板序列号</p>
	BaseBoardSn *string `json:"BaseBoardSn,omitnil,omitempty" name:"BaseBoardSn"`

	// <p>绑定账户名称</p>
	AccountUsers *string `json:"AccountUsers,omitnil,omitempty" name:"AccountUsers"`

	// <p>身份策略版本</p>
	IdentityStrategyVer *string `json:"IdentityStrategyVer,omitnil,omitempty" name:"IdentityStrategyVer"`

	// <p>身份策略新版本</p>
	IdentityNewStrategyVer *string `json:"IdentityNewStrategyVer,omitnil,omitempty" name:"IdentityNewStrategyVer"`

	// <p>最近登录账号部门</p>
	AccountGroupName *string `json:"AccountGroupName,omitnil,omitempty" name:"AccountGroupName"`

	// <p>最近登录账户的姓名(账号系统用户姓名)</p>
	AccountName *string `json:"AccountName,omitnil,omitempty" name:"AccountName"`

	// <p>账号组id</p>
	AccountGroupId *int64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>活跃状态 ，1： 活跃、 0： 不活跃</p>
	ActiveStatus *int64 `json:"ActiveStatus,omitnil,omitempty" name:"ActiveStatus"`

	// <p>最新登录时间</p>
	LatestLoginTime *string `json:"LatestLoginTime,omitnil,omitempty" name:"LatestLoginTime"`

	// <p>是否开启录屏权限，仅macOS， 0： 未开启 、1： 开启</p>
	ScreenRecordingPermission *int64 `json:"ScreenRecordingPermission,omitnil,omitempty" name:"ScreenRecordingPermission"`

	// <p>是否开启磁盘访问权限，仅macOS， 0： 未开启、 1： 开启</p>
	DiskAccessPermission *int64 `json:"DiskAccessPermission,omitnil,omitempty" name:"DiskAccessPermission"`

	// <p>安装状态（私有化：0: 已安装 1: 已卸载 ）（SaaS及一体化：0: 未知 1: 已安装 2: 已卸载）</p>
	InstallationStatus *int64 `json:"InstallationStatus,omitnil,omitempty" name:"InstallationStatus"`

	// <p>终端备注名</p>
	RemarkName *string `json:"RemarkName,omitnil,omitempty" name:"RemarkName"`

	// <p>BiosUUID（启动盘标识符）</p>
	BiosUuid *string `json:"BiosUuid,omitnil,omitempty" name:"BiosUuid"`
}

type DeviceDownloadTask struct {
	// 同步数据下载的url
	DownloadURL *string `json:"DownloadURL,omitnil,omitempty" name:"DownloadURL"`

	// 异步任务id，需要根据id去任务中心下载
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type DeviceGroupDetail struct {
	// <p>设备组id</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>设备组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>父节点id</p>
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>基于id的节点路径</p>
	IdPath *string `json:"IdPath,omitnil,omitempty" name:"IdPath"`

	// <p>基于名称的节点路径</p>
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// <p>分组锁定状态</p>
	Locked *int64 `json:"Locked,omitnil,omitempty" name:"Locked"`

	// <p>系统类型（0: win，1：linux，2: mac，4：android，5：ios   ）</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>排序</p>
	Sort *int64 `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>是否自动调整</p>
	FromAuto *int64 `json:"FromAuto,omitnil,omitempty" name:"FromAuto"`

	// <p>子节点数量</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>图标</p>
	Icon *string `json:"Icon,omitnil,omitempty" name:"Icon"`

	// <p>是否有ip</p>
	WithIp *int64 `json:"WithIp,omitnil,omitempty" name:"WithIp"`

	// <p>是否有组ip</p>
	HasIp *bool `json:"HasIp,omitnil,omitempty" name:"HasIp"`

	// <p>是否是叶子节点</p>
	IsLeaf *bool `json:"IsLeaf,omitnil,omitempty" name:"IsLeaf"`

	// <p>是否只读</p>
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`

	// <p>对应绑定的账号id</p>
	BindAccount *int64 `json:"BindAccount,omitnil,omitempty" name:"BindAccount"`

	// <p>绑定账号的用户名</p>
	BindAccountName *string `json:"BindAccountName,omitnil,omitempty" name:"BindAccountName"`
}

type DeviceNetworkCardBrief struct {
	// <p>MAC地址</p>
	MacAddress *string `json:"MacAddress,omitnil,omitempty" name:"MacAddress"`

	// <p>网卡名称</p>
	NetworkCardName *string `json:"NetworkCardName,omitnil,omitempty" name:"NetworkCardName"`

	// <p>网卡类型</p><p>枚举值：</p><ul><li>1： 物理网卡</li><li>2： 虚拟网卡</li></ul>
	NetworkCardType *int64 `json:"NetworkCardType,omitnil,omitempty" name:"NetworkCardType"`

	// <p>网卡状态</p><p>枚举值：</p><ul><li>1： 启用中</li><li>2： 未启用</li></ul>
	NetworkCardStatus *int64 `json:"NetworkCardStatus,omitnil,omitempty" name:"NetworkCardStatus"`

	// <p>IPv4地址</p>
	Ipv4Address *string `json:"Ipv4Address,omitnil,omitempty" name:"Ipv4Address"`

	// <p>IPv6地址</p>
	Ipv6Address *string `json:"Ipv6Address,omitnil,omitempty" name:"Ipv6Address"`
}

type DeviceNetworkInfo struct {
	// 本地地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalAddr *string `json:"LocalAddr,omitnil,omitempty" name:"LocalAddr"`

	// 本地端口
	// 注意：此字段可能返回 null，表示取不到有效值。
	LocalPort *int64 `json:"LocalPort,omitnil,omitempty" name:"LocalPort"`

	// 进程id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessId *int64 `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// 进程名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessName *string `json:"ProcessName,omitnil,omitempty" name:"ProcessName"`

	// 协议
	// 注意：此字段可能返回 null，表示取不到有效值。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 远程地址
	// 注意：此字段可能返回 null，表示取不到有效值。
	RemoteAddr *string `json:"RemoteAddr,omitnil,omitempty" name:"RemoteAddr"`

	// 远程端口
	// 注意：此字段可能返回 null，表示取不到有效值。
	RemotePort *int64 `json:"RemotePort,omitnil,omitempty" name:"RemotePort"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *int64 `json:"State,omitnil,omitempty" name:"State"`
}

type DeviceProcessInfo struct {
	// 命令行
	// 注意：此字段可能返回 null，表示取不到有效值。
	CmdLine *string `json:"CmdLine,omitnil,omitempty" name:"CmdLine"`

	// 内存
	// 注意：此字段可能返回 null，表示取不到有效值。
	Memory *string `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 进程id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessId *int64 `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// 启动用户
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`
}

type DeviceProfile struct {
	// <p>值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>属性ID(只支持32位)</p>
	FieldId *int64 `json:"FieldId,omitnil,omitempty" name:"FieldId"`

	// <p>设备唯一标识码</p>
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// <p>名称</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>类型(只支持32位)</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>可选数据</p>
	Options *string `json:"Options,omitnil,omitempty" name:"Options"`

	// <p>必填数据</p>
	IsMust *string `json:"IsMust,omitnil,omitempty" name:"IsMust"`

	// <p>必填数据</p>
	IsCustom *string `json:"IsCustom,omitnil,omitempty" name:"IsCustom"`
}

type DeviceServiceInfo struct {
	// 命令行
	// 注意：此字段可能返回 null，表示取不到有效值。
	CmdLine *string `json:"CmdLine,omitnil,omitempty" name:"CmdLine"`

	// 内存
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 进程id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessId *int64 `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// 启动类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartType *int64 `json:"StartType,omitnil,omitempty" name:"StartType"`

	// 状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// 启动用户
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`
}

type DeviceVideoCardBrief struct {
	// <p>显卡名称</p>
	VideoCardName *string `json:"VideoCardName,omitnil,omitempty" name:"VideoCardName"`
}

type DeviceVirtualDeviceGroupsDetail struct {
	// <p>终端自定义分组id</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>自定义分组名称</p>
	DeviceVirtualGroupName *string `json:"DeviceVirtualGroupName,omitnil,omitempty" name:"DeviceVirtualGroupName"`

	// <p>设备数</p>
	DeviceCount *int64 `json:"DeviceCount,omitnil,omitempty" name:"DeviceCount"`

	// <p>系统类型（0: win，1：linux，2: mac，4：android，5：ios  ）</p>
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// <p>创建时间</p>
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>更新时间</p>
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`
}

type DirectoryConfigData struct {
	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>目录对应身份源类型</p><p>枚举值：</p><ul><li>WeCom： 企业微信</li><li>Lark： 飞书</li><li>DingTalk： 钉钉</li><li>MicrosoftEntraID： 微软 AAD</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>企业目录名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>使用 JSON 字符串表示的配置信息</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否开启了定时同步</p>
	SyncEnable *bool `json:"SyncEnable,omitnil,omitempty" name:"SyncEnable"`

	// <p>定时同步的策略</p><p>枚举值：</p><ul><li>4hours： 按创建时间开始的每 4 小时</li><li>daily： 每日</li><li>weekly： 每周</li></ul>
	SyncPolicy *string `json:"SyncPolicy,omitnil,omitempty" name:"SyncPolicy"`

	// <p>JSON 字符串，针对不同类型的同步策略，提取对应不同的值</p>
	SyncPolicyParams *string `json:"SyncPolicyParams,omitnil,omitempty" name:"SyncPolicyParams"`

	// <p>是否配置了同步创建认证配置</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>对应 Config 的配置 ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>是否在登录页展示</p>
	DisplayOnLoginPage *bool `json:"DisplayOnLoginPage,omitnil,omitempty" name:"DisplayOnLoginPage"`

	// <p>名称多语言</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

type DirectoryConfigResultData struct {
	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>企业目录名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>身份源配置 ID</p>
	IdentifySourceId *string `json:"IdentifySourceId,omitnil,omitempty" name:"IdentifySourceId"`

	// <p>是否同步创建了认证配置</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>认证源配置 ID</p>
	AuthSourceId *string `json:"AuthSourceId,omitnil,omitempty" name:"AuthSourceId"`

	// <p>认证配置 ID</p>
	AuthConfigId *int64 `json:"AuthConfigId,omitnil,omitempty" name:"AuthConfigId"`

	// <p>认证策略 ID</p>
	AuthPolicyId *int64 `json:"AuthPolicyId,omitnil,omitempty" name:"AuthPolicyId"`

	// <p>认证支持的平台, PC 或 Mobile</p>
	AuthSupportPlatforms []*string `json:"AuthSupportPlatforms,omitnil,omitempty" name:"AuthSupportPlatforms"`

	// <p>认证方式，授权认证/扫码认证 等</p>
	AuthMethods []*string `json:"AuthMethods,omitnil,omitempty" name:"AuthMethods"`

	// <p>名称多语言支持</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

// Predefined struct for user
type ExportDeviceDownloadTaskRequestParams struct {
	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 分组id
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	//  在线状态 2 在线 0，1 离线
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// 导出顺序，接口返回的数据字段
	ExportOrder *string `json:"ExportOrder,omitnil,omitempty" name:"ExportOrder"`

	//  导出类型， 0：终端树；7:硬件信息列表导出；
	ExportType *int64 `json:"ExportType,omitnil,omitempty" name:"ExportType"`

	// 过滤条件。同DescribeDevices接口
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

type ExportDeviceDownloadTaskRequest struct {
	*tchttp.BaseRequest
	
	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`

	// 管理域实例ID，用于CAM管理域权限分配。若企业未进行管理域的划分，可直接传入根域"1"，此时表示针对当前企业的全部设备和账号进行接口CRUD，具体CRUD的影响范围限制于相应接口的入参。
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 分组id
	GroupId *int64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	//  在线状态 2 在线 0，1 离线
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// 导出顺序，接口返回的数据字段
	ExportOrder *string `json:"ExportOrder,omitnil,omitempty" name:"ExportOrder"`

	//  导出类型， 0：终端树；7:硬件信息列表导出；
	ExportType *int64 `json:"ExportType,omitnil,omitempty" name:"ExportType"`

	// 过滤条件。同DescribeDevices接口
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`
}

func (r *ExportDeviceDownloadTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportDeviceDownloadTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OsType")
	delete(f, "DomainInstanceId")
	delete(f, "GroupId")
	delete(f, "OnlineStatus")
	delete(f, "ExportOrder")
	delete(f, "ExportType")
	delete(f, "Condition")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportDeviceDownloadTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportDeviceDownloadTaskResponseParams struct {
	// 业务响应数据
	Data *DeviceDownloadTask `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportDeviceDownloadTaskResponse struct {
	*tchttp.BaseResponse
	Response *ExportDeviceDownloadTaskResponseParams `json:"Response"`
}

func (r *ExportDeviceDownloadTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportDeviceDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExportSoftwareDownloadUrlRspData struct {
	// 下载的url
	// 注意：此字段可能返回 null，表示取不到有效值。
	DownloadURL *string `json:"DownloadURL,omitnil,omitempty" name:"DownloadURL"`

	// 超过一定时间走异步任务
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type ExportSoftwareInformationListRequestParams struct {
	// 终端唯一标识Mid
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 过滤条件、分页参数
	// <li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 系统类型0:win 2:mac
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type ExportSoftwareInformationListRequest struct {
	*tchttp.BaseRequest
	
	// 终端唯一标识Mid
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 过滤条件、分页参数
	// <li>Name - String - 过滤支持：是 - 操作符:eq,like - 排序支持：是 。</li>
	Condition *Condition `json:"Condition,omitnil,omitempty" name:"Condition"`

	// 系统类型0:win 2:mac
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *ExportSoftwareInformationListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportSoftwareInformationListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Mid")
	delete(f, "Condition")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportSoftwareInformationListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportSoftwareInformationListResponseParams struct {
	// 业务响应数据
	Data *ExportSoftwareDownloadUrlRspData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportSoftwareInformationListResponse struct {
	*tchttp.BaseResponse
	Response *ExportSoftwareInformationListResponseParams `json:"Response"`
}

func (r *ExportSoftwareInformationListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportSoftwareInformationListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Filter struct {
	// 过滤字段
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// 过滤方式： eq:等于,net:不等于,like,nlike,gt:大于,lt:小于,egt:大于等于,elt:小于等于。具体支持哪些过滤方式，结合具体接口字段描述来定
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 过滤条件
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type FilterGroup struct {
	// Filters 条件过滤
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type GetAccountGroupData struct {
	// <p>分组名称全路径，点分格式</p>
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// <p>分组ID全路径，数组格式</p>
	IdPathArr []*int64 `json:"IdPathArr,omitnil,omitempty" name:"IdPathArr"`

	// <p>分组扩展信息</p>
	ExtraInfo *string `json:"ExtraInfo,omitnil,omitempty" name:"ExtraInfo"`

	// <p>最后更新时间</p>
	Utime *string `json:"Utime,omitnil,omitempty" name:"Utime"`

	// <p>当前分组的父分组ID</p>
	ParentId *uint64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>源账号组ID，该字段仅适用于第三方同步的组织架构，通过OrgId-Id构成源组织架构分组ID-现组织架构分组ID映射关系</p>
	OrgId *string `json:"OrgId,omitnil,omitempty" name:"OrgId"`

	// <p>分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分组ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>分组导入源(只支持32位)</p>
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>分组ID全路径，点分格式</p>
	IdPath *string `json:"IdPath,omitnil,omitempty" name:"IdPath"`

	// <p>创建时间</p>
	Itime *string `json:"Itime,omitnil,omitempty" name:"Itime"`

	// <p>父源账号组ID，该字段仅适用于第三方同步的组织架构</p>
	ParentOrgId *string `json:"ParentOrgId,omitnil,omitempty" name:"ParentOrgId"`

	// <p>导入信息,json格式</p>
	Import *string `json:"Import,omitnil,omitempty" name:"Import"`

	// <p>是否开启导入架构</p>
	ImportEnable *bool `json:"ImportEnable,omitnil,omitempty" name:"ImportEnable"`

	// <p>导入类型</p>
	ImportType *string `json:"ImportType,omitnil,omitempty" name:"ImportType"`

	// <p>miniIAMId，MiniIAM源才有</p>
	MiniIamId *string `json:"MiniIamId,omitnil,omitempty" name:"MiniIamId"`
}

type GrantResourceOperationByAccountGroups struct {
	// 操作类型: 1-增加授权 2-删除授权;
	OperationType *uint64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// 资源或资源组Id
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源类型 ,1:资源 2:资源组
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 过期时间,时间戳(秒)
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 分组id
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`
}

type GrantResourceOperationByAccounts struct {
	// 操作类型: 1-增加授权 2-删除授权;
	OperationType *uint64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// 资源或资源组Id
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源类型 ,1:资源 2:资源组
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 过期时间,时间戳(秒)
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 账号userid
	AccountUserId *string `json:"AccountUserId,omitnil,omitempty" name:"AccountUserId"`

	// 账号目录ID
	MenuId *uint64 `json:"MenuId,omitnil,omitempty" name:"MenuId"`
}

type GrantResourceOperationByVirtualGroups struct {
	// 操作类型: 1-增加授权 2-删除授权;
	OperationType *uint64 `json:"OperationType,omitnil,omitempty" name:"OperationType"`

	// 资源或资源组Id
	ResourceId *uint64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源类型 ,1:资源 2:资源组
	ResourceType *uint64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 过期时间,时间戳(秒)
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 分组id
	VirtualAccountGroupId *uint64 `json:"VirtualAccountGroupId,omitnil,omitempty" name:"VirtualAccountGroupId"`
}

// Predefined struct for user
type GrantResourcesByAccountGroupsRequestParams struct {
	//  
	Operations []*GrantResourceOperationByAccountGroups `json:"Operations,omitnil,omitempty" name:"Operations"`
}

type GrantResourcesByAccountGroupsRequest struct {
	*tchttp.BaseRequest
	
	//  
	Operations []*GrantResourceOperationByAccountGroups `json:"Operations,omitnil,omitempty" name:"Operations"`
}

func (r *GrantResourcesByAccountGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByAccountGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Operations")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GrantResourcesByAccountGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantResourcesByAccountGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GrantResourcesByAccountGroupsResponse struct {
	*tchttp.BaseResponse
	Response *GrantResourcesByAccountGroupsResponseParams `json:"Response"`
}

func (r *GrantResourcesByAccountGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByAccountGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantResourcesByAccountsRequestParams struct {
	//  
	Operations []*GrantResourceOperationByAccounts `json:"Operations,omitnil,omitempty" name:"Operations"`
}

type GrantResourcesByAccountsRequest struct {
	*tchttp.BaseRequest
	
	//  
	Operations []*GrantResourceOperationByAccounts `json:"Operations,omitnil,omitempty" name:"Operations"`
}

func (r *GrantResourcesByAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Operations")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GrantResourcesByAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantResourcesByAccountsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GrantResourcesByAccountsResponse struct {
	*tchttp.BaseResponse
	Response *GrantResourcesByAccountsResponseParams `json:"Response"`
}

func (r *GrantResourcesByAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantResourcesByVirtualGroupsRequestParams struct {
	//  
	Operations []*GrantResourceOperationByVirtualGroups `json:"Operations,omitnil,omitempty" name:"Operations"`
}

type GrantResourcesByVirtualGroupsRequest struct {
	*tchttp.BaseRequest
	
	//  
	Operations []*GrantResourceOperationByVirtualGroups `json:"Operations,omitnil,omitempty" name:"Operations"`
}

func (r *GrantResourcesByVirtualGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByVirtualGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Operations")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GrantResourcesByVirtualGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GrantResourcesByVirtualGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GrantResourcesByVirtualGroupsResponse struct {
	*tchttp.BaseResponse
	Response *GrantResourcesByVirtualGroupsResponseParams `json:"Response"`
}

func (r *GrantResourcesByVirtualGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GrantResourcesByVirtualGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GrantedAccountGroupItem struct {
	// <p>账户组Id</p>
	AccountGroupId *uint64 `json:"AccountGroupId,omitnil,omitempty" name:"AccountGroupId"`

	// <p>分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>所属分组Id</p>
	IdPathArray []*uint64 `json:"IdPathArray,omitnil,omitempty" name:"IdPathArray"`

	// <p>所属分组NamePathArray</p>
	NamePathArray []*string `json:"NamePathArray,omitnil,omitempty" name:"NamePathArray"`

	// <p>目录id</p>
	AccountCount *uint64 `json:"AccountCount,omitnil,omitempty" name:"AccountCount"`

	// <p>过期时间</p>
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>关联id</p>
	RelationId *uint64 `json:"RelationId,omitnil,omitempty" name:"RelationId"`
}

type GrantedAccountItem struct {
	// 账户Id
	AccountId *uint64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`

	// 用户UserId
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 用户名称
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 所属分组Id
	GroupId *uint64 `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组路劲GroupIdPathArray
	GroupIdPathArray []*uint64 `json:"GroupIdPathArray,omitnil,omitempty" name:"GroupIdPathArray"`

	// 所属分组NamePathArray
	GroupNamePathArray []*string `json:"GroupNamePathArray,omitnil,omitempty" name:"GroupNamePathArray"`

	// 目录id
	MenuId *uint64 `json:"MenuId,omitnil,omitempty" name:"MenuId"`

	// 过期时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 关联id
	RelationId *uint64 `json:"RelationId,omitnil,omitempty" name:"RelationId"`
}

type GrantedVirtualGroupItem struct {
	// 账户组Id
	VirtualGroupId *uint64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// 分组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 目录id
	AccountCount *uint64 `json:"AccountCount,omitnil,omitempty" name:"AccountCount"`

	// 过期时间
	ExpireTime *uint64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 关联id
	RelationId *uint64 `json:"RelationId,omitnil,omitempty" name:"RelationId"`
}

type I18nString struct {
	// <p>语言枚举</p><p>枚举值：</p><ul><li>zh-CN： 简体中文</li><li>en-US： 英文</li></ul>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// <p>这是一段业务字符串</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ModifyBusinessResourceRequestParams struct {
	// <p>业务资源所在的模块id，没有资源模块先创建资源模块(只支持32位)</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>业务资源优先级 1-65535(只支持32位)</p>
	Levels *int64 `json:"Levels,omitnil,omitempty" name:"Levels"`

	// <p>业务资源协议类型,3：所有,2：UDP，1：TCP(只支持32位)</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>业务资源地址(ip、域名、ip段)</p>
	ServiceAddress *string `json:"ServiceAddress,omitnil,omitempty" name:"ServiceAddress"`

	// <p>修改业务资源的id(只支持32位)</p>
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>业务资源名称，同一个资源模块下面不可重复</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务资源端口 all,1-65535</p>
	ServicePort *string `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>业务资源类型:ip,domain,ip_section，对应ip、域名、ip段</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>连通性检查测试间隔数值，最小为1，默认1(只支持32位)</p>
	ConnectivityCheckInterval *int64 `json:"ConnectivityCheckInterval,omitnil,omitempty" name:"ConnectivityCheckInterval"`

	// <p>连通性检查测试间隔单位 minutes/hours/days，默认hours</p>
	ConnectivityCheckIntervalUnit *string `json:"ConnectivityCheckIntervalUnit,omitnil,omitempty" name:"ConnectivityCheckIntervalUnit"`

	// <p>连通性检查开关，0-关闭 1-开启，默认1(只支持32位)</p>
	ConnectivityCheckSwitch *int64 `json:"ConnectivityCheckSwitch,omitnil,omitempty" name:"ConnectivityCheckSwitch"`

	// <p>资源描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否走代理,该参数不传，默认为0, 2：内外网直连，1：内网直连， 0：不启用代理配置(只支持32位)</p>
	DirectConn *int64 `json:"DirectConn,omitnil,omitempty" name:"DirectConn"`

	// <p>资源网络类型：1-内网资源 2-外网资源，默认1</p>
	ServiceNetwork *int64 `json:"ServiceNetwork,omitnil,omitempty" name:"ServiceNetwork"`

	// <p>URL审计证书ID列表，多个用分号分隔</p>
	URLAuditId *string `json:"URLAuditId,omitnil,omitempty" name:"URLAuditId"`

	// <p>URL审计开关：0-关闭 1-开启，默认0</p>
	URLAuditState *int64 `json:"URLAuditState,omitnil,omitempty" name:"URLAuditState"`

	// <p>URL审计路径，多个用分号分隔</p>
	URLPath *string `json:"URLPath,omitnil,omitempty" name:"URLPath"`

	// <p>是否启用L3网络：1-不启用 2-启用，默认1</p>
	WireGuardTunnel *int64 `json:"WireGuardTunnel,omitnil,omitempty" name:"WireGuardTunnel"`
}

type ModifyBusinessResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>业务资源所在的模块id，没有资源模块先创建资源模块(只支持32位)</p>
	AreaId *int64 `json:"AreaId,omitnil,omitempty" name:"AreaId"`

	// <p>业务资源优先级 1-65535(只支持32位)</p>
	Levels *int64 `json:"Levels,omitnil,omitempty" name:"Levels"`

	// <p>业务资源协议类型,3：所有,2：UDP，1：TCP(只支持32位)</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>业务资源地址(ip、域名、ip段)</p>
	ServiceAddress *string `json:"ServiceAddress,omitnil,omitempty" name:"ServiceAddress"`

	// <p>修改业务资源的id(只支持32位)</p>
	ServiceId *int64 `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>业务资源名称，同一个资源模块下面不可重复</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>业务资源端口 all,1-65535</p>
	ServicePort *string `json:"ServicePort,omitnil,omitempty" name:"ServicePort"`

	// <p>业务资源类型:ip,domain,ip_section，对应ip、域名、ip段</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>连通性检查测试间隔数值，最小为1，默认1(只支持32位)</p>
	ConnectivityCheckInterval *int64 `json:"ConnectivityCheckInterval,omitnil,omitempty" name:"ConnectivityCheckInterval"`

	// <p>连通性检查测试间隔单位 minutes/hours/days，默认hours</p>
	ConnectivityCheckIntervalUnit *string `json:"ConnectivityCheckIntervalUnit,omitnil,omitempty" name:"ConnectivityCheckIntervalUnit"`

	// <p>连通性检查开关，0-关闭 1-开启，默认1(只支持32位)</p>
	ConnectivityCheckSwitch *int64 `json:"ConnectivityCheckSwitch,omitnil,omitempty" name:"ConnectivityCheckSwitch"`

	// <p>资源描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否走代理,该参数不传，默认为0, 2：内外网直连，1：内网直连， 0：不启用代理配置(只支持32位)</p>
	DirectConn *int64 `json:"DirectConn,omitnil,omitempty" name:"DirectConn"`

	// <p>资源网络类型：1-内网资源 2-外网资源，默认1</p>
	ServiceNetwork *int64 `json:"ServiceNetwork,omitnil,omitempty" name:"ServiceNetwork"`

	// <p>URL审计证书ID列表，多个用分号分隔</p>
	URLAuditId *string `json:"URLAuditId,omitnil,omitempty" name:"URLAuditId"`

	// <p>URL审计开关：0-关闭 1-开启，默认0</p>
	URLAuditState *int64 `json:"URLAuditState,omitnil,omitempty" name:"URLAuditState"`

	// <p>URL审计路径，多个用分号分隔</p>
	URLPath *string `json:"URLPath,omitnil,omitempty" name:"URLPath"`

	// <p>是否启用L3网络：1-不启用 2-启用，默认1</p>
	WireGuardTunnel *int64 `json:"WireGuardTunnel,omitnil,omitempty" name:"WireGuardTunnel"`
}

func (r *ModifyBusinessResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBusinessResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AreaId")
	delete(f, "Levels")
	delete(f, "Protocol")
	delete(f, "ServiceAddress")
	delete(f, "ServiceId")
	delete(f, "ServiceName")
	delete(f, "ServicePort")
	delete(f, "ServiceType")
	delete(f, "ConnectivityCheckInterval")
	delete(f, "ConnectivityCheckIntervalUnit")
	delete(f, "ConnectivityCheckSwitch")
	delete(f, "Description")
	delete(f, "DirectConn")
	delete(f, "ServiceNetwork")
	delete(f, "URLAuditId")
	delete(f, "URLAuditState")
	delete(f, "URLPath")
	delete(f, "WireGuardTunnel")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBusinessResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBusinessResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBusinessResourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBusinessResourceResponseParams `json:"Response"`
}

func (r *ModifyBusinessResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBusinessResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCompanyDirectoryConfigRequestParams struct {
	// <p>企业目录类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>企业目录名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>使用 JSON 字符串表示的配置信息</p><p>调用此接口前，需要先调用DescribeCompanyDirectoryConfig获取完整的配置，然后对里面需要更新的配置进行修改，请求的时候必须传完整配置，否则可能导致配置缺失出现错误。如果是脱敏的信息，保持原样的脱敏格式提交，如果和脱敏格式不一致，会认为是新的配置值更新原有配置</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否开启定时同步</p>
	SyncEnable *bool `json:"SyncEnable,omitnil,omitempty" name:"SyncEnable"`

	// <p>定时同步的策略，枚举值：支持每4小时（4hours）/每日定时（daily）/每周定时（weekly）</p>
	SyncPolicy *string `json:"SyncPolicy,omitnil,omitempty" name:"SyncPolicy"`

	// <p>JSON 字符串，针对不同类型的同步策略，提取对应不同的值</p>
	SyncPolicyParams *string `json:"SyncPolicyParams,omitnil,omitempty" name:"SyncPolicyParams"`

	// <p>是否同步创建认证源</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>是否在登录页展示</p>
	DisplayOnLoginPage *bool `json:"DisplayOnLoginPage,omitnil,omitempty" name:"DisplayOnLoginPage"`

	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>名称多语言</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

type ModifyCompanyDirectoryConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>企业目录类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>企业目录名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>使用 JSON 字符串表示的配置信息</p><p>调用此接口前，需要先调用DescribeCompanyDirectoryConfig获取完整的配置，然后对里面需要更新的配置进行修改，请求的时候必须传完整配置，否则可能导致配置缺失出现错误。如果是脱敏的信息，保持原样的脱敏格式提交，如果和脱敏格式不一致，会认为是新的配置值更新原有配置</p>
	Config *string `json:"Config,omitnil,omitempty" name:"Config"`

	// <p>是否开启定时同步</p>
	SyncEnable *bool `json:"SyncEnable,omitnil,omitempty" name:"SyncEnable"`

	// <p>定时同步的策略，枚举值：支持每4小时（4hours）/每日定时（daily）/每周定时（weekly）</p>
	SyncPolicy *string `json:"SyncPolicy,omitnil,omitempty" name:"SyncPolicy"`

	// <p>JSON 字符串，针对不同类型的同步策略，提取对应不同的值</p>
	SyncPolicyParams *string `json:"SyncPolicyParams,omitnil,omitempty" name:"SyncPolicyParams"`

	// <p>是否同步创建认证源</p>
	CreateAuthConfig *bool `json:"CreateAuthConfig,omitnil,omitempty" name:"CreateAuthConfig"`

	// <p>是否在登录页展示</p>
	DisplayOnLoginPage *bool `json:"DisplayOnLoginPage,omitnil,omitempty" name:"DisplayOnLoginPage"`

	// <p>企业目录 ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>名称多语言</p>
	NameI18n []*I18nString `json:"NameI18n,omitnil,omitempty" name:"NameI18n"`
}

func (r *ModifyCompanyDirectoryConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCompanyDirectoryConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Type")
	delete(f, "Name")
	delete(f, "Config")
	delete(f, "SyncEnable")
	delete(f, "SyncPolicy")
	delete(f, "SyncPolicyParams")
	delete(f, "CreateAuthConfig")
	delete(f, "DisplayOnLoginPage")
	delete(f, "Id")
	delete(f, "Description")
	delete(f, "NameI18n")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCompanyDirectoryConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCompanyDirectoryConfigResponseParams struct {
	// <p>编辑企业目录配置的结果</p>
	Data *DirectoryConfigResultData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCompanyDirectoryConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCompanyDirectoryConfigResponseParams `json:"Response"`
}

func (r *ModifyCompanyDirectoryConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCompanyDirectoryConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyDeliveryServerData struct {
	// <p>服务器ID</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

// Predefined struct for user
type ModifyDeliveryServerRequestParams struct {
	// <p>编辑的数据内容</p>
	Data *DeliverServerItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type ModifyDeliveryServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>编辑的数据内容</p>
	Data *DeliverServerItem `json:"Data,omitnil,omitempty" name:"Data"`
}

func (r *ModifyDeliveryServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeliveryServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Data")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeliveryServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeliveryServerResponseParams struct {
	// <p>转发服务器返回内容</p>
	Data *ModifyDeliveryServerData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeliveryServerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeliveryServerResponseParams `json:"Response"`
}

func (r *ModifyDeliveryServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeliveryServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyDeliveryStrategyData struct {
	// <p>策略ID</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

// Predefined struct for user
type ModifyDeliveryStrategyRequestParams struct {
	// <p>策略名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>转发日志类型列表 身份安全:&quot;040201000000&quot;,资源访问日志:&quot;040203000000&quot;,客户端操作日志:&quot;040202000000&quot;,终端安全日志:&quot;040205000000&quot;,终端管控日志:&quot;040206000000&quot;,终端合规日志:&quot;040207000000&quot;,license授权日志:&quot;040212000000&quot;</p>
	LogTypes []*string `json:"LogTypes,omitnil,omitempty" name:"LogTypes"`

	// <p>转发方式 0:syslog, 2:kafka, 3:http(只支持32位)</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>转发服务器id(只支持32位)</p>
	ConfigId *int64 `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>转发策略描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>转发策略id 创建时传递 编辑时候无需传递(只支持32位)</p>
	ID *int64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type ModifyDeliveryStrategyRequest struct {
	*tchttp.BaseRequest
	
	// <p>策略名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>转发日志类型列表 身份安全:&quot;040201000000&quot;,资源访问日志:&quot;040203000000&quot;,客户端操作日志:&quot;040202000000&quot;,终端安全日志:&quot;040205000000&quot;,终端管控日志:&quot;040206000000&quot;,终端合规日志:&quot;040207000000&quot;,license授权日志:&quot;040212000000&quot;</p>
	LogTypes []*string `json:"LogTypes,omitnil,omitempty" name:"LogTypes"`

	// <p>转发方式 0:syslog, 2:kafka, 3:http(只支持32位)</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>转发服务器id(只支持32位)</p>
	ConfigId *int64 `json:"ConfigId,omitnil,omitempty" name:"ConfigId"`

	// <p>转发策略描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否开启</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>转发策略id 创建时传递 编辑时候无需传递(只支持32位)</p>
	ID *int64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *ModifyDeliveryStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeliveryStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "LogTypes")
	delete(f, "Type")
	delete(f, "ConfigId")
	delete(f, "Description")
	delete(f, "Enabled")
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeliveryStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeliveryStrategyResponseParams struct {
	// <p>策略返回内容</p>
	Data *ModifyDeliveryStrategyData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeliveryStrategyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeliveryStrategyResponseParams `json:"Response"`
}

func (r *ModifyDeliveryStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeliveryStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceTrustStatusRequestParams struct {
	// <p>设备状态，1表示拉黑，0表示加白</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备MID列表</p>
	DeviceIDList []*string `json:"DeviceIDList,omitnil,omitempty" name:"DeviceIDList"`

	// <p>设备拉黑有效期，UnixTime, 单位是 ms,0表示永久有效，默认值是0</p>
	BlackStatusDeadline *int64 `json:"BlackStatusDeadline,omitnil,omitempty" name:"BlackStatusDeadline"`

	// <p>DescribeAccuserList返回的Id 列表</p>
	IdList []*int64 `json:"IdList,omitnil,omitempty" name:"IdList"`

	// <p>默认值：0，根据id更新，1根据DeviceIDList</p>
	UpdateFlags *int64 `json:"UpdateFlags,omitnil,omitempty" name:"UpdateFlags"`
}

type ModifyDeviceTrustStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备状态，1表示拉黑，0表示加白</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>设备MID列表</p>
	DeviceIDList []*string `json:"DeviceIDList,omitnil,omitempty" name:"DeviceIDList"`

	// <p>设备拉黑有效期，UnixTime, 单位是 ms,0表示永久有效，默认值是0</p>
	BlackStatusDeadline *int64 `json:"BlackStatusDeadline,omitnil,omitempty" name:"BlackStatusDeadline"`

	// <p>DescribeAccuserList返回的Id 列表</p>
	IdList []*int64 `json:"IdList,omitnil,omitempty" name:"IdList"`

	// <p>默认值：0，根据id更新，1根据DeviceIDList</p>
	UpdateFlags *int64 `json:"UpdateFlags,omitnil,omitempty" name:"UpdateFlags"`
}

func (r *ModifyDeviceTrustStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceTrustStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Status")
	delete(f, "DeviceIDList")
	delete(f, "BlackStatusDeadline")
	delete(f, "IdList")
	delete(f, "UpdateFlags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeviceTrustStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceTrustStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeviceTrustStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeviceTrustStatusResponseParams `json:"Response"`
}

func (r *ModifyDeviceTrustStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceTrustStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyINacNetDevConfigRequestParams struct {
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>CoA端口</p>
	CoAPort *int64 `json:"CoAPort,omitnil,omitempty" name:"CoAPort"`

	// <p>开启能力类型（1:访客wifi, 2:员工wifi, 3:有线）</p>
	UseType []*int64 `json:"UseType,omitnil,omitempty" name:"UseType"`

	// <p>认证地址</p>
	AuthAddress *string `json:"AuthAddress,omitnil,omitempty" name:"AuthAddress"`

	// <p>用户名字段</p>
	UsernameField *string `json:"UsernameField,omitnil,omitempty" name:"UsernameField"`

	// <p>密码字段</p>
	PasswordField *string `json:"PasswordField,omitnil,omitempty" name:"PasswordField"`

	// <p>品牌</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>自定义字段</p>
	CustomField *string `json:"CustomField,omitnil,omitempty" name:"CustomField"`
}

type ModifyINacNetDevConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>CoA端口</p>
	CoAPort *int64 `json:"CoAPort,omitnil,omitempty" name:"CoAPort"`

	// <p>开启能力类型（1:访客wifi, 2:员工wifi, 3:有线）</p>
	UseType []*int64 `json:"UseType,omitnil,omitempty" name:"UseType"`

	// <p>认证地址</p>
	AuthAddress *string `json:"AuthAddress,omitnil,omitempty" name:"AuthAddress"`

	// <p>用户名字段</p>
	UsernameField *string `json:"UsernameField,omitnil,omitempty" name:"UsernameField"`

	// <p>密码字段</p>
	PasswordField *string `json:"PasswordField,omitnil,omitempty" name:"PasswordField"`

	// <p>品牌</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>自定义字段</p>
	CustomField *string `json:"CustomField,omitnil,omitempty" name:"CustomField"`
}

func (r *ModifyINacNetDevConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyINacNetDevConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "Ip")
	delete(f, "Mac")
	delete(f, "CoAPort")
	delete(f, "UseType")
	delete(f, "AuthAddress")
	delete(f, "UsernameField")
	delete(f, "PasswordField")
	delete(f, "Brand")
	delete(f, "CustomField")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyINacNetDevConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyINacNetDevConfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyINacNetDevConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyINacNetDevConfigResponseParams `json:"Response"`
}

func (r *ModifyINacNetDevConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyINacNetDevConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyVirtualDeviceGroupsReqItem struct {
	// 设备mid
	DeviceMid *string `json:"DeviceMid,omitnil,omitempty" name:"DeviceMid"`

	// 操作标识  0:删除设备 1:添加设备
	Operation *int64 `json:"Operation,omitnil,omitempty" name:"Operation"`
}

// Predefined struct for user
type ModifyVirtualDeviceGroupsRequestParams struct {
	// 必填，操作的设备列表数据
	DeviceList []*ModifyVirtualDeviceGroupsReqItem `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 添加到的终端自定义分组id。和DeviceVirtualGroupIds互斥，必填其一，优先使用本参数
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 要添加的终端自定义分组id列表
	DeviceVirtualGroupIds []*int64 `json:"DeviceVirtualGroupIds,omitnil,omitempty" name:"DeviceVirtualGroupIds"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type ModifyVirtualDeviceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 必填，操作的设备列表数据
	DeviceList []*ModifyVirtualDeviceGroupsReqItem `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`

	// 添加到的终端自定义分组id。和DeviceVirtualGroupIds互斥，必填其一，优先使用本参数
	DeviceVirtualGroupId *int64 `json:"DeviceVirtualGroupId,omitnil,omitempty" name:"DeviceVirtualGroupId"`

	// 要添加的终端自定义分组id列表
	DeviceVirtualGroupIds []*int64 `json:"DeviceVirtualGroupIds,omitnil,omitempty" name:"DeviceVirtualGroupIds"`

	// 系统类型（0: win，1：linux，2: mac，4：android，5：ios，-1：全系统（SaaS一体化版本） ； 不传默认为0）(只支持32位)
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

func (r *ModifyVirtualDeviceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVirtualDeviceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceList")
	delete(f, "DomainInstanceId")
	delete(f, "DeviceVirtualGroupId")
	delete(f, "DeviceVirtualGroupIds")
	delete(f, "OsType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyVirtualDeviceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyVirtualDeviceGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyVirtualDeviceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyVirtualDeviceGroupsResponseParams `json:"Response"`
}

func (r *ModifyVirtualDeviceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyVirtualDeviceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NetDevRadiusInfo struct {
	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>员工认证端口</p>
	EmployeeAuthPort *int64 `json:"EmployeeAuthPort,omitnil,omitempty" name:"EmployeeAuthPort"`

	// <p>员工计费端口</p>
	EmployeeAccountingPort *int64 `json:"EmployeeAccountingPort,omitnil,omitempty" name:"EmployeeAccountingPort"`

	// <p>访客认证端口</p>
	GuestAuthPort *int64 `json:"GuestAuthPort,omitnil,omitempty" name:"GuestAuthPort"`

	// <p>访客计费端口</p>
	GuestAccountingPort *int64 `json:"GuestAccountingPort,omitnil,omitempty" name:"GuestAccountingPort"`

	// <p>有线计费端口</p>
	WiredAccountingPort *int64 `json:"WiredAccountingPort,omitnil,omitempty" name:"WiredAccountingPort"`

	// <p>有线认证端口</p>
	WiredAuthPort *int64 `json:"WiredAuthPort,omitnil,omitempty" name:"WiredAuthPort"`
}

type NetDeviceDetail struct {
	// <p>设备ID</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>IP地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>MAC地址</p>
	Mac *string `json:"Mac,omitnil,omitempty" name:"Mac"`

	// <p>CoA端口</p>
	CoAPort *int64 `json:"CoAPort,omitnil,omitempty" name:"CoAPort"`

	// <p>开启能力类型（1:访客wifi, 2:员工wifi, 3:有线）</p>
	UseType []*int64 `json:"UseType,omitnil,omitempty" name:"UseType"`

	// <p>共享密钥</p>
	Secret *string `json:"Secret,omitnil,omitempty" name:"Secret"`

	// <p>认证地址</p>
	AuthAddress *string `json:"AuthAddress,omitnil,omitempty" name:"AuthAddress"`

	// <p>用户名字段</p>
	UsernameField *string `json:"UsernameField,omitnil,omitempty" name:"UsernameField"`

	// <p>密码字段</p>
	PasswordField *string `json:"PasswordField,omitnil,omitempty" name:"PasswordField"`

	// <p>品牌</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>自定义字段</p>
	CustomField *string `json:"CustomField,omitnil,omitempty" name:"CustomField"`
}

type OptionsItem struct {
	// <p>中文值</p>
	ValueCh *string `json:"ValueCh,omitnil,omitempty" name:"ValueCh"`

	// <p>英文值</p>
	ValueEn *string `json:"ValueEn,omitnil,omitempty" name:"ValueEn"`

	// <p>每一项的Key值</p>
	OptionKey *int64 `json:"OptionKey,omitnil,omitempty" name:"OptionKey"`
}

type Paging struct {
	// 每页条数
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 页码
	PageNum *uint64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`

	// 总页数
	PageCount *uint64 `json:"PageCount,omitnil,omitempty" name:"PageCount"`

	// 记录总数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`
}

type ProfileFieldItem struct {
	// <p>键值id</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>排序key(只支持32位)</p>
	Key *int64 `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>名称</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>输入类型(只支持32位)</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>是否必选(只支持32位)</p>
	IsMust *int64 `json:"IsMust,omitnil,omitempty" name:"IsMust"`

	// <p>是否显示(只支持32位)</p>
	IsShow *int64 `json:"IsShow,omitnil,omitempty" name:"IsShow"`

	// <p>是否自定义(只支持32位)</p>
	IsCustom *int64 `json:"IsCustom,omitnil,omitempty" name:"IsCustom"`

	// <p>下一个选项key(只支持32位)</p>
	NextOptionKey *int64 `json:"NextOptionKey,omitnil,omitempty" name:"NextOptionKey"`

	// <p>选项数据</p>
	Options *string `json:"Options,omitnil,omitempty" name:"Options"`

	// <p>是否覆盖(只支持32位)</p>
	IsReplace *int64 `json:"IsReplace,omitnil,omitempty" name:"IsReplace"`

	// <p>是否可以修改分组</p>
	GroupEditable *bool `json:"GroupEditable,omitnil,omitempty" name:"GroupEditable"`

	// <p>是否有规则</p>
	HasRules *bool `json:"HasRules,omitnil,omitempty" name:"HasRules"`

	// <p>规则id</p>
	RuleId *int64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>名称-英文</p>
	TitleEn *string `json:"TitleEn,omitnil,omitempty" name:"TitleEn"`

	// <p>选项数据-英文</p>
	OptionsEn *string `json:"OptionsEn,omitnil,omitempty" name:"OptionsEn"`

	// <p>选项数据(包含中英文)</p>
	OptionsItem []*OptionsItem `json:"OptionsItem,omitnil,omitempty" name:"OptionsItem"`
}

type ProfileTips struct {
	// 配置id
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 各开关值(json)
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type RuleExpression struct {
	// 规则元数据
	Items []*RuleItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 关系
	Relation *string `json:"Relation,omitnil,omitempty" name:"Relation"`
}

type RuleItem struct {
	// 字段名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 操作关系（等于、不等于、包含、不包含）
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 内容
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 内容，v2多值版本使用
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type RulePayload struct {
	// 条件组
	// 注意：此字段可能返回 null，表示取不到有效值。
	Groups []*RulePayloadItem `json:"Groups,omitnil,omitempty" name:"Groups"`

	// 条件关系 or/and
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelateOption *string `json:"RelateOption,omitnil,omitempty" name:"RelateOption"`
}

type RulePayloadItem struct {
	// <p>条件字段名，须为该接口条件字段声明中已注册的 Key；与 Option、Value 组成叶子条件，Groups 为空时生效，未注册会返回字段未注册错误</p>
	FieldKey *string `json:"FieldKey,omitnil,omitempty" name:"FieldKey"`

	// <p>条件操作符。通用取值：eq、neq、like、nlike、ilike（包含文本，不区分大小写）、nilike、gt、lt、egt、elt、any（数组列）；like/ilike 按字面子串匹配，% 与 _ 会转义。具体字段可用操作符以该接口条件字段声明的子集为准，未声明的操作符会被拒绝</p>
	Option *string `json:"Option,omitnil,omitempty" name:"Option"`

	// <p>条件值列表，同一条件多个值之间按 OR 连接（等价 IN 语义）；为空时该条件被跳过；模糊匹配时自动包裹 % 并转义通配符</p>
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>嵌套条件组，递归引用本结构；非空时本节点为分组节点，组内条件由本节点的 RelateOption 连接，叶子节点传空数组</p>
	Groups []*RulePayloadItem `json:"Groups,omitnil,omitempty" name:"Groups"`

	// <p>组内条件关系操作符，取值 and 或 or，用于当前节点下多个子条件（含嵌套组）的连接；子条件多于 1 个时必须显式指定</p>
	RelateOption *string `json:"RelateOption,omitnil,omitempty" name:"RelateOption"`

	// <p>条件值类型，取值 string、int、float、bool、json；用于条件值的校验与转换</p>
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`
}

type SimpleRule struct {
	// 规则表达式
	Expressions []*RuleExpression `json:"Expressions,omitnil,omitempty" name:"Expressions"`

	// 表达式间逻辑关系
	Relation *string `json:"Relation,omitnil,omitempty" name:"Relation"`
}

type SoftVersionAndNum struct {
	// 软件版本
	// 注意：此字段可能返回 null，表示取不到有效值。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 安装数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Num *int64 `json:"Num,omitnil,omitempty" name:"Num"`
}

type SoftwareInformationData struct {
	// 软件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 安装时间
	InstallDate *string `json:"InstallDate,omitnil,omitempty" name:"InstallDate"`

	// 软件列表id(只支持32位)
	SoftwareId *int64 `json:"SoftwareId,omitnil,omitempty" name:"SoftwareId"`

	// 唯一标识Mid
	Mid *string `json:"Mid,omitnil,omitempty" name:"Mid"`

	// 软件版本
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 公司名
	CorpName *string `json:"CorpName,omitnil,omitempty" name:"CorpName"`

	// 列表Id(只支持32位)
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 盗版风险（0:未支持，1:风险，2:未发现，3:未开启）
	PiracyRisk *int64 `json:"PiracyRisk,omitnil,omitempty" name:"PiracyRisk"`

	// 设备id
	DeviceId *int64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 平台类型
	OsType *int64 `json:"OsType,omitnil,omitempty" name:"OsType"`
}

type Sort struct {
	// 排序字段
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// 排序方式
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type UnbindVirtualAccountData struct {
	// <p>解绑失败明细（含失败原因）</p>
	FailItems []*BindVirtualAccountResultData `json:"FailItems,omitnil,omitempty" name:"FailItems"`

	// <p>解绑成功明细（含幂等场景：本就未绑定的账号也归入成功）</p>
	SuccessItems []*BindVirtualAccountResultData `json:"SuccessItems,omitnil,omitempty" name:"SuccessItems"`
}

// Predefined struct for user
type UnbindVirtualAccountsRequestParams struct {
	// <p>Comment: 虚拟组id;Required:true</p>
	VirtualGroupId *int64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>Comment: 要取消绑定的账户Id集合，这里的Id指的是DescribeLocalAccountsData结构体里返回的Id;Required:true</p>
	AccountIdList []*int64 `json:"AccountIdList,omitnil,omitempty" name:"AccountIdList"`

	// <p>Comment: 要取消绑定的账户(目录MenuId+登录账号UserId)集合，与AccountIdList二选一或并用，查不到的账号会被跳过;Required:false</p>
	AccountUserList []*AccountUserIdItem `json:"AccountUserList,omitnil,omitempty" name:"AccountUserList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

type UnbindVirtualAccountsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Comment: 虚拟组id;Required:true</p>
	VirtualGroupId *int64 `json:"VirtualGroupId,omitnil,omitempty" name:"VirtualGroupId"`

	// <p>Comment: 要取消绑定的账户Id集合，这里的Id指的是DescribeLocalAccountsData结构体里返回的Id;Required:true</p>
	AccountIdList []*int64 `json:"AccountIdList,omitnil,omitempty" name:"AccountIdList"`

	// <p>Comment: 要取消绑定的账户(目录MenuId+登录账号UserId)集合，与AccountIdList二选一或并用，查不到的账号会被跳过;Required:false</p>
	AccountUserList []*AccountUserIdItem `json:"AccountUserList,omitnil,omitempty" name:"AccountUserList"`

	// <p>管理域ID，用于表示管理员当前所处的管辖范围。若企业未进行管理域的划分，可直接传入根域&quot;1&quot;，此时表示针对当前企业的全部设备和账号进行接口CRUD。若企业配置了管理域划分，可结合当前管理员有权限管辖的域，传入对应的域 ID，域 ID 对应数值在页面「系统通用设置」-「管理员及权限」-「管理域列表」-“域ID”列</p>
	DomainInstanceId *string `json:"DomainInstanceId,omitnil,omitempty" name:"DomainInstanceId"`
}

func (r *UnbindVirtualAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindVirtualAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VirtualGroupId")
	delete(f, "AccountIdList")
	delete(f, "AccountUserList")
	delete(f, "DomainInstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindVirtualAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindVirtualAccountsResponseParams struct {
	// <p>业务响应数据</p>
	Data *UnbindVirtualAccountData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindVirtualAccountsResponse struct {
	*tchttp.BaseResponse
	Response *UnbindVirtualAccountsResponseParams `json:"Response"`
}

func (r *UnbindVirtualAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindVirtualAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}