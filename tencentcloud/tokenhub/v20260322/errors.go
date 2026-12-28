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

package v20260322

const (
	// 此产品的特有错误码

	// FailedOperation.CamPolicyQueryFailed
	FAILEDOPERATION_CAMPOLICYQUERYFAILED = "FailedOperation.CamPolicyQueryFailed"

	// FailedOperation.CreateInstanceFailed
	FAILEDOPERATION_CREATEINSTANCEFAILED = "FailedOperation.CreateInstanceFailed"

	// FailedOperation.EnablePostPaidFailed
	FAILEDOPERATION_ENABLEPOSTPAIDFAILED = "FailedOperation.EnablePostPaidFailed"

	// FailedOperation.EndpointAlreadyExists
	FAILEDOPERATION_ENDPOINTALREADYEXISTS = "FailedOperation.EndpointAlreadyExists"

	// FailedOperation.EndpointNotFound
	FAILEDOPERATION_ENDPOINTNOTFOUND = "FailedOperation.EndpointNotFound"

	// FailedOperation.EndpointNotHealthy
	FAILEDOPERATION_ENDPOINTNOTHEALTHY = "FailedOperation.EndpointNotHealthy"

	// FailedOperation.FailedOperation
	FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"

	// FailedOperation.FreeQuotaExhausted
	FAILEDOPERATION_FREEQUOTAEXHAUSTED = "FailedOperation.FreeQuotaExhausted"

	// FailedOperation.NoTPMPackage
	FAILEDOPERATION_NOTPMPACKAGE = "FailedOperation.NoTPMPackage"

	// FailedOperation.OperationDenied
	FAILEDOPERATION_OPERATIONDENIED = "FailedOperation.OperationDenied"

	// FailedOperation.PackageQueryFailed
	FAILEDOPERATION_PACKAGEQUERYFAILED = "FailedOperation.PackageQueryFailed"

	// FailedOperation.PurchaseTPMFailed
	FAILEDOPERATION_PURCHASETPMFAILED = "FailedOperation.PurchaseTpmFailed"

	// FailedOperation.SetRenewFlagFailed
	FAILEDOPERATION_SETRENEWFLAGFAILED = "FailedOperation.SetRenewFlagFailed"

	// FailedOperation.TPMPackagePending
	FAILEDOPERATION_TPMPACKAGEPENDING = "FailedOperation.TPMPackagePending"

	// InternalError.BaradError
	INTERNALERROR_BARADERROR = "InternalError.BaradError"

	// InternalError.InternalError
	INTERNALERROR_INTERNALERROR = "InternalError.InternalError"

	// InvalidParameter.ChargeDetailMismatch
	INVALIDPARAMETER_CHARGEDETAILMISMATCH = "InvalidParameter.ChargeDetailMismatch"

	// InvalidParameter.InvalidParameter
	INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"

	// InvalidParameter.Limit
	INVALIDPARAMETER_LIMIT = "InvalidParameter.Limit"

	// InvalidParameter.ModelIdNotFound
	INVALIDPARAMETER_MODELIDNOTFOUND = "InvalidParameter.ModelIdNotFound"

	// InvalidParameter.PeriodExceedsSpan
	INVALIDPARAMETER_PERIODEXCEEDSSPAN = "InvalidParameter.PeriodExceedsSpan"

	// InvalidParameter.PeriodTooFineForData
	INVALIDPARAMETER_PERIODTOOFINEFORDATA = "InvalidParameter.PeriodTooFineForData"

	// InvalidParameter.QPMLimitExceeded
	INVALIDPARAMETER_QPMLIMITEXCEEDED = "InvalidParameter.QPMLimitExceeded"

	// InvalidParameter.TPMBelowQuota
	INVALIDPARAMETER_TPMBELOWQUOTA = "InvalidParameter.TPMBelowQuota"

	// InvalidParameter.TPMInputBelowQuota
	INVALIDPARAMETER_TPMINPUTBELOWQUOTA = "InvalidParameter.TPMInputBelowQuota"

	// InvalidParameter.TPMInputLimitExceeded
	INVALIDPARAMETER_TPMINPUTLIMITEXCEEDED = "InvalidParameter.TPMInputLimitExceeded"

	// InvalidParameter.TPMLimitExceeded
	INVALIDPARAMETER_TPMLIMITEXCEEDED = "InvalidParameter.TPMLimitExceeded"

	// InvalidParameter.TPMOutputBelowQuota
	INVALIDPARAMETER_TPMOUTPUTBELOWQUOTA = "InvalidParameter.TPMOutputBelowQuota"

	// InvalidParameter.TPMOutputLimitExceeded
	INVALIDPARAMETER_TPMOUTPUTLIMITEXCEEDED = "InvalidParameter.TPMOutputLimitExceeded"

	// InvalidParameter.TPMPreQuotaModifyNotSupported
	INVALIDPARAMETER_TPMPREQUOTAMODIFYNOTSUPPORTED = "InvalidParameter.TPMPreQuotaModifyNotSupported"

	// InvalidParameter.TooManyObjects
	INVALIDPARAMETER_TOOMANYOBJECTS = "InvalidParameter.TooManyObjects"

	// InvalidParameter.WorkspaceTpmExceeded
	INVALIDPARAMETER_WORKSPACETPMEXCEEDED = "InvalidParameter.WorkspaceTpmExceeded"

	// InvalidParameterValue.EndpointNameTooLong
	INVALIDPARAMETERVALUE_ENDPOINTNAMETOOLONG = "InvalidParameterValue.EndpointNameTooLong"

	// InvalidParameterValue.InvalidParameterValue
	INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// LimitExceeded.EndpointQuota
	LIMITEXCEEDED_ENDPOINTQUOTA = "LimitExceeded.EndpointQuota"

	// MissingParameter.MissingParameter
	MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// OperationDenied.AICCNotSupported
	OPERATIONDENIED_AICCNOTSUPPORTED = "OperationDenied.AICCNotSupported"

	// OperationDenied.AccountUnverified
	OPERATIONDENIED_ACCOUNTUNVERIFIED = "OperationDenied.AccountUnverified"

	// 账号余额不足
	OPERATIONDENIED_INSUFFICIENTBALANCE = "OperationDenied.InsufficientBalance"

	// OperationDenied.NoFreePackage
	OPERATIONDENIED_NOFREEPACKAGE = "OperationDenied.NoFreePackage"

	// OperationDenied.OperationDenied
	OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"

	// 配额超限
	OPERATIONDENIED_QUOTALIMITEXCEEDED = "OperationDenied.QuotaLimitExceeded"

	// OperationDenied.WorkspaceModelNotInScope
	OPERATIONDENIED_WORKSPACEMODELNOTINSCOPE = "OperationDenied.WorkspaceModelNotInScope"

	// OperationDenied.WorkspaceNotMember
	OPERATIONDENIED_WORKSPACENOTMEMBER = "OperationDenied.WorkspaceNotMember"

	// OperationDenied.WorkspaceRoleInsufficient
	OPERATIONDENIED_WORKSPACEROLEINSUFFICIENT = "OperationDenied.WorkspaceRoleInsufficient"

	// OperationDenied.WorkspaceRootOnly
	OPERATIONDENIED_WORKSPACEROOTONLY = "OperationDenied.WorkspaceRootOnly"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// ResourceNotFound.ApiKeyNotFound
	RESOURCENOTFOUND_APIKEYNOTFOUND = "ResourceNotFound.ApiKeyNotFound"

	// ResourceNotFound.EndpointNotFound
	RESOURCENOTFOUND_ENDPOINTNOTFOUND = "ResourceNotFound.EndpointNotFound"

	// ResourceNotFound.GlossaryNotFound
	RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"

	// ResourceNotFound.ModelNotFound
	RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"

	// ResourceNotFound.ResourceNotFound
	RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"

	// ResourceNotFound.WorkspaceNotFound
	RESOURCENOTFOUND_WORKSPACENOTFOUND = "ResourceNotFound.WorkspaceNotFound"

	// UnauthorizedOperation.UnauthorizedOperation
	UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
)
