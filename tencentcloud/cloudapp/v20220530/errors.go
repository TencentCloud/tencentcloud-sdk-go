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

package v20220530

const (
	// 此产品的特有错误码

	// DBError
	INTERNALERROR_DBERROR = "InternalError.DBError"

	// 内部错误，操作失败
	INTERNALERROR_FAILOPERATOR = "InternalError.FailOperator"

	// 签名失败
	INTERNALERROR_FAILTOSIGN = "InternalError.FailToSign"

	// 参数错误，请检查后重试
	INVALIDPARAMETERVALUE_INVALIDPARAMS = "InvalidParameterValue.InvalidParams"

	// 没有权限推送用量，请检查参数
	OPERATIONDENIED_SENDMEASURESNOTPERM = "OperationDenied.SendMeasuresNotPerm"

	// 请求的次数超过了频率限制。
	REQUESTLIMITEXCEEDED = "RequestLimitExceeded"

	// 找不到该License
	RESOURCENOTFOUND_LICENSENOTFOUNDERR = "ResourceNotFound.LicenseNotFoundErr"
)
