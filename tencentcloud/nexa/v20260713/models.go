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

package v20260713

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AccountInfo struct {
	// <p>账号名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>可登录主机，% 表示不限制来源</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>账号状态。取值：normal-正常、locked-已锁定（锁定后禁止登录，账号保留）</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type AiEngineSpec struct {
	// <p>是否开通 AI 计算引擎。开通作为创建流程的阻塞子步骤，实例需等 AI 引擎就绪后才置为 running，开通失败实例进入 blocked。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>AI 计算引擎使用的安全组ID列表，元素格式为 sg- 加 1-40 位字母或数字，最多 5 个，重复项自动去重；不传时使用平台默认配置。格式非法或超过 5 个返回 InvalidParameterValue.SecurityGroupIds。</p>
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitnil,omitempty" name:"SecurityGroupIds"`
}

type AnalysisSpec struct {
	// <p>是否启用分析引擎。注意：创建流程按 Analysis 结构是否存在判断，传入本结构即启用，本字段当前不参与判断。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>分析引擎数据面组件的 CPU 核数，单位：核。必填，须为大于 0 的整数，且与 Memory 组合命中 DescribeSpecs（Engine=Analysis）返回的档位，否则返回 InvalidParameterValue.Spec。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>分析引擎数据面组件的内存大小，单位：GB。必填，须为大于 0 的整数，且与 Cpu 组合命中售卖档位。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>分析引擎数据面组件的节点数，单位：个，最小 1。analysiscatalog 管控组件的副本数由实例的 DeployMode 决定（高可用版 3、单节点版 1）。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>分析引擎数据面组件的磁盘容量，单位：GB；不传时使用默认值 20GB。仅作用于分析引擎数据面，管控组件使用默认磁盘。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>Analysis 数据面组件的存储类型，取值须在该引擎 DescribeSpecs（Engine=Analysis）返回的 DiskTypes 内，常见 CLOUD_PREMIUM、CLOUD_SSD、CLOUD_HSSD、LOCAL_SSD。不传默认 CLOUD_SSD，不会沿用实例顶层 DiskType</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>是否开启 TDE 透明数据加密，默认 false，开启后实例生命周期内不可关闭（内核约束）。仅启用分析引擎时可开启：开启时校验 CAM 服务角色授权，未授权返回 AuthFailure.TDEKmsRole；并在客户账号下幂等创建 KMS CMK，失败返回 FailedOperation.TDECreateKey；TDE 地域未配置时返回 UnsupportedOperation.TDEVersion。</p>
	EnableEncryption *bool `json:"EnableEncryption,omitnil,omitempty" name:"EnableEncryption"`
}

type ConnectionEndpoint struct {
	// <p>连接方式英文标识，如 MySQL、ArrowFlightSQL、LanceDB、IcebergREST、OpenSearch、SearchDashboard</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>连接方式标题（控制台条目名称），如 MySQL 协议、Arrow Flight SQL</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>连接方式说明文案，描述该接入方式适用的场景</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>连接地址，格式为 {VIP}:{端口}，如 10.0.15.25:3306。未开启（closed）或开启中（opening）时为空字符串</p>
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>开通状态。取值：closed-未开启、opening-开启中（已提交开通，云巢尚未完成绑定）、opened-已开启</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>开通状态中文描述，与 Status 对应：未开启 / 开启中 / 已开启</p>
	StatusDesc *string `json:"StatusDesc,omitnil,omitempty" name:"StatusDesc"`
}

// Predefined struct for user
type CreateInstanceAccountRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名，长度 1-32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>账号密码，长度 8-64 个字符。复杂度不做前置校验，由引擎的密码策略决定，不合规时返回 FailedOperation.DownstreamError</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可登录主机，默认 %（不限制来源）。传具体主机时仅该主机可登录</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

type CreateInstanceAccountRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名，长度 1-32 个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>账号密码，长度 8-64 个字符。复杂度不做前置校验，由引擎的密码策略决定，不合规时返回 FailedOperation.DownstreamError</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可登录主机，默认 %（不限制来源）。传具体主机时仅该主机可登录</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

