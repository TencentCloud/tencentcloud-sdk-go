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

package v20260715

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// 请求头无效或缺失。
	AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"

	// JWT Token 无效或已过期。
	AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// AutoML 工作流创建或启动失败，实验未创建成功。常见原因：资源组无效或不可用、训练数据配置错误、工作流创建或启动失败。
	FAILEDOPERATION_AUTOMLWORKFLOWSTARTERROR = "FailedOperation.AutoMlWorkflowStartError"

	// 调用 <serviceName> 服务的接口 <apiName> 失败：<message>。
	FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"

	// CommonUnknown
	FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"

	// 创建工作流失败
	FAILEDOPERATION_CREATEWORKFLOWFAILED = "FailedOperation.CreateWorkflowFailed"

	// DimensionBindingReadModeConflict
	FAILEDOPERATION_DIMENSIONBINDINGREADMODECONFLICT = "FailedOperation.DimensionBindingReadModeConflict"

	// 维度存在依赖指标，无法删除
	FAILEDOPERATION_DIMENSIONDEPENDENCYERROR = "FailedOperation.DimensionDependencyError"

	// 维度被实体引用，无法删除
	FAILEDOPERATION_DIMENSIONINUSEBYENTITY = "FailedOperation.DimensionInUseByEntity"

	// 维度不存在
	FAILEDOPERATION_DIMENSIONNOTFOUND = "FailedOperation.DimensionNotFound"

	// 该数据源连接已关联分析版 catalog，同一工作空间下每个 Connection 只能创建一个分析版 Catalog
	FAILEDOPERATION_DUPLICATEANACATALOG = "FailedOperation.DuplicateAnaCatalog"

	// 该数据源的默认数据目录（{0}）已存在
	FAILEDOPERATION_DUPLICATEDEFAULTANACATALOG = "FailedOperation.DuplicateDefaultAnaCatalog"

	// 存在活跃的工作流运行，无法操作
	FAILEDOPERATION_EXISTWORKFLOWEXECUTIONS = "FailedOperation.ExistWorkflowExecutions"

	// 标签数量已达到最大允许限制
	FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"

	// 标签名称已存在，同工作空间下已存在同名标签
	FAILEDOPERATION_LABELNAMEDUPLICATE = "FailedOperation.LabelNameDuplicate"

	// 指标被实体引用，无法删除
	FAILEDOPERATION_METRICINUSEBYENTITYDELETE = "FailedOperation.MetricInUseByEntityDelete"

	// Mlflow 操作失败，可能由网络异常、权限不足或请求参数不匹配等原因导致。
	FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"

	// 无需操作的工作流运行
	FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"

	// OntologyDomainUnknown
	FAILEDOPERATION_ONTOLOGYDOMAINUNKNOWN = "FailedOperation.OntologyDomainUnknown"

	// 重跑工作流失败
	FAILEDOPERATION_RERUNWORKFLOWFAIL = "FailedOperation.RerunWorkflowFail"

	// 运行工作流失败
	FAILEDOPERATION_RUNWORKFLOWFAIL = "FailedOperation.RunWorkflowFail"

	// 运行工作流返回的执行ID为空
	FAILEDOPERATION_RUNWORKFLOWFAILEXECUTIONIDEMPTY = "FailedOperation.RunWorkflowFailExecutionIdEmpty"

	// 已发布模型不允许删除,请先下线
	FAILEDOPERATION_SEMANTICMODELPUBLISHEDCANNOTDELETE = "FailedOperation.SemanticModelPublishedCannotDelete"

	// 服务内部错误
	FAILEDOPERATION_SERVICEERROR = "FailedOperation.ServiceError"

	// 腾讯云SDK请求报错
	FAILEDOPERATION_TENCENTCLOUDSDKERROR = "FailedOperation.TencentCloudSDKError"

	// 更新工作流失败
	FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"

	// 该工作流为通过bundle包部署的内容，请勿编辑此工作流
	FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"

	// 工作流数量超过10000上限
	FAILEDOPERATION_WORKFLOWCOUNTLIMIT = "FailedOperation.WorkflowCountLimit"

	// 获取工作流名称分布式锁失败
	FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"

	// 工作流运行记录已被删除
	FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"

	// 无操作权限
	FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"

	// YamlConfigCreateFailed
	FAILEDOPERATION_YAMLCONFIGCREATEFAILED = "FailedOperation.YamlConfigCreateFailed"

	// YamlConfigDeleteFailed
	FAILEDOPERATION_YAMLCONFIGDELETEFAILED = "FailedOperation.YamlConfigDeleteFailed"

	// YamlConfigDependencyError
	FAILEDOPERATION_YAMLCONFIGDEPENDENCYERROR = "FailedOperation.YamlConfigDependencyError"

	// YamlConfigEntityCreateFailed
	FAILEDOPERATION_YAMLCONFIGENTITYCREATEFAILED = "FailedOperation.YamlConfigEntityCreateFailed"

	// YamlConfigEntityUpdateFailed
	FAILEDOPERATION_YAMLCONFIGENTITYUPDATEFAILED = "FailedOperation.YamlConfigEntityUpdateFailed"

	// YamlConfigInternalError
	FAILEDOPERATION_YAMLCONFIGINTERNALERROR = "FailedOperation.YamlConfigInternalError"

	// YamlConfigInvalid
	FAILEDOPERATION_YAMLCONFIGINVALID = "FailedOperation.YamlConfigInvalid"

	// YamlConfigLimitExceeded
	FAILEDOPERATION_YAMLCONFIGLIMITEXCEEDED = "FailedOperation.YamlConfigLimitExceeded"

	// YamlConfigNotFound
	FAILEDOPERATION_YAMLCONFIGNOTFOUND = "FailedOperation.YamlConfigNotFound"

	// YamlConfigNotSupported
	FAILEDOPERATION_YAMLCONFIGNOTSUPPORTED = "FailedOperation.YamlConfigNotSupported"

	// YamlConfigParseFailed
	FAILEDOPERATION_YAMLCONFIGPARSEFAILED = "FailedOperation.YamlConfigParseFailed"

	// YamlConfigUnknown
	FAILEDOPERATION_YAMLCONFIGUNKNOWN = "FailedOperation.YamlConfigUnknown"

	// YamlConfigUpdateFailed
	FAILEDOPERATION_YAMLCONFIGUPDATEFAILED = "FailedOperation.YamlConfigUpdateFailed"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// 业务逻辑错误
	INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"

	// 操作失败
	INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"

	// 接口繁忙，请稍后重试
	INTERNALERROR_INTERFACECALLERROR = "InternalError.InterfaceCallError"

	// 参数不合法
	INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"

	// Mlflow 服务内部错误。
	INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"

	// 当前工作空间的 Mlflow 环境初始化中或初始化失败。
	INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"

	// 当前账号无权限操作该资源：不在工作空间内，或缺少该资源的查看/运行/删除权限
	INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"

	// 资源不存在或不可见：ID 不存在、不属于当前工作空间或已删除；TaskRunId 传入非执行层 JobId（如调度实例 WorkflowTaskRunId）时返回其 JobNotFound 子码
	INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"

	// 内部未知错误，系统发生无法预期的异常。
	INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"

	// 参数错误。
	INVALIDPARAMETER = "InvalidParameter"

	// CommonInvalidArgument
	INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"

	// DimensionDuplicate
	INVALIDPARAMETER_DIMENSIONDUPLICATE = "InvalidParameter.DimensionDuplicate"

	// DimensionListEmpty
	INVALIDPARAMETER_DIMENSIONLISTEMPTY = "InvalidParameter.DimensionListEmpty"

	// DimensionNotFound
	INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"

	// DimensionPrimaryBindingRequireExplicit
	INVALIDPARAMETER_DIMENSIONPRIMARYBINDINGREQUIREEXPLICIT = "InvalidParameter.DimensionPrimaryBindingRequireExplicit"

	// DimensionSingleSourceLegacyFormat
	INVALIDPARAMETER_DIMENSIONSINGLESOURCELEGACYFORMAT = "InvalidParameter.DimensionSingleSourceLegacyFormat"

	// 实验类型无效
	INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"

	// Invalid request parameter.
	INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"

	// 无效参数
	INVALIDPARAMETER_INVALIDPARAMSERROR = "InvalidParameter.InvalidParamsError"

	// JWT认证失败
	INVALIDPARAMETER_JWTAUTHFAILURE = "InvalidParameter.JWTAuthFailure"

	// MetricBusinessDescToLong
	INVALIDPARAMETER_METRICBUSINESSDESCTOLONG = "InvalidParameter.MetricBusinessDescToLong"

	// MetricCodeNotUnique
	INVALIDPARAMETER_METRICCODENOTUNIQUE = "InvalidParameter.MetricCodeNotUnique"

	// MetricCodeUsedByDimension
	INVALIDPARAMETER_METRICCODEUSEDBYDIMENSION = "InvalidParameter.MetricCodeUsedByDimension"

	// MetricDependencyError
	INVALIDPARAMETER_METRICDEPENDENCYERROR = "InvalidParameter.MetricDependencyError"

	// MetricInvalidStatus
	INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"

	// MetricNotFound
	INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"

	// MetricParseFailed
	INVALIDPARAMETER_METRICPARSEFAILED = "InvalidParameter.MetricParseFailed"

	// SemanticModelNotFound
	INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"

	// SemanticModelUnknown
	INVALIDPARAMETER_SEMANTICMODELUNKNOWN = "InvalidParameter.SemanticModelUnknown"

	// 用户不存在
	INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"

	// YamlConfigDependencyError
	INVALIDPARAMETER_YAMLCONFIGDEPENDENCYERROR = "InvalidParameter.YamlConfigDependencyError"

	// YamlConfigInvalid
	INVALIDPARAMETER_YAMLCONFIGINVALID = "InvalidParameter.YamlConfigInvalid"

	// YamlConfigInvalidArgument
	INVALIDPARAMETER_YAMLCONFIGINVALIDARGUMENT = "InvalidParameter.YamlConfigInvalidArgument"

	// YamlConfigInvalidLength
	INVALIDPARAMETER_YAMLCONFIGINVALIDLENGTH = "InvalidParameter.YamlConfigInvalidLength"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// ColumnDuplicate
	INVALIDPARAMETERVALUE_COLUMNDUPLICATE = "InvalidParameterValue.ColumnDuplicate"

	// 同一工作流内存在重名任务
	INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"

	// FieldToRemove 删除路径不合法，或未命中任何可删除字段（no-op）
	INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"

	// 当前版本不支持通过文件路径 FilePath 定位文件，请使用 FileId
	INVALIDPARAMETERVALUE_FILEPATH = "InvalidParameterValue.FilePath"

	// 用户组ID列表不能为空
	INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"

	// 用户组Id不存在
	INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"

	// 用户组ID无效
	INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"

	// 标签ID无效
	INVALIDPARAMETERVALUE_INVALIDLABELID = "InvalidParameterValue.InvalidLabelId"

	// 参数错误
	INVALIDPARAMETERVALUE_INVALIDPARAMETER = "InvalidParameterValue.InvalidParameter"

	// 标签ID格式或取值无效
	INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"

	// 标签值ID格式或取值无效
	INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"

	// 工作流列表筛选字段Key值错误
	INVALIDPARAMETERVALUE_LISTWORKFLOWFILTERPARAMERROR = "InvalidParameterValue.ListWorkflowFilterParamError"

	// LoopDataArray 数组元素数量超过了最大允许值
	INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"

	// LoopDataArray 值既不是 JSON 数组字面量，也不是 {{var}} 占位符表达式
	INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"

	// LoopDataArray 值解析成功但顶层节点不是 JSON 数组
	INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"

	// LoopDataArray 值既不是 JSON 数组字面量，也不是 {{var}} 占位符表达式
	INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"

	// FOR_EACH 任务的 LoopDataArray 字段为空或仅含空白字符
	INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"

	// FOR_EACH 任务的 LoopDataArray 字段字符串长度超过了最大允许值
	INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"

	// LoopDataArray 变量表达式不满足占位符语法（大括号需成对配对且不嵌套）
	INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"

	// MetricInvalid
	INVALIDPARAMETERVALUE_METRICINVALID = "InvalidParameterValue.MetricInvalid"

	// MetricUnknown
	INVALIDPARAMETERVALUE_METRICUNKNOWN = "InvalidParameterValue.MetricUnknown"

	// ModelConfigValidationError
	INVALIDPARAMETERVALUE_MODELCONFIGVALIDATIONERROR = "InvalidParameterValue.ModelConfigValidationError"

	// 参数 <parameter> 不能为空。
	INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"

	// 参数组内的参数均未传入
	INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"

	// 参数 <parameter> 不符合要求：<message>
	INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"

	// 参数 <parameter> 不能为 null。
	INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"

	// 调度时间范围 派生预览实例数超过上限 50，请缩小时间范围或增大周期步长
	INVALIDPARAMETERVALUE_SCHEDULEDTIMECONFIGPREVIEWOVERFLOW = "InvalidParameterValue.ScheduledTimeConfigPreviewOverflow"

	// SemanticModelDuplicate
	INVALIDPARAMETERVALUE_SEMANTICMODELDUPLICATE = "InvalidParameterValue.SemanticModelDuplicate"

	// SemanticModelInvalidCode
	INVALIDPARAMETERVALUE_SEMANTICMODELINVALIDCODE = "InvalidParameterValue.SemanticModelInvalidCode"

	// SemanticModelInvalidLength
	INVALIDPARAMETERVALUE_SEMANTICMODELINVALIDLENGTH = "InvalidParameterValue.SemanticModelInvalidLength"

	// SemanticModelUnknown
	INVALIDPARAMETERVALUE_SEMANTICMODELUNKNOWN = "InvalidParameterValue.SemanticModelUnknown"

	// 指定的标签不存在
	INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"

	// 指定的标签值不存在
	INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"

	// 任务配置了 GPU 资源扩展属性，但当前资源组不是 GPU 计算类型
	INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"

	// 任务来源（Source）必须为 2（Git）或 5（工作空间）
	INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"

	// 引用对象不存在或已被删除
	INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"

	// 任务名包含非法字符
	INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"

	// 任务名超过128字符限制
	INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"

	// 请移除该任务类型的资源组配置
	INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"

	// 任务类型属性名未在系统中注册
	INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"

	// 任务类型属性值在入参时为必填，但是并没有传递
	INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"

	// 任务类型扩展属性存在互斥属性传递的冲突，不用同时传递互斥的属性
	INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"

	// 用户Uin列表不能为空
	INVALIDPARAMETERVALUE_USERUINSEMPTY = "InvalidParameterValue.UserUinsEmpty"

	// 工作流调度 cron 表达式配置错误：cron 表达式语法或逻辑不合法。
	INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"

	// 结束时间不能早于开始时间
	INVALIDPARAMETERVALUE_WORKFLOWENDTIMELESSSTARTTIME = "InvalidParameterValue.WorkflowEndTimeLessStartTime"

	// 工作流名称重复
	INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"

	// 工作流名称不合法
	INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"

	// 查询时间范围超过60天限制
	INVALIDPARAMETERVALUE_WORKFLOWQUERYENDTIMEANDSTARTTIMEEXCEED = "InvalidParameterValue.WorkflowQueryEndTimeAndStartTimeExceed"

	// 工作流调度开始时间不能晚于结束时间
	INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"

	// 请检查工作流触发器高级配置，修正非法的 JSON 内容
	INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"

	// YamlConfigInvalidFormat
	INVALIDPARAMETERVALUE_YAMLCONFIGINVALIDFORMAT = "InvalidParameterValue.YamlConfigInvalidFormat"

	// 已达自定义角色数量上限
	LIMITEXCEEDED_CUSTOMROLEQUOTA = "LimitExceeded.CustomRoleQuota"

	// 文件内容大小超过 1MB 限制
	LIMITEXCEEDED_FILESIZE = "LimitExceeded.FileSize"

	// 当前租户 Setats Catalog 数量已达上限（最多5个）
	LIMITEXCEEDED_SETATSCATALOGLIMITEXCEEDED = "LimitExceeded.SetatsCatalogLimitExceeded"

	// 用户组成员数超过工作空间上限
	LIMITEXCEEDED_WORKSPACEGROUPMEMBERQUOTA = "LimitExceeded.WorkspaceGroupMemberQuota"

	// 已达工作空间用户组数量上限
	LIMITEXCEEDED_WORKSPACEGROUPQUOTA = "LimitExceeded.WorkspaceGroupQuota"

	// 已达工作空间用户数量上限
	LIMITEXCEEDED_WORKSPACEUSERQUOTA = "LimitExceeded.WorkspaceUserQuota"

	// YamlConfigLimitExceeded
	LIMITEXCEEDED_YAMLCONFIGLIMITEXCEEDED = "LimitExceeded.YamlConfigLimitExceeded"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// ExpressionMissing
	MISSINGPARAMETER_EXPRESSIONMISSING = "MissingParameter.ExpressionMissing"

	// MetricMissing
	MISSINGPARAMETER_METRICMISSING = "MissingParameter.MetricMissing"

	// MetricViewConfigNotFound
	MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"

	// Required parameter is missing
	MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"

	// SemanticModelMissing
	MISSINGPARAMETER_SEMANTICMODELMISSING = "MissingParameter.SemanticModelMissing"

	// SemanticModelUnknown
	MISSINGPARAMETER_SEMANTICMODELUNKNOWN = "MissingParameter.SemanticModelUnknown"

	// 缺少 WorkspaceId 参数
	MISSINGPARAMETER_WORKSPACEID = "MissingParameter.WorkspaceId"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// 地域错误
	REGIONERROR = "RegionError"

	// 数据目录已存在
	RESOURCEINUSE_CATALOGALREADYEXISTS = "ResourceInUse.CatalogAlreadyExists"

	// 存储位置已存在
	RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"

	// 模型已存在
	RESOURCEINUSE_MODELALREADYEXISTS = "ResourceInUse.ModelAlreadyExists"

	// 模型版本已存在
	RESOURCEINUSE_MODELVERSIONALREADYEXISTS = "ResourceInUse.ModelVersionAlreadyExists"

	// Schema 已存在
	RESOURCEINUSE_SCHEMAALREADYEXISTS = "ResourceInUse.SchemaAlreadyExists"

	// 关系模型被实体关系引用，无法删除
	RESOURCEINUSE_SEMANTICMODELINUSEBYENTITY = "ResourceInUse.SemanticModelInUseByEntity"

	// 数据卷已存在
	RESOURCEINUSE_VOLUMEALREADYEXISTS = "ResourceInUse.VolumeAlreadyExists"

	// YamlConfigDuplicate
	RESOURCEINUSE_YAMLCONFIGDUPLICATE = "ResourceInUse.YamlConfigDuplicate"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// 指定的 Catalog 不存在
	RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"

	// CommonNotFound
	RESOURCENOTFOUND_COMMONNOTFOUND = "ResourceNotFound.CommonNotFound"

	// 文件不存在或已被移入回收站
	RESOURCENOTFOUND_FILE = "ResourceNotFound.File"

	// 标签不存在，请检查标签ID是否正确
	RESOURCENOTFOUND_LABELNOTFOUND = "ResourceNotFound.LabelNotFound"

	// MetricNotFound
	RESOURCENOTFOUND_METRICNOTFOUND = "ResourceNotFound.MetricNotFound"

	// 指定的模型不存在
	RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"

	// 指定的模型版本不存在
	RESOURCENOTFOUND_MODELVERSIONNOTFOUND = "ResourceNotFound.ModelVersionNotFound"

	// 资源不存在或已被删除
	RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"

	// 指定的Schema不存在
	RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"

	// 指定的表不存在
	RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"

	// 任务运行不存在
	RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"

	// 指定的视图不存在
	RESOURCENOTFOUND_VIEWNOTFOUND = "ResourceNotFound.ViewNotFound"

	// 指定的数据卷不存在
	RESOURCENOTFOUND_VOLUMENOTFOUND = "ResourceNotFound.VolumeNotFound"

	// 工作流运行不存在
	RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"

	// 工作流不存在
	RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"

	// 根据传入的工作流ID未找到工作流
	RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"

	// 工作流下面的任务不存在
	RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"

	// 工作流的调度配置未找到
	RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"

	// 无权限访问该文件
	UNAUTHORIZEDOPERATION_FILE = "UnauthorizedOperation.File"

	// PermissionDenied
	UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"

	// UserNotInWorkspace
	UNAUTHORIZEDOPERATION_USERNOTINWORKSPACE = "UnauthorizedOperation.UserNotInWorkspace"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"

	// 系统组不支持删除
	UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"

	// DimensionCrossCatalogSource
	UNSUPPORTEDOPERATION_DIMENSIONCROSSCATALOGSOURCE = "UnsupportedOperation.DimensionCrossCatalogSource"

	// DimensionTimeMultiSourceNotSupported
	UNSUPPORTEDOPERATION_DIMENSIONTIMEMULTISOURCENOTSUPPORTED = "UnsupportedOperation.DimensionTimeMultiSourceNotSupported"

	// ModelConfigSourceNotModifiable
	UNSUPPORTEDOPERATION_MODELCONFIGSOURCENOTMODIFIABLE = "UnsupportedOperation.ModelConfigSourceNotModifiable"

	// 系统组不支持修改
	UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"

	// 工作流运行已到达终态，不可终止
	UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
)
