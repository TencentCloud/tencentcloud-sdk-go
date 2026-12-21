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

package v20180125

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// 当前实例未购买api安全套餐
	AUTHFAILURE_ERRCODENOPURCHASED = "AuthFailure.ErrCodeNoPurchased"

	// DryRun 操作，代表请求将会是成功的，只是多传了 DryRun 参数。
	DRYRUNOPERATION = "DryRunOperation"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// CKafka内部错误。
	FAILEDOPERATION_CKAFKAINTERNALERROR = "FailedOperation.CKafkaInternalError"

	// 调用CLS日志服务API失败
	FAILEDOPERATION_CLSDBOPERATIONFAILED = "FailedOperation.CLSDBOperationFailed"

	// CLS内部错误。
	FAILEDOPERATION_CLSINTERNALERROR = "FailedOperation.CLSInternalError"

	// 日志主题正在清空中
	FAILEDOPERATION_CLSRESOURCESNOTFOUND = "FailedOperation.CLSResourcesNotFound"

	// 证书不存在
	FAILEDOPERATION_CERTIFICATENOTFOUND = "FailedOperation.CertificateNotFound"

	// 操作CH数据库失败
	FAILEDOPERATION_CLICKHOUSEOPERATIONFAILED = "FailedOperation.ClickHouseOperationFailed"

	// 域名校验有误
	FAILEDOPERATION_DOMAINNAMEVERIFICATIONERROR = "FailedOperation.DomainNameVerificationError"

	// FailedOperation.GetlogReachLimit
	FAILEDOPERATION_GETLOGREACHLIMIT = "FailedOperation.GetlogReachLimit"

	// FailedOperation.InvalidContext
	FAILEDOPERATION_INVALIDCONTEXT = "FailedOperation.InvalidContext"

	// 操作Mongo数据库失败
	FAILEDOPERATION_MONGOOPERATIONFAILED = "FailedOperation.MongoOperationFailed"

	// 操作Mysql数据库失败
	FAILEDOPERATION_MYSQLDBOPERATIONFAILED = "FailedOperation.MysqlDBOperationFailed"

	// FailedOperation.QueryError
	FAILEDOPERATION_QUERYERROR = "FailedOperation.QueryError"

	// FailedOperation.ReadQpsLimit
	FAILEDOPERATION_READQPSLIMIT = "FailedOperation.ReadQpsLimit"

	// 操作Redis数据库失败
	FAILEDOPERATION_REDISOPERATIONFAILED = "FailedOperation.RedisOperationFailed"

	// FailedOperation.SearchTimeout
	FAILEDOPERATION_SEARCHTIMEOUT = "FailedOperation.SearchTimeout"

	// FailedOperation.SyntaxError
	FAILEDOPERATION_SYNTAXERROR = "FailedOperation.SyntaxError"

	// FailedOperation.TagQpsLimit
	FAILEDOPERATION_TAGQPSLIMIT = "FailedOperation.TagQpsLimit"

	// 该批量防护规则名称已存在
	FAILEDOPERATION_THEBATCHPROTECTIONRULENAMEALREADYEXISTS = "FailedOperation.TheBatchProtectionRuleNameAlreadyExists"

	// 以下域名已超过规格上限值
	FAILEDOPERATION_THEFOLLOWINGDOMAINSHAVEEXCEEDEDTHEUPPERLIMIT = "FailedOperation.TheFollowingDomainsHaveExceededTheUpperLimit"

	// 以下域名有无效规格上限值
	FAILEDOPERATION_THEFOLLOWINGDOMAINSHAVEINVALIDTHEUPPERLIMIT = "FailedOperation.TheFollowingDomainsHaveInvalidTheUpperLimit"

	// 批量防护规则名称不能为空
	FAILEDOPERATION_THENAMEOFTHEBATCHPROTECTIONRULECANNOTBEEMPTY = "FailedOperation.TheNameOfTheBatchProtectionRuleCannotBeEmpty"

	// 黑白名单添加数超过上限
	FAILEDOPERATION_THENUMBEROFADDEDBLACKANDWHITELISTEXCEEDSTHEUPPERLIMIT = "FailedOperation.TheNumberOfAddedBlackAndWhiteListExceedsTheUpperLimit"

	// 一次性删除数量达到上限
	FAILEDOPERATION_THENUMBEROFONETIMEDELETIONSREACHEDTHEUPPERLIMIT = "FailedOperation.TheNumberOfOneTimeDeletionsReachedTheUpperLimit"

	// 超时
	FAILEDOPERATION_TIMEOUT = "FailedOperation.TimeOut"

	// FailedOperation.TopicClosed
	FAILEDOPERATION_TOPICCLOSED = "FailedOperation.TopicClosed"

	// FailedOperation.TopicCreating
	FAILEDOPERATION_TOPICCREATING = "FailedOperation.TopicCreating"

	// FailedOperation.TopicIsolated
	FAILEDOPERATION_TOPICISOLATED = "FailedOperation.TopicIsolated"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// 异步调用失败
	INTERNALERROR_ASYNCHRONOUSCALLFAILED = "InternalError.AsynchronousCallFailed"

	// DBErr
	INTERNALERROR_DBERR = "InternalError.DBErr"

	// 调用SSL证书接口发生内部错误
	INTERNALERROR_SSLCALLFAILED = "InternalError.SSLCallFailed"

	// InternalError.SearchError
	INTERNALERROR_SEARCHERROR = "InternalError.SearchError"

	// InternalError.SearchFailed
	INTERNALERROR_SEARCHFAILED = "InternalError.SearchFailed"

	// InternalError.ServerBusy
	INTERNALERROR_SERVERBUSY = "InternalError.ServerBusy"

	// 查询资产中心发生内部错误
	INTERNALERROR_SSACALLFAILED = "InternalError.SsaCallFailed"

	// InternalError.Unknown
	INTERNALERROR_UNKNOWN = "InternalError.Unknown"

	// 存在内部错误，请联系我们
	INTERNALERROR_UNKNOWNERR = "InternalError.UnknownErr"

	// 参数错误。
	INVALIDPARAMETER = "InvalidParameter"

	// 命名重复
	INVALIDPARAMETER_BOTNAMEREPEATERR = "InvalidParameter.BotNameRepeatErr"

	// Bot场景不存在
	INVALIDPARAMETER_BOTSCENENOTEXISTERR = "InvalidParameter.BotSceneNotExistErr"

	// 证书和私钥检查不通过
	INVALIDPARAMETER_CERTIFICATECHECKERR = "InvalidParameter.CertificateCheckErr"

	// 证书信息参数错误
	INVALIDPARAMETER_CERTIFICATIONPARAMETERERR = "InvalidParameter.CertificationParameterErr"

	// 域名数量超出限制错误
	INVALIDPARAMETER_DOMAINEXCEEDSLIMITERR = "InvalidParameter.DomainExceedsLimitErr"

	// 域名未备案
	INVALIDPARAMETER_DOMAINNOTRECORD = "InvalidParameter.DomainNotRecord"

	// 证书内容非法。
	INVALIDPARAMETER_INVALIDCERTIFICATE = "InvalidParameter.InvalidCertificate"

	// Content为空
	INVALIDPARAMETER_LLMCONTENTEMPTY = "InvalidParameter.LLMContentEmpty"

	// 内部服务错误
	INVALIDPARAMETER_LLMINTERNALERROR = "InvalidParameter.LLMInternalError"

	// Type非法
	INVALIDPARAMETER_LLMINVALIDTYPE = "InvalidParameter.LLMInvalidType"

	// 大模型调用过程中，serviceid没有配置规则
	INVALIDPARAMETER_LLMNORULES = "InvalidParameter.LLMNoRules"

	// 请求body解析失败
	INVALIDPARAMETER_LLMPARSEFAILED = "InvalidParameter.LLMParseFailed"

	// RequestId为空
	INVALIDPARAMETER_LLMREQUESTIDEMPTY = "InvalidParameter.LLMRequestIdEmpty"

	// ServiceId为空
	INVALIDPARAMETER_LLMSERVICEIDEMPTY = "InvalidParameter.LLMServiceIdEmpty"

	// 大模型服务未开启开关
	INVALIDPARAMETER_LLMSWITCHOFF = "InvalidParameter.LLMSwitchOff"

	// 逻辑错误：SQL检索语句中的逻辑错误也可能导致错误。例如，使用错误的运算符、使用错误的条件等
	INVALIDPARAMETER_LOGICERR = "InvalidParameter.LogicErr"

	// 端口信息参数错误
	INVALIDPARAMETER_PORTPARAMETERERR = "InvalidParameter.PortParameterErr"

	// 防护域名参数错误
	INVALIDPARAMETER_PROTECTIONDOMAINPARAMETERERR = "InvalidParameter.ProtectionDomainParameterErr"

	// 根据ID查询证书失败。
	INVALIDPARAMETER_QUERYCERTBYSSLIDFAILED = "InvalidParameter.QueryCertBySSLIDFailed"

	// 语法错误：逻辑表达式语法解析出错
	INVALIDPARAMETER_QUERYSTRINGSYNTAXERR = "InvalidParameter.QueryStringSyntaxErr"

	// 语法错误：SQL检索语句必须遵循特定的语法规则，如果语法错误，就会导致SQL语句无法执行。例如，缺少关键字、拼写错误、缺少分号等。
	INVALIDPARAMETER_SQLSYNTAXERR = "InvalidParameter.SQLSyntaxErr"

	// API Key 已被禁用
	INVALIDPARAMETER_SKILLSCANAPIKEYDISABLED = "InvalidParameter.SkillScanApiKeyDisabled"

	// 创建扫描任务失败（服务内部错误）
	INVALIDPARAMETER_SKILLSCANCREATESCANFAILED = "InvalidParameter.SkillScanCreateScanFailed"

	// InvalidParameter.SkillScanDownloadFailed
	INVALIDPARAMETER_SKILLSCANDOWNLOADFAILED = "InvalidParameter.SkillScanDownloadFailed"

	// InvalidParameter.SkillScanFileTooLarge
	INVALIDPARAMETER_SKILLSCANFILETOOLARGE = "InvalidParameter.SkillScanFileTooLarge"

	// FileData 不是有效的 Base64 编码
	INVALIDPARAMETER_SKILLSCANINVALIDBASE64 = "InvalidParameter.SkillScanInvalidBase64"

	// 文件不是有效的 ZIP 格式
	INVALIDPARAMETER_SKILLSCANINVALIDFILEFORMAT = "InvalidParameter.SkillScanInvalidFileFormat"

	// InvalidParameter.SkillScanInvalidFileUrl
	INVALIDPARAMETER_SKILLSCANINVALIDFILEURL = "InvalidParameter.SkillScanInvalidFileUrl"

	// 参数校验失败（如 content_hash 格式不合法、缺少必填字段）
	INVALIDPARAMETER_SKILLSCANINVALIDPARAM = "InvalidParameter.SkillScanInvalidParam"

	// 请求格式错误（如 Content-Type 不正确、JSON 解析失败）
	INVALIDPARAMETER_SKILLSCANINVALIDREQUEST = "InvalidParameter.SkillScanInvalidRequest"

	// 未检测到上传文件
	INVALIDPARAMETER_SKILLSCANNOFILES = "InvalidParameter.SkillScanNoFiles"

	// InvalidParameter.SkillScanParamConflict
	INVALIDPARAMETER_SKILLSCANPARAMCONFLICT = "InvalidParameter.SkillScanParamConflict"

	// 查询失败（服务内部错误）
	INVALIDPARAMETER_SKILLSCANQUERYFAILED = "InvalidParameter.SkillScanQueryFailed"

	// 请求频率超出限制
	INVALIDPARAMETER_SKILLSCANRATELIMITEXCEEDED = "InvalidParameter.SkillScanRateLimitExceeded"

	// ServiceId 为空
	INVALIDPARAMETER_SKILLSCANSERVICEIDEMPTY = "InvalidParameter.SkillScanServiceIdEmpty"

	// 防护开关未开启
	INVALIDPARAMETER_SKILLSCANSWITCHOFF = "InvalidParameter.SkillScanSwitchOff"

	// 触发检测任务失败（服务内部错误）
	INVALIDPARAMETER_SKILLSCANTRIGGERFAILED = "InvalidParameter.SkillScanTriggerFailed"

	// API Key 缺失或无效
	INVALIDPARAMETER_SKILLSCANUNAUTHORIZED = "InvalidParameter.SkillScanUnauthorized"

	// 当前实例版本不支持开启TLS自定义，请升级到高级版及以上
	INVALIDPARAMETER_SUPPORTTLSCONFFAILED = "InvalidParameter.SupportTLSConfFailed"

	// TLS或加密套件参数错误
	INVALIDPARAMETER_TLSPARAMETERERR = "InvalidParameter.TLSParameterErr"

	// 数据类型错误：SQL检索语句中的数据类型必须与数据库中的数据类型匹配，否则会导致错误。例如，将字符串与整数进行比较、将日期格式不正确等。
	INVALIDPARAMETER_TYPEMISMATCH = "InvalidParameter.TypeMismatch"

	// 越权参数错误
	INVALIDPARAMETER_UNAUTHORIZEDOPERATIONPARAMETERERR = "InvalidParameter.UnauthorizedOperationParameterErr"

	// UnknownAction
	INVALIDPARAMETER_UNKNOWNACTION = "InvalidParameter.UnknownAction"

	// InvalidParameter.UploadMaxSizeErr
	INVALIDPARAMETER_UPLOADMAXSIZEERR = "InvalidParameter.UploadMaxSizeErr"

	// InvalidParameter.UpstreamIpsErr
	INVALIDPARAMETER_UPSTREAMIPSERR = "InvalidParameter.UpstreamIpsErr"

	// 回源信息参数错误
	INVALIDPARAMETER_UPSTREAMPARAMETERERR = "InvalidParameter.UpstreamParameterErr"

	// InvalidParameter.UpstreamPolicyErr
	INVALIDPARAMETER_UPSTREAMPOLICYERR = "InvalidParameter.UpstreamPolicyErr"

	// XFF重置参数错误
	INVALIDPARAMETER_XFFRESETPARAMETERERR = "InvalidParameter.XFFResetParameterErr"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 自定义规则CEL逻辑表达式长度超过10240字符
	INVALIDPARAMETERVALUE_CELLENGTHEXCEEDLIMIT = "InvalidParameterValue.CELLengthExceedLimit"

	// 自定义规则CEL逻辑表达式语法错误
	INVALIDPARAMETERVALUE_CELSYNTAXERR = "InvalidParameterValue.CELSyntaxErr"

	// InvalidParameterValue.CustomHeaderKeyForbidden
	INVALIDPARAMETERVALUE_CUSTOMHEADERKEYFORBIDDEN = "InvalidParameterValue.CustomHeaderKeyForbidden"

	// InvalidRequest
	INVALIDPARAMETERVALUE_INVALIDREQUEST = "InvalidParameterValue.InvalidRequest"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// 当前域名下的内容规则数量已达上限
	LIMITEXCEEDED_CONTENTRULEERR = "LimitExceeded.ContentRuleErr"

	// LimitExceeded.Export
	LIMITEXCEEDED_EXPORT = "LimitExceeded.Export"

	// 当前域名下的算力消耗规则数量已达上限
	LIMITEXCEEDED_LIMITRULEERR = "LimitExceeded.LimitRuleErr"

	// LimitExceeded.LogSearch
	LIMITEXCEEDED_LOGSEARCH = "LimitExceeded.LogSearch"

	// LimitExceeded.SearchResources
	LIMITEXCEEDED_SEARCHRESOURCES = "LimitExceeded.SearchResources"

	// LimitExceeded.SearchResultTooLarge
	LIMITEXCEEDED_SEARCHRESULTTOOLARGE = "LimitExceeded.SearchResultTooLarge"

	// SpecificationErr
	LIMITEXCEEDED_SPECIFICATIONERR = "LimitExceeded.SpecificationErr"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// OperationDenied.ACLFailed
	OPERATIONDENIED_ACLFAILED = "OperationDenied.ACLFailed"

	// 账户已销毁
	OPERATIONDENIED_ACCOUNTDESTROY = "OperationDenied.AccountDestroy"

	// 账户欠费
	OPERATIONDENIED_ACCOUNTISOLATE = "OperationDenied.AccountIsolate"

	// 账户不存在
	OPERATIONDENIED_ACCOUNTNOTEXISTS = "OperationDenied.AccountNotExists"

	// OperationDenied.AnalysisSwitchClose
	OPERATIONDENIED_ANALYSISSWITCHCLOSE = "OperationDenied.AnalysisSwitchClose"

	// OperationDenied.NewSyntaxNotSupported
	OPERATIONDENIED_NEWSYNTAXNOTSUPPORTED = "OperationDenied.NewSyntaxNotSupported"

	// OperationDenied.OperationNotSupportInSearchLow
	OPERATIONDENIED_OPERATIONNOTSUPPORTINSEARCHLOW = "OperationDenied.OperationNotSupportInSearchLow"

	// 请求的次数超过了频率限制。
	REQUESTLIMITEXCEEDED = "RequestLimitExceeded"

	// 资源被占用。
	RESOURCEINUSE = "ResourceInUse"

	// EmptyErr
	RESOURCEINUSE_EMPTYERR = "ResourceInUse.EmptyErr"

	// 资源不足。
	RESOURCEINSUFFICIENT = "ResourceInsufficient"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// 导出任务不存在
	RESOURCENOTFOUND_EXPORTNOTEXIST = "ResourceNotFound.ExportNotExist"

	// ResourceNotFound.LogsetNotExist
	RESOURCENOTFOUND_LOGSETNOTEXIST = "ResourceNotFound.LogsetNotExist"

	// ResourceNotFound.NotFound
	RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"

	// ResourceNotFound.TopicNotExist
	RESOURCENOTFOUND_TOPICNOTEXIST = "ResourceNotFound.TopicNotExist"

	// 资源不可用。
	RESOURCEUNAVAILABLE = "ResourceUnavailable"

	// IPV6网络正在分配，请耐心等待
	RESOURCEUNAVAILABLE_DOMAINIPV6INCONFIGERR = "ResourceUnavailable.DomainIpv6InConfigErr"

	// SSL证书ID关联的证书内容错误
	RESOURCEUNAVAILABLE_SSLCERTIFICATEERR = "ResourceUnavailable.SSLCertificateErr"

	// 资源售罄。
	RESOURCESSOLDOUT = "ResourcesSoldOut"

	// 未授权操作。
	UNAUTHORIZEDOPERATION = "UnauthorizedOperation"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"

	// 操作不支持。
	UNSUPPORTEDOPERATION = "UnsupportedOperation"

	// Bot套餐未购买
	UNSUPPORTEDOPERATION_BOTSERVICENOTSUBSCRIBEERR = "UnsupportedOperation.BotServiceNotSubscribeErr"

	// InvalidRequest
	UNSUPPORTEDOPERATION_INVALIDREQUEST = "UnsupportedOperation.InvalidRequest"

	// 不支持的操作，会话配置在被引用
	UNSUPPORTEDOPERATION_SESSIONINUSED = "UnsupportedOperation.SessionInUsed"
)