func (r *CreateInstanceAccountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceAccountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "Password")
	delete(f, "Host")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstanceAccountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceAccountResponseParams struct {
	// <p>账号ID，格式为 {账号名}@{主机}，如 app_user@%</p>
	AccountId *string `json:"AccountId,omitnil,omitempty" name:"AccountId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstanceAccountResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstanceAccountResponseParams `json:"Response"`
}

func (r *CreateInstanceAccountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstancesRequestParams struct {
	// <p>实例所属私有网络ID，如 vpc-qiw9x3c7。必填，须为 Region 下已存在的私有网络，且与 SubnetId 同属一个 VPC。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>实例所属子网ID，如 subnet-fqjveegs。必填，须属于 VpcId 指定的私有网络，且其可用区覆盖 Zone 或 Zones 中的可用区。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>实例数据库引擎（Nexa runtime 组件）的 CPU 核数，单位：核。必填，须为大于 0 的整数；与 Memory 的组合必须是 DescribeSpecs（Engine=Nexa）返回的售卖档位之一，否则返回 InvalidParameterValue.Spec。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>实例数据库引擎的内存大小，单位：GB。必填，须为大于 0 的整数；与 Cpu 的组合必须是 DescribeSpecs（Engine=Nexa）返回的售卖档位之一，否则返回 InvalidParameterValue.Spec。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>实例数据库引擎的磁盘容量，单位：GB。必填，须为大于 0 的整数，并落在该档位的磁盘上下限（DescribeSpecs 返回的 DiskMin～DiskMax）之间。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>实例数据库引擎的磁盘类型。必填，取值：CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘、LOCAL_SSD-本地SSD盘，传入其他值返回 InvalidParameterValue。注意：DescribeSaleInfo 返回的 DiskTypes 可能包含 CLOUD_PREMIUM，本接口当前不接受该盘型</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>实例名称，长度 0-64 个字符。不传或传空字符串时，默认取本次生成的实例ID（tdsqlnexa- 开头）。</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>主可用区，如 ap-guangzhou-7。与 Zones 至少传一个，两者同时传入时以 Zones 为准；须为 Region 下已开放售卖的可用区（见 DescribeSaleInfo），否则返回 InvalidParameterValue.Zone。</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>可用区列表，1-3 个元素，元素不可重复，须与 Region 同地域。首元素为主可用区，各组件的多副本按顺序轮询均分到这些可用区。与 Zone 至少传一个，同时传入时以本字段为准；超过 3 个或含重复值返回 InvalidParameterValue.Zone。高可用版（DeployMode=HighAvailability）建议传入多个可用区以获得跨可用区容灾。</p>
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// <p>Nexa 数据面（runtime）节点数，单位：个，默认 1，最小 1。管控组件 catalog 的副本数由 DeployMode 决定（高可用版 3、单节点版 1），不取本字段。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>实例 root 账号密码，长度 8-64 位，须同时包含大写字母、小写字母、数字和特殊字符（如 !@#&*_+-）；不能包含空白字符，也不能包含 % $ = 三个字符（连接串与格式串场景会被转义或截断）。不传时由系统随机生成并加密保存。不符合规则返回 InvalidParameterValue.AdminPassword。</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>创建数量，默认 1，取值 1-100（超出范围按参数校验失败返回 InvalidParameterValue）。注意：当前实现只按第一个实例创建记录并启动创建流程，返回值中其余实例ID不会被真正创建，请固定传 1。</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>服务端口，当前版本不生效：端口由创建流程固定分配（MySQL 协议业务端口为 3306），本字段不参与创建。</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>内核版本号，如 1.2507.1.0，可通过 DescribeVersions 查询可选版本。不传时自动选取该产品最新启用的版本；传入的版本不存在或未启用时返回 InvalidParameterValue.KernelVersion。</p>
	KernelVersion *string `json:"KernelVersion,omitnil,omitempty" name:"KernelVersion"`

	// <p>可用性配置，取值：HighAvailability-高可用版（管控组件 3 副本）、SingleNode-单节点版（管控组件 1 副本）。不传默认 SingleNode，传入其他值返回 InvalidParameterValue。</p>
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>是否启用 Nexa 数据面引擎（AS 组件），不传默认 true。为 false 时不创建 Nexa 引擎及其管控组件，此时 Cpu、Memory 也不再用于匹配 Nexa 售卖规格。</p>
	EnableNexa *bool `json:"EnableNexa,omitnil,omitempty" name:"EnableNexa"`

	// <p>搜索引擎规格，不传则不启用。传入后按 SearchSpec 创建 searchmaster、search 组件，可选 SearchDashboard；Cpu 与 Memory 须命中 DescribeSpecs（Engine=Search）返回的档位。</p>
	Search *SearchSpec `json:"Search,omitnil,omitempty" name:"Search"`

	// <p>分析引擎规格，不传则不启用。传入后创建 analysiscatalog 与 sqle 组件；TDE 透明数据加密开关在本结构的 EnableEncryption 中。</p>
	Analysis *AnalysisSpec `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>宽表引擎规格，不传则不启用。启用时由 Nexa 代持创建外部 TDSQL-B 集群（用户不感知该集群），规格与盘型按上游档位目录校验，NodeCount 须与 DeployMode 匹配，不合法返回 InvalidParameterValue.Spec。</p>
	WideTable *WideTableSpec `json:"WideTable,omitnil,omitempty" name:"WideTable"`

	// <p>NTS 传输服务规格，不传则不启用。ntsmaster 固定 2 节点，NodeCount 作为 nts 组件的节点数，Cpu 与 Memory 由两个组件共用。</p>
	NTS *NTSSpec `json:"NTS,omitnil,omitempty" name:"NTS"`

	// <p>是否启用 GooseFS 缓存加速，默认 false。创建时据此从 COS 资源池分配桶：启用时只匹配已配置 GooseFS 的桶，未启用时只匹配未配置 GooseFS 的桶。</p>
	EnableGooseFS *bool `json:"EnableGooseFS,omitnil,omitempty" name:"EnableGooseFS"`

	// <p>AI 计算引擎（MCE Ray 算力底座）购买选项，不传则不开通。开通作为创建流程的阻塞子步骤，实例需等 AI 引擎就绪后才置为 running，开通失败实例进入 blocked。</p>
	AiEngine *AiEngineSpec `json:"AiEngine,omitnil,omitempty" name:"AiEngine"`
}

type CreateInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例所属私有网络ID，如 vpc-qiw9x3c7。必填，须为 Region 下已存在的私有网络，且与 SubnetId 同属一个 VPC。</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>实例所属子网ID，如 subnet-fqjveegs。必填，须属于 VpcId 指定的私有网络，且其可用区覆盖 Zone 或 Zones 中的可用区。</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>实例数据库引擎（Nexa runtime 组件）的 CPU 核数，单位：核。必填，须为大于 0 的整数；与 Memory 的组合必须是 DescribeSpecs（Engine=Nexa）返回的售卖档位之一，否则返回 InvalidParameterValue.Spec。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>实例数据库引擎的内存大小，单位：GB。必填，须为大于 0 的整数；与 Cpu 的组合必须是 DescribeSpecs（Engine=Nexa）返回的售卖档位之一，否则返回 InvalidParameterValue.Spec。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>实例数据库引擎的磁盘容量，单位：GB。必填，须为大于 0 的整数，并落在该档位的磁盘上下限（DescribeSpecs 返回的 DiskMin～DiskMax）之间。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>实例数据库引擎的磁盘类型。必填，取值：CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘、LOCAL_SSD-本地SSD盘，传入其他值返回 InvalidParameterValue。注意：DescribeSaleInfo 返回的 DiskTypes 可能包含 CLOUD_PREMIUM，本接口当前不接受该盘型</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>实例名称，长度 0-64 个字符。不传或传空字符串时，默认取本次生成的实例ID（tdsqlnexa- 开头）。</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>主可用区，如 ap-guangzhou-7。与 Zones 至少传一个，两者同时传入时以 Zones 为准；须为 Region 下已开放售卖的可用区（见 DescribeSaleInfo），否则返回 InvalidParameterValue.Zone。</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>可用区列表，1-3 个元素，元素不可重复，须与 Region 同地域。首元素为主可用区，各组件的多副本按顺序轮询均分到这些可用区。与 Zone 至少传一个，同时传入时以本字段为准；超过 3 个或含重复值返回 InvalidParameterValue.Zone。高可用版（DeployMode=HighAvailability）建议传入多个可用区以获得跨可用区容灾。</p>
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// <p>Nexa 数据面（runtime）节点数，单位：个，默认 1，最小 1。管控组件 catalog 的副本数由 DeployMode 决定（高可用版 3、单节点版 1），不取本字段。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>实例 root 账号密码，长度 8-64 位，须同时包含大写字母、小写字母、数字和特殊字符（如 !@#&*_+-）；不能包含空白字符，也不能包含 % $ = 三个字符（连接串与格式串场景会被转义或截断）。不传时由系统随机生成并加密保存。不符合规则返回 InvalidParameterValue.AdminPassword。</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>创建数量，默认 1，取值 1-100（超出范围按参数校验失败返回 InvalidParameterValue）。注意：当前实现只按第一个实例创建记录并启动创建流程，返回值中其余实例ID不会被真正创建，请固定传 1。</p>
	GoodsNum *int64 `json:"GoodsNum,omitnil,omitempty" name:"GoodsNum"`

	// <p>服务端口，当前版本不生效：端口由创建流程固定分配（MySQL 协议业务端口为 3306），本字段不参与创建。</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>内核版本号，如 1.2507.1.0，可通过 DescribeVersions 查询可选版本。不传时自动选取该产品最新启用的版本；传入的版本不存在或未启用时返回 InvalidParameterValue.KernelVersion。</p>
	KernelVersion *string `json:"KernelVersion,omitnil,omitempty" name:"KernelVersion"`

	// <p>可用性配置，取值：HighAvailability-高可用版（管控组件 3 副本）、SingleNode-单节点版（管控组件 1 副本）。不传默认 SingleNode，传入其他值返回 InvalidParameterValue。</p>
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>是否启用 Nexa 数据面引擎（AS 组件），不传默认 true。为 false 时不创建 Nexa 引擎及其管控组件，此时 Cpu、Memory 也不再用于匹配 Nexa 售卖规格。</p>
	EnableNexa *bool `json:"EnableNexa,omitnil,omitempty" name:"EnableNexa"`

	// <p>搜索引擎规格，不传则不启用。传入后按 SearchSpec 创建 searchmaster、search 组件，可选 SearchDashboard；Cpu 与 Memory 须命中 DescribeSpecs（Engine=Search）返回的档位。</p>
	Search *SearchSpec `json:"Search,omitnil,omitempty" name:"Search"`

	// <p>分析引擎规格，不传则不启用。传入后创建 analysiscatalog 与 sqle 组件；TDE 透明数据加密开关在本结构的 EnableEncryption 中。</p>
	Analysis *AnalysisSpec `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>宽表引擎规格，不传则不启用。启用时由 Nexa 代持创建外部 TDSQL-B 集群（用户不感知该集群），规格与盘型按上游档位目录校验，NodeCount 须与 DeployMode 匹配，不合法返回 InvalidParameterValue.Spec。</p>
	WideTable *WideTableSpec `json:"WideTable,omitnil,omitempty" name:"WideTable"`

	// <p>NTS 传输服务规格，不传则不启用。ntsmaster 固定 2 节点，NodeCount 作为 nts 组件的节点数，Cpu 与 Memory 由两个组件共用。</p>
	NTS *NTSSpec `json:"NTS,omitnil,omitempty" name:"NTS"`

	// <p>是否启用 GooseFS 缓存加速，默认 false。创建时据此从 COS 资源池分配桶：启用时只匹配已配置 GooseFS 的桶，未启用时只匹配未配置 GooseFS 的桶。</p>
	EnableGooseFS *bool `json:"EnableGooseFS,omitnil,omitempty" name:"EnableGooseFS"`

	// <p>AI 计算引擎（MCE Ray 算力底座）购买选项，不传则不开通。开通作为创建流程的阻塞子步骤，实例需等 AI 引擎就绪后才置为 running，开通失败实例进入 blocked。</p>
	AiEngine *AiEngineSpec `json:"AiEngine,omitnil,omitempty" name:"AiEngine"`
}

func (r *CreateInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "Cpu")
	delete(f, "Memory")
	delete(f, "DiskSize")
	delete(f, "DiskType")
	delete(f, "InstanceName")
	delete(f, "Zone")
	delete(f, "Zones")
	delete(f, "NodeCount")
	delete(f, "AdminPassword")
	delete(f, "GoodsNum")
	delete(f, "Port")
	delete(f, "KernelVersion")
	delete(f, "DeployMode")
	delete(f, "EnableNexa")
	delete(f, "Search")
	delete(f, "Analysis")
	delete(f, "WideTable")
	delete(f, "NTS")
	delete(f, "EnableGooseFS")
	delete(f, "AiEngine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstancesResponseParams struct {
	// <p>本次创建的实例ID列表，元素格式为 tdsqlnexa- 加 10 位 base36 字符，如 tdsqlnexa-fyglwl6kti。当前版本一次请求只创建一个实例，正常返回 1 个元素。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>创建流程的异步任务ID，格式为 {InstanceId}-create-instance-{唯一后缀}，用于在流程日志中追踪本次创建；实例进度请按 InstanceId 调用 DescribeInstances 或 DescribeInstanceDetail 查询。</p>
	FlowId *string `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstancesResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstancesResponseParams `json:"Response"`
}

