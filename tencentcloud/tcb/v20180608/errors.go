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

package v20180608

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// 鉴权失败，请在权限模块设置合理权限。
	AUTHFAILURE_DATASOURCEOPERATIONAUTHFAILURE = "AuthFailure.DataSourceOperationAuthFailure"

	// 您没有查看该资源的权限。
	AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// 账户余额不足。
	FAILEDOPERATION_ACCOUNTINSUFFICIENT = "FailedOperation.AccountInsufficient"

	// AllocateId 对应环境已释放，不可再次使用
	FAILEDOPERATION_ALLOCATEIDRELEASED = "FailedOperation.AllocateIdReleased"

	// 套餐功能权限校验调用失败
	FAILEDOPERATION_CHECKFEATUREPERMISSION = "FailedOperation.CheckFeaturePermission"

	// FailedOperation.CreateTable
	FAILEDOPERATION_CREATETABLE = "FailedOperation.CreateTable"

	// 数据不存在
	FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"

	// 数据库建立链接失败。
	FAILEDOPERATION_DATABASECONNECTERROR = "FailedOperation.DatabaseConnectError"

	// 执行SQL出错。
	FAILEDOPERATION_DATABASEEXECSQLERROR = "FailedOperation.DatabaseExecSqlError"

	// 数据库元信息异常。
	FAILEDOPERATION_DATABASESCHEMAERROR = "FailedOperation.DatabaseSchemaError"

	// 数据库sql解析异常
	FAILEDOPERATION_DATABASESQLSYNTAXERROR = "FailedOperation.DatabaseSqlSyntaxError"

	// 读取/解密 WOA AuthToken 失败
	FAILEDOPERATION_DECRYPTAUTHTOKEN = "FailedOperation.DecryptAuthToken"

	// 函数不在可删除的稳态
	FAILEDOPERATION_DELETEFUNCTION = "FailedOperation.DeleteFunction"

	// 开通 PG Document 插件时，实例缺少依赖的插件
	FAILEDOPERATION_DOCUMENTDEPENDENCYFILESMISSING = "FailedOperation.DocumentDependencyFilesMissing"

	// 开通 PG Document 插件时，实例缺少 pgdoc 或 pgdoc_core 等核心参数
	FAILEDOPERATION_DOCUMENTEXTENSIONFILESMISSING = "FailedOperation.DocumentExtensionFilesMissing"

	// 开通 PG Document 插件时，由于核心插件或依赖插件被黑名单禁用（通常属于安全风险）
	FAILEDOPERATION_DOCUMENTEXTENSIONUNAVAILABLE = "FailedOperation.DocumentExtensionUnavailable"

	// 开通 PG Document 插件时与已有的 Flexdb 数据库能力冲突
	FAILEDOPERATION_DOCUMENTFLEXDBCOEXISTENCE = "FailedOperation.DocumentFlexdbCoexistence"

	// 开通 PG Document 插件时，缺少核心类库
	FAILEDOPERATION_DOCUMENTLIBRARYUNAVAILABLE = "FailedOperation.DocumentLibraryUnavailable"

	// FailedOperation.DuplicatedData
	FAILEDOPERATION_DUPLICATEDDATA = "FailedOperation.DuplicatedData"

	// 数据库链接点为空。
	FAILEDOPERATION_EMPTYDATABASEENDPOINT = "FailedOperation.EmptyDatabaseEndpoint"

	// FailedOperation.FlexdbResourceOverdue
	FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"

	// 函数在部署中,无法做此操作。
	FAILEDOPERATION_FUNCTIONSTATUSERROR = "FailedOperation.FunctionStatusError"

	// Instance status does not match the required status for this operation.
	FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"

	// 无效上下文
	FAILEDOPERATION_INVALIDCONTEXT = "FailedOperation.InvalidContext"

	// FailedOperation.ListTable
	FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"

	// 命名空间已存在，请勿重复创建。
	FAILEDOPERATION_NAMESPACE = "FailedOperation.Namespace"

	// 网络异常
	FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"

	// 操作冲突。
	FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"

	// 操作超时
	FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"

	// Failed to connect to PostgreSQL instance.
	FAILEDOPERATION_PGCONNECTERROR = "FailedOperation.PGConnectError"

	// Execute SQL error.
	FAILEDOPERATION_PGEXECUTESQLERROR = "FailedOperation.PGExecuteSqlError"

	// 返回结果超出限制
	FAILEDOPERATION_PGRESULTTOOLARGE = "FailedOperation.PGResultTooLarge"

	// 套餐包不支持
	FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"

	// 操作失败，后台依赖平台错误。
	FAILEDOPERATION_PLATFORMERROR = "FailedOperation.PlatformError"

	// 查询访问来源控制配置失败
	FAILEDOPERATION_QUERYACCESSCONTROL = "FailedOperation.QueryAccessControl"

	// 查询异常
	FAILEDOPERATION_QUERYERROR = "FailedOperation.QueryError"

	// 查询 VPC 信息失败(地域/账号信息/vpcoss 异常)
	FAILEDOPERATION_QUERYVPC = "FailedOperation.QueryVPC"

	// 保存 WOA AuthToken 失败(含加密失败)
	FAILEDOPERATION_SAVEAUTHTOKEN = "FailedOperation.SaveAuthToken"

	// 保存 VPC 白名单失败
	FAILEDOPERATION_SAVEVPCWHITELIST = "FailedOperation.SaveVPCWhiteList"

	// 查询语句解析错误
	FAILEDOPERATION_SYNTAXERROR = "FailedOperation.SyntaxError"

	// Instance is resuming, please try connecting again.
	FAILEDOPERATION_TDSQLPAUSED = "FailedOperation.TdsqlPaused"

	// 请求第三方服务，第三方服务返回报错信息
	FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"

	// FailedOperation.Timeout
	FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"

	// Topic隔离
	FAILEDOPERATION_TOPICISOLATED = "FailedOperation.TopicIsolated"

	// 更新数据失败
	FAILEDOPERATION_UPDATE = "FailedOperation.Update"

	// 更新访问来源控制开关失败
	FAILEDOPERATION_UPDATEACCESSCONTROL = "FailedOperation.UpdateAccessControl"

	// 当前函数状态无法更新代码，请在状态为正常时更新。
	FAILEDOPERATION_UPDATEFUNCTIONCODE = "FailedOperation.UpdateFunctionCode"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// 数据库错误。
	INTERNALERROR_DATABASE = "InternalError.Database"

	// 云函数错误。
	INTERNALERROR_FUNCTION = "InternalError.Function"

	// 系统内部异常。
	INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"

	// 系统失败。
	INTERNALERROR_SYSTEMFAIL = "InternalError.SystemFail"

	// 服务超时。
	INTERNALERROR_TIMEOUT = "InternalError.Timeout"

	// 参数格式或类型错误，如 Uin、EnvId、Domain 缺失或非法。
	INVALIDPARAMETER = "InvalidParameter"

	// 来源配置不合法：Sources 为空/超限、SourceType 非法或重复、Action 非法
	INVALIDPARAMETER_ACCESSSOURCE = "InvalidParameter.AccessSource"

	// 接口名非法。
	INVALIDPARAMETER_ACTION = "InvalidParameter.Action"

	// WOA 鉴权配置不合法：WOAAuth 非法、强制鉴权缺少 AuthToken、AuthToken 超长
	INVALIDPARAMETER_AUTHTOKEN = "InvalidParameter.AuthToken"

	// 证书验证失败
	INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"

	// Uin 未配置，不接受其分配请求
	INVALIDPARAMETER_CUSTOMERNOTCONFIGURED = "InvalidParameter.CustomerNotConfigured"

	// InvalidParameter.EmailOrPhoneInvalid
	INVALIDPARAMETER_EMAILORPHONEINVALID = "InvalidParameter.EmailOrPhoneInvalid"

	// 环境ID非法。
	INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"

	// HTTP访问服务没有ICP备案
	INVALIDPARAMETER_HTTPSERVICEDOMAINNOTICP = "InvalidParameter.HTTPServiceDomainNotICP"

	// 域名所有权校验失败
	INVALIDPARAMETER_HTTPSERVICEDOMAINVERIFYFAILED = "InvalidParameter.HTTPServiceDomainVerifyFailed"

	// 请求参数错误。
	INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"

	// 资源标识参数未传
	INVALIDPARAMETER_MISSINGIDENTIFIER = "InvalidParameter.MissingIdentifier"

	// 必填参数缺失
	INVALIDPARAMETER_MISSINGPARAMETER = "InvalidParameter.MissingParameter"

	// InvalidParameter.PasswordNotValid
	INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"

	// 对应资源不存在。
	INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"

	// 非法参数，资源不存在
	INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"

	// 服务不存在。
	INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"

	// InvalidParameter.UserAlreadyExists
	INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"

	// VPC 白名单不合法：Action/UniqVpcId/Region 非法、条数超限、非 vpc 来源携带白名单
	INVALIDPARAMETER_VPCWHITELIST = "InvalidParameter.VPCWhiteList"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 环境变量总大小超出限制（CBF 默认 32 KiB），或环境变量引用的 Secret 条数超出上限（最多 100 条）。
	INVALIDPARAMETERVALUE_ENVIRONMENTEXCEEDEDLIMIT = "InvalidParameterValue.EnvironmentExceededLimit"

	// 不支持修改函数系统环境变量和运行环境变量。
	INVALIDPARAMETERVALUE_ENVIRONMENTSYSTEMPROTECT = "InvalidParameterValue.EnvironmentSystemProtect"

	// InvalidParameterValue.InvalidDoc
	INVALIDPARAMETERVALUE_INVALIDDOC = "InvalidParameterValue.InvalidDoc"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// 并发请求超过配额限制。
	LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"

	// 命名空间超过配额。
	LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"

	// 镜像容器超过配额。
	LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"

	// 函数数量超出最大限制
	LIMITEXCEEDED_FUNCTION = "LimitExceeded.Function"

	// HTTP访问服务域名超过限制
	LIMITEXCEEDED_HTTPSERVICEDOMAIN = "LimitExceeded.HTTPServiceDomain"

	// HTTP访问服务路由超过上限
	LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"

	// InitTimeout达到限制
	LIMITEXCEEDED_INITTIMEOUT = "LimitExceeded.InitTimeout"

	// LimitExceeded.NoValidConnection
	LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"

	// LimitExceeded.OutOfIndexQuota
	LIMITEXCEEDED_OUTOFINDEXQUOTA = "LimitExceeded.OutOfIndexQuota"

	// LimitExceeded.OutOfReadRequestQuota
	LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"

	// 超过响应大小限制
	LIMITEXCEEDED_OUTOFRESULTSIZELIMIT = "LimitExceeded.OutOfResultSizeLimit"

	// LimitExceeded.OutOfTableQuota
	LIMITEXCEEDED_OUTOFTABLEQUOTA = "LimitExceeded.OutOfTableQuota"

	// 请求次数超过配额限制。
	LIMITEXCEEDED_REQUEST = "LimitExceeded.Request"

	// Timeout超出最大限制。
	LIMITEXCEEDED_TIMEOUT = "LimitExceeded.Timeout"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// 缺少必要参数。
	MISSINGPARAMETER_PARAM = "MissingParameter.Param"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// OperationDenied.CustomProviderQuotaExceeded
	OPERATIONDENIED_CUSTOMPROVIDERQUOTAEXCEEDED = "OperationDenied.CustomProviderQuotaExceeded"

	// 免费套餐拒绝此操作
	OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"

	// 当前环境EO域名功能已经冻结，不允许创建EO加速域名，请查看云开发资源点进行充正后再试
	OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"

	// 域名在黑名单中，无法创建
	OPERATIONDENIED_HTTPSERVICEDOMAININBLACKLIST = "OperationDenied.HTTPServiceDomainInBlacklist"

	// 操作失败，http访问服务域名处理中，稍后再试。
	OPERATIONDENIED_HTTPSERVICEDOMAINPROCESSING = "OperationDenied.HTTPServiceDomainProcessing"

	// 非内部账号禁止操作
	OPERATIONDENIED_NONINTERNALACCOUNT = "OperationDenied.NonInternalAccount"

	// 操作被拒绝，资源已存在。
	OPERATIONDENIED_RESOURCEALREADYEXISTS = "OperationDenied.ResourceAlreadyExists"

	// 当前操作被禁止，资源被依赖
	OPERATIONDENIED_RESOURCEDEPENDED = "OperationDenied.ResourceDepended"

	// 操作失败：资源被冻结。
	OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"

	// OperationDenied.SignupDisabled
	OPERATIONDENIED_SIGNUPDISABLED = "OperationDenied.SignupDisabled"

	// 资源被占用。
	RESOURCEINUSE = "ResourceInUse"

	// 云存储目前后后台任务正在执行，请稍后再重试。
	RESOURCEINUSE_FSACLJOBUNDONE = "ResourceInUse.FsACLJobUnDone"

	// 函数已存在。
	RESOURCEINUSE_FUNCTION = "ResourceInUse.Function"

	// FunctionName已存在。
	RESOURCEINUSE_FUNCTIONNAME = "ResourceInUse.FunctionName"

	// HTTP访问服务域名已经存在
	RESOURCEINUSE_HTTPSERVICEDOMAIN = "ResourceInUse.HTTPServiceDomain"

	// HTTP访问服务路由已存在
	RESOURCEINUSE_HTTPSERVICEROUTE = "ResourceInUse.HTTPServiceRoute"

	// ResourceInUse.IndexCreating
	RESOURCEINUSE_INDEXCREATING = "ResourceInUse.IndexCreating"

	// 环境下日志资源已存在，无需重新开通日志资源
	RESOURCEINUSE_LOGEXIST = "ResourceInUse.LogExist"

	// 当前环境已有开通中的静态托管，暂时无法开通。
	RESOURCEINUSE_STATICSTORE = "ResourceInUse.StaticStore"

	// 资源不足。
	RESOURCEINSUFFICIENT = "ResourceInsufficient"

	// 该客户池子暂无空闲，需要稍后重试
	RESOURCEINSUFFICIENT_ENVPOOLEMPTY = "ResourceInsufficient.EnvPoolEmpty"

	// 所选私有网络（VPC）下 HAVIP 配额不足，请释放未使用的 HAVIP 或提交工单联系网络团队提升配额。
	RESOURCEINSUFFICIENT_HAVIPQUOTA = "ResourceInsufficient.HAVIPQuota"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// 连接器未找到,请创建连接器或检查连接器参数是否正确
	RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"

	// ResourceNotFound.CustomProviderNotExists
	RESOURCENOTFOUND_CUSTOMPROVIDERNOTEXISTS = "ResourceNotFound.CustomProviderNotExists"

	// 环境不存在，未找到记录
	RESOURCENOTFOUND_ENVNOTEXIST = "ResourceNotFound.EnvNotExist"

	// 函数不存在。
	RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"

	// HTTP访问服务域名不存在
	RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"

	// http访问服务资源不存在
	RESOURCENOTFOUND_HTTPSERVICERESOURCE = "ResourceNotFound.HTTPServiceResource"

	// 数据库实例不存在。
	RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"

	// Namespace不存在。
	RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"

	// ResourceNotFound.ResourceNotExist
	RESOURCENOTFOUND_RESOURCENOTEXIST = "ResourceNotFound.ResourceNotExist"

	// Database role not found.
	RESOURCENOTFOUND_ROLENOTFOUND = "ResourceNotFound.RoleNotFound"

	// 数据库Schema名不存在
	RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"

	// 请求的云托管服务未找到
	RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"

	// 表未找到,请创建表或检查表名参数是否正确
	RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"

	// 表不存在。
	RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"

	// 未找到指定任务。
	RESOURCENOTFOUND_TASKNOTFOUND = "ResourceNotFound.TaskNotFound"

	// 主题不存在
	RESOURCENOTFOUND_TOPICNOTEXIST = "ResourceNotFound.TopicNotExist"

	// 用户不存在
	RESOURCENOTFOUND_USERNOTEXIST = "ResourceNotFound.UserNotExist"

	// 用户不存在。
	RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"

	// VPC 在指定地域下不存在
	RESOURCENOTFOUND_VPC = "ResourceNotFound.VPC"

	// 请求参数中的云托管版本未找到
	RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"

	// 资源不可用。
	RESOURCEUNAVAILABLE = "ResourceUnavailable"

	// 索引对应的字段已经存在
	RESOURCEUNAVAILABLE_INDEXOPTIONSCONFLICT = "ResourceUnavailable.IndexOptionsConflict"

	// 当前发票余额不足，无法退费。
	RESOURCEUNAVAILABLE_INVOICEAMOUNTLACK = "ResourceUnavailable.InvoiceAmountLack"

	// MongoDB集群已隔离,由于集群已被隔离写入被禁止,请跳转MongoDB控制台查看详情
	RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"

	// 资源被封禁
	RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"

	// ResourceUnavailable.ResourceExist
	RESOURCEUNAVAILABLE_RESOURCEEXIST = "ResourceUnavailable.ResourceExist"

	// 资源已到期
	RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"

	// 资源已冻结
	RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"

	// 资源已隔离
	RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"

	// 资源过期。
	RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"

	// 资源售罄。
	RESOURCESSOLDOUT = "ResourcesSoldOut"

	// 未授权操作。
	UNAUTHORIZEDOPERATION = "UnauthorizedOperation"

	// VPC 不属于当前账号
	UNAUTHORIZEDOPERATION_VPCNOTOWNED = "UnauthorizedOperation.VPCNotOwned"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"

	// 操作不支持。
	UNSUPPORTEDOPERATION = "UnsupportedOperation"

	// 表数量超过限制。
	UNSUPPORTEDOPERATION_TOOMANYTABLES = "UnsupportedOperation.TooManyTables"

	// 更新函数代码失败。
	UNSUPPORTEDOPERATION_UPDATEFUNCTIONCODE = "UnsupportedOperation.UpdateFunctionCode"
)
