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

package v20210119

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AccessPointInfo struct {
	// <p>接入点运营商。</p>
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// <p>接入点地址。</p>
	PublicAddr *string `json:"PublicAddr,omitnil,omitempty" name:"PublicAddr"`

	// <p>接入点地域。</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>接入点大区。</p>
	BigArea *string `json:"BigArea,omitnil,omitempty" name:"BigArea"`

	// <p>接入点是否可用。</p><p>枚举值：</p><ul><li>true： 接入点可用</li><li>false： 接入点不可用</li></ul>
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// <p>集群ID</p>
	GwGroupId *string `json:"GwGroupId,omitnil,omitempty" name:"GwGroupId"`
}

type ActivateHardware struct {
	// 厂商名称
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// 设备SN序列号
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// 设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 设备密钥
	DataKey *string `json:"DataKey,omitnil,omitempty" name:"DataKey"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// 当付费方为租户时，可选择租户license付费方式：
	// 0，月度授权
	// 1，永久授权
	// 若不传则默认为月度授权。
	// 当付费方为厂商时，此参数无效
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// 设备分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 设备分组名称，预留参数，需要分组时传入GroupId
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 设备无流量包处理方式，0: 按量付费，1: 截断加速
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`

	// 激活后的设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

// Predefined struct for user
type ActivateHardwareRequestParams struct {
	// 待激活的设备列表
	Hardware []*ActivateHardware `json:"Hardware,omitnil,omitempty" name:"Hardware"`
}

type ActivateHardwareRequest struct {
	*tchttp.BaseRequest
	
	// 待激活的设备列表
	Hardware []*ActivateHardware `json:"Hardware,omitnil,omitempty" name:"Hardware"`
}

func (r *ActivateHardwareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ActivateHardwareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Hardware")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ActivateHardwareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ActivateHardwareResponseParams struct {
	// 完成激活的设备信息
	HardwareInfo []*ActivateHardware `json:"HardwareInfo,omitnil,omitempty" name:"HardwareInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ActivateHardwareResponse struct {
	*tchttp.BaseResponse
	Response *ActivateHardwareResponseParams `json:"Response"`
}

func (r *ActivateHardwareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ActivateHardwareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ActiveDeviceList struct {
	// 数量
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`
}

// Predefined struct for user
type AddApplicationRequestParams struct {
	// 新建应用的应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 新建设备的备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 新建应用的base64密钥字符串，非必选，如果不填写则由系统自动生成
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

type AddApplicationRequest struct {
	*tchttp.BaseRequest
	
	// 新建应用的应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 新建设备的备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 新建应用的base64密钥字符串，非必选，如果不填写则由系统自动生成
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

func (r *AddApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MpApplicationName")
	delete(f, "Remark")
	delete(f, "MpApplicationKey")
	delete(f, "AccessScope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddApplicationResponseParams struct {
	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`

	// 经过加密算法加密后的base64格式密钥
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddApplicationResponse struct {
	*tchttp.BaseResponse
	Response *AddApplicationResponseParams `json:"Response"`
}

func (r *AddApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomerGatewayClusterRequestParams struct {
	// <p>集群名称。最大 64 字符，支持字母、数字、中划线、下划线、点及中文。</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>部署大区标识。最大 32 字符。例如 CN 表示中国大陆。</p>
	BigArea *string `json:"BigArea,omitnil,omitempty" name:"BigArea"`

	// <p>地域标识。最大 32 字符，例如 ap-guangzhou，具体取值可联系产品同学获取。</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type AddCustomerGatewayClusterRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群名称。最大 64 字符，支持字母、数字、中划线、下划线、点及中文。</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>部署大区标识。最大 32 字符。例如 CN 表示中国大陆。</p>
	BigArea *string `json:"BigArea,omitnil,omitempty" name:"BigArea"`

	// <p>地域标识。最大 32 字符，例如 ap-guangzhou，具体取值可联系产品同学获取。</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

func (r *AddCustomerGatewayClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomerGatewayClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterName")
	delete(f, "BigArea")
	delete(f, "RegionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCustomerGatewayClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCustomerGatewayClusterResponseParams struct {
	// <p>集群 ID。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCustomerGatewayClusterResponse struct {
	*tchttp.BaseResponse
	Response *AddCustomerGatewayClusterResponseParams `json:"Response"`
}

func (r *AddCustomerGatewayClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCustomerGatewayClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddDeviceRequestParams struct {
	// <p>新建设备的名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>新建设备的备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>新建设备的base64密钥字符串，非必选，如果不填写则由系统自动生成</p>
	DataKey *string `json:"DataKey,omitnil,omitempty" name:"DataKey"`

	// <p>是否设置预置密钥。<br>true：设置预置密钥；<br>false：不设置预置密钥。</p>
	Encrypted *bool `json:"Encrypted,omitnil,omitempty" name:"Encrypted"`

	// <p>接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。<br>具体含义：<br>公有云网关：即该设备只能接入公有云网关（就近接入）<br>自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入）<br>公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）</p>
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// <p>license付费方式：<br>0，月度授权<br>1，永久授权<br>若不传则默认为月度授权，永久授权设备需要调用OrderPerLicense接口支付授权费，否则设备无法使用</p>
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// <p>设备分组名称，非必选，预留参数，需要分组时传入GroupId</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备分组ID，非必选，如果不填写则默认设备无分组</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>设备无流量包处理方式，0: 按量付费，1: 截断加速</p>
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`
}

type AddDeviceRequest struct {
	*tchttp.BaseRequest
	
	// <p>新建设备的名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>新建设备的备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>新建设备的base64密钥字符串，非必选，如果不填写则由系统自动生成</p>
	DataKey *string `json:"DataKey,omitnil,omitempty" name:"DataKey"`

	// <p>是否设置预置密钥。<br>true：设置预置密钥；<br>false：不设置预置密钥。</p>
	Encrypted *bool `json:"Encrypted,omitnil,omitempty" name:"Encrypted"`

	// <p>接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。<br>具体含义：<br>公有云网关：即该设备只能接入公有云网关（就近接入）<br>自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入）<br>公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）</p>
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// <p>license付费方式：<br>0，月度授权<br>1，永久授权<br>若不传则默认为月度授权，永久授权设备需要调用OrderPerLicense接口支付授权费，否则设备无法使用</p>
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// <p>设备分组名称，非必选，预留参数，需要分组时传入GroupId</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备分组ID，非必选，如果不填写则默认设备无分组</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>设备无流量包处理方式，0: 按量付费，1: 截断加速</p>
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`
}

func (r *AddDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "Remark")
	delete(f, "DataKey")
	delete(f, "Encrypted")
	delete(f, "AccessScope")
	delete(f, "LicensePayMode")
	delete(f, "GroupName")
	delete(f, "GroupId")
	delete(f, "FlowTrunc")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddDeviceResponseParams struct {
	// <p>经过加密算法加密后的base64格式密钥</p>
	DataKey *string `json:"DataKey,omitnil,omitempty" name:"DataKey"`

	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>签名字符串</p>
	Signature *string `json:"Signature,omitnil,omitempty" name:"Signature"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddDeviceResponse struct {
	*tchttp.BaseResponse
	Response *AddDeviceResponseParams `json:"Response"`
}

func (r *AddDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddGatewayRequestParams struct {
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>网关登录用户名。最大 64 字符。</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>网关登录密码。最大 128 字符。</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>网关内网IP。</p>
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`

	// <p>地域标识。最大 32 字符。例如 ap-guangzhou。可通过 DescribeAccessPointList 接口获取。</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type AddGatewayRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>网关登录用户名。最大 64 字符。</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>网关登录密码。最大 128 字符。</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>网关内网IP。</p>
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`

	// <p>地域标识。最大 32 字符。例如 ap-guangzhou。可通过 DescribeAccessPointList 接口获取。</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

func (r *AddGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "Username")
	delete(f, "Password")
	delete(f, "GatewayIp")
	delete(f, "RegionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddGatewayResponseParams struct {
	// <p>网关ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关鉴权 Token。</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>网关注册地址。</p>
	RegisterCenterUrl *string `json:"RegisterCenterUrl,omitnil,omitempty" name:"RegisterCenterUrl"`

	// <p>网关上报地址。</p>
	TelemetryUrl *string `json:"TelemetryUrl,omitnil,omitempty" name:"TelemetryUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddGatewayResponse struct {
	*tchttp.BaseResponse
	Response *AddGatewayResponseParams `json:"Response"`
}

func (r *AddGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddGroupRequestParams struct {
	// 分组的名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 分组的描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type AddGroupRequest struct {
	*tchttp.BaseRequest
	
	// 分组的名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 分组的描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *AddGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddGroupResponseParams struct {
	// 分组的唯一ID，仅做分组唯一区分
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddGroupResponse struct {
	*tchttp.BaseResponse
	Response *AddGroupResponseParams `json:"Response"`
}

func (r *AddGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddHardwareRequestParams struct {
	// 硬件列表
	Hardware []*Hardware `json:"Hardware,omitnil,omitempty" name:"Hardware"`
}

type AddHardwareRequest struct {
	*tchttp.BaseRequest
	
	// 硬件列表
	Hardware []*Hardware `json:"Hardware,omitnil,omitempty" name:"Hardware"`
}

func (r *AddHardwareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddHardwareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Hardware")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddHardwareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddHardwareResponseParams struct {
	// 硬件设备
	Hardware []*Hardware `json:"Hardware,omitnil,omitempty" name:"Hardware"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddHardwareResponse struct {
	*tchttp.BaseResponse
	Response *AddHardwareResponseParams `json:"Response"`
}

func (r *AddHardwareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddHardwareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddL3ConnRequestParams struct {
	// <p>设置互通网段CIDR1，支持： 10.0.0.0 - 10.255.255.255，172.16.0.0 - 172.31.255.255，192.168.0.0 - 192.168.255.255</p>
	Cidr1 *string `json:"Cidr1,omitnil,omitempty" name:"Cidr1"`

	// <p>设置互通网段CIDR2，支持： 10.0.0.0 - 10.255.255.255，172.16.0.0 - 172.31.255.255，192.168.0.0 - 192.168.255.255</p>
	Cidr2 *string `json:"Cidr2,omitnil,omitempty" name:"Cidr2"`

	// <p>CIDR1对应的设备ID</p>
	DeviceId1 *string `json:"DeviceId1,omitnil,omitempty" name:"DeviceId1"`

	// <p>CIDR2对应的设备ID</p>
	DeviceId2 *string `json:"DeviceId2,omitnil,omitempty" name:"DeviceId2"`

	// <p>规则描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type AddL3ConnRequest struct {
	*tchttp.BaseRequest
	
	// <p>设置互通网段CIDR1，支持： 10.0.0.0 - 10.255.255.255，172.16.0.0 - 172.31.255.255，192.168.0.0 - 192.168.255.255</p>
	Cidr1 *string `json:"Cidr1,omitnil,omitempty" name:"Cidr1"`

	// <p>设置互通网段CIDR2，支持： 10.0.0.0 - 10.255.255.255，172.16.0.0 - 172.31.255.255，192.168.0.0 - 192.168.255.255</p>
	Cidr2 *string `json:"Cidr2,omitnil,omitempty" name:"Cidr2"`

	// <p>CIDR1对应的设备ID</p>
	DeviceId1 *string `json:"DeviceId1,omitnil,omitempty" name:"DeviceId1"`

	// <p>CIDR2对应的设备ID</p>
	DeviceId2 *string `json:"DeviceId2,omitnil,omitempty" name:"DeviceId2"`

	// <p>规则描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *AddL3ConnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddL3ConnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Cidr1")
	delete(f, "Cidr2")
	delete(f, "DeviceId1")
	delete(f, "DeviceId2")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddL3ConnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddL3ConnResponseParams struct {
	// <p>互通规则ID</p>
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddL3ConnResponse struct {
	*tchttp.BaseResponse
	Response *AddL3ConnResponseParams `json:"Response"`
}

func (r *AddL3ConnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddL3ConnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEncryptedKeyRequestParams struct {

}

type CreateEncryptedKeyRequest struct {
	*tchttp.BaseRequest
	
}

func (r *CreateEncryptedKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEncryptedKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEncryptedKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEncryptedKeyResponseParams struct {
	// 预置密钥
	EncryptedKey *string `json:"EncryptedKey,omitnil,omitempty" name:"EncryptedKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEncryptedKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateEncryptedKeyResponseParams `json:"Response"`
}

func (r *CreateEncryptedKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEncryptedKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DelApplicationList struct {
	// 应用id
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

// Predefined struct for user
type DeleteApplicationRequestParams struct {
	// 应用id列表
	MpApplicationIdList []*DelApplicationList `json:"MpApplicationIdList,omitnil,omitempty" name:"MpApplicationIdList"`
}

type DeleteApplicationRequest struct {
	*tchttp.BaseRequest
	
	// 应用id列表
	MpApplicationIdList []*DelApplicationList `json:"MpApplicationIdList,omitnil,omitempty" name:"MpApplicationIdList"`
}

func (r *DeleteApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MpApplicationIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApplicationResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApplicationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApplicationResponseParams `json:"Response"`
}

func (r *DeleteApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomerGatewayClusterRequestParams struct {
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type DeleteCustomerGatewayClusterRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *DeleteCustomerGatewayClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomerGatewayClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCustomerGatewayClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCustomerGatewayClusterResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCustomerGatewayClusterResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCustomerGatewayClusterResponseParams `json:"Response"`
}

func (r *DeleteCustomerGatewayClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCustomerGatewayClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceRequestParams struct {
	// 删除设备的唯一ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type DeleteDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 删除设备的唯一ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *DeleteDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDeviceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDeviceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDeviceResponseParams `json:"Response"`
}

func (r *DeleteDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGatewayRequestParams struct {
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>网关ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关内网IP。</p>
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`
}

type DeleteGatewayRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>网关ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关内网IP。</p>
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`
}

func (r *DeleteGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "GatewayId")
	delete(f, "GatewayIp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGatewayResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGatewayResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGatewayResponseParams `json:"Response"`
}

func (r *DeleteGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGroupRequestParams struct {
	// 删除指定分组
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DeleteGroupRequest struct {
	*tchttp.BaseRequest
	
	// 删除指定分组
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DeleteGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGroupResponseParams `json:"Response"`
}

func (r *DeleteGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteL3ConnRequestParams struct {
	// 互通规则ID列表
	L3ConnIdList []*string `json:"L3ConnIdList,omitnil,omitempty" name:"L3ConnIdList"`
}

type DeleteL3ConnRequest struct {
	*tchttp.BaseRequest
	
	// 互通规则ID列表
	L3ConnIdList []*string `json:"L3ConnIdList,omitnil,omitempty" name:"L3ConnIdList"`
}

func (r *DeleteL3ConnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteL3ConnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "L3ConnIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteL3ConnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteL3ConnResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteL3ConnResponse struct {
	*tchttp.BaseResponse
	Response *DeleteL3ConnResponseParams `json:"Response"`
}

func (r *DeleteL3ConnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteL3ConnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessPointListRequestParams struct {
	// <p>地域列表</p>
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

type DescribeAccessPointListRequest struct {
	*tchttp.BaseRequest
	
	// <p>地域列表</p>
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

func (r *DescribeAccessPointListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessPointListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Regions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessPointListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessPointListResponseParams struct {
	// <p>接入点列表</p>
	AccessPointList []*AccessPointInfo `json:"AccessPointList,omitnil,omitempty" name:"AccessPointList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessPointListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessPointListResponseParams `json:"Response"`
}

func (r *DescribeAccessPointListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessPointListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessRegionsRequestParams struct {

}

type DescribeAccessRegionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAccessRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccessRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccessRegionsResponseParams struct {
	// <p>地域信息列表</p>
	RegionList []*RegionInfo `json:"RegionList,omitnil,omitempty" name:"RegionList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccessRegionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccessRegionsResponseParams `json:"Response"`
}

func (r *DescribeAccessRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccessRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DestIpInfo struct {
	// <p>时间：s</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>网关IP</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`

	// <p>网关地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GatewaySite *string `json:"GatewaySite,omitnil,omitempty" name:"GatewaySite"`

	// <p>目标IP数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IpCount *int64 `json:"IpCount,omitnil,omitempty" name:"IpCount"`

	// <p>目标IP列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IpList []*string `json:"IpList,omitnil,omitempty" name:"IpList"`
}

type DeviceBaseInfo struct {
	// <p>设备唯一ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>设备创建的时间，单位：ms</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>设备最后在线时间，单位：ms</p>
	LastTime *string `json:"LastTime,omitnil,omitempty" name:"LastTime"`

	// <p>设备的备注</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）</p>
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// <p>license授权有效期 0：月度授权 1：永久授权</p>
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// <p>付费方 0：厂商付费 1：客户付费</p>
	Payer *int64 `json:"Payer,omitnil,omitempty" name:"Payer"`

	// <p>设备分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>设备分组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备无流量包处理方式，0: 按量付费，1: 截断加速</p>
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`

	// <p>设备sn</p>
	Sn *string `json:"Sn,omitnil,omitempty" name:"Sn"`

	// <p>厂商</p>
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// <p>可接入地域列表。</p>
	AllowedRegions []*string `json:"AllowedRegions,omitnil,omitempty" name:"AllowedRegions"`

	// <p>设备生效的可接入自有网关集群 ID 列表（已按「分组优先」计算）</p>
	AllowedClusterIds []*string `json:"AllowedClusterIds,omitnil,omitempty" name:"AllowedClusterIds"`

	// <p>生效配置来源：Device=设备自身配置；Group=所属分组配置；非客户自有网关设备为空串</p>
	AccessClustersSource *string `json:"AccessClustersSource,omitnil,omitempty" name:"AccessClustersSource"`
}

type DeviceDetails struct {
	// <p>设备基本信息</p>
	DeviceBaseInfo *DeviceBaseInfo `json:"DeviceBaseInfo,omitnil,omitempty" name:"DeviceBaseInfo"`

	// <p>设备网络信息</p>
	DeviceNetInfo []*DeviceNetInfo `json:"DeviceNetInfo,omitnil,omitempty" name:"DeviceNetInfo"`

	// <p>聚合服务器地址</p>
	GatewaySite *string `json:"GatewaySite,omitnil,omitempty" name:"GatewaySite"`

	// <p>业务下行速率</p><p>单位：bps</p>
	BusinessDownRate *float64 `json:"BusinessDownRate,omitnil,omitempty" name:"BusinessDownRate"`

	// <p>业务上行速率</p><p>单位：bps</p>
	BusinessUpRate *float64 `json:"BusinessUpRate,omitnil,omitempty" name:"BusinessUpRate"`
}

type DeviceNetInfo struct {
	// <p>网络类型：<br>0:数据<br>1:Wi-Fi<br>2:有线</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>启用/禁用</p>
	DataEnable *bool `json:"DataEnable,omitnil,omitempty" name:"DataEnable"`

	// <p>上行限速，单位bps</p>
	UploadLimit *string `json:"UploadLimit,omitnil,omitempty" name:"UploadLimit"`

	// <p>下行限速，单位bps</p>
	DownloadLimit *string `json:"DownloadLimit,omitnil,omitempty" name:"DownloadLimit"`

	// <p>接收实时速率</p><p>单位：bps</p>
	DataRx *uint64 `json:"DataRx,omitnil,omitempty" name:"DataRx"`

	// <p>发送实时速率</p><p>单位：bps</p>
	DataTx *uint64 `json:"DataTx,omitnil,omitempty" name:"DataTx"`

	// <p>运营商类型：<br>1: 中国移动；<br>2: 中国电信;<br>3: 中国联通</p>
	Vendor *int64 `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// <p>连接状态：<br>0:无连接<br>1:连接中<br>2:已连接</p>
	State *int64 `json:"State,omitnil,omitempty" name:"State"`

	// <p>公网IP</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>信号强度/单位：dbm</p>
	SignalStrength *int64 `json:"SignalStrength,omitnil,omitempty" name:"SignalStrength"`

	// <p>数据网络类型：<br>-1 ：无效值<br>2：2G<br>3：3G<br>4：4G<br>5：5G</p>
	Rat *int64 `json:"Rat,omitnil,omitempty" name:"Rat"`

	// <p>网卡名</p>
	NetInfoName *string `json:"NetInfoName,omitnil,omitempty" name:"NetInfoName"`

	// <p>下行实时速率（浮点数类型代替上一版本DataRx的整型）</p><p>单位：bps</p>
	DownRate *float64 `json:"DownRate,omitnil,omitempty" name:"DownRate"`

	// <p>上行实时速率（浮点数类型代替上一版本TxRate的整型）</p><p>单位：bps</p>
	UpRate *float64 `json:"UpRate,omitnil,omitempty" name:"UpRate"`
}

type DevicePayModeInfo struct {
	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 付费模式。
	// 1：预付费流量包
	// 0：按流量后付费
	PayMode *int64 `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 付费模式描述
	PayModeDesc *string `json:"PayModeDesc,omitnil,omitempty" name:"PayModeDesc"`

	// 流量包ID，仅当付费模式为流量包类型时才有。
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

// Predefined struct for user
type DownloadActiveDeviceCountRequestParams struct {
	// <p>查询粒度。0:day, 1:week, 2:month, 不传默认为day</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>开始时间。单位秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间。单位秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>设备组, 不传查询全部</p>
	DevGroup *string `json:"DevGroup,omitnil,omitempty" name:"DevGroup"`

	// <p>应用ID，指控制台上设备管理中的动态设备应用ID，不传查询全部。</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>license类型, 不传查询全部, 1: 租户月付，2：厂商月付，3：永久授权</p>
	LicenseType *int64 `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`
}

type DownloadActiveDeviceCountRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询粒度。0:day, 1:week, 2:month, 不传默认为day</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>开始时间。单位秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间。单位秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>设备组, 不传查询全部</p>
	DevGroup *string `json:"DevGroup,omitnil,omitempty" name:"DevGroup"`

	// <p>应用ID，指控制台上设备管理中的动态设备应用ID，不传查询全部。</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>license类型, 不传查询全部, 1: 租户月付，2：厂商月付，3：永久授权</p>
	LicenseType *int64 `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`
}

func (r *DownloadActiveDeviceCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DownloadActiveDeviceCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Period")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "DevGroup")
	delete(f, "ApplicationId")
	delete(f, "LicenseType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DownloadActiveDeviceCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DownloadActiveDeviceCountResponseParams struct {
	// <p>URL地址</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DownloadActiveDeviceCountResponse struct {
	*tchttp.BaseResponse
	Response *DownloadActiveDeviceCountResponseParams `json:"Response"`
}

func (r *DownloadActiveDeviceCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DownloadActiveDeviceCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FlowDetails struct {
	// 流量数据点
	NetDetails []*NetDetails `json:"NetDetails,omitnil,omitempty" name:"NetDetails"`

	// 设备ID
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 流量最大值（单位：bytes）
	MaxValue *float64 `json:"MaxValue,omitnil,omitempty" name:"MaxValue"`

	// 流量平均值（单位：bytes）
	AvgValue *float64 `json:"AvgValue,omitnil,omitempty" name:"AvgValue"`

	// 流量总值（单位：bytes）
	TotalValue *float64 `json:"TotalValue,omitnil,omitempty" name:"TotalValue"`
}

type FlowPackageInfo struct {
	// 流量包的唯一资源ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 流量包所属的用户AppId
	AppId *uint64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 流量包规格类型。可取值如下：
	// DEVICE_1_FLOW_20G、DEVICE_2_FLOW_50G、
	// DEVICE_3_FLOW_100G、
	// DEVICE_5_FLOW_500G，分别代表20G、50G、100G、500G档位的流量包。
	// 档位也影响流量包可绑定的设备数量上限：
	// 20G：最多绑定1个设备
	// 50G：最多绑定2个设备
	// 100G：最多绑定3个设备
	// 500G：最多绑定5个设备
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// 流量包状态，0：未生效，1：有效期内，2：已过期
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 购买时间，Unix时间戳格式，单位：秒
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 生效时间，Unix时间戳格式，单位：秒
	ActiveTime *int64 `json:"ActiveTime,omitnil,omitempty" name:"ActiveTime"`

	// 过期时间，Unix时间戳格式，单位：秒
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 流量包绑定的设备ID列表
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// 流量包总容量，单位：MB
	CapacitySize *uint64 `json:"CapacitySize,omitnil,omitempty" name:"CapacitySize"`

	// 流量包余量，单位：MB
	CapacityRemain *uint64 `json:"CapacityRemain,omitnil,omitempty" name:"CapacityRemain"`

	// 自动续费标识。true代表自动续费，false代表不自动续费
	RenewFlag *bool `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 资源包变更状态，0：未发生变配；1：变配中；2：已变配或已续费
	ModifyStatus *int64 `json:"ModifyStatus,omitnil,omitempty" name:"ModifyStatus"`

	// 流量截断标识。true代表开启流量截断，false代表不开启流量截断
	TruncFlag *bool `json:"TruncFlag,omitnil,omitempty" name:"TruncFlag"`

	// 流量包精确余量，单位：MB
	CapacityRemainPrecise *uint64 `json:"CapacityRemainPrecise,omitnil,omitempty" name:"CapacityRemainPrecise"`
}

type GatewayClusterInfo struct {
	// <p>集群 ID。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>集群名称。</p>
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// <p>创建时间。</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>公网访问 IP。</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`

	// <p>集群下网关实例数量。</p>
	InstanceCount *uint64 `json:"InstanceCount,omitnil,omitempty" name:"InstanceCount"`

	// <p>网关列表。</p>
	GatewayList []*GatewayInfo `json:"GatewayList,omitnil,omitempty" name:"GatewayList"`

	// <p>集群是否被禁用0：正常，1:禁用</p>
	ManualIsolated *uint64 `json:"ManualIsolated,omitnil,omitempty" name:"ManualIsolated"`

	// <p>集群是否可用</p><p>枚举值：</p><ul><li>0： 可用</li><li>1： 不可用</li></ul>
	Available *uint64 `json:"Available,omitnil,omitempty" name:"Available"`
}

type GatewayInfo struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>网关名称</p>
	GatewayName *string `json:"GatewayName,omitnil,omitempty" name:"GatewayName"`

	// <p>创建时间，单位：秒</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>网关状态。0：正常，1：异常</p>
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>网关实例数</p>
	InstanceSize *int64 `json:"InstanceSize,omitnil,omitempty" name:"InstanceSize"`

	// <p>网关内网IP。</p>
	GatewayIp *string `json:"GatewayIp,omitnil,omitempty" name:"GatewayIp"`

	// <p>用户名。</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>网关接入token。</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>网关注册URL。</p>
	RegisterCenterUrl *string `json:"RegisterCenterUrl,omitnil,omitempty" name:"RegisterCenterUrl"`

	// <p>网关上报URL。</p>
	TelemetryUrl *string `json:"TelemetryUrl,omitnil,omitempty" name:"TelemetryUrl"`
}

// Predefined struct for user
type GetActiveDeviceCountRequestParams struct {
	// <p>查询粒度。0:day, 1:week, 2:month, 不传默认为day</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>开始时间。单位秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间。单位秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>设备组, 不传查询全部</p>
	DevGroup *string `json:"DevGroup,omitnil,omitempty" name:"DevGroup"`

	// <p>应用ID，指控制台上设备管理中的动态设备应用ID，不传查询全部。</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>license类型, 不传查询全部, 1: 租户月付，2：厂商月付，3：永久授权</p>
	LicenseType *int64 `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`
}

type GetActiveDeviceCountRequest struct {
	*tchttp.BaseRequest
	
	// <p>查询粒度。0:day, 1:week, 2:month, 不传默认为day</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>开始时间。单位秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间。单位秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>设备组, 不传查询全部</p>
	DevGroup *string `json:"DevGroup,omitnil,omitempty" name:"DevGroup"`

	// <p>应用ID，指控制台上设备管理中的动态设备应用ID，不传查询全部。</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>license类型, 不传查询全部, 1: 租户月付，2：厂商月付，3：永久授权</p>
	LicenseType *int64 `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`
}

func (r *GetActiveDeviceCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetActiveDeviceCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Period")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "DevGroup")
	delete(f, "ApplicationId")
	delete(f, "LicenseType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetActiveDeviceCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetActiveDeviceCountResponseParams struct {
	// <p>激活设备统计</p>
	ActiveDeviceList []*ActiveDeviceList `json:"ActiveDeviceList,omitnil,omitempty" name:"ActiveDeviceList"`

	// <p>查询粒度，0:day, 1:week, 2:month, 不传默认为day</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>设备组</p>
	DevGroup *string `json:"DevGroup,omitnil,omitempty" name:"DevGroup"`

	// <p>license类型, 不传查询全部, 1: 租户月付，2：厂商月付，3：永久授权</p>
	LicenseType *string `json:"LicenseType,omitnil,omitempty" name:"LicenseType"`

	// <p>租户ID</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetActiveDeviceCountResponse struct {
	*tchttp.BaseResponse
	Response *GetActiveDeviceCountResponseParams `json:"Response"`
}

func (r *GetActiveDeviceCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetActiveDeviceCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetApplicationRequestParams struct {
	// 应用id
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

type GetApplicationRequest struct {
	*tchttp.BaseRequest
	
	// 应用id
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

func (r *GetApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MpApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetApplicationResponseParams struct {
	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`

	// 经过加密算法加密后的base64格式密钥
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 设备的备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetApplicationResponse struct {
	*tchttp.BaseResponse
	Response *GetApplicationResponseParams `json:"Response"`
}

func (r *GetApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetCustomerGatewayClusterListRequestParams struct {
	// <p>按集群名称模糊匹配的关键字。最大 64 字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>当前查看页码。</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示记录数。</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type GetCustomerGatewayClusterListRequest struct {
	*tchttp.BaseRequest
	
	// <p>按集群名称模糊匹配的关键字。最大 64 字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>当前查看页码。</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页显示记录数。</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *GetCustomerGatewayClusterListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetCustomerGatewayClusterListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Keyword")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetCustomerGatewayClusterListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetCustomerGatewayClusterListResponseParams struct {
	// <p>集群列表。</p>
	ClusterList []*GatewayClusterInfo `json:"ClusterList,omitnil,omitempty" name:"ClusterList"`

	// <p>集群总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetCustomerGatewayClusterListResponse struct {
	*tchttp.BaseResponse
	Response *GetCustomerGatewayClusterListResponseParams `json:"Response"`
}

func (r *GetCustomerGatewayClusterListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetCustomerGatewayClusterListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDestIPByNameRequestParams struct {
	// 设备名
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 网关类型。0：公有云网关；1：自有网关。不传默认为0。
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

type GetDestIPByNameRequest struct {
	*tchttp.BaseRequest
	
	// 设备名
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 网关类型。0：公有云网关；1：自有网关。不传默认为0。
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

func (r *GetDestIPByNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDestIPByNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "GatewayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDestIPByNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDestIPByNameResponseParams struct {
	// 目标IP信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	DestIpInfo []*DestIpInfo `json:"DestIpInfo,omitnil,omitempty" name:"DestIpInfo"`

	// 接入区域。取值范围：['MC','AP','EU','AM'] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDestIPByNameResponse struct {
	*tchttp.BaseResponse
	Response *GetDestIPByNameResponseParams `json:"Response"`
}

func (r *GetDestIPByNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDestIPByNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDevicePayModeRequestParams struct {
	// 设备ID列表
	DeviceIdList []*string `json:"DeviceIdList,omitnil,omitempty" name:"DeviceIdList"`
}

type GetDevicePayModeRequest struct {
	*tchttp.BaseRequest
	
	// 设备ID列表
	DeviceIdList []*string `json:"DeviceIdList,omitnil,omitempty" name:"DeviceIdList"`
}

func (r *GetDevicePayModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDevicePayModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDevicePayModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDevicePayModeResponseParams struct {
	// 结果信息
	Result []*DevicePayModeInfo `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDevicePayModeResponse struct {
	*tchttp.BaseResponse
	Response *GetDevicePayModeResponseParams `json:"Response"`
}

func (r *GetDevicePayModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDevicePayModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDeviceRequestParams struct {
	// 搜索指定设备的id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type GetDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 搜索指定设备的id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *GetDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDeviceResponseParams struct {
	// 设备详细信息
	DeviceDetails *DeviceDetails `json:"DeviceDetails,omitnil,omitempty" name:"DeviceDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDeviceResponse struct {
	*tchttp.BaseResponse
	Response *GetDeviceResponseParams `json:"Response"`
}

func (r *GetDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDevicesRequestParams struct {
	// 每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 搜索设备的关键字（ID或者设备名），为空时匹配所有设备
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// DeviceType
	// 不传：返回所有设备；
	// 1:自有设备；
	// 2:三方设备
	DeviceType *int64 `json:"DeviceType,omitnil,omitempty" name:"DeviceType"`
}

type GetDevicesRequest struct {
	*tchttp.BaseRequest
	
	// 每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 搜索设备的关键字（ID或者设备名），为空时匹配所有设备
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// DeviceType
	// 不传：返回所有设备；
	// 1:自有设备；
	// 2:三方设备
	DeviceType *int64 `json:"DeviceType,omitnil,omitempty" name:"DeviceType"`
}

func (r *GetDevicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDevicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "Keyword")
	delete(f, "DeviceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetDevicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetDevicesResponseParams struct {
	// 设备信息列表
	DeviceInfos []*DeviceBaseInfo `json:"DeviceInfos,omitnil,omitempty" name:"DeviceInfos"`

	// 设备总记录条数
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 总页数
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetDevicesResponse struct {
	*tchttp.BaseResponse
	Response *GetDevicesResponseParams `json:"Response"`
}

func (r *GetDevicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetDevicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowAlarmInfoRequestParams struct {

}

type GetFlowAlarmInfoRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetFlowAlarmInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowAlarmInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowAlarmInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowAlarmInfoResponseParams struct {
	// 流量包的告警阈值
	AlarmValue *int64 `json:"AlarmValue,omitnil,omitempty" name:"AlarmValue"`

	// 告警通知回调url
	NotifyUrl *string `json:"NotifyUrl,omitnil,omitempty" name:"NotifyUrl"`

	// 告警通知回调key
	CallbackKey *string `json:"CallbackKey,omitnil,omitempty" name:"CallbackKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowAlarmInfoResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowAlarmInfoResponseParams `json:"Response"`
}

func (r *GetFlowAlarmInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowAlarmInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowPackagesRequestParams struct {
	// <p>页码，从1开始</p>
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页个数</p>
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>流量包的唯一资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>流量包绑定的设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>流量包状态，0：未生效，1：有效期内，2：已过期</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>生效时间在此时间之后</p>
	ActiveTimeStart *string `json:"ActiveTimeStart,omitnil,omitempty" name:"ActiveTimeStart"`

	// <p>生效时间在此时间之前</p>
	ActiveTimeEnd *string `json:"ActiveTimeEnd,omitnil,omitempty" name:"ActiveTimeEnd"`
}

type GetFlowPackagesRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码，从1开始</p>
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>每页个数</p>
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>流量包的唯一资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>流量包绑定的设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>流量包状态，0：未生效，1：有效期内，2：已过期</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>生效时间在此时间之后</p>
	ActiveTimeStart *string `json:"ActiveTimeStart,omitnil,omitempty" name:"ActiveTimeStart"`

	// <p>生效时间在此时间之前</p>
	ActiveTimeEnd *string `json:"ActiveTimeEnd,omitnil,omitempty" name:"ActiveTimeEnd"`
}

func (r *GetFlowPackagesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowPackagesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "ResourceId")
	delete(f, "DeviceId")
	delete(f, "Status")
	delete(f, "ActiveTimeStart")
	delete(f, "ActiveTimeEnd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowPackagesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowPackagesResponseParams struct {
	// <p>流量包列表</p>
	PackageList []*FlowPackageInfo `json:"PackageList,omitnil,omitempty" name:"PackageList"`

	// <p>总数</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowPackagesResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowPackagesResponseParams `json:"Response"`
}

func (r *GetFlowPackagesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowPackagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByGroupRequestParams struct {
	// <p>分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>应用ID, 查询分组流量时无需使用。 查询应用流量时该字段为应用ID，GroupId 填写 &quot;-1&quot;</p>
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

type GetFlowStatisticByGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>应用ID, 查询分组流量时无需使用。 查询应用流量时该字段为应用ID，GroupId 填写 &quot;-1&quot;</p>
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

func (r *GetFlowStatisticByGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	delete(f, "MpApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowStatisticByGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByGroupResponseParams struct {
	// <p>流量详细信息</p>
	NetDetails []*NetDetails `json:"NetDetails,omitnil,omitempty" name:"NetDetails"`

	// <p>查找时间段流量使用最大值（单位：byte）</p>
	MaxValue *float64 `json:"MaxValue,omitnil,omitempty" name:"MaxValue"`

	// <p>查找时间段流量使用平均值（单位：byte）</p>
	AvgValue *float64 `json:"AvgValue,omitnil,omitempty" name:"AvgValue"`

	// <p>查找时间段流量使用总量（单位：byte）</p>
	TotalValue *float64 `json:"TotalValue,omitnil,omitempty" name:"TotalValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowStatisticByGroupResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowStatisticByGroupResponseParams `json:"Response"`
}

func (r *GetFlowStatisticByGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByNameRequestParams struct {
	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量，3：上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备名列表，用于查询多设备流量，该字段启用时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

type GetFlowStatisticByNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量，3：上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备名列表，用于查询多设备流量，该字段启用时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

func (r *GetFlowStatisticByNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	delete(f, "DeviceList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowStatisticByNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByNameResponseParams struct {
	// <p>流量详细信息</p>
	NetDetails []*NetDetails `json:"NetDetails,omitnil,omitempty" name:"NetDetails"`

	// <p>查找时间段流量使用最大值（单位：byte）</p>
	MaxValue *float64 `json:"MaxValue,omitnil,omitempty" name:"MaxValue"`

	// <p>查找时间段流量使用平均值（单位：byte）</p>
	AvgValue *float64 `json:"AvgValue,omitnil,omitempty" name:"AvgValue"`

	// <p>查找时间段流量使用总量（单位：byte）</p>
	TotalValue *float64 `json:"TotalValue,omitnil,omitempty" name:"TotalValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowStatisticByNameResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowStatisticByNameResponseParams `json:"Response"`
}

func (r *GetFlowStatisticByNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByRegionRequestParams struct {
	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>网关类型。0：公有云网关；1：自有网关。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`
}

type GetFlowStatisticByRegionRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>网关类型。0：公有云网关；1：自有网关。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`
}

func (r *GetFlowStatisticByRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "TimeGranularity")
	delete(f, "GatewayType")
	delete(f, "AccessRegion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowStatisticByRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticByRegionResponseParams struct {
	// <p>流量详细信息</p>
	NetDetails []*NetDetails `json:"NetDetails,omitnil,omitempty" name:"NetDetails"`

	// <p>查找时间段流量使用最大值（单位：byte）</p>
	MaxValue *float64 `json:"MaxValue,omitnil,omitempty" name:"MaxValue"`

	// <p>查找时间段流量使用平均值（单位：byte）</p>
	AvgValue *float64 `json:"AvgValue,omitnil,omitempty" name:"AvgValue"`

	// <p>查找时间段流量使用总量（单位：byte）</p>
	TotalValue *float64 `json:"TotalValue,omitnil,omitempty" name:"TotalValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowStatisticByRegionResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowStatisticByRegionResponseParams `json:"Response"`
}

func (r *GetFlowStatisticByRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticByRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticRequestParams struct {
	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量，3：上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备ID列表，用于查询多设备流量，该字段启用时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

type GetFlowStatisticRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>开始查找时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>截止时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>流量种类（1：上行流量，2：下行流量，3：上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备ID列表，用于查询多设备流量，该字段启用时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

func (r *GetFlowStatisticRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	delete(f, "DeviceList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetFlowStatisticRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetFlowStatisticResponseParams struct {
	// <p>流量详细信息</p>
	NetDetails []*NetDetails `json:"NetDetails,omitnil,omitempty" name:"NetDetails"`

	// <p>查找时间段流量使用最大值（单位：byte）</p>
	MaxValue *float64 `json:"MaxValue,omitnil,omitempty" name:"MaxValue"`

	// <p>查找时间段流量使用平均值（单位：byte）</p>
	AvgValue *float64 `json:"AvgValue,omitnil,omitempty" name:"AvgValue"`

	// <p>查找时间段流量使用总量（单位：byte）</p>
	TotalValue *float64 `json:"TotalValue,omitnil,omitempty" name:"TotalValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetFlowStatisticResponse struct {
	*tchttp.BaseResponse
	Response *GetFlowStatisticResponseParams `json:"Response"`
}

func (r *GetFlowStatisticResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetFlowStatisticResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGatewayListRequestParams struct {
	// 页码，从1开始
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页个数
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 网关名称
	GatewayName *string `json:"GatewayName,omitnil,omitempty" name:"GatewayName"`
}

type GetGatewayListRequest struct {
	*tchttp.BaseRequest
	
	// 页码，从1开始
	PageNumber *uint64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 每页个数
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 网关名称
	GatewayName *string `json:"GatewayName,omitnil,omitempty" name:"GatewayName"`
}

func (r *GetGatewayListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGatewayListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "GatewayName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetGatewayListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGatewayListResponseParams struct {
	// 网关列表
	GatewayList []*GatewayInfo `json:"GatewayList,omitnil,omitempty" name:"GatewayList"`

	// 总个数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetGatewayListResponse struct {
	*tchttp.BaseResponse
	Response *GetGatewayListResponseParams `json:"Response"`
}

func (r *GetGatewayListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGatewayListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGroupDetailRequestParams struct {
	// <p>分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>每页显示记录数。PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>页码。PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>搜索关键字</p>
	KeyWord *string `json:"KeyWord,omitnil,omitempty" name:"KeyWord"`
}

type GetGroupDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>每页显示记录数。PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>页码。PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>搜索关键字</p>
	KeyWord *string `json:"KeyWord,omitnil,omitempty" name:"KeyWord"`
}

func (r *GetGroupDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGroupDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "KeyWord")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetGroupDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGroupDetailResponseParams struct {
	// <p>分组基本信息</p>
	GroupInfo *GroupInfo `json:"GroupInfo,omitnil,omitempty" name:"GroupInfo"`

	// <p>分组中设备列表</p>
	DeviceInfos []*DeviceBaseInfo `json:"DeviceInfos,omitnil,omitempty" name:"DeviceInfos"`

	// <p>设备总记录条数</p>
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// <p>总页数</p>
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetGroupDetailResponse struct {
	*tchttp.BaseResponse
	Response *GetGroupDetailResponseParams `json:"Response"`
}

func (r *GetGroupDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGroupDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGroupListRequestParams struct {
	// 每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	// 示例值：10
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	// 示例值：1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 搜索分组的关键字，为空时匹配所有分组
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type GetGroupListRequest struct {
	*tchttp.BaseRequest
	
	// 每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	// 示例值：10
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备
	// 示例值：1
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 搜索分组的关键字，为空时匹配所有分组
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *GetGroupListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGroupListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetGroupListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetGroupListResponseParams struct {
	// 设备信息列表
	GroupInfos []*GroupInfo `json:"GroupInfos,omitnil,omitempty" name:"GroupInfos"`

	// 设备总记录条数
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 总页数
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetGroupListResponse struct {
	*tchttp.BaseResponse
	Response *GetGroupListResponseParams `json:"Response"`
}

func (r *GetGroupListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetHardwareInfoRequestParams struct {
	// <p>厂商名称</p>
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// <p>设备SN序列号</p>
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`
}

type GetHardwareInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>厂商名称</p>
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// <p>设备SN序列号</p>
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`
}

func (r *GetHardwareInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetHardwareInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Vendor")
	delete(f, "SN")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetHardwareInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetHardwareInfoResponseParams struct {
	// <p>license授权有效期<br>0：月度授权<br>1：永久授权<br>-1：未知</p>
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// <p>付费方 0：客户付费 1：厂商付费</p>
	Payer *int64 `json:"Payer,omitnil,omitempty" name:"Payer"`

	// <p>硬件序列号</p>
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// <p>厂商名称</p>
	Vendor *string `json:"Vendor,omitnil,omitempty" name:"Vendor"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetHardwareInfoResponse struct {
	*tchttp.BaseResponse
	Response *GetHardwareInfoResponseParams `json:"Response"`
}

func (r *GetHardwareInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetHardwareInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetHardwareListRequestParams struct {
	// <p>页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>页面设备数量</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type GetHardwareListRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>页面设备数量</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *GetHardwareListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetHardwareListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetHardwareListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetHardwareListResponseParams struct {
	// <p>硬件信息列表</p>
	HardwareInfos []*HardwareInfo `json:"HardwareInfos,omitnil,omitempty" name:"HardwareInfos"`

	// <p>硬件总数</p>
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// <p>总页数</p>
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetHardwareListResponse struct {
	*tchttp.BaseResponse
	Response *GetHardwareListResponseParams `json:"Response"`
}

func (r *GetHardwareListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetHardwareListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetL3ConnListRequestParams struct {
	// <p>每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>搜索分组的DeviceId，为空时匹配所有分组</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

type GetL3ConnListRequest struct {
	*tchttp.BaseRequest
	
	// <p>每页显示记录数，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>当前查看页码，PageSize、PageNumber值均为-1 时，按照1页无限制条数匹配所有设备</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>搜索分组的DeviceId，为空时匹配所有分组</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`
}

func (r *GetL3ConnListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetL3ConnListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageSize")
	delete(f, "PageNumber")
	delete(f, "DeviceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetL3ConnListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetL3ConnListResponseParams struct {
	// <p>互通规则列表</p>
	L3ConnList []*L3ConnInfo `json:"L3ConnList,omitnil,omitempty" name:"L3ConnList"`

	// <p>互通规则总条数</p>
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// <p>总页数</p>
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetL3ConnListResponse struct {
	*tchttp.BaseResponse
	Response *GetL3ConnListResponseParams `json:"Response"`
}

func (r *GetL3ConnListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetL3ConnListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMonitorDataByNameRequestParams struct {
	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

type GetMonitorDataByNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

func (r *GetMonitorDataByNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMonitorDataByNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "GatewayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetMonitorDataByNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMonitorDataByNameResponseParams struct {
	// <p>文件下载链接</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetMonitorDataByNameResponse struct {
	*tchttp.BaseResponse
	Response *GetMonitorDataByNameResponseParams `json:"Response"`
}

func (r *GetMonitorDataByNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMonitorDataByNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMultiFlowStatisticRequestParams struct {
	// <p>设备id列表，单次最多请求10个设备</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>统计流量类型（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>统计时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

type GetMultiFlowStatisticRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备id列表，单次最多请求10个设备</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>统计流量类型（1：上行流量，2：下行流量， 3: 上下行总和）</p>
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>统计时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

func (r *GetMultiFlowStatisticRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMultiFlowStatisticRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Type")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetMultiFlowStatisticRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetMultiFlowStatisticResponseParams struct {
	// <p>批量设备流量信息</p>
	FlowDetails []*FlowDetails `json:"FlowDetails,omitnil,omitempty" name:"FlowDetails"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetMultiFlowStatisticResponse struct {
	*tchttp.BaseResponse
	Response *GetMultiFlowStatisticResponseParams `json:"Response"`
}

func (r *GetMultiFlowStatisticResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetMultiFlowStatisticResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNetMonitorByNameRequestParams struct {
	// 设备名
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 统计指标（上行速率："TxRate":bit/s，下行速率："RxRate":bit/s，丢包："Loss":%，时延："RTT":ms）
	Metrics *string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 网关类型。0：公有云网关；1：自有网关。不传默认为0。
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

type GetNetMonitorByNameRequest struct {
	*tchttp.BaseRequest
	
	// 设备名
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 开始时间
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 结束时间
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 统计指标（上行速率："TxRate":bit/s，下行速率："RxRate":bit/s，丢包："Loss":%，时延："RTT":ms）
	Metrics *string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 网关类型。0：公有云网关；1：自有网关。不传默认为0。
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

func (r *GetNetMonitorByNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNetMonitorByNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Metrics")
	delete(f, "GatewayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetNetMonitorByNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNetMonitorByNameResponseParams struct {
	// 监控数据
	MonitorData []*MonitorData `json:"MonitorData,omitnil,omitempty" name:"MonitorData"`

	// 接入区域。取值范围：['MC','AP','EU','AM']
	// MC=中国大陆
	// AP=亚太
	// EU=欧洲
	// AM=美洲
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetNetMonitorByNameResponse struct {
	*tchttp.BaseResponse
	Response *GetNetMonitorByNameResponseParams `json:"Response"`
}

func (r *GetNetMonitorByNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNetMonitorByNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNetMonitorRequestParams struct {
	// <p>设备id</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>统计指标（上行速率：&quot;TxRate&quot;:bit/s，下行速率：&quot;RxRate&quot;:bit/s，丢包：&quot;Loss&quot;:%，时延：&quot;RTT&quot;:ms）</p>
	Metrics *string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

type GetNetMonitorRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备id</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>开始时间</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>结束时间</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>统计指标（上行速率：&quot;TxRate&quot;:bit/s，下行速率：&quot;RxRate&quot;:bit/s，丢包：&quot;Loss&quot;:%，时延：&quot;RTT&quot;:ms）</p>
	Metrics *string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`
}

func (r *GetNetMonitorRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNetMonitorRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Metrics")
	delete(f, "GatewayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetNetMonitorRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetNetMonitorResponseParams struct {
	// <p>监控数据</p>
	MonitorData []*MonitorData `json:"MonitorData,omitnil,omitempty" name:"MonitorData"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;]<br>MC=中国大陆<br>AP=亚太<br>EU=欧洲<br>AM=美洲</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetNetMonitorResponse struct {
	*tchttp.BaseResponse
	Response *GetNetMonitorResponseParams `json:"Response"`
}

func (r *GetNetMonitorResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetNetMonitorResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetPublicKeyRequestParams struct {

}

type GetPublicKeyRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetPublicKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetPublicKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetPublicKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetPublicKeyResponseParams struct {
	// 非对称公钥
	PublicKey *string `json:"PublicKey,omitnil,omitempty" name:"PublicKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetPublicKeyResponse struct {
	*tchttp.BaseResponse
	Response *GetPublicKeyResponseParams `json:"Response"`
}

func (r *GetPublicKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetPublicKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetStatisticDataByNameRequestParams struct {
	// <p>设备名。若不指定设备，可传&quot;-1&quot;</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>统计开始时间，单位：s</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>统计结束时间，单位：s</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备名列表，最多10个设备，下载多个设备流量时使用，此时DeviceName可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>设备分组ID，若不指定分组则不传，按分组下载数据时使用</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>应用ID，若不指定应用不填，按应用下载数据时使用</p>
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

type GetStatisticDataByNameRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备名。若不指定设备，可传&quot;-1&quot;</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>统计开始时间，单位：s</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>统计结束时间，单位：s</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备名列表，最多10个设备，下载多个设备流量时使用，此时DeviceName可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>设备分组ID，若不指定分组则不传，按分组下载数据时使用</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>应用ID，若不指定应用不填，按应用下载数据时使用</p>
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

func (r *GetStatisticDataByNameRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetStatisticDataByNameRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceName")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	delete(f, "DeviceList")
	delete(f, "GroupId")
	delete(f, "MpApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetStatisticDataByNameRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetStatisticDataByNameResponseParams struct {
	// <p>文件地址url</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetStatisticDataByNameResponse struct {
	*tchttp.BaseResponse
	Response *GetStatisticDataByNameResponseParams `json:"Response"`
}

func (r *GetStatisticDataByNameResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetStatisticDataByNameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetStatisticDataRequestParams struct {
	// <p>设备ID。若不指定设备，可传&quot;-1&quot;</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>统计开始时间，单位：s</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>统计结束时间，单位：s</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备ID列表，最多10个设备，下载多个设备流量和时使用，此时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>设备分组ID，可通过查询分组列表接口获取或在控制台分组页查看。若不指定分组则不传，按分组下载数据时使用</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type GetStatisticDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID。若不指定设备，可传&quot;-1&quot;</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>统计开始时间，单位：s</p>
	BeginTime *int64 `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>统计结束时间，单位：s</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>时间粒度</p><p>枚举值：</p><ul><li>1： 按小时统计</li><li>2： 按天统计</li><li>3： 按分钟统计</li><li>4： 按5分钟统计</li></ul>
	TimeGranularity *int64 `json:"TimeGranularity,omitnil,omitempty" name:"TimeGranularity"`

	// <p>接入区域。取值范围：[&#39;MC&#39;,&#39;AP&#39;,&#39;EU&#39;,&#39;AM&#39;] MC=中国大陆 AP=亚太 EU=欧洲 AM=美洲。不填代表全量区域。</p>
	AccessRegion *string `json:"AccessRegion,omitnil,omitempty" name:"AccessRegion"`

	// <p>网关类型。0：公有云网关；1：自有网关。不传默认为0。</p>
	GatewayType *int64 `json:"GatewayType,omitnil,omitempty" name:"GatewayType"`

	// <p>设备ID列表，最多10个设备，下载多个设备流量和时使用，此时DeviceId可传&quot;-1&quot;</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>设备分组ID，可通过查询分组列表接口获取或在控制台分组页查看。若不指定分组则不传，按分组下载数据时使用</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *GetStatisticDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetStatisticDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "TimeGranularity")
	delete(f, "AccessRegion")
	delete(f, "GatewayType")
	delete(f, "DeviceList")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetStatisticDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetStatisticDataResponseParams struct {
	// <p>文件地址url</p>
	FilePath *string `json:"FilePath,omitnil,omitempty" name:"FilePath"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetStatisticDataResponse struct {
	*tchttp.BaseResponse
	Response *GetStatisticDataResponseParams `json:"Response"`
}

func (r *GetStatisticDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetStatisticDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetVendorHardwareRequestParams struct {
	// 页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 页面数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 关键字
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 激活状态，
	// 空：全部；
	// 1:待激活；
	// 2:已激活；
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type GetVendorHardwareRequest struct {
	*tchttp.BaseRequest
	
	// 页码
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 页面数量
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 关键字
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 激活状态，
	// 空：全部；
	// 1:待激活；
	// 2:已激活；
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *GetVendorHardwareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVendorHardwareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Keyword")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetVendorHardwareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetVendorHardwareResponseParams struct {
	// 硬件信息列表
	VendorHardware []*VendorHardware `json:"VendorHardware,omitnil,omitempty" name:"VendorHardware"`

	// 设备总数
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 总页数
	TotalPage *int64 `json:"TotalPage,omitnil,omitempty" name:"TotalPage"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetVendorHardwareResponse struct {
	*tchttp.BaseResponse
	Response *GetVendorHardwareResponseParams `json:"Response"`
}

func (r *GetVendorHardwareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetVendorHardwareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GroupAddDeviceRequestParams struct {
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 待添加的设备列表
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

type GroupAddDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 待添加的设备列表
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

func (r *GroupAddDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GroupAddDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "DeviceList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GroupAddDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GroupAddDeviceResponseParams struct {
	// 分组中的设备数量
	DeviceNum *int64 `json:"DeviceNum,omitnil,omitempty" name:"DeviceNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GroupAddDeviceResponse struct {
	*tchttp.BaseResponse
	Response *GroupAddDeviceResponseParams `json:"Response"`
}

func (r *GroupAddDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GroupAddDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GroupDeleteDeviceRequestParams struct {
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 待删除的设备列表
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

type GroupDeleteDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 待删除的设备列表
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`
}

func (r *GroupDeleteDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GroupDeleteDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "DeviceList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GroupDeleteDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GroupDeleteDeviceResponseParams struct {
	// 分组中的设备数量
	DeviceNum *int64 `json:"DeviceNum,omitnil,omitempty" name:"DeviceNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GroupDeleteDeviceResponse struct {
	*tchttp.BaseResponse
	Response *GroupDeleteDeviceResponseParams `json:"Response"`
}

func (r *GroupDeleteDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GroupDeleteDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GroupInfo struct {
	// <p>分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>分组名</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>分组创建的时间，单位：ms</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>分组更新的时间，单位：ms</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>分组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>分组中的设备数量</p>
	DeviceNum *int64 `json:"DeviceNum,omitnil,omitempty" name:"DeviceNum"`

	// <p>分组是否已配置可接入集群。</p><p>枚举值：</p><ul><li>0： 未配置</li><li>1： 已配置</li></ul><p>「未配置」与「已配置为空」两种状态下 AllowedClusterIds 均为空列表，需以本字段区分</p>
	AccessClustersConfigured *uint64 `json:"AccessClustersConfigured,omitnil,omitempty" name:"AccessClustersConfigured"`

	// <p>分组配置的可接入自有网关集群 ID 列表；未配置或已配置为空均返回空列表</p>
	AllowedClusterIds []*string `json:"AllowedClusterIds,omitnil,omitempty" name:"AllowedClusterIds"`
}

type Hardware struct {
	// 硬件序列号
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// license计费模式：
	// 1，租户付费
	// 2，厂商月付费
	// 3，厂商永久授权
	LicenseChargingMode *int64 `json:"LicenseChargingMode,omitnil,omitempty" name:"LicenseChargingMode"`

	// 设备描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 硬件ID，入参无需传递
	HardwareId *string `json:"HardwareId,omitnil,omitempty" name:"HardwareId"`
}

type HardwareInfo struct {
	// <p>设备ID</p>
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// <p>设备名称</p>
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// <p>激活时间</p>
	ActiveTime *string `json:"ActiveTime,omitnil,omitempty" name:"ActiveTime"`

	// <p>最后在线时间</p>
	LastOnlineTime *string `json:"LastOnlineTime,omitnil,omitempty" name:"LastOnlineTime"`

	// <p>备注</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>厂商备注</p>
	VendorDescription *string `json:"VendorDescription,omitnil,omitempty" name:"VendorDescription"`

	// <p>license计费模式： 1，租户月付费 2，厂商月付费 3，license永久授权<br>注：后续将废弃此参数，新接入请使用LicensePayMode和Payer</p>
	LicenseChargingMode *int64 `json:"LicenseChargingMode,omitnil,omitempty" name:"LicenseChargingMode"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>硬件序列号</p>
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// <p>license授权有效期<br>0：月度授权<br>1：永久授权</p>
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// <p>付费方<br>0：客户付费<br>1：厂商付费</p>
	Payer *int64 `json:"Payer,omitnil,omitempty" name:"Payer"`

	// <p>设备分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>设备分组名称</p>
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// <p>设备无流量包处理方式，0: 按量付费，1: 截断加速</p>
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`

	// <p>厂商设备ID</p>
	HardwareId *string `json:"HardwareId,omitnil,omitempty" name:"HardwareId"`

	// <p>接入环境</p><p>枚举值：</p><ul><li>0： 公有云网关</li><li>1： 自有网关</li></ul>
	AccessScope *uint64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`

	// <p>生效的可接入自有网关集群 ID 列表</p>
	AllowedClusterIds []*string `json:"AllowedClusterIds,omitnil,omitempty" name:"AllowedClusterIds"`

	// <p>可接入集群配置来源</p>
	AccessClustersSource *string `json:"AccessClustersSource,omitnil,omitempty" name:"AccessClustersSource"`

	// <p>可接入网关地域</p>
	AllowedRegions []*string `json:"AllowedRegions,omitnil,omitempty" name:"AllowedRegions"`
}

type L3ConnInfo struct {
	// 互通规则ID
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// 互通设备ID
	DeviceId1 *string `json:"DeviceId1,omitnil,omitempty" name:"DeviceId1"`

	// 互通规则CIDR
	Cidr1 *string `json:"Cidr1,omitnil,omitempty" name:"Cidr1"`

	// 互通设备ID
	DeviceId2 *string `json:"DeviceId2,omitnil,omitempty" name:"DeviceId2"`

	// 互通规则CIDR
	Cidr2 *string `json:"Cidr2,omitnil,omitempty" name:"Cidr2"`

	// 互通规则启用状态
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 互通规则描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

// Predefined struct for user
type ModifyDeviceAccessRegionsRequestParams struct {
	// <p>设备ID</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>接入地域</p>
	AllowedRegions []*string `json:"AllowedRegions,omitnil,omitempty" name:"AllowedRegions"`
}

type ModifyDeviceAccessRegionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>接入地域</p>
	AllowedRegions []*string `json:"AllowedRegions,omitnil,omitempty" name:"AllowedRegions"`
}

func (r *ModifyDeviceAccessRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceAccessRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	delete(f, "AllowedRegions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeviceAccessRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceAccessRegionsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeviceAccessRegionsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeviceAccessRegionsResponseParams `json:"Response"`
}

func (r *ModifyDeviceAccessRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceAccessRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceAccessScopeRequestParams struct {
	// <p>设备ID</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>接入网关类型</p><p>枚举值：</p><ul><li>0： 公有云网关</li><li>1： 客户私有网关</li></ul><p>默认值：0</p><p>如果不传，则默认修改为接入公有云网关。</p>
	AccessScope *uint64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

type ModifyDeviceAccessScopeRequest struct {
	*tchttp.BaseRequest
	
	// <p>设备ID</p>
	DeviceIds []*string `json:"DeviceIds,omitnil,omitempty" name:"DeviceIds"`

	// <p>接入网关类型</p><p>枚举值：</p><ul><li>0： 公有云网关</li><li>1： 客户私有网关</li></ul><p>默认值：0</p><p>如果不传，则默认修改为接入公有云网关。</p>
	AccessScope *uint64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

func (r *ModifyDeviceAccessScopeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceAccessScopeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceIds")
	delete(f, "AccessScope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDeviceAccessScopeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDeviceAccessScopeResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDeviceAccessScopeResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDeviceAccessScopeResponseParams `json:"Response"`
}

func (r *ModifyDeviceAccessScopeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDeviceAccessScopeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPackageRenewFlagRequestParams struct {
	// <p>流量包的唯一资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>自动续费标识。true代表自动续费，false代表不自动续费</p>
	RenewFlag *bool `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type ModifyPackageRenewFlagRequest struct {
	*tchttp.BaseRequest
	
	// <p>流量包的唯一资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>自动续费标识。true代表自动续费，false代表不自动续费</p>
	RenewFlag *bool `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

func (r *ModifyPackageRenewFlagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPackageRenewFlagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ResourceId")
	delete(f, "RenewFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPackageRenewFlagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPackageRenewFlagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPackageRenewFlagResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPackageRenewFlagResponseParams `json:"Response"`
}

func (r *ModifyPackageRenewFlagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPackageRenewFlagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MonitorData struct {
	// 时间点：s
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 业务指标（bps/ms/%）
	BusinessMetrics *float64 `json:"BusinessMetrics,omitnil,omitempty" name:"BusinessMetrics"`

	// 网卡状态信息
	SlotNetInfo []*SlotNetInfo `json:"SlotNetInfo,omitnil,omitempty" name:"SlotNetInfo"`
}

type NetDetails struct {
	// 流量值（byte）
	Current *float64 `json:"Current,omitnil,omitempty" name:"Current"`

	// 时间点，单位：s
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`
}

// Predefined struct for user
type OrderFlowPackageRequestParams struct {
	// <p>流量包规格类型。可取值如下：<br>DEVICE_1_FLOW_20G、DEVICE_2_FLOW_50G、<br>DEVICE_3_FLOW_100G、<br>DEVICE_5_FLOW_500G，分别代表20G、50G、100G、500G档位的流量包。<br>档位也影响流量包可绑定的设备数量上限：<br>20G：最多绑定1个设备<br>50G：最多绑定2个设备<br>100G：最多绑定3个设备<br>500G：最多绑定5个设备</p>
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// <p>流量包绑定的设备ID列表。捆绑设备个数上限取决于包的规格档位：<br>20G：最多绑定1个设备<br>50G：最多绑定2个设备<br>100G：最多绑定3个设备<br>500G：最多绑定5个设备</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>是否自动续费，该选项和流量截断冲突，只能开启一个</p>
	AutoRenewFlag *bool `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>区域标识，0：中国境内，1：中国境外</p>
	PackageRegion *int64 `json:"PackageRegion,omitnil,omitempty" name:"PackageRegion"`

	// <p>是否开启流量截断功能，该选项和自动续费冲突</p>
	FlowTruncFlag *bool `json:"FlowTruncFlag,omitnil,omitempty" name:"FlowTruncFlag"`

	// <p>是否自动选择代金券，默认false。<br>有多张券时的选择策略：按照可支付订单全部金额的券，先到期的券，可抵扣金额最大的券，余额最小的券，现金券 这个优先级进行扣券，且最多只抵扣一张券。</p>
	AutoVoucher *bool `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// <p>指定代金券ID。自动选择代金券时此参数无效。目前只允许传入一张代金券。<br>注：若指定的代金券不符合订单抵扣条件，则正常支付，不扣券</p>
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`
}

type OrderFlowPackageRequest struct {
	*tchttp.BaseRequest
	
	// <p>流量包规格类型。可取值如下：<br>DEVICE_1_FLOW_20G、DEVICE_2_FLOW_50G、<br>DEVICE_3_FLOW_100G、<br>DEVICE_5_FLOW_500G，分别代表20G、50G、100G、500G档位的流量包。<br>档位也影响流量包可绑定的设备数量上限：<br>20G：最多绑定1个设备<br>50G：最多绑定2个设备<br>100G：最多绑定3个设备<br>500G：最多绑定5个设备</p>
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// <p>流量包绑定的设备ID列表。捆绑设备个数上限取决于包的规格档位：<br>20G：最多绑定1个设备<br>50G：最多绑定2个设备<br>100G：最多绑定3个设备<br>500G：最多绑定5个设备</p>
	DeviceList []*string `json:"DeviceList,omitnil,omitempty" name:"DeviceList"`

	// <p>是否自动续费，该选项和流量截断冲突，只能开启一个</p>
	AutoRenewFlag *bool `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>区域标识，0：中国境内，1：中国境外</p>
	PackageRegion *int64 `json:"PackageRegion,omitnil,omitempty" name:"PackageRegion"`

	// <p>是否开启流量截断功能，该选项和自动续费冲突</p>
	FlowTruncFlag *bool `json:"FlowTruncFlag,omitnil,omitempty" name:"FlowTruncFlag"`

	// <p>是否自动选择代金券，默认false。<br>有多张券时的选择策略：按照可支付订单全部金额的券，先到期的券，可抵扣金额最大的券，余额最小的券，现金券 这个优先级进行扣券，且最多只抵扣一张券。</p>
	AutoVoucher *bool `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// <p>指定代金券ID。自动选择代金券时此参数无效。目前只允许传入一张代金券。<br>注：若指定的代金券不符合订单抵扣条件，则正常支付，不扣券</p>
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`
}

func (r *OrderFlowPackageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OrderFlowPackageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PackageType")
	delete(f, "DeviceList")
	delete(f, "AutoRenewFlag")
	delete(f, "PackageRegion")
	delete(f, "FlowTruncFlag")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OrderFlowPackageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OrderFlowPackageResponseParams struct {
	// <p>流量包的唯一资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OrderFlowPackageResponse struct {
	*tchttp.BaseResponse
	Response *OrderFlowPackageResponseParams `json:"Response"`
}

func (r *OrderFlowPackageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OrderFlowPackageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OrderInfo struct {
	// 父账号uin
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 项目id
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 用量类型
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// 订单编号唯一标识符
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 上报月份，默认当前月
	ReportMonth *string `json:"ReportMonth,omitnil,omitempty" name:"ReportMonth"`

	// 数据更新时间
	Updated *string `json:"Updated,omitnil,omitempty" name:"Updated"`
}

// Predefined struct for user
type OrderPerLicenseRequestParams struct {
	// 购买永久授权License的设备ID，如果是厂商未激活设备采用HardwareId
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备类型，0: SDK，1: CPE，作为用户创建或激活设备时传0，作为厂商创建待激活设备时传1
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 购买失败后是否回滚（删除）设备，默认false，如果设备绑定了生效中的流量包则不能回滚。
	RollBack *bool `json:"RollBack,omitnil,omitempty" name:"RollBack"`

	// 是否自动选择代金券，默认false。
	// 有多张券时的选择策略：按照可支付订单全部金额的券，先到期的券，可抵扣金额最大的券，余额最小的券，现金券 这个优先级进行扣券，且最多只抵扣一张券。
	AutoVoucher *bool `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 指定代金券ID。自动选择代金券时此参数无效。目前只允许传入一张代金券。
	// 注：若指定的代金券不符合订单抵扣条件，则正常支付，不扣券
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`
}

type OrderPerLicenseRequest struct {
	*tchttp.BaseRequest
	
	// 购买永久授权License的设备ID，如果是厂商未激活设备采用HardwareId
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备类型，0: SDK，1: CPE，作为用户创建或激活设备时传0，作为厂商创建待激活设备时传1
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 购买失败后是否回滚（删除）设备，默认false，如果设备绑定了生效中的流量包则不能回滚。
	RollBack *bool `json:"RollBack,omitnil,omitempty" name:"RollBack"`

	// 是否自动选择代金券，默认false。
	// 有多张券时的选择策略：按照可支付订单全部金额的券，先到期的券，可抵扣金额最大的券，余额最小的券，现金券 这个优先级进行扣券，且最多只抵扣一张券。
	AutoVoucher *bool `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 指定代金券ID。自动选择代金券时此参数无效。目前只允许传入一张代金券。
	// 注：若指定的代金券不符合订单抵扣条件，则正常支付，不扣券
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`
}

func (r *OrderPerLicenseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OrderPerLicenseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "Type")
	delete(f, "RollBack")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OrderPerLicenseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OrderPerLicenseResponseParams struct {
	// 一次性授权License的资源ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OrderPerLicenseResponse struct {
	*tchttp.BaseResponse
	Response *OrderPerLicenseResponseParams `json:"Response"`
}

func (r *OrderPerLicenseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OrderPerLicenseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RegionInfo struct {
	// <p>地域 ID。</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>地域名称。</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>地域英文缩写。</p>
	RegionAbbr *string `json:"RegionAbbr,omitnil,omitempty" name:"RegionAbbr"`
}

// Predefined struct for user
type ReportOrderRequestParams struct {
	// <p>订单编号唯一标识符</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>项目id</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>用量类型</p>
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// <p>上报月份，默认当前月</p>
	ReportMonth *string `json:"ReportMonth,omitnil,omitempty" name:"ReportMonth"`
}

type ReportOrderRequest struct {
	*tchttp.BaseRequest
	
	// <p>订单编号唯一标识符</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>项目id</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>用量类型</p>
	PackageType *string `json:"PackageType,omitnil,omitempty" name:"PackageType"`

	// <p>上报月份，默认当前月</p>
	ReportMonth *string `json:"ReportMonth,omitnil,omitempty" name:"ReportMonth"`
}

func (r *ReportOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrderId")
	delete(f, "ProjectId")
	delete(f, "PackageType")
	delete(f, "ReportMonth")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReportOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReportOrderResponseParams struct {
	// <p>订单信息</p>
	OrderInfo *OrderInfo `json:"OrderInfo,omitnil,omitempty" name:"OrderInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReportOrderResponse struct {
	*tchttp.BaseResponse
	Response *ReportOrderResponseParams `json:"Response"`
}

func (r *ReportOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReportOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetNotifyUrlRequestParams struct {
	// <p>告警通知回调url</p>
	NotifyUrl *string `json:"NotifyUrl,omitnil,omitempty" name:"NotifyUrl"`

	// <p>告警通知回调key</p>
	CallbackKey *string `json:"CallbackKey,omitnil,omitempty" name:"CallbackKey"`

	// <p>流量包的告警阈值，设置阈值时则Url和Key不能为空</p><p>单位：%</p>
	AlarmValue *int64 `json:"AlarmValue,omitnil,omitempty" name:"AlarmValue"`
}

type SetNotifyUrlRequest struct {
	*tchttp.BaseRequest
	
	// <p>告警通知回调url</p>
	NotifyUrl *string `json:"NotifyUrl,omitnil,omitempty" name:"NotifyUrl"`

	// <p>告警通知回调key</p>
	CallbackKey *string `json:"CallbackKey,omitnil,omitempty" name:"CallbackKey"`

	// <p>流量包的告警阈值，设置阈值时则Url和Key不能为空</p><p>单位：%</p>
	AlarmValue *int64 `json:"AlarmValue,omitnil,omitempty" name:"AlarmValue"`
}

func (r *SetNotifyUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetNotifyUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "NotifyUrl")
	delete(f, "CallbackKey")
	delete(f, "AlarmValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SetNotifyUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetNotifyUrlResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SetNotifyUrlResponse struct {
	*tchttp.BaseResponse
	Response *SetNotifyUrlResponseParams `json:"Response"`
}

func (r *SetNotifyUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetNotifyUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SlotNetInfo struct {
	// <p>网卡名</p>
	NetInfoName *string `json:"NetInfoName,omitnil,omitempty" name:"NetInfoName"`

	// <p>公网IP</p>
	PublicIP *string `json:"PublicIP,omitnil,omitempty" name:"PublicIP"`

	// <p>指标数据</p>
	Current *float64 `json:"Current,omitnil,omitempty" name:"Current"`
}

// Predefined struct for user
type UpdateApplicationInfoRequestParams struct {
	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`

	// 新建应用的应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 新建设备的备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

type UpdateApplicationInfoRequest struct {
	*tchttp.BaseRequest
	
	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`

	// 新建应用的应用名
	MpApplicationName *string `json:"MpApplicationName,omitnil,omitempty" name:"MpApplicationName"`

	// 新建设备的备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 接入环境。0：公有云网关；1：自有网关；2：公有云网关和自有网关。不填默认公有云网关。 具体含义： 公有云网关：即该设备只能接入公有云网关（就近接入） 自有网关：即该设备只能接入已经注册上线的自有网关（就近接入或固定ip接入） 公有云网关和自有网关：即该设备同时可以接入公有云网关和已经注册上线的自有网关（就近接入或固定ip接入）
	AccessScope *int64 `json:"AccessScope,omitnil,omitempty" name:"AccessScope"`
}

func (r *UpdateApplicationInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateApplicationInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MpApplicationId")
	delete(f, "MpApplicationName")
	delete(f, "Remark")
	delete(f, "AccessScope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateApplicationInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateApplicationInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateApplicationInfoResponse struct {
	*tchttp.BaseResponse
	Response *UpdateApplicationInfoResponseParams `json:"Response"`
}

func (r *UpdateApplicationInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateApplicationInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateApplicationKeyRequestParams struct {
	// 应用的base64密钥字符串
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

type UpdateApplicationKeyRequest struct {
	*tchttp.BaseRequest
	
	// 应用的base64密钥字符串
	MpApplicationKey *string `json:"MpApplicationKey,omitnil,omitempty" name:"MpApplicationKey"`

	// 应用ID
	MpApplicationId *string `json:"MpApplicationId,omitnil,omitempty" name:"MpApplicationId"`
}

func (r *UpdateApplicationKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateApplicationKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MpApplicationKey")
	delete(f, "MpApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateApplicationKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateApplicationKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateApplicationKeyResponse struct {
	*tchttp.BaseResponse
	Response *UpdateApplicationKeyResponseParams `json:"Response"`
}

func (r *UpdateApplicationKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateApplicationKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCustomerGatewayClusterRequestParams struct {
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>公网访问 IP。最大 64 字符，需为合法的 IPv4 或 IPv6 地址。</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`
}

type UpdateCustomerGatewayClusterRequest struct {
	*tchttp.BaseRequest
	
	// <p>集群 ID。可通过 GetCustomerGatewayClusterList 接口获取。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>公网访问 IP。最大 64 字符，需为合法的 IPv4 或 IPv6 地址。</p>
	PublicIp *string `json:"PublicIp,omitnil,omitempty" name:"PublicIp"`
}

func (r *UpdateCustomerGatewayClusterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCustomerGatewayClusterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClusterId")
	delete(f, "PublicIp")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCustomerGatewayClusterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCustomerGatewayClusterResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCustomerGatewayClusterResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCustomerGatewayClusterResponseParams `json:"Response"`
}

func (r *UpdateCustomerGatewayClusterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCustomerGatewayClusterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDeviceRequestParams struct {
	// 设备id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 更新设备网络信息
	UpdateNetInfo []*UpdateNetInfo `json:"UpdateNetInfo,omitnil,omitempty" name:"UpdateNetInfo"`

	// 设备无流量包处理方式，0: 按量付费，1: 截断加速
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`
}

type UpdateDeviceRequest struct {
	*tchttp.BaseRequest
	
	// 设备id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// 设备名称
	DeviceName *string `json:"DeviceName,omitnil,omitempty" name:"DeviceName"`

	// 设备备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 更新设备网络信息
	UpdateNetInfo []*UpdateNetInfo `json:"UpdateNetInfo,omitnil,omitempty" name:"UpdateNetInfo"`

	// 设备无流量包处理方式，0: 按量付费，1: 截断加速
	FlowTrunc *int64 `json:"FlowTrunc,omitnil,omitempty" name:"FlowTrunc"`
}

func (r *UpdateDeviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DeviceId")
	delete(f, "DeviceName")
	delete(f, "Remark")
	delete(f, "UpdateNetInfo")
	delete(f, "FlowTrunc")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDeviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDeviceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDeviceResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDeviceResponseParams `json:"Response"`
}

func (r *UpdateDeviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDeviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateGroupRequestParams struct {
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateGroupRequest struct {
	*tchttp.BaseRequest
	
	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GroupId")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateGroupResponse struct {
	*tchttp.BaseResponse
	Response *UpdateGroupResponseParams `json:"Response"`
}

func (r *UpdateGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateHardwareRequestParams struct {
	// 硬件ID
	HardwareId *string `json:"HardwareId,omitnil,omitempty" name:"HardwareId"`

	// 硬件序列号
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// 设备备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateHardwareRequest struct {
	*tchttp.BaseRequest
	
	// 硬件ID
	HardwareId *string `json:"HardwareId,omitnil,omitempty" name:"HardwareId"`

	// 硬件序列号
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// 设备备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateHardwareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateHardwareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "HardwareId")
	delete(f, "SN")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateHardwareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateHardwareResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateHardwareResponse struct {
	*tchttp.BaseResponse
	Response *UpdateHardwareResponseParams `json:"Response"`
}

func (r *UpdateHardwareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateHardwareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3CidrRequestParams struct {
	// <p>互通规则ID</p>
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// <p>互通规则CIDR</p>
	Cidr1 *string `json:"Cidr1,omitnil,omitempty" name:"Cidr1"`

	// <p>互通设备ID</p>
	DeviceId1 *string `json:"DeviceId1,omitnil,omitempty" name:"DeviceId1"`

	// <p>互通设备ID</p>
	DeviceId2 *string `json:"DeviceId2,omitnil,omitempty" name:"DeviceId2"`

	// <p>互通规则CIDR</p>
	Cidr2 *string `json:"Cidr2,omitnil,omitempty" name:"Cidr2"`
}

type UpdateL3CidrRequest struct {
	*tchttp.BaseRequest
	
	// <p>互通规则ID</p>
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// <p>互通规则CIDR</p>
	Cidr1 *string `json:"Cidr1,omitnil,omitempty" name:"Cidr1"`

	// <p>互通设备ID</p>
	DeviceId1 *string `json:"DeviceId1,omitnil,omitempty" name:"DeviceId1"`

	// <p>互通设备ID</p>
	DeviceId2 *string `json:"DeviceId2,omitnil,omitempty" name:"DeviceId2"`

	// <p>互通规则CIDR</p>
	Cidr2 *string `json:"Cidr2,omitnil,omitempty" name:"Cidr2"`
}

func (r *UpdateL3CidrRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3CidrRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "L3ConnId")
	delete(f, "Cidr1")
	delete(f, "DeviceId1")
	delete(f, "DeviceId2")
	delete(f, "Cidr2")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateL3CidrRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3CidrResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateL3CidrResponse struct {
	*tchttp.BaseResponse
	Response *UpdateL3CidrResponseParams `json:"Response"`
}

func (r *UpdateL3CidrResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3CidrResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3ConnRequestParams struct {
	// 互通规则ID
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// 互通规则备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateL3ConnRequest struct {
	*tchttp.BaseRequest
	
	// 互通规则ID
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// 互通规则备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateL3ConnRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3ConnRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "L3ConnId")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateL3ConnRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3ConnResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateL3ConnResponse struct {
	*tchttp.BaseResponse
	Response *UpdateL3ConnResponseParams `json:"Response"`
}

func (r *UpdateL3ConnResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3ConnResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3SwitchRequestParams struct {
	// <p>互通规则ID</p>
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// <p>互通规则开关</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

type UpdateL3SwitchRequest struct {
	*tchttp.BaseRequest
	
	// <p>互通规则ID</p>
	L3ConnId *string `json:"L3ConnId,omitnil,omitempty" name:"L3ConnId"`

	// <p>互通规则开关</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`
}

func (r *UpdateL3SwitchRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3SwitchRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "L3ConnId")
	delete(f, "Enable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateL3SwitchRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateL3SwitchResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateL3SwitchResponse struct {
	*tchttp.BaseResponse
	Response *UpdateL3SwitchResponseParams `json:"Response"`
}

func (r *UpdateL3SwitchResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateL3SwitchResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateNetInfo struct {
	// 网络类型：
	// 0:数据
	// 1:Wi-Fi
	Type *int64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 启用/禁用
	DataEnable *bool `json:"DataEnable,omitnil,omitempty" name:"DataEnable"`

	// 上行限速：bit
	UploadLimit *uint64 `json:"UploadLimit,omitnil,omitempty" name:"UploadLimit"`

	// 下行限速：bit
	DownloadLimit *uint64 `json:"DownloadLimit,omitnil,omitempty" name:"DownloadLimit"`

	// 网卡名
	NetInfoName *string `json:"NetInfoName,omitnil,omitempty" name:"NetInfoName"`
}

type VendorHardware struct {
	// 硬件id
	HardwareId *string `json:"HardwareId,omitnil,omitempty" name:"HardwareId"`

	// 硬件序列号
	SN *string `json:"SN,omitnil,omitempty" name:"SN"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 激活状态， 空：全部； 1:待激活； 2:已激活
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 激活时间
	ActiveTime *string `json:"ActiveTime,omitnil,omitempty" name:"ActiveTime"`

	// 厂商备注
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 设备id
	DeviceId *string `json:"DeviceId,omitnil,omitempty" name:"DeviceId"`

	// license计费模式： 1，租户月付费 2，厂商月付费 3，license永久授权
	// 注：设备为租户付费且未激活（未选择月付还是永久付费）时，此参数返回1，仅代表租户付费。后续将废弃此参数，新接入请使用LicensePayMode和Payer
	LicenseChargingMode *int64 `json:"LicenseChargingMode,omitnil,omitempty" name:"LicenseChargingMode"`

	// 最后在线时间
	LastOnlineTime *string `json:"LastOnlineTime,omitnil,omitempty" name:"LastOnlineTime"`

	// license授权有效期
	// 0：月度授权
	// 1：永久授权
	// -1：未知
	LicensePayMode *int64 `json:"LicensePayMode,omitnil,omitempty" name:"LicensePayMode"`

	// 付费方
	// 0：客户付费
	// 1：厂商付费
	Payer *int64 `json:"Payer,omitnil,omitempty" name:"Payer"`
}