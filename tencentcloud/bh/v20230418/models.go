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

package v20230418

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type ACTemplate struct {
	// 模板id
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 模板名称
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 模板描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

// Predefined struct for user
type AccessDevicesRequestParams struct {
	// 资产的登录账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 运维端登录账号
	//
	// Deprecated: LoginAccount is deprecated.
	LoginAccount *string `json:"LoginAccount,omitnil,omitempty" name:"LoginAccount"`

	// 运维端登录密码
	//
	// Deprecated: LoginPassword is deprecated.
	LoginPassword *string `json:"LoginPassword,omitnil,omitempty" name:"LoginPassword"`

	// 资产ID
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 资源id(优先使用DeviceId)
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 未托管密码私钥时，填入
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 未托管密码私钥时，填入
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 未托管密码私钥时，填入
	PrivateKeyPassword *string `json:"PrivateKeyPassword,omitnil,omitempty" name:"PrivateKeyPassword"`

	// 客户端工具
	Exe *string `json:"Exe,omitnil,omitempty" name:"Exe"`

	// RDP挂载盘符驱动（mstsc支持）
	Drivers []*string `json:"Drivers,omitnil,omitempty" name:"Drivers"`

	// 窗口宽度（RDP支持）
	Width *uint64 `json:"Width,omitnil,omitempty" name:"Width"`

	// 窗口高度（RDP支持）
	Height *uint64 `json:"Height,omitnil,omitempty" name:"Height"`

	// 是否内网访问（默认不是）
	IntranetAccess *bool `json:"IntranetAccess,omitnil,omitempty" name:"IntranetAccess"`

	// 是否自动管理访问串，删掉过期的，新建可用的（默认false）
	AutoManageAccessCredential *bool `json:"AutoManageAccessCredential,omitnil,omitempty" name:"AutoManageAccessCredential"`
}

type AccessDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 资产的登录账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 运维端登录账号
	LoginAccount *string `json:"LoginAccount,omitnil,omitempty" name:"LoginAccount"`

	// 运维端登录密码
	LoginPassword *string `json:"LoginPassword,omitnil,omitempty" name:"LoginPassword"`

	// 资产ID
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 资源id(优先使用DeviceId)
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 未托管密码私钥时，填入
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 未托管密码私钥时，填入
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 未托管密码私钥时，填入
	PrivateKeyPassword *string `json:"PrivateKeyPassword,omitnil,omitempty" name:"PrivateKeyPassword"`

	// 客户端工具
	Exe *string `json:"Exe,omitnil,omitempty" name:"Exe"`

	// RDP挂载盘符驱动（mstsc支持）
	Drivers []*string `json:"Drivers,omitnil,omitempty" name:"Drivers"`

	// 窗口宽度（RDP支持）
	Width *uint64 `json:"Width,omitnil,omitempty" name:"Width"`

	// 窗口高度（RDP支持）
	Height *uint64 `json:"Height,omitnil,omitempty" name:"Height"`

	// 是否内网访问（默认不是）
	IntranetAccess *bool `json:"IntranetAccess,omitnil,omitempty" name:"IntranetAccess"`

	// 是否自动管理访问串，删掉过期的，新建可用的（默认false）
	AutoManageAccessCredential *bool `json:"AutoManageAccessCredential,omitnil,omitempty" name:"AutoManageAccessCredential"`
}

