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

package v20210527

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type AddUserContactRequestParams struct {
	// 联系人姓名，由中英文、数字、空格、!@#$%^&*()_+-=（）组成，不能以下划线开头，长度在20以内。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 邮箱地址，支持大小写字母、数字、下划线、连字符及@字符， 只能以数字或字母开头，邮箱地址不可重复。
	ContactInfo *string `json:"ContactInfo,omitnil,omitempty" name:"ContactInfo"`

	// 服务产品类型，固定值："mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type AddUserContactRequest struct {
	*tchttp.BaseRequest
	
	// 联系人姓名，由中英文、数字、空格、!@#$%^&*()_+-=（）组成，不能以下划线开头，长度在20以内。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 邮箱地址，支持大小写字母、数字、下划线、连字符及@字符， 只能以数字或字母开头，邮箱地址不可重复。
	ContactInfo *string `json:"ContactInfo,omitnil,omitempty" name:"ContactInfo"`

	// 服务产品类型，固定值："mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *AddUserContactRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserContactRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ContactInfo")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddUserContactRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddUserContactResponseParams struct {
	// 添加成功的联系人id。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddUserContactResponse struct {
	*tchttp.BaseResponse
	Response *AddUserContactResponseParams `json:"Response"`
}

func (r *AddUserContactResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddUserContactResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Aggregation struct {
	// 平均执行时间（ms）。
	AvgExecTime *int64 `json:"AvgExecTime,omitnil,omitempty" name:"AvgExecTime"`

	// 平均扫描行数。
	AvgDocsExamined *int64 `json:"AvgDocsExamined,omitnil,omitempty" name:"AvgDocsExamined"`

	// 产生慢查次数（/天）。
	SlowLogCount *int64 `json:"SlowLogCount,omitnil,omitempty" name:"SlowLogCount"`

	// 内存排序次数。
	SortCount *int64 `json:"SortCount,omitnil,omitempty" name:"SortCount"`

	// 慢查模板概览。
	SlowLogs []*string `json:"SlowLogs,omitnil,omitempty" name:"SlowLogs"`
}

type AlarmProfileList struct {
	// 0-不是 1-是
	IsWebHook *int64 `json:"IsWebHook,omitnil,omitempty" name:"IsWebHook"`

	// 接收告警用户数量
	ReceiveUinCount *int64 `json:"ReceiveUinCount,omitnil,omitempty" name:"ReceiveUinCount"`

	// 语言
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// 模板类型
	TemplateType *string `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 接收组数量
	ReceiveGroupCount *int64 `json:"ReceiveGroupCount,omitnil,omitempty" name:"ReceiveGroupCount"`

	// 更新用户的uin
	UpdateUin *int64 `json:"UpdateUin,omitnil,omitempty" name:"UpdateUin"`

	// 接收类型
	ReceiveType []*int64 `json:"ReceiveType,omitnil,omitempty" name:"ReceiveType"`

	// 接收用户信息
	ReceiveInfo []*ReceiveInfo `json:"ReceiveInfo,omitnil,omitempty" name:"ReceiveInfo"`

	// 更新时间，格式: "yyyy-MM-dd HH:mm:ss"
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 模板名
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`

	// 发送渠道
	SendChannel []*int64 `json:"SendChannel,omitnil,omitempty" name:"SendChannel"`

	// 模板id
	TemplateId *int64 `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// webhook数量
	WebHookCount *int64 `json:"WebHookCount,omitnil,omitempty" name:"WebHookCount"`
}

type AlarmsRules struct {
	// 间隔
	Interval *int64 `json:"Interval,omitnil,omitempty" name:"Interval"`

	// 告警名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 指标
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 操作符
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 等级 
	// fatal-致命
	// critical-严重
	// warning-告警
	// information-通知
	Severity *string `json:"Severity,omitnil,omitempty" name:"Severity"`

	// 指标值
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type AuditDBLogItem struct {
	// <p>SQL 执行时间点（格式化字符串，yyyy-MM-dd HH:mm:ss）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>集群 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>影响行数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AffectRows *int64 `json:"AffectRows,omitnil,omitempty" name:"AffectRows"`

	// <p>扫描行数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckRows *int64 `json:"CheckRows,omitnil,omitempty" name:"CheckRows"`

	// <p>CPU 耗时（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuTime *int64 `json:"CpuTime,omitnil,omitempty" name:"CpuTime"`

	// <p>后端 Set Host（源字段 dbHost）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SetHost *string `json:"SetHost,omitnil,omitempty" name:"SetHost"`

	// <p>SQL 执行所在的数据库名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DBName *string `json:"DBName,omitnil,omitempty" name:"DBName"`

	// <p>SQL 执行返回的错误码，0 表示成功。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrCode *string `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>SQL 执行耗时（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecTime *int64 `json:"ExecTime,omitnil,omitempty" name:"ExecTime"`

	// <p>客户端来源 IP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Set 名称（源字段 instanceId）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SetName *string `json:"SetName,omitnil,omitempty" name:"SetName"`

	// <p>IO 等待时间（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoWaitTime *int64 `json:"IoWaitTime,omitnil,omitempty" name:"IoWaitTime"`

	// <p>锁等待时间（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LockWaitTime *int64 `json:"LockWaitTime,omitnil,omitempty" name:"LockWaitTime"`

	// <p>SQL 开始时间（纳秒级时间戳）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlStartTimeNs *int64 `json:"SqlStartTimeNs,omitnil,omitempty" name:"SqlStartTimeNs"`

	// <p>查询 ID（用于关联查询）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>查询序号（同一事务内 SQL 的序列号）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryNo *int64 `json:"QueryNo,omitnil,omitempty" name:"QueryNo"`

	// <p>返回行数（扫描结果集行数）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SentRows *int64 `json:"SentRows,omitnil,omitempty" name:"SentRows"`

	// <p>执行的 SQL 语句原文。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sql *string `json:"Sql,omitnil,omitempty" name:"Sql"`

	// <p>SQL 模板 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTemplateId *string `json:"SqlTemplateId,omitnil,omitempty" name:"SqlTemplateId"`

	// <p>SQL 类型（如 Select、Insert、Update、Delete 等）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>涉及的表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tables *string `json:"Tables,omitnil,omitempty" name:"Tables"`

	// <p>线程 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThreadId *string `json:"ThreadId,omitnil,omitempty" name:"ThreadId"`

	// <p>SQL 开始时间（毫秒级时间戳）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlStartTime *int64 `json:"SqlStartTime,omitnil,omitempty" name:"SqlStartTime"`

	// <p>事务存活时间（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrxLivingTime *int64 `json:"TrxLivingTime,omitnil,omitempty" name:"TrxLivingTime"`

	// <p>执行 SQL 的数据库用户名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>事务 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrxId *string `json:"TrxId,omitnil,omitempty" name:"TrxId"`

	// <p>内部 XID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InternalXId *string `json:"InternalXId,omitnil,omitempty" name:"InternalXId"`

	// <p>业务码（由业务侧 SQL 注释中 i/o/p 等 KV 提取）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>网关流转耗时（毫秒），仅 LogType=All 时由 Gateway 日志关联后返回；LogType=DB 时该字段不下发。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FlowTime *int64 `json:"FlowTime,omitnil,omitempty" name:"FlowTime"`
}

type AuditInstance struct {
	// 审计状态，已开通审计为：YES，未开通审计为：ON。
	AuditStatus *string `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// 审计日志大小，为兼容老版本用。
	BillingAmount *int64 `json:"BillingAmount,omitnil,omitempty" name:"BillingAmount"`

	// 计费确认状态，0-未确认；1-已确认。
	BillingConfirmed *int64 `json:"BillingConfirmed,omitnil,omitempty" name:"BillingConfirmed"`

	// 低频存储时长。
	ColdLogExpireDay *int64 `json:"ColdLogExpireDay,omitnil,omitempty" name:"ColdLogExpireDay"`

	// 低频日志存储量单位MB。
	ColdLogSize *int64 `json:"ColdLogSize,omitnil,omitempty" name:"ColdLogSize"`

	// 高频日志存储天数。
	HotLogExpireDay *int64 `json:"HotLogExpireDay,omitnil,omitempty" name:"HotLogExpireDay"`

	// 高频日志存储量，单位MB。
	HotLogSize *int64 `json:"HotLogSize,omitnil,omitempty" name:"HotLogSize"`

	// 实例Id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志保存总天数，为高频存储时长+低频存储时长。
	LogExpireDay *int64 `json:"LogExpireDay,omitnil,omitempty" name:"LogExpireDay"`

	// 实例创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 实例详细信息。
	InstanceInfo *AuditInstanceInfo `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`
}

type AuditInstanceFilter struct {
	// 搜索条件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 要搜索的条件的值
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type AuditInstanceInfo struct {
	// appId。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 审计状态，0-未开通审计；1-已开通审计。
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// 实例Id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 项目Id。
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 实例所在地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 资源Tags。
	ResourceTags []*string `json:"ResourceTags,omitnil,omitempty" name:"ResourceTags"`
}

type AuditLogFile struct {
	// 审计日志文件生成异步任务ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 审计日志文件名称。
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 审计日志文件创建时间。格式为 : "2019-03-20 17:09:13"。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 文件状态值。可能返回的值为：
	// "creating" - 生成中;
	// "failed" - 创建失败;
	// "success" - 已生成;
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 文件大小，单位为 KB。
	FileSize *float64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// 审计日志下载地址。
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 错误信息。
	ErrMsg *string `json:"ErrMsg,omitnil,omitempty" name:"ErrMsg"`

	// 文件生成进度。（单位：%）
	Progress *float64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 文件生成成功时间。格式: "yyyy-MM-dd HH:mm:ss"
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`
}

type AuditLogFilter struct {
	// 客户端地址。
	Host []*string `json:"Host,omitnil,omitempty" name:"Host"`

	// 数据库名称。
	DBName []*string `json:"DBName,omitnil,omitempty" name:"DBName"`

	// 用户名。
	User []*string `json:"User,omitnil,omitempty" name:"User"`

	// 返回行数。表示筛选返回行数大于该值的审计日志。
	SentRows *int64 `json:"SentRows,omitnil,omitempty" name:"SentRows"`

	// 影响行数。表示筛选影响行数大于该值的审计日志。
	AffectRows *int64 `json:"AffectRows,omitnil,omitempty" name:"AffectRows"`

	// 执行时间。单位为：µs。表示筛选执行时间大于该值的审计日志。
	ExecTime *int64 `json:"ExecTime,omitnil,omitempty" name:"ExecTime"`
}

type AuditLogQueryFilter struct {
	// <p>SQL 类型列表，取值如 SELECT、INSERT、UPDATE、DELETE 等。</p>
	SqlType []*string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>执行耗时范围（毫秒），长度为 2 的数组：[最小值, 最大值]。</p>
	ExecTime []*int64 `json:"ExecTime,omitnil,omitempty" name:"ExecTime"`

	// <p>IO 等待耗时范围（毫秒），长度为 2 的数组。</p>
	IoWaitTime []*int64 `json:"IoWaitTime,omitnil,omitempty" name:"IoWaitTime"`

	// <p>CPU 耗时范围（毫秒），长度为 2 的数组。</p>
	CpuTime []*int64 `json:"CpuTime,omitnil,omitempty" name:"CpuTime"`

	// <p>锁等待耗时范围（毫秒），长度为 2 的数组。</p>
	LockWaitTime []*int64 `json:"LockWaitTime,omitnil,omitempty" name:"LockWaitTime"`

	// <p>SQL 执行错误码，例如 0 表示成功。</p>
	ErrCode *string `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>错误信息。</p>
	ErrInfo *string `json:"ErrInfo,omitnil,omitempty" name:"ErrInfo"`

	// <p>数据库名列表。</p>
	DBName []*string `json:"DBName,omitnil,omitempty" name:"DBName"`

	// <p>用户名列表。</p>
	User []*string `json:"User,omitnil,omitempty" name:"User"`

	// <p>来源 IP 列表。</p>
	Host []*string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程 ID 列表。</p>
	ThreadId []*string `json:"ThreadId,omitnil,omitempty" name:"ThreadId"`

	// <p>代理节点 Host 列表。</p>
	ProxyHostList []*string `json:"ProxyHostList,omitnil,omitempty" name:"ProxyHostList"`

	// <p>后端 Set Host 列表。</p>
	SetHostList []*string `json:"SetHostList,omitnil,omitempty" name:"SetHostList"`

	// <p>后端 Set ID 列表。</p>
	SetIdList []*string `json:"SetIdList,omitnil,omitempty" name:"SetIdList"`

	// <p>多 SQL 关键词条件，JSON 字符串，内部为二维数组：第一级为 AND，第二级为 OR。注意云 API 平台不支持二维数组，此处用字符串承载，服务端自动解析。</p>
	MultiSql *string `json:"MultiSql,omitnil,omitempty" name:"MultiSql"`

	// <p>排除的多 SQL 关键词条件，JSON 字符串，结构同 MultiSql。</p>
	ExcludeMultiSql *string `json:"ExcludeMultiSql,omitnil,omitempty" name:"ExcludeMultiSql"`

	// <p>SQL 模板 ID。</p>
	SqlTemplateId *string `json:"SqlTemplateId,omitnil,omitempty" name:"SqlTemplateId"`

	// <p>SQL 开始时间，示例：2026-10-10 11:05:06.002211</p><p>参数格式：YYYY-MM-DD hh:mm:ss.SSSSSS</p>
	SqlStartTime *string `json:"SqlStartTime,omitnil,omitempty" name:"SqlStartTime"`

	// <p>查询 ID，关联查询时使用（LogType=All 时必填）。</p>
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`
}

type AuditProxyLogItem struct {
	// <p>SQL 执行时间点（格式化字符串，yyyy-MM-dd HH:mm:ss）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>集群 ID（dcdb/mariadb 集群标识，与 InstanceId 相同）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>影响行数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AffectRows *int64 `json:"AffectRows,omitnil,omitempty" name:"AffectRows"`

	// <p>是否自动提交。1 表示开启，0 表示关闭。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Autocommit *string `json:"Autocommit,omitnil,omitempty" name:"Autocommit"`

	// <p>MySQL 网络协议命令类型（如 COM_QUERY、COM_CONNECT 等）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ComType *string `json:"ComType,omitnil,omitempty" name:"ComType"`

	// <p>新建连接耗时。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConnTc *int64 `json:"ConnTc,omitnil,omitempty" name:"ConnTc"`

	// <p>后端 DB 实例地址（多个用英文逗号分隔）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DBHost *string `json:"DBHost,omitnil,omitempty" name:"DBHost"`

	// <p>SQL 执行所在的数据库名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DBName *string `json:"DBName,omitnil,omitempty" name:"DBName"`

	// <p>SQL 执行返回的错误码，0 表示成功。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrCode *string `json:"ErrCode,omitnil,omitempty" name:"ErrCode"`

	// <p>错误信息。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrInfo *string `json:"ErrInfo,omitnil,omitempty" name:"ErrInfo"`

	// <p>SQL 执行耗时（微秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecTime *int64 `json:"ExecTime,omitnil,omitempty" name:"ExecTime"`

	// <p>请求结束后仍占用的连接数（非事务请求通常为 0）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HoldConns *string `json:"HoldConns,omitnil,omitempty" name:"HoldConns"`

	// <p>客户端来源 IP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>是否开启全局一致性读（0 否、1 是）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Mc *string `json:"Mc,omitnil,omitempty" name:"Mc"`

	// <p>SQL 开始时间（微秒精度中的微秒部分）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlStartTimeUs *int64 `json:"SqlStartTimeUs,omitnil,omitempty" name:"SqlStartTimeUs"`

	// <p>本次请求新建的连接数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NewConnNum *int64 `json:"NewConnNum,omitnil,omitempty" name:"NewConnNum"`

	// <p>Proxy 代理节点地址。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProxyHost *string `json:"ProxyHost,omitnil,omitempty" name:"ProxyHost"`

	// <p>Proxy ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProxyId *string `json:"ProxyId,omitnil,omitempty" name:"ProxyId"`

	// <p>查询 ID（用于关联查询）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryId *string `json:"QueryId,omitnil,omitempty" name:"QueryId"`

	// <p>返回行数（扫描结果集行数）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SentRows *int64 `json:"SentRows,omitnil,omitempty" name:"SentRows"`

	// <p>是否为 Proxy 改写后的查询：0 原始查询，1 改写后查询。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Splited *int64 `json:"Splited,omitnil,omitempty" name:"Splited"`

	// <p>执行的 SQL 语句原文。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Sql *string `json:"Sql,omitnil,omitempty" name:"Sql"`

	// <p>SQL 模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// <p>SQL 模板 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTemplateId *string `json:"SqlTemplateId,omitnil,omitempty" name:"SqlTemplateId"`

	// <p>SQL 类型（如 Select、Insert、Create、Login、Set 等）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>涉及的表（多表以英文逗号分隔）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tables *string `json:"Tables,omitnil,omitempty" name:"Tables"`

	// <p>线程 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ThreadId *string `json:"ThreadId,omitnil,omitempty" name:"ThreadId"`

	// <p>SQL 开始时间（毫秒级时间戳）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlStartTime *int64 `json:"SqlStartTime,omitnil,omitempty" name:"SqlStartTime"`

	// <p>执行 SQL 的数据库用户名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>客户端连接的 HostPort。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HostPort *string `json:"HostPort,omitnil,omitempty" name:"HostPort"`

	// <p>Proxy 节点处理线程 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProxyThread *string `json:"ProxyThread,omitnil,omitempty" name:"ProxyThread"`

	// <p>后端 DB Host 数量。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DbHostNum *string `json:"DbHostNum,omitnil,omitempty" name:"DbHostNum"`

	// <p>业务码（由业务侧 SQL 注释中 i/o/p 等 KV 提取）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>业务标签（根据业务码后置补齐）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BusinessTag *string `json:"BusinessTag,omitnil,omitempty" name:"BusinessTag"`
}

type AutonomyActionVo struct {
	// 自治任务ID。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 自治事件ID。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 类型：支持RedisAutoScaleUp
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 自治任务触发时间。格式: "yyyy-MM-dd HH:mm:ss"
	TriggerTime *string `json:"TriggerTime,omitnil,omitempty" name:"TriggerTime"`

	// 自治任务创建时间。格式: "yyyy-MM-dd HH:mm:ss"
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 自治任务更新时间，格式: "yyyy-MM-dd HH:mm:ss"
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 自治任务完成时间。格式: "yyyy-MM-dd HH:mm:ss"
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// 剩余时间，单位：秒。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 触发原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 自治任务状态：RUNNING，FINISHED，TERMINATED，CANCELLED
	// 其中：
	// RUNNING    - 运行中  
	// FINISHED   - 已完成  
	// TERMINATED - 已终止  
	// CANCELLED  - 已取消  
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type AutonomyEventVo struct {
	// 自治事件ID。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 自治事件类型：支持RunningAutoRecovery，RedisAutoScale
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 自治事件状态：支持 RUNNING，FINISHED，TERMINATED
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 触发原因。	
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 自治任务触发时间。
	TriggerTime *int64 `json:"TriggerTime,omitnil,omitempty" name:"TriggerTime"`

	// 自治任务最后触发时间。
	LastTriggerTime *int64 `json:"LastTriggerTime,omitnil,omitempty" name:"LastTriggerTime"`

	// 自治任务创建时间。
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 自治任务更新时间。
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 自治任务完成时间；非结束状态的时候，该值无意义。
	FinishTime *int64 `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`
}

type AutonomyUserProfileInfo struct {
	// 是否开启自治。枚举值：true，false。
	// 其中：
	// true - 开启
	// false - 关闭
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 用户Uin。
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 内存上限。
	MemoryUpperLimit *int64 `json:"MemoryUpperLimit,omitnil,omitempty" name:"MemoryUpperLimit"`

	// 指标阈值规则。
	ThresholdRule *MetricThreshold `json:"ThresholdRule,omitnil,omitempty" name:"ThresholdRule"`

	// 自治功能类型。
	EnabledItems []*string `json:"EnabledItems,omitnil,omitempty" name:"EnabledItems"`
}

type BlockingChainNode struct {
	// <p>被阻塞会话 ID（对应 SQL Server sys.dm_exec_sessions.session_id，即 SPID）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSessionId *int64 `json:"BlockedSessionId,omitnil,omitempty" name:"BlockedSessionId"`

	// <p>被阻塞会话事务ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTransactionId *int64 `json:"BlockedTransactionId,omitnil,omitempty" name:"BlockedTransactionId"`

	// <p>被阻塞会话等待时长（毫秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedWaitTimeMs *int64 `json:"BlockedWaitTimeMs,omitnil,omitempty" name:"BlockedWaitTimeMs"`

	// <p>被阻塞会话正在等待的锁模式（SQL Server原生lock_mode枚举，常见取值：S、U、X、IS、IU、IX、SIU、SIX、UIX、Sch-S、Sch-M）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLockMode *string `json:"BlockedLockMode,omitnil,omitempty" name:"BlockedLockMode"`

	// <p>被阻塞会话等待资源。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedWaitResource *string `json:"BlockedWaitResource,omitnil,omitempty" name:"BlockedWaitResource"`

	// <p>被阻塞会话数据库用户。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLoginName *string `json:"BlockedLoginName,omitnil,omitempty" name:"BlockedLoginName"`

	// <p>被阻塞会话客户端主机。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedHostName *string `json:"BlockedHostName,omitnil,omitempty" name:"BlockedHostName"`

	// <p>被阻塞会话客户端应用名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedClientApp *string `json:"BlockedClientApp,omitnil,omitempty" name:"BlockedClientApp"`

	// <p>被阻塞会话运行时状态（SQL Server sys.dm_exec_sessions.status 文本），常见取值：running / sleeping / suspended / background。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedStatus *string `json:"BlockedStatus,omitnil,omitempty" name:"BlockedStatus"`

	// <p>被阻塞会话事务隔离级别（SQL Server 原生取值：read uncommitted / read committed / repeatable read / serializable / snapshot）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedIsolationLevel *string `json:"BlockedIsolationLevel,omitnil,omitempty" name:"BlockedIsolationLevel"`

	// <p>被阻塞会话当前显式事务名（XEvent transactionname）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTransactionName *string `json:"BlockedTransactionName,omitnil,omitempty" name:"BlockedTransactionName"`

	// <p>被阻塞会话当前显式事务嵌套层数（XEvent trancount）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTranCount *int64 `json:"BlockedTranCount,omitnil,omitempty" name:"BlockedTranCount"`

	// <p>被阻塞会话显式事务 BEGIN TRAN 时刻（XEvent lasttranstarted，SQL Server 服务端本地时区的 ISO 8601 字符串，无时区后缀）。多语句事务场景下比 lastbatchstarted 更稳定。咨视值 1900-01-01T00:00:00 表示未知。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLastTranStarted *string `json:"BlockedLastTranStarted,omitnil,omitempty" name:"BlockedLastTranStarted"`

	// <p>被阻塞会话正在执行的 SQL 原文（对应 DBCC INPUTBUFFER 返回内容，单条最长 16KB，超长截断）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedInputBuffer *string `json:"BlockedInputBuffer,omitnil,omitempty" name:"BlockedInputBuffer"`

	// <p>被阻塞SQL归一化模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSqlTemplate *string `json:"BlockedSqlTemplate,omitnil,omitempty" name:"BlockedSqlTemplate"`

	// <p>被阻塞SQL模板MD5。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSqlMd5 *string `json:"BlockedSqlMd5,omitnil,omitempty" name:"BlockedSqlMd5"`

	// <p>根因分类（继承自所属报告的rootCause）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootCause *string `json:"RootCause,omitnil,omitempty" name:"RootCause"`

	// <p>本节点上报事件时间（__time），格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReportTime *string `json:"ReportTime,omitnil,omitempty" name:"ReportTime"`

	// <p>本节点又阻塞的下级会话（可能为空）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Children []*BlockingChainNode `json:"Children,omitnil,omitempty" name:"Children"`
}

type BlockingChainTree struct {
	// <p>监控轮次ID（同一实例内唯一标识一次采集快照，同一快照可包含多棵独立阻塞树）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorLoop *string `json:"MonitorLoop,omitnil,omitempty" name:"MonitorLoop"`

	// <p>阻塞发生所在的数据库名称（整条链路隶属同一 database，放在树级返回一次即可）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// <p>头阻塞会话ID（对应 SQL Server sys.dm_exec_sessions.session_id，即 SPID）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSessionId *int64 `json:"BlockingSessionId,omitnil,omitempty" name:"BlockingSessionId"`

	// <p>头阻塞会话事务ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingTransactionId *int64 `json:"BlockingTransactionId,omitnil,omitempty" name:"BlockingTransactionId"`

	// <p>头阻塞会话数据库用户。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingLoginName *string `json:"BlockingLoginName,omitnil,omitempty" name:"BlockingLoginName"`

	// <p>头阻塞会话客户端主机。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingHostName *string `json:"BlockingHostName,omitnil,omitempty" name:"BlockingHostName"`

	// <p>头阻塞会话客户端应用名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingClientApp *string `json:"BlockingClientApp,omitnil,omitempty" name:"BlockingClientApp"`

	// <p>头阻塞会话运行时状态（SQL Server sys.dm_exec_sessions.status 文本），常见取值：running / sleeping / suspended / background。sleeping + BlockingTranCount&gt;0 是 C2_SLEEPING_UNCOMMITTED（休眠会话持未提交事务）的直接证据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingStatus *string `json:"BlockingStatus,omitnil,omitempty" name:"BlockingStatus"`

	// <p>头阻塞会话事务隔离级别（SQL Server 原生取值：read uncommitted / read committed / repeatable read / serializable / snapshot）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingIsolationLevel *string `json:"BlockingIsolationLevel,omitnil,omitempty" name:"BlockingIsolationLevel"`

	// <p>头阻塞会话当前显式事务嵌套层数（XEvent trancount）。&gt;0 表示持有显式事务；与 BlockingStatus=sleeping 组合是 C2_SLEEPING_UNCOMMITTED（休眠会话持未提交事务）的直接证据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingTranCount *int64 `json:"BlockingTranCount,omitnil,omitempty" name:"BlockingTranCount"`

	// <p>头阻塞会话正在执行的 SQL 原文（对应 DBCC INPUTBUFFER 返回内容，单条最长 16KB，超长截断）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingInputBuffer *string `json:"BlockingInputBuffer,omitnil,omitempty" name:"BlockingInputBuffer"`

	// <p>头阻塞SQL归一化模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSqlTemplate *string `json:"BlockingSqlTemplate,omitnil,omitempty" name:"BlockingSqlTemplate"`

	// <p>头阻塞SQL模板MD5。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSqlMd5 *string `json:"BlockingSqlMd5,omitnil,omitempty" name:"BlockingSqlMd5"`

	// <p>头阻塞会话自身的等待时长（毫秒，来自XML blocking-process/process的waittime属性）。多数场景为0。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingWaitTimeMs *int64 `json:"BlockingWaitTimeMs,omitnil,omitempty" name:"BlockingWaitTimeMs"`

	// <p>根因分类。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootCause *string `json:"RootCause,omitnil,omitempty" name:"RootCause"`

	// <p>根因分类的可读中文描述（服务端已完成中文化，前端可直接展示；与 RootCause 代号一一对应；未识别或空值统一返回“未识别”）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootCauseDesc *string `json:"RootCauseDesc,omitnil,omitempty" name:"RootCauseDesc"`

	// <p>该链路阻塞事件的起始时间（该树内__time最小值），格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>该链路阻塞事件的结束时间（该树内__time最大值），格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>该链路最长等待时长（毫秒），作为链路影响时长。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DurationMs *int64 `json:"DurationMs,omitnil,omitempty" name:"DurationMs"`

	// <p>该链路被阻塞会话数（等价于树节点数-1，即受影响会话数）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChainLength *int64 `json:"ChainLength,omitnil,omitempty" name:"ChainLength"`

	// <p>树深度（根节点为0，最长路径的深度）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ChainDepth *int64 `json:"ChainDepth,omitnil,omitempty" name:"ChainDepth"`

	// <p>被阻塞节点子树（可能为空，也可能多叉或多层）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Details []*BlockingChainNode `json:"Details,omitnil,omitempty" name:"Details"`
}

type BlockingLogItem struct {
	// <p>本条明细行上报时间（事件时间，__time；时区UTC+8），格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReportTime *string `json:"ReportTime,omitnil,omitempty" name:"ReportTime"`

	// <p>监控轮次ID（同一实例内唯一标识一次采集快照，可透传至DescribeBlockingLockTree下钻查看完整阻塞树）。文本承载数值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorLoop *string `json:"MonitorLoop,omitnil,omitempty" name:"MonitorLoop"`

	// <p>被阻塞方的等待时长（毫秒）。来源：Kafka顶层Fields.duration÷1000（微秒→毫秒），来自SQL Server内核XEvent事件的duration字段。与BlockedWaitTimeMs来源不同但通常非常接近（非严格相等，两者为同一事件的两个独立快照）；仅为OrderBy=durationMs排序别名保留。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DurationMs *int64 `json:"DurationMs,omitnil,omitempty" name:"DurationMs"`

	// <p>阻塞发生所在的数据库名称。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// <p>阻塞发生所在的数据库 ID（Fields.database_id，对应 SQL Server sys.databases.database_id）。可配合 DatabaseName 使用：ID 稳定、Name 易读；Name 在重命名场景下会变化，ID 则不会。采样为空时该字段不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseId *int64 `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>阻塞锁资源归属的对象 ID（Fields.object_id，对应 SQL Server sys.objects.object_id）。标识具体的表/视图/存储过程等用户对象；可结合 sys.objects 元数据查询对象名。采样为空时该字段不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ObjectId *int64 `json:"ObjectId,omitnil,omitempty" name:"ObjectId"`

	// <p>阻塞锁资源归属的索引 ID（Fields.index_id，对应 SQL Server sys.indexes.index_id）。常见取值：0=堆（无聚集索引）、1=聚集索引、&gt;1=非聚集索引；&gt;250 通常为系统内部索引（如全文/XML/空间索引），诊断时按&quot;是否为用户索引&quot;判断即可。采样为空时该字段不返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexId *int64 `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// <p>根因分类（与枚举BlockingRootCause一一对应）。取值：C1_LONG_QUERY=长查询正常运行阻塞；C2_SLEEPING_UNCOMMITTED=休眠会话且存在未提交事务；C3_CLIENT_NOT_FETCHING=客户端未取完结果行；C4_APP_DEADLOCK=应用层分布式死锁；C5_ROLLBACK=会话正在rollback；C6_ORPHAN_TRANSACTION=孤立事务；UNKNOWN=未识别。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootCause *string `json:"RootCause,omitnil,omitempty" name:"RootCause"`

	// <p>根因分类的可读中文描述（服务端已完成中文化，前端可直接展示；与RootCause代号一一对应，例如C1_LONG_QUERY→&quot;长查询正常运行阻塞，考虑优化SQL/索引&quot;，未识别或空值统一返回&quot;未识别&quot;）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RootCauseDesc *string `json:"RootCauseDesc,omitnil,omitempty" name:"RootCauseDesc"`

	// <p>头阻塞会话 ID（对应 SQL Server sys.dm_exec_sessions.session_id，即 SPID）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSessionId *int64 `json:"BlockingSessionId,omitnil,omitempty" name:"BlockingSessionId"`

	// <p>头阻塞会话数据库用户。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingLoginName *string `json:"BlockingLoginName,omitnil,omitempty" name:"BlockingLoginName"`

	// <p>头阻塞会话客户端主机。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingHostName *string `json:"BlockingHostName,omitnil,omitempty" name:"BlockingHostName"`

	// <p>头阻塞会话客户端应用名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingClientApp *string `json:"BlockingClientApp,omitnil,omitempty" name:"BlockingClientApp"`

	// <p>头阻塞会话运行时状态（SQL Server sys.dm_exec_sessions.status文本），常见取值：running / sleeping / suspended / background。sleeping+trancount&gt;0是C2_SLEEPING_UNCOMMITTED（休眠会话持未提交事务）的直接证据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingStatus *string `json:"BlockingStatus,omitnil,omitempty" name:"BlockingStatus"`

	// <p>头阻塞会话事务隔离级别（SQL Server原生取值：read uncommitted / read committed / repeatable read / serializable / snapshot）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingIsolationLevel *string `json:"BlockingIsolationLevel,omitnil,omitempty" name:"BlockingIsolationLevel"`

	// <p>头阻塞会话当前显式事务名（XEvent transactionname，如user_transaction / implicit_transaction）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingTransactionName *string `json:"BlockingTransactionName,omitnil,omitempty" name:"BlockingTransactionName"`

	// <p>头阻塞会话当前显式事务嵌套层数（XEvent trancount）。&gt;0表示持有显式事务；与BlockingStatus=sleeping组合是C2_SLEEPING_UNCOMMITTED（休眠会话持未提交事务）的直接证据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingTranCount *int64 `json:"BlockingTranCount,omitnil,omitempty" name:"BlockingTranCount"`

	// <p>头阻塞会话显式事务BEGIN TRAN时刻（XEvent lasttranstarted，SQL Server服务端本地时区的ISO 8601字符串，无时区后缀）。该字段代表事务持锁开始时刻：ReportTime-BlockingLastTranStarted≈事务持锁时长，用于C1_LONG_QUERY / C6_ORPHAN_TRANSACTION根因复核；在多语句事务场景下比lastbatchstarted更稳定（不会被每个新batch刷新）。值为空表示XML未提供该属性（blocking-process侧常见）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingLastTranStarted *string `json:"BlockingLastTranStarted,omitnil,omitempty" name:"BlockingLastTranStarted"`

	// <p>头阻塞会话正在执行的SQL原文（对应DBCC INPUTBUFFER返回内容，单条最长16KB，超长截断）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingInputBuffer *string `json:"BlockingInputBuffer,omitnil,omitempty" name:"BlockingInputBuffer"`

	// <p>头阻塞SQL归一化模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSqlTemplate *string `json:"BlockingSqlTemplate,omitnil,omitempty" name:"BlockingSqlTemplate"`

	// <p>头阻塞SQL模板MD5。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingSqlMd5 *string `json:"BlockingSqlMd5,omitnil,omitempty" name:"BlockingSqlMd5"`

	// <p>头阻塞会话持有或请求的锁模式（SQL Server原生lock_mode枚举；blocker通常不处于等锁状态，该字段多为空）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingLockMode *string `json:"BlockingLockMode,omitnil,omitempty" name:"BlockingLockMode"`

	// <p>头阻塞会话自身的等待时长（毫秒）。多数场景为0。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockingWaitTimeMs *int64 `json:"BlockingWaitTimeMs,omitnil,omitempty" name:"BlockingWaitTimeMs"`

	// <p>被阻塞会话 ID（对应 SQL Server sys.dm_exec_sessions.session_id，即 SPID）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSessionId *int64 `json:"BlockedSessionId,omitnil,omitempty" name:"BlockedSessionId"`

	// <p>被阻塞会话事务ID（SQL Server transaction_id，bigint）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTransactionId *int64 `json:"BlockedTransactionId,omitnil,omitempty" name:"BlockedTransactionId"`

	// <p>被阻塞会话等待时长（毫秒）。来源：XML &lt;blocked-process&gt;&lt;process waittime&gt;属性（来自ys.dm_os_waiting_tasks.wait_duration_ms在report生成瞬间的快照）。与DurationMs来源不同但通常非常接近；仅为OrderBy=blockedWaitTimeMs排序别名保留。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedWaitTimeMs *int64 `json:"BlockedWaitTimeMs,omitnil,omitempty" name:"BlockedWaitTimeMs"`

	// <p>被阻塞会话正在等待的锁模式（SQL Server原生lock_mode枚举，常见取值：S、U、X、IS、IU、IX、SIU、SIX、UIX、Sch-S、Sch-M）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLockMode *string `json:"BlockedLockMode,omitnil,omitempty" name:"BlockedLockMode"`

	// <p>被阻塞会话等待资源。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedWaitResource *string `json:"BlockedWaitResource,omitnil,omitempty" name:"BlockedWaitResource"`

	// <p>被阻塞会话数据库用户。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLoginName *string `json:"BlockedLoginName,omitnil,omitempty" name:"BlockedLoginName"`

	// <p>被阻塞会话客户端主机。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedHostName *string `json:"BlockedHostName,omitnil,omitempty" name:"BlockedHostName"`

	// <p>被阻塞会话客户端应用名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedClientApp *string `json:"BlockedClientApp,omitnil,omitempty" name:"BlockedClientApp"`

	// <p>被阻塞会话运行时状态（SQL Server sys.dm_exec_sessions.status文本），常见取值：running / sleeping / suspended / background。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedStatus *string `json:"BlockedStatus,omitnil,omitempty" name:"BlockedStatus"`

	// <p>被阻塞会话事务隔离级别（SQL Server原生取值：read uncommitted / read committed / repeatable read / serializable / snapshot）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedIsolationLevel *string `json:"BlockedIsolationLevel,omitnil,omitempty" name:"BlockedIsolationLevel"`

	// <p>被阻塞会话当前显式事务名（XEvent transactionname）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTransactionName *string `json:"BlockedTransactionName,omitnil,omitempty" name:"BlockedTransactionName"`

	// <p>被阻塞会话当前显式事务嵌套层数（XEvent trancount）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedTranCount *int64 `json:"BlockedTranCount,omitnil,omitempty" name:"BlockedTranCount"`

	// <p>被阻塞会话显式事务BEGIN TRAN时刻（XEvent lasttranstarted，SQL Server服务端本地时区的ISO 8601字符串，无时区后缀）。该字段代表事务开始时刻，在多语句事务场景下比lastbatchstarted更稳定。咨视值1900-01-01T00:00:00表示未知。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedLastTranStarted *string `json:"BlockedLastTranStarted,omitnil,omitempty" name:"BlockedLastTranStarted"`

	// <p>被阻塞会话正在执行的SQL原文（对应DBCC INPUTBUFFER返回内容，单条最长16KB，超长截断）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedInputBuffer *string `json:"BlockedInputBuffer,omitnil,omitempty" name:"BlockedInputBuffer"`

	// <p>被阻塞SQL归一化模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSqlTemplate *string `json:"BlockedSqlTemplate,omitnil,omitempty" name:"BlockedSqlTemplate"`

	// <p>被阻塞SQL模板MD5。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedSqlMd5 *string `json:"BlockedSqlMd5,omitnil,omitempty" name:"BlockedSqlMd5"`

	// <p>被阻塞方 blocked_process_report 原始 XML 文本（含完整执行计划、等待链、死锁明细等原始现场；字段体积较大，KB 级起步）。仅当请求参数 WithXml=true 时才返回；默认 false 时该字段省略，不出现在响应体中。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BlockedProcessXml *string `json:"BlockedProcessXml,omitnil,omitempty" name:"BlockedProcessXml"`
}

type BlockingTrendPoint struct {
	// <p>该 bucket 的实际聚合区间左端（含），格式：yyyy-MM-dd HH:mm:ss。聚合区间为前闭后开 [StartTime, EndTime)。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>该 bucket 的实际聚合区间右端（不含），格式：yyyy-MM-dd HH:mm:ss。即 StartTime + GranularityMs。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>该 bucket 内的阻塞 report 行数（底层 blocked_process_report 事件数），无数据 bucket 返回 0。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LockCount *int64 `json:"LockCount,omitnil,omitempty" name:"LockCount"`

	// <p>该 bucket 内观测到的不同 monitorLoop 数量（lock monitor 扫描快照数），无数据 bucket 返回 0。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MonitorLoopCount *int64 `json:"MonitorLoopCount,omitnil,omitempty" name:"MonitorLoopCount"`
}

// Predefined struct for user
type CancelDBAutonomyActionRequestParams struct {
	// 自治任务ID。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CancelDBAutonomyActionRequest struct {
	*tchttp.BaseRequest
	
	// 自治任务ID。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CancelDBAutonomyActionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDBAutonomyActionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ActionId")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelDBAutonomyActionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDBAutonomyActionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelDBAutonomyActionResponse struct {
	*tchttp.BaseResponse
	Response *CancelDBAutonomyActionResponseParams `json:"Response"`
}

func (r *CancelDBAutonomyActionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDBAutonomyActionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDBAutonomyEventRequestParams struct {
	// 自治事件ID。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CancelDBAutonomyEventRequest struct {
	*tchttp.BaseRequest
	
	// 自治事件ID。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CancelDBAutonomyEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDBAutonomyEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EventId")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelDBAutonomyEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDBAutonomyEventResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelDBAutonomyEventResponse struct {
	*tchttp.BaseResponse
	Response *CancelDBAutonomyEventResponseParams `json:"Response"`
}

func (r *CancelDBAutonomyEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDBAutonomyEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelKillTaskRequestParams struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CancelKillTaskRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CancelKillTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelKillTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelKillTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelKillTaskResponseParams struct {
	// kill会话任务终止成功返回1。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelKillTaskResponse struct {
	*tchttp.BaseResponse
	Response *CancelKillTaskResponseParams `json:"Response"`
}

func (r *CancelKillTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelKillTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelRedisBigKeyAnalysisTasksRequestParams struct {
	// 自治任务ID。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CancelRedisBigKeyAnalysisTasksRequest struct {
	*tchttp.BaseRequest
	
	// 自治任务ID。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CancelRedisBigKeyAnalysisTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRedisBigKeyAnalysisTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AsyncRequestIds")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelRedisBigKeyAnalysisTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelRedisBigKeyAnalysisTasksResponseParams struct {
	// 终止大Key任务结果；0-成功。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelRedisBigKeyAnalysisTasksResponse struct {
	*tchttp.BaseResponse
	Response *CancelRedisBigKeyAnalysisTasksResponseParams `json:"Response"`
}

func (r *CancelRedisBigKeyAnalysisTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelRedisBigKeyAnalysisTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CloseAuditServiceRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type CloseAuditServiceRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *CloseAuditServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseAuditServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CloseAuditServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CloseAuditServiceResponseParams struct {
	// 0-关闭审计成功，非0关闭审计失败。
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CloseAuditServiceResponse struct {
	*tchttp.BaseResponse
	Response *CloseAuditServiceResponseParams `json:"Response"`
}

func (r *CloseAuditServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseAuditServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CmdCostGroup struct {
	// 该延迟区间内命令数占总命令数百分比
	Percent *float64 `json:"Percent,omitnil,omitempty" name:"Percent"`

	// 延迟区间上界，单位ms
	CostUpperLimit *string `json:"CostUpperLimit,omitnil,omitempty" name:"CostUpperLimit"`

	// 延迟区间下界，单位ms
	CostLowerLimit *string `json:"CostLowerLimit,omitnil,omitempty" name:"CostLowerLimit"`

	// 该延迟区间内命令次数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type CmdPerfInfo struct {
	// redis命令
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 监控数据
	SeriesData *MonitorMetricSeriesData `json:"SeriesData,omitnil,omitempty" name:"SeriesData"`
}

type ContactItem struct {
	// 联系人id。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 联系人姓名。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 联系人绑定的邮箱。
	Mail *string `json:"Mail,omitnil,omitempty" name:"Mail"`
}

// Predefined struct for user
type CreateAuditLogFileRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 过滤条件。可按设置的过滤条件过滤日志。
	Filter *AuditLogFilter `json:"Filter,omitnil,omitempty" name:"Filter"`
}

type CreateAuditLogFileRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 过滤条件。可按设置的过滤条件过滤日志。
	Filter *AuditLogFilter `json:"Filter,omitnil,omitempty" name:"Filter"`
}

func (r *CreateAuditLogFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAuditLogFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAuditLogFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAuditLogFileResponseParams struct {
	// 审计日志文件下载的任务ID
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAuditLogFileResponse struct {
	*tchttp.BaseResponse
	Response *CreateAuditLogFileResponseParams `json:"Response"`
}

func (r *CreateAuditLogFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAuditLogFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportTaskRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。TDSQL MySQL数据库类型，实例ID应填写为“实例ID&amp;分片ID”的格式。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2020-11-08T14:00:00+08:00”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，如“2020-11-09T14:00:00+08:00”。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否发送邮件: 0 - 否，1 - 是。</p>
	SendMailFlag *int64 `json:"SendMailFlag,omitnil,omitempty" name:"SendMailFlag"`

	// <p>接收邮件的联系人ID数组。</p>
	ContactPerson []*int64 `json:"ContactPerson,omitnil,omitempty" name:"ContactPerson"`

	// <p>接收邮件的联系组ID数组。</p>
	ContactGroup []*int64 `json:"ContactGroup,omitnil,omitempty" name:"ContactGroup"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;mariadb&quot; - 云数据库 MariaDB，&quot;dcdb&quot; - 云数据库 TDSQL MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CreateDBDiagReportTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。TDSQL MySQL数据库类型，实例ID应填写为“实例ID&amp;分片ID”的格式。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2020-11-08T14:00:00+08:00”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，如“2020-11-09T14:00:00+08:00”。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否发送邮件: 0 - 否，1 - 是。</p>
	SendMailFlag *int64 `json:"SendMailFlag,omitnil,omitempty" name:"SendMailFlag"`

	// <p>接收邮件的联系人ID数组。</p>
	ContactPerson []*int64 `json:"ContactPerson,omitnil,omitempty" name:"ContactPerson"`

	// <p>接收邮件的联系组ID数组。</p>
	ContactGroup []*int64 `json:"ContactGroup,omitnil,omitempty" name:"ContactGroup"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;mariadb&quot; - 云数据库 MariaDB，&quot;dcdb&quot; - 云数据库 TDSQL MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CreateDBDiagReportTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "SendMailFlag")
	delete(f, "ContactPerson")
	delete(f, "ContactGroup")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDBDiagReportTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportTaskResponseParams struct {
	// <p>异步任务的请求 ID，可使用此 ID 查询异步任务的执行结果。</p>
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDBDiagReportTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateDBDiagReportTaskResponseParams `json:"Response"`
}

func (r *CreateDBDiagReportTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportUrlRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 示例值：cdb-dctw4edd
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 健康报告相应的任务ID，可通过[DescribeDBDiagReportTasks](https://cloud.tencent.com/document/product/1130/54873)查询。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CreateDBDiagReportUrlRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 示例值：cdb-dctw4edd
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 健康报告相应的任务ID，可通过[DescribeDBDiagReportTasks](https://cloud.tencent.com/document/product/1130/54873)查询。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CreateDBDiagReportUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AsyncRequestId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDBDiagReportUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportUrlResponseParams struct {
	// 健康报告浏览地址。
	ReportUrl *string `json:"ReportUrl,omitnil,omitempty" name:"ReportUrl"`

	// 健康报告浏览地址到期时间戳（秒）。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDBDiagReportUrlResponse struct {
	*tchttp.BaseResponse
	Response *CreateDBDiagReportUrlResponseParams `json:"Response"`
}

func (r *CreateDBDiagReportUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportUrlsRequestParams struct {
	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;postgres&quot; - 云数据库 PostgreSQL。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>异步任务ID列表。</p>
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`
}

type CreateDBDiagReportUrlsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;postgres&quot; - 云数据库 PostgreSQL。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>异步任务ID列表。</p>
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`
}

func (r *CreateDBDiagReportUrlsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportUrlsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "AsyncRequestIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDBDiagReportUrlsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDBDiagReportUrlsResponseParams struct {
	// <p>URL条目总数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>报告URL信息列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Items []*DiagReportUrlItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDBDiagReportUrlsResponse struct {
	*tchttp.BaseResponse
	Response *CreateDBDiagReportUrlsResponseParams `json:"Response"`
}

func (r *CreateDBDiagReportUrlsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDBDiagReportUrlsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIgnoreDiagRecordRequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，取值：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、dcdb（TDSQL MySQL 版）、mariadb（TDSQL MariaDB 版）、redis（云数据库 Redis）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>诊断项名称，用于指定需要忽略或取消忽略的诊断事件类型。</p>
	DiagItem *string `json:"DiagItem,omitnil,omitempty" name:"DiagItem"`

	// <p>忽略状态，取值：1（取消忽略），2（忽略）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type CreateIgnoreDiagRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，取值：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、dcdb（TDSQL MySQL 版）、mariadb（TDSQL MariaDB 版）、redis（云数据库 Redis）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>诊断项名称，用于指定需要忽略或取消忽略的诊断事件类型。</p>
	DiagItem *string `json:"DiagItem,omitnil,omitempty" name:"DiagItem"`

	// <p>忽略状态，取值：1（取消忽略），2（忽略）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *CreateIgnoreDiagRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIgnoreDiagRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "DiagItem")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateIgnoreDiagRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateIgnoreDiagRecordResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateIgnoreDiagRecordResponse struct {
	*tchttp.BaseResponse
	Response *CreateIgnoreDiagRecordResponseParams `json:"Response"`
}

func (r *CreateIgnoreDiagRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateIgnoreDiagRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKillTaskRequestParams struct {
	// kill会话任务的关联实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务持续时间，单位秒，手动关闭任务传-1。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 任务过滤条件，客户端IP。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 任务过滤条件，数据库库名,多个","隔开。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// 任务过滤条件，相关命令，多个","隔开。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 任务过滤条件，支持单条件前缀匹配。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// 任务过滤条件，支持多个关键字匹配，与Info参数互斥。
	Infos []*string `json:"Infos,omitnil,omitempty" name:"Infos"`

	// 任务过滤条件，用户类型。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 任务过滤条件，会话持续时长，单位秒。
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CreateKillTaskRequest struct {
	*tchttp.BaseRequest
	
	// kill会话任务的关联实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务持续时间，单位秒，手动关闭任务传-1。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 任务过滤条件，客户端IP。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 任务过滤条件，数据库库名,多个","隔开。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// 任务过滤条件，相关命令，多个","隔开。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 任务过滤条件，支持单条件前缀匹配。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// 任务过滤条件，支持多个关键字匹配，与Info参数互斥。
	Infos []*string `json:"Infos,omitnil,omitempty" name:"Infos"`

	// 任务过滤条件，用户类型。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 任务过滤条件，会话持续时长，单位秒。
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CreateKillTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKillTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Duration")
	delete(f, "Host")
	delete(f, "DB")
	delete(f, "Command")
	delete(f, "Info")
	delete(f, "Infos")
	delete(f, "User")
	delete(f, "Time")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateKillTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKillTaskResponseParams struct {
	// kill会话任务创建成功返回1
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateKillTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateKillTaskResponseParams `json:"Response"`
}

func (r *CreateKillTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKillTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMailProfileRequestParams struct {
	// 邮件配置内容。
	ProfileInfo *ProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`

	// 配置级别，支持值包括："User" - 用户级别，"Instance" - 实例级别，其中数据库巡检邮件配置为用户级别，定期生成邮件配置为实例级别。
	ProfileLevel *string `json:"ProfileLevel,omitnil,omitempty" name:"ProfileLevel"`

	// 配置名称，需要保持唯一性，数据库巡检邮件配置名称自拟；定期生成邮件配置命名格式："scheduler_" + {instanceId}，如"scheduler_cdb-test"。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 配置类型，支持值包括："dbScan_mail_configuration" - 数据库巡检邮件配置，"scheduler_mail_configuration" - 定期生成邮件配置。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 配置绑定的实例ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。当配置级别为"Instance"时需要传入且只能为一个实例；当配置级别为“User”时，此参数不填。
	BindInstanceIds []*string `json:"BindInstanceIds,omitnil,omitempty" name:"BindInstanceIds"`
}

type CreateMailProfileRequest struct {
	*tchttp.BaseRequest
	
	// 邮件配置内容。
	ProfileInfo *ProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`

	// 配置级别，支持值包括："User" - 用户级别，"Instance" - 实例级别，其中数据库巡检邮件配置为用户级别，定期生成邮件配置为实例级别。
	ProfileLevel *string `json:"ProfileLevel,omitnil,omitempty" name:"ProfileLevel"`

	// 配置名称，需要保持唯一性，数据库巡检邮件配置名称自拟；定期生成邮件配置命名格式："scheduler_" + {instanceId}，如"scheduler_cdb-test"。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 配置类型，支持值包括："dbScan_mail_configuration" - 数据库巡检邮件配置，"scheduler_mail_configuration" - 定期生成邮件配置。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 配置绑定的实例ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。当配置级别为"Instance"时需要传入且只能为一个实例；当配置级别为“User”时，此参数不填。
	BindInstanceIds []*string `json:"BindInstanceIds,omitnil,omitempty" name:"BindInstanceIds"`
}

func (r *CreateMailProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMailProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProfileInfo")
	delete(f, "ProfileLevel")
	delete(f, "ProfileName")
	delete(f, "ProfileType")
	delete(f, "Product")
	delete(f, "BindInstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMailProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMailProfileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMailProfileResponse struct {
	*tchttp.BaseResponse
	Response *CreateMailProfileResponseParams `json:"Response"`
}

func (r *CreateMailProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMailProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMongoDBKillTaskRequestParams struct {
	// kill会话任务的关联实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务持续时间，单位秒，手动关闭任务传-1。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 任务过滤条件，客户端IP。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 命名空间
	DB []*string `json:"DB,omitnil,omitempty" name:"DB"`

	// update,insert,query,getmore,remove,killcursors,command,compressed,none
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// kill任务过滤条件，会话持续时长，单位秒。
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`
}

type CreateMongoDBKillTaskRequest struct {
	*tchttp.BaseRequest
	
	// kill会话任务的关联实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务持续时间，单位秒，手动关闭任务传-1。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 任务过滤条件，客户端IP。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 命名空间
	DB []*string `json:"DB,omitnil,omitempty" name:"DB"`

	// update,insert,query,getmore,remove,killcursors,command,compressed,none
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// kill任务过滤条件，会话持续时长，单位秒。
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`
}

func (r *CreateMongoDBKillTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMongoDBKillTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Duration")
	delete(f, "Product")
	delete(f, "Host")
	delete(f, "DB")
	delete(f, "Type")
	delete(f, "Time")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMongoDBKillTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMongoDBKillTaskResponseParams struct {
	// kill会话任务创建成功返回1
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 异常信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	ErrorMsg *string `json:"ErrorMsg,omitnil,omitempty" name:"ErrorMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMongoDBKillTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateMongoDBKillTaskResponseParams `json:"Response"`
}

func (r *CreateMongoDBKillTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMongoDBKillTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProxySessionKillTaskRequestParams struct {
	// 实例 ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实列代理ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`
}

type CreateProxySessionKillTaskRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实列代理ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`
}

func (r *CreateProxySessionKillTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProxySessionKillTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "InstanceProxyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProxySessionKillTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProxySessionKillTaskResponseParams struct {
	// 创建 kill 会话任务返回的异步任务 id
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProxySessionKillTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateProxySessionKillTaskResponseParams `json:"Response"`
}

func (r *CreateProxySessionKillTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProxySessionKillTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRedisBigKeyAnalysisTaskRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括 &quot;redis&quot; - 云数据库 Redis。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>分片节点序号列表。当列表为空时，选择所有分片节点。</p>
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`

	// <p>Top Key前缀的分隔符列表。<br>目前仅支持以下分割符：[&quot;,&quot;, &quot;;&quot;, &quot;:&quot;, &quot;_&quot;, &quot;-&quot;, &quot;+&quot;, &quot;@&quot;, &quot;=&quot;, &quot;|&quot;, &quot;#&quot;, &quot;.&quot;]，当列表为空时，默认选择所有分隔符。</p>
	KeyDelimiterList []*string `json:"KeyDelimiterList,omitnil,omitempty" name:"KeyDelimiterList"`

	// <p>历史备份文件ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`
}

type CreateRedisBigKeyAnalysisTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括 &quot;redis&quot; - 云数据库 Redis。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>分片节点序号列表。当列表为空时，选择所有分片节点。</p>
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`

	// <p>Top Key前缀的分隔符列表。<br>目前仅支持以下分割符：[&quot;,&quot;, &quot;;&quot;, &quot;:&quot;, &quot;_&quot;, &quot;-&quot;, &quot;+&quot;, &quot;@&quot;, &quot;=&quot;, &quot;|&quot;, &quot;#&quot;, &quot;.&quot;]，当列表为空时，默认选择所有分隔符。</p>
	KeyDelimiterList []*string `json:"KeyDelimiterList,omitnil,omitempty" name:"KeyDelimiterList"`

	// <p>历史备份文件ID</p>
	BackupId *string `json:"BackupId,omitnil,omitempty" name:"BackupId"`
}

func (r *CreateRedisBigKeyAnalysisTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRedisBigKeyAnalysisTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "ShardIds")
	delete(f, "KeyDelimiterList")
	delete(f, "BackupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateRedisBigKeyAnalysisTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateRedisBigKeyAnalysisTaskResponseParams struct {
	// <p>异步任务ID。</p>
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateRedisBigKeyAnalysisTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateRedisBigKeyAnalysisTaskResponseParams `json:"Response"`
}

func (r *CreateRedisBigKeyAnalysisTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateRedisBigKeyAnalysisTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSchedulerMailProfileRequestParams struct {
	// 取值范围1-7，分别代表周一至周日。
	WeekConfiguration []*int64 `json:"WeekConfiguration,omitnil,omitempty" name:"WeekConfiguration"`

	// 邮件配置内容。
	ProfileInfo *ProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`

	// 配置名称，需要保持唯一性，定期生成邮件配置命名格式："scheduler_" + {instanceId}，如"scheduler_cdb-test"。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 配置订阅的实例ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	BindInstanceId *string `json:"BindInstanceId,omitnil,omitempty" name:"BindInstanceId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CreateSchedulerMailProfileRequest struct {
	*tchttp.BaseRequest
	
	// 取值范围1-7，分别代表周一至周日。
	WeekConfiguration []*int64 `json:"WeekConfiguration,omitnil,omitempty" name:"WeekConfiguration"`

	// 邮件配置内容。
	ProfileInfo *ProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`

	// 配置名称，需要保持唯一性，定期生成邮件配置命名格式："scheduler_" + {instanceId}，如"scheduler_cdb-test"。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 配置订阅的实例ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	BindInstanceId *string `json:"BindInstanceId,omitnil,omitempty" name:"BindInstanceId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，"mariadb" - 云数据库 MariaDB，"dcdb" - 云数据库 TDSQL MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CreateSchedulerMailProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSchedulerMailProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "WeekConfiguration")
	delete(f, "ProfileInfo")
	delete(f, "ProfileName")
	delete(f, "BindInstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSchedulerMailProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSchedulerMailProfileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSchedulerMailProfileResponse struct {
	*tchttp.BaseResponse
	Response *CreateSchedulerMailProfileResponseParams `json:"Response"`
}

func (r *CreateSchedulerMailProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSchedulerMailProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSecurityAuditLogExportTaskRequestParams struct {
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 导出日志开始时间，例如2020-12-28 00:00:00。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 导出日志结束时间，例如2020-12-28 01:00:00。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 日志风险等级列表，支持值包括：0 无风险；1 低风险；2 中风险；3 高风险。
	DangerLevels []*int64 `json:"DangerLevels,omitnil,omitempty" name:"DangerLevels"`
}

type CreateSecurityAuditLogExportTaskRequest struct {
	*tchttp.BaseRequest
	
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 导出日志开始时间，例如2020-12-28 00:00:00。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 导出日志结束时间，例如2020-12-28 01:00:00。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 日志风险等级列表，支持值包括：0 无风险；1 低风险；2 中风险；3 高风险。
	DangerLevels []*int64 `json:"DangerLevels,omitnil,omitempty" name:"DangerLevels"`
}

func (r *CreateSecurityAuditLogExportTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecurityAuditLogExportTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecAuditGroupId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "DangerLevels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSecurityAuditLogExportTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSecurityAuditLogExportTaskResponseParams struct {
	// 日志导出任务Id。
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSecurityAuditLogExportTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateSecurityAuditLogExportTaskResponseParams `json:"Response"`
}

func (r *CreateSecurityAuditLogExportTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecurityAuditLogExportTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSqlFilterRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// SQL语句的类型，取值包括SELECT, UPDATE, DELETE, INSERT, REPLACE。
	// 其中：
	// SELECT   - 查询  
	// UPDATE   - 更新  
	// DELETE   - 删除  
	// INSERT   - 插入  
	// REPLACE  - 替换
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// 关键字，用于筛选SQL语句，多个关键字用英文逗号分隔，逗号不能作为关键词，多个关键词之间的关系为“逻辑与”。
	FilterKey *string `json:"FilterKey,omitnil,omitempty" name:"FilterKey"`

	// 最大并发度，取值不能小于0，如果该值设为 0，则表示限制所有匹配的SQL执行。
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// 限流时长，单位秒，支持-1和小于2147483647的正整数，-1表示永不过期。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type CreateSqlFilterRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// SQL语句的类型，取值包括SELECT, UPDATE, DELETE, INSERT, REPLACE。
	// 其中：
	// SELECT   - 查询  
	// UPDATE   - 更新  
	// DELETE   - 删除  
	// INSERT   - 插入  
	// REPLACE  - 替换
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// 关键字，用于筛选SQL语句，多个关键字用英文逗号分隔，逗号不能作为关键词，多个关键词之间的关系为“逻辑与”。
	FilterKey *string `json:"FilterKey,omitnil,omitempty" name:"FilterKey"`

	// 最大并发度，取值不能小于0，如果该值设为 0，则表示限制所有匹配的SQL执行。
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// 限流时长，单位秒，支持-1和小于2147483647的正整数，-1表示永不过期。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *CreateSqlFilterRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSqlFilterRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SqlType")
	delete(f, "FilterKey")
	delete(f, "MaxConcurrency")
	delete(f, "Duration")
	delete(f, "SessionToken")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSqlFilterRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSqlFilterResponseParams struct {
	// 限流任务ID。
	FilterId *int64 `json:"FilterId,omitnil,omitempty" name:"FilterId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSqlFilterResponse struct {
	*tchttp.BaseResponse
	Response *CreateSqlFilterResponseParams `json:"Response"`
}

func (r *CreateSqlFilterResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSqlFilterResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTableSpaceDataRefreshTaskV2RequestParams struct {
	// <p>服务产品类型，mysql, cynosdb, dcdb, mariadb, postgres, mongodb, tdstore, sqlserver</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>数据库名（SchemaName）。与 TableName 同时传入时执行单库刷新（仅刷新指定表）。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（TableName）。与 TableSchema 同时传入时执行单库刷新；支持逗号分隔多个表名，</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>集群 ID（dcdb 产品场景使用，与 InstanceId 二选一）。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>InstanceId（字段详细说明待补充）</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type CreateTableSpaceDataRefreshTaskV2Request struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型，mysql, cynosdb, dcdb, mariadb, postgres, mongodb, tdstore, sqlserver</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>数据库名（SchemaName）。与 TableName 同时传入时执行单库刷新（仅刷新指定表）。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（TableName）。与 TableSchema 同时传入时执行单库刷新；支持逗号分隔多个表名，</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>集群 ID（dcdb 产品场景使用，与 InstanceId 二选一）。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>InstanceId（字段详细说明待补充）</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *CreateTableSpaceDataRefreshTaskV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTableSpaceDataRefreshTaskV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "TableSchema")
	delete(f, "TableName")
	delete(f, "ClusterId")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTableSpaceDataRefreshTaskV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTableSpaceDataRefreshTaskV2ResponseParams struct {
	// <p>AsyncRequestId（字段详细说明待补充）</p>
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTableSpaceDataRefreshTaskV2Response struct {
	*tchttp.BaseResponse
	Response *CreateTableSpaceDataRefreshTaskV2ResponseParams `json:"Response"`
}

func (r *CreateTableSpaceDataRefreshTaskV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTableSpaceDataRefreshTaskV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserAutonomyProfileRequestParams struct {
	// 配置类型，为需要配置的功能枚举值，目前包含以下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 自治功能相关配置，标准JSON字符串格式。
	ProfileInfo *string `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`
}

type CreateUserAutonomyProfileRequest struct {
	*tchttp.BaseRequest
	
	// 配置类型，为需要配置的功能枚举值，目前包含以下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 自治功能相关配置，标准JSON字符串格式。
	ProfileInfo *string `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`
}

func (r *CreateUserAutonomyProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserAutonomyProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProfileType")
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "ProfileInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserAutonomyProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserAutonomyProfileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserAutonomyProfileResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserAutonomyProfileResponseParams `json:"Response"`
}

func (r *CreateUserAutonomyProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserAutonomyProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeadLockLogItem struct {
	// <p>实例 ID，例如 mssql-ks3s56dj。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>时间字段来源。XML_EVENT 表示时间来自 xml_deadlock_report 的引擎打点；OBSERVED_LOG 表示时间来自 chain/lock 观测记录（partial 事件）。</p>
	TimestampSource *string `json:"TimestampSource,omitnil,omitempty" name:"TimestampSource"`

	// <p>降级原因码。IsPartial=true 时值为 XML_NOT_AVAILABLE；否则为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PartialReasonCode *string `json:"PartialReasonCode,omitnil,omitempty" name:"PartialReasonCode"`

	// <p>被回滚的进程内部指针列表，例如 process260256c7468。与 Resources.Owners/Waiters.ProcessId 对齐，可用于死锁环节点定位。</p>
	VictimProcessIds []*string `json:"VictimProcessIds,omitnil,omitempty" name:"VictimProcessIds"`

	// <p>原始负载是否被上游截断。true 表示 XmlReport 或 chain/lock payload 有过截断，会影响诊断可信度。</p>
	PayloadTruncated *bool `json:"PayloadTruncated,omitnil,omitempty" name:"PayloadTruncated"`

	// <p>组成本事件的所有 XEvent 原始消息 UUID 列表（去重后按字典序排序），用于多源溯源、审计、补数。</p>
	SourceUuids []*string `json:"SourceUuids,omitnil,omitempty" name:"SourceUuids"`

	// <p>实际可归因（有 TransactionId）的事务数量。</p>
	ObservedTransactionCount *int64 `json:"ObservedTransactionCount,omitnil,omitempty" name:"ObservedTransactionCount"`

	// <p>死锁发生时间。ISO-8601 带偏移格式，例如 2026-09-16T06:58:52.611+00:00。来源于 XEvent 原始 timestamp。</p>
	EventTimestamp *string `json:"EventTimestamp,omitnil,omitempty" name:"EventTimestamp"`

	// <p>死锁图完整性。COMPLETE 表示成功装配 xml_deadlock_report；MISSING 表示无 xml 只有 chain/lock 消息（对应 IsPartial=true）。</p>
	GraphStatus *string `json:"GraphStatus,omitnil,omitempty" name:"GraphStatus"`

	// <p>本次响应中是否内联了原始死锁 XML。仅当请求参数 IncludeXml=true 且事件为 COMPLETE 时为 true。</p>
	XmlIncluded *bool `json:"XmlIncluded,omitnil,omitempty" name:"XmlIncluded"`

	// <p>参与死锁的进程总数。2 方死锁最常见，N 方死锁更严重。</p>
	ProcessCount *int64 `json:"ProcessCount,omitnil,omitempty" name:"ProcessCount"`

	// <p>参与死锁的事务列表（按 IsVictim=true 排前、TransactionId 升序）。每个事务下可能有多个 Session（例如并行执行 worker）。</p>
	Transactions []*DeadlockTransaction `json:"Transactions,omitnil,omitempty" name:"Transactions"`

	// <p>引擎内的死锁编号，例如 84。与 SQL Server 端 xml_deadlock_report 对齐。同实例短期内可辨识，重启后会复用。若上游数据缺失则为 null。</p>
	DeadlockId *string `json:"DeadlockId,omitnil,omitempty" name:"DeadlockId"`

	// <p>原始 SQL Server 死锁图 XML 字符串（xml_deadlock_report 输出）。IncludeXml=false 或事件为 partial 时为 null。可用于前端直接绘制死锁环、AI 深度诊断，或落到对象存储做冷归档。</p>
	XmlReport *string `json:"XmlReport,omitnil,omitempty" name:"XmlReport"`

	// <p>原始 XML 字节数，用于采集侧健康度评估。partial 事件为 null。</p>
	OriginalXmlBytes *int64 `json:"OriginalXmlBytes,omitnil,omitempty" name:"OriginalXmlBytes"`

	// <p>被 SQL Server 选中回滚的会话 SPID 列表（去重）。DBA 复盘定位牺牲者的核心字段。</p>
	VictimSessionIds []*int64 `json:"VictimSessionIds,omitnil,omitempty" name:"VictimSessionIds"`

	// <p>是否为降级 partial 事件。true 表示无 xml_deadlock_report，Transactions/Resources 只能从 chain/lock 消息尽力还原。AI 诊断前建议过滤 IsPartial=true 的记录。</p>
	IsPartial *bool `json:"IsPartial,omitnil,omitempty" name:"IsPartial"`

	// <p>涉及的数据库名去重列表，用于分库聚合与影响范围判断。</p>
	DatabaseNames []*string `json:"DatabaseNames,omitnil,omitempty" name:"DatabaseNames"`

	// <p>事件唯一 ID，格式为 xml:&lt;uuid&gt; 或 partial:&lt;uuid&gt;。前缀 xml 表示由 xml_deadlock_report 装配的完整事件；partial 表示只有 chain/lock 消息的降级事件。可作为幂等主键。</p>
	EventId *string `json:"EventId,omitnil,omitempty" name:"EventId"`

	// <p>死锁事件级签名（SHA-1 前 16 位）。基于参与死锁的所有锁资源三元组 (Kind, ObjectName, IndexName, Mode) 排序后计算，用于聚合相同锁冲突模式的死锁模板。partial 事件无 Resources 时为 null。</p>
	DeadlockSignature *string `json:"DeadlockSignature,omitnil,omitempty" name:"DeadlockSignature"`

	// <p>死锁涉及的锁资源节点列表。每个资源节点有若干 Owners（持有边）与 Waiters（等待边），二者组合构成死锁环。partial 事件为空数组。</p>
	Resources []*DeadlockResource `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>XE 辅助事件（chain/lock）与 XML 图的关联状态。MATCHED 表示至少一个 chain/lock 消息已关联到该 xml；UNMATCHED 表示只有孤立 xml 或降级 partial 事件。</p>
	AssociationStatus *string `json:"AssociationStatus,omitnil,omitempty" name:"AssociationStatus"`

	// <p>参与死锁的事务总数（有 TransactionId 的会话按事务分组后的数量）。当存在无 TransactionId 的会话时为 null，通过 ObservedTransactionCount 与该字段的差值可以判断归因缺失情况。</p>
	TransactionCount *int64 `json:"TransactionCount,omitnil,omitempty" name:"TransactionCount"`
}

type DeadlockFrame struct {
	// <p>帧对应的行号（存储过程内的行号）。</p>
	Line *int64 `json:"Line,omitnil,omitempty" name:"Line"`

	// <p>语句在存储过程文本内的起始字节偏移。</p>
	StatementStart *int64 `json:"StatementStart,omitnil,omitempty" name:"StatementStart"`

	// <p>存储过程名。adhoc 表示动态 SQL、非存过。</p>
	ProcName *string `json:"ProcName,omitnil,omitempty" name:"ProcName"`

	// <p>SQL 句柄（0x 十六进制字节），用于拉取具体语句文本和关联执行计划。</p>
	SqlHandle *string `json:"SqlHandle,omitnil,omitempty" name:"SqlHandle"`

	// <p>语句在存储过程文本内的结束字节偏移。StatementStart/StatementEnd 组合用于精确切片。</p>
	StatementEnd *int64 `json:"StatementEnd,omitnil,omitempty" name:"StatementEnd"`
}

type DeadlockResource struct {
	// <p>锁资源对应的索引名。keylock/ridlock 尤为重要，可判断索引设计是否合理。</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>分区 HoBT ID（从 Attributes.hobtid 抽出）。分区表死锁排查必需字段，可定位到具体物理分区。</p>
	PartitionId *string `json:"PartitionId,omitnil,omitempty" name:"PartitionId"`

	// <p>等待该锁资源的进程列表（死锁环的等待边）。</p>
	Waiters []*WaiterItem `json:"Waiters,omitnil,omitempty" name:"Waiters"`

	// <p>锁资源类型。常见值：keylock / pagelock / objectlock / ridlock / applicationlock / exchangeEvent 等。</p>
	Kind *string `json:"Kind,omitnil,omitempty" name:"Kind"`

	// <p>锁模式。常见值：X（排他）/ U（更新）/ S（共享）/ IX / IU / RangeS-U / RangeX-X 等。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>关联对象 ID（从 Attributes.associatedObjectId 抽出）。ObjectName 为空时可用于兜底定位对象。</p>
	AssociatedObjectId *string `json:"AssociatedObjectId,omitnil,omitempty" name:"AssociatedObjectId"`

	// <p>SQL Server 引擎内的锁资源指针，例如 lock26054644a80。环内节点唯一标识，串联 Owners/Waiters。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>锁资源对应的数据库对象名，格式 &#39;数据库.架构.表&#39;，例如 tempdb.dbo.dl_a。applicationlock 无此字段。</p>
	ObjectName *string `json:"ObjectName,omitnil,omitempty" name:"ObjectName"`

	// <p>持有该锁资源的进程列表（死锁环的持有边）。</p>
	Owners []*OwnerItem `json:"Owners,omitnil,omitempty" name:"Owners"`
}

type DeadlockSession struct {
	// <p>SQL 归一化后的指纹（SHA-1 前 16 位）。去掉字面量、注释、参数名、空白差异后计算，抗字面量差异，用于聚合相同 SQL 模板。SqlText 为空时为 null。</p>
	SqlFingerprint *string `json:"SqlFingerprint,omitnil,omitempty" name:"SqlFingerprint"`

	// <p>SQL Server 登录账号，用于权限归因。可判断是 SQLAgent、业务账号还是 DBA 账号。</p>
	LoginName *string `json:"LoginName,omitnil,omitempty" name:"LoginName"`

	// <p>会话执行栈帧列表（xml 的 executionStack.frame），用于定位到存储过程内的具体语句区间。partial 事件为空数组。</p>
	Frames []*DeadlockFrame `json:"Frames,omitnil,omitempty" name:"Frames"`

	// <p>事务隔离级别，例如 &#39;read committed (2)&#39;、&#39;repeatable read (3)&#39;、&#39;serializable (4)&#39; 等。显著影响锁形态和死锁模式。</p>
	IsolationLevel *string `json:"IsolationLevel,omitnil,omitempty" name:"IsolationLevel"`

	// <p>进程状态。常见值：suspended（挂起等锁）/ running / background。判断是否运行中被检测终止。</p>
	ProcessStatus *string `json:"ProcessStatus,omitnil,omitempty" name:"ProcessStatus"`

	// <p>客户端应用名（xml 的 clientapp）。判断连接来源，例如 SQLAgent Job、ORM、SSMS、业务服务名等。</p>
	ClientApp *string `json:"ClientApp,omitnil,omitempty" name:"ClientApp"`

	// <p>会话的 DEADLOCK_PRIORITY 设置。-10 表示主动降级为牺牲者候选；10 表示优先级更高。可解释为何这一方成为牺牲品。</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>会话当前活跃的数据库名（xml 的 currentdbname）。</p>
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// <p>本进程当前持有的锁资源描述列表（死锁环的持有边）。格式同 LockRequest 但结尾为 &#39;holding&#39;。partial 事件为空数组。</p>
	LockHold []*string `json:"LockHold,omitnil,omitempty" name:"LockHold"`

	// <p>会话最近执行的 SQL 文本（xml 的 InputBuf）。是 AI 诊断的主输入与 SqlFingerprint 的来源。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>客户端主机的 IP 地址（点分十进制，来自 message.ip）。判断是否来自同一台机器、批处理源。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>会话当前活跃的数据库 ID（xml 的 currentdb）。</p>
	DatabaseId *int64 `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>本事务是否为牺牲事务。true 表示 SQL Server 已回滚该事务；false 表示正常提交；null 表示 XML 缺 VictimProcessIds 无法判定。</p>
	IsVictim *bool `json:"IsVictim,omitnil,omitempty" name:"IsVictim"`

	// <p>等锁时长，单位毫秒。判断死锁检测延迟、事务超时的辅助指标。</p>
	WaitTimeMs *int64 `json:"WaitTimeMs,omitnil,omitempty" name:"WaitTimeMs"`

	// <p>事务开始时间（xml 里的 lasttranstarted，本地时间字符串，如 2026-09-16T14:58:23.840）。用于分析长事务、锁持有时长。</p>
	LastTransStarted *string `json:"LastTransStarted,omitnil,omitempty" name:"LastTransStarted"`

	// <p>该边对应进程的并行执行子线程 ID。</p>
	ExecutionContextId *int64 `json:"ExecutionContextId,omitnil,omitempty" name:"ExecutionContextId"`

	// <p>SQL Server 引擎内的进程指针，例如 process260256c7468。与 Resources.Owners/Waiters.ProcessId 拼接死锁环。partial 事件为 null。</p>
	ProcessId *string `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// <p>归一化后的客户端应用名。去掉 SQLAgent 的 JobId（16-64 位十六进制串）、Step 号、GUID、末尾进程号等易变部分，用于按应用类别聚合。</p>
	ClientAppNormalized *string `json:"ClientAppNormalized,omitnil,omitempty" name:"ClientAppNormalized"`

	// <p>本进程正在等待的锁资源描述列表（死锁环的等待边）。每条形如 &#39;keylock on tempdb.dbo.dl_a mode X waiting&#39;。applicationlock 会展示原始资源名（如 &#39;lock_a&#39;）。partial 事件为空数组。</p>
	LockRequest []*string `json:"LockRequest,omitnil,omitempty" name:"LockRequest"`

	// <p>SQL Server 会话 ID。日志排查主键。</p>
	SessionId *int64 `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

type DeadlockTransaction struct {
	// <p>事务最终状态。Rollback（被回滚，对应 IsVictim=true）/ Normal（正常，对应 IsVictim=false）/ Unknown（无 victim 信息）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>SQL Server 引擎内的事务 ID。同实例短期内唯一。与 Auxiliary 记录里的 transaction_id 对齐。</p>
	TransactionId *string `json:"TransactionId,omitnil,omitempty" name:"TransactionId"`

	// <p>本事务是否为牺牲事务。true 表示 SQL Server 已回滚该事务；false 表示正常提交；null 表示 XML 缺 VictimProcessIds 无法判定。</p>
	IsVictim *bool `json:"IsVictim,omitnil,omitempty" name:"IsVictim"`

	// <p>该事务下的进程/会话列表。并行计划下同一事务可能包含多个 worker（SessionId 相同 ExecutionContextId 不同）。</p>
	Sessions []*DeadlockSession `json:"Sessions,omitnil,omitempty" name:"Sessions"`
}

// Predefined struct for user
type DeleteAuditLogFileRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB， "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB for MySQL， "postgres" - 云数据库 PostgreSQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。该字段规则如下： 当product为"dcdb"则输入"dcdb"， 当product为"mariadb"则输入"mariadb"， 当product为"mysql"则输入"mysql"， 当product为"cynosdb"则输入"mysql"， 当product为"postgres"则输入"postgres"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 审计日志文件生成异步任务ID。可通过[查询审计日志文件](https://cloud.tencent.com/document/product/1130/90371)获得。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`
}

type DeleteAuditLogFileRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB， "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB for MySQL， "postgres" - 云数据库 PostgreSQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。该字段规则如下： 当product为"dcdb"则输入"dcdb"， 当product为"mariadb"则输入"mariadb"， 当product为"mysql"则输入"mysql"， 当product为"cynosdb"则输入"mysql"， 当product为"postgres"则输入"postgres"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 审计日志文件生成异步任务ID。可通过[查询审计日志文件](https://cloud.tencent.com/document/product/1130/90371)获得。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`
}

func (r *DeleteAuditLogFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAuditLogFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	delete(f, "AsyncRequestId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAuditLogFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAuditLogFileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAuditLogFileResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAuditLogFileResponseParams `json:"Response"`
}

func (r *DeleteAuditLogFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAuditLogFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDBDiagReportTasksRequestParams struct {
	// 需要删除的任务id列表。可通过[查询健康报告生成任务列表](https://cloud.tencent.com/document/product/1130/57805)获取
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"dbbrain-mysql" - 自建 MySQL，"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DeleteDBDiagReportTasksRequest struct {
	*tchttp.BaseRequest
	
	// 需要删除的任务id列表。可通过[查询健康报告生成任务列表](https://cloud.tencent.com/document/product/1130/57805)获取
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，"dbbrain-mysql" - 自建 MySQL，"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DeleteDBDiagReportTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDBDiagReportTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AsyncRequestIds")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDBDiagReportTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDBDiagReportTasksResponseParams struct {
	// 任务删除状态, 0-删除成功
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDBDiagReportTasksResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDBDiagReportTasksResponseParams `json:"Response"`
}

func (r *DeleteDBDiagReportTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDBDiagReportTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRedisBigKeyAnalysisTasksRequestParams struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 待删除的异步任务ID列表。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DeleteRedisBigKeyAnalysisTasksRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 待删除的异步任务ID列表。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DeleteRedisBigKeyAnalysisTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRedisBigKeyAnalysisTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AsyncRequestIds")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteRedisBigKeyAnalysisTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteRedisBigKeyAnalysisTasksResponseParams struct {
	// 状态值，为0时代表正常处理。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteRedisBigKeyAnalysisTasksResponse struct {
	*tchttp.BaseResponse
	Response *DeleteRedisBigKeyAnalysisTasksResponseParams `json:"Response"`
}

func (r *DeleteRedisBigKeyAnalysisTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteRedisBigKeyAnalysisTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecurityAuditLogExportTasksRequestParams struct {
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 日志导出任务Id列表，接口会忽略不存在或已删除的任务Id。
	AsyncRequestIds []*uint64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值： "mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DeleteSecurityAuditLogExportTasksRequest struct {
	*tchttp.BaseRequest
	
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 日志导出任务Id列表，接口会忽略不存在或已删除的任务Id。
	AsyncRequestIds []*uint64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值： "mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DeleteSecurityAuditLogExportTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecurityAuditLogExportTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecAuditGroupId")
	delete(f, "AsyncRequestIds")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSecurityAuditLogExportTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecurityAuditLogExportTasksResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSecurityAuditLogExportTasksResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSecurityAuditLogExportTasksResponseParams `json:"Response"`
}

func (r *DeleteSecurityAuditLogExportTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecurityAuditLogExportTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSqlFiltersRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 限流任务ID列表。通过接口[创建实例SQL限流任务](https://cloud.tencent.com/document/product/1130/72835)获得。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DeleteSqlFiltersRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 限流任务ID列表。通过接口[创建实例SQL限流任务](https://cloud.tencent.com/document/product/1130/72835)获得。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DeleteSqlFiltersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSqlFiltersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "FilterIds")
	delete(f, "SessionToken")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSqlFiltersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSqlFiltersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSqlFiltersResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSqlFiltersResponseParams `json:"Response"`
}

func (r *DeleteSqlFiltersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSqlFiltersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmTemplateRequestParams struct {
	// 搜索字段
	TemplateNameRegexp *string `json:"TemplateNameRegexp,omitnil,omitempty" name:"TemplateNameRegexp"`

	// 返回限制长度，最大值: 50，默认值: 50
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏置，最大值: 无限制，默认值: 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeAlarmTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 搜索字段
	TemplateNameRegexp *string `json:"TemplateNameRegexp,omitnil,omitempty" name:"TemplateNameRegexp"`

	// 返回限制长度，最大值: 50，默认值: 50
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏置，最大值: 无限制，默认值: 0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeAlarmTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TemplateNameRegexp")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAlarmTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAlarmTemplateResponseParams struct {
	// 模板列表
	ProfileList []*AlarmProfileList `json:"ProfileList,omitnil,omitempty" name:"ProfileList"`

	// 模板总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAlarmTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAlarmTemplateResponseParams `json:"Response"`
}

func (r *DescribeAlarmTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAlarmTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllUserContactRequestParams struct {
	// 服务产品类型，固定值：mysql。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 联系人名数组，支持模糊搜索。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`
}

type DescribeAllUserContactRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，固定值：mysql。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 联系人名数组，支持模糊搜索。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`
}

func (r *DescribeAllUserContactRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllUserContactRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "Names")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllUserContactRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllUserContactResponseParams struct {
	// 联系人的总数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 联系人的信息。
	Contacts []*ContactItem `json:"Contacts,omitnil,omitempty" name:"Contacts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllUserContactResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllUserContactResponseParams `json:"Response"`
}

func (r *DescribeAllUserContactResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllUserContactResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllUserGroupRequestParams struct {
	// 服务产品类型，固定值：mysql。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 联系组名称数组，支持模糊搜索。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`
}

type DescribeAllUserGroupRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，固定值：mysql。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 联系组名称数组，支持模糊搜索。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`
}

func (r *DescribeAllUserGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllUserGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "Names")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllUserGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllUserGroupResponseParams struct {
	// 组总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 组信息。
	Groups []*GroupItem `json:"Groups,omitnil,omitempty" name:"Groups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllUserGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllUserGroupResponseParams `json:"Response"`
}

func (r *DescribeAllUserGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllUserGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAuditInstanceListRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 审计状态标识，0-未开通审计；1-已开通审计，默认为0。
	AuditSwitch *int64 `json:"AuditSwitch,omitnil,omitempty" name:"AuditSwitch"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询实例的搜索条件。Name包括：InstanceId， InstanceName。
	Filters []*AuditInstanceFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAuditInstanceListRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// NodeRequestType主要标识数据库产品类型，与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 审计状态标识，0-未开通审计；1-已开通审计，默认为0。
	AuditSwitch *int64 `json:"AuditSwitch,omitnil,omitempty" name:"AuditSwitch"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 查询实例的搜索条件。Name包括：InstanceId， InstanceName。
	Filters []*AuditInstanceFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAuditInstanceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAuditInstanceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "AuditSwitch")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAuditInstanceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAuditInstanceListResponseParams struct {
	// 符合条件的实例个数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 实例详情。
	Items []*AuditInstance `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAuditInstanceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAuditInstanceListResponseParams `json:"Response"`
}

func (r *DescribeAuditInstanceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAuditInstanceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAuditLogFilesRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB， "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB for MySQL， "postgres" - 云数据库 PostgreSQL
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 该字段规则如下： 当product为"dcdb"则输入"dcdb"， 当product为"mariadb"则输入"mariadb"， 当product为"mysql"则输入"mysql"， 当product为"cynosdb"则输入"mysql"， 当product为"postgres"则输入"postgres"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAuditLogFilesRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB for MariaDB， "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB for MySQL， "postgres" - 云数据库 PostgreSQL
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 该字段规则如下： 当product为"dcdb"则输入"dcdb"， 当product为"mariadb"则输入"mariadb"， 当product为"mysql"则输入"mysql"， 当product为"cynosdb"则输入"mysql"， 当product为"postgres"则输入"postgres"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAuditLogFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAuditLogFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAuditLogFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAuditLogFilesResponseParams struct {
	// 符合条件的审计日志文件个数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 审计日志文件详情。
	Items []*AuditLogFile `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAuditLogFilesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAuditLogFilesResponseParams `json:"Response"`
}

func (r *DescribeAuditLogFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAuditLogFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingLockTreeRequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>lock monitor 扫描轮次 ID（可从 DescribeBlockingTimeRange 返回的 MonitorLoops 列表选择，也可从 DescribeBlockingLogs / DescribeBlockingTrees 返回的 MonitorLoop 字段获取）。与 BlockingTime 二选一，MonitorLoop 优先。</p>
	MonitorLoop *string `json:"MonitorLoop,omitnil,omitempty" name:"MonitorLoop"`

	// <p>阻塞时间点，格式：yyyy-MM-dd HH:mm:ss。当 MonitorLoop 为空时使用该字段定位：后端会在该时间点±1分钟范围内寻找最接近的 MonitorLoop 并下钻其阻塞树。与 MonitorLoop 二选一。BlockingTime 必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	BlockingTime *string `json:"BlockingTime,omitnil,omitempty" name:"BlockingTime"`
}

type DescribeBlockingLockTreeRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>lock monitor 扫描轮次 ID（可从 DescribeBlockingTimeRange 返回的 MonitorLoops 列表选择，也可从 DescribeBlockingLogs / DescribeBlockingTrees 返回的 MonitorLoop 字段获取）。与 BlockingTime 二选一，MonitorLoop 优先。</p>
	MonitorLoop *string `json:"MonitorLoop,omitnil,omitempty" name:"MonitorLoop"`

	// <p>阻塞时间点，格式：yyyy-MM-dd HH:mm:ss。当 MonitorLoop 为空时使用该字段定位：后端会在该时间点±1分钟范围内寻找最接近的 MonitorLoop 并下钻其阻塞树。与 MonitorLoop 二选一。BlockingTime 必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	BlockingTime *string `json:"BlockingTime,omitnil,omitempty" name:"BlockingTime"`
}

func (r *DescribeBlockingLockTreeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingLockTreeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "MonitorLoop")
	delete(f, "BlockingTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBlockingLockTreeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingLockTreeResponseParams struct {
	// <p>阻塞树列表（同一 MonitorLoop 下可能存在多棵独立阻塞树，按链路影响时长倒序）。若按 BlockingTime 定位时未找到附近 MonitorLoop，返回空列表。</p>
	Items []*BlockingChainTree `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBlockingLockTreeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBlockingLockTreeResponseParams `json:"Response"`
}

func (r *DescribeBlockingLockTreeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingLockTreeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingLogsRequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询起始时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss。必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss，需大于 StartTime。单次查询跨度必须 ≤ 1 天（24 小时），否则返回 InvalidParameterValue。大跨度趋势场景请改用 DescribeBlockingTrend。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>根因过滤（可选），支持：C1_LONG_QUERY=长事务查询持锁；C2_SLEEP_UNCOMMITTED=sleeping会话持未提交事务；C3_LOCK_ESCALATION=锁升级；C4_HIGH_CONCURRENCY=高并发争用；C5_INDEX_MISS=索引缺失导致大范围锁；C6_ORPHAN_TRAN=孤儿事务。</p>
	RootCause *string `json:"RootCause,omitnil,omitempty" name:"RootCause"`

	// <p>头SQL（blocker）MD5过滤（可选）。</p>
	BlockingSqlMd5 *string `json:"BlockingSqlMd5,omitnil,omitempty" name:"BlockingSqlMd5"`

	// <p>被阻塞SQL（blocked）MD5过滤（可选）。</p>
	BlockedSqlMd5 *string `json:"BlockedSqlMd5,omitnil,omitempty" name:"BlockedSqlMd5"`

	// <p>数据库名列表过滤（可选），按阻塞事件所在数据库名过滤；列表内任意匹配即命中，最多50项。多库实例场景下推荐用本字段定位阻塞所在库。</p>
	DatabaseNames []*string `json:"DatabaseNames,omitnil,omitempty" name:"DatabaseNames"`

	// <p>头阻塞会话 ID（SPID）列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingSessionIds []*int64 `json:"BlockingSessionIds,omitnil,omitempty" name:"BlockingSessionIds"`

	// <p>被阻塞会话 ID（SPID）列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedSessionIds []*int64 `json:"BlockedSessionIds,omitnil,omitempty" name:"BlockedSessionIds"`

	// <p>头阻塞登录名列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingLoginNames []*string `json:"BlockingLoginNames,omitnil,omitempty" name:"BlockingLoginNames"`

	// <p>被阻塞登录名列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedLoginNames []*string `json:"BlockedLoginNames,omitnil,omitempty" name:"BlockedLoginNames"`

	// <p>头阻塞客户端主机列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingHostNames []*string `json:"BlockingHostNames,omitnil,omitempty" name:"BlockingHostNames"`

	// <p>被阻塞客户端主机列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedHostNames []*string `json:"BlockedHostNames,omitnil,omitempty" name:"BlockedHostNames"`

	// <p>头阻塞客户端应用列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingClientApps []*string `json:"BlockingClientApps,omitnil,omitempty" name:"BlockingClientApps"`

	// <p>被阻塞客户端应用列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedClientApps []*string `json:"BlockedClientApps,omitnil,omitempty" name:"BlockedClientApps"`

	// <p>被阻塞方等待锁模式列表过滤（可选），SQL Server原生lock_mode枚举，常见取值（非穷尽）：S、U、X、IS、IU、IX、SIU、SIX、UIX、Sch-S、Sch-M；serializable隔离级别下还可能出现RangeS-S / RangeS-U / RangeX-X / RangeI-N系列。列表内任意匹配即命中，最多50项。</p>
	BlockedLockModes []*string `json:"BlockedLockModes,omitnil,omitempty" name:"BlockedLockModes"`

	// <p>被阻塞方等待时长下限（毫秒，含），用于筛选慢阻塞（可选）。</p>
	DurationMsMin *int64 `json:"DurationMsMin,omitnil,omitempty" name:"DurationMsMin"`

	// <p>被阻塞方等待时长上限（毫秒，含），用于筛选阻塞时长不超过某值的记录（可选）。</p>
	DurationMsMax *int64 `json:"DurationMsMax,omitnil,omitempty" name:"DurationMsMax"`

	// <p>排序字段（可选），支持reportTime（按明细行上报时间，默认）/ durationMs（按链路阻塞时长）/ blockedWaitTimeMs（按被阻塞方等待时长）/ blockingWaitTimeMs（按头阻塞自身等待时长）。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向（可选），支持desc（默认，倒序）/ asc（正序）。</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>返回条数上限，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>是否返回原始 blocked_process_report XML（可选，默认 false 不返回）。该字段体积较大（KB 级起步，含完整执行计划/等待链/死锁明细等原始上下文），常规列表展示不需要，仅在需要查看完整 XML 现场（如线下诊断、离线分析）时将本参数置为 true 按需拉取。</p>
	WithXml *bool `json:"WithXml,omitnil,omitempty" name:"WithXml"`
}

type DescribeBlockingLogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询起始时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss。必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss，需大于 StartTime。单次查询跨度必须 ≤ 1 天（24 小时），否则返回 InvalidParameterValue。大跨度趋势场景请改用 DescribeBlockingTrend。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>根因过滤（可选），支持：C1_LONG_QUERY=长事务查询持锁；C2_SLEEP_UNCOMMITTED=sleeping会话持未提交事务；C3_LOCK_ESCALATION=锁升级；C4_HIGH_CONCURRENCY=高并发争用；C5_INDEX_MISS=索引缺失导致大范围锁；C6_ORPHAN_TRAN=孤儿事务。</p>
	RootCause *string `json:"RootCause,omitnil,omitempty" name:"RootCause"`

	// <p>头SQL（blocker）MD5过滤（可选）。</p>
	BlockingSqlMd5 *string `json:"BlockingSqlMd5,omitnil,omitempty" name:"BlockingSqlMd5"`

	// <p>被阻塞SQL（blocked）MD5过滤（可选）。</p>
	BlockedSqlMd5 *string `json:"BlockedSqlMd5,omitnil,omitempty" name:"BlockedSqlMd5"`

	// <p>数据库名列表过滤（可选），按阻塞事件所在数据库名过滤；列表内任意匹配即命中，最多50项。多库实例场景下推荐用本字段定位阻塞所在库。</p>
	DatabaseNames []*string `json:"DatabaseNames,omitnil,omitempty" name:"DatabaseNames"`

	// <p>头阻塞会话 ID（SPID）列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingSessionIds []*int64 `json:"BlockingSessionIds,omitnil,omitempty" name:"BlockingSessionIds"`

	// <p>被阻塞会话 ID（SPID）列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedSessionIds []*int64 `json:"BlockedSessionIds,omitnil,omitempty" name:"BlockedSessionIds"`

	// <p>头阻塞登录名列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingLoginNames []*string `json:"BlockingLoginNames,omitnil,omitempty" name:"BlockingLoginNames"`

	// <p>被阻塞登录名列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedLoginNames []*string `json:"BlockedLoginNames,omitnil,omitempty" name:"BlockedLoginNames"`

	// <p>头阻塞客户端主机列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingHostNames []*string `json:"BlockingHostNames,omitnil,omitempty" name:"BlockingHostNames"`

	// <p>被阻塞客户端主机列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedHostNames []*string `json:"BlockedHostNames,omitnil,omitempty" name:"BlockedHostNames"`

	// <p>头阻塞客户端应用列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockingClientApps []*string `json:"BlockingClientApps,omitnil,omitempty" name:"BlockingClientApps"`

	// <p>被阻塞客户端应用列表过滤（可选），列表内任意匹配即命中，最多50项。</p>
	BlockedClientApps []*string `json:"BlockedClientApps,omitnil,omitempty" name:"BlockedClientApps"`

	// <p>被阻塞方等待锁模式列表过滤（可选），SQL Server原生lock_mode枚举，常见取值（非穷尽）：S、U、X、IS、IU、IX、SIU、SIX、UIX、Sch-S、Sch-M；serializable隔离级别下还可能出现RangeS-S / RangeS-U / RangeX-X / RangeI-N系列。列表内任意匹配即命中，最多50项。</p>
	BlockedLockModes []*string `json:"BlockedLockModes,omitnil,omitempty" name:"BlockedLockModes"`

	// <p>被阻塞方等待时长下限（毫秒，含），用于筛选慢阻塞（可选）。</p>
	DurationMsMin *int64 `json:"DurationMsMin,omitnil,omitempty" name:"DurationMsMin"`

	// <p>被阻塞方等待时长上限（毫秒，含），用于筛选阻塞时长不超过某值的记录（可选）。</p>
	DurationMsMax *int64 `json:"DurationMsMax,omitnil,omitempty" name:"DurationMsMax"`

	// <p>排序字段（可选），支持reportTime（按明细行上报时间，默认）/ durationMs（按链路阻塞时长）/ blockedWaitTimeMs（按被阻塞方等待时长）/ blockingWaitTimeMs（按头阻塞自身等待时长）。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方向（可选），支持desc（默认，倒序）/ asc（正序）。</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>返回条数上限，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>是否返回原始 blocked_process_report XML（可选，默认 false 不返回）。该字段体积较大（KB 级起步，含完整执行计划/等待链/死锁明细等原始上下文），常规列表展示不需要，仅在需要查看完整 XML 现场（如线下诊断、离线分析）时将本参数置为 true 按需拉取。</p>
	WithXml *bool `json:"WithXml,omitnil,omitempty" name:"WithXml"`
}

func (r *DescribeBlockingLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "RootCause")
	delete(f, "BlockingSqlMd5")
	delete(f, "BlockedSqlMd5")
	delete(f, "DatabaseNames")
	delete(f, "BlockingSessionIds")
	delete(f, "BlockedSessionIds")
	delete(f, "BlockingLoginNames")
	delete(f, "BlockedLoginNames")
	delete(f, "BlockingHostNames")
	delete(f, "BlockedHostNames")
	delete(f, "BlockingClientApps")
	delete(f, "BlockedClientApps")
	delete(f, "BlockedLockModes")
	delete(f, "DurationMsMin")
	delete(f, "DurationMsMax")
	delete(f, "OrderBy")
	delete(f, "OrderDirection")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "WithXml")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBlockingLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingLogsResponseParams struct {
	// <p>满足条件的阻塞明细总条数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>阻塞明细行列表（按OrderBy / OrderDirection排序）。</p>
	Items []*BlockingLogItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBlockingLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBlockingLogsResponseParams `json:"Response"`
}

func (r *DescribeBlockingLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingTrendRequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询起始时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss。必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss，需大于 StartTime。单次查询跨度必须 ≤ 7 天（Trend 走 Druid 原生聚合，跨度比明细类接口更宽泛），否则返回 InvalidParameterValue。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeBlockingTrendRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，固定为sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询起始时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss。必须在最近 30 天内，否则返回 InvalidParameterValue。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间（服务端时区 UTC+8），格式：yyyy-MM-dd HH:mm:ss，需大于 StartTime。单次查询跨度必须 ≤ 7 天（Trend 走 Druid 原生聚合，跨度比明细类接口更宽泛），否则返回 InvalidParameterValue。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeBlockingTrendRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingTrendRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBlockingTrendRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlockingTrendResponseParams struct {
	// <p>使用的粒度名称，取值：SECONDS / MINUTES / FIVE_MINUTES / TEN_MINUTES / FIFTEEN_MINUTES / THIRTY_MINUTES / HOUR。时间窗口 ≤ 1 分钟时自动采用 SECONDS（1 秒）粒度。</p>
	Granularity *string `json:"Granularity,omitnil,omitempty" name:"Granularity"`

	// <p>粒度对应的毫秒值（SECONDS=1000，MINUTES=60000，... HOUR=3600000）。</p>
	GranularityMs *int64 `json:"GranularityMs,omitnil,omitempty" name:"GranularityMs"`

	// <p>阻塞趋势时序点列表（按 ReportTime 升序，稠密时序：窗口内每个 bucket 都返回一个点，无数据 bucket 补零）。</p>
	DataPoints []*BlockingTrendPoint `json:"DataPoints,omitnil,omitempty" name:"DataPoints"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBlockingTrendResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBlockingTrendResponseParams `json:"Response"`
}

func (r *DescribeBlockingTrendResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlockingTrendResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAuditLogTopSqlsRequestParams struct {
	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID 。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>排序键，目前支持 QueryTime,ExecTimes,RowsSent,LockTime以及RowsExamined 等排序键，默认为QueryTime。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。</p>
	OrderByDirection *string `json:"OrderByDirection,omitnil,omitempty" name:"OrderByDirection"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>Hosts名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>sql codes</p>
	SqlCodes []*string `json:"SqlCodes,omitnil,omitempty" name:"SqlCodes"`

	// <p>sql语句</p>
	SqlSample *string `json:"SqlSample,omitnil,omitempty" name:"SqlSample"`

	// <p>用户名列表</p>
	Users []*string `json:"Users,omitnil,omitempty" name:"Users"`
}

type DescribeDBAuditLogTopSqlsRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID 。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>排序键，目前支持 QueryTime,ExecTimes,RowsSent,LockTime以及RowsExamined 等排序键，默认为QueryTime。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。</p>
	OrderByDirection *string `json:"OrderByDirection,omitnil,omitempty" name:"OrderByDirection"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>表名</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>Hosts名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>sql codes</p>
	SqlCodes []*string `json:"SqlCodes,omitnil,omitempty" name:"SqlCodes"`

	// <p>sql语句</p>
	SqlSample *string `json:"SqlSample,omitnil,omitempty" name:"SqlSample"`

	// <p>用户名列表</p>
	Users []*string `json:"Users,omitnil,omitempty" name:"Users"`
}

func (r *DescribeDBAuditLogTopSqlsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAuditLogTopSqlsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "OrderBy")
	delete(f, "OrderByDirection")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "TableName")
	delete(f, "Hosts")
	delete(f, "SqlCodes")
	delete(f, "SqlSample")
	delete(f, "Users")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBAuditLogTopSqlsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAuditLogTopSqlsResponseParams struct {
	// <p>符合条件的记录总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>top sql 列表</p>
	TopSqls []*TopSqlTpl `json:"TopSqls,omitnil,omitempty" name:"TopSqls"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBAuditLogTopSqlsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBAuditLogTopSqlsResponseParams `json:"Response"`
}

func (r *DescribeDBAuditLogTopSqlsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAuditLogTopSqlsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAuditLogsRequestParams struct {
	// <p>服务产品类型。当前  云 API 仅支持：dcdb、mariadb（cdb、cynosdb 已切至中台）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>开始时间，格式 yyyy-MM-dd HH:mm:ss。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式 yyyy-MM-dd HH:mm:ss。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>实例 ID，必填。dcdb、mariadb 场景以实例维度查询审计日志。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>日志类型：Proxy 代理日志，DB 数据库日志，All 全部。</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>排序字段，默认 Timestamp。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>排序方式：ASC 升序，DESC 降序。默认 DESC。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>偏移量，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>SQL 开始时间（毫秒级时间戳），根据 QueryId 关联查询时使用。</p>
	SqlStartTime *int64 `json:"SqlStartTime,omitnil,omitempty" name:"SqlStartTime"`

	// <p>审计日志查询过滤条件集合。</p>
	Filter *AuditLogQueryFilter `json:"Filter,omitnil,omitempty" name:"Filter"`

	// <p>集群 ID，dcdb 产品以集群维度查询审计日志</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

type DescribeDBAuditLogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型。当前  云 API 仅支持：dcdb、mariadb（cdb、cynosdb 已切至中台）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>开始时间，格式 yyyy-MM-dd HH:mm:ss。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，格式 yyyy-MM-dd HH:mm:ss。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>实例 ID，必填。dcdb、mariadb 场景以实例维度查询审计日志。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>日志类型：Proxy 代理日志，DB 数据库日志，All 全部。</p>
	LogType *string `json:"LogType,omitnil,omitempty" name:"LogType"`

	// <p>排序字段，默认 Timestamp。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>排序方式：ASC 升序，DESC 降序。默认 DESC。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>偏移量，默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认 20，最大 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>SQL 开始时间（毫秒级时间戳），根据 QueryId 关联查询时使用。</p>
	SqlStartTime *int64 `json:"SqlStartTime,omitnil,omitempty" name:"SqlStartTime"`

	// <p>审计日志查询过滤条件集合。</p>
	Filter *AuditLogQueryFilter `json:"Filter,omitnil,omitempty" name:"Filter"`

	// <p>集群 ID，dcdb 产品以集群维度查询审计日志</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`
}

func (r *DescribeDBAuditLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAuditLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceId")
	delete(f, "LogType")
	delete(f, "SortBy")
	delete(f, "OrderBy")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "SqlStartTime")
	delete(f, "Filter")
	delete(f, "ClusterId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBAuditLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAuditLogsResponseParams struct {
	// <p>满足条件的总条数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>过滤后记录数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FilteredRecords *int64 `json:"FilteredRecords,omitnil,omitempty" name:"FilteredRecords"`

	// <p>Proxy 层审计日志列表。LogType=Proxy 或 All 时返回，字段结构参见 AuditProxyLogItem。</p>
	ProxyLogs []*AuditProxyLogItem `json:"ProxyLogs,omitnil,omitempty" name:"ProxyLogs"`

	// <p>DB 层审计日志列表。LogType=DB 或 All 时返回，字段结构参见 AuditDBLogItem。</p>
	DBLogs []*AuditDBLogItem `json:"DBLogs,omitnil,omitempty" name:"DBLogs"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBAuditLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBAuditLogsResponseParams `json:"Response"`
}

func (r *DescribeDBAuditLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAuditLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyActionRequestParams struct {
	// 自治任务ID。可通过 [DescribeDBAutonomyActions](https://cloud.tencent.com/document/product/1130/116974) 接口获取。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBAutonomyActionRequest struct {
	*tchttp.BaseRequest
	
	// 自治任务ID。可通过 [DescribeDBAutonomyActions](https://cloud.tencent.com/document/product/1130/116974) 接口获取。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBAutonomyActionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyActionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ActionId")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBAutonomyActionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyActionResponseParams struct {
	// 自治任务ID。
	ActionId *int64 `json:"ActionId,omitnil,omitempty" name:"ActionId"`

	// 自治事件ID。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 任务ID。
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 类型：支持RedisAutoScaleUp
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 自治任务触发时间。格式: "yyyy-MM-dd HH:mm:ss"
	TriggerTime *string `json:"TriggerTime,omitnil,omitempty" name:"TriggerTime"`

	// 自治任务创建时间。格式: "yyyy-MM-dd HH:mm:ss"
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 自治任务更新时间。格式: "yyyy-MM-dd HH:mm:ss"
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 自治任务完成时间。格式: "yyyy-MM-dd HH:mm:ss"
	FinishTime *string `json:"FinishTime,omitnil,omitempty" name:"FinishTime"`

	// 剩余时间，单位：秒。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 触发原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 自治任务状态：支持 RUNNING，FINISHED，TERMINATED，CANCELLED
	// 其中：
	// RUNNING    - 运行中  
	// FINISHED   - 已完成  
	// TERMINATED - 已终止  
	// CANCELLED  - 已取消  
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务相关的图表等信息。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBAutonomyActionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBAutonomyActionResponseParams `json:"Response"`
}

func (r *DescribeDBAutonomyActionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyActionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyActionsRequestParams struct {
	// 事件ID。可通过 [DescribeDBDiagHistory](https://cloud.tencent.com/document/product/1130/39559) 接口获取。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBAutonomyActionsRequest struct {
	*tchttp.BaseRequest
	
	// 事件ID。可通过 [DescribeDBDiagHistory](https://cloud.tencent.com/document/product/1130/39559) 接口获取。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBAutonomyActionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyActionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EventId")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBAutonomyActionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyActionsResponseParams struct {
	// 自治事件总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 自治事件列表。
	Actions []*AutonomyActionVo `json:"Actions,omitnil,omitempty" name:"Actions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBAutonomyActionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBAutonomyActionsResponseParams `json:"Response"`
}

func (r *DescribeDBAutonomyActionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyActionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyEventsRequestParams struct {
	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页参数，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页参数，默认值为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDBAutonomyEventsRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分页参数，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页参数，默认值为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDBAutonomyEventsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyEventsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBAutonomyEventsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBAutonomyEventsResponseParams struct {
	// 自治事件列表总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 自治事件列表。
	Events []*AutonomyEventVo `json:"Events,omitnil,omitempty" name:"Events"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBAutonomyEventsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBAutonomyEventsResponseParams `json:"Response"`
}

func (r *DescribeDBAutonomyEventsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBAutonomyEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagEventRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 
	// 查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&Shard实例ID，如：dcdbt-157xxxk&shard-qxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 事件 ID 。通过“获取实例诊断历史[DescribeDBDiagHistory](https://cloud.tencent.com/document/product/1130/39559) ”获取。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"mariadb"-mariadb;"cynosdb"-TDSQL-C for MySQL ;"dcdb"-TDSQL MySQL ;"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBDiagEventRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 
	// 查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&Shard实例ID，如：dcdbt-157xxxk&shard-qxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 事件 ID 。通过“获取实例诊断历史[DescribeDBDiagHistory](https://cloud.tencent.com/document/product/1130/39559) ”获取。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"mariadb"-mariadb;"cynosdb"-TDSQL-C for MySQL ;"dcdb"-TDSQL MySQL ;"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBDiagEventRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagEventRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EventId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBDiagEventRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagEventResponseParams struct {
	// 诊断项。
	DiagItem *string `json:"DiagItem,omitnil,omitempty" name:"DiagItem"`

	// 诊断类型。支持值包括"高危账号","自增键耗尽","连接性检查","CPU利用率","死锁","全表扫描","高并发/压力请求","预编译语句过多","内存利用率","Metadata lock","磁盘超限","内存超限","只读锁","只读实例剔除","行锁","活跃会话","慢SQL","数据库快照","磁盘空间利用率","执行计划变化","主从切换","Table open cache命中率低","大表","事务未提交","事务导致复制延迟"等。
	DiagType *string `json:"DiagType,omitnil,omitempty" name:"DiagType"`

	// 事件 ID 。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 诊断事件详情，若无附加解释信息则输出为空。
	Explanation *string `json:"Explanation,omitnil,omitempty" name:"Explanation"`

	// 诊断概要。
	Outline *string `json:"Outline,omitnil,omitempty" name:"Outline"`

	// 诊断出的问题。
	Problem *string `json:"Problem,omitnil,omitempty" name:"Problem"`

	// 严重程度。严重程度分为5级，按影响程度从高至低分别为：1：致命，2：严重，3：告警，4：提示，5：健康。
	Severity *int64 `json:"Severity,omitnil,omitempty" name:"Severity"`

	// 开始时间。格式: "yyyy-MM-dd HH:mm:ss"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 诊断建议，若无建议则输出为空。
	Suggestions *string `json:"Suggestions,omitnil,omitempty" name:"Suggestions"`

	// 保留字段。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 结束时间。格式: "yyyy-MM-dd HH:mm:ss"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBDiagEventResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBDiagEventResponseParams `json:"Response"`
}

func (r *DescribeDBDiagEventResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagEventResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagEventsRequestParams struct {
	// <p>开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>风险等级列表，取值按影响程度从高至低分别为：1 - 致命、2 -严重、3 - 告警、4 - 提示、5 -健康。</p>
	Severities []*int64 `json:"Severities,omitnil,omitempty" name:"Severities"`

	// <p>诊断项列表，对于MySQL支持Connectivity,IUDSlow,SlowSql,SlowQueries,WaitRowLock,TrxNotCommit,DDLWaitMDL,IUDWaitMDL,QueryWaitMDL,DeadLock,ReadLock,SqlWaitMDL,FlushWaitLock,HighActiveSession,HighRequest,ManyPrepareStatement,SpaceUsage,MemoryUsage,CpuUsage,DbHealthCheck,LowTableOpenCacheHit,RiskAccount,BigTable,ReplIOError,ReplROResources,ReplSqlError,ReplDelayByDDL,ReplDelayByTrx,ReplDelayByRLock,AutoIncrement,AutoIncrementOverflowV2,BinlogDumpNonGtid,ReplDelay,Switch,BackendInstanceMigration,RoRemove,OutOfStorage,OutOfMemory,CpuUsagePeak,MemoryUsagePeak,SpaceUsagePeak,SqlJoinColumnTypeInconsistent,HighLatencyInTimeWindow</p>
	DiagItems []*string `json:"DiagItems,omitnil,omitempty" name:"DiagItems"`

	// <p>实例ID列表。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。<br>查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&amp;Shard实例ID，如：dcdbt-157xxxk&amp;shard-qxxxx</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;mongodb&quot;- 云数据库MongoDB, &quot;postgres&quot;-云数据库postgres,云数据库&quot;redis&quot; - 云数据库 Redis，&quot;mariadb&quot;-数据库mariadb，&quot;cynosdb&quot;-数据库 TDSQL-C, &quot;dcdb&quot;-数据库TDSQL MySQL    默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>偏移量，默认0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大值为50。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeDBDiagEventsRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>风险等级列表，取值按影响程度从高至低分别为：1 - 致命、2 -严重、3 - 告警、4 - 提示、5 -健康。</p>
	Severities []*int64 `json:"Severities,omitnil,omitempty" name:"Severities"`

	// <p>诊断项列表，对于MySQL支持Connectivity,IUDSlow,SlowSql,SlowQueries,WaitRowLock,TrxNotCommit,DDLWaitMDL,IUDWaitMDL,QueryWaitMDL,DeadLock,ReadLock,SqlWaitMDL,FlushWaitLock,HighActiveSession,HighRequest,ManyPrepareStatement,SpaceUsage,MemoryUsage,CpuUsage,DbHealthCheck,LowTableOpenCacheHit,RiskAccount,BigTable,ReplIOError,ReplROResources,ReplSqlError,ReplDelayByDDL,ReplDelayByTrx,ReplDelayByRLock,AutoIncrement,AutoIncrementOverflowV2,BinlogDumpNonGtid,ReplDelay,Switch,BackendInstanceMigration,RoRemove,OutOfStorage,OutOfMemory,CpuUsagePeak,MemoryUsagePeak,SpaceUsagePeak,SqlJoinColumnTypeInconsistent,HighLatencyInTimeWindow</p>
	DiagItems []*string `json:"DiagItems,omitnil,omitempty" name:"DiagItems"`

	// <p>实例ID列表。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。<br>查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&amp;Shard实例ID，如：dcdbt-157xxxk&amp;shard-qxxxx</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;mongodb&quot;- 云数据库MongoDB, &quot;postgres&quot;-云数据库postgres,云数据库&quot;redis&quot; - 云数据库 Redis，&quot;mariadb&quot;-数据库mariadb，&quot;cynosdb&quot;-数据库 TDSQL-C, &quot;dcdb&quot;-数据库TDSQL MySQL    默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>偏移量，默认0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大值为50。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeDBDiagEventsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagEventsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Severities")
	delete(f, "DiagItems")
	delete(f, "InstanceIds")
	delete(f, "Product")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBDiagEventsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagEventsResponseParams struct {
	// <p>诊断事件的总数目。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>诊断事件的列表。</p>
	Items []*DiagHistoryEventItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBDiagEventsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBDiagEventsResponseParams `json:"Response"`
}

func (r *DescribeDBDiagEventsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagHistoryRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 
	// 查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&Shard实例ID，如：dcdbt-157xxxk&shard-qxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。结束时间与开始时间的间隔最大可为2天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2019-09-11 12:13:14”，结束时间与开始时间的间隔最大可为2天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"mariadb"-mariadb;"cynosdb"-TDSQL-C for MySQL ;"dcdb"-TDSQL MySQL ;"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBDiagHistoryRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	// 
	// 查询TDSQL MySQL分布式实例:Instanceld：填写集群ID&Shard实例ID，如：dcdbt-157xxxk&shard-qxxxx
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。结束时间与开始时间的间隔最大可为2天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2019-09-11 12:13:14”，结束时间与开始时间的间隔最大可为2天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"mariadb"-mariadb;"cynosdb"-TDSQL-C for MySQL ;"dcdb"-TDSQL MySQL ;"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBDiagHistoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagHistoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBDiagHistoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagHistoryResponseParams struct {
	// 事件描述。
	Events []*DiagHistoryEventItem `json:"Events,omitnil,omitempty" name:"Events"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBDiagHistoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBDiagHistoryResponseParams `json:"Response"`
}

func (r *DescribeDBDiagHistoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagHistoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagReportContentRequestParams struct {
	// 实例名
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 异步任务ID
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBDiagReportContentRequest struct {
	*tchttp.BaseRequest
	
	// 实例名
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 异步任务ID
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBDiagReportContentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagReportContentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AsyncRequestId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBDiagReportContentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagReportContentResponseParams struct {
	// 报告内容。
	Report *string `json:"Report,omitnil,omitempty" name:"Report"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBDiagReportContentResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBDiagReportContentResponseParams `json:"Response"`
}

func (r *DescribeDBDiagReportContentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagReportContentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagReportTasksRequestParams struct {
	// <p>第一个任务的开始时间，用于范围查询，时间格式如：2019-09-10 12:13:14。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>最后一个任务的开始时间，用于范围查询，时间格式如：2019-09-10 12:13:14。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>实例ID数组，用于筛选指定实例的任务列表。。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>任务的触发来源，支持的取值包括：&quot;DAILY_INSPECTION&quot; - 实例巡检；&quot;SCHEDULED&quot; - 计划任务；&quot;MANUAL&quot; - 手动触发。</p>
	Sources []*string `json:"Sources,omitnil,omitempty" name:"Sources"`

	// <p>报告的健康等级，支持的取值包括：&quot;HEALTH&quot; - 健康；&quot;SUB_HEALTH&quot; - 亚健康；&quot;RISK&quot; - 危险；&quot;HIGH_RISK&quot; - 高危。</p>
	HealthLevels *string `json:"HealthLevels,omitnil,omitempty" name:"HealthLevels"`

	// <p>任务的状态，支持的取值包括：&quot;created&quot; - 新建；&quot;chosen&quot; - 待执行； &quot;running&quot; - 执行中；&quot;failed&quot; - 失败；&quot;finished&quot; - 已完成。</p>
	TaskStatuses *string `json:"TaskStatuses,omitnil,omitempty" name:"TaskStatuses"`

	// <p>偏移量，默认0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>根据任务所属实例的标签信息进行过滤</p>
	TagFilters []*TagFilterGroup `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

type DescribeDBDiagReportTasksRequest struct {
	*tchttp.BaseRequest
	
	// <p>第一个任务的开始时间，用于范围查询，时间格式如：2019-09-10 12:13:14。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>最后一个任务的开始时间，用于范围查询，时间格式如：2019-09-10 12:13:14。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>实例ID数组，用于筛选指定实例的任务列表。。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// <p>任务的触发来源，支持的取值包括：&quot;DAILY_INSPECTION&quot; - 实例巡检；&quot;SCHEDULED&quot; - 计划任务；&quot;MANUAL&quot; - 手动触发。</p>
	Sources []*string `json:"Sources,omitnil,omitempty" name:"Sources"`

	// <p>报告的健康等级，支持的取值包括：&quot;HEALTH&quot; - 健康；&quot;SUB_HEALTH&quot; - 亚健康；&quot;RISK&quot; - 危险；&quot;HIGH_RISK&quot; - 高危。</p>
	HealthLevels *string `json:"HealthLevels,omitnil,omitempty" name:"HealthLevels"`

	// <p>任务的状态，支持的取值包括：&quot;created&quot; - 新建；&quot;chosen&quot; - 待执行； &quot;running&quot; - 执行中；&quot;failed&quot; - 失败；&quot;finished&quot; - 已完成。</p>
	TaskStatuses *string `json:"TaskStatuses,omitnil,omitempty" name:"TaskStatuses"`

	// <p>偏移量，默认0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>根据任务所属实例的标签信息进行过滤</p>
	TagFilters []*TagFilterGroup `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`
}

func (r *DescribeDBDiagReportTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagReportTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceIds")
	delete(f, "Sources")
	delete(f, "HealthLevels")
	delete(f, "TaskStatuses")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Product")
	delete(f, "TagFilters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBDiagReportTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBDiagReportTasksResponseParams struct {
	// <p>任务总数目。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>任务列表。</p>
	Tasks []*HealthReportTask `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBDiagReportTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBDiagReportTasksResponseParams `json:"Response"`
}

func (r *DescribeDBDiagReportTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBDiagReportTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBInstancesRequestParams struct {
	// <p>实例ID列表，最多支持100个。支持多种数据库产品的实例ID，系统会根据实例ID前缀自动识别产品类型。</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type DescribeDBInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例ID列表，最多支持100个。支持多种数据库产品的实例ID，系统会根据实例ID前缀自动识别产品类型。</p>
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *DescribeDBInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBInstancesResponseParams struct {
	// <p>实例列表。</p>
	Items []*InstanceItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBInstancesResponseParams `json:"Response"`
}

func (r *DescribeDBInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBPerfTimeSeriesRequestParams struct {
	// 需要获取性能趋势的实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 指标名称，多个指标之间用逗号分隔。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 需要获取性能趋势的集群ID。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 性能数据统计粒度。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 实列节点ID。
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 实列代理ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 代理节点ID。
	ProxyId *string `json:"ProxyId,omitnil,omitempty" name:"ProxyId"`
}

type DescribeDBPerfTimeSeriesRequest struct {
	*tchttp.BaseRequest
	
	// 需要获取性能趋势的实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 指标名称，多个指标之间用逗号分隔。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 TDSQL-C for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 需要获取性能趋势的集群ID。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 性能数据统计粒度。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 实列节点ID。
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 实列代理ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 代理节点ID。
	ProxyId *string `json:"ProxyId,omitnil,omitempty" name:"ProxyId"`
}

func (r *DescribeDBPerfTimeSeriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBPerfTimeSeriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Metric")
	delete(f, "Product")
	delete(f, "ClusterId")
	delete(f, "Period")
	delete(f, "InstanceNodeId")
	delete(f, "InstanceProxyId")
	delete(f, "ProxyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBPerfTimeSeriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBPerfTimeSeriesResponseParams struct {
	// 实列性能数据。
	Data *MonitorMetricSeriesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBPerfTimeSeriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBPerfTimeSeriesResponseParams `json:"Response"`
}

func (r *DescribeDBPerfTimeSeriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBPerfTimeSeriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBSpaceStatusRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。(备注，dcdb的InstanceId 要求使用 <code>ClusterId&amp;InstanceId</code>代替)</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>时间段天数，截止日期为当日，默认为7天。</p>
	RangeDays *int64 `json:"RangeDays,omitnil,omitempty" name:"RangeDays"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;dcdb&quot; -（TDSQL MySQL 版）、&quot;mariadb&quot; -（TDSQL MariaDB 版）、&quot;tdstore&quot; - 云数据库TDSQL Boundless，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeDBSpaceStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。(备注，dcdb的InstanceId 要求使用 <code>ClusterId&amp;InstanceId</code>代替)</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>时间段天数，截止日期为当日，默认为7天。</p>
	RangeDays *int64 `json:"RangeDays,omitnil,omitempty" name:"RangeDays"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;dcdb&quot; -（TDSQL MySQL 版）、&quot;mariadb&quot; -（TDSQL MariaDB 版）、&quot;tdstore&quot; - 云数据库TDSQL Boundless，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeDBSpaceStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBSpaceStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RangeDays")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDBSpaceStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDBSpaceStatusResponseParams struct {
	// <p>磁盘增长量(MB)。</p>
	Growth *int64 `json:"Growth,omitnil,omitempty" name:"Growth"`

	// <p>磁盘剩余(MB)。</p>
	Remain *int64 `json:"Remain,omitnil,omitempty" name:"Remain"`

	// <p>磁盘总量(MB)。</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>预计可用天数。</p>
	AvailableDays *int64 `json:"AvailableDays,omitnil,omitempty" name:"AvailableDays"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDBSpaceStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDBSpaceStatusResponseParams `json:"Response"`
}

func (r *DescribeDBSpaceStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDBSpaceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseAutonomyStatusRequestParams struct {
	// <p>实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型。取值：mongodb（云数据库 MongoDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>自治功能类型。取值：AutoIndexAdvice（索引推荐）。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeDatabaseAutonomyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型。取值：mongodb（云数据库 MongoDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>自治功能类型。取值：AutoIndexAdvice（索引推荐）。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeDatabaseAutonomyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseAutonomyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseAutonomyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseAutonomyStatusResponseParams struct {
	// <p>自治功能开关状态。取值：0（关闭）、1（开启）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseAutonomyStatusResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseAutonomyStatusResponseParams `json:"Response"`
}

func (r *DescribeDatabaseAutonomyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseAutonomyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectV2RequestParams struct {
	// <p>服务产品类型。取值：sqlserver（云数据库 Sqlserver）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询对象类型。</p><p>枚举值：</p><ul><li>TableDDL： 建表+索引DDL</li><li>TableStatistics： 表空间统计</li></ul>
	ObjectType *string `json:"ObjectType,omitnil,omitempty" name:"ObjectType"`

	// <p>实例 ID。SQLServer: mssql-xxxx。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>库名（catalog）。TableStatistics 时必填；TableDDL 时可选。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>当产品为sqlserver时，表名/视图名，支持 schema.table 格式，未带 schema 默认 dbo</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`
}

type DescribeDatabaseObjectV2Request struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型。取值：sqlserver（云数据库 Sqlserver）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询对象类型。</p><p>枚举值：</p><ul><li>TableDDL： 建表+索引DDL</li><li>TableStatistics： 表空间统计</li></ul>
	ObjectType *string `json:"ObjectType,omitnil,omitempty" name:"ObjectType"`

	// <p>实例 ID。SQLServer: mssql-xxxx。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>库名（catalog）。TableStatistics 时必填；TableDDL 时可选。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>当产品为sqlserver时，表名/视图名，支持 schema.table 格式，未带 schema 默认 dbo</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`
}

func (r *DescribeDatabaseObjectV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "ObjectType")
	delete(f, "InstanceId")
	delete(f, "TableSchema")
	delete(f, "TableName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseObjectV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectV2ResponseParams struct {
	// <p>索引 DDL 列表，每项为一条 CREATE INDEX 语句，无索引时为空数组。</p>
	IndexDDLs []*IndexDDLInfo `json:"IndexDDLs,omitnil,omitempty" name:"IndexDDLs"`

	// <p>建表 DDL 语句，对象不存在时为空串。</p>
	TableDDL *string `json:"TableDDL,omitnil,omitempty" name:"TableDDL"`

	// <p>表名。</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>库名。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表空间统计。</p>
	TableStatistics *TableStatistics `json:"TableStatistics,omitnil,omitempty" name:"TableStatistics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseObjectV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseObjectV2ResponseParams `json:"Response"`
}

func (r *DescribeDatabaseObjectV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeadLockLogsRequestParams struct {
	// <p>服务产品类型。取值：sqlserver（云数据库 Sqlserver）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID。SQLServer: mssql-xxxx。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询开始时间，格式 yyyy-MM-dd HH:mm:ss，按 UTC+8 解析；也兼容带偏移的 ISO-8601（如 2026-09-16T00:00:00+08:00）。半开区间左闭。</p><p>参数格式：2026-09-16 00:00:00</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，格式同 StartTime。EndTime 必须大于 StartTime，且总查询窗口不超过 24 小时。半开区间右开。</p><p>参数格式：2026-09-16 23:59:59</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量，非负整数，默认 0。当 Offset&gt;0 时必须同时传入 ResultVersion，否则报 INVALID_PARAMETER。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页返回死锁事件数量，范围 [1, 100]。默认 20。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否在响应中包含原始死锁图 XML（XmlReport）。默认 false，避免响应体过大。仅在需要绘制完整死锁环时置 true。</p>
	IncludeXml *bool `json:"IncludeXml,omitnil,omitempty" name:"IncludeXml"`

	// <p>结果集版本号，最大 128 字符。首次查询无需传入；翻页时必须透传首次响应中的 ResultVersion，服务端会校验结果集是否发生变化，变化时返回 RESULT_CHANGED 提示重新拉取首页。</p>
	ResultVersion *string `json:"ResultVersion,omitnil,omitempty" name:"ResultVersion"`
}

type DescribeDeadLockLogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型。取值：sqlserver（云数据库 Sqlserver）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID。SQLServer: mssql-xxxx。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询开始时间，格式 yyyy-MM-dd HH:mm:ss，按 UTC+8 解析；也兼容带偏移的 ISO-8601（如 2026-09-16T00:00:00+08:00）。半开区间左闭。</p><p>参数格式：2026-09-16 00:00:00</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，格式同 StartTime。EndTime 必须大于 StartTime，且总查询窗口不超过 24 小时。半开区间右开。</p><p>参数格式：2026-09-16 23:59:59</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量，非负整数，默认 0。当 Offset&gt;0 时必须同时传入 ResultVersion，否则报 INVALID_PARAMETER。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页返回死锁事件数量，范围 [1, 100]。默认 20。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否在响应中包含原始死锁图 XML（XmlReport）。默认 false，避免响应体过大。仅在需要绘制完整死锁环时置 true。</p>
	IncludeXml *bool `json:"IncludeXml,omitnil,omitempty" name:"IncludeXml"`

	// <p>结果集版本号，最大 128 字符。首次查询无需传入；翻页时必须透传首次响应中的 ResultVersion，服务端会校验结果集是否发生变化，变化时返回 RESULT_CHANGED 提示重新拉取首页。</p>
	ResultVersion *string `json:"ResultVersion,omitnil,omitempty" name:"ResultVersion"`
}

func (r *DescribeDeadLockLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeadLockLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "IncludeXml")
	delete(f, "ResultVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeadLockLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeadLockLogsResponseParams struct {
	// <p>是否还有更多分页。true 表示 Offset+Limit &lt; TotalCount，客户端可用 Offset+Limit 与本次 ResultVersion 继续翻页。</p>
	HasMore *bool `json:"HasMore,omitnil,omitempty" name:"HasMore"`

	// <p>当前查询窗口内可用的死锁事件总数（去重、关联、时间窗口过滤后）。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>结果集版本号（SHA-256 十六进制）。同一批数据在同一查询条件下保持不变；数据发生变化时版本变化。翻页必须透传。</p>
	ResultVersion *string `json:"ResultVersion,omitnil,omitempty" name:"ResultVersion"`

	// <p>死锁事件列表。按事件时间倒序排列（最近的死锁在前）。</p>
	Items []*DeadLockLogItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeadLockLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeadLockLogsResponseParams `json:"Response"`
}

func (r *DescribeDeadLockLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeadLockLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDiagDBInstancesRequestParams struct {
	// 是否是DBbrain支持的实例，固定传 true。
	IsSupported *bool `json:"IsSupported,omitnil,omitempty" name:"IsSupported"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"cynosdb" - 云数据库 TDSQL-C for MySQL，"dbbrain-mysql" - 自建 MySQL，"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 分页参数，偏移量。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页参数，分页值，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 根据实例名称条件查询。
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// 根据实例ID条件查询。
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 根据地域条件查询。
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

type DescribeDiagDBInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 是否是DBbrain支持的实例，固定传 true。
	IsSupported *bool `json:"IsSupported,omitnil,omitempty" name:"IsSupported"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"cynosdb" - 云数据库 TDSQL-C for MySQL，"dbbrain-mysql" - 自建 MySQL，"redis" - 云数据库 Redis，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 分页参数，偏移量。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页参数，分页值，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 根据实例名称条件查询。
	InstanceNames []*string `json:"InstanceNames,omitnil,omitempty" name:"InstanceNames"`

	// 根据实例ID条件查询。
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// 根据地域条件查询。
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

func (r *DescribeDiagDBInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDiagDBInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "IsSupported")
	delete(f, "Product")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "InstanceNames")
	delete(f, "InstanceIds")
	delete(f, "Regions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDiagDBInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDiagDBInstancesResponseParams struct {
	// 实例总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 全实例巡检状态：0：开启全实例巡检；1：未开启全实例巡检。
	DbScanStatus *int64 `json:"DbScanStatus,omitnil,omitempty" name:"DbScanStatus"`

	// 实例相关信息。
	Items []*InstanceInfo `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDiagDBInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDiagDBInstancesResponseParams `json:"Response"`
}

func (r *DescribeDiagDBInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDiagDBInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHealthScoreRequestParams struct {
	// <p>需要获取健康得分的实例ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。如果是dcdb(TDSQL MySQL)，请使用 <code>{ClusterId}&amp;{InstanceId}</code> 拼接结果代替入参</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>获取健康得分的时间，时间格式如：2019-09-10 12:13:14。</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;dcdb&quot; - 云数据库 TDSQL MySQL，&quot;mariadb&quot; - 云数据库 MariaDB，&quot;tdstore&quot; - 云数据库 TDSQL TDStore 版，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;sqlserver&quot; - 云数据库 SQL Server，&quot;postgres&quot; - 云数据库 PostgreSQL，&quot;redis&quot; - 云数据库 Redis，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeHealthScoreRequest struct {
	*tchttp.BaseRequest
	
	// <p>需要获取健康得分的实例ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。如果是dcdb(TDSQL MySQL)，请使用 <code>{ClusterId}&amp;{InstanceId}</code> 拼接结果代替入参</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>获取健康得分的时间，时间格式如：2019-09-10 12:13:14。</p>
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>服务产品类型，支持值包括：&quot;mysql&quot; - 云数据库 MySQL，&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;dcdb&quot; - 云数据库 TDSQL MySQL，&quot;mariadb&quot; - 云数据库 MariaDB，&quot;tdstore&quot; - 云数据库 TDSQL TDStore 版，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;sqlserver&quot; - 云数据库 SQL Server，&quot;postgres&quot; - 云数据库 PostgreSQL，&quot;redis&quot; - 云数据库 Redis，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeHealthScoreRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHealthScoreRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Time")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHealthScoreRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHealthScoreResponseParams struct {
	// <p>健康得分以及异常扣分项。</p>
	Data *HealthScoreInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHealthScoreResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHealthScoreResponseParams `json:"Response"`
}

func (r *DescribeHealthScoreResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHealthScoreResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHealthScoreTimeSeriesRequestParams struct {
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeHealthScoreTimeSeriesRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeHealthScoreTimeSeriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHealthScoreTimeSeriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeHealthScoreTimeSeriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeHealthScoreTimeSeriesResponseParams struct {
	// 健康得分趋势数据
	Data *HealthScoreTimeSeriesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeHealthScoreTimeSeriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeHealthScoreTimeSeriesResponseParams `json:"Response"`
}

func (r *DescribeHealthScoreTimeSeriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeHealthScoreTimeSeriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexRecommendAggregationSlowLogsRequestParams struct {
	// 服务产品类型，支持值包括："mongodb" - 云数据库 。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名称。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// 表名。
	Collection *string `json:"Collection,omitnil,omitempty" name:"Collection"`

	// 签名。这个值是 [DescribeIndexRecommendInfo](https://cloud.tencent.com/document/product/1130/98911) 接口返回
	Signs []*string `json:"Signs,omitnil,omitempty" name:"Signs"`
}

type DescribeIndexRecommendAggregationSlowLogsRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括："mongodb" - 云数据库 。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名称。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// 表名。
	Collection *string `json:"Collection,omitnil,omitempty" name:"Collection"`

	// 签名。这个值是 [DescribeIndexRecommendInfo](https://cloud.tencent.com/document/product/1130/98911) 接口返回
	Signs []*string `json:"Signs,omitnil,omitempty" name:"Signs"`
}

func (r *DescribeIndexRecommendAggregationSlowLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexRecommendAggregationSlowLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "Db")
	delete(f, "Collection")
	delete(f, "Signs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIndexRecommendAggregationSlowLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexRecommendAggregationSlowLogsResponseParams struct {
	// 查询实例慢查询聚合结果。
	Aggregation *Aggregation `json:"Aggregation,omitnil,omitempty" name:"Aggregation"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIndexRecommendAggregationSlowLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIndexRecommendAggregationSlowLogsResponseParams `json:"Response"`
}

func (r *DescribeIndexRecommendAggregationSlowLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexRecommendAggregationSlowLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexRecommendInfoRequestParams struct {
	// 服务产品类型，支持值包括："mongodb" - 云数据库 。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeIndexRecommendInfoRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括："mongodb" - 云数据库 。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeIndexRecommendInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexRecommendInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeIndexRecommendInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeIndexRecommendInfoResponseParams struct {
	// 索引推荐的集合数量。
	CollectionNum *int64 `json:"CollectionNum,omitnil,omitempty" name:"CollectionNum"`

	// 索引推荐的索引数量。
	IndexNum *int64 `json:"IndexNum,omitnil,omitempty" name:"IndexNum"`

	// 索引项。
	Items []*MongoDBIndex `json:"Items,omitnil,omitempty" name:"Items"`

	// 优化级别，1-4，优先级从高到低。
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 历史优化数。
	Optimized *int64 `json:"Optimized,omitnil,omitempty" name:"Optimized"`

	// 累计优化条数。
	OptimizedCount *int64 `json:"OptimizedCount,omitnil,omitempty" name:"OptimizedCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeIndexRecommendInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeIndexRecommendInfoResponseParams `json:"Response"`
}

func (r *DescribeIndexRecommendInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeIndexRecommendInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInterfaceEncryptKeyV2RequestParams struct {

}

type DescribeInterfaceEncryptKeyV2Request struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeInterfaceEncryptKeyV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInterfaceEncryptKeyV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInterfaceEncryptKeyV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInterfaceEncryptKeyV2ResponseParams struct {
	// <p>RSA 公钥，Base64 编码格式，用于前端加密敏感数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PublicKey *string `json:"PublicKey,omitnil,omitempty" name:"PublicKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInterfaceEncryptKeyV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeInterfaceEncryptKeyV2ResponseParams `json:"Response"`
}

func (r *DescribeInterfaceEncryptKeyV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInterfaceEncryptKeyV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMailProfileRequestParams struct {
	// 配置类型，支持值包括："dbScan_mail_configuration" - 数据库巡检邮件配置，"scheduler_mail_configuration" - 定期生成邮件配置。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 分页偏移量。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单位，最大支持50。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 根据邮件配置名称查询，定期发送的邮件配置名称遵循："scheduler_"+{instanceId}的规则。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`
}

type DescribeMailProfileRequest struct {
	*tchttp.BaseRequest
	
	// 配置类型，支持值包括："dbScan_mail_configuration" - 数据库巡检邮件配置，"scheduler_mail_configuration" - 定期生成邮件配置。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 分页偏移量。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页单位，最大支持50。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 根据邮件配置名称查询，定期发送的邮件配置名称遵循："scheduler_"+{instanceId}的规则。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`
}

func (r *DescribeMailProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMailProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProfileType")
	delete(f, "Product")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "ProfileName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMailProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMailProfileResponseParams struct {
	// 邮件配置详情。
	ProfileList []*UserProfile `json:"ProfileList,omitnil,omitempty" name:"ProfileList"`

	// 邮件配置总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMailProfileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMailProfileResponseParams `json:"Response"`
}

func (r *DescribeMailProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMailProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricTopProxiesRequestParams struct {
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 指标 eg: cpu_util, connections
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 默认前20条
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMetricTopProxiesRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 指标 eg: cpu_util, connections
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 默认前20条
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMetricTopProxiesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricTopProxiesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Metric")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMetricTopProxiesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMetricTopProxiesResponseParams struct {
	// 命令列表
	Data []*RedisMetricTopProxiesData `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMetricTopProxiesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMetricTopProxiesResponseParams `json:"Response"`
}

func (r *DescribeMetricTopProxiesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMetricTopProxiesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMongoDBProcessListRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值：mongodb</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>线程的ID，用于筛选线程列表。</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>线程的操作主机地址，用于筛选线程列表。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库，用于筛选线程列表,如果是多个 使用 &#39;,&#39;  分割</p>
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>命令类型 ,如果是多个 使用 &#39;,&#39;  分割</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>线程的操作时长最小值，单位秒，用于筛选操作时长大于该值的线程列表。</p>
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>返回数量，默认20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMongoDBProcessListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值：mongodb</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>线程的ID，用于筛选线程列表。</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>线程的操作主机地址，用于筛选线程列表。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库，用于筛选线程列表,如果是多个 使用 &#39;,&#39;  分割</p>
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>命令类型 ,如果是多个 使用 &#39;,&#39;  分割</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>线程的操作时长最小值，单位秒，用于筛选操作时长大于该值的线程列表。</p>
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>返回数量，默认20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMongoDBProcessListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMongoDBProcessListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "ID")
	delete(f, "Host")
	delete(f, "DB")
	delete(f, "Type")
	delete(f, "Time")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMongoDBProcessListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMongoDBProcessListResponseParams struct {
	// <p>数据</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList *MongoDBProcessList `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMongoDBProcessListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMongoDBProcessListResponseParams `json:"Response"`
}

func (r *DescribeMongoDBProcessListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMongoDBProcessListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMySqlProcessListRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。<strong>其中 dcdb(即TDSQL MySQL) 的查询入参InstanceId特殊，需要使用 ClusterId + &amp; + InstanceId 来组合代替， 如：<code>tdsqlshard-s1230&amp;shard-abcd</code></strong></p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>线程的ID，用于筛选线程列表。</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>线程的操作账号名，用于筛选线程列表。</p>
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>线程的操作主机地址，用于筛选线程列表。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库，用于筛选线程列表。</p>
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>线程的操作状态。包含以下枚举值：Sending data​-线程正在处理查询结果， ​Sorting result​-线程正在对查询结果进行排序​，Creating tmp table​-线程正在创建临时表，Altering table​-线程正在执行表结构变更，Updating-线程执行更新中。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>线程的执行类型。包含以下枚举值：Sleep-线程处于空闲状态，Query-线程正在执行一个查询，Connect-从服务器连接到主服务器，Execute-线程正在执行预处理语句。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>线程的操作时长最小值，单位秒，用于筛选操作时长大于该值的线程列表。</p>
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>线程的操作语句，用于筛选线程列表。</p>
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>返回数量，默认20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;mariadb&quot;-mariadb;&quot;cynosdb&quot;-TDSQL-C for MySQL ;&quot;dcdb&quot;-TDSQL MySQL 默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>会话统计的维度信息,可以多个维度。</p>
	StatDimensions []*StatDimension `json:"StatDimensions,omitnil,omitempty" name:"StatDimensions"`
}

type DescribeMySqlProcessListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。<strong>其中 dcdb(即TDSQL MySQL) 的查询入参InstanceId特殊，需要使用 ClusterId + &amp; + InstanceId 来组合代替， 如：<code>tdsqlshard-s1230&amp;shard-abcd</code></strong></p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>线程的ID，用于筛选线程列表。</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>线程的操作账号名，用于筛选线程列表。</p>
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>线程的操作主机地址，用于筛选线程列表。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库，用于筛选线程列表。</p>
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>线程的操作状态。包含以下枚举值：Sending data​-线程正在处理查询结果， ​Sorting result​-线程正在对查询结果进行排序​，Creating tmp table​-线程正在创建临时表，Altering table​-线程正在执行表结构变更，Updating-线程执行更新中。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>线程的执行类型。包含以下枚举值：Sleep-线程处于空闲状态，Query-线程正在执行一个查询，Connect-从服务器连接到主服务器，Execute-线程正在执行预处理语句。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>线程的操作时长最小值，单位秒，用于筛选操作时长大于该值的线程列表。</p>
	Time *uint64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>线程的操作语句，用于筛选线程列表。</p>
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>返回数量，默认20。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;mariadb&quot;-mariadb;&quot;cynosdb&quot;-TDSQL-C for MySQL ;&quot;dcdb&quot;-TDSQL MySQL 默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>会话统计的维度信息,可以多个维度。</p>
	StatDimensions []*StatDimension `json:"StatDimensions,omitnil,omitempty" name:"StatDimensions"`
}

func (r *DescribeMySqlProcessListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMySqlProcessListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ID")
	delete(f, "User")
	delete(f, "Host")
	delete(f, "DB")
	delete(f, "State")
	delete(f, "Command")
	delete(f, "Time")
	delete(f, "Info")
	delete(f, "Limit")
	delete(f, "Product")
	delete(f, "StatDimensions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMySqlProcessListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMySqlProcessListResponseParams struct {
	// <p>实时线程列表。</p>
	ProcessList []*MySqlProcess `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// <p>sql会话统计信息。如果请求参数中包含StatDimensions，该参数则可能返回，否则不返回。</p>
	Statistics []*StatisticInfo `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMySqlProcessListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMySqlProcessListResponseParams `json:"Response"`
}

func (r *DescribeMySqlProcessListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMySqlProcessListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNoPrimaryKeyTablesRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，如2021-05-27，最早为30天前的日期。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeNoPrimaryKeyTablesRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，如2021-05-27，最早为30天前的日期。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 查询数目，默认为20，最大为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeNoPrimaryKeyTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNoPrimaryKeyTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Date")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNoPrimaryKeyTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNoPrimaryKeyTablesResponseParams struct {
	// 无主键表总数。
	NoPrimaryKeyTableCount *int64 `json:"NoPrimaryKeyTableCount,omitnil,omitempty" name:"NoPrimaryKeyTableCount"`

	// 与昨日扫描无主键表的差值，正数为增加，负数为减少，0为无变化。
	NoPrimaryKeyTableCountDiff *int64 `json:"NoPrimaryKeyTableCountDiff,omitnil,omitempty" name:"NoPrimaryKeyTableCountDiff"`

	// 记录的无主键表总数（不超过无主键表总数），可用于分页查询。
	NoPrimaryKeyTableRecordCount *int64 `json:"NoPrimaryKeyTableRecordCount,omitnil,omitempty" name:"NoPrimaryKeyTableRecordCount"`

	// 无主键表列表。
	NoPrimaryKeyTables []*Table `json:"NoPrimaryKeyTables,omitnil,omitempty" name:"NoPrimaryKeyTables"`

	// 采集时间戳（秒）。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNoPrimaryKeyTablesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNoPrimaryKeyTablesResponseParams `json:"Response"`
}

func (r *DescribeNoPrimaryKeyTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNoPrimaryKeyTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeProcessListMongodbParams struct {
	// <p>线程的ID，用于筛选线程列表。</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>线程的操作主机地址，用于筛选线程列表。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库，用于筛选线程列表，如果是多个使用 &#39;,&#39; 分割。</p>
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// <p>命令过滤条件（本地扩展参数，非 v1 官方入参）。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>线程的操作时长最小值，单位秒，用于筛选操作时长大于该值的线程列表。</p>
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>命令类型，如果是多个使用 &#39;,&#39; 分割。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeProcessListMysqlParams struct {
	// <p>用户名过滤条件。</p>
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>主机地址过滤条件。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>数据库名过滤条件。</p>
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// <p>命令过滤条件，支持 &quot;Not Sleep&quot; 表示非睡眠连接。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>执行时间阈值（秒）过滤条件。</p>
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>会话ID过滤条件。</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>会话状态过滤条件。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>SQL信息过滤条件。</p>
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>会话统计维度，目前仅支持 SqlTag。示例：[{&quot;Dimension&quot;:&quot;SqlTag&quot;,&quot;Data&quot;:[&quot;p=position&quot;,&quot;c=idCard&quot;]}]。</p>
	StatDimensions []*StatDimension `json:"StatDimensions,omitnil,omitempty" name:"StatDimensions"`
}

type DescribeProcessListPostgresParams struct {
	// <p>会话状态过滤条件。</p>
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>进程ID过滤条件。</p>
	Pid *int64 `json:"Pid,omitnil,omitempty" name:"Pid"`

	// <p>主机地址过滤条件。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>数据库名过滤条件。</p>
	DbName *string `json:"DbName,omitnil,omitempty" name:"DbName"`

	// <p>用户名过滤条件。</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>SQL信息过滤条件。</p>
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>应用名过滤条件。</p>
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>语句开始时间过滤条件。</p>
	StatementStart *string `json:"StatementStart,omitnil,omitempty" name:"StatementStart"`
}

type DescribeProcessListRedisParams struct {
	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeProcessListSqlServerParams struct {
	// <p>会话ID过滤条件。</p>
	SessionId *int64 `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>主机名过滤条件，模糊匹配。</p>
	HostName *string `json:"HostName,omitnil,omitempty" name:"HostName"`

	// <p>登录名过滤条件。</p>
	LoginName *string `json:"LoginName,omitnil,omitempty" name:"LoginName"`

	// <p>数据库名过滤条件。</p>
	DbName *string `json:"DbName,omitnil,omitempty" name:"DbName"`

	// <p>会话状态过滤条件，如 running / sleeping / suspended。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>命令类型过滤条件，支持 &quot;Not Sleep&quot; 表示非睡眠连接。</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>SQL 文本模糊过滤条件。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>执行时长阈值（秒）过滤条件，仅返回执行时长不小于该值的会话。</p>
	Time *int64 `json:"Time,omitnil,omitempty" name:"Time"`
}

// Predefined struct for user
type DescribeProcessListV2RequestParams struct {
	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（云原生数据库 CynosDB）、tdstore（TDSQL TDStore）、postgres（云数据库 PostgreSQL）、mongodb（云数据库 MongoDB）、redis（云数据库 Redis）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例节点ID。</p>
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// <p>节点ID列表。</p>
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// <p>查询数目，默认为20。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否返回统计信息。</p>
	Statistics *bool `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// <p>MySQL系列产品(mysql, cynosdb, dcdb, mariadb, tdstore, dbbrain-mysql)特有参数。</p>
	Mysql *DescribeProcessListMysqlParams `json:"Mysql,omitnil,omitempty" name:"Mysql"`

	// <p>MongoDB特有参数。</p>
	Mongodb *DescribeProcessListMongodbParams `json:"Mongodb,omitnil,omitempty" name:"Mongodb"`

	// <p>PostgreSQL特有参数。</p>
	Postgres *DescribeProcessListPostgresParams `json:"Postgres,omitnil,omitempty" name:"Postgres"`

	// <p>Redis特有参数。</p>
	Redis *DescribeProcessListRedisParams `json:"Redis,omitnil,omitempty" name:"Redis"`

	// <p>SQL Server特有参数。</p>
	Sqlserver *DescribeProcessListSqlServerParams `json:"Sqlserver,omitnil,omitempty" name:"Sqlserver"`
}

type DescribeProcessListV2Request struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（云原生数据库 CynosDB）、tdstore（TDSQL TDStore）、postgres（云数据库 PostgreSQL）、mongodb（云数据库 MongoDB）、redis（云数据库 Redis）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>实例节点ID。</p>
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// <p>节点ID列表。</p>
	NodeIds []*string `json:"NodeIds,omitnil,omitempty" name:"NodeIds"`

	// <p>查询数目，默认为20。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>是否返回统计信息。</p>
	Statistics *bool `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// <p>MySQL系列产品(mysql, cynosdb, dcdb, mariadb, tdstore, dbbrain-mysql)特有参数。</p>
	Mysql *DescribeProcessListMysqlParams `json:"Mysql,omitnil,omitempty" name:"Mysql"`

	// <p>MongoDB特有参数。</p>
	Mongodb *DescribeProcessListMongodbParams `json:"Mongodb,omitnil,omitempty" name:"Mongodb"`

	// <p>PostgreSQL特有参数。</p>
	Postgres *DescribeProcessListPostgresParams `json:"Postgres,omitnil,omitempty" name:"Postgres"`

	// <p>Redis特有参数。</p>
	Redis *DescribeProcessListRedisParams `json:"Redis,omitnil,omitempty" name:"Redis"`

	// <p>SQL Server特有参数。</p>
	Sqlserver *DescribeProcessListSqlServerParams `json:"Sqlserver,omitnil,omitempty" name:"Sqlserver"`
}

func (r *DescribeProcessListV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProcessListV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "InstanceNodeId")
	delete(f, "NodeIds")
	delete(f, "Limit")
	delete(f, "Statistics")
	delete(f, "Mysql")
	delete(f, "Mongodb")
	delete(f, "Postgres")
	delete(f, "Redis")
	delete(f, "Sqlserver")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProcessListV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProcessListV2ResponseParams struct {
	// <p>MySQL系列产品（mysql/cynosdb/tdstore/dcdb/mariadb）的会话列表结果。当产品为 mysql/cynosdb/tdstore/dcdb/mariadb 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MysqlResult *MysqlProcessResult `json:"MysqlResult,omitnil,omitempty" name:"MysqlResult"`

	// <p>MongoDB产品的会话列表结果。当产品为 mongodb 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MongodbResult *MongodbProcessResult `json:"MongodbResult,omitnil,omitempty" name:"MongodbResult"`

	// <p>PostgreSQL产品的会话列表结果。当产品为 postgres 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostgresResult *PostgresProcessResult `json:"PostgresResult,omitnil,omitempty" name:"PostgresResult"`

	// <p>Redis产品的会话列表结果。当产品为 redis 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RedisResult *RedisProcessResult `json:"RedisResult,omitnil,omitempty" name:"RedisResult"`

	// <p>SQL Server产品的会话列表结果。当产品为 sqlserver 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlserverResult *SqlServerProcessResult `json:"SqlserverResult,omitnil,omitempty" name:"SqlserverResult"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProcessListV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeProcessListV2ResponseParams `json:"Response"`
}

func (r *DescribeProcessListV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProcessListV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProxyProcessStatisticsRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 该实例下需要查询的某一个 ProxyID 。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 返回数量。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 偏移量，默认0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 按照某字段排序。支持值包括："AllConn"，"ActiveConn"，"Ip"。
	// 其中：
	// 
	// - AllConn ：表示总连接数（活跃连接 + 非活跃连接）
	// - ActiveConn：表示活跃连接数
	// - Ip：表示 IP 地址
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 排序方向。支持值包括："DESC"，"ASC"。
	// 其中：
	// 
	// - DESC：降序
	// - ASC：升序
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`
}

type DescribeProxyProcessStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 该实例下需要查询的某一个 ProxyID 。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 返回数量。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 偏移量，默认0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 按照某字段排序。支持值包括："AllConn"，"ActiveConn"，"Ip"。
	// 其中：
	// 
	// - AllConn ：表示总连接数（活跃连接 + 非活跃连接）
	// - ActiveConn：表示活跃连接数
	// - Ip：表示 IP 地址
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 排序方向。支持值包括："DESC"，"ASC"。
	// 其中：
	// 
	// - DESC：降序
	// - ASC：升序
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`
}

func (r *DescribeProxyProcessStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProxyProcessStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "InstanceProxyId")
	delete(f, "Limit")
	delete(f, "Product")
	delete(f, "Offset")
	delete(f, "SortBy")
	delete(f, "OrderDirection")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProxyProcessStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProxyProcessStatisticsResponseParams struct {
	// 实时会话统计详情。
	ProcessStatistics *ProcessStatistic `json:"ProcessStatistics,omitnil,omitempty" name:"ProcessStatistics"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProxyProcessStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProxyProcessStatisticsResponseParams `json:"Response"`
}

func (r *DescribeProxyProcessStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProxyProcessStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProxySessionKillTasksRequestParams struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// kill 会话异步任务 ID,  接口 CreateProxySessionKillTask 调用成功后获取。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeProxySessionKillTasksRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// kill 会话异步任务 ID,  接口 CreateProxySessionKillTask 调用成功后获取。
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeProxySessionKillTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProxySessionKillTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "AsyncRequestIds")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProxySessionKillTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProxySessionKillTasksResponseParams struct {
	// kill 任务的详情。
	Tasks []*TaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// 任务总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProxySessionKillTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProxySessionKillTasksResponseParams `json:"Response"`
}

func (r *DescribeProxySessionKillTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProxySessionKillTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisBigKeyAnalysisTasksRequestParams struct {
	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeRedisBigKeyAnalysisTasksRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeRedisBigKeyAnalysisTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisBigKeyAnalysisTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisBigKeyAnalysisTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisBigKeyAnalysisTasksResponseParams struct {
	// 任务总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 任务列表。
	Tasks []*RedisBigKeyTask `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisBigKeyAnalysisTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisBigKeyAnalysisTasksResponseParams `json:"Response"`
}

func (r *DescribeRedisBigKeyAnalysisTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisBigKeyAnalysisTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCmdPerfTimeSeriesRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 需要分析的redis命令
	CommandList []*string `json:"CommandList,omitnil,omitempty" name:"CommandList"`

	// 监控指标，包括：qps,latency_p99,latency_avg,latency_max，以逗号分隔
	// 其中：
	// qps          - 每秒查询率  
	// latency_p99  - 99分位延迟  
	// latency_avg  - 平均延迟  
	// latency_max  - 最大延迟  
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// Period，监控指标时间粒度，单位秒，若不提供则根据开始时间和结束时间取默认值
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`
}

type DescribeRedisCmdPerfTimeSeriesRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 需要分析的redis命令
	CommandList []*string `json:"CommandList,omitnil,omitempty" name:"CommandList"`

	// 监控指标，包括：qps,latency_p99,latency_avg,latency_max，以逗号分隔
	// 其中：
	// qps          - 每秒查询率  
	// latency_p99  - 99分位延迟  
	// latency_avg  - 平均延迟  
	// latency_max  - 最大延迟  
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// Period，监控指标时间粒度，单位秒，若不提供则根据开始时间和结束时间取默认值
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`
}

func (r *DescribeRedisCmdPerfTimeSeriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCmdPerfTimeSeriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "CommandList")
	delete(f, "Metric")
	delete(f, "Period")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisCmdPerfTimeSeriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCmdPerfTimeSeriesResponseParams struct {
	// redis命令延迟趋势
	CmdPerfList []*CmdPerfInfo `json:"CmdPerfList,omitnil,omitempty" name:"CmdPerfList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisCmdPerfTimeSeriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisCmdPerfTimeSeriesResponseParams `json:"Response"`
}

func (r *DescribeRedisCmdPerfTimeSeriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCmdPerfTimeSeriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCommandCostStatisticsRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeRedisCommandCostStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeRedisCommandCostStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCommandCostStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisCommandCostStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCommandCostStatisticsResponseParams struct {
	// redis延迟分布区间
	CmdCostGroups []*CmdCostGroup `json:"CmdCostGroups,omitnil,omitempty" name:"CmdCostGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisCommandCostStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisCommandCostStatisticsResponseParams `json:"Response"`
}

func (r *DescribeRedisCommandCostStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCommandCostStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCommandOverviewRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeRedisCommandOverviewRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2025-03-17T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2025-03-17T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeRedisCommandOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCommandOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisCommandOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisCommandOverviewResponseParams struct {
	// redis访问命令统计
	CmdList []*RedisCmdInfo `json:"CmdList,omitnil,omitempty" name:"CmdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisCommandOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisCommandOverviewResponseParams `json:"Response"`
}

func (r *DescribeRedisCommandOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisCommandOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisProcessListRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询的Proxy节点数量上限，默认值为20，最大值为50。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Proxy节点的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeRedisProcessListRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询的Proxy节点数量上限，默认值为20，最大值为50。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Proxy节点的偏移量，默认值为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeRedisProcessListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisProcessListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisProcessListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisProcessListResponseParams struct {
	// 该实例的Proxy节点数量，可用于分页查询。
	ProxyCount *int64 `json:"ProxyCount,omitnil,omitempty" name:"ProxyCount"`

	// 实时会话详情列表。
	Processes []*Process `json:"Processes,omitnil,omitempty" name:"Processes"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisProcessListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisProcessListResponseParams `json:"Response"`
}

func (r *DescribeRedisProcessListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisProcessListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisSlowLogTopSqlsRequestParams struct {
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Redis Proxy节点ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 排序键，支持ExecTimes,QueryTime,QueryTimeMax,QueryTimeAvg等排序键，默认为QueryTime。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeRedisSlowLogTopSqlsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Redis Proxy节点ID。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 排序键，支持ExecTimes,QueryTime,QueryTimeMax,QueryTimeAvg等排序键，默认为QueryTime。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeRedisSlowLogTopSqlsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisSlowLogTopSqlsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "InstanceProxyId")
	delete(f, "SortBy")
	delete(f, "OrderBy")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisSlowLogTopSqlsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisSlowLogTopSqlsResponseParams struct {
	// 符合条件的记录总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 慢日志 top sql 列表。
	Rows []*SlowLogAgg `json:"Rows,omitnil,omitempty" name:"Rows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisSlowLogTopSqlsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisSlowLogTopSqlsResponseParams `json:"Response"`
}

func (r *DescribeRedisSlowLogTopSqlsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisSlowLogTopSqlsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopBigKeysRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询某个日期最新的任务，如2021-05-27，最早可为前30天的日期。该参数与AsyncRequestId参数不可同时为空。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 排序字段，取值包括Capacity - 内存，ItemCount - 元素数量，默认为Capacity。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// key类型筛选条件，默认为不进行筛选，取值包括string, list, set, hash, sortedset, stream。
	KeyType *string `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// 查询数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 异步任务ID。当为空时，选择最近任务的ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 分片节点序号列表。当列表为空时，选择所有分片节点。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`

	// 是否仅查询未设置过期时间的大Key。
	// 当为true时，仅查询未设置过期时间的大Key，默认为false。
	UnExpireKey *bool `json:"UnExpireKey,omitnil,omitempty" name:"UnExpireKey"`
}

type DescribeRedisTopBigKeysRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询某个日期最新的任务，如2021-05-27，最早可为前30天的日期。该参数与AsyncRequestId参数不可同时为空。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 排序字段，取值包括Capacity - 内存，ItemCount - 元素数量，默认为Capacity。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// key类型筛选条件，默认为不进行筛选，取值包括string, list, set, hash, sortedset, stream。
	KeyType *string `json:"KeyType,omitnil,omitempty" name:"KeyType"`

	// 查询数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 异步任务ID。当为空时，选择最近任务的ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 分片节点序号列表。当列表为空时，选择所有分片节点。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`

	// 是否仅查询未设置过期时间的大Key。
	// 当为true时，仅查询未设置过期时间的大Key，默认为false。
	UnExpireKey *bool `json:"UnExpireKey,omitnil,omitempty" name:"UnExpireKey"`
}

func (r *DescribeRedisTopBigKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopBigKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Date")
	delete(f, "SortBy")
	delete(f, "KeyType")
	delete(f, "Limit")
	delete(f, "AsyncRequestId")
	delete(f, "ShardIds")
	delete(f, "UnExpireKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisTopBigKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopBigKeysResponseParams struct {
	// top key列表。
	TopKeys []*RedisKeySpaceData `json:"TopKeys,omitnil,omitempty" name:"TopKeys"`

	// 采集时间戳（秒）。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisTopBigKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisTopBigKeysResponseParams `json:"Response"`
}

func (r *DescribeRedisTopBigKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopBigKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopCostCommandsRequestParams struct {
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 默认前20条
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeRedisTopCostCommandsRequest struct {
	*tchttp.BaseRequest
	
	// 开始时间，如“2021-05-27 00:00:00”，支持的最早查询时间为当前时间的前30天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2021-05-27 01:00:00”，支持的最早查询时间为当前时间的前30天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 实例ID列表。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括："mysql" - 云数据库 MySQL，"redis" - 云数据库 Redis，"mariadb"-数据库mariadb    默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 默认前20条
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeRedisTopCostCommandsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopCostCommandsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisTopCostCommandsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopCostCommandsResponseParams struct {
	// 命令列表
	TopCostCmdList []*RedisCostCmd `json:"TopCostCmdList,omitnil,omitempty" name:"TopCostCmdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisTopCostCommandsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisTopCostCommandsResponseParams `json:"Response"`
}

func (r *DescribeRedisTopCostCommandsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopCostCommandsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopHotKeysRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2024-09-22T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2024-09-22T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Redis 节点数组。
	InstanceNodeIds []*string `json:"InstanceNodeIds,omitnil,omitempty" name:"InstanceNodeIds"`

	// top 数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeRedisTopHotKeysRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2024-09-22T00:00:00+00:00”。0天 < 当前服务器时间 - 开始时间 <= 10天。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2024-09-22T01:00:00+00:00”，0天 < 结束时间 - 开始时间 <= 10天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，仅仅支持值 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Redis 节点数组。
	InstanceNodeIds []*string `json:"InstanceNodeIds,omitnil,omitempty" name:"InstanceNodeIds"`

	// top 数目，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeRedisTopHotKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopHotKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "InstanceNodeIds")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisTopHotKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopHotKeysResponseParams struct {
	// 热Key分析结果
	TopHotKeys []*TopHotKeys `json:"TopHotKeys,omitnil,omitempty" name:"TopHotKeys"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisTopHotKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisTopHotKeysResponseParams `json:"Response"`
}

func (r *DescribeRedisTopHotKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopHotKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopKeyPrefixListRequestParams struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，如2021-05-27，最早可为前30天的日期。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询数目，默认为20，最大值为500。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分片ID数组。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`
}

type DescribeRedisTopKeyPrefixListRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 查询日期，如2021-05-27，最早可为前30天的日期。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询数目，默认为20，最大值为500。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分片ID数组。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`
}

func (r *DescribeRedisTopKeyPrefixListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopKeyPrefixListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Date")
	delete(f, "Product")
	delete(f, "Limit")
	delete(f, "ShardIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisTopKeyPrefixListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisTopKeyPrefixListResponseParams struct {
	// top key前缀列表。
	Items []*RedisPreKeySpaceData `json:"Items,omitnil,omitempty" name:"Items"`

	// 采集时间戳（秒）。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisTopKeyPrefixListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisTopKeyPrefixListResponseParams `json:"Response"`
}

func (r *DescribeRedisTopKeyPrefixListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisTopKeyPrefixListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisUnExpiredKeyStatisticsRequestParams struct {
	// 实例 ID。可通过接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询某个日期最新的任务，如2021-05-27，最早可为前30天的日期。该参数与AsyncRequestId参数不可同时为空。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 异步任务ID。当为空时，选择最近任务的ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 分片节点序号列表。当列表为空时，选择所有分片节点。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`
}

type DescribeRedisUnExpiredKeyStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括 "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 查询某个日期最新的任务，如2021-05-27，最早可为前30天的日期。该参数与AsyncRequestId参数不可同时为空。
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 异步任务ID。当为空时，选择最近任务的ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 分片节点序号列表。当列表为空时，选择所有分片节点。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`
}

func (r *DescribeRedisUnExpiredKeyStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisUnExpiredKeyStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Date")
	delete(f, "AsyncRequestId")
	delete(f, "ShardIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRedisUnExpiredKeyStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRedisUnExpiredKeyStatisticsResponseParams struct {
	// 全量Key的聚合分布信息列表。
	SeriesData []*RedisGlobalKeyInfo `json:"SeriesData,omitnil,omitempty" name:"SeriesData"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRedisUnExpiredKeyStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRedisUnExpiredKeyStatisticsResponseParams `json:"Response"`
}

func (r *DescribeRedisUnExpiredKeyStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRedisUnExpiredKeyStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityAuditLogDownloadUrlsRequestParams struct {
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 异步任务Id。
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeSecurityAuditLogDownloadUrlsRequest struct {
	*tchttp.BaseRequest
	
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 异步任务Id。
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeSecurityAuditLogDownloadUrlsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityAuditLogDownloadUrlsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecAuditGroupId")
	delete(f, "AsyncRequestId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSecurityAuditLogDownloadUrlsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityAuditLogDownloadUrlsResponseParams struct {
	// 导出结果的COS链接列表。当结果集很大时，可能会切分为多个url下载。
	Urls []*string `json:"Urls,omitnil,omitempty" name:"Urls"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSecurityAuditLogDownloadUrlsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSecurityAuditLogDownloadUrlsResponseParams `json:"Response"`
}

func (r *DescribeSecurityAuditLogDownloadUrlsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityAuditLogDownloadUrlsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityAuditLogExportTasksRequestParams struct {
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 日志导出任务Id列表。
	AsyncRequestIds []*uint64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 偏移量，默认0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeSecurityAuditLogExportTasksRequest struct {
	*tchttp.BaseRequest
	
	// 安全审计组Id。
	SecAuditGroupId *string `json:"SecAuditGroupId,omitnil,omitempty" name:"SecAuditGroupId"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 日志导出任务Id列表。
	AsyncRequestIds []*uint64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// 偏移量，默认0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeSecurityAuditLogExportTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityAuditLogExportTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecAuditGroupId")
	delete(f, "Product")
	delete(f, "AsyncRequestIds")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSecurityAuditLogExportTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecurityAuditLogExportTasksResponseParams struct {
	// 安全审计日志导出任务列表。
	Tasks []*SecLogExportTaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// 安全审计日志导出任务总数。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSecurityAuditLogExportTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSecurityAuditLogExportTasksResponseParams `json:"Response"`
}

func (r *DescribeSecurityAuditLogExportTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecurityAuditLogExportTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogQueryTimeStatsRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2019-09-10 12:13:14”，截止时间与开始时间的间隔小于7天。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>&quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>Proxy节点ID。</p>
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// <p>实例节点ID。</p>
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// <p>查询类型，目前支持值：mongod，mongos。<br>其中：<br>mongod - MongoDB的数据存储节点<br>mongos - MongoDB的路由节点</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeSlowLogQueryTimeStatsRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2019-09-10 12:13:14”，截止时间与开始时间的间隔小于7天。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>&quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;redis&quot; - 云数据库 Redis，&quot;mongodb&quot; - 云数据库 MongoDB，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>Proxy节点ID。</p>
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// <p>实例节点ID。</p>
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// <p>查询类型，目前支持值：mongod，mongos。<br>其中：<br>mongod - MongoDB的数据存储节点<br>mongos - MongoDB的路由节点</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeSlowLogQueryTimeStatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogQueryTimeStatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "InstanceProxyId")
	delete(f, "InstanceNodeId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSlowLogQueryTimeStatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogQueryTimeStatsResponseParams struct {
	// <p>符合条件的记录总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>慢日志 top sql 列表。</p>
	Items []*SqlCostDistribution `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSlowLogQueryTimeStatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSlowLogQueryTimeStatsResponseParams `json:"Response"`
}

func (r *DescribeSlowLogQueryTimeStatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogQueryTimeStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogTimeSeriesStatsRequestParams struct {
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2019-09-10 12:13:14”，结束时间与开始时间的间隔最大可为7天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Proxy节点ID。	
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 实列节点ID。	
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 查询类型，目前支持值：mongod，mongos。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeSlowLogTimeSeriesStatsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 开始时间，如“2019-09-10 12:13:14”。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间，如“2019-09-10 12:13:14”，结束时间与开始时间的间隔最大可为7天。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，"redis" - 云数据库 Redis，"mongodb" - 云数据库 MongoDB，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// Proxy节点ID。	
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 实列节点ID。	
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 查询类型，目前支持值：mongod，mongos。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeSlowLogTimeSeriesStatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogTimeSeriesStatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "InstanceProxyId")
	delete(f, "InstanceNodeId")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSlowLogTimeSeriesStatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogTimeSeriesStatsResponseParams struct {
	// 柱间单位时间间隔，单位为秒。
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 单位时间间隔内慢日志数量统计。
	TimeSeries []*TimeSlice `json:"TimeSeries,omitnil,omitempty" name:"TimeSeries"`

	// 单位时间间隔内的实例 cpu 利用率监控数据。
	SeriesData *MonitorMetricSeriesData `json:"SeriesData,omitnil,omitempty" name:"SeriesData"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSlowLogTimeSeriesStatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSlowLogTimeSeriesStatsResponseParams `json:"Response"`
}

func (r *DescribeSlowLogTimeSeriesStatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogTimeSeriesStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogTopSqlsRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>排序键，目前支持 QueryTime,ExecTimes,RowsSent,LockTime以及RowsExamined 等排序键，默认为QueryTime。<br>其中：<br>QueryTime-查询耗时<br>ExecTimes-执行次数<br>RowsSent-返回行数<br>LockTime-锁等待时间<br>RowsExamined-扫描行数</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据库名称数组。</p>
	SchemaList []*SchemaItem `json:"SchemaList,omitnil,omitempty" name:"SchemaList"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL， &quot;tdstore&quot; - 云数据库TDSQL Boundless，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeSlowLogTopSqlsRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>排序键，目前支持 QueryTime,ExecTimes,RowsSent,LockTime以及RowsExamined 等排序键，默认为QueryTime。<br>其中：<br>QueryTime-查询耗时<br>ExecTimes-执行次数<br>RowsSent-返回行数<br>LockTime-锁等待时间<br>RowsExamined-扫描行数</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>排序方式，支持ASC（升序）以及DESC（降序），默认为DESC。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数据库名称数组。</p>
	SchemaList []*SchemaItem `json:"SchemaList,omitnil,omitempty" name:"SchemaList"`

	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB  for MySQL， &quot;tdstore&quot; - 云数据库TDSQL Boundless，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeSlowLogTopSqlsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogTopSqlsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "SortBy")
	delete(f, "OrderBy")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "SchemaList")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSlowLogTopSqlsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogTopSqlsResponseParams struct {
	// <p>符合条件的记录总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>慢日志 top sql 列表</p>
	Rows []*SlowLogTopSqlItem `json:"Rows,omitnil,omitempty" name:"Rows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSlowLogTopSqlsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSlowLogTopSqlsResponseParams `json:"Response"`
}

func (r *DescribeSlowLogTopSqlsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogTopSqlsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogUserHostStatsRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询范围的开始时间，格式: &quot;yyyy-MM-dd&#39;T&#39;HH:mm:ssXXX&quot;。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询范围的结束时间，格式: &quot;yyyy-MM-dd&#39;T&#39;HH:mm:ssXXX&quot;。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>SQL模板的MD5值</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>仅Redis产品使用；实例Proxy ID。</p>
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// <p>仅Redis产品使用；命令。</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`
}

type DescribeSlowLogUserHostStatsRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>查询范围的开始时间，格式: &quot;yyyy-MM-dd&#39;T&#39;HH:mm:ssXXX&quot;。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询范围的结束时间，格式: &quot;yyyy-MM-dd&#39;T&#39;HH:mm:ssXXX&quot;。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>服务产品类型，支持值：&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL，&quot;sqlserver&quot; - 云数据库 SQL Server，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>SQL模板的MD5值</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>仅Redis产品使用；实例Proxy ID。</p>
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// <p>仅Redis产品使用；命令。</p>
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`
}

func (r *DescribeSlowLogUserHostStatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogUserHostStatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Product")
	delete(f, "Md5")
	delete(f, "InstanceProxyId")
	delete(f, "Cmd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSlowLogUserHostStatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogUserHostStatsResponseParams struct {
	// <p>来源地址数目。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>各来源地址的慢日志占比详情列表。</p>
	Items []*SlowLogHost `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>各来源用户名的慢日志占比详情列表。</p>
	UserNameItems []*SlowLogUser `json:"UserNameItems,omitnil,omitempty" name:"UserNameItems"`

	// <p>来源用户数目。</p>
	UserTotalCount *int64 `json:"UserTotalCount,omitnil,omitempty" name:"UserTotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSlowLogUserHostStatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSlowLogUserHostStatsResponseParams `json:"Response"`
}

func (r *DescribeSlowLogUserHostStatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogUserHostStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogsRequestParams struct {
	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB for MySQL，&quot;tdstore&quot; - 云数据库TDSQL Boundless，&quot;sqlserver&quot; - 云数据库 SQL Server， 默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>sql 模板的 md5 值，可通过 <a href="https://cloud.tencent.com/document/product/1130/57784">DescribeSlowLogTopSqls</a> 接口获取。</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询数目，默认为20，最大为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>数据库列表</p>
	DB []*string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>关键字</p>
	Key []*string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>用户</p>
	User []*string `json:"User,omitnil,omitempty" name:"User"`

	// <p>IP 来源</p>
	Ip []*string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>耗时区间,耗时区间的左右边界分别对应数组的第0个元素和第一个元素</p>
	Time []*int64 `json:"Time,omitnil,omitempty" name:"Time"`
}

type DescribeSlowLogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型，支持值包括： &quot;mysql&quot; - 云数据库 MySQL， &quot;cynosdb&quot; - 云数据库 CynosDB for MySQL，&quot;tdstore&quot; - 云数据库TDSQL Boundless，&quot;sqlserver&quot; - 云数据库 SQL Server， 默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>sql 模板的 md5 值，可通过 <a href="https://cloud.tencent.com/document/product/1130/57784">DescribeSlowLogTopSqls</a> 接口获取。</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>开始时间，如“2019-09-10 12:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>截止时间，如“2019-09-11 10:13:14”，截止时间与开始时间的间隔小于7天。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>偏移量，默认为0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询数目，默认为20，最大为100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>数据库列表</p>
	DB []*string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>关键字</p>
	Key []*string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>用户</p>
	User []*string `json:"User,omitnil,omitempty" name:"User"`

	// <p>IP 来源</p>
	Ip []*string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>耗时区间,耗时区间的左右边界分别对应数组的第0个元素和第一个元素</p>
	Time []*int64 `json:"Time,omitnil,omitempty" name:"Time"`
}

func (r *DescribeSlowLogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "InstanceId")
	delete(f, "Md5")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "DB")
	delete(f, "Key")
	delete(f, "User")
	delete(f, "Ip")
	delete(f, "Time")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSlowLogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSlowLogsResponseParams struct {
	// <p>符合条件的记录总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>慢日志明细</p>
	Rows []*SlowLogInfoItem `json:"Rows,omitnil,omitempty" name:"Rows"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSlowLogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSlowLogsResponseParams `json:"Response"`
}

func (r *DescribeSlowLogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSlowLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlExplainV2RequestParams struct {
	// <p>服务产品类型。取值：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、dcdb（TDSQL MySQL 版）、mariadb（TDSQL MariaDB 版）、tdstore、 sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>待分析的 SQL 语句。仅支持单条 SELECT 语句；若以 EXPLAIN 开头会自动剥离 EXPLAIN 前缀后分析。最大 4096 字符。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>实例 ID。MySQL: cdb-xxxxxxx，TDSQL-C: cynosdbmysql-ins-xxxxxxx，MariaDB: tdsql-xxxxx，TDSQL-MySQL： '集群id&amp;分片id',如果TDSQL-MySQL数据库类型同时传入了集群id则instanceId字段只需要传入分片id。最大 64 字符。与 ClusterId 至少需传入其一。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>数据库名。可选，但建议填写；为空时按当前 SQL 上下文执行,会使用默认数据库兜底执行，如果SqlText采用的全限定名的库表字段，则当前schema可以不填写。最大 64 字符。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>集群 ID。仅 TDSQL-MySQL时使用，与 InstanceId 至少需传入其一。最大 64 字符。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>是否输出可视化执行树</p><p>默认值：false</p>
	Visual *bool `json:"Visual,omitnil,omitempty" name:"Visual"`
}

type DescribeSqlExplainV2Request struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型。取值：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、dcdb（TDSQL MySQL 版）、mariadb（TDSQL MariaDB 版）、tdstore、 sqlserver。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>待分析的 SQL 语句。仅支持单条 SELECT 语句；若以 EXPLAIN 开头会自动剥离 EXPLAIN 前缀后分析。最大 4096 字符。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>实例 ID。MySQL: cdb-xxxxxxx，TDSQL-C: cynosdbmysql-ins-xxxxxxx，MariaDB: tdsql-xxxxx，TDSQL-MySQL： '集群id&amp;分片id',如果TDSQL-MySQL数据库类型同时传入了集群id则instanceId字段只需要传入分片id。最大 64 字符。与 ClusterId 至少需传入其一。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>数据库名。可选，但建议填写；为空时按当前 SQL 上下文执行,会使用默认数据库兜底执行，如果SqlText采用的全限定名的库表字段，则当前schema可以不填写。最大 64 字符。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>集群 ID。仅 TDSQL-MySQL时使用，与 InstanceId 至少需传入其一。最大 64 字符。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>是否输出可视化执行树</p><p>默认值：false</p>
	Visual *bool `json:"Visual,omitnil,omitempty" name:"Visual"`
}

func (r *DescribeSqlExplainV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlExplainV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "SqlText")
	delete(f, "InstanceId")
	delete(f, "Schema")
	delete(f, "ClusterId")
	delete(f, "Visual")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSqlExplainV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlExplainV2ResponseParams struct {
	// <p>数据库名，回显请求中的 Schema。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>SQL 文本，回显请求中的 SqlText。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>SQL 涉及的表名列表。</p>
	Tables []*SqlExplainTableRefV2 `json:"Tables,omitnil,omitempty" name:"Tables"`

	// <p>执行计划详细信息。由数据库 EXPLAIN 输出透传，内容为 JSON 字符串，包含 Meta（列定义）与 Data（执行计划行）两部分；Format=JSON 时为 EXPLAIN FORMAT=JSON 的原始结果。</p>
	Explain *SqlExplainResultV2 `json:"Explain,omitnil,omitempty" name:"Explain"`

	// <p>执行计划字段说明列表。仅当请求 Visual=true 或走 SqlTemplateKey 路径时返回，用于前端展示字段中文释义。</p>
	FieldDesc []*SqlExplainFieldDescV2 `json:"FieldDesc,omitnil,omitempty" name:"FieldDesc"`

	// <p>可视化执行计划树，当Visual=true时返回</p>
	VisualExplain *string `json:"VisualExplain,omitnil,omitempty" name:"VisualExplain"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSqlExplainV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeSqlExplainV2ResponseParams `json:"Response"`
}

func (r *DescribeSqlExplainV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlExplainV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlFiltersRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务ID列表，用于筛选任务列表。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 任务状态列表，用于筛选任务列表，取值包括RUNNING - 运行中, FINISHED - 已完成, TERMINATED - 已终止。
	Statuses []*string `json:"Statuses,omitnil,omitempty" name:"Statuses"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeSqlFiltersRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 任务ID列表，用于筛选任务列表。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 任务状态列表，用于筛选任务列表，取值包括RUNNING - 运行中, FINISHED - 已完成, TERMINATED - 已终止。
	Statuses []*string `json:"Statuses,omitnil,omitempty" name:"Statuses"`

	// 偏移量，默认为0。
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeSqlFiltersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlFiltersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "FilterIds")
	delete(f, "Statuses")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSqlFiltersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlFiltersResponseParams struct {
	// 限流任务总数目。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 限流任务列表。
	Items []*SQLFilter `json:"Items,omitnil,omitempty" name:"Items"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSqlFiltersResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSqlFiltersResponseParams `json:"Response"`
}

func (r *DescribeSqlFiltersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlFiltersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlTemplateRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名。
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// SQL语句。
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeSqlTemplateRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名。
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// SQL语句。
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeSqlTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Schema")
	delete(f, "SqlText")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSqlTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSqlTemplateResponseParams struct {
	// 数据库名。
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// SQL语句。
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// SQL类型。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// SQL模板内容。
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// SQL模板ID。
	SqlId *int64 `json:"SqlId,omitnil,omitempty" name:"SqlId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSqlTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSqlTemplateResponseParams `json:"Response"`
}

func (r *DescribeSqlTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSqlTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTableSpaceDataRefreshTasksV2RequestParams struct {
	// <p>服务产品类型，mysql, cynosdb, dcdb, mariadb, postgres, mongodb, tdstore, sqlserver</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>集群 ID（dcdb 产品场景使用，与 InstanceId 二选一）。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>实例 ID，可选；为空时按用户维度查询。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>AsyncRequestIds（字段详细说明待补充）</p>
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// <p>TaskStatuses（字段详细说明待补充）</p>
	TaskStatuses []*string `json:"TaskStatuses,omitnil,omitempty" name:"TaskStatuses"`

	// <p>任务创建时间起始（含），格式 yyyy-MM-dd HH:mm:ss。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务创建时间结束（含），格式 yyyy-MM-dd HH:mm:ss。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>默认 CreateTime。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>默认 DESC。</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>查询开始位置（偏移量），默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>列表查询数量，默认 10。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTableSpaceDataRefreshTasksV2Request struct {
	*tchttp.BaseRequest
	
	// <p>服务产品类型，mysql, cynosdb, dcdb, mariadb, postgres, mongodb, tdstore, sqlserver</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>集群 ID（dcdb 产品场景使用，与 InstanceId 二选一）。</p>
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>实例 ID，可选；为空时按用户维度查询。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>AsyncRequestIds（字段详细说明待补充）</p>
	AsyncRequestIds []*int64 `json:"AsyncRequestIds,omitnil,omitempty" name:"AsyncRequestIds"`

	// <p>TaskStatuses（字段详细说明待补充）</p>
	TaskStatuses []*string `json:"TaskStatuses,omitnil,omitempty" name:"TaskStatuses"`

	// <p>任务创建时间起始（含），格式 yyyy-MM-dd HH:mm:ss。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务创建时间结束（含），格式 yyyy-MM-dd HH:mm:ss。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>默认 CreateTime。</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>默认 DESC。</p>
	OrderDirection *string `json:"OrderDirection,omitnil,omitempty" name:"OrderDirection"`

	// <p>查询开始位置（偏移量），默认 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>列表查询数量，默认 10。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTableSpaceDataRefreshTasksV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTableSpaceDataRefreshTasksV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "ClusterId")
	delete(f, "InstanceId")
	delete(f, "AsyncRequestIds")
	delete(f, "TaskStatuses")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "OrderBy")
	delete(f, "OrderDirection")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTableSpaceDataRefreshTasksV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTableSpaceDataRefreshTasksV2ResponseParams struct {
	// <p>任务列表。</p>
	Tasks []*TableSpaceDataRefreshTasksTaskInfo `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>查询结果总数量。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTableSpaceDataRefreshTasksV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeTableSpaceDataRefreshTasksV2ResponseParams `json:"Response"`
}

func (r *DescribeTableSpaceDataRefreshTasksV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTableSpaceDataRefreshTasksV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTableSpaceDataV2RequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型（用于云 API 平台路由到对应产品后端）。取值：mysql / cynosdb / mariadb / postgres / mongodb / sqlserver 等。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>数据库名（PG 系产品的 schema 名；MongoDB 为 database 名；MySQL / CynosDB / SqlServer 为库名）。PostgreSQL / MySQL / CynosDB / SqlServer 必传；MongoDB 可不传（底层使用 optString(&quot;&quot;), 不传时按空库名查询）。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（MongoDB 场景下为 collection 名，如 oplog.rs）。PostgreSQL / MySQL / CynosDB / SqlServer 必传；MongoDB 可不传（底层对该字段为空时直接返回空列表而非报错）。</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>表所在的 Catalog（数据库目录）名。PostgreSQL / TBase 等 PG 系产品必传（例如 postgres），用于唯一定位 (catalog, schema, name) 三元组；MySQL / CynosDB / MongoDB / SqlServer 等非 PG 系产品可不传。</p>
	TableCatalog *string `json:"TableCatalog,omitnil,omitempty" name:"TableCatalog"`

	// <p>查询日期，格式：yyyy-MM-dd。MySQL / CynosDB / PostgreSQL / SqlServer 可选（默认当天）；MongoDB 本接口不读取该字段（底层通过 dbbrain.collInfo 直接查询实时集合空间，不区分日期）。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。本接口（单表/单集合明细查询）均为可选：MySQL / CynosDB 可选，默认按 total_length 排序；PostgreSQL 可选，默认按 relation_size 排序；SqlServer 本接口不消费该字段的值；MongoDB 本接口完全不读取该字段。如需在 Top 表/库场景使用排序，请改用 DescribeTopSpaceTablesV2 / DescribeTopSpaceSchemasV2 接口。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回条数上限，默认 20，最大 100。MySQL / CynosDB / PostgreSQL 本接口会读取该参数控制明细条数；MongoDB 本接口不读取该字段（底层按入参 TableName 精确匹配返回集合明细，不受 Limit 控制）；SqlServer 本接口会校验但不消费其值。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>MongoDB 专用——表名/集合名是否按正则模糊匹配。默认 true。其他产品忽略该字段。</p>
	Regex *bool `json:"Regex,omitnil,omitempty" name:"Regex"`
}

type DescribeTableSpaceDataV2Request struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型（用于云 API 平台路由到对应产品后端）。取值：mysql / cynosdb / mariadb / postgres / mongodb / sqlserver 等。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>数据库名（PG 系产品的 schema 名；MongoDB 为 database 名；MySQL / CynosDB / SqlServer 为库名）。PostgreSQL / MySQL / CynosDB / SqlServer 必传；MongoDB 可不传（底层使用 optString(&quot;&quot;), 不传时按空库名查询）。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（MongoDB 场景下为 collection 名，如 oplog.rs）。PostgreSQL / MySQL / CynosDB / SqlServer 必传；MongoDB 可不传（底层对该字段为空时直接返回空列表而非报错）。</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>表所在的 Catalog（数据库目录）名。PostgreSQL / TBase 等 PG 系产品必传（例如 postgres），用于唯一定位 (catalog, schema, name) 三元组；MySQL / CynosDB / MongoDB / SqlServer 等非 PG 系产品可不传。</p>
	TableCatalog *string `json:"TableCatalog,omitnil,omitempty" name:"TableCatalog"`

	// <p>查询日期，格式：yyyy-MM-dd。MySQL / CynosDB / PostgreSQL / SqlServer 可选（默认当天）；MongoDB 本接口不读取该字段（底层通过 dbbrain.collInfo 直接查询实时集合空间，不区分日期）。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。本接口（单表/单集合明细查询）均为可选：MySQL / CynosDB 可选，默认按 total_length 排序；PostgreSQL 可选，默认按 relation_size 排序；SqlServer 本接口不消费该字段的值；MongoDB 本接口完全不读取该字段。如需在 Top 表/库场景使用排序，请改用 DescribeTopSpaceTablesV2 / DescribeTopSpaceSchemasV2 接口。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回条数上限，默认 20，最大 100。MySQL / CynosDB / PostgreSQL 本接口会读取该参数控制明细条数；MongoDB 本接口不读取该字段（底层按入参 TableName 精确匹配返回集合明细，不受 Limit 控制）；SqlServer 本接口会校验但不消费其值。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>MongoDB 专用——表名/集合名是否按正则模糊匹配。默认 true。其他产品忽略该字段。</p>
	Regex *bool `json:"Regex,omitnil,omitempty" name:"Regex"`
}

func (r *DescribeTableSpaceDataV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTableSpaceDataV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "TableSchema")
	delete(f, "TableName")
	delete(f, "TableCatalog")
	delete(f, "Date")
	delete(f, "SortBy")
	delete(f, "Limit")
	delete(f, "Regex")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTableSpaceDataV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTableSpaceDataV2ResponseParams struct {
	// <p>MySQL 系列产品表空间数据。当产品为 mysql/cynosdb/tdsql/dcdb/mariadb 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MysqlTableSpaceData *MysqlSpaceObjectItem `json:"MysqlTableSpaceData,omitnil,omitempty" name:"MysqlTableSpaceData"`

	// <p>PostgreSQL 产品表空间数据。当产品为 postgres 时返回。字段语义与 MySQL 不同：使用 RelationSize / TableSize / IndexSize / TotalRelationSize / TableBloat 等 PG 特有指标。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostgresTableSpaceData *PostgresSpaceObjectItem `json:"PostgresTableSpaceData,omitnil,omitempty" name:"PostgresTableSpaceData"`

	// <p>MongoDB 产品表空间数据。当产品为 mongodb 时返回。包含集合级明细数组 SpaceSchemas 以及外层采集时间戳 Timestamp（秒级）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MongodbTableSpaceData *MongodbSpaceObjectItem `json:"MongodbTableSpaceData,omitnil,omitempty" name:"MongodbTableSpaceData"`

	// <p>SQL Server 产品表空间数据。当产品为 sqlserver 时返回。字段结构与 MysqlSpaceObjectItem 同构，无 FragRatio / PhysicalFileSize。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlServerTableSpaceData *SqlServerSpaceObjectItem `json:"SqlServerTableSpaceData,omitnil,omitempty" name:"SqlServerTableSpaceData"`

	// <p>数据采集时间戳（秒）。可能为空（部分产品分支/异常场景下不保证返回），调用方请做空值兼容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTableSpaceDataV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeTableSpaceDataV2ResponseParams `json:"Response"`
}

func (r *DescribeTableSpaceDataV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTableSpaceDataV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemaTimeSeriesRequestParams struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top库数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top库所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 开始日期，如“2021-01-01”，最早为当日的前第29天，默认为截止日期的前第6天。
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 截止日期，如“2021-01-01”，最早为当日的前第29天，默认为当日。
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeTopSpaceSchemaTimeSeriesRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top库数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top库所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 开始日期，如“2021-01-01”，最早为当日的前第29天，默认为截止日期的前第6天。
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 截止日期，如“2021-01-01”，最早为当日的前第29天，默认为当日。
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeTopSpaceSchemaTimeSeriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemaTimeSeriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "SortBy")
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceSchemaTimeSeriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemaTimeSeriesResponseParams struct {
	// 返回的Top库空间统计信息的时序数据列表。
	TopSpaceSchemaTimeSeries []*SchemaSpaceTimeSeries `json:"TopSpaceSchemaTimeSeries,omitnil,omitempty" name:"TopSpaceSchemaTimeSeries"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceSchemaTimeSeriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceSchemaTimeSeriesResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceSchemaTimeSeriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemaTimeSeriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemasRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top库数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top库所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	// 其中：
	// DataLength       - 数据长度  
	// IndexLength      - 索引长度  
	// TotalLength      - 总长度  
	// DataFree         - 空闲空间  
	// FragRatio        - 碎片率  
	// TableRows        - 表行数  
	// PhysicalFileSize - 物理文件大小
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeTopSpaceSchemasRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top库数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top库所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	// 其中：
	// DataLength       - 数据长度  
	// IndexLength      - 索引长度  
	// TotalLength      - 总长度  
	// DataFree         - 空闲空间  
	// FragRatio        - 碎片率  
	// TableRows        - 表行数  
	// PhysicalFileSize - 物理文件大小
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeTopSpaceSchemasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "SortBy")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceSchemasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemasResponseParams struct {
	// 返回的Top库空间统计信息列表。
	TopSpaceSchemas []*SchemaSpaceData `json:"TopSpaceSchemas,omitnil,omitempty" name:"TopSpaceSchemas"`

	// 采集库空间数据的时间戳（秒）。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceSchemasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceSchemasResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceSchemasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemasV2RequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）、dcdb（TDSQL MySQL 版）、tdsql（TDSQL）、mariadb（云数据库 MariaDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询日期，格式：yyyy-MM-dd。默认当天。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。MySQL/PG/TDSQL 系列支持：DataLength/IndexLength/TotalLength/DataFree/FragRatio/TableRows，默认 DataLength。MongoDB 支持：StorageSize/Size/AvgObjSize/Count/TotalIndexSize/DataFree，默认 StorageSize。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回数量，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTopSpaceSchemasV2Request struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）、dcdb（TDSQL MySQL 版）、tdsql（TDSQL）、mariadb（云数据库 MariaDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询日期，格式：yyyy-MM-dd。默认当天。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。MySQL/PG/TDSQL 系列支持：DataLength/IndexLength/TotalLength/DataFree/FragRatio/TableRows，默认 DataLength。MongoDB 支持：StorageSize/Size/AvgObjSize/Count/TotalIndexSize/DataFree，默认 StorageSize。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回数量，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTopSpaceSchemasV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemasV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Date")
	delete(f, "SortBy")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceSchemasV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceSchemasV2ResponseParams struct {
	// <p>MySQL/PG/TDSQL 系列产品库级空间对象列表。当产品为 mysql/cynosdb/tdsql/dcdb/mariadb/postgres 时返回。库级返回项中不包含 TableName/Engine 字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MysqlObjects []*MysqlSpaceObjectItem `json:"MysqlObjects,omitnil,omitempty" name:"MysqlObjects"`

	// <p>PostgreSQL 产品库级空间对象列表。当产品为 postgres 时返回。字段语义与 MySQL 不同：使用 RelationSize / TableSize / IndexSize / TotalRelationSize / TableBloat 等 PG 特有指标。库级返回项中不包含 TableSchema/TableName 字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostgresObjects []*PostgresSpaceObjectItem `json:"PostgresObjects,omitnil,omitempty" name:"PostgresObjects"`

	// <p>MongoDB 产品库级空间对象列表。当产品为 mongodb 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MongodbObjects []*MongoDBSchemaSpaceItem `json:"MongodbObjects,omitnil,omitempty" name:"MongodbObjects"`

	// <p>SQL Server 产品库级空间对象列表。当产品为 sqlserver 时返回。字段结构与 MysqlSpaceObjectItem 同构，库级查询额外返回 LogLength（日志空间，MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlServerObjects []*SqlServerSpaceObjectItem `json:"SqlServerObjects,omitnil,omitempty" name:"SqlServerObjects"`

	// <p>数据采集时间戳（秒）。</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceSchemasV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceSchemasV2ResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceSchemasV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceSchemasV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTableTimeSeriesRequestParams struct {
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top表数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top表所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize，默认为 PhysicalFileSize。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 开始日期，如“2021-01-01”，最早为当日的前第29天，默认为截止日期的前第6天。
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 截止日期，如“2021-01-01”，最早为当日的前第29天，默认为当日。
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeTopSpaceTableTimeSeriesRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top表数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top表所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize，默认为 PhysicalFileSize。
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 开始日期，如“2021-01-01”，最早为当日的前第29天，默认为截止日期的前第6天。
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 截止日期，如“2021-01-01”，最早为当日的前第29天，默认为当日。
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeTopSpaceTableTimeSeriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTableTimeSeriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "SortBy")
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceTableTimeSeriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTableTimeSeriesResponseParams struct {
	// 返回的Top表空间统计信息的时序数据列表。
	TopSpaceTableTimeSeries []*TableSpaceTimeSeries `json:"TopSpaceTableTimeSeries,omitnil,omitempty" name:"TopSpaceTableTimeSeries"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceTableTimeSeriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceTableTimeSeriesResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceTableTimeSeriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTableTimeSeriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTablesRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top表数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top表所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	// 其中：
	// DataLength       - 数据长度  
	// IndexLength      - 索引长度  
	// TotalLength      - 总长度  
	// DataFree         - 空闲空间  
	// FragRatio        - 碎片率  
	// TableRows        - 表行数  
	// PhysicalFileSize - 物理文件大小
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeTopSpaceTablesRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的Top表数量，最大值为100，默认为20。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 筛选Top表所用的排序字段，可选字段包含DataLength、IndexLength、TotalLength、DataFree、FragRatio、TableRows、PhysicalFileSize（仅云数据库 MySQL实例支持），云数据库 MySQL实例默认为 PhysicalFileSize，其他产品实例默认为TotalLength。
	// 其中：
	// DataLength       - 数据长度  
	// IndexLength      - 索引长度  
	// TotalLength      - 总长度  
	// DataFree         - 空闲空间  
	// FragRatio        - 碎片率  
	// TableRows        - 表行数  
	// PhysicalFileSize - 物理文件大小
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeTopSpaceTablesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTablesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "SortBy")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceTablesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTablesResponseParams struct {
	// 返回的Top表空间统计信息列表。
	TopSpaceTables []*TableSpaceData `json:"TopSpaceTables,omitnil,omitempty" name:"TopSpaceTables"`

	// 采集表空间数据的时间戳（秒）。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceTablesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceTablesResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceTablesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTablesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTablesV2RequestParams struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）、dcdb（TDSQL MySQL 版）、tdsql（TDSQL）、mariadb（云数据库 MariaDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询日期，格式：yyyy-MM-dd。默认当天。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。MySQL/PG/TDSQL 系列支持：PhysicalFileSize/DataLength/IndexLength/TotalLength/DataFree/FragRatio/TableRows，默认 PhysicalFileSize。MongoDB 支持：Collection.CollectionSize/Collection.StorageSize/Collection.Size/Collection.AvgObjSize/Collection.Count/Collection.TotalIndexSize，默认 Collection.CollectionSize。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回数量，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeTopSpaceTablesV2Request struct {
	*tchttp.BaseRequest
	
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型，支持值包括：mysql（云数据库 MySQL）、cynosdb（TDSQL-C MySQL 版）、mongodb（云数据库 MongoDB）、postgres（云数据库 PostgreSQL）、dcdb（TDSQL MySQL 版）、tdsql（TDSQL）、mariadb（云数据库 MariaDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>查询日期，格式：yyyy-MM-dd。默认当天。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>排序字段。MySQL/PG/TDSQL 系列支持：PhysicalFileSize/DataLength/IndexLength/TotalLength/DataFree/FragRatio/TableRows，默认 PhysicalFileSize。MongoDB 支持：Collection.CollectionSize/Collection.StorageSize/Collection.Size/Collection.AvgObjSize/Collection.Count/Collection.TotalIndexSize，默认 Collection.CollectionSize。</p>
	SortBy *string `json:"SortBy,omitnil,omitempty" name:"SortBy"`

	// <p>返回数量，默认20，最大100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeTopSpaceTablesV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTablesV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Date")
	delete(f, "SortBy")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTopSpaceTablesV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTopSpaceTablesV2ResponseParams struct {
	// <p>MySQL/PG/TDSQL 系列产品表级空间对象列表。当产品为 mysql/cynosdb/tdsql/dcdb/mariadb/postgres 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MysqlObjects []*MysqlSpaceObjectItem `json:"MysqlObjects,omitnil,omitempty" name:"MysqlObjects"`

	// <p>PostgreSQL 产品表级空间对象列表。当产品为 postgres 时返回。字段语义与 MySQL 不同：使用 RelationSize / TableSize / IndexSize / TotalRelationSize / TableBloat 等 PG 特有指标。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PostgresObjects []*PostgresSpaceObjectItem `json:"PostgresObjects,omitnil,omitempty" name:"PostgresObjects"`

	// <p>MongoDB 产品表级（集合级）空间对象列表。当产品为 mongodb 时返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	MongodbObjects []*MongoDBTableSpaceItem `json:"MongodbObjects,omitnil,omitempty" name:"MongodbObjects"`

	// <p>SQL Server 产品表级空间对象列表。当产品为 sqlserver 时返回。字段结构与 MysqlSpaceObjectItem 同构（TableName 为库内限定名 schema.table）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlServerObjects []*SqlServerSpaceObjectItem `json:"SqlServerObjects,omitnil,omitempty" name:"SqlServerObjects"`

	// <p>数据采集时间戳（秒）。</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTopSpaceTablesV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeTopSpaceTablesV2ResponseParams `json:"Response"`
}

func (r *DescribeTopSpaceTablesV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTopSpaceTablesV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserAutonomyProfileRequestParams struct {
	// 配置类型，为需要配置的功能枚举值，目前包含一下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeUserAutonomyProfileRequest struct {
	*tchttp.BaseRequest
	
	// 配置类型，为需要配置的功能枚举值，目前包含一下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实列ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeUserAutonomyProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserAutonomyProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProfileType")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserAutonomyProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserAutonomyProfileResponseParams struct {
	// 配置类型，为需要配置的功能枚举值，目前包含一下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 更新时间。
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 自治用户配置。
	ProfileInfo *AutonomyUserProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserAutonomyProfileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserAutonomyProfileResponseParams `json:"Response"`
}

func (r *DescribeUserAutonomyProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserAutonomyProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSqlAdviceRequestParams struct {
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>SQL语句。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>库名。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>服务产品类型，支持值&quot;dcdb&quot; - 云数据库TDSQL MySQL；&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL；&quot;dbbrain-mysql&quot; - 自建 MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type DescribeUserSqlAdviceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。可通过 <a href="https://cloud.tencent.com/document/api/1130/57798">DescribeDiagDBInstances</a> 接口获取。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>SQL语句。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>库名。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>服务产品类型，支持值&quot;dcdb&quot; - 云数据库TDSQL MySQL；&quot;mysql&quot; - 云数据库 MySQL；&quot;cynosdb&quot; - 云数据库 TDSQL-C for MySQL；&quot;dbbrain-mysql&quot; - 自建 MySQL，默认为&quot;mysql&quot;。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *DescribeUserSqlAdviceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSqlAdviceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "SqlText")
	delete(f, "Schema")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserSqlAdviceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserSqlAdviceResponseParams struct {
	// <p>SQL优化建议，可解析为JSON数组，无需优化时输出为空。</p>
	Advices *string `json:"Advices,omitnil,omitempty" name:"Advices"`

	// <p>SQL优化建议备注，可解析为String数组，无需优化时输出为空。</p>
	Comments *string `json:"Comments,omitnil,omitempty" name:"Comments"`

	// <p>SQL语句。</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>库名。</p>
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// <p>相关表的DDL信息，可解析为JSON数组。</p>
	Tables *string `json:"Tables,omitnil,omitempty" name:"Tables"`

	// <p>SQL执行计划，可解析为JSON，无需优化时输出为空。</p>
	SqlPlan *string `json:"SqlPlan,omitnil,omitempty" name:"SqlPlan"`

	// <p>SQL优化后的成本节约详情，可解析为JSON，无需优化时输出为空。</p>
	Cost *string `json:"Cost,omitnil,omitempty" name:"Cost"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserSqlAdviceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserSqlAdviceResponseParams `json:"Response"`
}

func (r *DescribeUserSqlAdviceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserSqlAdviceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DiagHistoryEventItem struct {
	// 诊断类型。支持值包括"高危账号","自增键耗尽","连接性检查","CPU利用率","死锁","全表扫描","高并发/压力请求","预编译语句过多","内存利用率","Metadata lock","磁盘超限","内存超限","只读锁","只读实例剔除","行锁","活跃会话","慢SQL","数据库快照","磁盘空间利用率","执行计划变化","主从切换","Table open cache命中率低","大表","事务未提交","事务导致复制延迟"等。
	DiagType *string `json:"DiagType,omitnil,omitempty" name:"DiagType"`

	// 结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 事件唯一ID 。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 严重程度。严重程度分为5级，按影响程度从高至低分别为：1：致命，2：严重，3：告警，4：提示，5：健康。
	Severity *int64 `json:"Severity,omitnil,omitempty" name:"Severity"`

	// 诊断概要。
	Outline *string `json:"Outline,omitnil,omitempty" name:"Outline"`

	// 诊断项说明。
	DiagItem *string `json:"DiagItem,omitnil,omitempty" name:"DiagItem"`

	// 实例 ID 。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 保留字段。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 集群ID。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 集群名称。
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// vip地址。
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// vip端口。
	Vport *int64 `json:"Vport,omitnil,omitempty" name:"Vport"`
}

type DiagReportUrlItem struct {
	// 异步任务ID。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 报告下载地址。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReportUrl *string `json:"ReportUrl,omitnil,omitempty" name:"ReportUrl"`

	// 链接过期时间，Unix时间戳（秒），-1表示永不过期。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`
}

type EventInfo struct {
	// 事件 ID 。
	EventId *int64 `json:"EventId,omitnil,omitempty" name:"EventId"`

	// 诊断类型。包含以下值：内存利用率，CPU利用率，磁盘空间利用率，复制，复制IO线程中断。
	DiagType *string `json:"DiagType,omitnil,omitempty" name:"DiagType"`

	// 开始时间。格式: "yyyy-MM-dd'T'HH:mm:ssXXX"
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间。格式: "yyyy-MM-dd'T'HH:mm:ssXXX"
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 概要。
	Outline *string `json:"Outline,omitnil,omitempty" name:"Outline"`

	// 严重程度。严重程度分为5级，按影响程度从高至低分别为：1：致命，2：严重，3：告警，4：提示，5：健康。
	Severity *int64 `json:"Severity,omitnil,omitempty" name:"Severity"`

	// 扣分。
	ScoreLost *int64 `json:"ScoreLost,omitnil,omitempty" name:"ScoreLost"`

	// 保留字段。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 告警数目。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type GroupItem struct {
	// 组id。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 组名称。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 组成员数量。
	MemberCount *int64 `json:"MemberCount,omitnil,omitempty" name:"MemberCount"`
}

type HealthReportTask struct {
	// <p>异步任务请求 ID。</p>
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// <p>任务的触发来源，支持的取值包括：&quot;DAILY_INSPECTION&quot; - 实例巡检；&quot;SCHEDULED&quot; - 定时生成；&quot;MANUAL&quot; - 手动触发。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>任务完成进度，单位%。</p>
	Progress *int64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>任务创建时间，如“2025-09-30 12:13:14”。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>任务开始执行时间，如“2025-09-30 13:13:14”。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>任务完成执行时间，如“2025-09-30 14:13:14”。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>任务所属实例的基础信息。</p>
	InstanceInfo *InstanceBasicInfo `json:"InstanceInfo,omitnil,omitempty" name:"InstanceInfo"`

	// <p>健康报告中的健康信息。</p>
	HealthStatus *HealthStatus `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>任务所属实例的标签信息</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type HealthScoreInfo struct {
	// 异常详情。
	IssueTypes []*IssueTypeInfo `json:"IssueTypes,omitnil,omitempty" name:"IssueTypes"`

	// 异常事件总数。
	EventsTotalCount *int64 `json:"EventsTotalCount,omitnil,omitempty" name:"EventsTotalCount"`

	// 健康得分。
	HealthScore *int64 `json:"HealthScore,omitnil,omitempty" name:"HealthScore"`

	// 健康等级, 如："HEALTH", "SUB_HEALTH", "RISK", "HIGH_RISK"。
	// 其中：
	// HEALTH - 健康
	// SUB_HEALTH - 亚健康
	// RISK - 危险
	// HIGH_RISK - 高危
	HealthLevel *string `json:"HealthLevel,omitnil,omitempty" name:"HealthLevel"`
}

type HealthScoreTimeSeriesData struct {
	// 平均得分
	Avg *float64 `json:"Avg,omitnil,omitempty" name:"Avg"`

	// 健康状态
	// 1-health
	// 2-warning
	// 3-critical
	HealthStatus *uint64 `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// 指标名称
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 得分序列
	Series []*uint64 `json:"Series,omitnil,omitempty" name:"Series"`

	// 时间序列，单位：毫秒数
	Timestamp []*uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type HealthStatus struct {
	// 健康分数，满分100。
	HealthScore *int64 `json:"HealthScore,omitnil,omitempty" name:"HealthScore"`

	// 健康等级，取值包括："HEALTH" - 健康；"SUB_HEALTH" - 亚健康；"RISK"- 危险；"HIGH_RISK" - 高危。
	HealthLevel *string `json:"HealthLevel,omitnil,omitempty" name:"HealthLevel"`

	// 总扣分分数。
	ScoreLost *int64 `json:"ScoreLost,omitnil,omitempty" name:"ScoreLost"`

	// 扣分详情。
	ScoreDetails []*ScoreDetail `json:"ScoreDetails,omitnil,omitempty" name:"ScoreDetails"`

	// 健康等级版本，默认为"V1"
	HealthLevelVersion *string `json:"HealthLevelVersion,omitnil,omitempty" name:"HealthLevelVersion"`
}

type IndexDDLInfo struct {
	// <p>索引名称。</p>
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`

	// <p>创建索引语句。</p>
	DDL *string `json:"DDL,omitnil,omitempty" name:"DDL"`
}

type IndexesToBuild struct {
	// 索引id，唯一标识一个索引。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 创建索引命令。
	IndexCommand *string `json:"IndexCommand,omitnil,omitempty" name:"IndexCommand"`

	// 索引字符串。
	IndexStr *string `json:"IndexStr,omitnil,omitempty" name:"IndexStr"`

	// 优化级别，1-4，优先级从高到低。
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 索引得分。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 签名。
	Signs []*string `json:"Signs,omitnil,omitempty" name:"Signs"`

	// 0-待创建；1-创建中。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type IndexesToDrop struct {
	// 索引字符串。
	IndexStr *string `json:"IndexStr,omitnil,omitempty" name:"IndexStr"`

	// 索引得分。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 无效原因。
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`

	// 删除索引命令。
	IndexCommand *string `json:"IndexCommand,omitnil,omitempty" name:"IndexCommand"`

	// 索引名。
	IndexName *string `json:"IndexName,omitnil,omitempty" name:"IndexName"`
}

type InstanceBasicInfo struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 实例内网IP。
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 实例内网Port。
	Vport *int64 `json:"Vport,omitnil,omitempty" name:"Vport"`

	// 实例产品。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 实例引擎版本。
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// CPU数量，对于Redis为0。
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// 实例部署模式。MySQL 实例类型取值包括"STANDARD"-标准类型,"CUSTOM"-普通类型, "EXCLUSIVE"-独占类型, "CUSTOMER_AGENT"-用户代理类型, "CUSTOMER_DIRECT"-用户直连类型,
	// "CLOUD_NATIVE_CLUSTER_EXCLUSIVE"-云原生独占集群, "CLOUD_NATIVE_CLUSTER"-云原生集群。
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// 实例内存配置。
	InstanceConf *RedisInstanceConf `json:"InstanceConf,omitnil,omitempty" name:"InstanceConf"`

	// DBbrain是否支持该实例。
	IsSupported *bool `json:"IsSupported,omitnil,omitempty" name:"IsSupported"`

	// 实例内存，单位MB。
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 实例地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 实例子网统一ID，对于redis为空字符串。
	UniqSubnetId *string `json:"UniqSubnetId,omitnil,omitempty" name:"UniqSubnetId"`

	// 实例私有网络统一ID，对于redis为空字符串。
	UniqVpcId *string `json:"UniqVpcId,omitnil,omitempty" name:"UniqVpcId"`

	// 实例磁盘容量，对于Redis为0。
	Volume *int64 `json:"Volume,omitnil,omitempty" name:"Volume"`
}

type InstanceConfs struct {
	// 数据库巡检开关, Yes/No。
	DailyInspection *string `json:"DailyInspection,omitnil,omitempty" name:"DailyInspection"`

	// 实例概览开关，Yes/No。
	OverviewDisplay *string `json:"OverviewDisplay,omitnil,omitempty" name:"OverviewDisplay"`

	// redis大key分析的自定义分割符，仅redis使用
	KeyDelimiters []*string `json:"KeyDelimiters,omitnil,omitempty" name:"KeyDelimiters"`

	// 分片节点数量。
	ShardNum *string `json:"ShardNum,omitnil,omitempty" name:"ShardNum"`

	// 是否开启大key周期性分析，仅redis产品有效。
	AnalysisTopKey *string `json:"AnalysisTopKey,omitnil,omitempty" name:"AnalysisTopKey"`
}

type InstanceID struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type InstanceInfo struct {
	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例名称。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 实例所属地域。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 健康得分。
	HealthScore *int64 `json:"HealthScore,omitnil,omitempty" name:"HealthScore"`

	// 所属产品。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 异常事件数量。
	EventCount *int64 `json:"EventCount,omitnil,omitempty" name:"EventCount"`

	// 实例类型：1:MASTER；2:DR，3：RO，4:SDR。
	InstanceType *int64 `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 核心数。
	Cpu *int64 `json:"Cpu,omitnil,omitempty" name:"Cpu"`

	// 内存，单位MB。
	Memory *int64 `json:"Memory,omitnil,omitempty" name:"Memory"`

	// 硬盘存储，单位GB。
	Volume *int64 `json:"Volume,omitnil,omitempty" name:"Volume"`

	// 数据库版本。
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// 内网地址。
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 内网端口。
	Vport *int64 `json:"Vport,omitnil,omitempty" name:"Vport"`

	// 接入来源。
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 分组ID。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组组名。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 实例状态：0：发货中；1：运行正常；4：销毁中；5：隔离中。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 子网统一ID。
	UniqSubnetId *string `json:"UniqSubnetId,omitnil,omitempty" name:"UniqSubnetId"`

	// cdb类型。
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// cdb实例初始化标志：0：未初始化；1：已初始化。
	InitFlag *int64 `json:"InitFlag,omitnil,omitempty" name:"InitFlag"`

	// 任务状态。
	TaskStatus *int64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// 私有网络统一ID。
	UniqVpcId *string `json:"UniqVpcId,omitnil,omitempty" name:"UniqVpcId"`

	// 实例巡检/概览的状态。
	InstanceConf *InstanceConfs `json:"InstanceConf,omitnil,omitempty" name:"InstanceConf"`

	// 资源到期时间。
	DeadlineTime *string `json:"DeadlineTime,omitnil,omitempty" name:"DeadlineTime"`

	// 是否是DBbrain支持的实例。
	IsSupported *bool `json:"IsSupported,omitnil,omitempty" name:"IsSupported"`

	// 实例安全审计日志开启状态：ON： 安全审计开启；OFF： 未开启安全审计。
	SecAuditStatus *string `json:"SecAuditStatus,omitnil,omitempty" name:"SecAuditStatus"`

	// 实例审计日志开启状态，ALL_AUDIT： 开启全审计；RULE_AUDIT： 开启规则审计；UNBOUND： 未开启审计。
	AuditPolicyStatus *string `json:"AuditPolicyStatus,omitnil,omitempty" name:"AuditPolicyStatus"`

	// 实例审计日志运行状态：normal： 运行中； paused： 欠费暂停。
	AuditRunningStatus *string `json:"AuditRunningStatus,omitnil,omitempty" name:"AuditRunningStatus"`

	// 内网vip。
	InternalVip *string `json:"InternalVip,omitnil,omitempty" name:"InternalVip"`

	// 内网port。
	InternalVport *int64 `json:"InternalVport,omitnil,omitempty" name:"InternalVport"`

	// 创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 所属集群ID（仅对集群数据库产品该字段非空，如TDSQL-C）。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 所属集群名称（仅对集群数据库产品该字段非空，如TDSQL-C）。
	ClusterName *string `json:"ClusterName,omitnil,omitempty" name:"ClusterName"`

	// 自建MySQL的Agent状态，"not_deployed" - 未部署，"deploying" - 部署中，"connected" - 连接正常，"deploy_failed" - 连接失败，"monitoring" - 连接正常，"stopped" - 暂停连接，"connect_failed" - 连接失败，unknown - 未知。
	AgentStatus *string `json:"AgentStatus,omitnil,omitempty" name:"AgentStatus"`

	// 自建MySQL的实例状态，"not_attached" - 未连接，"attached" - 连接正常，"failed" - 连接失败，"stopped" - 停止监控，unknown- 未知。
	InstanceStatus *string `json:"InstanceStatus,omitnil,omitempty" name:"InstanceStatus"`
}

type InstanceItem struct {
	// <p>实例ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>数据库类型，如 mysql、cynosdb、mariadb、dcdb、mongodb、postgres、redis、dbbrain-mysql、tdstore。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>地域英文ID。</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>集群ID，仅集群类产品返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// <p>引擎版本。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// <p>实例状态，1表示运行中。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>实例创建时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例到期时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeadlineTime *string `json:"DeadlineTime,omitnil,omitempty" name:"DeadlineTime"`
}

type IssueTypeInfo struct {
	// 指标分类：AVAILABILITY：可用性，MAINTAINABILITY：可维护性，PERFORMANCE，性能，RELIABILITY可靠性。
	IssueType *string `json:"IssueType,omitnil,omitempty" name:"IssueType"`

	// 异常事件。
	Events []*EventInfo `json:"Events,omitnil,omitempty" name:"Events"`

	// 异常事件总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type KillMySqlThreadsRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// kill会话任务的阶段，取值包括："Prepare"-准备阶段，"Commit"-提交阶段。
	Stage *string `json:"Stage,omitnil,omitempty" name:"Stage"`

	// 需要kill的sql会话ID列表，通过接口[查询实时线程列表](https://cloud.tencent.com/document/product/1130/57824)
	// 此参数用于Prepare阶段。
	Threads []*int64 `json:"Threads,omitnil,omitempty" name:"Threads"`

	// 执行ID，此参数用于Commit阶段。
	SqlExecId *string `json:"SqlExecId,omitnil,omitempty" name:"SqlExecId"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 默认是true，会记录下kill的记录；该参数为true, 则在kill操作前校验目标会话是否存在，存在则继续kill，否则取消kill。为了加快kill速度，可设置为false。
	RecordHistory *bool `json:"RecordHistory,omitnil,omitempty" name:"RecordHistory"`
}

type KillMySqlThreadsRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// kill会话任务的阶段，取值包括："Prepare"-准备阶段，"Commit"-提交阶段。
	Stage *string `json:"Stage,omitnil,omitempty" name:"Stage"`

	// 需要kill的sql会话ID列表，通过接口[查询实时线程列表](https://cloud.tencent.com/document/product/1130/57824)
	// 此参数用于Prepare阶段。
	Threads []*int64 `json:"Threads,omitnil,omitempty" name:"Threads"`

	// 执行ID，此参数用于Commit阶段。
	SqlExecId *string `json:"SqlExecId,omitnil,omitempty" name:"SqlExecId"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 默认是true，会记录下kill的记录；该参数为true, 则在kill操作前校验目标会话是否存在，存在则继续kill，否则取消kill。为了加快kill速度，可设置为false。
	RecordHistory *bool `json:"RecordHistory,omitnil,omitempty" name:"RecordHistory"`
}

func (r *KillMySqlThreadsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *KillMySqlThreadsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Stage")
	delete(f, "Threads")
	delete(f, "SqlExecId")
	delete(f, "Product")
	delete(f, "RecordHistory")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "KillMySqlThreadsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type KillMySqlThreadsResponseParams struct {
	// kill完成的sql会话ID列表。
	Threads []*int64 `json:"Threads,omitnil,omitempty" name:"Threads"`

	// 执行ID， Prepare阶段的任务输出，用于Commit阶段中指定执行kill操作的会话ID。
	SqlExecId *string `json:"SqlExecId,omitnil,omitempty" name:"SqlExecId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type KillMySqlThreadsResponse struct {
	*tchttp.BaseResponse
	Response *KillMySqlThreadsResponseParams `json:"Response"`
}

func (r *KillMySqlThreadsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *KillMySqlThreadsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MailConfiguration struct {
	// 是否开启邮件发送: 0, 否; 1, 是。
	SendMail *int64 `json:"SendMail,omitnil,omitempty" name:"SendMail"`

	// 地域配置, 如["ap-guangzhou", "ap-shanghai"]。巡检的邮件发送模板，配置需要发送巡检邮件的地域；订阅的邮件发送模板，配置当前订阅实例的所属地域。
	Region []*string `json:"Region,omitnil,omitempty" name:"Region"`

	// 包含的健康等级，包括值：HEALTH-健康，SUB_HEALTH-亚健康，RISK-风险，HIGH_RISK-高危。
	HealthStatus []*string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// 联系人id, 联系人/联系组不能都为空。
	ContactPerson []*int64 `json:"ContactPerson,omitnil,omitempty" name:"ContactPerson"`

	// 联系组id, 联系人/联系组不能都为空。
	ContactGroup []*int64 `json:"ContactGroup,omitnil,omitempty" name:"ContactGroup"`
}

type MetricThreshold struct {
	// 指标。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 阈值。
	Threshold *int64 `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 时间间隔。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`
}

// Predefined struct for user
type ModifyAlarmPolicyRequestParams struct {
	// 策略类型，固定值：instance， instance-代表实例类型策略
	ApplyType *string `json:"ApplyType,omitnil,omitempty" name:"ApplyType"`

	// 策略是否开启，0-代表开启，1-代表关闭
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 实例id列表，可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceIds []*InstanceID `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// User-动态关联该用户所有实例
	// Instance-关联实例列表的实例
	NewProfileLevel *string `json:"NewProfileLevel,omitnil,omitempty" name:"NewProfileLevel"`

	// 新策略名，包含中文英文数字，长度在60个字符以内，不能以“_”开头。
	NewProfileName *string `json:"NewProfileName,omitnil,omitempty" name:"NewProfileName"`

	// 旧策略名，包含中文英文数字，长度在60个字符以内，不能以“_”开头。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 策略类型，固定值：alarm_policy
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 规则类型 0-快速，1-自定义 若值为0，则QuickRule不能为空，若值为1，则Rules 不能为空
	RuleType *int64 `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// 接受模板
	TemplateInfo []*TemplateInfo `json:"TemplateInfo,omitnil,omitempty" name:"TemplateInfo"`

	// 快速规则  支持包括fatal-致命, critical-严重,
	// warning-告警,
	// information-通知，与Rules互斥
	QuickRule *string `json:"QuickRule,omitnil,omitempty" name:"QuickRule"`

	// 自定义规则，与QuickRule互斥。
	Rules []*AlarmsRules `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type ModifyAlarmPolicyRequest struct {
	*tchttp.BaseRequest
	
	// 策略类型，固定值：instance， instance-代表实例类型策略
	ApplyType *string `json:"ApplyType,omitnil,omitempty" name:"ApplyType"`

	// 策略是否开启，0-代表开启，1-代表关闭
	Enable *int64 `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 实例id列表，可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceIds []*InstanceID `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`

	// User-动态关联该用户所有实例
	// Instance-关联实例列表的实例
	NewProfileLevel *string `json:"NewProfileLevel,omitnil,omitempty" name:"NewProfileLevel"`

	// 新策略名，包含中文英文数字，长度在60个字符以内，不能以“_”开头。
	NewProfileName *string `json:"NewProfileName,omitnil,omitempty" name:"NewProfileName"`

	// 旧策略名，包含中文英文数字，长度在60个字符以内，不能以“_”开头。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 策略类型，固定值：alarm_policy
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 备注
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// 规则类型 0-快速，1-自定义 若值为0，则QuickRule不能为空，若值为1，则Rules 不能为空
	RuleType *int64 `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// 接受模板
	TemplateInfo []*TemplateInfo `json:"TemplateInfo,omitnil,omitempty" name:"TemplateInfo"`

	// 快速规则  支持包括fatal-致命, critical-严重,
	// warning-告警,
	// information-通知，与Rules互斥
	QuickRule *string `json:"QuickRule,omitnil,omitempty" name:"QuickRule"`

	// 自定义规则，与QuickRule互斥。
	Rules []*AlarmsRules `json:"Rules,omitnil,omitempty" name:"Rules"`
}

func (r *ModifyAlarmPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplyType")
	delete(f, "Enable")
	delete(f, "InstanceIds")
	delete(f, "NewProfileLevel")
	delete(f, "NewProfileName")
	delete(f, "ProfileName")
	delete(f, "ProfileType")
	delete(f, "Remark")
	delete(f, "RuleType")
	delete(f, "TemplateInfo")
	delete(f, "QuickRule")
	delete(f, "Rules")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAlarmPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAlarmPolicyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAlarmPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAlarmPolicyResponseParams `json:"Response"`
}

func (r *ModifyAlarmPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAlarmPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAuditServiceRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志保存总时长，只能是7,30,90,180,365,1095,1825。
	LogExpireDay *int64 `json:"LogExpireDay,omitnil,omitempty" name:"LogExpireDay"`

	// 高频日志保存时长，只能是7,30,90,180,365,1095,1825。
	HotLogExpireDay *int64 `json:"HotLogExpireDay,omitnil,omitempty" name:"HotLogExpireDay"`
}

type ModifyAuditServiceRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志保存总时长，只能是7,30,90,180,365,1095,1825。
	LogExpireDay *int64 `json:"LogExpireDay,omitnil,omitempty" name:"LogExpireDay"`

	// 高频日志保存时长，只能是7,30,90,180,365,1095,1825。
	HotLogExpireDay *int64 `json:"HotLogExpireDay,omitnil,omitempty" name:"HotLogExpireDay"`
}

func (r *ModifyAuditServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAuditServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	delete(f, "LogExpireDay")
	delete(f, "HotLogExpireDay")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAuditServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAuditServiceResponseParams struct {
	// 审计配置修改结果，0-修改成功,非0-修改失败。
	Success *int64 `json:"Success,omitnil,omitempty" name:"Success"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAuditServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAuditServiceResponseParams `json:"Response"`
}

func (r *ModifyAuditServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAuditServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDiagDBInstanceConfRequestParams struct {
	// 实例配置，包括巡检、概览开关等。
	InstanceConfs *InstanceConfs `json:"InstanceConfs,omitnil,omitempty" name:"InstanceConfs"`

	// 生效实例地域，固定为"All"，代表全地域。
	Regions *string `json:"Regions,omitnil,omitempty" name:"Regions"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，"redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 指定更改巡检状态的实例ID。
	// 可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

type ModifyDiagDBInstanceConfRequest struct {
	*tchttp.BaseRequest
	
	// 实例配置，包括巡检、概览开关等。
	InstanceConfs *InstanceConfs `json:"InstanceConfs,omitnil,omitempty" name:"InstanceConfs"`

	// 生效实例地域，固定为"All"，代表全地域。
	Regions *string `json:"Regions,omitnil,omitempty" name:"Regions"`

	// 服务产品类型，支持值包括： "mysql" - 云数据库 MySQL， "cynosdb" - 云数据库 CynosDB  for MySQL，"redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 指定更改巡检状态的实例ID。
	// 可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceIds []*string `json:"InstanceIds,omitnil,omitempty" name:"InstanceIds"`
}

func (r *ModifyDiagDBInstanceConfRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDiagDBInstanceConfRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceConfs")
	delete(f, "Regions")
	delete(f, "Product")
	delete(f, "InstanceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDiagDBInstanceConfRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDiagDBInstanceConfResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDiagDBInstanceConfResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDiagDBInstanceConfResponseParams `json:"Response"`
}

func (r *ModifyDiagDBInstanceConfResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDiagDBInstanceConfResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySqlFiltersRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// SQL限流任务ID列表。可通过接口[查询实例SQL限流任务列表
	// ](https://cloud.tencent.com/document/product/1130/72831)获得。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 限流任务状态，仅支持传参TERMINATED - 终止。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type ModifySqlFiltersRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// SQL限流任务ID列表。可通过接口[查询实例SQL限流任务列表
	// ](https://cloud.tencent.com/document/product/1130/72831)获得。
	FilterIds []*int64 `json:"FilterIds,omitnil,omitempty" name:"FilterIds"`

	// 限流任务状态，仅支持传参TERMINATED - 终止。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 通过 [VerifyUserAccount](https://cloud.tencent.com/document/product/1130/72828) 获取有效期为5分钟的会话token，使用后会自动延长token有效期至五分钟后。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *ModifySqlFiltersRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySqlFiltersRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "FilterIds")
	delete(f, "Status")
	delete(f, "SessionToken")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifySqlFiltersRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifySqlFiltersResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifySqlFiltersResponse struct {
	*tchttp.BaseResponse
	Response *ModifySqlFiltersResponseParams `json:"Response"`
}

func (r *ModifySqlFiltersResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifySqlFiltersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserAutonomyProfileRequestParams struct {
	// 配置类型，为需要配置的功能枚举值，目前包含一下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 自治功能相关配置，标准JSON字符串格式。
	NewProfileInfo *string `json:"NewProfileInfo,omitnil,omitempty" name:"NewProfileInfo"`
}

type ModifyUserAutonomyProfileRequest struct {
	*tchttp.BaseRequest
	
	// 配置类型，为需要配置的功能枚举值，目前包含一下枚举值：AutonomyGlobal（自治功能全局配置）、RedisAutoScaleUp（Redis自治扩容配置）
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，支持值包括： "redis" - 云数据库 Redis。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 自治功能相关配置，标准JSON字符串格式。
	NewProfileInfo *string `json:"NewProfileInfo,omitnil,omitempty" name:"NewProfileInfo"`
}

func (r *ModifyUserAutonomyProfileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserAutonomyProfileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProfileType")
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "NewProfileInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserAutonomyProfileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserAutonomyProfileResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserAutonomyProfileResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserAutonomyProfileResponseParams `json:"Response"`
}

func (r *ModifyUserAutonomyProfileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserAutonomyProfileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type MongoCollectionDetail struct {
	// 集合命名空间，格式为 db.collection。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollStats *string `json:"CollStats,omitnil,omitempty" name:"CollStats"`

	// 集合逻辑大小（字节，未压缩）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CollectionSize *int64 `json:"CollectionSize,omitnil,omitempty" name:"CollectionSize"`

	// 集合已分配但未使用的空间（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataFree *int64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// 空间利用率（百分比字符串）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpaceRatio *string `json:"SpaceRatio,omitnil,omitempty" name:"SpaceRatio"`

	// 碎片率（百分比字符串）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FragRatio *string `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// 集合数据大小（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 所有索引占用大小（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalIndexSize *int64 `json:"TotalIndexSize,omitnil,omitempty" name:"TotalIndexSize"`

	// 平均文档大小（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvgObjSize *int64 `json:"AvgObjSize,omitnil,omitempty" name:"AvgObjSize"`

	// 集合实际占用存储大小（字节，压缩后）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageSize *int64 `json:"StorageSize,omitnil,omitempty" name:"StorageSize"`

	// 文档数量。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 压缩率（百分比字符串）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CompressionRatio *string `json:"CompressionRatio,omitnil,omitempty" name:"CompressionRatio"`

	// 可复用文件空间（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileReuseBytes *int64 `json:"FileReuseBytes,omitnil,omitempty" name:"FileReuseBytes"`
}

type MongoDBIndex struct {
	// 实例id。
	ClusterId *string `json:"ClusterId,omitnil,omitempty" name:"ClusterId"`

	// 表名。
	Collection *string `json:"Collection,omitnil,omitempty" name:"Collection"`

	// 库名。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// 优化级别，1-4，优先级从高到低。
	Level *int64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 得分。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 推荐索引列表。
	IndexesToBuild []*IndexesToBuild `json:"IndexesToBuild,omitnil,omitempty" name:"IndexesToBuild"`

	// 无效索引列表。
	IndexesToDrop []*IndexesToDrop `json:"IndexesToDrop,omitnil,omitempty" name:"IndexesToDrop"`
}

type MongoDBProcessItem struct {
	// 是否内部IP
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsInternalIp *bool `json:"IsInternalIp,omitnil,omitempty" name:"IsInternalIp"`

	// 语句类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 语句详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 节点ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 客户端ip
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 运行时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Time *float64 `json:"Time,omitnil,omitempty" name:"Time"`

	// 会话ID
	// 
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`

	// 分片名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	ShardName *string `json:"ShardName,omitnil,omitempty" name:"ShardName"`

	// 用户
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 数据库
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`
}

type MongoDBProcessList struct {
	// 列名字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`

	// 接口返回数据详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*MongoDBProcessItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type MongoDBSchemaSpaceItem struct {
	// <p>数据库名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// <p>数据采集时间戳（毫秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>磁盘占用大小（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SizeOnDisk *int64 `json:"SizeOnDisk,omitnil,omitempty" name:"SizeOnDisk"`

	// <p>库级数据大小（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// <p>库级平均文档大小（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvgObjSize *int64 `json:"AvgObjSize,omitnil,omitempty" name:"AvgObjSize"`

	// <p>库级文档数量。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>库级存储大小（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StorageSize *int64 `json:"StorageSize,omitnil,omitempty" name:"StorageSize"`

	// <p>库级索引总大小（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalIndexSize *int64 `json:"TotalIndexSize,omitnil,omitempty" name:"TotalIndexSize"`

	// <p>库级已分配未使用空间（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataFree *int64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// <p>库级碎片率（百分比字符串）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FragRatio *string `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// <p>库级可复用文件空间（字节）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileReuseBytes *int64 `json:"FileReuseBytes,omitnil,omitempty" name:"FileReuseBytes"`

	// <p>库空间占比（百分比字符串）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DatabaseRatio *string `json:"DatabaseRatio,omitnil,omitempty" name:"DatabaseRatio"`
}

type MongoDBTableSpaceItem struct {
	// 应用 Id（AppId）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// 实例 Id。
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库名。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// 数据采集时间戳（毫秒）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 磁盘占用大小（字节）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	SizeOnDisk *int64 `json:"SizeOnDisk,omitnil,omitempty" name:"SizeOnDisk"`

	// 集合级空间使用明细。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Collection *MongoCollectionDetail `json:"Collection,omitnil,omitempty" name:"Collection"`
}

type MongodbProcessResult struct {
	// <p>会话列表数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList *MongoDBProcessList `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`
}

type MongodbSpaceObjectItem struct {
	// <p>集合级空间明细数组。每项含顶层标识字段（AppId/InstanceId/Db/Timestamp/SizeOnDisk）与嵌套 Collection 明细。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SpaceSchemas []*MongoDBTableSpaceItem `json:"SpaceSchemas,omitnil,omitempty" name:"SpaceSchemas"`

	// <p>数据采集时间戳（秒）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`
}

type MonitorFloatMetric struct {
	// 指标名称。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 指标单位。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 指标值。
	Values []*float64 `json:"Values,omitnil,omitempty" name:"Values"`
}

type MonitorFloatMetricSeriesData struct {
	// 监控指标。
	Series []*MonitorFloatMetric `json:"Series,omitnil,omitempty" name:"Series"`

	// 监控指标对应的时间戳。
	Timestamp []*int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`
}

type MonitorMetric struct {
	// 指标名称。
	Metric *string `json:"Metric,omitnil,omitempty" name:"Metric"`

	// 指标单位。
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 指标值。
	Values []*float64 `json:"Values,omitnil,omitempty" name:"Values"`
}

type MonitorMetricSeriesData struct {
	// 监控指标。
	Series []*MonitorMetric `json:"Series,omitnil,omitempty" name:"Series"`

	// 监控指标对应的时间戳。（精度：秒）
	Timestamp []*int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`
}

type MySqlProcess struct {
	// 线程ID。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 线程的操作账号名。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 线程的操作主机地址。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 线程的操作数据库。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// 线程的操作状态。包含以下枚举值：Sending data​-线程正在处理查询结果， ​Sorting result​-线程正在对查询结果进行排序​，Creating tmp table​-线程正在创建临时表，Altering table​-线程正在执行表结构变更，Updating-线程执行更新中。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// 线程的执行类型。包含以下枚举值：Sleep-线程处于空闲状态，Query-线程正在执行一个查询，Connect-从服务器连接到主服务器，Execute-线程正在执行预处理语句。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// 线程的操作时长，单位秒。
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 线程的操作语句。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// sql类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`
}

type MySqlProcessItem struct {
	// <p>线程ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>线程的操作账号名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>线程的操作主机地址。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>线程的操作数据库。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>线程的操作状态。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>线程的执行类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>线程的操作时长，单位秒。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// <p>线程的操作语句。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>SQL 类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>节点ID（仅 TDStore 产品返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`
}

type MysqlProcessResult struct {
	// <p>实时线程列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList []*MySqlProcessItem `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// <p>SQL 会话统计信息。仅当请求参数中包含 StatDimensions 时可能返回。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Statistics []*ProcessStatisticInfo `json:"Statistics,omitnil,omitempty" name:"Statistics"`

	// <p>会话统计信息（仅在请求中 Statistics=true 时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessStatistics *ProcessStatistics `json:"ProcessStatistics,omitnil,omitempty" name:"ProcessStatistics"`
}

type MysqlSpaceObjectItem struct {
	// <p>数据库名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（Level=TABLE时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>存储引擎（Level=TABLE时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// <p>表状态（仅单表查询 DescribeTableSpaceDataV2 返回；取值：-1 表示库表最新一次采集不到或实例超限不拉取，0 正在拉取，1 拉取完成；该字段仅针对实例级别）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableStatus *int64 `json:"TableStatus,omitnil,omitempty" name:"TableStatus"`

	// <p>行数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// <p>总使用空间（MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`

	// <p>数据空间（MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataLength *float64 `json:"DataLength,omitnil,omitempty" name:"DataLength"`

	// <p>索引空间（MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexLength *float64 `json:"IndexLength,omitnil,omitempty" name:"IndexLength"`

	// <p>碎片空间（MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataFree *float64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// <p>碎片率（%）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FragRatio *float64 `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// <p>物理文件大小（MB）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PhysicalFileSize *float64 `json:"PhysicalFileSize,omitnil,omitempty" name:"PhysicalFileSize"`
}

type NodeStatItem struct {
	// <p>节点ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// <p>总数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>活跃数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Running *int64 `json:"Running,omitnil,omitempty" name:"Running"`
}

// Predefined struct for user
type OpenAuditServiceRequestParams struct {
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志保存总时长，只能是7,30,90,180,365,1095,1825。
	LogExpireDay *int64 `json:"LogExpireDay,omitnil,omitempty" name:"LogExpireDay"`

	// 高频日志保存时长，只能是7,30,90,180,365,1095,1825。
	HotLogExpireDay *int64 `json:"HotLogExpireDay,omitnil,omitempty" name:"HotLogExpireDay"`
}

type OpenAuditServiceRequest struct {
	*tchttp.BaseRequest
	
	// 服务产品类型，支持值包括： "dcdb" - 云数据库 Tdsql， "mariadb" - 云数据库 MariaDB。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// 与Product保持一致。如："dcdb" ,"mariadb"。
	NodeRequestType *string `json:"NodeRequestType,omitnil,omitempty" name:"NodeRequestType"`

	// 实例ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 日志保存总时长，只能是7,30,90,180,365,1095,1825。
	LogExpireDay *int64 `json:"LogExpireDay,omitnil,omitempty" name:"LogExpireDay"`

	// 高频日志保存时长，只能是7,30,90,180,365,1095,1825。
	HotLogExpireDay *int64 `json:"HotLogExpireDay,omitnil,omitempty" name:"HotLogExpireDay"`
}

func (r *OpenAuditServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenAuditServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Product")
	delete(f, "NodeRequestType")
	delete(f, "InstanceId")
	delete(f, "LogExpireDay")
	delete(f, "HotLogExpireDay")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenAuditServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenAuditServiceResponseParams struct {
	// taskId 为0表示开通审计成功，否则开通失败
	TaskId *int64 `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenAuditServiceResponse struct {
	*tchttp.BaseResponse
	Response *OpenAuditServiceResponseParams `json:"Response"`
}

func (r *OpenAuditServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenAuditServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OwnerItem struct {
	// <p>锁模式。常见值：X（排他）/ U（更新）/ S（共享）/ IX / IU / RangeS-U / RangeX-X 等。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>该边对应进程的并行执行子线程 ID。</p>
	ExecutionContextId *int64 `json:"ExecutionContextId,omitnil,omitempty" name:"ExecutionContextId"`

	// <p>SQL Server 引擎内的进程指针，例如 process260256c7468。与 Resources.Owners/Waiters.ProcessId 拼接死锁环。partial 事件为 null。</p>
	ProcessId *string `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// <p>SQL Server 会话 ID。日志排查主键。</p>
	SessionId *int64 `json:"SessionId,omitnil,omitempty" name:"SessionId"`
}

type PostgresProcessItem struct {
	// <p>进程ID（后端进程 pid）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PID *string `json:"PID,omitnil,omitempty" name:"PID"`

	// <p>客户端 IP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>客户端端口。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ClientPort *string `json:"ClientPort,omitnil,omitempty" name:"ClientPort"`

	// <p>数据库名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>用户名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>SQL 语句。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`

	// <p>应用名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AppName *string `json:"AppName,omitnil,omitempty" name:"AppName"`

	// <p>语句开始时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StatementStart *string `json:"StatementStart,omitnil,omitempty" name:"StatementStart"`

	// <p>会话状态。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>SQL ID（模板 ID）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlId *string `json:"SqlId,omitnil,omitempty" name:"SqlId"`

	// <p>运行时间，单位秒。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSec *string `json:"TimeSec,omitnil,omitempty" name:"TimeSec"`
}

type PostgresProcessList struct {
	// <p>列名字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`

	// <p>接口返回数据详情。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*PostgresProcessItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type PostgresProcessResult struct {
	// <p>会话列表数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList *PostgresProcessList `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// <p>会话统计信息（仅在请求中 Statistics=true 时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessStatistics *ProcessStatistics `json:"ProcessStatistics,omitnil,omitempty" name:"ProcessStatistics"`
}

type PostgresSpaceObjectItem struct {
	// <p>数据库名（PostgreSQL 顶层 catalog）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableCatalog *string `json:"TableCatalog,omitnil,omitempty" name:"TableCatalog"`

	// <p>Schema 名（Level=TABLE 时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>表名（Level=TABLE 时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>表状态（仅单表查询 DescribeTableSpaceDataV2 返回；取值：-1 表示库表最新一次采集不到或实例超限不拉取，0 正在拉取，1 拉取完成；该字段仅针对实例级别）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableStatus *int64 `json:"TableStatus,omitnil,omitempty" name:"TableStatus"`

	// <p>表本身大小（MB），对应 pg_relation_size。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RelationSize *float64 `json:"RelationSize,omitnil,omitempty" name:"RelationSize"`

	// <p>表数据大小（MB），含 TOAST 但不含索引，对应 pg_table_size。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableSize *float64 `json:"TableSize,omitnil,omitempty" name:"TableSize"`

	// <p>索引大小（MB），对应 pg_indexes_size。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexSize *float64 `json:"IndexSize,omitnil,omitempty" name:"IndexSize"`

	// <p>总大小（MB），含数据、索引、TOAST，对应 pg_total_relation_size。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalRelationSize *float64 `json:"TotalRelationSize,omitnil,omitempty" name:"TotalRelationSize"`

	// <p>表膨胀率（PostgreSQL 特有指标）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableBloat *float64 `json:"TableBloat,omitnil,omitempty" name:"TableBloat"`

	// <p>表行数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`
}

type Process struct {
	// 会话 ID。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 访问来源，IP 地址和端口号。
	// 格式：IP:Port
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// 文件描述符。
	FileDescriptor *int64 `json:"FileDescriptor,omitnil,omitempty" name:"FileDescriptor"`

	// 会话名称，使用 CLIENT SETNAME 命令设置。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 最后一次执行的命令。
	LastCommand *string `json:"LastCommand,omitnil,omitempty" name:"LastCommand"`

	// 会话存活时间，单位：秒。
	Age *int64 `json:"Age,omitnil,omitempty" name:"Age"`

	// 最后一次执行命令后空闲的时间，单位：秒。
	Idle *int64 `json:"Idle,omitnil,omitempty" name:"Idle"`

	// 会话所属的 Proxy节点 ID。
	ProxyId *string `json:"ProxyId,omitnil,omitempty" name:"ProxyId"`
}

type ProcessStatistic struct {
	// 会话详情数组。
	Items []*SessionItem `json:"Items,omitnil,omitempty" name:"Items"`

	// 总连接数。
	AllConnSum *int64 `json:"AllConnSum,omitnil,omitempty" name:"AllConnSum"`

	// 总活跃连接数。
	ActiveConnSum *int64 `json:"ActiveConnSum,omitnil,omitempty" name:"ActiveConnSum"`
}

type ProcessStatisticInfo struct {
	// <p>统计分析的维度，如 SqlTag。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>统计分析的维度下的统计数据详情。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*StatisticDataInfo `json:"Data,omitnil,omitempty" name:"Data"`
}

type ProcessStatistics struct {
	// <p>按用户维度的统计列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserStatistics []*StatItem `json:"UserStatistics,omitnil,omitempty" name:"UserStatistics"`

	// <p>按主机维度的统计列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HostStatistics []*StatItem `json:"HostStatistics,omitnil,omitempty" name:"HostStatistics"`

	// <p>按数据库维度的统计列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DBStatistics []*StatItem `json:"DBStatistics,omitnil,omitempty" name:"DBStatistics"`

	// <p>按SQL模板维度的统计列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTplStatistics []*SqlTplStatItem `json:"SqlTplStatistics,omitnil,omitempty" name:"SqlTplStatistics"`

	// <p>按节点维度的统计列表（仅TDStore产品返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeStatistics []*NodeStatItem `json:"NodeStatistics,omitnil,omitempty" name:"NodeStatistics"`
}

type ProfileInfo struct {
	// 语言类型, 包含“zh”-中文，“en”-英文。
	Language *string `json:"Language,omitnil,omitempty" name:"Language"`

	// 邮件模板的内容。
	MailConfiguration *MailConfiguration `json:"MailConfiguration,omitnil,omitempty" name:"MailConfiguration"`
}

type ReceiveInfo struct {
	// 接收组
	ReceiveGroup []*int64 `json:"ReceiveGroup,omitnil,omitempty" name:"ReceiveGroup"`

	// 最后接收时间，格式: "HH:mm:ss"
	EndReceiveTime *string `json:"EndReceiveTime,omitnil,omitempty" name:"EndReceiveTime"`

	// 接收名
	ReceiveName *string `json:"ReceiveName,omitnil,omitempty" name:"ReceiveName"`

	// 推送渠道
	SendChannel []*int64 `json:"SendChannel,omitnil,omitempty" name:"SendChannel"`

	// 开始时间，格式: "HH:mm:ss"
	StartReceiveTime *string `json:"StartReceiveTime,omitnil,omitempty" name:"StartReceiveTime"`

	// 接收用户列表
	ReceiveUin []*ReceiveUin `json:"ReceiveUin,omitnil,omitempty" name:"ReceiveUin"`
}

type ReceiveUin struct {
	// 用户名
	UinName *string `json:"UinName,omitnil,omitempty" name:"UinName"`

	// 用户id
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`
}

type RedisBigKeyTask struct {
	// 异步任务请求 ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 任务创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 任务状态。
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// 任务执行进度。
	Progress *int64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 任务包含的分片节点序号列表。
	ShardIds []*int64 `json:"ShardIds,omitnil,omitempty" name:"ShardIds"`
}

type RedisCmdInfo struct {
	// redis命令
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 命令次数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type RedisCostCmd struct {
	// 命令
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 最大cost
	MaxCost *uint64 `json:"MaxCost,omitnil,omitempty" name:"MaxCost"`
}

type RedisGlobalKeyInfo struct {
	// 占用内存大小，单位Byte。
	Capacity *int64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`

	// Key个数。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 剩余过期时间范围的结束时间，当小于0时，代表已过期时间，单位：小时。当RangeMin与RangeMax同时为空时，代表未设置过期时间。当RangeMax为空时，代表剩余过期时间大于等于RangeMin小时。
	// 注意：此字段可能返回 null，表示取不到有效值。
	RangeMax *int64 `json:"RangeMax,omitnil,omitempty" name:"RangeMax"`

	// 剩余过期时间范围的起始时间，当小于0时，代表已过期时间，单位：小时。当RangeMin与RangeMax同时为空时，代表未设置过期时间。当RangeMin为空时，代表已过期。
	// 注意：此字段可能返回 null，表示取不到有效值。
	RangeMin *int64 `json:"RangeMin,omitnil,omitempty" name:"RangeMin"`
}

type RedisInstanceConf struct {
	// 副本数量
	ReplicasNum *string `json:"ReplicasNum,omitnil,omitempty" name:"ReplicasNum"`

	// 分片数量
	ShardNum *string `json:"ShardNum,omitnil,omitempty" name:"ShardNum"`

	// 分片内存大小，单位MB
	ShardSize *string `json:"ShardSize,omitnil,omitempty" name:"ShardSize"`
}

type RedisKeySpaceData struct {
	// key名。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// key类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// key编码方式。包括 int、string、linkedlist、hashtable、skiplist、zipmap、ziplist、intset、quicklist、listpack。
	Encoding *string `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// key过期时间戳（毫秒），0代表未设置过期时间。
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// key内存大小，单位Byte。
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// 元素个数。
	ItemCount *int64 `json:"ItemCount,omitnil,omitempty" name:"ItemCount"`

	// 最大元素长度。
	MaxElementSize *int64 `json:"MaxElementSize,omitnil,omitempty" name:"MaxElementSize"`

	// 平均元素长度。
	AveElementSize *int64 `json:"AveElementSize,omitnil,omitempty" name:"AveElementSize"`

	// 所属分片序号。
	ShardId *string `json:"ShardId,omitnil,omitempty" name:"ShardId"`

	// key所属数据库编号。
	Db *int64 `json:"Db,omitnil,omitempty" name:"Db"`
}

type RedisMetricTopProxiesData struct {
	// host
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// Proxy Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceProxyId *string `json:"InstanceProxyId,omitnil,omitempty" name:"InstanceProxyId"`

	// 端口
	// 注意：此字段可能返回 null，表示取不到有效值。
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 最新的值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 时间（秒）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timestamp []*uint64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// 序列数据
	// 注意：此字段可能返回 null，表示取不到有效值。
	Series []*MonitorFloatMetric `json:"Series,omitnil,omitempty" name:"Series"`
}

type RedisPreKeySpaceData struct {
	// 平均元素长度。
	AveElementSize *int64 `json:"AveElementSize,omitnil,omitempty" name:"AveElementSize"`

	// 总占用内存（Byte）。
	Length *int64 `json:"Length,omitnil,omitempty" name:"Length"`

	// key前缀。
	KeyPreIndex *string `json:"KeyPreIndex,omitnil,omitempty" name:"KeyPreIndex"`

	// 元素数量。
	ItemCount *int64 `json:"ItemCount,omitnil,omitempty" name:"ItemCount"`

	// key个数。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 最大元素长度。
	MaxElementSize *int64 `json:"MaxElementSize,omitnil,omitempty" name:"MaxElementSize"`
}

type RedisProcessItem struct {
	// <p>会话 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>访问来源，IP 地址和端口号。格式：IP:Port。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Address *string `json:"Address,omitnil,omitempty" name:"Address"`

	// <p>文件描述符。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FileDescriptor *int64 `json:"FileDescriptor,omitnil,omitempty" name:"FileDescriptor"`

	// <p>会话名称，使用 CLIENT SETNAME 命令设置。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>最后一次执行的命令。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastCommand *string `json:"LastCommand,omitnil,omitempty" name:"LastCommand"`

	// <p>会话存活时间，单位：秒。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Age *int64 `json:"Age,omitnil,omitempty" name:"Age"`

	// <p>最后一次执行命令后空闲的时间，单位：秒。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Idle *int64 `json:"Idle,omitnil,omitempty" name:"Idle"`

	// <p>会话所属的 Proxy 节点 ID（仅在 proxy 模式下返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProxyId *string `json:"ProxyId,omitnil,omitempty" name:"ProxyId"`

	// <p>会话所属的 Node 节点 ID（仅在直连模式下返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`
}

type RedisProcessResult struct {
	// <p>实时会话详情列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Processes []*RedisProcessItem `json:"Processes,omitnil,omitempty" name:"Processes"`

	// <p>该实例的 Proxy 节点数量，可用于分页查询（仅在 proxy 模式下返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProxyCount *int64 `json:"ProxyCount,omitnil,omitempty" name:"ProxyCount"`

	// <p>该实例的 Node 节点数量，可用于分页查询（仅在直连模式下返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	NodeCount *int64 `json:"NodeCount,omitnil,omitempty" name:"NodeCount"`
}

type SQLFilter struct {
	// 任务ID。
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 任务状态，取值包括RUNNING - 运行中, FINISHED - 已完成, TERMINATED - 已终止。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// SQL类型，取值包括SELECT, UPDATE, DELETE, INSERT, REPLACE。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// 筛选SQL的关键词，多个关键词用英文逗号拼接。
	OriginKeys *string `json:"OriginKeys,omitnil,omitempty" name:"OriginKeys"`

	// 筛选SQL的规则。
	OriginRule *string `json:"OriginRule,omitnil,omitempty" name:"OriginRule"`

	// 已拒绝SQL数目。
	RejectedSqlCount *int64 `json:"RejectedSqlCount,omitnil,omitempty" name:"RejectedSqlCount"`

	// 当前并发数。
	CurrentConcurrency *int64 `json:"CurrentConcurrency,omitnil,omitempty" name:"CurrentConcurrency"`

	// 最大并发数。
	MaxConcurrency *int64 `json:"MaxConcurrency,omitnil,omitempty" name:"MaxConcurrency"`

	// 任务创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 当前时间。
	CurrentTime *string `json:"CurrentTime,omitnil,omitempty" name:"CurrentTime"`

	// 限流过期时间。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`
}

type SchemaItem struct {
	// 数据库名称
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`
}

type SchemaSpaceData struct {
	// 库名。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 数据空间（MB）。
	DataLength *float64 `json:"DataLength,omitnil,omitempty" name:"DataLength"`

	// 索引空间（MB）。
	IndexLength *float64 `json:"IndexLength,omitnil,omitempty" name:"IndexLength"`

	// 碎片空间（MB）。
	DataFree *float64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// 总使用空间（MB）。
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`

	// 碎片率（%）。
	FragRatio *float64 `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// 行数。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// 库中所有表对应的独立物理文件大小加和（MB）。
	PhysicalFileSize *float64 `json:"PhysicalFileSize,omitnil,omitempty" name:"PhysicalFileSize"`
}

type SchemaSpaceTimeSeries struct {
	// 库名
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 单位时间间隔内的空间指标数据。
	SeriesData *MonitorMetricSeriesData `json:"SeriesData,omitnil,omitempty" name:"SeriesData"`
}

type ScoreDetail struct {
	// 扣分项分类，取值包括：可用性、可维护性、性能及可靠性。
	IssueType *string `json:"IssueType,omitnil,omitempty" name:"IssueType"`

	// 扣分总分。
	ScoreLost *int64 `json:"ScoreLost,omitnil,omitempty" name:"ScoreLost"`

	// 扣分总分上限。
	ScoreLostMax *int64 `json:"ScoreLostMax,omitnil,omitempty" name:"ScoreLostMax"`

	// 扣分项列表。
	Items []*ScoreItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type ScoreItem struct {
	// 异常诊断项名称。
	DiagItem *string `json:"DiagItem,omitnil,omitempty" name:"DiagItem"`

	// 诊断项分类，取值包括：可用性、可维护性、性能及可靠性。
	IssueType *string `json:"IssueType,omitnil,omitempty" name:"IssueType"`

	// 健康等级，取值包括：信息、提示、告警、严重、致命。
	TopSeverity *string `json:"TopSeverity,omitnil,omitempty" name:"TopSeverity"`

	// 该异常诊断项出现次数。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 扣分分数。
	ScoreLost *int64 `json:"ScoreLost,omitnil,omitempty" name:"ScoreLost"`
}

type SecLogExportTaskInfo struct {
	// 异步任务Id。
	AsyncRequestId *uint64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 任务开始时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 任务创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务执行进度。
	Progress *uint64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 导出日志开始时间。
	LogStartTime *string `json:"LogStartTime,omitnil,omitempty" name:"LogStartTime"`

	// 导出日志结束时间。
	LogEndTime *string `json:"LogEndTime,omitnil,omitempty" name:"LogEndTime"`

	// 日志文件总大小，单位KB。
	TotalSize *uint64 `json:"TotalSize,omitnil,omitempty" name:"TotalSize"`

	// 风险等级列表。0 无风险；1 低风险；2 中风险；3 高风险。
	DangerLevels []*uint64 `json:"DangerLevels,omitnil,omitempty" name:"DangerLevels"`
}

type SessionItem struct {
	// <p>访问来源。</p>
	Ip *string `json:"Ip,omitnil,omitempty" name:"Ip"`

	// <p>当前访问来源活跃连接数</p>
	ActiveConn *string `json:"ActiveConn,omitnil,omitempty" name:"ActiveConn"`

	// <p>当前访问来源总连接数</p>
	AllConn *int64 `json:"AllConn,omitnil,omitempty" name:"AllConn"`

	// <p>是否为内网ip</p>
	IsInternalIp *bool `json:"IsInternalIp,omitnil,omitempty" name:"IsInternalIp"`
}

type SlowLogAgg struct {
	// 命令模板。
	Cmd *string `json:"Cmd,omitnil,omitempty" name:"Cmd"`

	// 命令详情。
	Detail *string `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 执行次数。
	ExecTimes *int64 `json:"ExecTimes,omitnil,omitempty" name:"ExecTimes"`

	// 总耗时。单位：s
	QueryTime *float64 `json:"QueryTime,omitnil,omitempty" name:"QueryTime"`

	// 平均执行时间。单位：s
	QueryTimeAvg *float64 `json:"QueryTimeAvg,omitnil,omitempty" name:"QueryTimeAvg"`

	// 最大执行时间。单位：s
	QueryTimeMax *float64 `json:"QueryTimeMax,omitnil,omitempty" name:"QueryTimeMax"`

	// 最小执行时间。单位：s
	QueryTimeMin *float64 `json:"QueryTimeMin,omitnil,omitempty" name:"QueryTimeMin"`

	// 总耗时占比。单位：%
	QueryTimeRatio *float64 `json:"QueryTimeRatio,omitnil,omitempty" name:"QueryTimeRatio"`
}

type SlowLogHost struct {
	// 来源地址。
	UserHost *string `json:"UserHost,omitnil,omitempty" name:"UserHost"`

	// 该来源地址的慢日志数目占总数目的比例，单位%。
	Ratio *float64 `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 该来源地址的慢日志数目。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type SlowLogInfoItem struct {
	// <p>慢日志记录时间，当product=mysql时，如果数据库版本&lt;=8.0.14 记录的是慢sql完成时间，否则记录的是开始执行时间，格式: &quot;yyyy-MM-dd HH:mm:ss&quot;</p>
	Timestamp *string `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>sql语句</p>
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>数据库</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>User来源</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>IP来源</p>
	UserHost *string `json:"UserHost,omitnil,omitempty" name:"UserHost"`

	// <p>执行时间,单位秒</p>
	QueryTime *float64 `json:"QueryTime,omitnil,omitempty" name:"QueryTime"`

	// <p>锁时间,单位秒</p>
	LockTime *float64 `json:"LockTime,omitnil,omitempty" name:"LockTime"`

	// <p>扫描行数</p>
	RowsExamined *int64 `json:"RowsExamined,omitnil,omitempty" name:"RowsExamined"`

	// <p>返回行数</p>
	RowsSent *int64 `json:"RowsSent,omitnil,omitempty" name:"RowsSent"`


	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`


	ClientAppName *string `json:"ClientAppName,omitnil,omitempty" name:"ClientAppName"`


	ClientHostName *string `json:"ClientHostName,omitnil,omitempty" name:"ClientHostName"`
}

type SlowLogTopSqlItem struct {
	// sql总锁等待时间，单位秒
	LockTime *float64 `json:"LockTime,omitnil,omitempty" name:"LockTime"`

	// 最大锁等待时间，单位秒
	LockTimeMax *float64 `json:"LockTimeMax,omitnil,omitempty" name:"LockTimeMax"`

	// 最小锁等待时间，单位秒
	LockTimeMin *float64 `json:"LockTimeMin,omitnil,omitempty" name:"LockTimeMin"`

	// 总扫描行数
	RowsExamined *int64 `json:"RowsExamined,omitnil,omitempty" name:"RowsExamined"`

	// 最大扫描行数
	RowsExaminedMax *int64 `json:"RowsExaminedMax,omitnil,omitempty" name:"RowsExaminedMax"`

	// 最小扫描行数
	RowsExaminedMin *int64 `json:"RowsExaminedMin,omitnil,omitempty" name:"RowsExaminedMin"`

	// 总耗时，单位秒
	QueryTime *float64 `json:"QueryTime,omitnil,omitempty" name:"QueryTime"`

	// 最大执行时间，单位秒
	QueryTimeMax *float64 `json:"QueryTimeMax,omitnil,omitempty" name:"QueryTimeMax"`

	// 最小执行时间，单位秒
	QueryTimeMin *float64 `json:"QueryTimeMin,omitnil,omitempty" name:"QueryTimeMin"`

	// 总返回行数
	RowsSent *int64 `json:"RowsSent,omitnil,omitempty" name:"RowsSent"`

	// 最大返回行数
	RowsSentMax *int64 `json:"RowsSentMax,omitnil,omitempty" name:"RowsSentMax"`

	// 最小返回行数
	RowsSentMin *int64 `json:"RowsSentMin,omitnil,omitempty" name:"RowsSentMin"`

	// 执行次数
	ExecTimes *int64 `json:"ExecTimes,omitnil,omitempty" name:"ExecTimes"`

	// sql模板
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// 带参数SQL（随机）
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// 数据库名
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// 总耗时占比，单位%
	QueryTimeRatio *float64 `json:"QueryTimeRatio,omitnil,omitempty" name:"QueryTimeRatio"`

	// sql总锁等待时间占比，单位%
	LockTimeRatio *float64 `json:"LockTimeRatio,omitnil,omitempty" name:"LockTimeRatio"`

	// 总扫描行数占比，单位%
	RowsExaminedRatio *float64 `json:"RowsExaminedRatio,omitnil,omitempty" name:"RowsExaminedRatio"`

	// 总返回行数占比，单位%
	RowsSentRatio *float64 `json:"RowsSentRatio,omitnil,omitempty" name:"RowsSentRatio"`

	// 平均执行时间，单位秒
	QueryTimeAvg *float64 `json:"QueryTimeAvg,omitnil,omitempty" name:"QueryTimeAvg"`

	// 平均返回行数
	RowsSentAvg *float64 `json:"RowsSentAvg,omitnil,omitempty" name:"RowsSentAvg"`

	// 平均锁等待时间，单位秒
	LockTimeAvg *float64 `json:"LockTimeAvg,omitnil,omitempty" name:"LockTimeAvg"`

	// 平均扫描行数
	RowsExaminedAvg *float64 `json:"RowsExaminedAvg,omitnil,omitempty" name:"RowsExaminedAvg"`

	// SQL模板的MD5值
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`


	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`


	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type SlowLogUser struct {
	// 来源用户名。
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// 该来源用户名的慢日志数目占总数目的比例，单位%。
	Ratio *float64 `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 该来源用户名的慢日志数目。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type SqlCostDistribution struct {
	// sql条数。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 分段耗时下边界，单位是秒。
	From *float64 `json:"From,omitnil,omitempty" name:"From"`

	// 分段耗时上边界，单位是秒。
	To *float64 `json:"To,omitnil,omitempty" name:"To"`

	// 耗时占比。单位（%）
	Ratio *float64 `json:"Ratio,omitnil,omitempty" name:"Ratio"`
}

type SqlExplainFieldDescV2 struct {
	// <p>字段英文名，与 Explain / VisualExplain 中出现的字段一致，例如 access_type、key、rows。</p>
	Field *string `json:"Field,omitnil,omitempty" name:"Field"`

	// <p>字段中文释义。</p>
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`
}

type SqlExplainResultV2 struct {
	// <p>EXPLAIN 列名顺序，与 Data 中每一行的字段一一对应。</p>
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`

	// <p>执行计划行列表。</p>
	Data []*SqlExplainRowV2 `json:"Data,omitnil,omitempty" name:"Data"`
}

type SqlExplainRowV2 struct {

}

type SqlExplainTableRefV2 struct {
	// <p>表名。</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>表所在的数据库名。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`
}

type SqlServerProcessItem struct {
	// <p>会话ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>登录用户名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>客户端主机名或 IP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>所在数据库。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>命令类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>会话状态，如 running / sleeping / suspended。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	State *string `json:"State,omitnil,omitempty" name:"State"`

	// <p>运行时间，单位秒。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSec *string `json:"TimeSec,omitnil,omitempty" name:"TimeSec"`

	// <p>当前执行的 SQL 文本。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Info *string `json:"Info,omitnil,omitempty" name:"Info"`
}

type SqlServerProcessList struct {
	// <p>列名字段。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Names []*string `json:"Names,omitnil,omitempty" name:"Names"`

	// <p>接口返回数据详情。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Data []*SqlServerProcessItem `json:"Data,omitnil,omitempty" name:"Data"`
}

type SqlServerProcessResult struct {
	// <p>会话列表数据。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessList *SqlServerProcessList `json:"ProcessList,omitnil,omitempty" name:"ProcessList"`

	// <p>会话统计信息（仅在请求中 Statistics=true 时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProcessStatistics *ProcessStatistics `json:"ProcessStatistics,omitnil,omitempty" name:"ProcessStatistics"`
}

type SqlServerSpaceObjectItem struct {
	// 数据库名。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 表名（Level=TABLE 时返回），库内限定名 schema.table。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 存储引擎标识（Level=TABLE 时返回），固定为 SqlServer。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// 表状态（仅单表查询返回；取值：-1 库表最新一次采集不到或实例超限不拉取，0 正在拉取，1 拉取完成；该字段仅针对实例级别）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableStatus *int64 `json:"TableStatus,omitnil,omitempty" name:"TableStatus"`

	// 行数。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// 总使用空间（MB）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`

	// 数据空间（MB）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataLength *float64 `json:"DataLength,omitnil,omitempty" name:"DataLength"`

	// 索引空间（MB）。
	// 注意：此字段可能返回 null，表示取不到有效值。
	IndexLength *float64 `json:"IndexLength,omitnil,omitempty" name:"IndexLength"`

	// 日志空间（MB），SQL Server 库级查询独有指标；恒等式：DataLength + LogLength = TotalLength。
	// 注意：此字段可能返回 null，表示取不到有效值。
	LogLength *float64 `json:"LogLength,omitnil,omitempty" name:"LogLength"`

	// 碎片空间（MB），对应保留空洞 reserved-used。
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataFree *float64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`
}

type SqlTplStatItem struct {
	// <p>SQL模板。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTpl *string `json:"SqlTpl,omitnil,omitempty" name:"SqlTpl"`

	// <p>SQL类型。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>SQL示例。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlExample *string `json:"SqlExample,omitnil,omitempty" name:"SqlExample"`

	// <p>Schema示例。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SchemaExample *string `json:"SchemaExample,omitnil,omitempty" name:"SchemaExample"`

	// <p>总数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>活跃数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Running *int64 `json:"Running,omitnil,omitempty" name:"Running"`

	// <p>总执行时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSum *int64 `json:"TimeSum,omitnil,omitempty" name:"TimeSum"`

	// <p>最大执行时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeMax *int64 `json:"TimeMax,omitnil,omitempty" name:"TimeMax"`

	// <p>平均执行时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeAvg *int64 `json:"TimeAvg,omitnil,omitempty" name:"TimeAvg"`
}

type StatDimension struct {
	// <p>维度名称，目前仅支持：SqlTag。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>SQL 标签过滤与统计信息。示例：[&quot;p=position&quot;,&quot;c=idCard&quot;]。</p>
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`
}

type StatItem struct {
	// <p>用户名（按用户维度统计时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// <p>主机地址（按主机维度统计时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>数据库名（按数据库维度统计时返回）。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>总数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>活跃数。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Running *int64 `json:"Running,omitnil,omitempty" name:"Running"`

	// <p>总执行时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSum *int64 `json:"TimeSum,omitnil,omitempty" name:"TimeSum"`

	// <p>平均执行时间。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeAvg *int64 `json:"TimeAvg,omitnil,omitempty" name:"TimeAvg"`
}

type StatisticDataInfo struct {
	// 统计维度的值。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 平均时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeAvg *float64 `json:"TimeAvg,omitnil,omitempty" name:"TimeAvg"`

	// 总时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	TimeSum *float64 `json:"TimeSum,omitnil,omitempty" name:"TimeSum"`

	// 数量。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`
}

type StatisticInfo struct {
	// 统计分析的维度。
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// 统计分析的维度下的统计数据详情。
	Data []*StatisticDataInfo `json:"Data,omitnil,omitempty" name:"Data"`
}

type Table struct {
	// 库名。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 表名。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 库表的存储引擎。
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// 行数。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// 总使用空间（MB）。
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`
}

type TableSpaceData struct {
	// 表名。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 库名。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 库表的存储引擎。
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// 数据空间（MB）。
	DataLength *float64 `json:"DataLength,omitnil,omitempty" name:"DataLength"`

	// 索引空间（MB）。
	IndexLength *float64 `json:"IndexLength,omitnil,omitempty" name:"IndexLength"`

	// 碎片空间（MB）。
	DataFree *float64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// 总使用空间（MB）。
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`

	// 碎片率（%）。
	FragRatio *float64 `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// 行数。
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// 表对应的独立物理文件大小（MB）。
	PhysicalFileSize *float64 `json:"PhysicalFileSize,omitnil,omitempty" name:"PhysicalFileSize"`
}

type TableSpaceDataRefreshTasksTaskInfo struct {
	// <p>AsyncRequestId（字段详细说明待补充）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// <p>InstanceId（字段详细说明待补充）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>TaskStatus（字段详细说明待补充）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>底层 task_item 状态，仅 mysql TableSpace 会基于该字段做 TaskStatus 兜底。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	InternalTaskStatus *string `json:"InternalTaskStatus,omitnil,omitempty" name:"InternalTaskStatus"`

	// <p>Progress（字段详细说明待补充）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Progress *int64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// <p>格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>格式：yyyy-MM-dd HH:mm:ss。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Item（字段详细说明待补充）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Item *string `json:"Item,omitnil,omitempty" name:"Item"`
}

type TableSpaceTimeSeries struct {
	// 表名。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// 库名。
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// 库表的存储引擎。
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// 单位时间间隔内的空间指标数据。
	SeriesData *MonitorFloatMetricSeriesData `json:"SeriesData,omitnil,omitempty" name:"SeriesData"`
}

type TableStatistics struct {
	// <p>表名。</p>
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>Schema 名。</p>
	TableSchema *string `json:"TableSchema,omitnil,omitempty" name:"TableSchema"`

	// <p>库名（catalog）。</p>
	DatabaseName *string `json:"DatabaseName,omitnil,omitempty" name:"DatabaseName"`

	// <p>存储引擎。</p>
	Engine *string `json:"Engine,omitnil,omitempty" name:"Engine"`

	// <p>数据空间。</p><p>单位：MB</p>
	DataLength *float64 `json:"DataLength,omitnil,omitempty" name:"DataLength"`

	// <p>索引空间。</p><p>单位：MB</p>
	IndexLength *float64 `json:"IndexLength,omitnil,omitempty" name:"IndexLength"`

	// <p>总分配空间。</p><p>单位：MB</p>
	TotalLength *float64 `json:"TotalLength,omitnil,omitempty" name:"TotalLength"`

	// <p>已用空间。</p><p>单位：MB</p>
	UsedLength *float64 `json:"UsedLength,omitnil,omitempty" name:"UsedLength"`

	// <p>碎片空间。</p><p>单位：MB</p>
	DataFree *float64 `json:"DataFree,omitnil,omitempty" name:"DataFree"`

	// <p>行数。</p>
	TableRows *int64 `json:"TableRows,omitnil,omitempty" name:"TableRows"`

	// <p>碎片率（%）。</p>
	FragRatio *float64 `json:"FragRatio,omitnil,omitempty" name:"FragRatio"`

	// <p>物理文件大小。</p><p>单位：MB</p>
	PhysicalFileSize *float64 `json:"PhysicalFileSize,omitnil,omitempty" name:"PhysicalFileSize"`
}

type TagFilterGroup struct {
	// <p>过滤条件-标签组</p>
	TagPairs []*TagPair `json:"TagPairs,omitnil,omitempty" name:"TagPairs"`
}

type TagInfo struct {
	// <p>实例标签key</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>实例标签value</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TagPair struct {
	// <p>过滤条件-标签key</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>过滤条件标签-value</p>
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TaskInfo struct {
	// 异步任务 ID。
	AsyncRequestId *int64 `json:"AsyncRequestId,omitnil,omitempty" name:"AsyncRequestId"`

	// 当前实例所有 proxy 列表。
	InstProxyList []*string `json:"InstProxyList,omitnil,omitempty" name:"InstProxyList"`

	// 当前实例所有 proxy 数量。
	InstProxyCount *int64 `json:"InstProxyCount,omitnil,omitempty" name:"InstProxyCount"`

	// 任务创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 任务启动时间。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 任务的状态，支持的取值包括："created" - 新建；"chosen" - 待执行； "running" - 执行中；"failed" - 失败；"finished" - 已完成。
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// 完成 kill 任务的 proxyId。
	FinishedProxyList []*string `json:"FinishedProxyList,omitnil,omitempty" name:"FinishedProxyList"`

	// kill 任务实行失败的 proxyId。
	FailedProxyList []*string `json:"FailedProxyList,omitnil,omitempty" name:"FailedProxyList"`

	// 任务结束时间。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 任务执行进度。
	Progress *int64 `json:"Progress,omitnil,omitempty" name:"Progress"`

	// 实例 ID。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type TemplateInfo struct {
	// 模板id,通过接口[通知模板查询](https://cloud.tencent.com/document/product/1130/97726)获得。
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// 模板名,通过接口[通知模板查询](https://cloud.tencent.com/document/product/1130/97726)获得。
	TemplateName *string `json:"TemplateName,omitnil,omitempty" name:"TemplateName"`
}

type TimeSlice struct {
	// 总数
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 统计开始时间
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`
}

type TopHotKeys struct {
	// 访问频次。
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// 热Key所属数据库。
	Db *string `json:"Db,omitnil,omitempty" name:"Db"`

	// Redis节点。
	InstanceNodeId *string `json:"InstanceNodeId,omitnil,omitempty" name:"InstanceNodeId"`

	// 热Key。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 数据类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type TopSqlTpl struct {
	// <p>执行次数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExecTimes *int64 `json:"ExecTimes,omitnil,omitempty" name:"ExecTimes"`

	// <p>SQL模板Id，数据类型Long。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTemplateId *string `json:"SqlTemplateId,omitnil,omitempty" name:"SqlTemplateId"`

	// <p>最小影响行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AffectRowsMin *int64 `json:"AffectRowsMin,omitnil,omitempty" name:"AffectRowsMin"`

	// <p>sql模板</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// <p>表名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// <p>最大影响行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AffectRowsMax *int64 `json:"AffectRowsMax,omitnil,omitempty" name:"AffectRowsMax"`

	// <p>sql类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlType *string `json:"SqlType,omitnil,omitempty" name:"SqlType"`

	// <p>影响行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AffectRows *int64 `json:"AffectRows,omitnil,omitempty" name:"AffectRows"`

	// <p>DB名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DB *string `json:"DB,omitnil,omitempty" name:"DB"`

	// <p>最小锁等待时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LockWaitTimeMin *float64 `json:"LockWaitTimeMin,omitnil,omitempty" name:"LockWaitTimeMin"`

	// <p>cpu时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuTime *float64 `json:"CpuTime,omitnil,omitempty" name:"CpuTime"`

	// <p>最大io等待时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoWaitTimeMax *float64 `json:"IoWaitTimeMax,omitnil,omitempty" name:"IoWaitTimeMax"`

	// <p>最大锁等待时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LockWaitTimeMax *float64 `json:"LockWaitTimeMax,omitnil,omitempty" name:"LockWaitTimeMax"`

	// <p>最小检查行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckRowsMin *int64 `json:"CheckRowsMin,omitnil,omitempty" name:"CheckRowsMin"`

	// <p>检查行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckRows *int64 `json:"CheckRows,omitnil,omitempty" name:"CheckRows"`

	// <p>最大cpu时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuTimeMax *float64 `json:"CpuTimeMax,omitnil,omitempty" name:"CpuTimeMax"`

	// <p>最小io等待时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoWaitTimeMin *float64 `json:"IoWaitTimeMin,omitnil,omitempty" name:"IoWaitTimeMin"`

	// <p>最大执行时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatencyMax *float64 `json:"LatencyMax,omitnil,omitempty" name:"LatencyMax"`

	// <p>io等待时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IoWaitTime *float64 `json:"IoWaitTime,omitnil,omitempty" name:"IoWaitTime"`

	// <p>最大检查行数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CheckRowsMax *int64 `json:"CheckRowsMax,omitnil,omitempty" name:"CheckRowsMax"`

	// <p>最小cpu时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CpuTimeMin *float64 `json:"CpuTimeMin,omitnil,omitempty" name:"CpuTimeMin"`

	// <p>sql详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SqlText *string `json:"SqlText,omitnil,omitempty" name:"SqlText"`

	// <p>锁等待时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LockWaitTime *float64 `json:"LockWaitTime,omitnil,omitempty" name:"LockWaitTime"`

	// <p>最小执行时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LatencyMin *float64 `json:"LatencyMin,omitnil,omitempty" name:"LatencyMin"`

	// <p>执行时间，单位秒</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Latency *float64 `json:"Latency,omitnil,omitempty" name:"Latency"`

	// <p>queryTime 占比，单位%</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryTimeRatio *string `json:"QueryTimeRatio,omitnil,omitempty" name:"QueryTimeRatio"`

	// <p>平均扫描行数</p>
	CheckRowsAvg *int64 `json:"CheckRowsAvg,omitnil,omitempty" name:"CheckRowsAvg"`

	// <p>平均cpu时间</p>
	CpuTimeAvg *float64 `json:"CpuTimeAvg,omitnil,omitempty" name:"CpuTimeAvg"`

	// <p>平均io等待时间</p>
	IoWaitTimeAvg *float64 `json:"IoWaitTimeAvg,omitnil,omitempty" name:"IoWaitTimeAvg"`

	// <p>平均执行时间</p>
	LatencyAvg *float64 `json:"LatencyAvg,omitnil,omitempty" name:"LatencyAvg"`

	// <p>平均锁等待时长</p>
	LockWaitTimeAvg *float64 `json:"LockWaitTimeAvg,omitnil,omitempty" name:"LockWaitTimeAvg"`

	// <p>发送行数</p>
	SentRows *int64 `json:"SentRows,omitnil,omitempty" name:"SentRows"`

	// <p>平均发送行数</p>
	SentRowsAvg *int64 `json:"SentRowsAvg,omitnil,omitempty" name:"SentRowsAvg"`

	// <p>平均影响行数</p>
	AffectRowsAvg *int64 `json:"AffectRowsAvg,omitnil,omitempty" name:"AffectRowsAvg"`
}

// Predefined struct for user
type UpdateAgentSwitchRequestParams struct {
	// Agent标识。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// 停止或重连Agent，支持值包括："on" - 重连Agent， "off" - 停止Agent。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 服务产品类型，仅支持 "dbbrain-mysql" - 自建MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type UpdateAgentSwitchRequest struct {
	*tchttp.BaseRequest
	
	// Agent标识。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	AgentId *string `json:"AgentId,omitnil,omitempty" name:"AgentId"`

	// 停止或重连Agent，支持值包括："on" - 重连Agent， "off" - 停止Agent。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 服务产品类型，仅支持 "dbbrain-mysql" - 自建MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *UpdateAgentSwitchRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateAgentSwitchRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AgentId")
	delete(f, "Switch")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateAgentSwitchRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateAgentSwitchResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateAgentSwitchResponse struct {
	*tchttp.BaseResponse
	Response *UpdateAgentSwitchResponseParams `json:"Response"`
}

func (r *UpdateAgentSwitchResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateAgentSwitchResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDatabaseAutonomyStatusRequestParams struct {
	// <p>实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型。取值：mongodb（云数据库 MongoDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>自治功能类型。取值：AutoIndexAdvice（索引推荐）。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>开关状态。取值：0（关闭）、1（开启）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type UpdateDatabaseAutonomyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务产品类型。取值：mongodb（云数据库 MongoDB）。</p>
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>自治功能类型。取值：AutoIndexAdvice（索引推荐）。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>开关状态。取值：0（关闭）、1（开启）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *UpdateDatabaseAutonomyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDatabaseAutonomyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Product")
	delete(f, "Type")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDatabaseAutonomyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDatabaseAutonomyStatusResponseParams struct {
	// <p>操作结果状态。取值：1（操作成功）。</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDatabaseAutonomyStatusResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDatabaseAutonomyStatusResponseParams `json:"Response"`
}

func (r *UpdateDatabaseAutonomyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDatabaseAutonomyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateMonitorSwitchRequestParams struct {
	// 停止或重连Agent实例，支持值包括："on" - 重连实例， "off" - 停止实例。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，仅支持 "dbbrain-mysql" - 自建MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type UpdateMonitorSwitchRequest struct {
	*tchttp.BaseRequest
	
	// 停止或重连Agent实例，支持值包括："on" - 重连实例， "off" - 停止实例。
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务产品类型，仅支持 "dbbrain-mysql" - 自建MySQL。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *UpdateMonitorSwitchRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateMonitorSwitchRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Switch")
	delete(f, "InstanceId")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateMonitorSwitchRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateMonitorSwitchResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateMonitorSwitchResponse struct {
	*tchttp.BaseResponse
	Response *UpdateMonitorSwitchResponseParams `json:"Response"`
}

func (r *UpdateMonitorSwitchResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateMonitorSwitchResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UserProfile struct {
	// 配置的id。
	ProfileId *string `json:"ProfileId,omitnil,omitempty" name:"ProfileId"`

	// 配置类型，支持值包括："dbScan_mail_configuration" - 数据库巡检邮件配置，"scheduler_mail_configuration" - 定期生成邮件配置。
	ProfileType *string `json:"ProfileType,omitnil,omitempty" name:"ProfileType"`

	// 配置级别，支持值包括："User" - 用户级别，"Instance" - 实例级别，其中数据库巡检邮件配置为用户级别，定期生成邮件配置为实例级别。
	ProfileLevel *string `json:"ProfileLevel,omitnil,omitempty" name:"ProfileLevel"`

	// 配置名称。
	ProfileName *string `json:"ProfileName,omitnil,omitempty" name:"ProfileName"`

	// 配置详情。
	ProfileInfo *ProfileInfo `json:"ProfileInfo,omitnil,omitempty" name:"ProfileInfo"`
}

// Predefined struct for user
type VerifyUserAccountRequestParams struct {
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库账号名。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 数据库账号密码。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

type VerifyUserAccountRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID。可通过 [DescribeDiagDBInstances](https://cloud.tencent.com/document/api/1130/57798) 接口获取。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 数据库账号名。
	User *string `json:"User,omitnil,omitempty" name:"User"`

	// 数据库账号密码。
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 服务产品类型，支持值："mysql" - 云数据库 MySQL；"cynosdb" - 云数据库 TDSQL-C for MySQL，默认为"mysql"。
	Product *string `json:"Product,omitnil,omitempty" name:"Product"`
}

func (r *VerifyUserAccountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyUserAccountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "User")
	delete(f, "Password")
	delete(f, "Product")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "VerifyUserAccountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type VerifyUserAccountResponseParams struct {
	// 会话token，有效期为5分钟。
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type VerifyUserAccountResponse struct {
	*tchttp.BaseResponse
	Response *VerifyUserAccountResponseParams `json:"Response"`
}

func (r *VerifyUserAccountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *VerifyUserAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type WaiterItem struct {
	// <p>该边持有或申请的锁模式。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>并行执行子线程 ID。0 表示主线程；大于 0 表示并行计划的 worker。SessionId + ExecutionContextId 组合可唯一区分并行执行下的 worker。</p>
	ExecutionContextId *int64 `json:"ExecutionContextId,omitnil,omitempty" name:"ExecutionContextId"`

	// <p>进程内部指针，对应 Transactions[].Processes[].ProcessId。</p>
	ProcessId *string `json:"ProcessId,omitnil,omitempty" name:"ProcessId"`

	// <p>该边对应进程的 SPID，便于前端直接展示无需回查。</p>
	SessionId *int64 `json:"SessionId,omitnil,omitempty" name:"SessionId"`

	// <p>仅 Waiters 边有值。常见值：wait（普通等待）/ convert（锁转换，如从 S 升级到 X）。owner 边无此字段。</p>
	RequestType *string `json:"RequestType,omitnil,omitempty" name:"RequestType"`
}