func (r *CreateInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceAccountsRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名筛选，精确匹配（引擎侧按 User 等值过滤），不传返回全部</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分页偏移量，从 0 开始，表示跳过前 N 条记录，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的记录数，取值范围 1-100，默认 10，超出范围返回 InvalidParameterValue</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeInstanceAccountsRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名筛选，精确匹配（引擎侧按 User 等值过滤），不传返回全部</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分页偏移量，从 0 开始，表示跳过前 N 条记录，默认 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的记录数，取值范围 1-100，默认 10，超出范围返回 InvalidParameterValue</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeInstanceAccountsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceAccountsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceAccountsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceAccountsResponseParams struct {
	// <p>符合条件的账号总数，不受 Offset/Limit 影响</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>当前页的账号列表，不含引擎内置账号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*AccountInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceAccountsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceAccountsResponseParams `json:"Response"`
}

func (r *DescribeInstanceAccountsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceConnectionRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeInstanceConnectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeInstanceConnectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceConnectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceConnectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceConnectionResponseParams struct {
	// <p>Nexa 引擎连接端点。Nexa 引擎按固定顺序返回 4 个连接端点。默认连接端点随实例创建开通；其余端点默认未开启，状态（Status）为 closed，连接地址（Address）为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Nexa []*ConnectionEndpoint `json:"Nexa,omitnil,omitempty" name:"Nexa"`

	// <p>Search 引擎连接端点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Search []*ConnectionEndpoint `json:"Search,omitnil,omitempty" name:"Search"`

	// <p>Analysis 引擎连接端点列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Analysis []*ConnectionEndpoint `json:"Analysis,omitnil,omitempty" name:"Analysis"`

	// <p>宽表引擎 连接端点。宽表引擎未启用或尚未建成时，返回空数组。连接开通中会返回一个端点，但连接地址（Address）为空；连接开通后，该端点会提供用于读写宽表数据的连接地址。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WideTable []*ConnectionEndpoint `json:"WideTable,omitnil,omitempty" name:"WideTable"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceConnectionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceConnectionResponseParams `json:"Response"`
}

func (r *DescribeInstanceConnectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceConnectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceDetailRequestParams struct {
	// <p>实例ID，必填，长度 1-64 个字符，格式为 tdsqlnexa- 加 10 位 base36 字符，如 tdsqlnexa-3wu8sxzosu；未传或长度超出范围返回 InvalidParameterValue，实例不存在返回 ResourceNotFound.Instance</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeInstanceDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID，必填，长度 1-64 个字符，格式为 tdsqlnexa- 加 10 位 base36 字符，如 tdsqlnexa-3wu8sxzosu；未传或长度超出范围返回 InvalidParameterValue，实例不存在返回 ResourceNotFound.Instance</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeInstanceDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceDetailResponseParams struct {
	// <p>实例ID，全局唯一，格式为 tdsqlnexa- 加 10 位 base36 字符，如 tdsqlnexa-3wu8sxzosu</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称，长度 0-64 个字符；创建时未指定则由系统自动生成</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>实例所在地域，如 ap-guangzhou</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实例主可用区，如 ap-guangzhou-7</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>实例的可用区列表，单可用区实例为单元素，多可用区实例返回多个可用区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// <p>实例状态。取值：creating-创建中、running-运行中、modifying-变配中、adding_engines-添加引擎中、removing_engines-移除引擎中、modifying_dashboard-变更Dashboard中、isolating-隔离中、isolated-已隔离、destroying-销毁中、destroyed-已销毁</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例状态的中文描述，与 Status 一一对应，如 创建中、运行中</p>
	StatusDesc *string `json:"StatusDesc,omitnil,omitempty" name:"StatusDesc"`

	// <p>实例的节点总数，单位：个，按实例下所有组件的 node_count 求和，含管控组件副本（高可用版 catalog、analysiscatalog 各 3 个），因此可能大于 Engines 中节点数之和；组件记录缺失或查询失败时返回 0</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>实例CPU核数，单位：核，取数据库引擎（runtime 组件）的规格</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>实例内存大小，单位：GB，取数据库引擎（runtime 组件）的规格</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>实例磁盘大小，单位：GB，取数据库引擎（runtime 组件）的规格</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>实例磁盘类型。取值：CLOUD_PREMIUM-高性能云盘、CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>实例内核版本，如 1.2507.1.0，取实例创建时选定的引擎版本</p>
	KernelVersion *string `json:"KernelVersion,omitnil,omitempty" name:"KernelVersion"`

	// <p>实例所属私有网络ID，如 vpc-777724wx，取数据库引擎（runtime 组件）业务端口 3306 的网络记录</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>实例所属子网ID，如 subnet-f2mnqyt4，取数据库引擎（runtime 组件）业务端口 3306 的网络记录</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>实例的内网访问地址（VIP），控制台与业务连接使用该地址</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>实例的内网服务端口，固定为 3306（MySQL 协议业务端口）；查询不到 runtime 网络记录时为 0</p>
	VPort *int64 `json:"VPort,omitnil,omitempty" name:"VPort"`

	// <p>可用性配置。取值：HighAvailability-高可用版、SingleNode-单节点版</p>
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>该实例已启用的引擎配置列表，未启用的引擎不返回；无引擎信息时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Engines []*EngineConfig `json:"Engines,omitnil,omitempty" name:"Engines"`

	// <p>是否开启 GooseFS 加速。取值：true-已开启、false-未开启</p>
	EnableGooseFS *bool `json:"EnableGooseFS,omitnil,omitempty" name:"EnableGooseFS"`

	// <p>是否开启 TDE 透明数据加密。取值：true-已开启、false-未开启；开启后实例生命周期内不可关闭</p>
	EnableEncryption *bool `json:"EnableEncryption,omitnil,omitempty" name:"EnableEncryption"`

	// <p>当前状态下允许对该实例执行的操作名称列表，用于控制台按钮展示，与 DescribeInstances 返回同一份；含增删引擎、变配等，当前状态不满足前置条件的操作不会出现在列表中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowedActions []*string `json:"AllowedActions,omitnil,omitempty" name:"AllowedActions"`

	// <p>实例创建时间，格式为 YYYY-MM-DD HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例最后更新时间，格式为 YYYY-MM-DD HH:mm:ss</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>实例到期时间，格式为 YYYY-MM-DD HH:mm:ss；未设置到期时间时不返回该字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>实例隔离时间，格式为 YYYY-MM-DD HH:mm:ss；未隔离时不返回该字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsolatedTime *string `json:"IsolatedTime,omitnil,omitempty" name:"IsolatedTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceDetailResponseParams `json:"Response"`
}

func (r *DescribeInstanceDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceEnginesRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>引擎类型筛选，区分大小写。取值：Nexa-数据库引擎、Analysis-分析引擎、Search-搜索引擎。不传返回全部引擎。不支持按 WideTable 筛选，传其他值返回 InvalidParameterValue</p>
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`
}

type DescribeInstanceEnginesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>引擎类型筛选，区分大小写。取值：Nexa-数据库引擎、Analysis-分析引擎、Search-搜索引擎。不传返回全部引擎。不支持按 WideTable 筛选，传其他值返回 InvalidParameterValue</p>
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`
}

func (r *DescribeInstanceEnginesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceEnginesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EngineType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceEnginesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceEnginesResponseParams struct {
	// <p>引擎总数，等于筛选后的 Items 长度</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>引擎配置列表，仅包含已启用的引擎</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*EngineConfig `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceEnginesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceEnginesResponseParams `json:"Response"`
}

func (r *DescribeInstanceEnginesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceEnginesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceNTSRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeInstanceNTSRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeInstanceNTSRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceNTSRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceNTSRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceNTSResponseParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务状态。取值：running-运行中、enabling-开启中、disabling-关闭中、modifying-调整规格中、failed-异常（开启/关闭流程失败）、disabled-未开启</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>服务状态中文描述，可直接展示：运行中 / 开启中 / 关闭中 / 调整规格中 / 异常 / 未开启</p>
	StatusDesc *string `json:"StatusDesc,omitnil,omitempty" name:"StatusDesc"`

	// <p>单节点 CPU 核数，ntsmaster 与 nts 组件共用；未开启时为 0</p>
	Cpu *float64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>单节点内存大小(GB)，ntsmaster 与 nts 组件共用；未开启时为 0</p>
	Memory *float64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>节点总数，为 ntsmaster（固定 2）与 nts 组件节点数之和；未开启时为 0</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>服务版本，取实例内核版本</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>开通时间，为组件最近一次开启或调整规格的时间，格式 YYYY-MM-DD HH:mm:ss；未开启时为空字符串</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceNTSResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceNTSResponseParams `json:"Response"`
}

func (r *DescribeInstanceNTSResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceNTSResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesRequestParams struct {
	// <p>实例ID筛选，按包含关系模糊匹配，可只传实例ID的一部分，如传 tdsqlnexa 可匹配全部实例；不传时不做该条件过滤</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称筛选，按包含关系模糊匹配，不区分大小写；不传时不做该条件过滤</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>状态筛选，精确匹配。取值：creating-创建中、running-运行中、modifying-变配中、adding_engines-添加引擎中、removing_engines-移除引擎中、modifying_dashboard-变更Dashboard中、isolating-隔离中、isolated-已隔离、destroying-销毁中、destroyed-已销毁。传入枚举外的值返回 InvalidParameterValue.Status。不传时默认排除已销毁（destroyed）的实例</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>排序字段，区分大小写，默认值：id。取值：id-实例主键、create_time-创建时间、update_time-更新时间、instance_name-实例名称、instance_id-实例ID、status-实例状态。传入白名单外的值返回 InvalidParameterValue.OrderBy。按非唯一字段排序时会自动追加 id 作为次级排序键，保证分页结果稳定</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向，默认值：DESC。取值：ASC-正序、DESC-倒序。传入其他值返回 InvalidParameterValue</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>分页偏移量，从 0 开始，表示跳过前 N 条记录，需与 Limit 配合使用。默认值：0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的记录数。取值范围：1-100，默认值：10，超出范围返回 InvalidParameterValue</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID筛选，按包含关系模糊匹配，可只传实例ID的一部分，如传 tdsqlnexa 可匹配全部实例；不传时不做该条件过滤</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称筛选，按包含关系模糊匹配，不区分大小写；不传时不做该条件过滤</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>状态筛选，精确匹配。取值：creating-创建中、running-运行中、modifying-变配中、adding_engines-添加引擎中、removing_engines-移除引擎中、modifying_dashboard-变更Dashboard中、isolating-隔离中、isolated-已隔离、destroying-销毁中、destroyed-已销毁。传入枚举外的值返回 InvalidParameterValue.Status。不传时默认排除已销毁（destroyed）的实例</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>排序字段，区分大小写，默认值：id。取值：id-实例主键、create_time-创建时间、update_time-更新时间、instance_name-实例名称、instance_id-实例ID、status-实例状态。传入白名单外的值返回 InvalidParameterValue.OrderBy。按非唯一字段排序时会自动追加 id 作为次级排序键，保证分页结果稳定</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向，默认值：DESC。取值：ASC-正序、DESC-倒序。传入其他值返回 InvalidParameterValue</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>分页偏移量，从 0 开始，表示跳过前 N 条记录，需与 Limit 配合使用。默认值：0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单次返回的记录数。取值范围：1-100，默认值：10，超出范围返回 InvalidParameterValue</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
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
	delete(f, "InstanceId")
	delete(f, "InstanceName")
	delete(f, "Status")
	delete(f, "OrderBy")
	delete(f, "OrderType")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstancesResponseParams struct {
	// <p>符合条件的实例总数，不受 Offset/Limit 影响，可与 Limit 配合计算总页数；筛选条件变化时会随之变化</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>当前页的实例列表，按 OrderBy/OrderType 排序；无符合条件的实例时返回空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*InstanceListItem `json:"Items,omitnil,omitempty" name:"Items"`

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
type DescribeSaleInfoRequestParams struct {

}

type DescribeSaleInfoRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeSaleInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSaleInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSaleInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSaleInfoResponseParams struct {
	// <p>可售卖地域列表，仅包含已开放售卖的地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionList []*SaleRegionInfo `json:"RegionList,omitnil,omitempty" name:"RegionList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSaleInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSaleInfoResponseParams `json:"Response"`
}

func (r *DescribeSaleInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSaleInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpecsRequestParams struct {
	// <p>引擎类型，区分大小写。取值：Nexa-数据库引擎、Analysis-分析引擎、Search-搜索引擎、WideTable-宽表引擎、NTS-传输服务。不传或传空字符串时按 Nexa 处理</p>
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`
}

type DescribeSpecsRequest struct {
	*tchttp.BaseRequest
	
	// <p>引擎类型，区分大小写。取值：Nexa-数据库引擎、Analysis-分析引擎、Search-搜索引擎、WideTable-宽表引擎、NTS-传输服务。不传或传空字符串时按 Nexa 处理</p>
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`
}

func (r *DescribeSpecsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpecsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Engine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSpecsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSpecsResponseParams struct {
	// <p>售卖规格列表。宽表以外的引擎按 CPU 从低到高、内存从低到高返回；宽表按上游返回顺序</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpecSet []*SpecItem `json:"SpecSet,omitnil,omitempty" name:"SpecSet"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSpecsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSpecsResponseParams `json:"Response"`
}

func (r *DescribeSpecsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSpecsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVersionsRequestParams struct {

}

type DescribeVersionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVersionsResponseParams struct {
	// <p>可用版本总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>可用版本列表，仅包含已开放使用的版本，新录入的版本排在前面</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*VersionInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVersionsResponseParams `json:"Response"`
}

func (r *DescribeVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWideTableEngineRequestParams struct {
	// <p>实例ID（Nexa 实例，tdsqlnexa- 开头）</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeWideTableEngineRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID（Nexa 实例，tdsqlnexa- 开头）</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeWideTableEngineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWideTableEngineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWideTableEngineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWideTableEngineResponseParams struct {
	// <p>是否已启用并建成宽表引擎。为 false 时其余字段均为空值或 0</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>宽表集群字符集，创建时固定为 utf8mb4</p>
	Charset *string `json:"Charset,omitnil,omitempty" name:"Charset"`

	// <p>宽表引擎内网连接地址（VIP），未启用时为空</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>宽表引擎连接端口，固定为 4408；未启用时为 0</p>
	VPort *int64 `json:"VPort,omitnil,omitempty" name:"VPort"`

	// <p>宽表引擎状态。取值：creating-创建中、running-运行中、modifying-变配中、restarting-重启中、modifying_params-改参中、removing-摘除中、removed-已摘除</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>宽表存储类型。取值：CLOUD_SSD-云盘、LOCAL_SSD-本地SSD盘</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>宽表集群创建时间，格式 YYYY-MM-DD HH:mm:ss；未启用时为空</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>宽表集群内核版本（上游 TDSQL-B 创建的版本），上游不可达时为空</p>
	KernelVersion *string `json:"KernelVersion,omitnil,omitempty" name:"KernelVersion"`

	// <p>宽表单节点 CPU 核数，上游不可达时为 0</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>宽表单节点内存(GB)，上游不可达时为 0</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>宽表数据节点数量，上游不可达时为 0</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>宽表数据节点明细，仅包含数据节点（hybrid），MC 管控节点不展示；上游不可达时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeItems []*WideTableNodeInfo `json:"NodeItems,omitnil,omitempty" name:"NodeItems"`

	// <p>上游 TDSQL-B 是否不可达。为 true 时 KernelVersion、Cpu、Memory、NodeCount、NodeItems 等上游来源字段为零值，本地字段（Status、Vip、VPort、StorageType 等）仍可用</p>
	UpstreamUnreachable *bool `json:"UpstreamUnreachable,omitnil,omitempty" name:"UpstreamUnreachable"`

	// <p>宽表集群实例ID（TDSQL-B 侧，tdsql3- 开头），与请求中的 Nexa 实例ID 不同；未启用时为空</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>宽表集群所在地域，未启用时为空</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>宽表集群归属的应用ID，未启用时为 0</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWideTableEngineResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWideTableEngineResponseParams `json:"Response"`
}

func (r *DescribeWideTableEngineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWideTableEngineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyInstancesRequestParams struct {
	// <p>待销毁的实例ID列表，至少 1 个。不存在的实例当前会被静默跳过，建议调用后按实例ID查询状态确认</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type DestroyInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>待销毁的实例ID列表，至少 1 个。不存在的实例当前会被静默跳过，建议调用后按实例ID查询状态确认</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *DestroyInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DestroyInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DestroyInstancesResponseParams struct {
	// <p>异步任务流ID，格式为 {InstanceId}-destroy-instance-{唯一后缀}。批量销毁时按请求中第一个实例ID生成，仅用于日志追踪，不代表整批任务的进度</p>
	FlowId *string `json:"FlowId,omitnil,omitempty" name:"FlowId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DestroyInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DestroyInstancesResponseParams `json:"Response"`
}

func (r *DestroyInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DestroyInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EngineConfig struct {
	// <p>引擎类型。取值：Nexa-数据库引擎、Analysis-分析引擎、Search-搜索引擎、WideTable-宽表引擎</p>
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// <p>该引擎的CPU核数，单位：核，取该引擎数据面组件的规格；无数据面组件时取管控组件的规格</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>该引擎的内存大小，单位：GB，取该引擎数据面组件的规格；无数据面组件时取管控组件的规格</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>该引擎的节点数量，单位：个，仅统计数据面节点，不含管控组件副本</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>该引擎的内核版本，如 1.2507.1.0，取自实例创建时选定的引擎版本；宽表引擎返回上游确认的集群版本</p>
	KernelVersion *string `json:"KernelVersion,omitnil,omitempty" name:"KernelVersion"`

	// <p>该引擎的磁盘大小，单位：GB，取该引擎数据面组件的规格；无数据面组件时取管控组件的规格</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>该引擎的磁盘类型。取值：CLOUD_PREMIUM-高性能云盘、CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>该引擎的内网访问地址（VIP），取该引擎数据面组件的网络记录；无网络记录时为空字符串</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>该引擎的服务端口，各引擎监听端口不同：Nexa 为 3306、Analysis 为 6008、Search 为 9200；无网络记录时为 0</p>
	VPort *int64 `json:"VPort,omitnil,omitempty" name:"VPort"`

	// <p>该引擎的创建时间，取该引擎下最早创建的组件时间，格式为 YYYY-MM-DD HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>该引擎是否开启 TDE 透明数据加密。取值：true-已开启、false-未开启。TDE 归属分析引擎，故仅 Analysis 引擎会返回 true，其余引擎不返回该字段</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableEncryption *bool `json:"EnableEncryption,omitnil,omitempty" name:"EnableEncryption"`
}

type InstanceListItem struct {
	// <p>实例ID，全局唯一，格式为 tdsqlnexa- 加 10 位 base36 字符，如 tdsqlnexa-3wu8sxzosu</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例名称，长度 0-64 个字符；创建时未指定则由系统自动生成</p>
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// <p>实例状态。取值：creating-创建中、running-运行中、modifying-变配中、adding_engines-添加引擎中、removing_engines-移除引擎中、modifying_dashboard-变更Dashboard中、isolating-隔离中、isolated-已隔离、destroying-销毁中、destroyed-已销毁</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例状态的中文描述，与 Status 一一对应，如 创建中、运行中</p>
	StatusDesc *string `json:"StatusDesc,omitnil,omitempty" name:"StatusDesc"`

	// <p>实例所在地域，如 ap-guangzhou</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实例主可用区，如 ap-guangzhou-7</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>实例的可用区列表，单可用区实例为单元素，多可用区实例返回多个可用区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zones []*string `json:"Zones,omitnil,omitempty" name:"Zones"`

	// <p>实例所属私有网络ID，如 vpc-777724wx</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>实例所属子网ID，如 subnet-f2mnqyt4</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>实例的内网访问地址（VIP），控制台与业务连接使用该地址</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>实例的内网服务端口，固定为 3306（MySQL 协议业务端口）</p>
	VPort *int64 `json:"VPort,omitnil,omitempty" name:"VPort"`

	// <p>实例CPU核数，单位：核，取数据库引擎（runtime 组件）的规格</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>实例内存大小，单位：GB，取数据库引擎（runtime 组件）的规格</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>实例磁盘大小，单位：GB，取数据库引擎（runtime 组件）的规格</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>实例磁盘类型。取值：CLOUD_PREMIUM-高性能云盘、CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘</p>
	DiskType *string `json:"DiskType,omitnil,omitempty" name:"DiskType"`

	// <p>可用性配置。取值：HighAvailability-高可用版、SingleNode-单节点版</p>
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>该实例已启用的引擎配置列表，未启用的引擎不返回；无引擎信息时为空数组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Engines []*EngineConfig `json:"Engines,omitnil,omitempty" name:"Engines"`

	// <p>实例创建时间，格式为 YYYY-MM-DD HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>当前状态下允许对该实例执行的操作名称列表，用于控制台按钮展示；当前状态不满足前置条件的操作不会出现在列表中</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AllowedActions []*string `json:"AllowedActions,omitnil,omitempty" name:"AllowedActions"`
}

// Predefined struct for user
type IsolateInstancesRequestParams struct {
	// <p>待隔离的实例ID列表，至少 1 个。只有状态为 running 的实例会被隔离；实例不存在或状态不是 running 时当前实现不会报错</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type IsolateInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>待隔离的实例ID列表，至少 1 个。只有状态为 running 的实例会被隔离；实例不存在或状态不是 running 时当前实现不会报错</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *IsolateInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "IsolateInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type IsolateInstancesResponseParams struct {
	// <p>隔离成功的实例ID列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SuccessInstanceIds []*string `json:"SuccessInstanceIds,omitnil,omitempty" name:"SuccessInstanceIds"`

	// <p>隔离失败的实例ID列表，当前实现仅在数据库更新报错时计入；实例不存在或状态不满足时更新 0 行，仍会计入成功列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedInstanceIds []*string `json:"FailedInstanceIds,omitnil,omitempty" name:"FailedInstanceIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type IsolateInstancesResponse struct {
	*tchttp.BaseResponse
	Response *IsolateInstancesResponseParams `json:"Response"`
}

func (r *IsolateInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *IsolateInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceAccountPasswordRequestParams struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名，长度 1-32 个字符。内置 root 账号不允许修改</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>新密码，长度 8-64 个字符。复杂度不做前置校验，由引擎的密码策略决定，不合规时返回 FailedOperation.DownstreamError</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可登录主机，默认 %（不限制来源），需与创建账号时的 Host 一致，否则定位不到账号</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

type ModifyInstanceAccountPasswordRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>账号名，长度 1-32 个字符。内置 root 账号不允许修改</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>新密码，长度 8-64 个字符。复杂度不做前置校验，由引擎的密码策略决定，不合规时返回 FailedOperation.DownstreamError</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>可登录主机，默认 %（不限制来源），需与创建账号时的 Host 一致，否则定位不到账号</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`
}

func (r *ModifyInstanceAccountPasswordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceAccountPasswordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "Password")
	delete(f, "Host")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyInstanceAccountPasswordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyInstanceAccountPasswordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyInstanceAccountPasswordResponse struct {
	*tchttp.BaseResponse
	Response *ModifyInstanceAccountPasswordResponseParams `json:"Response"`
}

func (r *ModifyInstanceAccountPasswordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyInstanceAccountPasswordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NTSSpec struct {
	// <p>是否启用 NTS 传输服务。注意：创建流程按 NTS 结构是否存在判断，传入本结构即启用，本字段当前不参与判断。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>ntsmaster 与 nts 组件共用的 CPU 核数，单位：核。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>ntsmaster 与 nts 组件共用的内存大小，单位：GB。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>nts 组件的节点数，单位：个；ntsmaster 固定 2 节点，由系统分配，不占用本字段。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>各 NTS 组件的磁盘容量，单位：GB；不传时使用默认值 20GB。NTS 挂盘只存日志，盘型固定为 CLOUD_SSD，不对外提供。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`
}

// Predefined struct for user
type ReleaseIsolatedInstancesRequestParams struct {
	// <p>待解隔离的实例ID列表，至少 1 个。只有状态为 isolated 的实例会被恢复；实例不存在或状态不是 isolated 时当前实现不会报错</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type ReleaseIsolatedInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>待解隔离的实例ID列表，至少 1 个。只有状态为 isolated 的实例会被恢复；实例不存在或状态不是 isolated 时当前实现不会报错</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *ReleaseIsolatedInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseIsolatedInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReleaseIsolatedInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReleaseIsolatedInstancesResponseParams struct {
	// <p>解隔离成功的实例ID列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SuccessInstanceIds []*string `json:"SuccessInstanceIds,omitnil,omitempty" name:"SuccessInstanceIds"`

	// <p>解隔离失败的实例ID列表，当前实现仅在数据库更新报错时计入；实例不存在或状态不满足时更新 0 行，仍会计入成功列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedInstanceIds []*string `json:"FailedInstanceIds,omitnil,omitempty" name:"FailedInstanceIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReleaseIsolatedInstancesResponse struct {
	*tchttp.BaseResponse
	Response *ReleaseIsolatedInstancesResponseParams `json:"Response"`
}

func (r *ReleaseIsolatedInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseIsolatedInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SaleRegionInfo struct {
	// <p>地域标识，如 ap-guangzhou</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>地域名称，如 广州地域</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>地域是否开放售卖。取值：1-可售卖，0-不可售卖</p>
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>该地域下的可用区列表，仅包含已开放售卖的可用区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneList []*SaleZoneInfo `json:"ZoneList,omitnil,omitempty" name:"ZoneList"`
}

type SaleZoneInfo struct {
	// <p>可用区标识，如 ap-guangzhou-6</p>
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>可用区名称，如 广州六区</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>可用区是否开放售卖。取值：1-可售卖，0-不可售卖</p>
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>该可用区支持的磁盘类型。取值：CLOUD_PREMIUM-高性能云盘、CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘。创建实例时 DiskType 只能取本字段返回的值</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskTypes []*string `json:"DiskTypes,omitnil,omitempty" name:"DiskTypes"`
}

type SearchSpec struct {
	// <p>是否启用搜索引擎。注意：创建流程按 Search 结构是否存在判断，传入本结构即启用，本字段当前不参与判断。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>search 数据面组件的 CPU 核数，单位：核。必填，须为大于 0 的整数，且与 Memory 组合命中 DescribeSpecs（Engine=Search）返回的档位，否则返回 InvalidParameterValue.Spec。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>search 数据面组件的内存大小，单位：GB。必填，须为大于 0 的整数，且与 Cpu 组合命中售卖档位。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>search 数据面组件的节点数，单位：个，最小 1。searchmaster 为管控组件，其副本数由实例的 DeployMode 决定（高可用版 3、单节点版 1），不取本字段。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`

	// <p>search 数据面组件的磁盘容量，单位：GB；不传时使用默认值 20GB。仅作用于 search 组件，searchmaster 始终使用管控侧默认磁盘。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>Search 数据面组件的存储类型，取值须在该引擎 DescribeSpecs（Engine=Search）返回的 DiskTypes 内，常见 CLOUD_PREMIUM、CLOUD_SSD、CLOUD_HSSD、LOCAL_SSD。不传默认 CLOUD_SSD，不会沿用实例顶层 DiskType</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>是否额外部署 SearchDashboard（Kibana 类）组件，默认 false。该组件规格固定为 1C1G 单节点，不接受调用方指定。</p>
	EnableDashboard *bool `json:"EnableDashboard,omitnil,omitempty" name:"EnableDashboard"`
}

type SpecItem struct {
	// <p>规格编码，格式为 {CPU}C{内存}G，如 1C2G。宽表引擎下同一编码可能对应云盘和本地盘两种档位，需结合 StorageType 区分</p>
	SpecCode *string `json:"SpecCode,omitnil,omitempty" name:"SpecCode"`

	// <p>规格名称。宽表引擎当前不返回名称，该字段为空字符串</p>
	SpecName *string `json:"SpecName,omitnil,omitempty" name:"SpecName"`

	// <p>CPU 核数</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>内存大小(GB)</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>默认磁盘大小(GB)</p>
	Disk *int64 `json:"Disk,omitnil,omitempty" name:"Disk"`

	// <p>磁盘大小下限(GB)，创建实例时 DiskSize 的取值下限</p>
	DiskMin *int64 `json:"DiskMin,omitnil,omitempty" name:"DiskMin"`

	// <p>磁盘大小上限(GB)，创建实例时 DiskSize 的取值上限</p>
	DiskMax *int64 `json:"DiskMax,omitnil,omitempty" name:"DiskMax"`

	// <p>节点数下限，创建实例时 NodeCount 的取值下限</p>
	NodeMin *int64 `json:"NodeMin,omitnil,omitempty" name:"NodeMin"`

	// <p>节点数上限，创建实例时 NodeCount 的取值上限</p>
	NodeMax *int64 `json:"NodeMax,omitnil,omitempty" name:"NodeMax"`

	// <p>支持的磁盘类型。取值：CLOUD_PREMIUM-高性能云盘、CLOUD_SSD-云盘、CLOUD_HSSD-增强型云盘。宽表引擎固定返回空数组，盘型请看 StorageType</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DiskTypes []*string `json:"DiskTypes,omitnil,omitempty" name:"DiskTypes"`

	// <p>宽表盘型，仅 Engine=WideTable 时返回。取值：CLOUD_SSD-云盘、LOCAL_SSD-本地SSD盘</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>宽表规格类型（CPU:内存），仅 Engine=WideTable 时返回。取值：1:2、1:4，仅供展示筛选，创建实例时无需传入</p>
	SpecType *string `json:"SpecType,omitnil,omitempty" name:"SpecType"`
}

type VersionInfo struct {
	// <p>内核版本号，可直接作为创建实例的 KernelVersion 参数传入</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>版本标签。取值：stable-稳定版，beta-测试版</p>
	Tag *string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>版本发布时间，格式 YYYY-MM-DD HH:mm:ss；未记录时为空字符串</p>
	ReleaseTime *string `json:"ReleaseTime,omitnil,omitempty" name:"ReleaseTime"`
}

type WideTableNodeInfo struct {
	// <p>节点名（pod 名）</p>
	NodeName *string `json:"NodeName,omitnil,omitempty" name:"NodeName"`

	// <p>节点 IP 地址</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>节点状态（上游视角），如 running</p>
	NodeStatus *string `json:"NodeStatus,omitnil,omitempty" name:"NodeStatus"`

	// <p>数据盘容量(GB)</p>
	DataDisk *int64 `json:"DataDisk,omitnil,omitempty" name:"DataDisk"`

	// <p>日志盘容量(GB)</p>
	LogDisk *int64 `json:"LogDisk,omitnil,omitempty" name:"LogDisk"`

	// <p>节点ID（上游 TDSQL-B 节点标识）</p>
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`
}

type WideTableSpec struct {
	// <p>宽表存储类型。取值：CLOUD_SSD-云盘、LOCAL_SSD-本地SSD盘；兼容别名 CLOUD_HSSD、CLOUD_TCS（内部归一化为对应盘型）。必填，且该盘型须出现在上游档位目录中，否则返回 InvalidParameterValue.Spec。</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>单节点 CPU 核数（整数核），必填。Cpu 与 Memory 必须命中 DescribeSpecs（Engine=WideTable）返回的档位，且内存需为 CPU 的 2 倍或 4 倍，否则返回 InvalidParameterValue.Spec。</p>
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// <p>单节点内存大小，单位：GB，必填。需与 Cpu 组成上游档位目录中真实存在的规格。</p>
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// <p>单节点磁盘容量，单位：GB，必填；须落在该档位的磁盘上下限（DescribeSpecs 返回的 DiskMin～DiskMax）之间，实例总容量 = 单节点容量 × 节点数。</p>
	DiskSize *int64 `json:"DiskSize,omitnil,omitempty" name:"DiskSize"`

	// <p>宽表数据节点数：基础版（DeployMode=SingleNode）必须为 1；高可用版（DeployMode=HighAvailability）必须至少 3，须显式传入。超出该档位的节点数范围时返回 InvalidParameterValue.Spec。</p>
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`
}