func (r *AccessDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AccessDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Account")
	delete(f, "LoginAccount")
	delete(f, "LoginPassword")
	delete(f, "DeviceId")
	delete(f, "InstanceId")
	delete(f, "Password")
	delete(f, "PrivateKey")
	delete(f, "PrivateKeyPassword")
	delete(f, "Exe")
	delete(f, "Drivers")
	delete(f, "Width")
	delete(f, "Height")
	delete(f, "IntranetAccess")
	delete(f, "AutoManageAccessCredential")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AccessDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AccessDevicesResponseParams struct {
	// 认证信息
	AccessInfo *AccessInfo `json:"AccessInfo,omitnil,omitempty" name:"AccessInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AccessDevicesResponse struct {
	*tchttp.BaseResponse
	Response *AccessDevicesResponseParams `json:"Response"`
}

func (r *AccessDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AccessDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AccessInfo struct {
	// 地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 账号
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 唤起链接｜wss链接
	AccessURL *string `json:"AccessURL,omitnil,omitempty" name:"AccessURL"`
}

type AccessWhiteListRule struct {
	// 规则ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// IP或者网段
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 备注信息
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

type AccountGroup struct {
	// 账号组id
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 账号组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 账号组id路径
	IdPath *string `json:"IdPath,omitnil,omitempty" name:"IdPath"`

	// 账号组名称路径
	NamePath *string `json:"NamePath,omitnil,omitempty" name:"NamePath"`

	// 父账号组id
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 账号组来源
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 账号组下用户总数
	UserTotal *int64 `json:"UserTotal,omitnil,omitempty" name:"UserTotal"`

	// 是否叶子节点
	IsLeaf *bool `json:"IsLeaf,omitnil,omitempty" name:"IsLeaf"`

	// 账号组导入类型
	ImportType *string `json:"ImportType,omitnil,omitempty" name:"ImportType"`

	// 账号组描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 父源账号组织ID。使用第三方导入用户源时，记录该分组在源组织架构下的分组ID
	ParentOrgId *string `json:"ParentOrgId,omitnil,omitempty" name:"ParentOrgId"`

	// 源账号组织ID。使用第三方导入用户源时，记录该分组在源组织架构下的分组ID
	OrgId *string `json:"OrgId,omitnil,omitempty" name:"OrgId"`

	// 账号组是否已经接入，0表示未接入，1表示接入
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type Acl struct {
	// <p>访问权限ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>访问权限名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否开启磁盘映射</p>
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// <p>是否开启剪贴板文件上行</p>
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// <p>是否开启剪贴板文件下行</p>
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// <p>是否开启剪贴板文本（目前含图片）上行</p>
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// <p>是否开启剪贴板文本（目前含图片）下行</p>
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// <p>是否开启文件传输上传</p>
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// <p>文件传输上传大小限制（预留参数，暂未启用）</p><p>单位：Byte</p>
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// <p>是否开启文件传输下载</p>
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// <p>文件传输下载大小限制（预留参数，暂未启用）</p><p>单位：Byte</p>
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// <p>是否允许任意账号登录</p>
	AllowAnyAccount *bool `json:"AllowAnyAccount,omitnil,omitempty" name:"AllowAnyAccount"`

	// <p>关联的用户列表</p>
	UserSet []*User `json:"UserSet,omitnil,omitempty" name:"UserSet"`

	// <p>关联的用户组列表</p>
	UserGroupSet []*Group `json:"UserGroupSet,omitnil,omitempty" name:"UserGroupSet"`

	// <p>关联的资产列表</p>
	DeviceSet []*Device `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

	// <p>关联的资产组列表</p>
	DeviceGroupSet []*Group `json:"DeviceGroupSet,omitnil,omitempty" name:"DeviceGroupSet"`

	// <p>关联的账号列表</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>关联的高危命令模板列表</p>
	CmdTemplateSet []*CmdTemplate `json:"CmdTemplateSet,omitnil,omitempty" name:"CmdTemplateSet"`

	// <p>是否开启 RDP 磁盘映射文件上传</p>
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// <p>是否开启 RDP 磁盘映射文件下载</p>
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// <p>是否开启 rz sz 文件上传</p>
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// <p>是否开启 rz sz 文件下载</p>
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// <p>是否开启 SFTP 文件删除</p>
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// <p>访问权限生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>访问权限失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>访问权限状态，1 - 已生效，2 - 未生效，3 - 已过期</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>所属部门的信息</p>
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>是否允许使用访问串，默认允许</p>
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// <p>关联的数据库高危命令列表</p>
	ACTemplateSet []*ACTemplate `json:"ACTemplateSet,omitnil,omitempty" name:"ACTemplateSet"`

	// <p>关联的白命令命令</p>
	WhiteCmds []*string `json:"WhiteCmds,omitnil,omitempty" name:"WhiteCmds"`

	// <p>是否允许记录键盘</p>
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`

	// <p>关联的应用资产列表</p>
	AppAssetSet []*AppAsset `json:"AppAssetSet,omitnil,omitempty" name:"AppAssetSet"`

	// <p>权限类型 0-默认普通权限 1-工单权限,2-权限工单权限</p>
	AclType *uint64 `json:"AclType,omitnil,omitempty" name:"AclType"`

	// <p>权限所属工单id</p>
	TicketId *string `json:"TicketId,omitnil,omitempty" name:"TicketId"`

	// <p>权限所属工单名称</p>
	TicketName *string `json:"TicketName,omitnil,omitempty" name:"TicketName"`

	// <p>访问串有效期最大时长，秒数，允许使用访问串时需大于0且必须为86400整数倍</p>
	MaxAccessCredentialDuration *uint64 `json:"MaxAccessCredentialDuration,omitnil,omitempty" name:"MaxAccessCredentialDuration"`
}

// Predefined struct for user
type AddDeviceGroupMembersRequestParams struct {
	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需要添加到资产组的资产ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

type AddDeviceGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需要添加到资产组的资产ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

func (r *AddDeviceGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDeviceGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "MemberIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddDeviceGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddDeviceGroupMembersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddDeviceGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *AddDeviceGroupMembersResponseParams `json:"Response"`
}

func (r *AddDeviceGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDeviceGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddUserGroupMembersRequestParams struct {
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 成员用户ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

type AddUserGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 成员用户ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

func (r *AddUserGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "MemberIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddUserGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddUserGroupMembersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddUserGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *AddUserGroupMembersResponseParams `json:"Response"`
}

func (r *AddUserGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AppAsset struct {
	// <p>应用资产id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>应用服务器id</p>
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>应用服务器账号id</p>
	DeviceAccountId *uint64 `json:"DeviceAccountId,omitnil,omitempty" name:"DeviceAccountId"`

	// <p>应用资产类型。1-web应用</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>客户端工具路径</p>
	ClientAppPath *string `json:"ClientAppPath,omitnil,omitempty" name:"ClientAppPath"`

	// <p>客户端工具类型</p>
	ClientAppKind *string `json:"ClientAppKind,omitnil,omitempty" name:"ClientAppKind"`

	// <p>客户端工具启动参数</p>
	ClientAppArgs []*string `json:"ClientAppArgs,omitnil,omitempty" name:"ClientAppArgs"`

	// <p>应用资产url</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>托管状态</p><p>枚举值：</p><ul><li>0： 未托管</li><li>1： 已托管</li></ul>
	BindStatus *uint64 `json:"BindStatus,omitnil,omitempty" name:"BindStatus"`

	// <p>应用服务器实例id</p>
	DeviceInstanceId *string `json:"DeviceInstanceId,omitnil,omitempty" name:"DeviceInstanceId"`

	// <p>应用服务器名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>应用服务器账号名称</p>
	DeviceAccountName *string `json:"DeviceAccountName,omitnil,omitempty" name:"DeviceAccountName"`

	// <p>堡垒机实例id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>堡垒机实例信息</p>
	Resource *Resource `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>网络域id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>网络域名称</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>资产组信息</p>
	GroupSet []*Group `json:"GroupSet,omitnil,omitempty" name:"GroupSet"`

	// <p>资产所属部门</p>
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>账号数量</p>
	AccountCount *uint64 `json:"AccountCount,omitnil,omitempty" name:"AccountCount"`

	// <p>代填类型</p><p>枚举值：</p><ul><li>0： 不支持代填</li><li>1： 元素定位代填</li></ul>
	AgentInputType *uint64 `json:"AgentInputType,omitnil,omitempty" name:"AgentInputType"`

	// <p>是否自动提交</p><p>枚举值：</p><ul><li>0： 不自动提交</li><li>1： 自动提交</li></ul>
	AgentInputSubmit *uint64 `json:"AgentInputSubmit,omitnil,omitempty" name:"AgentInputSubmit"`

	// <p>用户名输入框选择器类型</p><p>枚举值：</p><ul><li>id： html标签id属性</li><li>name： html标签name属性</li><li>selector： css选择器</li><li>xpath： xpath</li></ul>
	UserNameType *string `json:"UserNameType,omitnil,omitempty" name:"UserNameType"`

	// <p>用户名输入框选择器属性</p>
	UserNameValue *string `json:"UserNameValue,omitnil,omitempty" name:"UserNameValue"`

	// <p>密码输入框选择器类型</p><p>枚举值：</p><ul><li>id： html标签id属性</li><li>name： html标签name属性</li><li>selector： css选择器</li><li>xpath： xpath</li></ul>
	PasswordType *string `json:"PasswordType,omitnil,omitempty" name:"PasswordType"`

	// <p>密码输入框选择器属性</p>
	PasswordValue *string `json:"PasswordValue,omitnil,omitempty" name:"PasswordValue"`

	// <p>提交按钮选择器类型，为空表示不支持自动提交</p><p>枚举值：</p><ul><li>id： html标签id属性</li><li>name： html标签name属性</li><li>selector： css选择器</li><li>xpath： xpath</li></ul>
	SubmitType *string `json:"SubmitType,omitnil,omitempty" name:"SubmitType"`

	// <p>提交按钮选择器属性值</p>
	SubmitValue *string `json:"SubmitValue,omitnil,omitempty" name:"SubmitValue"`
}

// Predefined struct for user
type ApproveTicketRequestParams struct {
	// 工单唯一id，数据库索引id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 2-审批通过，4-审批驳回
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 审批意见
	ApproveDesc *string `json:"ApproveDesc,omitnil,omitempty" name:"ApproveDesc"`

	// 申请时间戳，单位微妙
	ApplyTimeVersion *int64 `json:"ApplyTimeVersion,omitnil,omitempty" name:"ApplyTimeVersion"`

	// 审批权限工单时，设置的有效期开始时间，默认为当前时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 审批权限工单时，设置的有效期的结束时间，默认有限期为1天
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否开启磁盘映射
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// 是否开启剪贴板文件上行
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// 是否开启剪贴板文件下行
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// 是否开启剪贴板文本（含图片）上行
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// 是否开启剪贴板文本（含图片）下行
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// 是否开启 SFTP 文件上传
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// 文件传输上传大小限制（预留参数，目前暂未使用）
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// 是否开启 SFTP 文件下载
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// 文件传输下载大小限制（预留参数，目前暂未使用）
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// 是否开启rdp磁盘映射文件上传
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// 是否开启rdp磁盘映射文件下载
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// 是否开启rz sz文件上传
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// 是否开启rz sz文件下载
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// 是否开启 SFTP 文件删除
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// 是否允许使用访问串，默认允许
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// 关联的高危命令模板ID
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// 关联高危DB模板ID
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 是否允许键盘记录
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`
}

type ApproveTicketRequest struct {
	*tchttp.BaseRequest
	
	// 工单唯一id，数据库索引id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 2-审批通过，4-审批驳回
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 审批意见
	ApproveDesc *string `json:"ApproveDesc,omitnil,omitempty" name:"ApproveDesc"`

	// 申请时间戳，单位微妙
	ApplyTimeVersion *int64 `json:"ApplyTimeVersion,omitnil,omitempty" name:"ApplyTimeVersion"`

	// 审批权限工单时，设置的有效期开始时间，默认为当前时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 审批权限工单时，设置的有效期的结束时间，默认有限期为1天
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否开启磁盘映射
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// 是否开启剪贴板文件上行
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// 是否开启剪贴板文件下行
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// 是否开启剪贴板文本（含图片）上行
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// 是否开启剪贴板文本（含图片）下行
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// 是否开启 SFTP 文件上传
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// 文件传输上传大小限制（预留参数，目前暂未使用）
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// 是否开启 SFTP 文件下载
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// 文件传输下载大小限制（预留参数，目前暂未使用）
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// 是否开启rdp磁盘映射文件上传
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// 是否开启rdp磁盘映射文件下载
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// 是否开启rz sz文件上传
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// 是否开启rz sz文件下载
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// 是否开启 SFTP 文件删除
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// 是否允许使用访问串，默认允许
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// 关联的高危命令模板ID
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// 关联高危DB模板ID
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 是否允许键盘记录
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`
}

func (r *ApproveTicketRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveTicketRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Status")
	delete(f, "ApproveDesc")
	delete(f, "ApplyTimeVersion")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "AllowDiskRedirect")
	delete(f, "AllowClipFileUp")
	delete(f, "AllowClipFileDown")
	delete(f, "AllowClipTextUp")
	delete(f, "AllowClipTextDown")
	delete(f, "AllowFileUp")
	delete(f, "MaxFileUpSize")
	delete(f, "AllowFileDown")
	delete(f, "MaxFileDownSize")
	delete(f, "AllowDiskFileUp")
	delete(f, "AllowDiskFileDown")
	delete(f, "AllowShellFileUp")
	delete(f, "AllowShellFileDown")
	delete(f, "AllowFileDel")
	delete(f, "AllowAccessCredential")
	delete(f, "CmdTemplateIdSet")
	delete(f, "ACTemplateIdSet")
	delete(f, "DepartmentId")
	delete(f, "AllowKeyboardLogger")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApproveTicketRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApproveTicketResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApproveTicketResponse struct {
	*tchttp.BaseResponse
	Response *ApproveTicketResponseParams `json:"Response"`
}

func (r *ApproveTicketResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveTicketResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AssetSyncFlags struct {
	// 是否已完成角色授权
	RoleGranted *bool `json:"RoleGranted,omitnil,omitempty" name:"RoleGranted"`

	// 是否已开启自动资产同步
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`
}

type AssetSyncStatus struct {
	// 上一次同步完成的时间
	LastTime *string `json:"LastTime,omitnil,omitempty" name:"LastTime"`

	// 上一次同步的结果。 0 - 从未进行, 1 - 成功， 2 - 失败
	LastStatus *uint64 `json:"LastStatus,omitnil,omitempty" name:"LastStatus"`

	// 同步任务是否正在进行中
	InProcess *bool `json:"InProcess,omitnil,omitempty" name:"InProcess"`

	// 任务错误消息
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`
}

type AuthModeSetting struct {
	// 双因子认证，0-不开启，1-OTP，2-短信
	AuthMode *uint64 `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`
}

// Predefined struct for user
type BindDeviceAccountKubeconfigRequestParams struct {
	// <p>容器账号Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>容器账号凭据</p>
	Kubeconfig *string `json:"Kubeconfig,omitnil,omitempty" name:"Kubeconfig"`

	// <p>托管维度（未使用）</p>
	ManageDimension *uint64 `json:"ManageDimension,omitnil,omitempty" name:"ManageDimension"`
}

type BindDeviceAccountKubeconfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>容器账号Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>容器账号凭据</p>
	Kubeconfig *string `json:"Kubeconfig,omitnil,omitempty" name:"Kubeconfig"`

	// <p>托管维度（未使用）</p>
	ManageDimension *uint64 `json:"ManageDimension,omitnil,omitempty" name:"ManageDimension"`
}

func (r *BindDeviceAccountKubeconfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountKubeconfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Kubeconfig")
	delete(f, "ManageDimension")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDeviceAccountKubeconfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceAccountKubeconfigResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDeviceAccountKubeconfigResponse struct {
	*tchttp.BaseResponse
	Response *BindDeviceAccountKubeconfigResponseParams `json:"Response"`
}

func (r *BindDeviceAccountKubeconfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountKubeconfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceAccountPasswordRequestParams struct {
	// 主机账号ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 主机账号密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

type BindDeviceAccountPasswordRequest struct {
	*tchttp.BaseRequest
	
	// 主机账号ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 主机账号密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`
}

func (r *BindDeviceAccountPasswordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountPasswordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Password")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDeviceAccountPasswordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceAccountPasswordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDeviceAccountPasswordResponse struct {
	*tchttp.BaseResponse
	Response *BindDeviceAccountPasswordResponseParams `json:"Response"`
}

func (r *BindDeviceAccountPasswordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountPasswordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceAccountPrivateKeyRequestParams struct {
	// 主机账号ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 主机账号私钥，最小长度128字节，最大长度8192字节
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 主机账号私钥口令，最大长度256字节
	PrivateKeyPassword *string `json:"PrivateKeyPassword,omitnil,omitempty" name:"PrivateKeyPassword"`
}

type BindDeviceAccountPrivateKeyRequest struct {
	*tchttp.BaseRequest
	
	// 主机账号ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 主机账号私钥，最小长度128字节，最大长度8192字节
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// 主机账号私钥口令，最大长度256字节
	PrivateKeyPassword *string `json:"PrivateKeyPassword,omitnil,omitempty" name:"PrivateKeyPassword"`
}

func (r *BindDeviceAccountPrivateKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountPrivateKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "PrivateKey")
	delete(f, "PrivateKeyPassword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDeviceAccountPrivateKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceAccountPrivateKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDeviceAccountPrivateKeyResponse struct {
	*tchttp.BaseResponse
	Response *BindDeviceAccountPrivateKeyResponseParams `json:"Response"`
}

func (r *BindDeviceAccountPrivateKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceAccountPrivateKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceResourceRequestParams struct {
	// 资产ID集合
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 堡垒机服务ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 网络域ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// K8S集群托管账号维度。1-集群，2-命名空间，3-工作负载
	ManageDimension *uint64 `json:"ManageDimension,omitnil,omitempty" name:"ManageDimension"`

	// K8S集群托管账号id
	ManageAccountId *int64 `json:"ManageAccountId,omitnil,omitempty" name:"ManageAccountId"`

	// K8S集群托管账号名称
	ManageAccount *string `json:"ManageAccount,omitnil,omitempty" name:"ManageAccount"`

	// K8S集群托管账号凭证
	ManageKubeconfig *string `json:"ManageKubeconfig,omitnil,omitempty" name:"ManageKubeconfig"`

	// K8S集群托管的namespace
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// K8S集群托管的workload
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`
}

type BindDeviceResourceRequest struct {
	*tchttp.BaseRequest
	
	// 资产ID集合
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 堡垒机服务ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 网络域ID
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// K8S集群托管账号维度。1-集群，2-命名空间，3-工作负载
	ManageDimension *uint64 `json:"ManageDimension,omitnil,omitempty" name:"ManageDimension"`

	// K8S集群托管账号id
	ManageAccountId *int64 `json:"ManageAccountId,omitnil,omitempty" name:"ManageAccountId"`

	// K8S集群托管账号名称
	ManageAccount *string `json:"ManageAccount,omitnil,omitempty" name:"ManageAccount"`

	// K8S集群托管账号凭证
	ManageKubeconfig *string `json:"ManageKubeconfig,omitnil,omitempty" name:"ManageKubeconfig"`

	// K8S集群托管的namespace
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// K8S集群托管的workload
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`
}

func (r *BindDeviceResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIdSet")
	delete(f, "ResourceId")
	delete(f, "DomainId")
	delete(f, "ManageDimension")
	delete(f, "ManageAccountId")
	delete(f, "ManageAccount")
	delete(f, "ManageKubeconfig")
	delete(f, "Namespace")
	delete(f, "Workload")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDeviceResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDeviceResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDeviceResourceResponse struct {
	*tchttp.BaseResponse
	Response *BindDeviceResourceResponseParams `json:"Response"`
}

func (r *BindDeviceResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDeviceResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ChangePwdTaskDetail struct {
	// 资产信息
	Device *Device `json:"Device,omitnil,omitempty" name:"Device"`

	// 资产账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 上次改密结果。0-未改密  1-改密成功 2-改密失败,3-改密中，4-改密超时
	LastChangeStatus *uint64 `json:"LastChangeStatus,omitnil,omitempty" name:"LastChangeStatus"`

	// 改密任务状态，0-待执行，1-执行完成，2-执行失败，3-执行中，4-执行超时
	TaskStatus *uint64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`
}

type ChangePwdTaskInfo struct {
	// <p>id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>任务id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>任务名</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>所属部门信息</p>
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>改密方式。1：使用执行账号。2：修改自身密码</p>
	ChangeMethod *uint64 `json:"ChangeMethod,omitnil,omitempty" name:"ChangeMethod"`

	// <p>执行账号</p>
	RunAccount *string `json:"RunAccount,omitnil,omitempty" name:"RunAccount"`

	// <p>密码生成策略</p>
	AuthGenerationStrategy *uint64 `json:"AuthGenerationStrategy,omitnil,omitempty" name:"AuthGenerationStrategy"`

	// <p>密码长度</p>
	PasswordLength *uint64 `json:"PasswordLength,omitnil,omitempty" name:"PasswordLength"`

	// <p>包含小写字母</p>
	SmallLetter *uint64 `json:"SmallLetter,omitnil,omitempty" name:"SmallLetter"`

	// <p>包含大写字母</p>
	BigLetter *uint64 `json:"BigLetter,omitnil,omitempty" name:"BigLetter"`

	// <p>包含数字</p>
	Digit *uint64 `json:"Digit,omitnil,omitempty" name:"Digit"`

	// <p>包含的特殊字符，入参base64</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>改密完成通知。0-通知，1-不通知</p>
	CompleteNotify *uint64 `json:"CompleteNotify,omitnil,omitempty" name:"CompleteNotify"`

	// <p>通知人邮箱</p>
	NotifyEmails []*string `json:"NotifyEmails,omitnil,omitempty" name:"NotifyEmails"`

	// <p>加密附件密码</p>
	FilePassword *string `json:"FilePassword,omitnil,omitempty" name:"FilePassword"`

	// <p>需要改密的账户</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>需要改密的主机</p>
	DeviceSet []*Device `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

	// <p>任务类型：4手动，5自动</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>周期</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// <p>下次执行时间</p>
	NextTime *string `json:"NextTime,omitnil,omitempty" name:"NextTime"`

	// <p>上次执行时间</p>
	LastTime *string `json:"LastTime,omitnil,omitempty" name:"LastTime"`

	// <p>改密任务状态，0-待执行，1-执行完成，2-执行失败，3-执行中，4-执行超时</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>改密任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型改密任务</li><li>1： Windows 类型改密任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>改密任务协议类型</p><p>枚举值：</p><ul><li>0： 未定义，Linux 改密任务类型默认值</li><li>1： Windows OpenSSH 协议</li></ul><p>默认值：0</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>改密协议端口号. Linux 改密协议类型端口号值为0</p><p>默认值：0</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

// Predefined struct for user
type CheckLDAPConnectionRequestParams struct {
	// <p>是否开启LDAP认证，必须为true</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>网络域id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>用户名称映射属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type CheckLDAPConnectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否开启LDAP认证，必须为true</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>网络域id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>用户名称映射属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *CheckLDAPConnectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckLDAPConnectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Enable")
	delete(f, "Ip")
	delete(f, "Port")
	delete(f, "EnableSSL")
	delete(f, "BaseDN")
	delete(f, "AdminAccount")
	delete(f, "AdminPassword")
	delete(f, "IpBackup")
	delete(f, "DomainId")
	delete(f, "AttributeUserName")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckLDAPConnectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckLDAPConnectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckLDAPConnectionResponse struct {
	*tchttp.BaseResponse
	Response *CheckLDAPConnectionResponseParams `json:"Response"`
}

func (r *CheckLDAPConnectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckLDAPConnectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Clb struct {
	// 负载均衡IP	
	ClbIp *string `json:"ClbIp,omitnil,omitempty" name:"ClbIp"`
}

type CmdTemplate struct {
	// 高危命令模板ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 高危命令模板名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令列表，命令之间用换行符（"\n"）分隔
	CmdList *string `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 命令模板类型 1-内置 2-自定义
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type Command struct {
	// <p>命令</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>命令输入的时间</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>命令执行时间相对于所属会话开始时间的偏移量，单位ms</p>
	TimeOffset *uint64 `json:"TimeOffset,omitnil,omitempty" name:"TimeOffset"`

	// <p>命令执行情况，1--已放行，2--已阻断，3--确认</p>
	Action *int64 `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>会话id</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>设备account</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>设备ip</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>source ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>该命令所属会话的会话开始时间</p>
	SessTime *string `json:"SessTime,omitnil,omitempty" name:"SessTime"`

	// <p>该命令所属会话的会话开始时间</p>
	SessionTime *string `json:"SessionTime,omitnil,omitempty" name:"SessionTime"`

	// <p>复核时间</p>
	ConfirmTime *string `json:"ConfirmTime,omitnil,omitempty" name:"ConfirmTime"`

	// <p>用户部门id</p>
	UserDepartmentId *string `json:"UserDepartmentId,omitnil,omitempty" name:"UserDepartmentId"`

	// <p>用户部门name</p>
	UserDepartmentName *string `json:"UserDepartmentName,omitnil,omitempty" name:"UserDepartmentName"`

	// <p>设备部门id</p>
	DeviceDepartmentId *string `json:"DeviceDepartmentId,omitnil,omitempty" name:"DeviceDepartmentId"`

	// <p>设备部门name</p>
	DeviceDepartmentName *string `json:"DeviceDepartmentName,omitnil,omitempty" name:"DeviceDepartmentName"`

	// <p>会话大小</p>
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>签名值</p>
	SignValue *string `json:"SignValue,omitnil,omitempty" name:"SignValue"`

	// <p>资产类型</p>
	DeviceKind *string `json:"DeviceKind,omitnil,omitempty" name:"DeviceKind"`
}

// Predefined struct for user
type CreateAccessWhiteListRuleRequestParams struct {
	// ip 10.10.10.1或者网段10.10.10.0/24，最小长度4字节，最大长度40字节。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 备注信息，最小长度0字符，最大长度40字符。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type CreateAccessWhiteListRuleRequest struct {
	*tchttp.BaseRequest
	
	// ip 10.10.10.1或者网段10.10.10.0/24，最小长度4字节，最大长度40字节。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 备注信息，最小长度0字符，最大长度40字符。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

func (r *CreateAccessWhiteListRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccessWhiteListRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Source")
	delete(f, "Remark")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAccessWhiteListRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAccessWhiteListRuleResponseParams struct {
	// 新建成功后返回的记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAccessWhiteListRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateAccessWhiteListRuleResponseParams `json:"Response"`
}

func (r *CreateAccessWhiteListRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAccessWhiteListRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAclRequestParams struct {
	// <p>权限名称，最大32字符，不能包含空白字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否开启磁盘映射</p>
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// <p>是否允许任意账号登录</p>
	AllowAnyAccount *bool `json:"AllowAnyAccount,omitnil,omitempty" name:"AllowAnyAccount"`

	// <p>是否开启剪贴板文件上行</p>
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// <p>是否开启剪贴板文件下行</p>
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// <p>是否开启剪贴板文本（含图片）上行</p>
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// <p>是否开启剪贴板文本（含图片）下行</p>
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// <p>是否开启 SFTP 文件上传</p>
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// <p>文件传输上传大小限制（预留参数，目前暂未使用）</p><p>单位：Byte</p>
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// <p>是否开启 SFTP 文件下载</p>
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// <p>文件传输下载大小限制（预留参数，目前暂未使用）</p><p>单位：Byte</p>
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// <p>关联的用户ID集合</p>
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`

	// <p>关联的用户组ID</p>
	UserGroupIdSet []*uint64 `json:"UserGroupIdSet,omitnil,omitempty" name:"UserGroupIdSet"`

	// <p>关联的资产ID集合</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>关联的应用资产ID集合</p>
	AppAssetIdSet []*uint64 `json:"AppAssetIdSet,omitnil,omitempty" name:"AppAssetIdSet"`

	// <p>关联的资产组ID</p>
	DeviceGroupIdSet []*uint64 `json:"DeviceGroupIdSet,omitnil,omitempty" name:"DeviceGroupIdSet"`

	// <p>关联的账号</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>关联的高危命令模板ID</p>
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// <p>关联高危DB模板ID</p>
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// <p>是否开启rdp磁盘映射文件上传</p>
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// <p>是否开启rdp磁盘映射文件下载</p>
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// <p>是否开启rz sz文件上传</p>
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// <p>是否开启rz sz文件下载</p>
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// <p>是否开启 SFTP 文件删除</p>
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// <p>访问权限生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>访问权限失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>访问权限所属部门的ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否允许使用访问串，默认允许</p>
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// <p>是否允许键盘记录</p>
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`

	// <p>访问串有效期最大时长，秒数，允许使用访问串时需大于0且必须为86400整数倍</p>
	MaxAccessCredentialDuration *uint64 `json:"MaxAccessCredentialDuration,omitnil,omitempty" name:"MaxAccessCredentialDuration"`
}

type CreateAclRequest struct {
	*tchttp.BaseRequest
	
	// <p>权限名称，最大32字符，不能包含空白字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否开启磁盘映射</p>
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// <p>是否允许任意账号登录</p>
	AllowAnyAccount *bool `json:"AllowAnyAccount,omitnil,omitempty" name:"AllowAnyAccount"`

	// <p>是否开启剪贴板文件上行</p>
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// <p>是否开启剪贴板文件下行</p>
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// <p>是否开启剪贴板文本（含图片）上行</p>
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// <p>是否开启剪贴板文本（含图片）下行</p>
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// <p>是否开启 SFTP 文件上传</p>
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// <p>文件传输上传大小限制（预留参数，目前暂未使用）</p><p>单位：Byte</p>
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// <p>是否开启 SFTP 文件下载</p>
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// <p>文件传输下载大小限制（预留参数，目前暂未使用）</p><p>单位：Byte</p>
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// <p>关联的用户ID集合</p>
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`

	// <p>关联的用户组ID</p>
	UserGroupIdSet []*uint64 `json:"UserGroupIdSet,omitnil,omitempty" name:"UserGroupIdSet"`

	// <p>关联的资产ID集合</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>关联的应用资产ID集合</p>
	AppAssetIdSet []*uint64 `json:"AppAssetIdSet,omitnil,omitempty" name:"AppAssetIdSet"`

	// <p>关联的资产组ID</p>
	DeviceGroupIdSet []*uint64 `json:"DeviceGroupIdSet,omitnil,omitempty" name:"DeviceGroupIdSet"`

	// <p>关联的账号</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>关联的高危命令模板ID</p>
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// <p>关联高危DB模板ID</p>
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// <p>是否开启rdp磁盘映射文件上传</p>
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// <p>是否开启rdp磁盘映射文件下载</p>
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// <p>是否开启rz sz文件上传</p>
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// <p>是否开启rz sz文件下载</p>
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// <p>是否开启 SFTP 文件删除</p>
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// <p>访问权限生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>访问权限失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>访问权限所属部门的ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否允许使用访问串，默认允许</p>
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// <p>是否允许键盘记录</p>
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`

	// <p>访问串有效期最大时长，秒数，允许使用访问串时需大于0且必须为86400整数倍</p>
	MaxAccessCredentialDuration *uint64 `json:"MaxAccessCredentialDuration,omitnil,omitempty" name:"MaxAccessCredentialDuration"`
}

func (r *CreateAclRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAclRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "AllowDiskRedirect")
	delete(f, "AllowAnyAccount")
	delete(f, "AllowClipFileUp")
	delete(f, "AllowClipFileDown")
	delete(f, "AllowClipTextUp")
	delete(f, "AllowClipTextDown")
	delete(f, "AllowFileUp")
	delete(f, "MaxFileUpSize")
	delete(f, "AllowFileDown")
	delete(f, "MaxFileDownSize")
	delete(f, "UserIdSet")
	delete(f, "UserGroupIdSet")
	delete(f, "DeviceIdSet")
	delete(f, "AppAssetIdSet")
	delete(f, "DeviceGroupIdSet")
	delete(f, "AccountSet")
	delete(f, "CmdTemplateIdSet")
	delete(f, "ACTemplateIdSet")
	delete(f, "AllowDiskFileUp")
	delete(f, "AllowDiskFileDown")
	delete(f, "AllowShellFileUp")
	delete(f, "AllowShellFileDown")
	delete(f, "AllowFileDel")
	delete(f, "ValidateFrom")
	delete(f, "ValidateTo")
	delete(f, "DepartmentId")
	delete(f, "AllowAccessCredential")
	delete(f, "AllowKeyboardLogger")
	delete(f, "MaxAccessCredentialDuration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAclRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAclResponseParams struct {
	// <p>新建成功的访问权限ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAclResponse struct {
	*tchttp.BaseResponse
	Response *CreateAclResponseParams `json:"Response"`
}

func (r *CreateAclResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAclResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAssetSyncJobRequestParams struct {
	// 同步资产类别，1 - 主机资产, 2 - 数据库资产，3-容器资产
	Category *uint64 `json:"Category,omitnil,omitempty" name:"Category"`
}

type CreateAssetSyncJobRequest struct {
	*tchttp.BaseRequest
	
	// 同步资产类别，1 - 主机资产, 2 - 数据库资产，3-容器资产
	Category *uint64 `json:"Category,omitnil,omitempty" name:"Category"`
}

func (r *CreateAssetSyncJobRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAssetSyncJobRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Category")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAssetSyncJobRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAssetSyncJobResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAssetSyncJobResponse struct {
	*tchttp.BaseResponse
	Response *CreateAssetSyncJobResponseParams `json:"Response"`
}

func (r *CreateAssetSyncJobResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAssetSyncJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateChangePwdTaskRequestParams struct {
	// <p>任务名</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>资产id数组</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>修改的账户数组</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>改密方式。1：使用执行账号修改密码；2：修改自身密码</p>
	ChangeMethod *int64 `json:"ChangeMethod,omitnil,omitempty" name:"ChangeMethod"`

	// <p>认证生成方式。 1:自动生成相同密码 2:自动生成不同密码 3:手动指定相同密码</p>
	AuthGenerationStrategy *int64 `json:"AuthGenerationStrategy,omitnil,omitempty" name:"AuthGenerationStrategy"`

	// <p>执行账号</p>
	RunAccount *string `json:"RunAccount,omitnil,omitempty" name:"RunAccount"`

	// <p>手动指定密码时必传</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>密码限制长度，长度大于 12 位</p>
	PasswordLength *int64 `json:"PasswordLength,omitnil,omitempty" name:"PasswordLength"`

	// <p>密码包含小写字母。0：否，1：是</p>
	SmallLetter *int64 `json:"SmallLetter,omitnil,omitempty" name:"SmallLetter"`

	// <p>密码包含大写字母。0：否，1：是</p>
	BigLetter *int64 `json:"BigLetter,omitnil,omitempty" name:"BigLetter"`

	// <p>密码包含数字。0：否，1：是</p>
	Digit *int64 `json:"Digit,omitnil,omitempty" name:"Digit"`

	// <p>密码包含的特殊字符（base64编码），包含：^[-_#();%~!+=]*$</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>改密完成通知。0：不通知<br>  1：通知</p>
	CompleteNotify *int64 `json:"CompleteNotify,omitnil,omitempty" name:"CompleteNotify"`

	// <p>通知邮箱</p>
	NotifyEmails []*string `json:"NotifyEmails,omitnil,omitempty" name:"NotifyEmails"`

	// <p>加密压缩文件密码</p>
	FilePassword *string `json:"FilePassword,omitnil,omitempty" name:"FilePassword"`

	// <p>所属部门id。“1.2.3”</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>任务类型  4-手工执行  5-周期自动执行</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>执行周期，单位天（大于等于 1，小于等于 365）</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>周期任务首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// <p>改密任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型改密任务</li><li>1： Windows 类型改密任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>改密任务协议类型</p><p>枚举值：</p><ul><li>0： 未定义，Linux改密任务类型默认值</li><li>1： Windows OpenSSH 协议</li></ul><p>默认值：0</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>改密协议端口号. Linux 改密类型协议端口号需设置为0</p><p>取值范围：[0, 65535]</p><p>默认值：0</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

type CreateChangePwdTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>任务名</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>资产id数组</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>修改的账户数组</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>改密方式。1：使用执行账号修改密码；2：修改自身密码</p>
	ChangeMethod *int64 `json:"ChangeMethod,omitnil,omitempty" name:"ChangeMethod"`

	// <p>认证生成方式。 1:自动生成相同密码 2:自动生成不同密码 3:手动指定相同密码</p>
	AuthGenerationStrategy *int64 `json:"AuthGenerationStrategy,omitnil,omitempty" name:"AuthGenerationStrategy"`

	// <p>执行账号</p>
	RunAccount *string `json:"RunAccount,omitnil,omitempty" name:"RunAccount"`

	// <p>手动指定密码时必传</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>密码限制长度，长度大于 12 位</p>
	PasswordLength *int64 `json:"PasswordLength,omitnil,omitempty" name:"PasswordLength"`

	// <p>密码包含小写字母。0：否，1：是</p>
	SmallLetter *int64 `json:"SmallLetter,omitnil,omitempty" name:"SmallLetter"`

	// <p>密码包含大写字母。0：否，1：是</p>
	BigLetter *int64 `json:"BigLetter,omitnil,omitempty" name:"BigLetter"`

	// <p>密码包含数字。0：否，1：是</p>
	Digit *int64 `json:"Digit,omitnil,omitempty" name:"Digit"`

	// <p>密码包含的特殊字符（base64编码），包含：^[-_#();%~!+=]*$</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>改密完成通知。0：不通知<br>  1：通知</p>
	CompleteNotify *int64 `json:"CompleteNotify,omitnil,omitempty" name:"CompleteNotify"`

	// <p>通知邮箱</p>
	NotifyEmails []*string `json:"NotifyEmails,omitnil,omitempty" name:"NotifyEmails"`

	// <p>加密压缩文件密码</p>
	FilePassword *string `json:"FilePassword,omitnil,omitempty" name:"FilePassword"`

	// <p>所属部门id。“1.2.3”</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>任务类型  4-手工执行  5-周期自动执行</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>执行周期，单位天（大于等于 1，小于等于 365）</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>周期任务首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// <p>改密任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型改密任务</li><li>1： Windows 类型改密任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>改密任务协议类型</p><p>枚举值：</p><ul><li>0： 未定义，Linux改密任务类型默认值</li><li>1： Windows OpenSSH 协议</li></ul><p>默认值：0</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>改密协议端口号. Linux 改密类型协议端口号需设置为0</p><p>取值范围：[0, 65535]</p><p>默认值：0</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

func (r *CreateChangePwdTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateChangePwdTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskName")
	delete(f, "DeviceIdSet")
	delete(f, "AccountSet")
	delete(f, "ChangeMethod")
	delete(f, "AuthGenerationStrategy")
	delete(f, "RunAccount")
	delete(f, "Password")
	delete(f, "PasswordLength")
	delete(f, "SmallLetter")
	delete(f, "BigLetter")
	delete(f, "Digit")
	delete(f, "Symbol")
	delete(f, "CompleteNotify")
	delete(f, "NotifyEmails")
	delete(f, "FilePassword")
	delete(f, "DepartmentId")
	delete(f, "Type")
	delete(f, "Period")
	delete(f, "FirstTime")
	delete(f, "Category")
	delete(f, "Protocol")
	delete(f, "Port")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateChangePwdTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateChangePwdTaskResponseParams struct {
	// <p>任务id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateChangePwdTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateChangePwdTaskResponseParams `json:"Response"`
}

func (r *CreateChangePwdTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateChangePwdTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCmdTemplateRequestParams struct {
	// 模板名，最大长度32字符，不能包含空白字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令列表，\n分隔，最大长度32768字节
	CmdList *string `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 标识CmdList字段前端是否为base64加密传值.0:表示非base64加密1:表示是base64加密
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

type CreateCmdTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板名，最大长度32字符，不能包含空白字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令列表，\n分隔，最大长度32768字节
	CmdList *string `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 标识CmdList字段前端是否为base64加密传值.0:表示非base64加密1:表示是base64加密
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

func (r *CreateCmdTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCmdTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "CmdList")
	delete(f, "Encoding")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCmdTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCmdTemplateResponseParams struct {
	// 新建成功后返回的记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCmdTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateCmdTemplateResponseParams `json:"Response"`
}

func (r *CreateCmdTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCmdTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceAccountRequestParams struct {
	// 主机记录ID
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 账号名
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`
}

type CreateDeviceAccountRequest struct {
	*tchttp.BaseRequest
	
	// 主机记录ID
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 账号名
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`
}

func (r *CreateDeviceAccountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceAccountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "Account")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeviceAccountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceAccountResponseParams struct {
	// 新建成功后返回的记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeviceAccountResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeviceAccountResponseParams `json:"Response"`
}

func (r *CreateDeviceAccountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceGroupRequestParams struct {
	// 资产组名，最大长度32字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资产组所属部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type CreateDeviceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 资产组名，最大长度32字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资产组所属部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *CreateDeviceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeviceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeviceGroupResponseParams struct {
	// 新建成功的资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeviceGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeviceGroupResponseParams `json:"Response"`
}

func (r *CreateDeviceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeviceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOperationTaskRequestParams struct {
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 运维任务类型,1 - 手工执行, 2 - 周期性自动执行
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 执行账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 超时时间,单位秒
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 执行脚本内容
	Script *string `json:"Script,omitnil,omitempty" name:"Script"`

	// 执行主机集合，满足条件以下三个条件：1. 资产绑定可用的专业版或国密版堡垒机服务；2、资产类型为linux资产；3、用户具有资产权限，且资产添加了指定执行账号
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 执行间隔，单位天. 手工执行时无需传入
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 首次执行日期 默认1970-01-01T08:00:01+08:00,手工执行时无需传入
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// Script参数是否需要进行base64编码后传递，1-需要进行base64编码后传递，非1值-不需要进行base64编码后传递
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

type CreateOperationTaskRequest struct {
	*tchttp.BaseRequest
	
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 运维任务类型,1 - 手工执行, 2 - 周期性自动执行
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 执行账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 超时时间,单位秒
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 执行脚本内容
	Script *string `json:"Script,omitnil,omitempty" name:"Script"`

	// 执行主机集合，满足条件以下三个条件：1. 资产绑定可用的专业版或国密版堡垒机服务；2、资产类型为linux资产；3、用户具有资产权限，且资产添加了指定执行账号
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 执行间隔，单位天. 手工执行时无需传入
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 首次执行日期 默认1970-01-01T08:00:01+08:00,手工执行时无需传入
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// Script参数是否需要进行base64编码后传递，1-需要进行base64编码后传递，非1值-不需要进行base64编码后传递
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

func (r *CreateOperationTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOperationTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Account")
	delete(f, "Timeout")
	delete(f, "Script")
	delete(f, "DeviceIdSet")
	delete(f, "Period")
	delete(f, "FirstTime")
	delete(f, "Encoding")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOperationTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOperationTaskResponseParams struct {
	// 运维任务ID
	TaskId *uint64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOperationTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateOperationTaskResponseParams `json:"Response"`
}

func (r *CreateOperationTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOperationTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceRequestParams struct {
	// <p>部署region</p>
	DeployRegion *string `json:"DeployRegion,omitnil,omitempty" name:"DeployRegion"`

	// <p>部署堡垒机的VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>部署堡垒机的SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>free： 免费版</li><li>standard： 标准版</li><li>pro： 专业版</li><li>gm： 国密版</li></ul>
	ResourceEdition *string `json:"ResourceEdition,omitnil,omitempty" name:"ResourceEdition"`

	// <p>资源节点数</p>
	ResourceNode *int64 `json:"ResourceNode,omitnil,omitempty" name:"ResourceNode"`

	// <p>计费周期</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>计费时长</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>计费模式 1预付费</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>自动续费</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>零信任堡垒机功能包</p><p>枚举值：</p><ul><li>0： 不开通</li><li>1： 付费版（含 20 用户 / 10Mbps 带宽）</li></ul>
	IOAResource *uint64 `json:"IOAResource,omitnil,omitempty" name:"IOAResource"`

	// <p>零信任用户扩展包，1 个 = 20 用户</p><p>取值范围：[0, 999]</p>
	PackageIOAUserCount *uint64 `json:"PackageIOAUserCount,omitnil,omitempty" name:"PackageIOAUserCount"`

	// <p>零信任带宽扩展包，1 个 = 4Mbps</p><p>取值范围：[0, 509]</p>
	PackageIOABandwidth *uint64 `json:"PackageIOABandwidth,omitnil,omitempty" name:"PackageIOABandwidth"`

	// <p>部署zone</p>
	DeployZone *string `json:"DeployZone,omitnil,omitempty" name:"DeployZone"`

	// <p>0非试用版，1试用版</p>
	Trial *uint64 `json:"Trial,omitnil,omitempty" name:"Trial"`

	// <p>是否共享clb</p><p>枚举值：</p><ul><li>0： 不共享</li><li>1： 共享</li></ul><p>默认值：0</p><p>公有云传0</p>
	ShareClb *uint64 `json:"ShareClb,omitnil,omitempty" name:"ShareClb"`
}

type CreateResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>部署region</p>
	DeployRegion *string `json:"DeployRegion,omitnil,omitempty" name:"DeployRegion"`

	// <p>部署堡垒机的VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>部署堡垒机的SubnetId</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>free： 免费版</li><li>standard： 标准版</li><li>pro： 专业版</li><li>gm： 国密版</li></ul>
	ResourceEdition *string `json:"ResourceEdition,omitnil,omitempty" name:"ResourceEdition"`

	// <p>资源节点数</p>
	ResourceNode *int64 `json:"ResourceNode,omitnil,omitempty" name:"ResourceNode"`

	// <p>计费周期</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>计费时长</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>计费模式 1预付费</p>
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>自动续费</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>零信任堡垒机功能包</p><p>枚举值：</p><ul><li>0： 不开通</li><li>1： 付费版（含 20 用户 / 10Mbps 带宽）</li></ul>
	IOAResource *uint64 `json:"IOAResource,omitnil,omitempty" name:"IOAResource"`

	// <p>零信任用户扩展包，1 个 = 20 用户</p><p>取值范围：[0, 999]</p>
	PackageIOAUserCount *uint64 `json:"PackageIOAUserCount,omitnil,omitempty" name:"PackageIOAUserCount"`

	// <p>零信任带宽扩展包，1 个 = 4Mbps</p><p>取值范围：[0, 509]</p>
	PackageIOABandwidth *uint64 `json:"PackageIOABandwidth,omitnil,omitempty" name:"PackageIOABandwidth"`

	// <p>部署zone</p>
	DeployZone *string `json:"DeployZone,omitnil,omitempty" name:"DeployZone"`

	// <p>0非试用版，1试用版</p>
	Trial *uint64 `json:"Trial,omitnil,omitempty" name:"Trial"`

	// <p>是否共享clb</p><p>枚举值：</p><ul><li>0： 不共享</li><li>1： 共享</li></ul><p>默认值：0</p><p>公有云传0</p>
	ShareClb *uint64 `json:"ShareClb,omitnil,omitempty" name:"ShareClb"`
}

func (r *CreateResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeployRegion")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "ResourceEdition")
	delete(f, "ResourceNode")
	delete(f, "TimeUnit")
	delete(f, "TimeSpan")
	delete(f, "PayMode")
	delete(f, "AutoRenewFlag")
	delete(f, "IOAResource")
	delete(f, "PackageIOAUserCount")
	delete(f, "PackageIOABandwidth")
	delete(f, "DeployZone")
	delete(f, "Trial")
	delete(f, "ShareClb")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateResourceResponseParams struct {
	// <p>实例Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateResourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateResourceResponseParams `json:"Response"`
}

func (r *CreateResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSyncUserTaskRequestParams struct {
	// 同步用户类型, 1-同步ioa用户
	UserKind *uint64 `json:"UserKind,omitnil,omitempty" name:"UserKind"`
}

type CreateSyncUserTaskRequest struct {
	*tchttp.BaseRequest
	
	// 同步用户类型, 1-同步ioa用户
	UserKind *uint64 `json:"UserKind,omitnil,omitempty" name:"UserKind"`
}

func (r *CreateSyncUserTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSyncUserTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserKind")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSyncUserTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSyncUserTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSyncUserTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateSyncUserTaskResponseParams `json:"Response"`
}

func (r *CreateSyncUserTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSyncUserTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserDirectoryRequestParams struct {
	// <p>目录id</p>
	DirId *uint64 `json:"DirId,omitnil,omitempty" name:"DirId"`

	// <p>目录名称</p>
	DirName *string `json:"DirName,omitnil,omitempty" name:"DirName"`

	// <p>ioa分组信息</p>
	UserOrgSet []*UserOrg `json:"UserOrgSet,omitnil,omitempty" name:"UserOrgSet"`

	// <p>ioa关联用户源类型</p>
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>ioa关联用户源名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>目录包含用户数</p>
	UserCount *uint64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`

	// <p>是否开启自动同步</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>同步周期（5段式 crontab 表达式）</p>
	SyncCron *string `json:"SyncCron,omitnil,omitempty" name:"SyncCron"`
}

type CreateUserDirectoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>目录id</p>
	DirId *uint64 `json:"DirId,omitnil,omitempty" name:"DirId"`

	// <p>目录名称</p>
	DirName *string `json:"DirName,omitnil,omitempty" name:"DirName"`

	// <p>ioa分组信息</p>
	UserOrgSet []*UserOrg `json:"UserOrgSet,omitnil,omitempty" name:"UserOrgSet"`

	// <p>ioa关联用户源类型</p>
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>ioa关联用户源名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>目录包含用户数</p>
	UserCount *uint64 `json:"UserCount,omitnil,omitempty" name:"UserCount"`

	// <p>是否开启自动同步</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>同步周期（5段式 crontab 表达式）</p>
	SyncCron *string `json:"SyncCron,omitnil,omitempty" name:"SyncCron"`
}

func (r *CreateUserDirectoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserDirectoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DirId")
	delete(f, "DirName")
	delete(f, "UserOrgSet")
	delete(f, "Source")
	delete(f, "SourceName")
	delete(f, "UserCount")
	delete(f, "AutoSync")
	delete(f, "SyncCron")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserDirectoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserDirectoryResponseParams struct {
	// <p>目录Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserDirectoryResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserDirectoryResponseParams `json:"Response"`
}

func (r *CreateUserDirectoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserDirectoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserGroupRequestParams struct {
	// <p>用户组名，最大长度32字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户组所属部门的ID，如：1.2.3</p><p>若未开启部门管理，不用设置该字段。来源：API接口 DescribeDepartments 结果返回的部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type CreateUserGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户组名，最大长度32字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户组所属部门的ID，如：1.2.3</p><p>若未开启部门管理，不用设置该字段。来源：API接口 DescribeDepartments 结果返回的部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *CreateUserGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserGroupResponseParams struct {
	// <p>新建成功的用户组ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserGroupResponseParams `json:"Response"`
}

func (r *CreateUserGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserRequestParams struct {
	// <p>用户名, 3-20个字符, 必须以英文字母开头，且不能包含字母、数字、.、_、-以外的字符</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>用户姓名，最大长度20个字符，不能包含空白字符</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>按照&quot;国家地区代码|手机号&quot;的格式输入，如: &quot;+86|xxxxxxxx&quot;。手机号和邮箱参数至少传一项</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>电子邮件。手机号和邮箱参数至少传一项</p>
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// <p>用户生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>用户失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>所属用户组ID集合</p>
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// <p>认证方式，0 - 本地， 1 - LDAP， 2 - OAuth 不传则默认为0</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>访问时间段限制， 由0、1组成的字符串，长度168(7 × 24)，代表该用户在一周中允许访问的时间段。字符串中第N个字符代表在一周中的第N个小时， 0 - 代表不允许访问，1 - 代表允许访问</p>
	ValidateTime *string `json:"ValidateTime,omitnil,omitempty" name:"ValidateTime"`

	// <p>所属部门ID，如：“1.2.3”</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type CreateUserRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户名, 3-20个字符, 必须以英文字母开头，且不能包含字母、数字、.、_、-以外的字符</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>用户姓名，最大长度20个字符，不能包含空白字符</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>按照&quot;国家地区代码|手机号&quot;的格式输入，如: &quot;+86|xxxxxxxx&quot;。手机号和邮箱参数至少传一项</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>电子邮件。手机号和邮箱参数至少传一项</p>
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// <p>用户生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>用户失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>所属用户组ID集合</p>
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// <p>认证方式，0 - 本地， 1 - LDAP， 2 - OAuth 不传则默认为0</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>访问时间段限制， 由0、1组成的字符串，长度168(7 × 24)，代表该用户在一周中允许访问的时间段。字符串中第N个字符代表在一周中的第N个小时， 0 - 代表不允许访问，1 - 代表允许访问</p>
	ValidateTime *string `json:"ValidateTime,omitnil,omitempty" name:"ValidateTime"`

	// <p>所属部门ID，如：“1.2.3”</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *CreateUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "Phone")
	delete(f, "Email")
	delete(f, "ValidateFrom")
	delete(f, "ValidateTo")
	delete(f, "GroupIdSet")
	delete(f, "AuthType")
	delete(f, "ValidateTime")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserResponseParams struct {
	// <p>新建用户的ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserResponseParams `json:"Response"`
}

func (r *CreateUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccessWhiteListRulesRequestParams struct {
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteAccessWhiteListRulesRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteAccessWhiteListRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccessWhiteListRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAccessWhiteListRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAccessWhiteListRulesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAccessWhiteListRulesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAccessWhiteListRulesResponseParams `json:"Response"`
}

func (r *DeleteAccessWhiteListRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAccessWhiteListRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAclsRequestParams struct {
	// 待删除的权限ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteAclsRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的权限ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteAclsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAclsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAclsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAclsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAclsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAclsResponseParams `json:"Response"`
}

func (r *DeleteAclsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAclsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteChangePwdTaskRequestParams struct {
	// 改密任务id列表
	IdSet []*int64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteChangePwdTaskRequest struct {
	*tchttp.BaseRequest
	
	// 改密任务id列表
	IdSet []*int64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteChangePwdTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteChangePwdTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteChangePwdTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteChangePwdTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteChangePwdTaskResponse struct {
	*tchttp.BaseResponse
	Response *DeleteChangePwdTaskResponseParams `json:"Response"`
}

func (r *DeleteChangePwdTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteChangePwdTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCmdTemplatesRequestParams struct {
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteCmdTemplatesRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteCmdTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCmdTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCmdTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCmdTemplatesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCmdTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCmdTemplatesResponseParams `json:"Response"`
}

func (r *DeleteCmdTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCmdTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceAccountsRequestParams struct {
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteDeviceAccountsRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteDeviceAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeviceAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceAccountsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeviceAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeviceAccountsResponseParams `json:"Response"`
}

func (r *DeleteDeviceAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceGroupMembersRequestParams struct {
	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需要删除的资产ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

type DeleteDeviceGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需要删除的资产ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

func (r *DeleteDeviceGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "MemberIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeviceGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceGroupMembersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeviceGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeviceGroupMembersResponseParams `json:"Response"`
}

func (r *DeleteDeviceGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceGroupsRequestParams struct {
	// 待删除的资产组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteDeviceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的资产组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteDeviceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeviceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeviceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeviceGroupsResponseParams `json:"Response"`
}

func (r *DeleteDeviceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDevicesRequestParams struct {
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDevicesResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDevicesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDevicesResponseParams `json:"Response"`
}

func (r *DeleteDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOperationTasksRequestParams struct {
	// 运维任务ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteOperationTasksRequest struct {
	*tchttp.BaseRequest
	
	// 运维任务ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteOperationTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOperationTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteOperationTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteOperationTasksResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteOperationTasksResponse struct {
	*tchttp.BaseResponse
	Response *DeleteOperationTasksResponseParams `json:"Response"`
}

func (r *DeleteOperationTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteOperationTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserDirectoryRequestParams struct {
	// 目录id集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteUserDirectoryRequest struct {
	*tchttp.BaseRequest
	
	// 目录id集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteUserDirectoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserDirectoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserDirectoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserDirectoryResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserDirectoryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserDirectoryResponseParams `json:"Response"`
}

func (r *DeleteUserDirectoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserDirectoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserGroupMembersRequestParams struct {
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需删除的成员用户ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

type DeleteUserGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 需删除的成员用户ID集合
	MemberIdSet []*uint64 `json:"MemberIdSet,omitnil,omitempty" name:"MemberIdSet"`
}

func (r *DeleteUserGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "MemberIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserGroupMembersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserGroupMembersResponseParams `json:"Response"`
}

func (r *DeleteUserGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserGroupsRequestParams struct {
	// 待删除的用户组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteUserGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的用户组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteUserGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserGroupsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserGroupsResponseParams `json:"Response"`
}

func (r *DeleteUserGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUsersRequestParams struct {
	// 待删除的用户ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type DeleteUsersRequest struct {
	*tchttp.BaseRequest
	
	// 待删除的用户ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *DeleteUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUsersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUsersResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUsersResponseParams `json:"Response"`
}

func (r *DeleteUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Department struct {
	// <p>部门ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>部门名称，1 - 256个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>部门管理员账号ID</p>
	Managers []*string `json:"Managers,omitnil,omitempty" name:"Managers"`

	// <p>管理员用户</p>
	ManagerUsers []*DepartmentManagerUser `json:"ManagerUsers,omitnil,omitempty" name:"ManagerUsers"`
}

type DepartmentManagerUser struct {
	// 管理员Id
	ManagerId *string `json:"ManagerId,omitnil,omitempty" name:"ManagerId"`

	// 管理员姓名
	ManagerName *string `json:"ManagerName,omitnil,omitempty" name:"ManagerName"`
}

type Departments struct {
	// 部门列表
	DepartmentSet []*Department `json:"DepartmentSet,omitnil,omitempty" name:"DepartmentSet"`

	// 是否开启了部门管理 true - 已开启, false - 未开启
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 当前操作UIN是否是根部门管理员
	RootManager *bool `json:"RootManager,omitnil,omitempty" name:"RootManager"`
}

// Predefined struct for user
type DeployResourceRequestParams struct {
	// <p>需要开通服务的资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>需要开通服务的地域</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>子网所在可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>需要开通服务的VPC</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>需要开通服务的子网ID，此字段即将废除，请填写DeploySubnets包含的子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>需要开通服务的子网网段，此字段即将废除，请填写DeploySubnets包含的子网</p>
	CidrBlock *string `json:"CidrBlock,omitnil,omitempty" name:"CidrBlock"`

	// <p>需要开通服务的VPC名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>需要开通服务的VPC对应的网段</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>需要开通服务的子网名称，此字段即将废除，请填写DeploySubnets包含的子网</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>需要开通实例所属的CDC集群ID</p>
	CdcClusterId *string `json:"CdcClusterId,omitnil,omitempty" name:"CdcClusterId"`

	// <p>开通堡垒机指定共享的clbId</p>
	ShareClbId *string `json:"ShareClbId,omitnil,omitempty" name:"ShareClbId"`

	// <p>0-关闭web访问堡垒机，1-开启web访问堡垒机</p>
	WebAccess *uint64 `json:"WebAccess,omitnil,omitempty" name:"WebAccess"`

	// <p>0-关闭客户端访问堡垒机，1-开启客户端访问堡垒机</p>
	ClientAccess *uint64 `json:"ClientAccess,omitnil,omitempty" name:"ClientAccess"`

	// <p>0-关闭内网访问堡垒机，1-开启内网访问堡垒机</p>
	IntranetAccess *uint64 `json:"IntranetAccess,omitnil,omitempty" name:"IntranetAccess"`

	// <p>0-关闭公网访问堡垒机，1-开启公网访问堡垒机</p>
	ExternalAccess *uint64 `json:"ExternalAccess,omitnil,omitempty" name:"ExternalAccess"`

	// <p>开通堡垒机的子网信息，最多支持2个子网</p>
	DeploySubnets []*ParamInitResourceSubnet `json:"DeploySubnets,omitnil,omitempty" name:"DeploySubnets"`

	// <p>开通内网访问的VPC ID</p>
	IntranetVpcId *string `json:"IntranetVpcId,omitnil,omitempty" name:"IntranetVpcId"`

	// <p>开通内网访问的VPC 网段</p>
	IntranetVpcCidrBlock *string `json:"IntranetVpcCidrBlock,omitnil,omitempty" name:"IntranetVpcCidrBlock"`

	// <p>开通内网访问的VPC名称</p>
	IntranetVpcName *string `json:"IntranetVpcName,omitnil,omitempty" name:"IntranetVpcName"`

	// <p>开通内网访问的子网信息，最多支持2个子网</p>
	IntranetSubnets []*ParamInitResourceSubnet `json:"IntranetSubnets,omitnil,omitempty" name:"IntranetSubnets"`
}

type DeployResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要开通服务的资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>需要开通服务的地域</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>子网所在可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>需要开通服务的VPC</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>需要开通服务的子网ID，此字段即将废除，请填写DeploySubnets包含的子网</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>需要开通服务的子网网段，此字段即将废除，请填写DeploySubnets包含的子网</p>
	CidrBlock *string `json:"CidrBlock,omitnil,omitempty" name:"CidrBlock"`

	// <p>需要开通服务的VPC名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>需要开通服务的VPC对应的网段</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>需要开通服务的子网名称，此字段即将废除，请填写DeploySubnets包含的子网</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>需要开通实例所属的CDC集群ID</p>
	CdcClusterId *string `json:"CdcClusterId,omitnil,omitempty" name:"CdcClusterId"`

	// <p>开通堡垒机指定共享的clbId</p>
	ShareClbId *string `json:"ShareClbId,omitnil,omitempty" name:"ShareClbId"`

	// <p>0-关闭web访问堡垒机，1-开启web访问堡垒机</p>
	WebAccess *uint64 `json:"WebAccess,omitnil,omitempty" name:"WebAccess"`

	// <p>0-关闭客户端访问堡垒机，1-开启客户端访问堡垒机</p>
	ClientAccess *uint64 `json:"ClientAccess,omitnil,omitempty" name:"ClientAccess"`

	// <p>0-关闭内网访问堡垒机，1-开启内网访问堡垒机</p>
	IntranetAccess *uint64 `json:"IntranetAccess,omitnil,omitempty" name:"IntranetAccess"`

	// <p>0-关闭公网访问堡垒机，1-开启公网访问堡垒机</p>
	ExternalAccess *uint64 `json:"ExternalAccess,omitnil,omitempty" name:"ExternalAccess"`

	// <p>开通堡垒机的子网信息，最多支持2个子网</p>
	DeploySubnets []*ParamInitResourceSubnet `json:"DeploySubnets,omitnil,omitempty" name:"DeploySubnets"`

	// <p>开通内网访问的VPC ID</p>
	IntranetVpcId *string `json:"IntranetVpcId,omitnil,omitempty" name:"IntranetVpcId"`

	// <p>开通内网访问的VPC 网段</p>
	IntranetVpcCidrBlock *string `json:"IntranetVpcCidrBlock,omitnil,omitempty" name:"IntranetVpcCidrBlock"`

	// <p>开通内网访问的VPC名称</p>
	IntranetVpcName *string `json:"IntranetVpcName,omitnil,omitempty" name:"IntranetVpcName"`

	// <p>开通内网访问的子网信息，最多支持2个子网</p>
	IntranetSubnets []*ParamInitResourceSubnet `json:"IntranetSubnets,omitnil,omitempty" name:"IntranetSubnets"`
}

func (r *DeployResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeployResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "ApCode")
	delete(f, "Zone")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "CidrBlock")
	delete(f, "VpcName")
	delete(f, "VpcCidrBlock")
	delete(f, "SubnetName")
	delete(f, "CdcClusterId")
	delete(f, "ShareClbId")
	delete(f, "WebAccess")
	delete(f, "ClientAccess")
	delete(f, "IntranetAccess")
	delete(f, "ExternalAccess")
	delete(f, "DeploySubnets")
	delete(f, "IntranetVpcId")
	delete(f, "IntranetVpcCidrBlock")
	delete(f, "IntranetVpcName")
	delete(f, "IntranetSubnets")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeployResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeployResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeployResourceResponse struct {
	*tchttp.BaseResponse
	Response *DeployResourceResponseParams `json:"Response"`
}

func (r *DeployResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeployResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessWhiteListRulesRequestParams struct {
	// 用户ID集合，非必需，如果使用IdSet参数则忽略Name参数
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 来源IP或网段，模糊查询，最大长度64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAccessWhiteListRulesRequest struct {
	*tchttp.BaseRequest
	
	// 用户ID集合，非必需，如果使用IdSet参数则忽略Name参数
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 来源IP或网段，模糊查询，最大长度64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAccessWhiteListRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessWhiteListRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessWhiteListRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessWhiteListRulesResponseParams struct {
	// 记录总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 访问白名单规则列表
	AccessWhiteListRuleSet []*AccessWhiteListRule `json:"AccessWhiteListRuleSet,omitnil,omitempty" name:"AccessWhiteListRuleSet"`

	// 是否放开全部来源IP，如果为true，TotalCount为0，AccessWhiteListRuleSet为空
	AllowAny *bool `json:"AllowAny,omitnil,omitempty" name:"AllowAny"`

	// 是否开启自动添加来源IP, 如果为true, 在开启访问白名单的情况下将自动添加来源IP
	AllowAuto *bool `json:"AllowAuto,omitnil,omitempty" name:"AllowAuto"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessWhiteListRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessWhiteListRulesResponseParams `json:"Response"`
}

func (r *DescribeAccessWhiteListRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessWhiteListRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountGroupsRequestParams struct {
	// 是否递归查询，0为不递归，1为递归
	DeepIn *int64 `json:"DeepIn,omitnil,omitempty" name:"DeepIn"`

	// 父账号组ID, 默认0,查询根账号组下所有分组 
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 账号组名称，模糊查询
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 分页查询，每页条数
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 获取第几页的数据
	PageNum *int64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`
}

type DescribeAccountGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 是否递归查询，0为不递归，1为递归
	DeepIn *int64 `json:"DeepIn,omitnil,omitempty" name:"DeepIn"`

	// 父账号组ID, 默认0,查询根账号组下所有分组 
	ParentId *int64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// 账号组名称，模糊查询
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 分页查询，每页条数
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 获取第几页的数据
	PageNum *int64 `json:"PageNum,omitnil,omitempty" name:"PageNum"`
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
	delete(f, "DeepIn")
	delete(f, "ParentId")
	delete(f, "GroupName")
	delete(f, "PageSize")
	delete(f, "PageNum")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccountGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountGroupsResponseParams struct {
	// 账号组总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 账号组信息
	AccountGroupSet []*AccountGroup `json:"AccountGroupSet,omitnil,omitempty" name:"AccountGroupSet"`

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

// Predefined struct for user
type DescribeAclsRequestParams struct {
	// <p>访问权限ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>访问权限名称，模糊查询，最长64字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否根据Name进行精确查询，默认值false</p>
	Exact *bool `json:"Exact,omitnil,omitempty" name:"Exact"`

	// <p>有访问权限的用户ID集合</p>
	AuthorizedUserIdSet []*uint64 `json:"AuthorizedUserIdSet,omitnil,omitempty" name:"AuthorizedUserIdSet"`

	// <p>有访问权限的资产ID集合</p>
	AuthorizedDeviceIdSet []*uint64 `json:"AuthorizedDeviceIdSet,omitnil,omitempty" name:"AuthorizedDeviceIdSet"`

	// <p>有访问权限的应用资产ID集合</p>
	AuthorizedAppAssetIdSet []*uint64 `json:"AuthorizedAppAssetIdSet,omitnil,omitempty" name:"AuthorizedAppAssetIdSet"`

	// <p>访问权限状态</p><p>枚举值：</p><ul><li>0： 所有状态</li><li>1： 已生效</li><li>2： 未生效</li><li>3： 已过期</li></ul><p>默认值：0</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>访问权限状态，1 - 已生效，2 - 未生效，3 - 已过期</p>
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// <p>部门ID，用于过滤属于某个部门的访问权限</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否根据AuthorizedDeviceIdSet,对资产账号进行精确匹配，默认false, 设置true时，确保AuthorizedDeviceIdSet只有一个元素</p>
	ExactAccount *bool `json:"ExactAccount,omitnil,omitempty" name:"ExactAccount"`

	// <p>过滤数组</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAclsRequest struct {
	*tchttp.BaseRequest
	
	// <p>访问权限ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>访问权限名称，模糊查询，最长64字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否根据Name进行精确查询，默认值false</p>
	Exact *bool `json:"Exact,omitnil,omitempty" name:"Exact"`

	// <p>有访问权限的用户ID集合</p>
	AuthorizedUserIdSet []*uint64 `json:"AuthorizedUserIdSet,omitnil,omitempty" name:"AuthorizedUserIdSet"`

	// <p>有访问权限的资产ID集合</p>
	AuthorizedDeviceIdSet []*uint64 `json:"AuthorizedDeviceIdSet,omitnil,omitempty" name:"AuthorizedDeviceIdSet"`

	// <p>有访问权限的应用资产ID集合</p>
	AuthorizedAppAssetIdSet []*uint64 `json:"AuthorizedAppAssetIdSet,omitnil,omitempty" name:"AuthorizedAppAssetIdSet"`

	// <p>访问权限状态</p><p>枚举值：</p><ul><li>0： 所有状态</li><li>1： 已生效</li><li>2： 未生效</li><li>3： 已过期</li></ul><p>默认值：0</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>访问权限状态，1 - 已生效，2 - 未生效，3 - 已过期</p>
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// <p>部门ID，用于过滤属于某个部门的访问权限</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否根据AuthorizedDeviceIdSet,对资产账号进行精确匹配，默认false, 设置true时，确保AuthorizedDeviceIdSet只有一个元素</p>
	ExactAccount *bool `json:"ExactAccount,omitnil,omitempty" name:"ExactAccount"`

	// <p>过滤数组</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAclsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAclsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Exact")
	delete(f, "AuthorizedUserIdSet")
	delete(f, "AuthorizedDeviceIdSet")
	delete(f, "AuthorizedAppAssetIdSet")
	delete(f, "Status")
	delete(f, "StatusSet")
	delete(f, "DepartmentId")
	delete(f, "ExactAccount")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAclsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAclsResponseParams struct {
	// <p>访问权限总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>访问权限列表</p>
	AclSet []*Acl `json:"AclSet,omitnil,omitempty" name:"AclSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAclsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAclsResponseParams `json:"Response"`
}

func (r *DescribeAclsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAclsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAssetSyncFlagRequestParams struct {

}

type DescribeAssetSyncFlagRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAssetSyncFlagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAssetSyncFlagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAssetSyncFlagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAssetSyncFlagResponseParams struct {
	// 资产同步标志
	AssetSyncFlags *AssetSyncFlags `json:"AssetSyncFlags,omitnil,omitempty" name:"AssetSyncFlags"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAssetSyncFlagResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAssetSyncFlagResponseParams `json:"Response"`
}

func (r *DescribeAssetSyncFlagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAssetSyncFlagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAssetSyncStatusRequestParams struct {
	// 查询的资产同步类型。1 -主机资产， 2 - 数据库资产
	Category *uint64 `json:"Category,omitnil,omitempty" name:"Category"`
}

type DescribeAssetSyncStatusRequest struct {
	*tchttp.BaseRequest
	
	// 查询的资产同步类型。1 -主机资产， 2 - 数据库资产
	Category *uint64 `json:"Category,omitnil,omitempty" name:"Category"`
}

func (r *DescribeAssetSyncStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAssetSyncStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Category")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAssetSyncStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAssetSyncStatusResponseParams struct {
	// 资产同步结果
	Status *AssetSyncStatus `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAssetSyncStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAssetSyncStatusResponseParams `json:"Response"`
}

func (r *DescribeAssetSyncStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAssetSyncStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChangePwdTaskDetailRequestParams struct {
	// <p>改密任务Id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>所属部门ID</p><p>若未开启部门管理，不用设置该字段。来源：API接口 DescribeDepartments 结果返回的部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>过滤数组，支持：InstanceId 资产ID，DeviceName 资产名称，Ip 内外IP，Account 资产账号，LastChangeStatus 上次改密状态。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移位置，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目。默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeChangePwdTaskDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>改密任务Id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>所属部门ID</p><p>若未开启部门管理，不用设置该字段。来源：API接口 DescribeDepartments 结果返回的部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>过滤数组，支持：InstanceId 资产ID，DeviceName 资产名称，Ip 内外IP，Account 资产账号，LastChangeStatus 上次改密状态。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移位置，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目。默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeChangePwdTaskDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChangePwdTaskDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OperationId")
	delete(f, "DepartmentId")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeChangePwdTaskDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChangePwdTaskDetailResponseParams struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>任务详情</p>
	Details []*ChangePwdTaskDetail `json:"Details,omitnil,omitempty" name:"Details"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeChangePwdTaskDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeChangePwdTaskDetailResponseParams `json:"Response"`
}

func (r *DescribeChangePwdTaskDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChangePwdTaskDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChangePwdTaskRequestParams struct {
	// <p>过滤数组。过滤数组。Name支持以下值: OperationId 任务ID TaskName 任务名</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>所属部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>分页偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>加密公钥</p><p>参数格式：SM2非压缩公钥</p><p>入参限制：130位HEX字符</p><p>传递此公钥时，会使用此公钥加密响应中的敏感信息，否则会使用默认加密策略加密。</p>
	ClientPublicKey *string `json:"ClientPublicKey,omitnil,omitempty" name:"ClientPublicKey"`
}

type DescribeChangePwdTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>过滤数组。过滤数组。Name支持以下值: OperationId 任务ID TaskName 任务名</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>所属部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>分页偏移量，默认0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>加密公钥</p><p>参数格式：SM2非压缩公钥</p><p>入参限制：130位HEX字符</p><p>传递此公钥时，会使用此公钥加密响应中的敏感信息，否则会使用默认加密策略加密。</p>
	ClientPublicKey *string `json:"ClientPublicKey,omitnil,omitempty" name:"ClientPublicKey"`
}

func (r *DescribeChangePwdTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChangePwdTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "DepartmentId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "ClientPublicKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeChangePwdTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeChangePwdTaskResponseParams struct {
	// <p>任务详情</p>
	Tasks []*ChangePwdTaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>任务总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeChangePwdTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeChangePwdTaskResponseParams `json:"Response"`
}

func (r *DescribeChangePwdTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeChangePwdTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCmdTemplatesRequestParams struct {
	// 命令模板ID集合，非必需
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 命令模板名，模糊查询，最大长度64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令模板类型 1-内置模板 2-自定义模板
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 命令模板类型 1-内置模板 2-自定义模板
	TypeSet []*uint64 `json:"TypeSet,omitnil,omitempty" name:"TypeSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCmdTemplatesRequest struct {
	*tchttp.BaseRequest
	
	// 命令模板ID集合，非必需
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 命令模板名，模糊查询，最大长度64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令模板类型 1-内置模板 2-自定义模板
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 命令模板类型 1-内置模板 2-自定义模板
	TypeSet []*uint64 `json:"TypeSet,omitnil,omitempty" name:"TypeSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCmdTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCmdTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "TypeSet")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCmdTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCmdTemplatesResponseParams struct {
	// 命令模板列表
	CmdTemplateSet []*CmdTemplate `json:"CmdTemplateSet,omitnil,omitempty" name:"CmdTemplateSet"`

	// 总记录数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCmdTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCmdTemplatesResponseParams `json:"Response"`
}

func (r *DescribeCmdTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCmdTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDepartmentsRequestParams struct {

}

type DescribeDepartmentsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDepartmentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDepartmentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDepartmentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDepartmentsResponseParams struct {
	// 部门列表
	Departments *Departments `json:"Departments,omitnil,omitempty" name:"Departments"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDepartmentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDepartmentsResponseParams `json:"Response"`
}

func (r *DescribeDepartmentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDepartmentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceAccountsRequestParams struct {
	// <p>主机账号ID集合，非必需，如果使用IdSet则忽略其他过滤参数</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>主机账号名</p><p>模糊查询，不能单独出现，必须与入参 DeviceId 一起提交</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>主机ID，未使用IdSet时必须携带</p>
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDeviceAccountsRequest struct {
	*tchttp.BaseRequest
	
	// <p>主机账号ID集合，非必需，如果使用IdSet则忽略其他过滤参数</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>主机账号名</p><p>模糊查询，不能单独出现，必须与入参 DeviceId 一起提交</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>主机ID，未使用IdSet时必须携带</p>
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量，默认20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDeviceAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Account")
	delete(f, "DeviceId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceAccountsResponseParams struct {
	// <p>记录总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>账号信息列表</p>
	DeviceAccountSet []*DeviceAccount `json:"DeviceAccountSet,omitnil,omitempty" name:"DeviceAccountSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceAccountsResponseParams `json:"Response"`
}

func (r *DescribeDeviceAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceCountRequestParams struct {
	// 地域码
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// 用户VPC实例ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 堡垒机服务ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资产类型,1-Linux, 2-Windows,3-MySQL,4-SqlServer 不传-全部
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 是否绑定服务,1-已绑定, 2-未绑定， 不传-全部
	BindResource *uint64 `json:"BindResource,omitnil,omitempty" name:"BindResource"`
}

type DescribeDeviceCountRequest struct {
	*tchttp.BaseRequest
	
	// 地域码
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// 用户VPC实例ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 堡垒机服务ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资产类型,1-Linux, 2-Windows,3-MySQL,4-SqlServer 不传-全部
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 是否绑定服务,1-已绑定, 2-未绑定， 不传-全部
	BindResource *uint64 `json:"BindResource,omitnil,omitempty" name:"BindResource"`
}

func (r *DescribeDeviceCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApCode")
	delete(f, "VpcId")
	delete(f, "ResourceId")
	delete(f, "Kind")
	delete(f, "BindResource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceCountResponseParams struct {
	// 主机总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceCountResponseParams `json:"Response"`
}

func (r *DescribeDeviceCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceCountSummaryRequestParams struct {

}

type DescribeDeviceCountSummaryRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeDeviceCountSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceCountSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceCountSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceCountSummaryResponseParams struct {
	// 各种类型的资产总数
	DeviceCountSet []*DeviceCount `json:"DeviceCountSet,omitnil,omitempty" name:"DeviceCountSet"`

	// 各种类型应用资产总数
	AppAssetCountSet []*DeviceCount `json:"AppAssetCountSet,omitnil,omitempty" name:"AppAssetCountSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceCountSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceCountSummaryResponseParams `json:"Response"`
}

func (r *DescribeDeviceCountSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceCountSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceGroupMembersRequestParams struct {
	// true - 查询已在该资产组的资产，false - 查询未在该资产组的资产
	Bound *bool `json:"Bound,omitnil,omitempty" name:"Bound"`

	// 资产组ID，Id和IdSet二选一
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 资产组ID集合，传Id，IdSet不生效。
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 资产名或资产IP，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 主机绑定的堡垒机服务ID集合  未绑定的通过Filters进行传递
	ResourceIdSet []*string `json:"ResourceIdSet,omitnil,omitempty" name:"ResourceIdSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 资产类型，1 - Linux，2 - Windows，3 - MySQL，4 - SQLServer
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 资产类型集合，1 - Linux，2 - Windows，3 - MySQL，4 - SQLServer
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// 所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 过滤条件,支持 BindingStatus｜VpcId ｜InstanceId ｜DeviceAccount ｜ManageDimension｜DomainId｜Ip｜Name
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 过滤条件，可按照标签键、标签进行过滤。如果同时指定标签键和标签过滤条件，它们之间为“AND”的关系
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribeDeviceGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// true - 查询已在该资产组的资产，false - 查询未在该资产组的资产
	Bound *bool `json:"Bound,omitnil,omitempty" name:"Bound"`

	// 资产组ID，Id和IdSet二选一
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 资产组ID集合，传Id，IdSet不生效。
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 资产名或资产IP，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 主机绑定的堡垒机服务ID集合  未绑定的通过Filters进行传递
	ResourceIdSet []*string `json:"ResourceIdSet,omitnil,omitempty" name:"ResourceIdSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 资产类型，1 - Linux，2 - Windows，3 - MySQL，4 - SQLServer
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 资产类型集合，1 - Linux，2 - Windows，3 - MySQL，4 - SQLServer
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// 所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 过滤条件,支持 BindingStatus｜VpcId ｜InstanceId ｜DeviceAccount ｜ManageDimension｜DomainId｜Ip｜Name
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 过滤条件，可按照标签键、标签进行过滤。如果同时指定标签键和标签过滤条件，它们之间为“AND”的关系
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribeDeviceGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Bound")
	delete(f, "Id")
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "ResourceIdSet")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Kind")
	delete(f, "KindSet")
	delete(f, "DepartmentId")
	delete(f, "Filters")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceGroupMembersResponseParams struct {
	// 资产组成员总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 资产组成员列表
	DeviceSet []*Device `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceGroupMembersResponseParams `json:"Response"`
}

func (r *DescribeDeviceGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceGroupsRequestParams struct {
	// 资产组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 资产组名，最长64个字符，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，缺省20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 部门ID，用于过滤属于某个部门的资产组
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type DescribeDeviceGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 资产组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 资产组名，最长64个字符，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，缺省20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 部门ID，用于过滤属于某个部门的资产组
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *DescribeDeviceGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeviceGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeviceGroupsResponseParams struct {
	// 资产组总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 资产组列表
	GroupSet []*Group `json:"GroupSet,omitnil,omitempty" name:"GroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeviceGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeviceGroupsResponseParams `json:"Response"`
}

func (r *DescribeDeviceGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeviceGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDevicesRequestParams struct {
	// <p>资产ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>资产名或资产IP，模糊查询</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>暂未使用</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>地域码集合</p>
	ApCodeSet []*string `json:"ApCodeSet,omitnil,omitempty" name:"ApCodeSet"`

	// <p>操作系统类型, 1 - Linux, 2 - Windows, 3 - MySQL, 4 - SQLServer</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量</p><p>取值范围：[0, 500]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>有该资产访问权限的用户ID集合</p>
	AuthorizedUserIdSet []*uint64 `json:"AuthorizedUserIdSet,omitnil,omitempty" name:"AuthorizedUserIdSet"`

	// <p>过滤条件，资产绑定的堡垒机服务ID集合</p>
	ResourceIdSet []*string `json:"ResourceIdSet,omitnil,omitempty" name:"ResourceIdSet"`

	// <p>可提供按照多种类型过滤, 1 - Linux, 2 - Windows, 3 - MySQL, 4 - SQLServer</p>
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// <p>资产是否包含托管账号。1，包含；0，不包含</p><p>已废弃</p>
	ManagedAccount *string `json:"ManagedAccount,omitnil,omitempty" name:"ManagedAccount"`

	// <p>过滤条件，可按照部门ID进行过滤</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>资产所属云账号id</p>
	AccountIdSet []*uint64 `json:"AccountIdSet,omitnil,omitempty" name:"AccountIdSet"`

	// <p>云厂商类型，1-腾讯云，2-阿里云</p>
	ProviderTypeSet []*uint64 `json:"ProviderTypeSet,omitnil,omitempty" name:"ProviderTypeSet"`

	// <p>同步的云资产状态，标记同步的资产的状态情况，0-已删除,1-正常,2-已隔离,3-已过期</p>
	CloudDeviceStatusSet []*uint64 `json:"CloudDeviceStatusSet,omitnil,omitempty" name:"CloudDeviceStatusSet"`

	// <p>过滤条件，可按照标签键、标签进行过滤。如果同时指定标签键和标签过滤条件，它们之间为“AND”的关系</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>过滤数组。支持的Name：<br>BindingStatus 绑定状态</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>所属成员 AppId</p>
	OwnerAppIds []*uint64 `json:"OwnerAppIds,omitnil,omitempty" name:"OwnerAppIds"`
}

type DescribeDevicesRequest struct {
	*tchttp.BaseRequest
	
	// <p>资产ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>资产名或资产IP，模糊查询</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>暂未使用</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>地域码集合</p>
	ApCodeSet []*string `json:"ApCodeSet,omitnil,omitempty" name:"ApCodeSet"`

	// <p>操作系统类型, 1 - Linux, 2 - Windows, 3 - MySQL, 4 - SQLServer</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页条目数量</p><p>取值范围：[0, 500]</p><p>默认值：20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>有该资产访问权限的用户ID集合</p>
	AuthorizedUserIdSet []*uint64 `json:"AuthorizedUserIdSet,omitnil,omitempty" name:"AuthorizedUserIdSet"`

	// <p>过滤条件，资产绑定的堡垒机服务ID集合</p>
	ResourceIdSet []*string `json:"ResourceIdSet,omitnil,omitempty" name:"ResourceIdSet"`

	// <p>可提供按照多种类型过滤, 1 - Linux, 2 - Windows, 3 - MySQL, 4 - SQLServer</p>
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// <p>资产是否包含托管账号。1，包含；0，不包含</p><p>已废弃</p>
	ManagedAccount *string `json:"ManagedAccount,omitnil,omitempty" name:"ManagedAccount"`

	// <p>过滤条件，可按照部门ID进行过滤</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>资产所属云账号id</p>
	AccountIdSet []*uint64 `json:"AccountIdSet,omitnil,omitempty" name:"AccountIdSet"`

	// <p>云厂商类型，1-腾讯云，2-阿里云</p>
	ProviderTypeSet []*uint64 `json:"ProviderTypeSet,omitnil,omitempty" name:"ProviderTypeSet"`

	// <p>同步的云资产状态，标记同步的资产的状态情况，0-已删除,1-正常,2-已隔离,3-已过期</p>
	CloudDeviceStatusSet []*uint64 `json:"CloudDeviceStatusSet,omitnil,omitempty" name:"CloudDeviceStatusSet"`

	// <p>过滤条件，可按照标签键、标签进行过滤。如果同时指定标签键和标签过滤条件，它们之间为“AND”的关系</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>过滤数组。支持的Name：<br>BindingStatus 绑定状态</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>所属成员 AppId</p>
	OwnerAppIds []*uint64 `json:"OwnerAppIds,omitnil,omitempty" name:"OwnerAppIds"`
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
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Ip")
	delete(f, "ApCodeSet")
	delete(f, "Kind")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "AuthorizedUserIdSet")
	delete(f, "ResourceIdSet")
	delete(f, "KindSet")
	delete(f, "ManagedAccount")
	delete(f, "DepartmentId")
	delete(f, "AccountIdSet")
	delete(f, "ProviderTypeSet")
	delete(f, "CloudDeviceStatusSet")
	delete(f, "TagFilters")
	delete(f, "Filters")
	delete(f, "OwnerAppIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDevicesResponseParams struct {
	// <p>资产总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>资产信息列表</p>
	DeviceSet []*Device `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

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
type DescribeDomainsRequestParams struct {
	// <p>每页条目数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>条件过滤</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>每页条目数量，默认20，最大500</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>条件过滤</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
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
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDomainsResponseParams struct {
	// <p>网络域总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>网络域列表</p>
	DomainSet []*Domain `json:"DomainSet,omitnil,omitempty" name:"DomainSet"`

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
type DescribeLDAPUnitSetRequestParams struct {
	// <p>是否开启LDAP认证，true-开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>用户名映射属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>部门过滤</p>
	AttributeUnit *string `json:"AttributeUnit,omitnil,omitempty" name:"AttributeUnit"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>网络域Id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeLDAPUnitSetRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否开启LDAP认证，true-开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>用户名映射属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>部门过滤</p>
	AttributeUnit *string `json:"AttributeUnit,omitnil,omitempty" name:"AttributeUnit"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>网络域Id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeLDAPUnitSetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLDAPUnitSetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Enable")
	delete(f, "Ip")
	delete(f, "Port")
	delete(f, "EnableSSL")
	delete(f, "BaseDN")
	delete(f, "AdminAccount")
	delete(f, "AdminPassword")
	delete(f, "AttributeUserName")
	delete(f, "AttributeUnit")
	delete(f, "IpBackup")
	delete(f, "DomainId")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLDAPUnitSetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLDAPUnitSetResponseParams struct {
	// <p>ou 列表</p>
	UnitSet []*string `json:"UnitSet,omitnil,omitempty" name:"UnitSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLDAPUnitSetResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLDAPUnitSetResponseParams `json:"Response"`
}

func (r *DescribeLDAPUnitSetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLDAPUnitSetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLoginEventRequestParams struct {
	// 用户名，如果不包含其他条件时对user_name or real_name两个字段模糊查询
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 姓名，模糊查询
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 查询时间范围，起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询时间范围，结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 来源IP，模糊查询
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// 登录入口：1-字符界面,2-图形界面，3-web页面, 4-API
	Entry *uint64 `json:"Entry,omitnil,omitempty" name:"Entry"`

	// 登录入口：1-字符界面,2-图形界面，3-web页面, 4-API
	EntrySet []*uint64 `json:"EntrySet,omitnil,omitempty" name:"EntrySet"`

	// 操作结果，1-成功，2-失败
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 操作结果，1-成功，2-失败
	ResultSet []*uint64 `json:"ResultSet,omitnil,omitempty" name:"ResultSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页每页记录数，默认20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeLoginEventRequest struct {
	*tchttp.BaseRequest
	
	// 用户名，如果不包含其他条件时对user_name or real_name两个字段模糊查询
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 姓名，模糊查询
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 查询时间范围，起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询时间范围，结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 来源IP，模糊查询
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// 登录入口：1-字符界面,2-图形界面，3-web页面, 4-API
	Entry *uint64 `json:"Entry,omitnil,omitempty" name:"Entry"`

	// 登录入口：1-字符界面,2-图形界面，3-web页面, 4-API
	EntrySet []*uint64 `json:"EntrySet,omitnil,omitempty" name:"EntrySet"`

	// 操作结果，1-成功，2-失败
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 操作结果，1-成功，2-失败
	ResultSet []*uint64 `json:"ResultSet,omitnil,omitempty" name:"ResultSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页每页记录数，默认20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeLoginEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLoginEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "SourceIp")
	delete(f, "Entry")
	delete(f, "EntrySet")
	delete(f, "Result")
	delete(f, "ResultSet")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeLoginEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeLoginEventResponseParams struct {
	// 登录日志列表
	LoginEventSet []*LoginEvent `json:"LoginEventSet,omitnil,omitempty" name:"LoginEventSet"`

	// 总记录数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeLoginEventResponse struct {
	*tchttp.BaseResponse
	Response *DescribeLoginEventResponseParams `json:"Response"`
}

func (r *DescribeLoginEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeLoginEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOperationEventRequestParams struct {
	// 用户名，如果不包含其他条件时对user_name or real_name两个字段模糊查询
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 姓名，模糊查询
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 查询时间范围，起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询时间范围，结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 来源IP，模糊查询
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// 操作类型，参考DescribeOperationType返回结果
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 操作类型，参考DescribeOperationType返回结果
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// 操作结果，1-成功，2-失败
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 操作结果，1-成功，2-失败
	ResultSet []*uint64 `json:"ResultSet,omitnil,omitempty" name:"ResultSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页每页记录数，默认20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeOperationEventRequest struct {
	*tchttp.BaseRequest
	
	// 用户名，如果不包含其他条件时对user_name or real_name两个字段模糊查询
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 姓名，模糊查询
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 查询时间范围，起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询时间范围，结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 来源IP，模糊查询
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// 操作类型，参考DescribeOperationType返回结果
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 操作类型，参考DescribeOperationType返回结果
	KindSet []*uint64 `json:"KindSet,omitnil,omitempty" name:"KindSet"`

	// 操作结果，1-成功，2-失败
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 操作结果，1-成功，2-失败
	ResultSet []*uint64 `json:"ResultSet,omitnil,omitempty" name:"ResultSet"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页每页记录数，默认20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeOperationEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOperationEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "SourceIp")
	delete(f, "Kind")
	delete(f, "KindSet")
	delete(f, "Result")
	delete(f, "ResultSet")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOperationEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOperationEventResponseParams struct {
	// 操作日志列表
	OperationEventSet []*OperationEvent `json:"OperationEventSet,omitnil,omitempty" name:"OperationEventSet"`

	// 总记录数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOperationEventResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOperationEventResponseParams `json:"Response"`
}

func (r *DescribeOperationEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOperationEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOperationTaskRequestParams struct {
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 运维任务类型，1 - 手工执行任务， 2 - 周期性任务
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeOperationTaskRequest struct {
	*tchttp.BaseRequest
	
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 运维任务类型，1 - 手工执行任务， 2 - 周期性任务
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数，默认20
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeOperationTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOperationTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOperationTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOperationTaskResponseParams struct {
	// 运维任务列表
	OperationTasks []*OperationTask `json:"OperationTasks,omitnil,omitempty" name:"OperationTasks"`

	// 任务总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOperationTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOperationTaskResponseParams `json:"Response"`
}

func (r *DescribeOperationTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOperationTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourcesRequestParams struct {
	// <p>地域码, 如: ap-guangzhou</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>堡垒机开通时指定的VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>资源ID集合，当传入ID集合时忽略 ApCode 和 VpcId</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>每页条目数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>地域码, 如: ap-guangzhou</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>堡垒机开通时指定的VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>资源ID集合，当传入ID集合时忽略 ApCode 和 VpcId</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>每页条目数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApCode")
	delete(f, "VpcId")
	delete(f, "ResourceIds")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourcesResponseParams struct {
	// <p>堡垒机资源列表</p>
	ResourceSet []*Resource `json:"ResourceSet,omitnil,omitempty" name:"ResourceSet"`

	// <p>堡垒机资源数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourcesResponseParams `json:"Response"`
}

func (r *DescribeResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecuritySettingRequestParams struct {

}

type DescribeSecuritySettingRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeSecuritySettingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecuritySettingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSecuritySettingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecuritySettingResponseParams struct {
	// 无
	SecuritySetting *SecuritySetting `json:"SecuritySetting,omitnil,omitempty" name:"SecuritySetting"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSecuritySettingResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSecuritySettingResponseParams `json:"Response"`
}

func (r *DescribeSecuritySettingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecuritySettingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSourceTypesRequestParams struct {

}

type DescribeSourceTypesRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeSourceTypesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSourceTypesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSourceTypesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSourceTypesResponseParams struct {
	// <p>认证源总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>认证源信息</p>
	SourceTypeSet []*SourceType `json:"SourceTypeSet,omitnil,omitempty" name:"SourceTypeSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSourceTypesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSourceTypesResponseParams `json:"Response"`
}

func (r *DescribeSourceTypesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSourceTypesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTicketsRequestParams struct {
	// 状态：0待提交(草稿)，1待审批，2批准，3已执行，4驳回
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// 工单类型：0-运维工单，1-权限工单
	TicketType *string `json:"TicketType,omitnil,omitempty" name:"TicketType"`

	// 过滤数组
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 资产过滤数组
	DeviceFilters []*Filter `json:"DeviceFilters,omitnil,omitempty" name:"DeviceFilters"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTicketsRequest struct {
	*tchttp.BaseRequest
	
	// 状态：0待提交(草稿)，1待审批，2批准，3已执行，4驳回
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// 工单类型：0-运维工单，1-权限工单
	TicketType *string `json:"TicketType,omitnil,omitempty" name:"TicketType"`

	// 过滤数组
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 资产过滤数组
	DeviceFilters []*Filter `json:"DeviceFilters,omitnil,omitempty" name:"DeviceFilters"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTicketsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTicketsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StatusSet")
	delete(f, "TicketType")
	delete(f, "Filters")
	delete(f, "DeviceFilters")
	delete(f, "DepartmentId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTicketsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTicketsResponseParams struct {
	// 运维工单总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 运维工单列表
	TicketSet []*Ticket `json:"TicketSet,omitnil,omitempty" name:"TicketSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTicketsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTicketsResponseParams `json:"Response"`
}

func (r *DescribeTicketsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTicketsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDirectoryRequestParams struct {
	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeUserDirectoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeUserDirectoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDirectoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserDirectoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserDirectoryResponseParams struct {
	// <p>用户目录集</p>
	UserDirSet []*UserDirectory `json:"UserDirSet,omitnil,omitempty" name:"UserDirSet"`

	// <p>用户目录集总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserDirectoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserDirectoryResponseParams `json:"Response"`
}

func (r *DescribeUserDirectoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserDirectoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserGroupMembersRequestParams struct {
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// true - 查询已添加到该用户组的用户，false - 查询未添加到该用户组的用户
	Bound *bool `json:"Bound,omitnil,omitempty" name:"Bound"`

	// 用户名或用户姓名，最长64个字符，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type DescribeUserGroupMembersRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// true - 查询已添加到该用户组的用户，false - 查询未添加到该用户组的用户
	Bound *bool `json:"Bound,omitnil,omitempty" name:"Bound"`

	// 用户名或用户姓名，最长64个字符，模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *DescribeUserGroupMembersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserGroupMembersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Bound")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserGroupMembersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserGroupMembersResponseParams struct {
	// 用户组成员总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 用户组成员列表
	UserSet []*User `json:"UserSet,omitnil,omitempty" name:"UserSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserGroupMembersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserGroupMembersResponseParams `json:"Response"`
}

func (r *DescribeUserGroupMembersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserGroupsRequestParams struct {
	// 用户组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 用户组名，模糊查询,长度：0-64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，缺省20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 部门ID，用于过滤属于某个部门的用户组
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type DescribeUserGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 用户组名，模糊查询,长度：0-64字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，缺省20，最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 部门ID，用于过滤属于某个部门的用户组
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *DescribeUserGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserGroupsResponseParams struct {
	// 用户组总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 用户组列表
	GroupSet []*Group `json:"GroupSet,omitnil,omitempty" name:"GroupSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserGroupsResponseParams `json:"Response"`
}

func (r *DescribeUserGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSyncStatusRequestParams struct {
	// 获取用户同步状态， 1-获取ioa用户同步状态
	UserKind *uint64 `json:"UserKind,omitnil,omitempty" name:"UserKind"`
}

type DescribeUserSyncStatusRequest struct {
	*tchttp.BaseRequest
	
	// 获取用户同步状态， 1-获取ioa用户同步状态
	UserKind *uint64 `json:"UserKind,omitnil,omitempty" name:"UserKind"`
}

func (r *DescribeUserSyncStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSyncStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserKind")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserSyncStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSyncStatusResponseParams struct {
	// 用户同步状态
	Status *AssetSyncStatus `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserSyncStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserSyncStatusResponseParams `json:"Response"`
}

func (r *DescribeUserSyncStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSyncStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsersRequestParams struct {
	// 如果IdSet不为空，则忽略其他参数
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 模糊查询，IdSet、UserName、Phone为空时才生效，对用户名和姓名进行模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 精确查询，IdSet为空时才生效
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 精确查询，IdSet、UserName为空时才生效。
	// 大陆手机号直接填写，如果是其他国家、地区号码,按照"国家地区代码|手机号"的格式输入。如: "+852|xxxxxxxx"
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 邮箱，精确查询
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// 查询具有指定资产ID访问权限的用户
	AuthorizedDeviceIdSet []*uint64 `json:"AuthorizedDeviceIdSet,omitnil,omitempty" name:"AuthorizedDeviceIdSet"`

	// 查询具有指定应用资产ID访问权限的用户
	AuthorizedAppAssetIdSet []*uint64 `json:"AuthorizedAppAssetIdSet,omitnil,omitempty" name:"AuthorizedAppAssetIdSet"`

	// 认证方式，0 - 本地, 1 - LDAP, 2 - OAuth, 3-ioa 不传为全部
	AuthTypeSet []*uint64 `json:"AuthTypeSet,omitnil,omitempty" name:"AuthTypeSet"`

	// 部门ID，用于过滤属于某个部门的用户
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 参数过滤数组
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 是否获取cam用户, 0-否，1-是
	IsCamUser *uint64 `json:"IsCamUser,omitnil,omitempty" name:"IsCamUser"`

	// 用户来源，0-bh，1-ioa,不传为全部
	UserFromSet []*uint64 `json:"UserFromSet,omitnil,omitempty" name:"UserFromSet"`
}

type DescribeUsersRequest struct {
	*tchttp.BaseRequest
	
	// 如果IdSet不为空，则忽略其他参数
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// 模糊查询，IdSet、UserName、Phone为空时才生效，对用户名和姓名进行模糊查询
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页条目数量，默认20, 最大500
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 精确查询，IdSet为空时才生效
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 精确查询，IdSet、UserName为空时才生效。
	// 大陆手机号直接填写，如果是其他国家、地区号码,按照"国家地区代码|手机号"的格式输入。如: "+852|xxxxxxxx"
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 邮箱，精确查询
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// 查询具有指定资产ID访问权限的用户
	AuthorizedDeviceIdSet []*uint64 `json:"AuthorizedDeviceIdSet,omitnil,omitempty" name:"AuthorizedDeviceIdSet"`

	// 查询具有指定应用资产ID访问权限的用户
	AuthorizedAppAssetIdSet []*uint64 `json:"AuthorizedAppAssetIdSet,omitnil,omitempty" name:"AuthorizedAppAssetIdSet"`

	// 认证方式，0 - 本地, 1 - LDAP, 2 - OAuth, 3-ioa 不传为全部
	AuthTypeSet []*uint64 `json:"AuthTypeSet,omitnil,omitempty" name:"AuthTypeSet"`

	// 部门ID，用于过滤属于某个部门的用户
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 参数过滤数组
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 是否获取cam用户, 0-否，1-是
	IsCamUser *uint64 `json:"IsCamUser,omitnil,omitempty" name:"IsCamUser"`

	// 用户来源，0-bh，1-ioa,不传为全部
	UserFromSet []*uint64 `json:"UserFromSet,omitnil,omitempty" name:"UserFromSet"`
}

func (r *DescribeUsersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "UserName")
	delete(f, "Phone")
	delete(f, "Email")
	delete(f, "AuthorizedDeviceIdSet")
	delete(f, "AuthorizedAppAssetIdSet")
	delete(f, "AuthTypeSet")
	delete(f, "DepartmentId")
	delete(f, "Filters")
	delete(f, "IsCamUser")
	delete(f, "UserFromSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUsersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsersResponseParams struct {
	// 用户总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 用户列表
	UserSet []*User `json:"UserSet,omitnil,omitempty" name:"UserSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUsersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUsersResponseParams `json:"Response"`
}

func (r *DescribeUsersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Device struct {
	// <p>资产ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>实例ID，对应CVM、CDB等实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>地域编码</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>地域名称</p>
	ApName *string `json:"ApName,omitnil,omitempty" name:"ApName"`

	// <p>操作系统名称</p>
	OsName *string `json:"OsName,omitnil,omitempty" name:"OsName"`

	// <p>资产类型 1 - Linux, 2 - Windows, 3 - MySQL, 4 - SQLServer</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>管理端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>所属资产组列表</p>
	GroupSet []*Group `json:"GroupSet,omitnil,omitempty" name:"GroupSet"`

	// <p>资产绑定的账号数</p>
	AccountCount *uint64 `json:"AccountCount,omitnil,omitempty" name:"AccountCount"`

	// <p>VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>堡垒机服务信息，注意没有绑定服务时为null</p>
	Resource *Resource `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>资产所属部门</p>
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>数据库资产的多节点</p>
	IpPortSet []*string `json:"IpPortSet,omitnil,omitempty" name:"IpPortSet"`

	// <p>网络域Id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>网络域名称</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>是否启用SSL，仅支持Redis资产。0：禁用 1：启用</p>
	EnableSSL *int64 `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>已上传的SSL证书名称</p>
	SSLCertName *string `json:"SSLCertName,omitnil,omitempty" name:"SSLCertName"`

	// <p>IOA侧的资源ID</p>
	IOAId *int64 `json:"IOAId,omitnil,omitempty" name:"IOAId"`

	// <p>K8S集群托管维度。1-集群，2-命名空间，3-工作负载</p>
	ManageDimension *uint64 `json:"ManageDimension,omitnil,omitempty" name:"ManageDimension"`

	// <p>K8S集群托管账号id</p>
	ManageAccountId *uint64 `json:"ManageAccountId,omitnil,omitempty" name:"ManageAccountId"`

	// <p>K8S集群命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>K8S集群工作负载</p>
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`

	// <p>K8S集群pod已同步数量</p>
	SyncPodCount *uint64 `json:"SyncPodCount,omitnil,omitempty" name:"SyncPodCount"`

	// <p>K8S集群pod总数量</p>
	TotalPodCount *uint64 `json:"TotalPodCount,omitnil,omitempty" name:"TotalPodCount"`

	// <p>云账号id</p>
	CloudAccountId *uint64 `json:"CloudAccountId,omitnil,omitempty" name:"CloudAccountId"`

	// <p>云账号名称</p>
	CloudAccountName *string `json:"CloudAccountName,omitnil,omitempty" name:"CloudAccountName"`

	// <p>云厂商类型1-腾讯云，2-阿里云</p>
	ProviderType *uint64 `json:"ProviderType,omitnil,omitempty" name:"ProviderType"`

	// <p>云厂商名称</p>
	ProviderName *string `json:"ProviderName,omitnil,omitempty" name:"ProviderName"`

	// <p>同步的云资产状态，标记同步的资产的状态情况，0-已删除,1-正常,2-已隔离,3-已过期</p>
	SyncCloudDeviceStatus *uint64 `json:"SyncCloudDeviceStatus,omitnil,omitempty" name:"SyncCloudDeviceStatus"`

	// <p>所属账号 AppId</p>
	OwnerAppId *uint64 `json:"OwnerAppId,omitnil,omitempty" name:"OwnerAppId"`

	// <p>所属账号 UIN</p>
	OwnerAccountUin *string `json:"OwnerAccountUin,omitnil,omitempty" name:"OwnerAccountUin"`

	// <p>所属账号展示名</p>
	OwnerAccountName *string `json:"OwnerAccountName,omitnil,omitempty" name:"OwnerAccountName"`
}

type DeviceAccount struct {
	// 账号ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 主机ID
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 账号名
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// true-已托管密码，false-未托管密码
	BoundPassword *bool `json:"BoundPassword,omitnil,omitempty" name:"BoundPassword"`

	// true-已托管私钥，false-未托管私钥
	BoundPrivateKey *bool `json:"BoundPrivateKey,omitnil,omitempty" name:"BoundPrivateKey"`

	// 是否托管凭证, true-托管，false-未托管
	BoundKubeconfig *bool `json:"BoundKubeconfig,omitnil,omitempty" name:"BoundKubeconfig"`

	// 是否为k8s资产管理账号	
	IsK8SManageAccount *bool `json:"IsK8SManageAccount,omitnil,omitempty" name:"IsK8SManageAccount"`
}

type DeviceCount struct {
	// 资产类型
	Kind *int64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 资产数目
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

// Predefined struct for user
type DisableClientTcpAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DisableClientTcpAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DisableClientTcpAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableClientTcpAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableClientTcpAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableClientTcpAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableClientTcpAccessResponse struct {
	*tchttp.BaseResponse
	Response *DisableClientTcpAccessResponseParams `json:"Response"`
}

func (r *DisableClientTcpAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableClientTcpAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableExternalAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DisableExternalAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DisableExternalAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableExternalAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableExternalAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableExternalAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableExternalAccessResponse struct {
	*tchttp.BaseResponse
	Response *DisableExternalAccessResponseParams `json:"Response"`
}

func (r *DisableExternalAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableExternalAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableIntranetAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DisableIntranetAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DisableIntranetAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableIntranetAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableIntranetAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableIntranetAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableIntranetAccessResponse struct {
	*tchttp.BaseResponse
	Response *DisableIntranetAccessResponseParams `json:"Response"`
}

func (r *DisableIntranetAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableIntranetAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableWebAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DisableWebAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DisableWebAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableWebAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableWebAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableWebAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableWebAccessResponse struct {
	*tchttp.BaseResponse
	Response *DisableWebAccessResponseParams `json:"Response"`
}

func (r *DisableWebAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableWebAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Domain struct {
	// <p>自增id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>网络域id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>网络域名称</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>堡垒机id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>ip或网段</p><p>参数格式：ip：192.168.0.1；网段 192.168.0.0/24</p>
	WhiteIpSet []*string `json:"WhiteIpSet,omitnil,omitempty" name:"WhiteIpSet"`

	// <p>是否启用  默认 1启用 0禁用</p>
	Enabled *uint64 `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>状态 0-已断开  1-已连接</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>网络域创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>是否资源默认网络域 1-资源默认网络域 0-用户添加网络域</p>
	Default *uint64 `json:"Default,omitnil,omitempty" name:"Default"`
}

// Predefined struct for user
type EnableClientTcpAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type EnableClientTcpAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *EnableClientTcpAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableClientTcpAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableClientTcpAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableClientTcpAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableClientTcpAccessResponse struct {
	*tchttp.BaseResponse
	Response *EnableClientTcpAccessResponseParams `json:"Response"`
}

func (r *EnableClientTcpAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableClientTcpAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableExternalAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type EnableExternalAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *EnableExternalAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableExternalAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableExternalAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableExternalAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableExternalAccessResponse struct {
	*tchttp.BaseResponse
	Response *EnableExternalAccessResponseParams `json:"Response"`
}

func (r *EnableExternalAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableExternalAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableIntranetAccessRequestParams struct {
	// <p>堡垒机实例id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>开通内网访问的vpc id</p><p>vpc id 通过 vpc 接口 DescribeVpcs 查询获取</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>vpc名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>vpc地域</p>
	VpcRegion *string `json:"VpcRegion,omitnil,omitempty" name:"VpcRegion"`

	// <p>vpc的网段</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>开通内网访问的subnet id</p>
	//
	// Deprecated: SubnetId is deprecated.
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>内网ip的自定义域名，可为空</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>开通内网的子网信息</p>
	IntranetSubnets []*ParamInitResourceSubnet `json:"IntranetSubnets,omitnil,omitempty" name:"IntranetSubnets"`
}

type EnableIntranetAccessRequest struct {
	*tchttp.BaseRequest
	
	// <p>堡垒机实例id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>开通内网访问的vpc id</p><p>vpc id 通过 vpc 接口 DescribeVpcs 查询获取</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>vpc名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>vpc地域</p>
	VpcRegion *string `json:"VpcRegion,omitnil,omitempty" name:"VpcRegion"`

	// <p>vpc的网段</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>开通内网访问的subnet id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>内网ip的自定义域名，可为空</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>开通内网的子网信息</p>
	IntranetSubnets []*ParamInitResourceSubnet `json:"IntranetSubnets,omitnil,omitempty" name:"IntranetSubnets"`
}

func (r *EnableIntranetAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableIntranetAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "VpcId")
	delete(f, "VpcName")
	delete(f, "VpcRegion")
	delete(f, "VpcCidrBlock")
	delete(f, "SubnetId")
	delete(f, "DomainName")
	delete(f, "IntranetSubnets")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableIntranetAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableIntranetAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableIntranetAccessResponse struct {
	*tchttp.BaseResponse
	Response *EnableIntranetAccessResponseParams `json:"Response"`
}

func (r *EnableIntranetAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableIntranetAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableWebAccessRequestParams struct {
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type EnableWebAccessRequest struct {
	*tchttp.BaseRequest
	
	// 堡垒机id
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *EnableWebAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableWebAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableWebAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableWebAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableWebAccessResponse struct {
	*tchttp.BaseResponse
	Response *EnableWebAccessResponseParams `json:"Response"`
}

func (r *EnableWebAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableWebAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnvInternetAccessSetting struct {
	// true：不能访问公网
	DisableExternalAccess *bool `json:"DisableExternalAccess,omitnil,omitempty" name:"DisableExternalAccess"`

	// true：不能创建数据下载权限
	DisableDownloadDataAcl *bool `json:"DisableDownloadDataAcl,omitnil,omitempty" name:"DisableDownloadDataAcl"`
}

type ExternalDevice struct {
	// 操作系统名称，只能是主机（Linux、Windows）、数据库（MySQL、SQL Server、MariaDB、PostgreSQL、MongoDBReplicaSet、MongoDBSharded、Redis）、容器（TKE、EKS）
	OsName *string `json:"OsName,omitnil,omitempty" name:"OsName"`

	// IP地址
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// 管理端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 主机名，可为空
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资产所属的部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 资产多节点：字段ip和端口
	IpPortSet []*string `json:"IpPortSet,omitnil,omitempty" name:"IpPortSet"`

	// 是否启用SSL,1:启用 0：禁用，仅支持Redis资产
	EnableSSL *int64 `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// SSL证书，EnableSSL时必填
	SSLCert *string `json:"SSLCert,omitnil,omitempty" name:"SSLCert"`

	// SSL证书名称，EnableSSL时必填
	SSLCertName *string `json:"SSLCertName,omitnil,omitempty" name:"SSLCertName"`

	// 资产实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 资产所属地域
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// 地域名称
	ApName *string `json:"ApName,omitnil,omitempty" name:"ApName"`

	// 资产所属VPC
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 资产所属子网
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 公网IP
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`
}

type Filter struct {
	// 需要过滤的字段。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 字段的过滤值。
	// 若存在多个Filter时，Filter间的关系为逻辑与（AND）关系。
	// 若同一个Filter存在多个Values，同一Filter下Values间的关系为逻辑或（OR）关系。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type Group struct {
	// <p>组ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>所属部门信息</p>
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>个数</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type IOAUserGroup struct {
	// <p>ioa用户组织id</p>
	OrgId *uint64 `json:"OrgId,omitnil,omitempty" name:"OrgId"`

	// <p>ioa用户组织名称</p>
	OrgName *string `json:"OrgName,omitnil,omitempty" name:"OrgName"`

	// <p>ioa用户组织id路径</p>
	OrgIdPath *string `json:"OrgIdPath,omitnil,omitempty" name:"OrgIdPath"`

	// <p>ioa用户组织名称路径</p>
	OrgNamePath *string `json:"OrgNamePath,omitnil,omitempty" name:"OrgNamePath"`

	// <p>ioa关联用户源类型</p>
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>用户所属目录</p>
	UserDirName *string `json:"UserDirName,omitnil,omitempty" name:"UserDirName"`
}

// Predefined struct for user
type ImportExternalDeviceRequestParams struct {
	// 资产参数列表
	DeviceSet []*ExternalDevice `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

	//  资产所属云账号id
	AccountId *uint64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`
}

type ImportExternalDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 资产参数列表
	DeviceSet []*ExternalDevice `json:"DeviceSet,omitnil,omitempty" name:"DeviceSet"`

	//  资产所属云账号id
	AccountId *uint64 `json:"AccountId,omitnil,omitempty" name:"AccountId"`
}

func (r *ImportExternalDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportExternalDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceSet")
	delete(f, "AccountId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ImportExternalDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ImportExternalDeviceResponseParams struct {
	// 资产ID列表
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ImportExternalDeviceResponse struct {
	*tchttp.BaseResponse
	Response *ImportExternalDeviceResponseParams `json:"Response"`
}

func (r *ImportExternalDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ImportExternalDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type LDAPSetting struct {
	// <p>是否开启LDAP认证，false-不开启，true-开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>用户属性</p>
	AttributeUser *string `json:"AttributeUser,omitnil,omitempty" name:"AttributeUser"`

	// <p>用户名属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>自动同步，false-不开启，true-开启</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>覆盖用户信息，false-不开启，true-开启</p>
	Overwrite *bool `json:"Overwrite,omitnil,omitempty" name:"Overwrite"`

	// <p>同步周期，30～60000之间的整数</p>
	SyncPeriod *uint64 `json:"SyncPeriod,omitnil,omitempty" name:"SyncPeriod"`

	// <p>是否同步全部，false-不开启，true-开启</p>
	SyncAll *bool `json:"SyncAll,omitnil,omitempty" name:"SyncAll"`

	// <p>同步OU列表</p>
	SyncUnitSet []*string `json:"SyncUnitSet,omitnil,omitempty" name:"SyncUnitSet"`

	// <p>组织单元属性</p>
	AttributeUnit *string `json:"AttributeUnit,omitnil,omitempty" name:"AttributeUnit"`

	// <p>用户姓名属性</p>
	AttributeRealName *string `json:"AttributeRealName,omitnil,omitempty" name:"AttributeRealName"`

	// <p>手机号属性</p>
	AttributePhone *string `json:"AttributePhone,omitnil,omitempty" name:"AttributePhone"`

	// <p>邮箱属性</p>
	AttributeEmail *string `json:"AttributeEmail,omitnil,omitempty" name:"AttributeEmail"`

	// <p>请求LDAP服务的堡垒机实例</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>网络域Id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`
}

type LoginEvent struct {
	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>操作时间</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>来源IP</p>
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// <p>登录入口：1-字符界面,2-图形界面，3-web页面, 4-API</p>
	Entry *uint64 `json:"Entry,omitnil,omitempty" name:"Entry"`

	// <p>操作结果</p><p>枚举值：</p><ul><li>1： 成功</li><li>2： 失败</li><li>3： 失败（账号已锁定）</li></ul>
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`
}

type LoginSetting struct {
	// <p>登录会话超时时间</p><p>取值范围：[10, 1440]</p><p>单位：分</p><p>该字段准备废弃，推荐使用Timeout</p>
	TimeOut *uint64 `json:"TimeOut,omitnil,omitempty" name:"TimeOut"`

	// <p>连续密码错误次数，超过锁定账号，3-5</p>
	LockThreshold *uint64 `json:"LockThreshold,omitnil,omitempty" name:"LockThreshold"`

	// <p>账号锁定时长，10分钟，20分钟，30分钟</p>
	LockTime *uint64 `json:"LockTime,omitnil,omitempty" name:"LockTime"`

	// <p>用户多少天不活跃，账号自动锁定</p>
	InactiveUserLock *uint64 `json:"InactiveUserLock,omitnil,omitempty" name:"InactiveUserLock"`

	// <p>运维账号单点登录开关：0-关闭，1-开启</p>
	EnableSingleLogin *uint64 `json:"EnableSingleLogin,omitnil,omitempty" name:"EnableSingleLogin"`

	// <p>主机指纹校验开关</p><p>枚举值：</p><ul><li>0： 关闭</li><li>1： 开启</li></ul>
	EnableDeviceFingerprintVerify *uint64 `json:"EnableDeviceFingerprintVerify,omitnil,omitempty" name:"EnableDeviceFingerprintVerify"`

	// <p>登录会话超时时间</p><p>取值范围：[10, 1440]</p><p>单位：分</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

// Predefined struct for user
type ModifyAccessWhiteListAutoStatusRequestParams struct {
	// <p>是否放开自动添加IP</p><p>枚举值：</p><ul><li>true： 放开</li><li>false： 不放开</li></ul>
	AllowAuto *bool `json:"AllowAuto,omitnil,omitempty" name:"AllowAuto"`
}

type ModifyAccessWhiteListAutoStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否放开自动添加IP</p><p>枚举值：</p><ul><li>true： 放开</li><li>false： 不放开</li></ul>
	AllowAuto *bool `json:"AllowAuto,omitnil,omitempty" name:"AllowAuto"`
}

func (r *ModifyAccessWhiteListAutoStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListAutoStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AllowAuto")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccessWhiteListAutoStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessWhiteListAutoStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccessWhiteListAutoStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccessWhiteListAutoStatusResponseParams `json:"Response"`
}

func (r *ModifyAccessWhiteListAutoStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListAutoStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessWhiteListRuleRequestParams struct {
	// 白名单规则ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// ip或网段信息，如10.10.10.1或10.10.10.0/24，最大长度40字节
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 备注信息，最大长度64字符。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

type ModifyAccessWhiteListRuleRequest struct {
	*tchttp.BaseRequest
	
	// 白名单规则ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// ip或网段信息，如10.10.10.1或10.10.10.0/24，最大长度40字节
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 备注信息，最大长度64字符。
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`
}

func (r *ModifyAccessWhiteListRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Source")
	delete(f, "Remark")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccessWhiteListRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessWhiteListRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccessWhiteListRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccessWhiteListRuleResponseParams `json:"Response"`
}

func (r *ModifyAccessWhiteListRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessWhiteListStatusRequestParams struct {
	// true：放开全部来源IP；false：不放开全部来源IP
	AllowAny *bool `json:"AllowAny,omitnil,omitempty" name:"AllowAny"`
}

type ModifyAccessWhiteListStatusRequest struct {
	*tchttp.BaseRequest
	
	// true：放开全部来源IP；false：不放开全部来源IP
	AllowAny *bool `json:"AllowAny,omitnil,omitempty" name:"AllowAny"`
}

func (r *ModifyAccessWhiteListStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AllowAny")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccessWhiteListStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccessWhiteListStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccessWhiteListStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccessWhiteListStatusResponseParams `json:"Response"`
}

func (r *ModifyAccessWhiteListStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccessWhiteListStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAclRequestParams struct {
	// <p>访问权限名称，最大32字符，不能包含空白字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否开启磁盘映射</p>
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// <p>是否允许任意账号登录</p>
	AllowAnyAccount *bool `json:"AllowAnyAccount,omitnil,omitempty" name:"AllowAnyAccount"`

	// <p>访问权限ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开启剪贴板文件上行，不传时默认为false</p>
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// <p>是否开启剪贴板文件下行，不传时默认为false</p>
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// <p>是否开启剪贴板文本（含图片）上行，不传时默认为false</p>
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// <p>是否开启剪贴板文本（含图片）下行，不传时默认为false</p>
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// <p>是否开启文件传输上传，不传时默认为false</p>
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// <p>文件传输上传大小限制（预留参数，目前暂未使用），不传时默认为0</p><p>单位：Byte</p>
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// <p>是否开启文件传输下载，不传时默认为false</p>
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// <p>文件传输下载大小限制（预留参数，目前暂未使用），不传时默认为0</p><p>单位：Byte</p>
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// <p>关联的用户ID</p>
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`

	// <p>关联的用户组ID</p>
	UserGroupIdSet []*uint64 `json:"UserGroupIdSet,omitnil,omitempty" name:"UserGroupIdSet"`

	// <p>关联的资产ID</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>关联的应用资产ID集合，不传时表示不选择任何应用资产</p>
	AppAssetIdSet []*uint64 `json:"AppAssetIdSet,omitnil,omitempty" name:"AppAssetIdSet"`

	// <p>关联的资产组ID，不传时表示不选择任何资产组</p>
	DeviceGroupIdSet []*uint64 `json:"DeviceGroupIdSet,omitnil,omitempty" name:"DeviceGroupIdSet"`

	// <p>关联的资产账号，不传时表示不选择任何资产账号</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>关联的高危命令模板ID，不传时表示不选择任何模板</p>
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// <p>关联高危DB模板ID，不传时表示不选择任何模板</p>
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// <p>是否开启 RDP 磁盘映射文件上传，不传时默认为false</p>
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// <p>是否开启 RDP 磁盘映射文件下载，不传时默认为false</p>
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// <p>是否开启rz sz文件上传，不传时默认为false</p>
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// <p>是否开启rz sz文件下载，不传时默认为false</p>
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// <p>是否开启 SFTP 文件删除，不传时默认为false</p>
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// <p>访问权限生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>访问权限失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>权限所属部门的ID，如：1.2.3</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否允许使用访问串，不传时默认为true</p>
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// <p>是否允许键盘记录，不传时默认为false</p>
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`

	// <p>访问串有效期最大时长，秒数，允许使用访问串时需大于0且必须为86400整数倍，不传时默认为9999天对应的秒数</p>
	MaxAccessCredentialDuration *uint64 `json:"MaxAccessCredentialDuration,omitnil,omitempty" name:"MaxAccessCredentialDuration"`
}

type ModifyAclRequest struct {
	*tchttp.BaseRequest
	
	// <p>访问权限名称，最大32字符，不能包含空白字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>是否开启磁盘映射</p>
	AllowDiskRedirect *bool `json:"AllowDiskRedirect,omitnil,omitempty" name:"AllowDiskRedirect"`

	// <p>是否允许任意账号登录</p>
	AllowAnyAccount *bool `json:"AllowAnyAccount,omitnil,omitempty" name:"AllowAnyAccount"`

	// <p>访问权限ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否开启剪贴板文件上行，不传时默认为false</p>
	AllowClipFileUp *bool `json:"AllowClipFileUp,omitnil,omitempty" name:"AllowClipFileUp"`

	// <p>是否开启剪贴板文件下行，不传时默认为false</p>
	AllowClipFileDown *bool `json:"AllowClipFileDown,omitnil,omitempty" name:"AllowClipFileDown"`

	// <p>是否开启剪贴板文本（含图片）上行，不传时默认为false</p>
	AllowClipTextUp *bool `json:"AllowClipTextUp,omitnil,omitempty" name:"AllowClipTextUp"`

	// <p>是否开启剪贴板文本（含图片）下行，不传时默认为false</p>
	AllowClipTextDown *bool `json:"AllowClipTextDown,omitnil,omitempty" name:"AllowClipTextDown"`

	// <p>是否开启文件传输上传，不传时默认为false</p>
	AllowFileUp *bool `json:"AllowFileUp,omitnil,omitempty" name:"AllowFileUp"`

	// <p>文件传输上传大小限制（预留参数，目前暂未使用），不传时默认为0</p><p>单位：Byte</p>
	MaxFileUpSize *uint64 `json:"MaxFileUpSize,omitnil,omitempty" name:"MaxFileUpSize"`

	// <p>是否开启文件传输下载，不传时默认为false</p>
	AllowFileDown *bool `json:"AllowFileDown,omitnil,omitempty" name:"AllowFileDown"`

	// <p>文件传输下载大小限制（预留参数，目前暂未使用），不传时默认为0</p><p>单位：Byte</p>
	MaxFileDownSize *uint64 `json:"MaxFileDownSize,omitnil,omitempty" name:"MaxFileDownSize"`

	// <p>关联的用户ID</p>
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`

	// <p>关联的用户组ID</p>
	UserGroupIdSet []*uint64 `json:"UserGroupIdSet,omitnil,omitempty" name:"UserGroupIdSet"`

	// <p>关联的资产ID</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>关联的应用资产ID集合，不传时表示不选择任何应用资产</p>
	AppAssetIdSet []*uint64 `json:"AppAssetIdSet,omitnil,omitempty" name:"AppAssetIdSet"`

	// <p>关联的资产组ID，不传时表示不选择任何资产组</p>
	DeviceGroupIdSet []*uint64 `json:"DeviceGroupIdSet,omitnil,omitempty" name:"DeviceGroupIdSet"`

	// <p>关联的资产账号，不传时表示不选择任何资产账号</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>关联的高危命令模板ID，不传时表示不选择任何模板</p>
	CmdTemplateIdSet []*uint64 `json:"CmdTemplateIdSet,omitnil,omitempty" name:"CmdTemplateIdSet"`

	// <p>关联高危DB模板ID，不传时表示不选择任何模板</p>
	ACTemplateIdSet []*string `json:"ACTemplateIdSet,omitnil,omitempty" name:"ACTemplateIdSet"`

	// <p>是否开启 RDP 磁盘映射文件上传，不传时默认为false</p>
	AllowDiskFileUp *bool `json:"AllowDiskFileUp,omitnil,omitempty" name:"AllowDiskFileUp"`

	// <p>是否开启 RDP 磁盘映射文件下载，不传时默认为false</p>
	AllowDiskFileDown *bool `json:"AllowDiskFileDown,omitnil,omitempty" name:"AllowDiskFileDown"`

	// <p>是否开启rz sz文件上传，不传时默认为false</p>
	AllowShellFileUp *bool `json:"AllowShellFileUp,omitnil,omitempty" name:"AllowShellFileUp"`

	// <p>是否开启rz sz文件下载，不传时默认为false</p>
	AllowShellFileDown *bool `json:"AllowShellFileDown,omitnil,omitempty" name:"AllowShellFileDown"`

	// <p>是否开启 SFTP 文件删除，不传时默认为false</p>
	AllowFileDel *bool `json:"AllowFileDel,omitnil,omitempty" name:"AllowFileDel"`

	// <p>访问权限生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>访问权限失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则访问权限长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>权限所属部门的ID，如：1.2.3</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>是否允许使用访问串，不传时默认为true</p>
	AllowAccessCredential *bool `json:"AllowAccessCredential,omitnil,omitempty" name:"AllowAccessCredential"`

	// <p>是否允许键盘记录，不传时默认为false</p>
	AllowKeyboardLogger *bool `json:"AllowKeyboardLogger,omitnil,omitempty" name:"AllowKeyboardLogger"`

	// <p>访问串有效期最大时长，秒数，允许使用访问串时需大于0且必须为86400整数倍，不传时默认为9999天对应的秒数</p>
	MaxAccessCredentialDuration *uint64 `json:"MaxAccessCredentialDuration,omitnil,omitempty" name:"MaxAccessCredentialDuration"`
}

func (r *ModifyAclRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAclRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "AllowDiskRedirect")
	delete(f, "AllowAnyAccount")
	delete(f, "Id")
	delete(f, "AllowClipFileUp")
	delete(f, "AllowClipFileDown")
	delete(f, "AllowClipTextUp")
	delete(f, "AllowClipTextDown")
	delete(f, "AllowFileUp")
	delete(f, "MaxFileUpSize")
	delete(f, "AllowFileDown")
	delete(f, "MaxFileDownSize")
	delete(f, "UserIdSet")
	delete(f, "UserGroupIdSet")
	delete(f, "DeviceIdSet")
	delete(f, "AppAssetIdSet")
	delete(f, "DeviceGroupIdSet")
	delete(f, "AccountSet")
	delete(f, "CmdTemplateIdSet")
	delete(f, "ACTemplateIdSet")
	delete(f, "AllowDiskFileUp")
	delete(f, "AllowDiskFileDown")
	delete(f, "AllowShellFileUp")
	delete(f, "AllowShellFileDown")
	delete(f, "AllowFileDel")
	delete(f, "ValidateFrom")
	delete(f, "ValidateTo")
	delete(f, "DepartmentId")
	delete(f, "AllowAccessCredential")
	delete(f, "AllowKeyboardLogger")
	delete(f, "MaxAccessCredentialDuration")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAclRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAclResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAclResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAclResponseParams `json:"Response"`
}

func (r *ModifyAclResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAclResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAssetSyncFlagRequestParams struct {
	// 是否开启资产自动同步，false-不开启，true-开启
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`
}

type ModifyAssetSyncFlagRequest struct {
	*tchttp.BaseRequest
	
	// 是否开启资产自动同步，false-不开启，true-开启
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`
}

func (r *ModifyAssetSyncFlagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAssetSyncFlagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AutoSync")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAssetSyncFlagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAssetSyncFlagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAssetSyncFlagResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAssetSyncFlagResponseParams `json:"Response"`
}

func (r *ModifyAssetSyncFlagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAssetSyncFlagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAuthModeSettingRequestParams struct {
	// 双因子认证，0-不开启（暂停使用），1-OTP，2-短信，3-USB Key（只有ResourceType=1且AuthModeGM不传时有效，其他情况不能为3）    
	// 备注：AuthMode和AuthModeGM至少有一个有效传参
	AuthMode *uint64 `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// 国密双因子认证，0-不开启（暂停使用），1-OTP，2-短信，3-USB Key
	// 备注：AuthMode和AuthModeGM至少有一个有效传参，AuthModeGM优先级高于ResourceType
	AuthModeGM *uint64 `json:"AuthModeGM,omitnil,omitempty" name:"AuthModeGM"`

	// 资源类型，0：普通（暂停使用，由AuthMode和AuthModeGM传参决定） 1：国密
	ResourceType *int64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type ModifyAuthModeSettingRequest struct {
	*tchttp.BaseRequest
	
	// 双因子认证，0-不开启（暂停使用），1-OTP，2-短信，3-USB Key（只有ResourceType=1且AuthModeGM不传时有效，其他情况不能为3）    
	// 备注：AuthMode和AuthModeGM至少有一个有效传参
	AuthMode *uint64 `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// 国密双因子认证，0-不开启（暂停使用），1-OTP，2-短信，3-USB Key
	// 备注：AuthMode和AuthModeGM至少有一个有效传参，AuthModeGM优先级高于ResourceType
	AuthModeGM *uint64 `json:"AuthModeGM,omitnil,omitempty" name:"AuthModeGM"`

	// 资源类型，0：普通（暂停使用，由AuthMode和AuthModeGM传参决定） 1：国密
	ResourceType *int64 `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *ModifyAuthModeSettingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAuthModeSettingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AuthMode")
	delete(f, "AuthModeGM")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAuthModeSettingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAuthModeSettingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAuthModeSettingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAuthModeSettingResponseParams `json:"Response"`
}

func (r *ModifyAuthModeSettingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAuthModeSettingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyChangePwdTaskRequestParams struct {
	// <p>改密任务id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>改密资产id列表</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>改密资产的账号列表</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>修改类型：1：修改任务信息  2：关联任务资产账号</p>
	ModifyType *uint64 `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`

	// <p>改密方式。1：使用执行账号修改密码；2：修改自身密码</p>
	ChangeMethod *int64 `json:"ChangeMethod,omitnil,omitempty" name:"ChangeMethod"`

	// <p>密码生成方式。 1:自动生成相同密码 2:自动生成不同密码 3:手动指定相同密码</p>
	AuthGenerationStrategy *int64 `json:"AuthGenerationStrategy,omitnil,omitempty" name:"AuthGenerationStrategy"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>所属部门ID，&quot;1,2,3&quot;</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>任务的执行账号</p>
	RunAccount *string `json:"RunAccount,omitnil,omitempty" name:"RunAccount"`

	// <p>密码，手动指定密码时必传。</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>密码限制长度，自动生成密码必传。</p>
	PasswordLength *int64 `json:"PasswordLength,omitnil,omitempty" name:"PasswordLength"`

	// <p>密码包含小写字母，0：否，1：是。</p>
	SmallLetter *int64 `json:"SmallLetter,omitnil,omitempty" name:"SmallLetter"`

	// <p>密码包含大写字母，0：否，1：是。</p>
	BigLetter *int64 `json:"BigLetter,omitnil,omitempty" name:"BigLetter"`

	// <p>密码包含数字，0：否，1：是。</p>
	Digit *int64 `json:"Digit,omitnil,omitempty" name:"Digit"`

	// <p>密码包含的特殊字符（base64编码），包含：^[-_#();%~!+=]*$</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>改密完成通知。0：不通知 1：通知</p>
	CompleteNotify *int64 `json:"CompleteNotify,omitnil,omitempty" name:"CompleteNotify"`

	// <p>通知邮箱</p>
	NotifyEmails []*string `json:"NotifyEmails,omitnil,omitempty" name:"NotifyEmails"`

	// <p>加密压缩文件密码</p>
	FilePassword *string `json:"FilePassword,omitnil,omitempty" name:"FilePassword"`

	// <p>任务类型， 4：手工执行  5：周期自动执行</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>周期任务周期，单位天（大于等于 1，小于等于 365）</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>周期任务首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// <p>改密任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型改密任务</li><li>1： Windows 类型改密任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>改密任务协议类型</p><p>枚举值：</p><ul><li>0： 未定义，Linux 改密任务类型默认值</li><li>1： Windows OpenSSH 协议</li></ul><p>默认值：0</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>改密协议端口号，Linux 改密类型协议端口号需设置为0</p><p>取值范围：[0, 65535]</p><p>默认值：0</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

type ModifyChangePwdTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>改密任务id</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>改密资产id列表</p>
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// <p>改密资产的账号列表</p>
	AccountSet []*string `json:"AccountSet,omitnil,omitempty" name:"AccountSet"`

	// <p>修改类型：1：修改任务信息  2：关联任务资产账号</p>
	ModifyType *uint64 `json:"ModifyType,omitnil,omitempty" name:"ModifyType"`

	// <p>改密方式。1：使用执行账号修改密码；2：修改自身密码</p>
	ChangeMethod *int64 `json:"ChangeMethod,omitnil,omitempty" name:"ChangeMethod"`

	// <p>密码生成方式。 1:自动生成相同密码 2:自动生成不同密码 3:手动指定相同密码</p>
	AuthGenerationStrategy *int64 `json:"AuthGenerationStrategy,omitnil,omitempty" name:"AuthGenerationStrategy"`

	// <p>任务名称</p>
	TaskName *string `json:"TaskName,omitnil,omitempty" name:"TaskName"`

	// <p>所属部门ID，&quot;1,2,3&quot;</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>任务的执行账号</p>
	RunAccount *string `json:"RunAccount,omitnil,omitempty" name:"RunAccount"`

	// <p>密码，手动指定密码时必传。</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>密码限制长度，自动生成密码必传。</p>
	PasswordLength *int64 `json:"PasswordLength,omitnil,omitempty" name:"PasswordLength"`

	// <p>密码包含小写字母，0：否，1：是。</p>
	SmallLetter *int64 `json:"SmallLetter,omitnil,omitempty" name:"SmallLetter"`

	// <p>密码包含大写字母，0：否，1：是。</p>
	BigLetter *int64 `json:"BigLetter,omitnil,omitempty" name:"BigLetter"`

	// <p>密码包含数字，0：否，1：是。</p>
	Digit *int64 `json:"Digit,omitnil,omitempty" name:"Digit"`

	// <p>密码包含的特殊字符（base64编码），包含：^[-_#();%~!+=]*$</p>
	Symbol *string `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// <p>改密完成通知。0：不通知 1：通知</p>
	CompleteNotify *int64 `json:"CompleteNotify,omitnil,omitempty" name:"CompleteNotify"`

	// <p>通知邮箱</p>
	NotifyEmails []*string `json:"NotifyEmails,omitnil,omitempty" name:"NotifyEmails"`

	// <p>加密压缩文件密码</p>
	FilePassword *string `json:"FilePassword,omitnil,omitempty" name:"FilePassword"`

	// <p>任务类型， 4：手工执行  5：周期自动执行</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>周期任务周期，单位天（大于等于 1，小于等于 365）</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>周期任务首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// <p>改密任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型改密任务</li><li>1： Windows 类型改密任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>改密任务协议类型</p><p>枚举值：</p><ul><li>0： 未定义，Linux 改密任务类型默认值</li><li>1： Windows OpenSSH 协议</li></ul><p>默认值：0</p>
	Protocol *int64 `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>改密协议端口号，Linux 改密类型协议端口号需设置为0</p><p>取值范围：[0, 65535]</p><p>默认值：0</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`
}

func (r *ModifyChangePwdTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyChangePwdTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OperationId")
	delete(f, "DeviceIdSet")
	delete(f, "AccountSet")
	delete(f, "ModifyType")
	delete(f, "ChangeMethod")
	delete(f, "AuthGenerationStrategy")
	delete(f, "TaskName")
	delete(f, "DepartmentId")
	delete(f, "RunAccount")
	delete(f, "Password")
	delete(f, "PasswordLength")
	delete(f, "SmallLetter")
	delete(f, "BigLetter")
	delete(f, "Digit")
	delete(f, "Symbol")
	delete(f, "CompleteNotify")
	delete(f, "NotifyEmails")
	delete(f, "FilePassword")
	delete(f, "Type")
	delete(f, "Period")
	delete(f, "FirstTime")
	delete(f, "Category")
	delete(f, "Protocol")
	delete(f, "Port")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyChangePwdTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyChangePwdTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyChangePwdTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyChangePwdTaskResponseParams `json:"Response"`
}

func (r *ModifyChangePwdTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyChangePwdTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCmdTemplateRequestParams struct {
	// 模板名，最长32字符，不能包含空白字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令列表，\n分隔，最长32768字节
	CmdList *string `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 命令模板ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// CmdList字段前端是否base64传值。
	// 0：否，1：是
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// 命令模板类型 1-内置模板 2-自定义模板
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type ModifyCmdTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 模板名，最长32字符，不能包含空白字符
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命令列表，\n分隔，最长32768字节
	CmdList *string `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 命令模板ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// CmdList字段前端是否base64传值。
	// 0：否，1：是
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// 命令模板类型 1-内置模板 2-自定义模板
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *ModifyCmdTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCmdTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "CmdList")
	delete(f, "Id")
	delete(f, "Encoding")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCmdTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCmdTemplateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCmdTemplateResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCmdTemplateResponseParams `json:"Response"`
}

func (r *ModifyCmdTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCmdTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceGroupRequestParams struct {
	// 资产组名，最大长度32字符，不能为空
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 资产组所属部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type ModifyDeviceGroupRequest struct {
	*tchttp.BaseRequest
	
	// 资产组名，最大长度32字符，不能为空
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 资产组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 资产组所属部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *ModifyDeviceGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Id")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeviceGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeviceGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeviceGroupResponseParams `json:"Response"`
}

func (r *ModifyDeviceGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceRequestParams struct {
	// 资产记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 管理端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 资产所属组ID集合
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// 资产所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 网络域Id
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`
}

type ModifyDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 资产记录ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 管理端口
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 资产所属组ID集合
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// 资产所属部门ID
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 网络域Id
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`
}

func (r *ModifyDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Port")
	delete(f, "GroupIdSet")
	delete(f, "DepartmentId")
	delete(f, "DomainId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeviceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeviceResponseParams `json:"Response"`
}

func (r *ModifyDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLDAPSettingRequestParams struct {
	// <p>是否开启LDAP认证，false-不开启，true-开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>用户属性</p>
	AttributeUser *string `json:"AttributeUser,omitnil,omitempty" name:"AttributeUser"`

	// <p>用户名属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>自动同步，false-不开启，true-开启</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>覆盖用户信息，false-不开启，true-开启</p>
	Overwrite *bool `json:"Overwrite,omitnil,omitempty" name:"Overwrite"`

	// <p>同步周期</p><p>取值范围：[30, 60000]</p><p>单位：分</p>
	SyncPeriod *uint64 `json:"SyncPeriod,omitnil,omitempty" name:"SyncPeriod"`

	// <p>是否同步全部，false-不开启，true-开启</p>
	SyncAll *bool `json:"SyncAll,omitnil,omitempty" name:"SyncAll"`

	// <p>同步OU列表，SyncAll为false时必传</p>
	SyncUnitSet []*string `json:"SyncUnitSet,omitnil,omitempty" name:"SyncUnitSet"`

	// <p>组织单元属性</p>
	AttributeUnit *string `json:"AttributeUnit,omitnil,omitempty" name:"AttributeUnit"`

	// <p>用户姓名属性</p>
	AttributeRealName *string `json:"AttributeRealName,omitnil,omitempty" name:"AttributeRealName"`

	// <p>手机号属性</p>
	AttributePhone *string `json:"AttributePhone,omitnil,omitempty" name:"AttributePhone"`

	// <p>邮箱属性</p>
	AttributeEmail *string `json:"AttributeEmail,omitnil,omitempty" name:"AttributeEmail"`

	// <p>网络域Id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type ModifyLDAPSettingRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否开启LDAP认证，false-不开启，true-开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务器地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>备用服务器地址</p>
	IpBackup *string `json:"IpBackup,omitnil,omitempty" name:"IpBackup"`

	// <p>服务端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>是否开启SSL，false-不开启，true-开启</p>
	EnableSSL *bool `json:"EnableSSL,omitnil,omitempty" name:"EnableSSL"`

	// <p>Base DN</p>
	BaseDN *string `json:"BaseDN,omitnil,omitempty" name:"BaseDN"`

	// <p>管理员账号</p>
	AdminAccount *string `json:"AdminAccount,omitnil,omitempty" name:"AdminAccount"`

	// <p>管理员密码</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>用户属性</p>
	AttributeUser *string `json:"AttributeUser,omitnil,omitempty" name:"AttributeUser"`

	// <p>用户名属性</p>
	AttributeUserName *string `json:"AttributeUserName,omitnil,omitempty" name:"AttributeUserName"`

	// <p>自动同步，false-不开启，true-开启</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>覆盖用户信息，false-不开启，true-开启</p>
	Overwrite *bool `json:"Overwrite,omitnil,omitempty" name:"Overwrite"`

	// <p>同步周期</p><p>取值范围：[30, 60000]</p><p>单位：分</p>
	SyncPeriod *uint64 `json:"SyncPeriod,omitnil,omitempty" name:"SyncPeriod"`

	// <p>是否同步全部，false-不开启，true-开启</p>
	SyncAll *bool `json:"SyncAll,omitnil,omitempty" name:"SyncAll"`

	// <p>同步OU列表，SyncAll为false时必传</p>
	SyncUnitSet []*string `json:"SyncUnitSet,omitnil,omitempty" name:"SyncUnitSet"`

	// <p>组织单元属性</p>
	AttributeUnit *string `json:"AttributeUnit,omitnil,omitempty" name:"AttributeUnit"`

	// <p>用户姓名属性</p>
	AttributeRealName *string `json:"AttributeRealName,omitnil,omitempty" name:"AttributeRealName"`

	// <p>手机号属性</p>
	AttributePhone *string `json:"AttributePhone,omitnil,omitempty" name:"AttributePhone"`

	// <p>邮箱属性</p>
	AttributeEmail *string `json:"AttributeEmail,omitnil,omitempty" name:"AttributeEmail"`

	// <p>网络域Id</p>
	DomainId *string `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// <p>堡垒机实例ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *ModifyLDAPSettingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLDAPSettingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Enable")
	delete(f, "Ip")
	delete(f, "IpBackup")
	delete(f, "Port")
	delete(f, "EnableSSL")
	delete(f, "BaseDN")
	delete(f, "AdminAccount")
	delete(f, "AdminPassword")
	delete(f, "AttributeUser")
	delete(f, "AttributeUserName")
	delete(f, "AutoSync")
	delete(f, "Overwrite")
	delete(f, "SyncPeriod")
	delete(f, "SyncAll")
	delete(f, "SyncUnitSet")
	delete(f, "AttributeUnit")
	delete(f, "AttributeRealName")
	delete(f, "AttributePhone")
	delete(f, "AttributeEmail")
	delete(f, "DomainId")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyLDAPSettingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyLDAPSettingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyLDAPSettingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyLDAPSettingResponseParams `json:"Response"`
}

func (r *ModifyLDAPSettingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyLDAPSettingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOAuthSettingRequestParams struct {
	// 是否开启OAuth认证，false-不开启，true-开启。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// OAuth认证方式。
	AuthMethod *string `json:"AuthMethod,omitnil,omitempty" name:"AuthMethod"`

	// OAuth认证客户端Id
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// OAuth认证客户端密钥
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// 获取OAuth认证授权码URL
	CodeUrl *string `json:"CodeUrl,omitnil,omitempty" name:"CodeUrl"`

	// 获取OAuth令牌URL
	TokenUrl *string `json:"TokenUrl,omitnil,omitempty" name:"TokenUrl"`

	// 获取OAuth用户信息URL
	UserInfoUrl *string `json:"UserInfoUrl,omitnil,omitempty" name:"UserInfoUrl"`

	// 使用Okta认证时指定范围。为空时默认使用 openid、profile、email。
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`
}

type ModifyOAuthSettingRequest struct {
	*tchttp.BaseRequest
	
	// 是否开启OAuth认证，false-不开启，true-开启。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// OAuth认证方式。
	AuthMethod *string `json:"AuthMethod,omitnil,omitempty" name:"AuthMethod"`

	// OAuth认证客户端Id
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// OAuth认证客户端密钥
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// 获取OAuth认证授权码URL
	CodeUrl *string `json:"CodeUrl,omitnil,omitempty" name:"CodeUrl"`

	// 获取OAuth令牌URL
	TokenUrl *string `json:"TokenUrl,omitnil,omitempty" name:"TokenUrl"`

	// 获取OAuth用户信息URL
	UserInfoUrl *string `json:"UserInfoUrl,omitnil,omitempty" name:"UserInfoUrl"`

	// 使用Okta认证时指定范围。为空时默认使用 openid、profile、email。
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`
}

func (r *ModifyOAuthSettingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOAuthSettingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Enable")
	delete(f, "AuthMethod")
	delete(f, "ClientId")
	delete(f, "ClientSecret")
	delete(f, "CodeUrl")
	delete(f, "TokenUrl")
	delete(f, "UserInfoUrl")
	delete(f, "Scopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOAuthSettingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOAuthSettingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOAuthSettingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOAuthSettingResponseParams `json:"Response"`
}

func (r *ModifyOAuthSettingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOAuthSettingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOperationTaskRequestParams struct {
	// 任务Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务类型, 1 - 手工执行, 2 - 周期性自动执行
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 执行账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 超时时间,单位秒
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 执行脚本内容
	Script *string `json:"Script,omitnil,omitempty" name:"Script"`

	// 执行主机集合，满足条件以下三个条件：1. 资产绑定可用的专业版或国密版堡垒机服务；2、资产类型为linux资产；3、用户具有资产权限，且资产添加了指定执行账号
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 执行间隔，单位天. 手工执行时无需传入
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 首次执行日期，默认1970-01-01T08:00:01+08:00,手工执行时无需传入
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// Script参数是否需要进行base64编码后传递，1-需要进行base64编码后传递，非1值-不需要进行base64编码后传递
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

type ModifyOperationTaskRequest struct {
	*tchttp.BaseRequest
	
	// 任务Id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 任务类型, 1 - 手工执行, 2 - 周期性自动执行
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 执行账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// 超时时间,单位秒
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 执行脚本内容
	Script *string `json:"Script,omitnil,omitempty" name:"Script"`

	// 执行主机集合，满足条件以下三个条件：1. 资产绑定可用的专业版或国密版堡垒机服务；2、资产类型为linux资产；3、用户具有资产权限，且资产添加了指定执行账号
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`

	// 执行间隔，单位天. 手工执行时无需传入
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 首次执行日期，默认1970-01-01T08:00:01+08:00,手工执行时无需传入
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`

	// Script参数是否需要进行base64编码后传递，1-需要进行base64编码后传递，非1值-不需要进行base64编码后传递
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`
}

func (r *ModifyOperationTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOperationTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "Account")
	delete(f, "Timeout")
	delete(f, "Script")
	delete(f, "DeviceIdSet")
	delete(f, "Period")
	delete(f, "FirstTime")
	delete(f, "Encoding")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyOperationTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyOperationTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyOperationTaskResponse struct {
	*tchttp.BaseResponse
	Response *ModifyOperationTaskResponseParams `json:"Response"`
}

func (r *ModifyOperationTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyOperationTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyReconnectionSettingRequestParams struct {
	// 重试次数,取值范围：0-20
	ReconnectionMaxCount *uint64 `json:"ReconnectionMaxCount,omitnil,omitempty" name:"ReconnectionMaxCount"`

	// true：限制重连次数，false：不限制重连次数
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type ModifyReconnectionSettingRequest struct {
	*tchttp.BaseRequest
	
	// 重试次数,取值范围：0-20
	ReconnectionMaxCount *uint64 `json:"ReconnectionMaxCount,omitnil,omitempty" name:"ReconnectionMaxCount"`

	// true：限制重连次数，false：不限制重连次数
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

func (r *ModifyReconnectionSettingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyReconnectionSettingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReconnectionMaxCount")
	delete(f, "Enable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyReconnectionSettingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyReconnectionSettingResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyReconnectionSettingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyReconnectionSettingResponseParams `json:"Response"`
}

func (r *ModifyReconnectionSettingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyReconnectionSettingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceRequestParams struct {
	// <p>需要开通服务的资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>状态</p>
	//
	// Deprecated: Status is deprecated.
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例版本</p>
	ResourceEdition *string `json:"ResourceEdition,omitnil,omitempty" name:"ResourceEdition"`

	// <p>资源节点数</p>
	ResourceNode *int64 `json:"ResourceNode,omitnil,omitempty" name:"ResourceNode"`

	// <p>自动续费</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>带宽扩展包个数(4M)</p>
	PackageBandwidth *int64 `json:"PackageBandwidth,omitnil,omitempty" name:"PackageBandwidth"`

	// <p>授权点数扩展包个数(50点)</p>
	PackageNode *int64 `json:"PackageNode,omitnil,omitempty" name:"PackageNode"`

	// <p>日志投递</p>
	LogDelivery *int64 `json:"LogDelivery,omitnil,omitempty" name:"LogDelivery"`

	// <p>零信任堡垒机功能包</p><p>枚举值：</p><ul><li>0： 不开通</li><li>1： 付费版（含 20 用户 / 10Mbps 带宽）</li></ul><p>默认值：0</p>
	IOAResource *uint64 `json:"IOAResource,omitnil,omitempty" name:"IOAResource"`

	// <p>零信任用户扩展包，1 个 = 20 用户</p><p>取值范围：[0, 999]</p>
	PackageIOAUserCount *uint64 `json:"PackageIOAUserCount,omitnil,omitempty" name:"PackageIOAUserCount"`

	// <p>零信任带宽扩展包，1 个 = 4Mbps</p><p>取值范围：[0, 509]</p>
	PackageIOABandwidth *uint64 `json:"PackageIOABandwidth,omitnil,omitempty" name:"PackageIOABandwidth"`
}

type ModifyResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要开通服务的资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例版本</p>
	ResourceEdition *string `json:"ResourceEdition,omitnil,omitempty" name:"ResourceEdition"`

	// <p>资源节点数</p>
	ResourceNode *int64 `json:"ResourceNode,omitnil,omitempty" name:"ResourceNode"`

	// <p>自动续费</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>带宽扩展包个数(4M)</p>
	PackageBandwidth *int64 `json:"PackageBandwidth,omitnil,omitempty" name:"PackageBandwidth"`

	// <p>授权点数扩展包个数(50点)</p>
	PackageNode *int64 `json:"PackageNode,omitnil,omitempty" name:"PackageNode"`

	// <p>日志投递</p>
	LogDelivery *int64 `json:"LogDelivery,omitnil,omitempty" name:"LogDelivery"`

	// <p>零信任堡垒机功能包</p><p>枚举值：</p><ul><li>0： 不开通</li><li>1： 付费版（含 20 用户 / 10Mbps 带宽）</li></ul><p>默认值：0</p>
	IOAResource *uint64 `json:"IOAResource,omitnil,omitempty" name:"IOAResource"`

	// <p>零信任用户扩展包，1 个 = 20 用户</p><p>取值范围：[0, 999]</p>
	PackageIOAUserCount *uint64 `json:"PackageIOAUserCount,omitnil,omitempty" name:"PackageIOAUserCount"`

	// <p>零信任带宽扩展包，1 个 = 4Mbps</p><p>取值范围：[0, 509]</p>
	PackageIOABandwidth *uint64 `json:"PackageIOABandwidth,omitnil,omitempty" name:"PackageIOABandwidth"`
}

func (r *ModifyResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "Status")
	delete(f, "ResourceEdition")
	delete(f, "ResourceNode")
	delete(f, "AutoRenewFlag")
	delete(f, "PackageBandwidth")
	delete(f, "PackageNode")
	delete(f, "LogDelivery")
	delete(f, "IOAResource")
	delete(f, "PackageIOAUserCount")
	delete(f, "PackageIOABandwidth")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyResourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyResourceResponseParams `json:"Response"`
}

func (r *ModifyResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserDirectoryRequestParams struct {
	// <p>目录id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>ioa分组信息</p>
	UserOrgSet []*UserOrg `json:"UserOrgSet,omitnil,omitempty" name:"UserOrgSet"`

	// <p>是否开启自动同步</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>同步周期（5段式 crontab 表达式）</p>
	SyncCron *string `json:"SyncCron,omitnil,omitempty" name:"SyncCron"`
}

type ModifyUserDirectoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>目录id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>ioa分组信息</p>
	UserOrgSet []*UserOrg `json:"UserOrgSet,omitnil,omitempty" name:"UserOrgSet"`

	// <p>是否开启自动同步</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>同步周期（5段式 crontab 表达式）</p>
	SyncCron *string `json:"SyncCron,omitnil,omitempty" name:"SyncCron"`
}

func (r *ModifyUserDirectoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserDirectoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "UserOrgSet")
	delete(f, "AutoSync")
	delete(f, "SyncCron")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserDirectoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserDirectoryResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserDirectoryResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserDirectoryResponseParams `json:"Response"`
}

func (r *ModifyUserDirectoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserDirectoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserGroupRequestParams struct {
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 用户组名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 用户组所属的部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type ModifyUserGroupRequest struct {
	*tchttp.BaseRequest
	
	// 用户组ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 用户组名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 用户组所属的部门ID，如：1.2.3
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *ModifyUserGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserGroupResponseParams `json:"Response"`
}

func (r *ModifyUserGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserRequestParams struct {
	// <p>用户ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>用户姓名，最大长度20个字符，不能包含空格</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>按照&quot;国家地区代码|手机号&quot;的格式输入。如: &quot;+86|xxxxxxxx&quot;</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>电子邮件</p>
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// <p>用户生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>用户失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>所属用户组ID集合</p>
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// <p>认证方式，0 - 本地，1 - LDAP，2 - OAuth 不传则默认为0</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>访问时间段限制， 由0、1组成的字符串，长度168(7 × 24)，代表该用户在一周中允许访问的时间段。字符串中第N个字符代表在一周中的第N个小时， 0 - 代表不允许访问，1 - 代表允许访问</p>
	ValidateTime *string `json:"ValidateTime,omitnil,omitempty" name:"ValidateTime"`

	// <p>用户所属部门的ID，如1.2.3</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

type ModifyUserRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>用户姓名，最大长度20个字符，不能包含空格</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>按照&quot;国家地区代码|手机号&quot;的格式输入。如: &quot;+86|xxxxxxxx&quot;</p>
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// <p>电子邮件</p>
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// <p>用户生效时间，如:&quot;2021-09-22T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// <p>用户失效时间，如:&quot;2021-09-23T00:00:00+00:00&quot;<br>生效、失效时间不填则用户长期有效</p>
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// <p>所属用户组ID集合</p>
	GroupIdSet []*uint64 `json:"GroupIdSet,omitnil,omitempty" name:"GroupIdSet"`

	// <p>认证方式，0 - 本地，1 - LDAP，2 - OAuth 不传则默认为0</p>
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>访问时间段限制， 由0、1组成的字符串，长度168(7 × 24)，代表该用户在一周中允许访问的时间段。字符串中第N个字符代表在一周中的第N个小时， 0 - 代表不允许访问，1 - 代表允许访问</p>
	ValidateTime *string `json:"ValidateTime,omitnil,omitempty" name:"ValidateTime"`

	// <p>用户所属部门的ID，如1.2.3</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`
}

func (r *ModifyUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "RealName")
	delete(f, "Phone")
	delete(f, "Email")
	delete(f, "ValidateFrom")
	delete(f, "ValidateTo")
	delete(f, "GroupIdSet")
	delete(f, "AuthType")
	delete(f, "ValidateTime")
	delete(f, "DepartmentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserResponseParams `json:"Response"`
}

func (r *ModifyUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OAuthSetting struct {
	// 是否开启OAuth认证
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// OAuth认证方式。
	AuthMethod *string `json:"AuthMethod,omitnil,omitempty" name:"AuthMethod"`

	// OAuth认证客户端Id。
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// 获取OAuth认证授权码URL。
	CodeUrl *string `json:"CodeUrl,omitnil,omitempty" name:"CodeUrl"`

	// 获取OAuth令牌URL。
	TokenUrl *string `json:"TokenUrl,omitnil,omitempty" name:"TokenUrl"`

	// 获取OAuth用户信息URL。
	UserInfoUrl *string `json:"UserInfoUrl,omitnil,omitempty" name:"UserInfoUrl"`

	// 使用Okta认证时指定范围。
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`
}

type OperationEvent struct {
	// 用户名
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 姓名
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 操作时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 来源IP
	SourceIp *string `json:"SourceIp,omitnil,omitempty" name:"SourceIp"`

	// 操作类型
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// 具体操作内容
	Operation *string `json:"Operation,omitnil,omitempty" name:"Operation"`

	// 操作结果，1-成功，2-失败
	Result *uint64 `json:"Result,omitnil,omitempty" name:"Result"`

	// 签名值
	SignValue *string `json:"SignValue,omitnil,omitempty" name:"SignValue"`
}

type OperationTask struct {
	// <p>运维任务主键ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>运维任务ID</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>运维任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建用户</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>运维人员姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>任务类型，1 - 手工执行任务， 2 - 周期性任务</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>周期性任务执行间隔时间</p><p>单位：天</p>
	Period *uint64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>下次执行时间</p>
	NextTime *string `json:"NextTime,omitnil,omitempty" name:"NextTime"`

	// <p>首次执行时间</p>
	FirstTime *string `json:"FirstTime,omitnil,omitempty" name:"FirstTime"`
}

type ParamInitResourceSubnet struct {
	// <p>xa0子网id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>子网名称</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>子网可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>子网cidr</p>
	SubnetCidrBlock *string `json:"SubnetCidrBlock,omitnil,omitempty" name:"SubnetCidrBlock"`
}

type PasswordSetting struct {
	// 密码最小长度，8-20，默认8。
	MinLength *uint64 `json:"MinLength,omitnil,omitempty" name:"MinLength"`

	// 密码复杂度，0不限制，1包含字母和数字，2至少包括大写字母、小写字母、数字、特殊符号，默认2。
	Complexity *uint64 `json:"Complexity,omitnil,omitempty" name:"Complexity"`

	// 密码有效期，0不限制，30天，90天，180天。
	ValidTerm *uint64 `json:"ValidTerm,omitnil,omitempty" name:"ValidTerm"`

	// 检查最近n次密码设置是否存在相同密码，2-10，默认5。
	CheckHistory *uint64 `json:"CheckHistory,omitnil,omitempty" name:"CheckHistory"`
}

type ReconnectionSetting struct {
	// 重连次数
	ReconnectionMaxCount *uint64 `json:"ReconnectionMaxCount,omitnil,omitempty" name:"ReconnectionMaxCount"`

	// true：可以重连，false：不可以重连
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type ReplayInformation struct {
	// 令牌
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// 会话开始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 回放链接
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 回放类型 ，默认0， 1-rfb 2-mp4 3-ssh
	ReplayType *uint64 `json:"ReplayType,omitnil,omitempty" name:"ReplayType"`
}

// Predefined struct for user
type ReplaySessionRequestParams struct {
	// 会话Sid
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`
}

type ReplaySessionRequest struct {
	*tchttp.BaseRequest
	
	// 会话Sid
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`
}

func (r *ReplaySessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReplaySessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Sid")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReplaySessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReplaySessionResponseParams struct {
	// 回放所需信息
	ReplayInfo *ReplayInformation `json:"ReplayInfo,omitnil,omitempty" name:"ReplayInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReplaySessionResponse struct {
	*tchttp.BaseResponse
	Response *ReplaySessionResponseParams `json:"Response"`
}

func (r *ReplaySessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReplaySessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetDeviceAccountPasswordRequestParams struct {
	// ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type ResetDeviceAccountPasswordRequest struct {
	*tchttp.BaseRequest
	
	// ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *ResetDeviceAccountPasswordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetDeviceAccountPasswordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResetDeviceAccountPasswordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetDeviceAccountPasswordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResetDeviceAccountPasswordResponse struct {
	*tchttp.BaseResponse
	Response *ResetDeviceAccountPasswordResponseParams `json:"Response"`
}

func (r *ResetDeviceAccountPasswordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetDeviceAccountPasswordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetDeviceAccountPrivateKeyRequestParams struct {
	// ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type ResetDeviceAccountPrivateKeyRequest struct {
	*tchttp.BaseRequest
	
	// ID集合
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *ResetDeviceAccountPrivateKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetDeviceAccountPrivateKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResetDeviceAccountPrivateKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetDeviceAccountPrivateKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResetDeviceAccountPrivateKeyResponse struct {
	*tchttp.BaseResponse
	Response *ResetDeviceAccountPrivateKeyResponseParams `json:"Response"`
}

func (r *ResetDeviceAccountPrivateKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetDeviceAccountPrivateKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetUserRequestParams struct {
	// <p>用户ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>重置类型</p><p>枚举值：</p><ul><li>0： 同时重置本地认证密码、OTP验证码</li><li>1： 仅重置本地认证密码</li><li>2： 仅重置OTP验证码</li></ul><p>默认值：0</p>
	ResetType *uint64 `json:"ResetType,omitnil,omitempty" name:"ResetType"`
}

type ResetUserRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户ID集合</p>
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`

	// <p>重置类型</p><p>枚举值：</p><ul><li>0： 同时重置本地认证密码、OTP验证码</li><li>1： 仅重置本地认证密码</li><li>2： 仅重置OTP验证码</li></ul><p>默认值：0</p>
	ResetType *uint64 `json:"ResetType,omitnil,omitempty" name:"ResetType"`
}

func (r *ResetUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	delete(f, "ResetType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResetUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetUserResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResetUserResponse struct {
	*tchttp.BaseResponse
	Response *ResetUserResponseParams `json:"Response"`
}

func (r *ResetUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Resource struct {
	// <p>服务实例ID，如bh-saas-s3ed4r5e</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>地域编码</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>服务实例规格信息</p>
	SvArgs *string `json:"SvArgs,omitnil,omitempty" name:"SvArgs"`

	// <p>VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>服务规格对应的资产数</p>
	Nodes *uint64 `json:"Nodes,omitnil,omitempty" name:"Nodes"`

	// <p>自动续费标记，0 - 表示默认状态，1 - 表示自动续费，2 - 表示明确不自动续费</p>
	RenewFlag *uint64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>过期时间</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>资源状态，0 - 未初始化，1 - 正常，2 - 隔离，3 - 销毁，4 - 初始化失败，5 - 初始化中</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>服务实例名，如T-Sec-堡垒机（SaaS型）</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>定价模型ID</p>
	Pid *uint64 `json:"Pid,omitnil,omitempty" name:"Pid"`

	// <p>资源创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>商品码, p_cds_dasb</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子商品码, sp_cds_dasb_bh_saas</p>
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// <p>可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>是否过期，true-过期，false-未过期</p>
	Expired *bool `json:"Expired,omitnil,omitempty" name:"Expired"`

	// <p>是否开通，true-开通，false-未开通</p>
	Deployed *bool `json:"Deployed,omitnil,omitempty" name:"Deployed"`

	// <p>开通服务的 VPC 名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>开通服务的 VPC 对应的网段</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>开通服务的子网ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>开通服务的子网名称</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>开通服务的子网网段</p>
	CidrBlock *string `json:"CidrBlock,omitnil,omitempty" name:"CidrBlock"`

	// <p>外部IP</p>
	PublicIpSet []*string `json:"PublicIpSet,omitnil,omitempty" name:"PublicIpSet"`

	// <p>内部IP</p>
	PrivateIpSet []*string `json:"PrivateIpSet,omitnil,omitempty" name:"PrivateIpSet"`

	// <p>服务开通的高级功能列表，如:[DB]</p>
	ModuleSet []*string `json:"ModuleSet,omitnil,omitempty" name:"ModuleSet"`

	// <p>已使用的授权点数</p>
	UsedNodes *uint64 `json:"UsedNodes,omitnil,omitempty" name:"UsedNodes"`

	// <p>扩展点数</p>
	ExtendPoints *uint64 `json:"ExtendPoints,omitnil,omitempty" name:"ExtendPoints"`

	// <p>带宽扩展包个数(4M)</p>
	PackageBandwidth *uint64 `json:"PackageBandwidth,omitnil,omitempty" name:"PackageBandwidth"`

	// <p>授权点数扩展包个数(50点)</p>
	PackageNode *uint64 `json:"PackageNode,omitnil,omitempty" name:"PackageNode"`

	// <p>日志投递规格信息</p>
	LogDeliveryArgs *string `json:"LogDeliveryArgs,omitnil,omitempty" name:"LogDeliveryArgs"`

	// <p>堡垒机资源LB</p>
	ClbSet []*Clb `json:"ClbSet,omitnil,omitempty" name:"ClbSet"`

	// <p>网络域个数</p>
	DomainCount *uint64 `json:"DomainCount,omitnil,omitempty" name:"DomainCount"`

	// <p>已经使用的网络域个数</p>
	UsedDomainCount *uint64 `json:"UsedDomainCount,omitnil,omitempty" name:"UsedDomainCount"`

	// <p>开启的网络域个数（不包含默认网络域）</p>
	EnabledDomainCount *uint64 `json:"EnabledDomainCount,omitnil,omitempty" name:"EnabledDomainCount"`

	// <p>0 非试用版，1 试用版</p>
	Trial *uint64 `json:"Trial,omitnil,omitempty" name:"Trial"`

	// <p>日志投递规格信息</p>
	LogDelivery *string `json:"LogDelivery,omitnil,omitempty" name:"LogDelivery"`

	// <p>cdc集群id</p>
	CdcClusterId *string `json:"CdcClusterId,omitnil,omitempty" name:"CdcClusterId"`

	// <p>部署模式 默认0 0-cvm 1-tke</p>
	DeployModel *uint64 `json:"DeployModel,omitnil,omitempty" name:"DeployModel"`

	// <p>0 默认值，非内网访问，1 内网访问，2 内网访问开通中，3 内网访问关闭中</p>
	IntranetAccess *uint64 `json:"IntranetAccess,omitnil,omitempty" name:"IntranetAccess"`

	// <p>内网访问的ip</p>
	IntranetPrivateIpSet []*string `json:"IntranetPrivateIpSet,omitnil,omitempty" name:"IntranetPrivateIpSet"`

	// <p>开通内网访问的vpc</p>
	IntranetVpcId *string `json:"IntranetVpcId,omitnil,omitempty" name:"IntranetVpcId"`

	// <p>开通内网访问的subnetId</p>
	//
	// Deprecated: IntranetSubnetId is deprecated.
	IntranetSubnetId *string `json:"IntranetSubnetId,omitnil,omitempty" name:"IntranetSubnetId"`

	// <p>开通内网访问的子网集合</p>
	IntranetSubnetIdSet []*string `json:"IntranetSubnetIdSet,omitnil,omitempty" name:"IntranetSubnetIdSet"`

	// <p>开通内网访问vpc的网段</p>
	IntranetVpcCidr *string `json:"IntranetVpcCidr,omitnil,omitempty" name:"IntranetVpcCidr"`

	// <p>堡垒机内网ip自定义域名</p>
	DomainName *string `json:"DomainName,omitnil,omitempty" name:"DomainName"`

	// <p>是否共享clb，true-共享clb，false-独享clb</p>
	ShareClb *bool `json:"ShareClb,omitnil,omitempty" name:"ShareClb"`

	// <p>共享clb id</p>
	OpenClbId *string `json:"OpenClbId,omitnil,omitempty" name:"OpenClbId"`

	// <p>运营商信息</p>
	LbVipIsp *string `json:"LbVipIsp,omitnil,omitempty" name:"LbVipIsp"`

	// <p>linux资产命令行运维端口</p>
	TUICmdPort *int64 `json:"TUICmdPort,omitnil,omitempty" name:"TUICmdPort"`

	// <p>linux资产直连端口</p>
	TUIDirectPort *int64 `json:"TUIDirectPort,omitnil,omitempty" name:"TUIDirectPort"`

	// <p>1 默认值，web访问开启，0 web访问关闭，2 web访问开通中，3 web访问关闭中</p>
	WebAccess *uint64 `json:"WebAccess,omitnil,omitempty" name:"WebAccess"`

	// <p>1 默认值，客户单访问开启，0 客户端访问关闭，2 客户端访问开通中，3 客户端访问关闭中</p>
	ClientAccess *uint64 `json:"ClientAccess,omitnil,omitempty" name:"ClientAccess"`

	// <p>1 默认值，外网访问开启，0 外网访问关闭，2 外网访问开通中，3 外网访问关闭中</p>
	ExternalAccess *uint64 `json:"ExternalAccess,omitnil,omitempty" name:"ExternalAccess"`

	// <p>0默认值。0-免费版（试用版）ioa，1-付费版ioa</p>
	IOAResource *uint64 `json:"IOAResource,omitnil,omitempty" name:"IOAResource"`

	// <p>零信任堡垒机用户扩展包个数。1个扩展包对应20个用户数</p>
	PackageIOAUserCount *uint64 `json:"PackageIOAUserCount,omitnil,omitempty" name:"PackageIOAUserCount"`

	// <p>零信任堡垒机带宽扩展包个数。一个扩展包表示4M带宽</p>
	PackageIOABandwidth *uint64 `json:"PackageIOABandwidth,omitnil,omitempty" name:"PackageIOABandwidth"`

	// <p>堡垒机实例对应的零信任实例id</p>
	IOAResourceId *string `json:"IOAResourceId,omitnil,omitempty" name:"IOAResourceId"`

	// <p>资源类型 免费版/标准版/专业版 /国密版 free/standard/pro/gm</p>
	ResourceEdition *string `json:"ResourceEdition,omitnil,omitempty" name:"ResourceEdition"`

	// <p>计费周期 年：y，月：m，日：d，时：h，分：M，秒：s，一次性购买：p</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>计费时长</p>
	TimeSpan *uint64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>计费模式 0后付费，1预付费</p>
	PayMode *uint64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>计费侧地域</p>
	BillingRegion *string `json:"BillingRegion,omitnil,omitempty" name:"BillingRegion"`

	// <p>计费侧可用区</p>
	BillingZone *string `json:"BillingZone,omitnil,omitempty" name:"BillingZone"`

	// <p>部署的cvm个数</p>
	DeployCvmCount *uint64 `json:"DeployCvmCount,omitnil,omitempty" name:"DeployCvmCount"`

	// <p>堡垒机实例的可用区信息</p>
	ResourceZoneSet []*ResourceDeployZone `json:"ResourceZoneSet,omitnil,omitempty" name:"ResourceZoneSet"`

	// <p>多账号额度</p>
	OrgAccountQuota *uint64 `json:"OrgAccountQuota,omitnil,omitempty" name:"OrgAccountQuota"`
}

type ResourceDeployZone struct {
	// <p>部署堡垒机的VpcId</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>部署堡垒机vpc的名称</p>
	VpcName *string `json:"VpcName,omitnil,omitempty" name:"VpcName"`

	// <p>部署堡垒机vpc的cidr</p>
	VpcCidrBlock *string `json:"VpcCidrBlock,omitnil,omitempty" name:"VpcCidrBlock"`

	// <p>部署堡垒机的子网Id</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>部署堡垒机的子网名称</p>
	SubnetName *string `json:"SubnetName,omitnil,omitempty" name:"SubnetName"`

	// <p>子网cidr</p>
	SubnetCidrBlock *string `json:"SubnetCidrBlock,omitnil,omitempty" name:"SubnetCidrBlock"`

	// <p>部署堡垒机的地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>部署堡垒机的可用区</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>子网的作用场景</p><p>枚举值：</p><ul><li>DEPLOY： 部署堡垒机的子网</li><li>INTERNAL： 开通内网访问的子网</li></ul>
	SubnetUsageType *string `json:"SubnetUsageType,omitnil,omitempty" name:"SubnetUsageType"`
}

type RunChangePwdTaskDetail struct {
	// <p>资产id</p>
	DeviceId *uint64 `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>资产账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`
}

// Predefined struct for user
type RunChangePwdTaskRequestParams struct {
	// 任务Id
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 改密任务详情
	Details []*RunChangePwdTaskDetail `json:"Details,omitnil,omitempty" name:"Details"`
}

type RunChangePwdTaskRequest struct {
	*tchttp.BaseRequest
	
	// 任务Id
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// 部门id
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 改密任务详情
	Details []*RunChangePwdTaskDetail `json:"Details,omitnil,omitempty" name:"Details"`
}

func (r *RunChangePwdTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunChangePwdTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OperationId")
	delete(f, "DepartmentId")
	delete(f, "Details")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunChangePwdTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunChangePwdTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunChangePwdTaskResponse struct {
	*tchttp.BaseResponse
	Response *RunChangePwdTaskResponseParams `json:"Response"`
}

func (r *RunChangePwdTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunChangePwdTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunOperationTaskRequestParams struct {
	// 运维任务ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type RunOperationTaskRequest struct {
	*tchttp.BaseRequest
	
	// 运维任务ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *RunOperationTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunOperationTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RunOperationTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RunOperationTaskResponseParams struct {
	// 子任务Id
	SubTaskId *string `json:"SubTaskId,omitnil,omitempty" name:"SubTaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RunOperationTaskResponse struct {
	*tchttp.BaseResponse
	Response *RunOperationTaskResponseParams `json:"Response"`
}

func (r *RunOperationTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RunOperationTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAuditLogRequestParams struct {
	// 开始时间，不得早于当前时间的180天前
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 操作类型
	OperationSet []*uint64 `json:"OperationSet,omitnil,omitempty" name:"OperationSet"`

	// 会话类型
	ProtocolSet []*string `json:"ProtocolSet,omitnil,omitempty" name:"ProtocolSet"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type SearchAuditLogRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，不得早于当前时间的180天前
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 操作类型
	OperationSet []*uint64 `json:"OperationSet,omitnil,omitempty" name:"OperationSet"`

	// 会话类型
	ProtocolSet []*string `json:"ProtocolSet,omitnil,omitempty" name:"ProtocolSet"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页容量，默认为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *SearchAuditLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAuditLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "OperationSet")
	delete(f, "ProtocolSet")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchAuditLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchAuditLogResponseParams struct {
	// 日志总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchAuditLogResponse struct {
	*tchttp.BaseResponse
	Response *SearchAuditLogResponseParams `json:"Response"`
}

func (r *SearchAuditLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchAuditLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchCommandBySidRequestParams struct {
	// <p>会话Id</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>命令，可模糊搜索</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>Cmd字段是前端传值是否进行base64.<br>0:否，1：是</p>
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页容量，默认20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>根据拦截状态进行过滤，1-已放行，2-已阻断，3-复核</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`
}

type SearchCommandBySidRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话Id</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>命令，可模糊搜索</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>Cmd字段是前端传值是否进行base64.<br>0:否，1：是</p>
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>每页容量，默认20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>根据拦截状态进行过滤，1-已放行，2-已阻断，3-复核</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`
}

func (r *SearchCommandBySidRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCommandBySidRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Sid")
	delete(f, "Cmd")
	delete(f, "Encoding")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "AuditAction")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchCommandBySidRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchCommandBySidResponseParams struct {
	// <p>总记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>命令列表</p>
	CommandSet []*Command `json:"CommandSet,omitnil,omitempty" name:"CommandSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchCommandBySidResponse struct {
	*tchttp.BaseResponse
	Response *SearchCommandBySidResponseParams `json:"Response"`
}

func (r *SearchCommandBySidResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCommandBySidResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchCommandRequestParams struct {
	// <p>搜索区间的开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间，不填默认为开始时间到现在为止</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产的公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产的内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>执行的命令</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>Cmd字段是前端传值是否进行base64.<br>0:否，1：是</p>
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// <p>根据拦截状态进行过滤：1 - 已放行，2 - 已阻断</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>每页容量，默认20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type SearchCommandRequest struct {
	*tchttp.BaseRequest
	
	// <p>搜索区间的开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间，不填默认为开始时间到现在为止</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产的公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产的内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>执行的命令</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>Cmd字段是前端传值是否进行base64.<br>0:否，1：是</p>
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// <p>根据拦截状态进行过滤：1 - 已放行，2 - 已阻断</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>每页容量，默认20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *SearchCommandRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCommandRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "InstanceId")
	delete(f, "DeviceName")
	delete(f, "PublicIp")
	delete(f, "PrivateIp")
	delete(f, "Cmd")
	delete(f, "Encoding")
	delete(f, "AuditAction")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchCommandRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchCommandResponseParams struct {
	// <p>总记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>命令列表</p>
	Commands []*SearchCommandResult `json:"Commands,omitnil,omitempty" name:"Commands"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchCommandResponse struct {
	*tchttp.BaseResponse
	Response *SearchCommandResponseParams `json:"Response"`
}

func (r *SearchCommandResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchCommandResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchCommandResult struct {
	// <p>命令输入的时间</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>命令</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// <p>命令执行情况，1--已放行，2--已阻断</p>
	Action *uint64 `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>命令所属的会话ID</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>命令执行时间相对于所属会话开始时间的偏移量，单位ms</p>
	TimeOffset *uint64 `json:"TimeOffset,omitnil,omitempty" name:"TimeOffset"`

	// <p>账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>source ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>该命令所属会话的会话开始时间</p>
	SessionTime *string `json:"SessionTime,omitnil,omitempty" name:"SessionTime"`

	// <p>该命令所属会话的会话开始时间（使用SessionTime）</p>
	SessTime *string `json:"SessTime,omitnil,omitempty" name:"SessTime"`

	// <p>复核时间</p>
	ConfirmTime *string `json:"ConfirmTime,omitnil,omitempty" name:"ConfirmTime"`

	// <p>部门id</p>
	UserDepartmentId *string `json:"UserDepartmentId,omitnil,omitempty" name:"UserDepartmentId"`

	// <p>用户部门名称</p>
	UserDepartmentName *string `json:"UserDepartmentName,omitnil,omitempty" name:"UserDepartmentName"`

	// <p>设备部门id</p>
	DeviceDepartmentId *string `json:"DeviceDepartmentId,omitnil,omitempty" name:"DeviceDepartmentId"`

	// <p>设备部门名称</p>
	DeviceDepartmentName *string `json:"DeviceDepartmentName,omitnil,omitempty" name:"DeviceDepartmentName"`

	// <p>会话大小</p><p>单位：Byte</p>
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>签名值</p>
	SignValue *string `json:"SignValue,omitnil,omitempty" name:"SignValue"`

	// <p>资产类型</p>
	DeviceKind *string `json:"DeviceKind,omitnil,omitempty" name:"DeviceKind"`
}

// Predefined struct for user
type SearchFileBySidRequestParams struct {
	// <p>会话Id</p><p>若该字段设置值，则其他入参字段不作为搜索依据，仅按照Id值作为唯一过滤条件搜索会话信息</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>是否创建审计日志,通过查看按钮调用时为true,其他为false</p>
	AuditLog *bool `json:"AuditLog,omitnil,omitempty" name:"AuditLog"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>可填写路径名或文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>分页用偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>1-已放行，  2-已阻断</p>
	AuditAction *int64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>1-已放行，  2-已阻断</p>
	AuditActionSet []*int64 `json:"AuditActionSet,omitnil,omitempty" name:"AuditActionSet"`

	// <p>以Protocol和Method为条件查询</p>
	TypeFilters []*SearchFileTypeFilter `json:"TypeFilters,omitnil,omitempty" name:"TypeFilters"`
}

type SearchFileBySidRequest struct {
	*tchttp.BaseRequest
	
	// <p>会话Id</p><p>若该字段设置值，则其他入参字段不作为搜索依据，仅按照Id值作为唯一过滤条件搜索会话信息</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>是否创建审计日志,通过查看按钮调用时为true,其他为false</p>
	AuditLog *bool `json:"AuditLog,omitnil,omitempty" name:"AuditLog"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>可填写路径名或文件名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>分页用偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>1-已放行，  2-已阻断</p>
	AuditAction *int64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>1-已放行，  2-已阻断</p>
	AuditActionSet []*int64 `json:"AuditActionSet,omitnil,omitempty" name:"AuditActionSet"`

	// <p>以Protocol和Method为条件查询</p>
	TypeFilters []*SearchFileTypeFilter `json:"TypeFilters,omitnil,omitempty" name:"TypeFilters"`
}

func (r *SearchFileBySidRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchFileBySidRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Sid")
	delete(f, "AuditLog")
	delete(f, "Limit")
	delete(f, "FileName")
	delete(f, "Offset")
	delete(f, "AuditAction")
	delete(f, "AuditActionSet")
	delete(f, "TypeFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchFileBySidRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchFileBySidResponseParams struct {
	// <p>记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>某会话的文件操作列表</p>
	SearchFileBySidResult []*SearchFileBySidResult `json:"SearchFileBySidResult,omitnil,omitempty" name:"SearchFileBySidResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchFileBySidResponse struct {
	*tchttp.BaseResponse
	Response *SearchFileBySidResponseParams `json:"Response"`
}

func (r *SearchFileBySidResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchFileBySidResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchFileBySidResult struct {
	// <p>会话Id</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>实例Id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>来源Ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>文件操作时间</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>1-上传文件 2-下载文件 3-删除文件 4-移动文件 5-重命名文件 6-新建文件夹 7-移动文件夹 8-重命名文件夹 9-删除文件夹</p>
	Method *int64 `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>文件传输协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>method为上传、下载、删除时文件在服务器上的位置, 或重命名、移动文件前文件的位置</p>
	FileCurr *string `json:"FileCurr,omitnil,omitempty" name:"FileCurr"`

	// <p>method为重命名、移动文件时代表移动后的新位置.其他情况为null</p>
	FileNew *string `json:"FileNew,omitnil,omitempty" name:"FileNew"`

	// <p>文件大小</p><p>单位：Byte</p><p>仅method为上传文件、下载文件、删除文件时显示文件大小。其他情况为0</p>
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>堡垒机拦截情况, 1-已放行，  2-已阻断</p>
	Action *int64 `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>复核时间，当Action是3时，需有复核时间</p>
	ConfirmTime *string `json:"ConfirmTime,omitnil,omitempty" name:"ConfirmTime"`

	// <p>用户部门Id</p>
	UserDepartmentId *string `json:"UserDepartmentId,omitnil,omitempty" name:"UserDepartmentId"`

	// <p>用户部门name</p>
	UserDepartmentName *string `json:"UserDepartmentName,omitnil,omitempty" name:"UserDepartmentName"`

	// <p>设备部门id</p>
	DeviceDepartmentId *string `json:"DeviceDepartmentId,omitnil,omitempty" name:"DeviceDepartmentId"`

	// <p>设备部门name</p>
	DeviceDepartmentName *string `json:"DeviceDepartmentName,omitnil,omitempty" name:"DeviceDepartmentName"`

	// <p>签名值</p>
	SignValue *string `json:"SignValue,omitnil,omitempty" name:"SignValue"`
}

// Predefined struct for user
type SearchFileRequestParams struct {
	// <p>查询开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>操作类型：1 - 文件上传，2 - 文件下载，3 - 文件删除，4 - 文件(夹)移动，5 - 文件(夹)重命名，6 - 新建文件夹，9 - 删除文件夹</p>
	Method []*uint64 `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>可填写路径名或文件（夹）名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>1-已放行，  2-已阻断</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type SearchFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>操作类型：1 - 文件上传，2 - 文件下载，3 - 文件删除，4 - 文件(夹)移动，5 - 文件(夹)重命名，6 - 新建文件夹，9 - 删除文件夹</p>
	Method []*uint64 `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>可填写路径名或文件（夹）名</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>1-已放行，  2-已阻断</p>
	AuditAction []*uint64 `json:"AuditAction,omitnil,omitempty" name:"AuditAction"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移位置，默认值为0</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *SearchFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "InstanceId")
	delete(f, "DeviceName")
	delete(f, "PublicIp")
	delete(f, "PrivateIp")
	delete(f, "Method")
	delete(f, "FileName")
	delete(f, "AuditAction")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchFileResponseParams struct {
	// <p>记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>文件操作列表</p>
	Files []*SearchFileResult `json:"Files,omitnil,omitempty" name:"Files"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchFileResponse struct {
	*tchttp.BaseResponse
	Response *SearchFileResponseParams `json:"Response"`
}

func (r *SearchFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SearchFileResult struct {
	// <p>文件传输的时间</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>资产ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>资产名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>资产公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>资产内网IP</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>操作结果：1 - 已放行，2 - 已阻断</p>
	Action *uint64 `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>操作类型：1 - 文件上传，2 - 文件下载，3 - 文件删除，4 - 文件(夹)移动，5 - 文件(夹)重命名，6 - 新建文件夹，9 - 删除文件夹</p>
	Method *uint64 `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>下载的文件（夹）路径及名称</p>
	FileCurr *string `json:"FileCurr,omitnil,omitempty" name:"FileCurr"`

	// <p>上传或新建文件（夹）路径及名称</p>
	FileNew *string `json:"FileNew,omitnil,omitempty" name:"FileNew"`

	// <p>会话id</p>
	Sid *string `json:"Sid,omitnil,omitempty" name:"Sid"`

	// <p>账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>来源id</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>文件大小</p><p>单位：Byte</p>
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>复核时间</p>
	ConfirmTime *string `json:"ConfirmTime,omitnil,omitempty" name:"ConfirmTime"`

	// <p>用户部门id</p>
	UserDepartmentId *string `json:"UserDepartmentId,omitnil,omitempty" name:"UserDepartmentId"`

	// <p>用户部门name</p>
	UserDepartmentName *string `json:"UserDepartmentName,omitnil,omitempty" name:"UserDepartmentName"`

	// <p>设备部门id</p>
	DeviceDepartmentId *string `json:"DeviceDepartmentId,omitnil,omitempty" name:"DeviceDepartmentId"`

	// <p>设备部门name</p>
	DeviceDepartmentName *string `json:"DeviceDepartmentName,omitnil,omitempty" name:"DeviceDepartmentName"`

	// <p>签名值</p>
	SignValue *string `json:"SignValue,omitnil,omitempty" name:"SignValue"`
}

type SearchFileTypeFilter struct {
	// 需要查询的文件传输类型，如SFTP/CLIP/RDP/RZSZ
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 在当前指定的protocol下进一步过滤具体操作类型,如剪贴板文件上传，剪贴板文件下载等
	Method []*int64 `json:"Method,omitnil,omitempty" name:"Method"`
}

// Predefined struct for user
type SearchSessionCommandRequestParams struct {
	// 检索的目标命令，为模糊搜索
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 开始时间，不得早于当前时间的180天前
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 默认值为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Cmd字段前端是否做base64加密
	// 0：否，1：是
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type SearchSessionCommandRequest struct {
	*tchttp.BaseRequest
	
	// 检索的目标命令，为模糊搜索
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 开始时间，不得早于当前时间的180天前
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 分页偏移位置，默认值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 默认值为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Cmd字段前端是否做base64加密
	// 0：否，1：是
	Encoding *uint64 `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *SearchSessionCommandRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSessionCommandRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Cmd")
	delete(f, "StartTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Encoding")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchSessionCommandRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchSessionCommandResponseParams struct {
	// 记录总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchSessionCommandResponse struct {
	*tchttp.BaseResponse
	Response *SearchSessionCommandResponseParams `json:"Response"`
}

func (r *SearchSessionCommandResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSessionCommandResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchSessionRequestParams struct {
	// <p>内部Ip</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>外部Ip</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>用户名，长度不超过20</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>账号，长度不超过64</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>来源Ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>搜索区间的开始时间。若入参是Id，则非必传，否则为必传。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>会话协议类型，只能是1、2、3或4 对应关系为1-tui 2-gui 3-file 4-数据库。若入参是Id，则非必传，否则为必传。</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>姓名，长度不超过20</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>主机名，长度不超过64</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>状态，1为活跃，2为结束，3为强制离线，4为其他错误，5暂停会话</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>状态，1为活跃，2为结束，3为强制离线</p>
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// <p>会话Id</p><p>若该字段有设置值，则其他入参字段不作为搜索依据，仅按照入参Id作为过滤条件搜索会话</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>应用资产类型, 1-web</p>
	AppAssetKindSet []*uint64 `json:"AppAssetKindSet,omitnil,omitempty" name:"AppAssetKindSet"`

	// <p>应用资产Url</p>
	AppAssetUrl *string `json:"AppAssetUrl,omitnil,omitempty" name:"AppAssetUrl"`

	// <p>资产类型</p>
	DeviceKind *string `json:"DeviceKind,omitnil,omitempty" name:"DeviceKind"`

	// <p>资产类型 Linux, EKS,TKE</p>
	DeviceKindSet []*string `json:"DeviceKindSet,omitnil,omitempty" name:"DeviceKindSet"`
}

type SearchSessionRequest struct {
	*tchttp.BaseRequest
	
	// <p>内部Ip</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>外部Ip</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>用户名，长度不超过20</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>账号，长度不超过64</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>来源Ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>搜索区间的开始时间。若入参是Id，则非必传，否则为必传。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>会话协议类型，只能是1、2、3或4 对应关系为1-tui 2-gui 3-file 4-数据库。若入参是Id，则非必传，否则为必传。</p>
	Kind *uint64 `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>姓名，长度不超过20</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>主机名，长度不超过64</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>状态，1为活跃，2为结束，3为强制离线，4为其他错误，5暂停会话</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>状态，1为活跃，2为结束，3为强制离线</p>
	StatusSet []*uint64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`

	// <p>会话Id</p><p>若该字段有设置值，则其他入参字段不作为搜索依据，仅按照入参Id作为过滤条件搜索会话</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>应用资产类型, 1-web</p>
	AppAssetKindSet []*uint64 `json:"AppAssetKindSet,omitnil,omitempty" name:"AppAssetKindSet"`

	// <p>应用资产Url</p>
	AppAssetUrl *string `json:"AppAssetUrl,omitnil,omitempty" name:"AppAssetUrl"`

	// <p>资产类型</p>
	DeviceKind *string `json:"DeviceKind,omitnil,omitempty" name:"DeviceKind"`

	// <p>资产类型 Linux, EKS,TKE</p>
	DeviceKindSet []*string `json:"DeviceKindSet,omitnil,omitempty" name:"DeviceKindSet"`
}

func (r *SearchSessionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSessionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PrivateIp")
	delete(f, "PublicIp")
	delete(f, "UserName")
	delete(f, "Account")
	delete(f, "FromIp")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Kind")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "RealName")
	delete(f, "DeviceName")
	delete(f, "Status")
	delete(f, "StatusSet")
	delete(f, "Id")
	delete(f, "AppAssetKindSet")
	delete(f, "AppAssetUrl")
	delete(f, "DeviceKind")
	delete(f, "DeviceKindSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchSessionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchSessionResponseParams struct {
	// <p>记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>会话信息列表</p>
	SessionSet []*SessionResult `json:"SessionSet,omitnil,omitempty" name:"SessionSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchSessionResponse struct {
	*tchttp.BaseResponse
	Response *SearchSessionResponseParams `json:"Response"`
}

func (r *SearchSessionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchSubtaskResultByIdRequestParams struct {
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 查询偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页的页内记录数，默认为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 运维父任务执行日志ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 运维父任务执行状态。1 - 执行中，2 - 成功，3 - 失败，4 - 超时
	Status []*uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type SearchSubtaskResultByIdRequest struct {
	*tchttp.BaseRequest
	
	// 运维任务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 查询偏移
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页的页内记录数，默认为20，最大200
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 运维父任务执行日志ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 运维父任务执行状态。1 - 执行中，2 - 成功，3 - 失败，4 - 超时
	Status []*uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *SearchSubtaskResultByIdRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSubtaskResultByIdRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Id")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchSubtaskResultByIdRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchSubtaskResultByIdResponseParams struct {
	// 记录数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 运维子任务执行结果
	SubtaskResult []*SubtaskResult `json:"SubtaskResult,omitnil,omitempty" name:"SubtaskResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchSubtaskResultByIdResponse struct {
	*tchttp.BaseResponse
	Response *SearchSubtaskResultByIdResponseParams `json:"Response"`
}

func (r *SearchSubtaskResultByIdResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchSubtaskResultByIdResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchTaskResultRequestParams struct {
	// <p>搜索区间的开始时间，缺省时取结束时间前7天（含结束时间当日）</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间。未指定时，默认取当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>运维任务ID</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>运维任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户名，长度不超过20</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名，长度不超过20</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>任务类型<br>1 手工运维任务<br>2 定时任务<br>3 账号推送任务</p>
	TaskType []*uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>查询偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型任务</li><li>1： Windows 类型任务</li></ul>
	Category []*int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>1： 执行中</li><li>2： 成功</li><li>3： 失败</li><li>4： 部分成功</li></ul>
	Status []*uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type SearchTaskResultRequest struct {
	*tchttp.BaseRequest
	
	// <p>搜索区间的开始时间，缺省时取结束时间前7天（含结束时间当日）</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>搜索区间的结束时间。未指定时，默认取当前时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>运维任务ID</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>运维任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>用户名，长度不超过20</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名，长度不超过20</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>任务类型<br>1 手工运维任务<br>2 定时任务<br>3 账号推送任务</p>
	TaskType []*uint64 `json:"TaskType,omitnil,omitempty" name:"TaskType"`

	// <p>查询偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页的页内记录数，默认为20，最大200</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型任务</li><li>1： Windows 类型任务</li></ul>
	Category []*int64 `json:"Category,omitnil,omitempty" name:"Category"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>1： 执行中</li><li>2： 成功</li><li>3： 失败</li><li>4： 部分成功</li></ul>
	Status []*uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *SearchTaskResultRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchTaskResultRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "OperationId")
	delete(f, "Name")
	delete(f, "UserName")
	delete(f, "RealName")
	delete(f, "TaskType")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Category")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchTaskResultRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchTaskResultResponseParams struct {
	// <p>记录数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>运维任务执行结果</p>
	TaskResult []*TaskResult `json:"TaskResult,omitnil,omitempty" name:"TaskResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchTaskResultResponse struct {
	*tchttp.BaseResponse
	Response *SearchTaskResultResponseParams `json:"Response"`
}

func (r *SearchTaskResultResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchTaskResultResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SecuritySetting struct {
	// 认证方式设置
	AuthMode *AuthModeSetting `json:"AuthMode,omitnil,omitempty" name:"AuthMode"`

	// 密码安全设置
	Password *PasswordSetting `json:"Password,omitnil,omitempty" name:"Password"`

	// 登录安全设置
	Login *LoginSetting `json:"Login,omitnil,omitempty" name:"Login"`

	// LDAP配置信息
	LDAP *LDAPSetting `json:"LDAP,omitnil,omitempty" name:"LDAP"`

	// OAuth配置信息
	OAuth *OAuthSetting `json:"OAuth,omitnil,omitempty" name:"OAuth"`

	// 国密认证方式设置
	AuthModeGM *AuthModeSetting `json:"AuthModeGM,omitnil,omitempty" name:"AuthModeGM"`

	// 资产重连次数
	Reconnection *ReconnectionSetting `json:"Reconnection,omitnil,omitempty" name:"Reconnection"`

	// 大区环境网络设置
	EnvInternetAccess *EnvInternetAccessSetting `json:"EnvInternetAccess,omitnil,omitempty" name:"EnvInternetAccess"`
}

type SessionResult struct {
	// <p>用户名</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>主机账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>会话大小</p><p>单位：Byte</p>
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>设备ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>设备名</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>内部Ip</p>
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// <p>外部Ip</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>来源Ip</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>会话持续时长</p><p>单位：秒</p>
	Duration *float64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>该会话内命令数量 ，搜索图形会话时该字段无意义</p>
	Count *uint64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>该会话内高危命令数，搜索图形时该字段无意义</p>
	DangerCount *uint64 `json:"DangerCount,omitnil,omitempty" name:"DangerCount"`

	// <p>会话状态，如1会话活跃  2会话结束  3强制离线  4其他错误</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>会话Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>设备所属的地域</p>
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// <p>会话协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>应用资产类型：1-web</p>
	AppAssetKind *uint64 `json:"AppAssetKind,omitnil,omitempty" name:"AppAssetKind"`

	// <p>应用资产url</p>
	AppAssetUrl *string `json:"AppAssetUrl,omitnil,omitempty" name:"AppAssetUrl"`

	// <p>回放类型 默认0, 1-rfb 2-mp4 3-ssh</p>
	ReplayType *uint64 `json:"ReplayType,omitnil,omitempty" name:"ReplayType"`

	// <p>会话资产类型</p>
	DeviceKind *string `json:"DeviceKind,omitnil,omitempty" name:"DeviceKind"`

	// <p>K8S集群命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>K8S集群工作负载</p>
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`

	// <p>K8S集群容器名称</p>
	PodName *string `json:"PodName,omitnil,omitempty" name:"PodName"`

	// <p>访问方式 1-直链 2-客户端 3-web 大部分情况下是2</p>
	Mode *uint64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>是否禁用会话监控。0-不禁用；1-禁用会话，仅展示中断；2-禁用会话，不展示中断</p>
	DisableMonitor *int64 `json:"DisableMonitor,omitnil,omitempty" name:"DisableMonitor"`

	// <p>实时入带宽，单位Mbps</p>
	RealTimeBandwidthIn *float64 `json:"RealTimeBandwidthIn,omitnil,omitempty" name:"RealTimeBandwidthIn"`

	// <p>实时出带宽，单位Mbps</p>
	RealTimeBandwidthOut *float64 `json:"RealTimeBandwidthOut,omitnil,omitempty" name:"RealTimeBandwidthOut"`
}

// Predefined struct for user
type SetLDAPSyncFlagRequestParams struct {

}

type SetLDAPSyncFlagRequest struct {
	*tchttp.BaseRequest
	
}

func (r *SetLDAPSyncFlagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetLDAPSyncFlagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SetLDAPSyncFlagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetLDAPSyncFlagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SetLDAPSyncFlagResponse struct {
	*tchttp.BaseResponse
	Response *SetLDAPSyncFlagResponseParams `json:"Response"`
}

func (r *SetLDAPSyncFlagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetLDAPSyncFlagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SourceType struct {
	// 账号组来源
	Source *int64 `json:"Source,omitnil,omitempty" name:"Source"`

	// 账号组来源类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 账号组来源名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 区分ioa原来和iam-mini
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`
}

type SubtaskResult struct {
	// 执行日志ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 执行主机实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 执行主机名称
	//
	// Deprecated: Name is deprecated.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 执行主机地域
	ApCode *string `json:"ApCode,omitnil,omitempty" name:"ApCode"`

	// 执行主机外网IP
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// 执行主机内网IP
	PrivateIp *string `json:"PrivateIp,omitnil,omitempty" name:"PrivateIp"`

	// 运维任务状态 1 - 执行中，2 - 成功， 3 - 失败，4 - 超时
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 运维任务失败原因
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 运维任务命令退出码
	ExitCode *int64 `json:"ExitCode,omitnil,omitempty" name:"ExitCode"`

	// 运维任务开始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 运维任务结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 运维任务执行结果输出。默认超出16384字节的内容会被自动截断
	StdOut *string `json:"StdOut,omitnil,omitempty" name:"StdOut"`

	// 运维任务执行结果错误
	StdErr *string `json:"StdErr,omitnil,omitempty" name:"StdErr"`

	// 资产名
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 资产账号
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`
}

// Predefined struct for user
type SyncDevicesToIOARequestParams struct {
	// 资产ID集合。资产必须已绑定支持IOA功能的堡垒机实例。每次最多同步200个资产。
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`
}

type SyncDevicesToIOARequest struct {
	*tchttp.BaseRequest
	
	// 资产ID集合。资产必须已绑定支持IOA功能的堡垒机实例。每次最多同步200个资产。
	DeviceIdSet []*uint64 `json:"DeviceIdSet,omitnil,omitempty" name:"DeviceIdSet"`
}

func (r *SyncDevicesToIOARequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncDevicesToIOARequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SyncDevicesToIOARequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SyncDevicesToIOAResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SyncDevicesToIOAResponse struct {
	*tchttp.BaseResponse
	Response *SyncDevicesToIOAResponseParams `json:"Response"`
}

func (r *SyncDevicesToIOAResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncDevicesToIOAResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SyncUserToIOARequestParams struct {
	// 需要同步到ioa的本地用户的id集合
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`
}

type SyncUserToIOARequest struct {
	*tchttp.BaseRequest
	
	// 需要同步到ioa的本地用户的id集合
	UserIdSet []*uint64 `json:"UserIdSet,omitnil,omitempty" name:"UserIdSet"`
}

func (r *SyncUserToIOARequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncUserToIOARequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserIdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SyncUserToIOARequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SyncUserToIOAResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SyncUserToIOAResponse struct {
	*tchttp.BaseResponse
	Response *SyncUserToIOAResponseParams `json:"Response"`
}

func (r *SyncUserToIOAResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SyncUserToIOAResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TagFilter struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TaskResult struct {
	// <p>运维任务结果日志ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>运维任务ID</p>
	OperationId *string `json:"OperationId,omitnil,omitempty" name:"OperationId"`

	// <p>运维任务名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>执行任务来源IP</p>
	FromIp *string `json:"FromIp,omitnil,omitempty" name:"FromIp"`

	// <p>运维任务所属用户</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>运维任务所属用户的姓名</p>
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// <p>运维任务执行状态 1 - 执行中，2 - 成功，3 - 失败，4 - 部分失败</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>运维任务开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>运维任务结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>任务类别</p><p>枚举值：</p><ul><li>0： Linux 类型任务（默认类型）</li><li>1： Windows 类型任务</li></ul><p>默认值：0</p>
	Category *int64 `json:"Category,omitnil,omitempty" name:"Category"`
}

type Ticket struct {
	// <p>数据库主键</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>工单ID,id-s3ed4r5e</p>
	TicketId *string `json:"TicketId,omitnil,omitempty" name:"TicketId"`

	// <p>工单类型，0-运维访问工单，1-权限工单, 2-数据库变更工单,3-自动执行命令/脚本工单</p>
	TicketType *uint64 `json:"TicketType,omitnil,omitempty" name:"TicketType"`

	// <p>acl权限</p>
	Acl *Acl `json:"Acl,omitnil,omitempty" name:"Acl"`

	// <p>运维开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>运维结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>工单状态，0待提交(草稿)，1待审批，2批准，3已执行，4驳回,5删除，6过期</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>申请时间</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>申请人用户Id</p>
	ApplyUser *uint64 `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>审批人uin</p>
	ApproveUser *string `json:"ApproveUser,omitnil,omitempty" name:"ApproveUser"`

	// <p>工单审批备注</p>
	ApproveDesc *string `json:"ApproveDesc,omitnil,omitempty" name:"ApproveDesc"`

	// <p>acl权限Id</p>
	AclId *uint64 `json:"AclId,omitnil,omitempty" name:"AclId"`

	// <p>待审批状态下，可以审批的人</p>
	ApproveUserSet []*string `json:"ApproveUserSet,omitnil,omitempty" name:"ApproveUserSet"`

	// <p>审批人信息</p>
	ApproveUserInfoSet []*DepartmentManagerUser `json:"ApproveUserInfoSet,omitnil,omitempty" name:"ApproveUserInfoSet"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>申请权限</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>审批时间</p>
	ApproveTime *string `json:"ApproveTime,omitnil,omitempty" name:"ApproveTime"`

	// <p>部门ID</p>
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// <p>部门名称</p>
	DepartmentName *string `json:"DepartmentName,omitnil,omitempty" name:"DepartmentName"`

	// <p>部门Sequence</p>
	DepartmentSequence *uint64 `json:"DepartmentSequence,omitnil,omitempty" name:"DepartmentSequence"`

	// <p>申请人用户名</p>
	ApplyUserName *string `json:"ApplyUserName,omitnil,omitempty" name:"ApplyUserName"`

	// <p>申请人真实姓名</p>
	ApplyRealName *string `json:"ApplyRealName,omitnil,omitempty" name:"ApplyRealName"`

	// <p>申请时间戳，微妙</p>
	ApplyTimeVersion *int64 `json:"ApplyTimeVersion,omitnil,omitempty" name:"ApplyTimeVersion"`
}

// Predefined struct for user
type UnlockUserRequestParams struct {
	// 用户id
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

type UnlockUserRequest struct {
	*tchttp.BaseRequest
	
	// 用户id
	IdSet []*uint64 `json:"IdSet,omitnil,omitempty" name:"IdSet"`
}

func (r *UnlockUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnlockUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IdSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnlockUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnlockUserResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnlockUserResponse struct {
	*tchttp.BaseResponse
	Response *UnlockUserResponseParams `json:"Response"`
}

func (r *UnlockUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnlockUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type User struct {
	// 用户名,1 - 128个字符 必须以英文字母开头，只能由a-zA-Z0-9以及+=,.@_-组成，支持邮箱格式
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 用户姓名， 最大20个字符，不能包含空白字符
	RealName *string `json:"RealName,omitnil,omitempty" name:"RealName"`

	// 用户ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 手机号码， 大陆手机号直接填写，如果是其他国家、地区号码,按照"国家地区代码|手机号"的格式输入。如: "+852|xxxxxxxx"
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 电子邮件
	Email *string `json:"Email,omitnil,omitempty" name:"Email"`

	// 用户生效时间，如:"2021-09-22T00:00:00+00:00"
	// 生效、失效时间不填则用户长期有效
	ValidateFrom *string `json:"ValidateFrom,omitnil,omitempty" name:"ValidateFrom"`

	// 用户失效时间，如:"2021-09-22T00:00:00+00:00"
	// 生效、失效时间不填则用户长期有效
	ValidateTo *string `json:"ValidateTo,omitnil,omitempty" name:"ValidateTo"`

	// 所属用户组列表
	GroupSet []*Group `json:"GroupSet,omitnil,omitempty" name:"GroupSet"`

	// 认证方式，0 - 本地，1 - LDAP，2 - OAuth
	AuthType *uint64 `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// 访问时间段限制， 由0、1组成的字符串，长度168(7 × 24)，代表该用户在一周中允许访问的时间段。字符串中第N个字符代表在一周中的第N个小时， 0 - 代表不允许访问，1 - 代表允许访问
	ValidateTime *string `json:"ValidateTime,omitnil,omitempty" name:"ValidateTime"`

	// 用户所属部门（用于出参）
	Department *Department `json:"Department,omitnil,omitempty" name:"Department"`

	// 用户所属部门（用于入参）
	DepartmentId *string `json:"DepartmentId,omitnil,omitempty" name:"DepartmentId"`

	// 激活状态 0 - 未激活 1 - 激活
	ActiveStatus *uint64 `json:"ActiveStatus,omitnil,omitempty" name:"ActiveStatus"`

	// 锁定状态 0 - 未锁定 1 - 锁定
	LockStatus *uint64 `json:"LockStatus,omitnil,omitempty" name:"LockStatus"`

	// ukey绑定状态 0 - 未绑定 1 - 已绑定
	UKeyStatus *int64 `json:"UKeyStatus,omitnil,omitempty" name:"UKeyStatus"`

	// 状态 与Filter中一致
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 权限版本
	AclVersion *uint64 `json:"AclVersion,omitnil,omitempty" name:"AclVersion"`

	// 用户来源，0-bh,1-ioa
	UserFrom *uint64 `json:"UserFrom,omitnil,omitempty" name:"UserFrom"`

	// ioa同步过来的用户相关信息
	IOAUserGroup *IOAUserGroup `json:"IOAUserGroup,omitnil,omitempty" name:"IOAUserGroup"`

	// cam角色用户载体
	RoleArn *string `json:"RoleArn,omitnil,omitempty" name:"RoleArn"`
}

type UserDirectory struct {
	// <p>目录id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>ioa目录id</p>
	DirId *uint64 `json:"DirId,omitnil,omitempty" name:"DirId"`

	// <p>ioa目录名称</p>
	DirName *string `json:"DirName,omitnil,omitempty" name:"DirName"`

	// <p>ioa关联用户源类型</p>
	Source *uint64 `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>ioa关联用户源名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>目录包含用户数</p>
	UserTotal *uint64 `json:"UserTotal,omitnil,omitempty" name:"UserTotal"`

	// <p>目录接入时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>目录下的组织细节信息</p>
	UserOrgSet []*UserOrg `json:"UserOrgSet,omitnil,omitempty" name:"UserOrgSet"`

	// <p>是否开启自动同步</p>
	AutoSync *bool `json:"AutoSync,omitnil,omitempty" name:"AutoSync"`

	// <p>同步周期（5段式 crontab 表达式）</p>
	SyncCron *string `json:"SyncCron,omitnil,omitempty" name:"SyncCron"`

	// <p>下次同步时间</p><p>参数格式：2026-06-05T11:30:00+08:00</p>
	NextSyncTime *string `json:"NextSyncTime,omitnil,omitempty" name:"NextSyncTime"`
}

type UserOrg struct {
	// <p>ioa用户组织id</p>
	OrgId *uint64 `json:"OrgId,omitnil,omitempty" name:"OrgId"`

	// <p>ioa用户组织名称</p>
	OrgName *string `json:"OrgName,omitnil,omitempty" name:"OrgName"`

	// <p>ioa用户组织id路径</p>
	OrgIdPath *string `json:"OrgIdPath,omitnil,omitempty" name:"OrgIdPath"`

	// <p>ioa用户组织名称路径</p>
	OrgNamePath *string `json:"OrgNamePath,omitnil,omitempty" name:"OrgNamePath"`

	// <p>ioa用户组织id下的用户数</p>
	UserTotal *uint64 `json:"UserTotal,omitnil,omitempty" name:"UserTotal"`

	// <p>组织绑定的用户组 id 列表</p>
	BindGroupIds []*uint64 `json:"BindGroupIds,omitnil,omitempty" name:"BindGroupIds"`
}