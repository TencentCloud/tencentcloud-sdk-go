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

package v20210622

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// 请求未CAM授权
	AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"

	// DryRun 操作，代表请求将会是成功的，只是多传了 DryRun 参数。
	DRYRUNOPERATION = "DryRunOperation"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// 计费相关 - 账户余额不足。
	FAILEDOPERATION_CHARGENOBALANCE = "FailedOperation.ChargeNoBalance"

	// 计费相关 - 账户没有付费权限。
	FAILEDOPERATION_CHARGENOPAYRIGHT = "FailedOperation.ChargeNoPayRight"

	// 计费相关 - 计费参数无效。
	FAILEDOPERATION_CHARGEPARAMINVALID = "FailedOperation.ChargeParamInvalid"

	// 计费相关 - 计费平台拒绝开通
	FAILEDOPERATION_CHARGEREJECTED = "FailedOperation.ChargeRejected"

	// CLS调用失败
	FAILEDOPERATION_CLSCALLFAIL = "FailedOperation.ClsCallFail"

	// 数据操作异常
	FAILEDOPERATION_DATABASEEXCEPTION = "FailedOperation.DataBaseException"

	// 查询开始时间早于当前可查询的历史起点。
	FAILEDOPERATION_HISTORYNOTCOVERED = "FailedOperation.HistoryNotCovered"

	// 第三方依赖异常。
	FAILEDOPERATION_INFRASTRUCTUREERROR = "FailedOperation.InfrastructureError"

	// 分页游标无效、失效，或与当前查询条件、权限、配置不匹配。
	FAILEDOPERATION_INVALIDCONTEXT = "FailedOperation.InvalidContext"

	// 查询超时
	FAILEDOPERATION_QUERYTIMEOUT = "FailedOperation.QueryTimeout"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// 服务端熔断打开 / 紧急降级开关 / 依赖服务暂不可用
	INTERNALERROR_SERVICEUNAVAILABLE = "InternalError.ServiceUnavailable"

	// 无效的过滤器
	INVALIDFILTER = "InvalidFilter"

	// 参数错误。
	INVALIDPARAMETER = "InvalidParameter"

	// 不再支持LastTime/LastRowId旧游标分页，请迁移至Offset或Context。
	INVALIDPARAMETER_LEGACYCURSORUNSUPPORTED = "InvalidParameter.LegacyCursorUnsupported"

	// 无效参数组合
	INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// 地域错误
	REGIONERROR = "RegionError"

	// 请求的次数超过了频率限制。
	REQUESTLIMITEXCEEDED = "RequestLimitExceeded"

	// 资源被占用。
	RESOURCEINUSE = "ResourceInUse"

	// 资源不足。
	RESOURCEINSUFFICIENT = "ResourceInsufficient"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// 实例不存在
	RESOURCENOTFOUND_NOINSTANCE = "ResourceNotFound.NoInstance"

	// 资源不可用。
	RESOURCEUNAVAILABLE = "ResourceUnavailable"

	// 资源售罄。
	RESOURCESSOLDOUT = "ResourcesSoldOut"

	// 未授权操作。
	UNAUTHORIZEDOPERATION = "UnauthorizedOperation"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"

	// 操作不支持。
	UNSUPPORTEDOPERATION = "UnsupportedOperation"
)
