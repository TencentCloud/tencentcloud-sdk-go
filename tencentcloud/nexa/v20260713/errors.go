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

const (
	// 此产品的特有错误码

	// AuthFailure.TDEKmsRole
	AUTHFAILURE_TDEKMSROLE = "AuthFailure.TDEKmsRole"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// 错误码 FailedOperation.DBError。
	FAILEDOPERATION_DBERROR = "FailedOperation.DBError"

	// 错误码 FailedOperation.DownstreamError。
	FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"

	// FailedOperation.TDECreateKey
	FAILEDOPERATION_TDECREATEKEY = "FailedOperation.TDECreateKey"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 同名同主机账号已存在
	INVALIDPARAMETERVALUE_ACCOUNTEXISTS = "InvalidParameterValue.AccountExists"

	// InvalidParameterValue.AdminPassword
	INVALIDPARAMETERVALUE_ADMINPASSWORD = "InvalidParameterValue.AdminPassword"

	// InvalidParameterValue.KernelVersion
	INVALIDPARAMETERVALUE_KERNELVERSION = "InvalidParameterValue.KernelVersion"

	// 实例列表排序字段不在允许范围内
	INVALIDPARAMETERVALUE_ORDERBY = "InvalidParameterValue.OrderBy"

	// InvalidParameterValue.SecurityGroupIds
	INVALIDPARAMETERVALUE_SECURITYGROUPIDS = "InvalidParameterValue.SecurityGroupIds"

	// 规格参数取值错误。
	INVALIDPARAMETERVALUE_SPEC = "InvalidParameterValue.Spec"

	// Status must be active or disabled。
	INVALIDPARAMETERVALUE_STATUS = "InvalidParameterValue.Status"

	// InvalidParameterValue.Zone
	INVALIDPARAMETERVALUE_ZONE = "InvalidParameterValue.Zone"

	// MissingParameter.AppId
	MISSINGPARAMETER_APPID = "MissingParameter.AppId"

	// MissingParameter.Uin
	MISSINGPARAMETER_UIN = "MissingParameter.Uin"

	// 错误码 MissingParameter.Zone。
	MISSINGPARAMETER_ZONE = "MissingParameter.Zone"

	// 指定的实例账号不存在。
	RESOURCENOTFOUND_ACCOUNT = "ResourceNotFound.Account"

	// 错误码 ResourceNotFound.Instance。
	RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"

	// 实例当前没有可用的执行节点，无法下发账号操作。
	RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"

	// 账号不在创建实例白名单内
	UNAUTHORIZEDOPERATION_CREATEWHITELIST = "UnauthorizedOperation.CreateWhitelist"

	// UnsupportedOperation.SystemAccount
	UNSUPPORTEDOPERATION_SYSTEMACCOUNT = "UnsupportedOperation.SystemAccount"

	// UnsupportedOperation.TDEVersion
	UNSUPPORTEDOPERATION_TDEVERSION = "UnsupportedOperation.TDEVersion"
)
