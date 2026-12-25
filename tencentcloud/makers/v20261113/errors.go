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

package v20261113

const (
	// 此产品的特有错误码

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// FailedOperation.DatabaseCreating
	FAILEDOPERATION_DATABASECREATING = "FailedOperation.DatabaseCreating"

	// FailedOperation.DatabaseNotReady
	FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"

	// Git 授权已过期。
	FAILEDOPERATION_GITAUTHEXPIRED = "FailedOperation.GitAuthExpired"

	// FailedOperation.ZoneNotReady
	FAILEDOPERATION_ZONENOTREADY = "FailedOperation.ZoneNotReady"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// 参数错误。
	INVALIDPARAMETER = "InvalidParameter"

	// 参数取值不合法，或请求的资源不属于当前账号。
	INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// KV 存储容量已达上限，暂时禁止写入。
	LIMITEXCEEDED_CREATEKVSTORAGEQUOTAEXCEEDED = "LimitExceeded.CreateKvStorageQuotaExceeded"

	// KV 操作次数达到配额上限或操作被禁用。
	LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"

	// 当前套餐不支持该操作，或已达到套餐配额上限。
	LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// OperationDenied.DatabaseAccessNotApproved
	OPERATIONDENIED_DATABASEACCESSNOTAPPROVED = "OperationDenied.DatabaseAccessNotApproved"

	// 请求的次数超过了频率限制。
	REQUESTLIMITEXCEEDED = "RequestLimitExceeded"

	// ResourceInUse.Alias
	RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"

	// ResourceInUse.Binding
	RESOURCEINUSE_BINDING = "ResourceInUse.Binding"

	// ResourceInUse.DatabaseName
	RESOURCEINUSE_DATABASENAME = "ResourceInUse.DatabaseName"

	// KV 命名空间仍存在项目绑定，无法删除。
	RESOURCEINUSE_KVNAMESPACEBOUND = "ResourceInUse.KVNamespaceBound"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// 资源不可用。
	RESOURCEUNAVAILABLE = "ResourceUnavailable"

	// 未授权操作。
	UNAUTHORIZEDOPERATION = "UnauthorizedOperation"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"
)
