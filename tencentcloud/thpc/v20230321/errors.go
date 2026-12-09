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

package v20230321

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// DryRun 操作，代表请求将会是成功的，只是多传了 DryRun 参数。
	DRYRUNOPERATION = "DryRunOperation"

	// 操作失败。
	FAILEDOPERATION = "FailedOperation"

	// FailedOperation.ProxyNotReady
	FAILEDOPERATION_PROXYNOTREADY = "FailedOperation.ProxyNotReady"

	// 内部错误。
	INTERNALERROR = "InternalError"

	// agent执行脚本失败。
	INTERNALERROR_AGENTRUNSCRIPTFAIL = "InternalError.AgentRunScriptFail"

	// Batch服务调用失败
	INTERNALERROR_CALLBATCH = "InternalError.CallBatch"

	// CAM服务调用失败。
	INTERNALERROR_CALLCAM = "InternalError.CallCAM"

	// 内部错误
	INTERNALERROR_CALLCLOUDSDKEXCEPTION = "InternalError.CallCloudSdkException"

	// cvm调用失败。
	INTERNALERROR_CALLCVM = "InternalError.CallCvm"

	// InternalError.CreateEndpointFailed
	INTERNALERROR_CREATEENDPOINTFAILED = "InternalError.CreateEndpointFailed"

	// InternalError.DeleteEndpointFailed
	INTERNALERROR_DELETEENDPOINTFAILED = "InternalError.DeleteEndpointFailed"

	// InternalError.EndpointServiceWhitelistFailed
	INTERNALERROR_ENDPOINTSERVICEWHITELISTFAILED = "InternalError.EndpointServiceWhitelistFailed"

	// 参数错误。
	INVALIDPARAMETER = "InvalidParameter"

	// 参数互斥，最多只能传入一个参数
	INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"

	// 参数组合冲突。
	INVALIDPARAMETER_COMBINATION = "InvalidParameter.Combination"

	// 参数格式有误。
	INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// CVM实例ID格式不符合规范
	INVALIDPARAMETERVALUE_INVALIDCVMINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidCvmInstanceIdMalformed"

	// 不支持指定过滤器的键。
	INVALIDPARAMETERVALUE_INVALIDFILTERNOTSUPPORTEDNAME = "InvalidParameterValue.InvalidFilterNotSupportedName"

	// 工作空间实例ID格式不符合规范。
	INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"

	// 包销付费模式下，Period仅支持传入[12, 24, 36, 48, 60]中的某一个值。
	INVALIDPARAMETERVALUE_INVALIDUNDERWRITEPERIOD = "InvalidParameterValue.InvalidUnderwritePeriod"

	// The length of job description should less than `%(max_size)s`.
	INVALIDPARAMETERVALUE_JOBDESCRIPTIONTOOLONG = "InvalidParameterValue.JobDescriptionTooLong"

	// The length of job name should less than `%(max_size)s`.
	INVALIDPARAMETERVALUE_JOBNAMETOOLONG = "InvalidParameterValue.JobNameTooLong"

	// Job `%(job_id)s` not found.
	INVALIDPARAMETERVALUE_JOBNOTFOUND = "InvalidParameterValue.JobNotFound"

	// 参数值数量超过限制。
	INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"

	// 参数值的格式不符合要求。
	INVALIDPARAMETERVALUE_MALFORMED = "InvalidParameterValue.Malformed"

	// 不支持该参数值。
	INVALIDPARAMETERVALUE_NOTSUPPORTED = "InvalidParameterValue.NotSupported"

	// 字段不支持此值。
	INVALIDPARAMETERVALUE_PARAMETERSNOTSUPPORTED = "InvalidParameterValue.ParametersNotSupported"

	// 工作空间实例查找失败
	INVALIDPARAMETERVALUE_SPACEIDNOTFOUND = "InvalidParameterValue.SpaceIdNotFound"

	// 工作空间规格不可用
	INVALIDPARAMETERVALUE_SPACETYPENOTAVAILABLE = "InvalidParameterValue.SpaceTypeNotAvailable"

	// Task dependencies unfeasible, please check.
	INVALIDPARAMETERVALUE_TASKDEPENDENCIESUNFEASIBLE = "InvalidParameterValue.TaskDependenciesUnfeasible"

	// 参数值过大。
	INVALIDPARAMETERVALUE_TOOLARGE = "InvalidParameterValue.TooLarge"

	// 参数长度过长。
	INVALIDPARAMETERVALUE_TOOLONG = "InvalidParameterValue.TooLong"

	// 无效参数值。参数值太短。
	INVALIDPARAMETERVALUE_TOOSHORT = "InvalidParameterValue.TooShort"

	// 参数值过小。
	INVALIDPARAMETERVALUE_TOOSMALL = "InvalidParameterValue.TooSmall"

	// 参数值重复。不支持此操作。
	INVALIDPARAMETERVALUE_VALUEDUPLICATED = "InvalidParameterValue.ValueDuplicated"

	// 超过配额限制。
	LIMITEXCEEDED = "LimitExceeded"

	// 队列数量达到上限。
	LIMITEXCEEDED_QUEUENUMLIMIT = "LimitExceeded.QueueNumLimit"

	// Task instance number `%(max_count)s` limit reached.
	LIMITEXCEEDED_TASKINSTANCENUMLIMIT = "LimitExceeded.TaskInstanceNumLimit"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// 操作被拒绝。
	OPERATIONDENIED = "OperationDenied"

	// 请求的次数超过了频率限制。
	REQUESTLIMITEXCEEDED = "RequestLimitExceeded"

	// 资源被占用。
	RESOURCEINUSE = "ResourceInUse"

	// 资源不足。
	RESOURCEINSUFFICIENT = "ResourceInsufficient"

	// 资源不存在。
	RESOURCENOTFOUND = "ResourceNotFound"

	// ResourceNotFound.Cluster
	RESOURCENOTFOUND_CLUSTER = "ResourceNotFound.Cluster"

	// 集群不存在。
	RESOURCENOTFOUND_CLUSTERID = "ResourceNotFound.ClusterId"

	// 无法找到镜像ID。
	RESOURCENOTFOUND_IMAGEID = "ResourceNotFound.ImageId"

	// 指定的Job提交信息不存在。
	RESOURCENOTFOUND_JOBSUBMITINFO = "ResourceNotFound.JobSubmitInfo"

	// 无法找到本地挂载路径。
	RESOURCENOTFOUND_LOCALPATH = "ResourceNotFound.LocalPath"

	// 无法找到ID对应节点。
	RESOURCENOTFOUND_NODEID = "ResourceNotFound.NodeId"

	// 指定的 prometheus 实例不存在
	RESOURCENOTFOUND_PROMETHEUSID = "ResourceNotFound.PrometheusId"

	// 无法找到指定队列。
	RESOURCENOTFOUND_QUEUE = "ResourceNotFound.Queue"

	// ResourceNotFound.VpcResource
	RESOURCENOTFOUND_VPCRESOURCE = "ResourceNotFound.VpcResource"

	// 未授权操作。
	UNAUTHORIZEDOPERATION = "UnauthorizedOperation"

	// 账号没有操作公网网络的权限，需要升级到标准网络账号。
	UNAUTHORIZEDOPERATION_UNAUTHORIZEDNETWORKUSER = "UnauthorizedOperation.UnauthorizedNetworkUser"

	// 未知参数错误。
	UNKNOWNPARAMETER = "UnknownParameter"

	// 操作不支持。
	UNSUPPORTEDOPERATION = "UnsupportedOperation"

	// 弹性伸缩类型不支持此操作。
	UNSUPPORTEDOPERATION_AUTOSCALINGTYPE = "UnsupportedOperation.AutoScalingType"

	// 集群资源正在处理其他请求。
	UNSUPPORTEDOPERATION_CLUSTERACCEPTOTHERREQUEST = "UnsupportedOperation.ClusterAcceptOtherRequest"

	// 该集群当前状态不支持该操作。
	UNSUPPORTEDOPERATION_CLUSTERSTATUSNOTSUPPORT = "UnsupportedOperation.ClusterStatusNotSupport"

	// UnsupportedOperation.HasManagedNodes
	UNSUPPORTEDOPERATION_HASMANAGEDNODES = "UnsupportedOperation.HasManagedNodes"

	// UnsupportedOperation.InternationalPrepaidWorkspaceNotReturnable
	UNSUPPORTEDOPERATION_INTERNATIONALPREPAIDWORKSPACENOTRETURNABLE = "UnsupportedOperation.InternationalPrepaidWorkspaceNotReturnable"

	// 类型节点不支持当前操作。
	UNSUPPORTEDOPERATION_INVALIDNODEROLE = "UnsupportedOperation.InvalidNodeRole"

	// Job state `%(job_state)s` not support operation `%(operation)s`.
	UNSUPPORTEDOPERATION_JOBSTATENOTSUPPORT = "UnsupportedOperation.JobStateNotSupport"

	// 节点状态不支持此操作。
	UNSUPPORTEDOPERATION_NODESTATUSNOTSUPPORT = "UnsupportedOperation.NodeStatusNotSupport"

	// 参数值过大，不支持此操作。
	UNSUPPORTEDOPERATION_PARAMETERTOOLARGE = "UnsupportedOperation.ParameterTooLarge"

	// 参数值过小，不支持此操作。
	UNSUPPORTEDOPERATION_PARAMETERTOOSMALL = "UnsupportedOperation.ParameterTooSmall"

	// UnsupportedOperation.ProxyEnabled
	UNSUPPORTEDOPERATION_PROXYENABLED = "UnsupportedOperation.ProxyEnabled"

	// UnsupportedOperation.ProxyNotEnabled
	UNSUPPORTEDOPERATION_PROXYNOTENABLED = "UnsupportedOperation.ProxyNotEnabled"

	// 队列内存在节点，不支持此操作。
	UNSUPPORTEDOPERATION_QUEUENOTEMPTY = "UnsupportedOperation.QueueNotEmpty"

	// UnsupportedOperation.RegionDedicatedProxyDisabled
	UNSUPPORTEDOPERATION_REGIONDEDICATEDPROXYDISABLED = "UnsupportedOperation.RegionDedicatedProxyDisabled"

	// UnsupportedOperation.RegionNotSupportDedicatedProxy
	UNSUPPORTEDOPERATION_REGIONNOTSUPPORTDEDICATEDPROXY = "UnsupportedOperation.RegionNotSupportDedicatedProxy"

	// 实例的付费模式不支持当前操作。
	UNSUPPORTEDOPERATION_SPACECHARGETYPE = "UnsupportedOperation.SpaceChargeType"

	// UnsupportedOperation.VpcAlreadyBound
	UNSUPPORTEDOPERATION_VPCALREADYBOUND = "UnsupportedOperation.VpcAlreadyBound"

	// vpc冲突，不支持当前操作。
	UNSUPPORTEDOPERATION_VPCIDCONFLICT = "UnsupportedOperation.VpcIdConflict"

	// 隔离状态的工作空间实例不支持当前操作。
	UNSUPPORTEDOPERATION_WORKSPACESTATEARREARS = "UnsupportedOperation.WorkspaceStateArrears"
)
