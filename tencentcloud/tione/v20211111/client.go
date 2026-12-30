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

package v20211111

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2021-11-11"

type Client struct {
    common.Client
}

// Deprecated
func NewClientWithSecretId(secretId, secretKey, region string) (client *Client, err error) {
    cpf := profile.NewClientProfile()
    client = &Client{}
    client.Init(region).WithSecretId(secretId, secretKey).WithProfile(cpf)
    return
}

func NewClient(credential common.CredentialIface, region string, clientProfile *profile.ClientProfile) (client *Client, err error) {
    client = &Client{}
    client.Init(region).
        WithCredential(credential).
        WithProfile(clientProfile)
    return
}


func NewChatCompletionRequest() (request *ChatCompletionRequest) {
    request = &ChatCompletionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ChatCompletion")
    
    
    return
}

func NewChatCompletionResponse() (response *ChatCompletionResponse) {
    response = &ChatCompletionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ChatCompletion
// 该接口支持与自行部署的大模型的聊天。
//
// 
//
// 使用该接口调用时需要携带腾讯云的密钥信息用于身份信息鉴权，建议通过腾讯云的云 API SDK调用，具体可以参考
//
// https://cloud.tencent.com/document/product/1278/85305
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INVALIDAUTHTOKEN = "FailedOperation.InvalidAuthToken"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELISOFFLINE = "InvalidParameter.ModelIsOffline"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ChatCompletion(request *ChatCompletionRequest) (response *ChatCompletionResponse, err error) {
    return c.ChatCompletionWithContext(context.Background(), request)
}

// ChatCompletion
// 该接口支持与自行部署的大模型的聊天。
//
// 
//
// 使用该接口调用时需要携带腾讯云的密钥信息用于身份信息鉴权，建议通过腾讯云的云 API SDK调用，具体可以参考
//
// https://cloud.tencent.com/document/product/1278/85305
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INVALIDAUTHTOKEN = "FailedOperation.InvalidAuthToken"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELISOFFLINE = "InvalidParameter.ModelIsOffline"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ChatCompletionWithContext(ctx context.Context, request *ChatCompletionRequest) (response *ChatCompletionResponse, err error) {
    if request == nil {
        request = NewChatCompletionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ChatCompletion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ChatCompletion require credential")
    }

    request.SetContext(ctx)
    
    response = NewChatCompletionResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAggregatedMetricConfigRequest() (request *CreateAggregatedMetricConfigRequest) {
    request = &CreateAggregatedMetricConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateAggregatedMetricConfig")
    
    
    return
}

func NewCreateAggregatedMetricConfigResponse() (response *CreateAggregatedMetricConfigResponse) {
    response = &CreateAggregatedMetricConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAggregatedMetricConfig
// 创建聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateAggregatedMetricConfig(request *CreateAggregatedMetricConfigRequest) (response *CreateAggregatedMetricConfigResponse, err error) {
    return c.CreateAggregatedMetricConfigWithContext(context.Background(), request)
}

// CreateAggregatedMetricConfig
// 创建聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateAggregatedMetricConfigWithContext(ctx context.Context, request *CreateAggregatedMetricConfigRequest) (response *CreateAggregatedMetricConfigResponse, err error) {
    if request == nil {
        request = NewCreateAggregatedMetricConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateAggregatedMetricConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAggregatedMetricConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAggregatedMetricConfigResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBaselineRequest() (request *CreateBaselineRequest) {
    request = &CreateBaselineRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBaseline")
    
    
    return
}

func NewCreateBaselineResponse() (response *CreateBaselineResponse) {
    response = &CreateBaselineResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBaseline
// 创建基线标准
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBaseline(request *CreateBaselineRequest) (response *CreateBaselineResponse, err error) {
    return c.CreateBaselineWithContext(context.Background(), request)
}

// CreateBaseline
// 创建基线标准
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBaselineWithContext(ctx context.Context, request *CreateBaselineRequest) (response *CreateBaselineResponse, err error) {
    if request == nil {
        request = NewCreateBaselineRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBaseline")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBaseline require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBaselineResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillingInstanceSemiCheckTaskRequest() (request *CreateBillingInstanceSemiCheckTaskRequest) {
    request = &CreateBillingInstanceSemiCheckTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBillingInstanceSemiCheckTask")
    
    
    return
}

func NewCreateBillingInstanceSemiCheckTaskResponse() (response *CreateBillingInstanceSemiCheckTaskResponse) {
    response = &CreateBillingInstanceSemiCheckTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillingInstanceSemiCheckTask
// 创建纳管预检查任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBillingInstanceSemiCheckTask(request *CreateBillingInstanceSemiCheckTaskRequest) (response *CreateBillingInstanceSemiCheckTaskResponse, err error) {
    return c.CreateBillingInstanceSemiCheckTaskWithContext(context.Background(), request)
}

// CreateBillingInstanceSemiCheckTask
// 创建纳管预检查任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBillingInstanceSemiCheckTaskWithContext(ctx context.Context, request *CreateBillingInstanceSemiCheckTaskRequest) (response *CreateBillingInstanceSemiCheckTaskResponse, err error) {
    if request == nil {
        request = NewCreateBillingInstanceSemiCheckTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBillingInstanceSemiCheckTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillingInstanceSemiCheckTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillingInstanceSemiCheckTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillingPostpaidSWInstancesRequest() (request *CreateBillingPostpaidSWInstancesRequest) {
    request = &CreateBillingPostpaidSWInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBillingPostpaidSWInstances")
    
    
    return
}

func NewCreateBillingPostpaidSWInstancesResponse() (response *CreateBillingPostpaidSWInstancesResponse) {
    response = &CreateBillingPostpaidSWInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillingPostpaidSWInstances
// 创建按量计费的资源组纳管节点
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBillingPostpaidSWInstances(request *CreateBillingPostpaidSWInstancesRequest) (response *CreateBillingPostpaidSWInstancesResponse, err error) {
    return c.CreateBillingPostpaidSWInstancesWithContext(context.Background(), request)
}

// CreateBillingPostpaidSWInstances
// 创建按量计费的资源组纳管节点
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateBillingPostpaidSWInstancesWithContext(ctx context.Context, request *CreateBillingPostpaidSWInstancesRequest) (response *CreateBillingPostpaidSWInstancesResponse, err error) {
    if request == nil {
        request = NewCreateBillingPostpaidSWInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBillingPostpaidSWInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillingPostpaidSWInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillingPostpaidSWInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillingResourceGroupRequest() (request *CreateBillingResourceGroupRequest) {
    request = &CreateBillingResourceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBillingResourceGroup")
    
    
    return
}

func NewCreateBillingResourceGroupResponse() (response *CreateBillingResourceGroupResponse) {
    response = &CreateBillingResourceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillingResourceGroup
// 创建资源组
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_GENERATEIDFAIL = "FailedOperation.GenerateIdFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_ALREADYEXIST = "InvalidParameterValue.AlreadyExist"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_INVALIDNAME = "InvalidParameterValue.InvalidName"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateBillingResourceGroup(request *CreateBillingResourceGroupRequest) (response *CreateBillingResourceGroupResponse, err error) {
    return c.CreateBillingResourceGroupWithContext(context.Background(), request)
}

// CreateBillingResourceGroup
// 创建资源组
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_GENERATEIDFAIL = "FailedOperation.GenerateIdFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_ALREADYEXIST = "InvalidParameterValue.AlreadyExist"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_INVALIDNAME = "InvalidParameterValue.InvalidName"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateBillingResourceGroupWithContext(ctx context.Context, request *CreateBillingResourceGroupRequest) (response *CreateBillingResourceGroupResponse, err error) {
    if request == nil {
        request = NewCreateBillingResourceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBillingResourceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillingResourceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillingResourceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillingResourceInstanceRequest() (request *CreateBillingResourceInstanceRequest) {
    request = &CreateBillingResourceInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBillingResourceInstance")
    
    
    return
}

func NewCreateBillingResourceInstanceResponse() (response *CreateBillingResourceInstanceResponse) {
    response = &CreateBillingResourceInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillingResourceInstance
// 真实下单购买节点请至控制台！
//
// 此接口仅用于校验子账号添加资源组节点资格(CAM鉴权)；
//
// 支持场景(资源组添加节点);
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateBillingResourceInstance(request *CreateBillingResourceInstanceRequest) (response *CreateBillingResourceInstanceResponse, err error) {
    return c.CreateBillingResourceInstanceWithContext(context.Background(), request)
}

// CreateBillingResourceInstance
// 真实下单购买节点请至控制台！
//
// 此接口仅用于校验子账号添加资源组节点资格(CAM鉴权)；
//
// 支持场景(资源组添加节点);
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateBillingResourceInstanceWithContext(ctx context.Context, request *CreateBillingResourceInstanceRequest) (response *CreateBillingResourceInstanceResponse, err error) {
    if request == nil {
        request = NewCreateBillingResourceInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBillingResourceInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillingResourceInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillingResourceInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillingResourceInstanceHealthCheckTaskRequest() (request *CreateBillingResourceInstanceHealthCheckTaskRequest) {
    request = &CreateBillingResourceInstanceHealthCheckTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateBillingResourceInstanceHealthCheckTask")
    
    
    return
}

func NewCreateBillingResourceInstanceHealthCheckTaskResponse() (response *CreateBillingResourceInstanceHealthCheckTaskResponse) {
    response = &CreateBillingResourceInstanceHealthCheckTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillingResourceInstanceHealthCheckTask
// 创建资源组节点健康检测任务
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateBillingResourceInstanceHealthCheckTask(request *CreateBillingResourceInstanceHealthCheckTaskRequest) (response *CreateBillingResourceInstanceHealthCheckTaskResponse, err error) {
    return c.CreateBillingResourceInstanceHealthCheckTaskWithContext(context.Background(), request)
}

// CreateBillingResourceInstanceHealthCheckTask
// 创建资源组节点健康检测任务
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateBillingResourceInstanceHealthCheckTaskWithContext(ctx context.Context, request *CreateBillingResourceInstanceHealthCheckTaskRequest) (response *CreateBillingResourceInstanceHealthCheckTaskResponse, err error) {
    if request == nil {
        request = NewCreateBillingResourceInstanceHealthCheckTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateBillingResourceInstanceHealthCheckTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillingResourceInstanceHealthCheckTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillingResourceInstanceHealthCheckTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDataSourceRequest() (request *CreateDataSourceRequest) {
    request = &CreateDataSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateDataSource")
    
    
    return
}

func NewCreateDataSourceResponse() (response *CreateDataSourceResponse) {
    response = &CreateDataSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDataSource
// 创建数据源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateDataSource(request *CreateDataSourceRequest) (response *CreateDataSourceResponse, err error) {
    return c.CreateDataSourceWithContext(context.Background(), request)
}

// CreateDataSource
// 创建数据源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
func (c *Client) CreateDataSourceWithContext(ctx context.Context, request *CreateDataSourceRequest) (response *CreateDataSourceResponse, err error) {
    if request == nil {
        request = NewCreateDataSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateDataSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDataSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDataSourceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDatasetRequest() (request *CreateDatasetRequest) {
    request = &CreateDatasetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateDataset")
    
    
    return
}

func NewCreateDatasetResponse() (response *CreateDatasetResponse) {
    response = &CreateDatasetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDataset
// 创建数据集
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CFSPATHCOLLISION = "InvalidParameterValue.CfsPathCollision"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateDataset(request *CreateDatasetRequest) (response *CreateDatasetResponse, err error) {
    return c.CreateDatasetWithContext(context.Background(), request)
}

// CreateDataset
// 创建数据集
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CFSPATHCOLLISION = "InvalidParameterValue.CfsPathCollision"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateDatasetWithContext(ctx context.Context, request *CreateDatasetRequest) (response *CreateDatasetResponse, err error) {
    if request == nil {
        request = NewCreateDatasetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateDataset")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDataset require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDatasetResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationCustomSpecRequest() (request *CreateEvaluationCustomSpecRequest) {
    request = &CreateEvaluationCustomSpecRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationCustomSpec")
    
    
    return
}

func NewCreateEvaluationCustomSpecResponse() (response *CreateEvaluationCustomSpecResponse) {
    response = &CreateEvaluationCustomSpecResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationCustomSpec
// 创建评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CFSPATHCOLLISION = "InvalidParameterValue.CfsPathCollision"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateEvaluationCustomSpec(request *CreateEvaluationCustomSpecRequest) (response *CreateEvaluationCustomSpecResponse, err error) {
    return c.CreateEvaluationCustomSpecWithContext(context.Background(), request)
}

// CreateEvaluationCustomSpec
// 创建评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CFSPATHCOLLISION = "InvalidParameterValue.CfsPathCollision"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) CreateEvaluationCustomSpecWithContext(ctx context.Context, request *CreateEvaluationCustomSpecRequest) (response *CreateEvaluationCustomSpecResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationCustomSpecRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationCustomSpec")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationCustomSpec require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationCustomSpecResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationDatasetMetricsRequest() (request *CreateEvaluationDatasetMetricsRequest) {
    request = &CreateEvaluationDatasetMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationDatasetMetrics")
    
    
    return
}

func NewCreateEvaluationDatasetMetricsResponse() (response *CreateEvaluationDatasetMetricsResponse) {
    response = &CreateEvaluationDatasetMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationDatasetMetrics
// 创建评测的数据集指标配置
//
// 备注：因为数据集可能含有15个指标，每个指标可能含有10个步骤，每个步骤可能最长可配置400000字符的脚本/打分模板。
//
// 因此需要单独创建每个数据集的配置，否则一个请求体可能装不下
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationDatasetMetrics(request *CreateEvaluationDatasetMetricsRequest) (response *CreateEvaluationDatasetMetricsResponse, err error) {
    return c.CreateEvaluationDatasetMetricsWithContext(context.Background(), request)
}

// CreateEvaluationDatasetMetrics
// 创建评测的数据集指标配置
//
// 备注：因为数据集可能含有15个指标，每个指标可能含有10个步骤，每个步骤可能最长可配置400000字符的脚本/打分模板。
//
// 因此需要单独创建每个数据集的配置，否则一个请求体可能装不下
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationDatasetMetricsWithContext(ctx context.Context, request *CreateEvaluationDatasetMetricsRequest) (response *CreateEvaluationDatasetMetricsResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationDatasetMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationDatasetMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationDatasetMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationDatasetMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationJudgeTemplateRequest() (request *CreateEvaluationJudgeTemplateRequest) {
    request = &CreateEvaluationJudgeTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationJudgeTemplate")
    
    
    return
}

func NewCreateEvaluationJudgeTemplateResponse() (response *CreateEvaluationJudgeTemplateResponse) {
    response = &CreateEvaluationJudgeTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationJudgeTemplate
// 创建评测打分模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationJudgeTemplate(request *CreateEvaluationJudgeTemplateRequest) (response *CreateEvaluationJudgeTemplateResponse, err error) {
    return c.CreateEvaluationJudgeTemplateWithContext(context.Background(), request)
}

// CreateEvaluationJudgeTemplate
// 创建评测打分模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationJudgeTemplateWithContext(ctx context.Context, request *CreateEvaluationJudgeTemplateRequest) (response *CreateEvaluationJudgeTemplateResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationJudgeTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationJudgeTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationJudgeTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationJudgeTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationModelInfoRequest() (request *CreateEvaluationModelInfoRequest) {
    request = &CreateEvaluationModelInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationModelInfo")
    
    
    return
}

func NewCreateEvaluationModelInfoResponse() (response *CreateEvaluationModelInfoResponse) {
    response = &CreateEvaluationModelInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationModelInfo
// 创建一个供应商及其下至少一个模型配置，返回供应商 ID 和模型 ID 列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationModelInfo(request *CreateEvaluationModelInfoRequest) (response *CreateEvaluationModelInfoResponse, err error) {
    return c.CreateEvaluationModelInfoWithContext(context.Background(), request)
}

// CreateEvaluationModelInfo
// 创建一个供应商及其下至少一个模型配置，返回供应商 ID 和模型 ID 列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationModelInfoWithContext(ctx context.Context, request *CreateEvaluationModelInfoRequest) (response *CreateEvaluationModelInfoResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationModelInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationModelInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationModelInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationModelInfoResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationSetRequest() (request *CreateEvaluationSetRequest) {
    request = &CreateEvaluationSetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationSet")
    
    
    return
}

func NewCreateEvaluationSetResponse() (response *CreateEvaluationSetResponse) {
    response = &CreateEvaluationSetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationSet
// 创建评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationSet(request *CreateEvaluationSetRequest) (response *CreateEvaluationSetResponse, err error) {
    return c.CreateEvaluationSetWithContext(context.Background(), request)
}

// CreateEvaluationSet
// 创建评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationSetWithContext(ctx context.Context, request *CreateEvaluationSetRequest) (response *CreateEvaluationSetResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationSetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationSet")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationSet require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationSetResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEvaluationTemplateRequest() (request *CreateEvaluationTemplateRequest) {
    request = &CreateEvaluationTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateEvaluationTemplate")
    
    
    return
}

func NewCreateEvaluationTemplateResponse() (response *CreateEvaluationTemplateResponse) {
    response = &CreateEvaluationTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEvaluationTemplate
// 创建评测模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationTemplate(request *CreateEvaluationTemplateRequest) (response *CreateEvaluationTemplateResponse, err error) {
    return c.CreateEvaluationTemplateWithContext(context.Background(), request)
}

// CreateEvaluationTemplate
// 创建评测模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateEvaluationTemplateWithContext(ctx context.Context, request *CreateEvaluationTemplateRequest) (response *CreateEvaluationTemplateResponse, err error) {
    if request == nil {
        request = NewCreateEvaluationTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateEvaluationTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEvaluationTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEvaluationTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewCreateExportRequest() (request *CreateExportRequest) {
    request = &CreateExportRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateExport")
    
    
    return
}

func NewCreateExportResponse() (response *CreateExportResponse) {
    response = &CreateExportResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateExport
// 创建任务式建模训练任务，Notebook，在线服务和批量预测任务日志下载任务API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateExport(request *CreateExportRequest) (response *CreateExportResponse, err error) {
    return c.CreateExportWithContext(context.Background(), request)
}

// CreateExport
// 创建任务式建模训练任务，Notebook，在线服务和批量预测任务日志下载任务API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateExportWithContext(ctx context.Context, request *CreateExportRequest) (response *CreateExportResponse, err error) {
    if request == nil {
        request = NewCreateExportRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateExport")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateExport require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateExportResponse()
    err = c.Send(request, response)
    return
}

func NewCreateModelServiceRequest() (request *CreateModelServiceRequest) {
    request = &CreateModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateModelService")
    
    
    return
}

func NewCreateModelServiceResponse() (response *CreateModelServiceResponse) {
    response = &CreateModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateModelService
// 用于创建、发布一个新的模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELFILEINVALID = "InvalidParameter.ModelFileInvalid"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCEINSUFFICIENT_QUOTAINSUFFICIENT = "ResourceInsufficient.QuotaInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) CreateModelService(request *CreateModelServiceRequest) (response *CreateModelServiceResponse, err error) {
    return c.CreateModelServiceWithContext(context.Background(), request)
}

// CreateModelService
// 用于创建、发布一个新的模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELFILEINVALID = "InvalidParameter.ModelFileInvalid"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCEINSUFFICIENT_QUOTAINSUFFICIENT = "ResourceInsufficient.QuotaInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) CreateModelServiceWithContext(ctx context.Context, request *CreateModelServiceRequest) (response *CreateModelServiceResponse, err error) {
    if request == nil {
        request = NewCreateModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateModelServiceAuthTokenRequest() (request *CreateModelServiceAuthTokenRequest) {
    request = &CreateModelServiceAuthTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateModelServiceAuthToken")
    
    
    return
}

func NewCreateModelServiceAuthTokenResponse() (response *CreateModelServiceAuthTokenResponse) {
    response = &CreateModelServiceAuthTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateModelServiceAuthToken
// 创建一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) CreateModelServiceAuthToken(request *CreateModelServiceAuthTokenRequest) (response *CreateModelServiceAuthTokenResponse, err error) {
    return c.CreateModelServiceAuthTokenWithContext(context.Background(), request)
}

// CreateModelServiceAuthToken
// 创建一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) CreateModelServiceAuthTokenWithContext(ctx context.Context, request *CreateModelServiceAuthTokenRequest) (response *CreateModelServiceAuthTokenResponse, err error) {
    if request == nil {
        request = NewCreateModelServiceAuthTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateModelServiceAuthToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateModelServiceAuthToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateModelServiceAuthTokenResponse()
    err = c.Send(request, response)
    return
}

func NewCreateMountLimitRequest() (request *CreateMountLimitRequest) {
    request = &CreateMountLimitRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateMountLimit")
    
    
    return
}

func NewCreateMountLimitResponse() (response *CreateMountLimitResponse) {
    response = &CreateMountLimitResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateMountLimit
// 创建挂载限制
//
// 可能返回的错误码:
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) CreateMountLimit(request *CreateMountLimitRequest) (response *CreateMountLimitResponse, err error) {
    return c.CreateMountLimitWithContext(context.Background(), request)
}

// CreateMountLimit
// 创建挂载限制
//
// 可能返回的错误码:
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) CreateMountLimitWithContext(ctx context.Context, request *CreateMountLimitRequest) (response *CreateMountLimitResponse, err error) {
    if request == nil {
        request = NewCreateMountLimitRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateMountLimit")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateMountLimit require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateMountLimitResponse()
    err = c.Send(request, response)
    return
}

func NewCreateNotebookRequest() (request *CreateNotebookRequest) {
    request = &CreateNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateNotebook")
    
    
    return
}

func NewCreateNotebookResponse() (response *CreateNotebookResponse) {
    response = &CreateNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateNotebook
// 创建Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_FREEZEBILLFAILED = "FailedOperation.FreezeBillFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CREATECUSTOMSECRETFAILED = "InternalError.CreateCustomSecretFailed"
//  INTERNALERROR_DELETECUSTOMSECRETFAILED = "InternalError.DeleteCustomSecretFailed"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_CODEREPODUPLICATED = "InvalidParameterValue.CodeRepoDuplicated"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_GETGOOSEFSFAILED = "InvalidParameterValue.GetGooseFSFailed"
//  INVALIDPARAMETERVALUE_GOOSEFSCONFIGCANNOTEMPTY = "InvalidParameterValue.GooseFSConfigCannotEmpty"
//  INVALIDPARAMETERVALUE_GOOSEFSNOTEXIST = "InvalidParameterValue.GooseFSNotExist"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_INVALIDIMAGENAME = "InvalidParameterValue.InvalidImageName"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_LIFECYCLENOTFOUND = "InvalidParameterValue.LifecycleNotFound"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHSWRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithSWResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_RESOURCECONFIGILLEGAL = "InvalidParameterValue.ResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_TOPICNOTFOUND = "InvalidParameterValue.TopicNotFound"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDGOOSEFSCONFIG = "InvalidParameterValue.UnsupportedGooseFSConfig"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDMULTICBSSTORAGE = "InvalidParameterValue.UnsupportedMultiCBSStorage"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGSTATUSNOTSUPPORTWHITELISTGPUTYPE = "OperationDenied.BillingStatusNotSupportWhitelistGPUType"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NETWORKCIDRILLEGAL = "OperationDenied.NetworkCidrIllegal"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_NOTSUPPORTCUSTOMRESOURCE = "OperationDenied.NotSupportCustomResource"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_UNAUTHORIZEDOPERATION = "OperationDenied.UnauthorizedOperation"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCEINSUFFICIENT_SSHPORTISCONSUMEDUP = "ResourceInsufficient.SSHPortIsConsumedUp"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateNotebook(request *CreateNotebookRequest) (response *CreateNotebookResponse, err error) {
    return c.CreateNotebookWithContext(context.Background(), request)
}

// CreateNotebook
// 创建Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_FREEZEBILLFAILED = "FailedOperation.FreezeBillFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CREATECUSTOMSECRETFAILED = "InternalError.CreateCustomSecretFailed"
//  INTERNALERROR_DELETECUSTOMSECRETFAILED = "InternalError.DeleteCustomSecretFailed"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_CODEREPODUPLICATED = "InvalidParameterValue.CodeRepoDuplicated"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_GETGOOSEFSFAILED = "InvalidParameterValue.GetGooseFSFailed"
//  INVALIDPARAMETERVALUE_GOOSEFSCONFIGCANNOTEMPTY = "InvalidParameterValue.GooseFSConfigCannotEmpty"
//  INVALIDPARAMETERVALUE_GOOSEFSNOTEXIST = "InvalidParameterValue.GooseFSNotExist"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_INVALIDIMAGENAME = "InvalidParameterValue.InvalidImageName"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_LIFECYCLENOTFOUND = "InvalidParameterValue.LifecycleNotFound"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHSWRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithSWResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_RESOURCECONFIGILLEGAL = "InvalidParameterValue.ResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_TOPICNOTFOUND = "InvalidParameterValue.TopicNotFound"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDGOOSEFSCONFIG = "InvalidParameterValue.UnsupportedGooseFSConfig"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDMULTICBSSTORAGE = "InvalidParameterValue.UnsupportedMultiCBSStorage"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGSTATUSNOTSUPPORTWHITELISTGPUTYPE = "OperationDenied.BillingStatusNotSupportWhitelistGPUType"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NETWORKCIDRILLEGAL = "OperationDenied.NetworkCidrIllegal"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_NOTSUPPORTCUSTOMRESOURCE = "OperationDenied.NotSupportCustomResource"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_UNAUTHORIZEDOPERATION = "OperationDenied.UnauthorizedOperation"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCEINSUFFICIENT_SSHPORTISCONSUMEDUP = "ResourceInsufficient.SSHPortIsConsumedUp"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateNotebookWithContext(ctx context.Context, request *CreateNotebookRequest) (response *CreateNotebookResponse, err error) {
    if request == nil {
        request = NewCreateNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewCreateNotebookImageRequest() (request *CreateNotebookImageRequest) {
    request = &CreateNotebookImageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateNotebookImage")
    
    
    return
}

func NewCreateNotebookImageResponse() (response *CreateNotebookImageResponse) {
    response = &CreateNotebookImageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateNotebookImage
// 保存镜像
//
// 可能返回的错误码:
//  FAILEDOPERATION_CREATEIMAGEFAILED = "FailedOperation.CreateImageFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_NOTSUPPORTEDTOCREATEIMAGE = "FailedOperation.NotSupportedToCreateImage"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateNotebookImage(request *CreateNotebookImageRequest) (response *CreateNotebookImageResponse, err error) {
    return c.CreateNotebookImageWithContext(context.Background(), request)
}

// CreateNotebookImage
// 保存镜像
//
// 可能返回的错误码:
//  FAILEDOPERATION_CREATEIMAGEFAILED = "FailedOperation.CreateImageFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_NOTSUPPORTEDTOCREATEIMAGE = "FailedOperation.NotSupportedToCreateImage"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateNotebookImageWithContext(ctx context.Context, request *CreateNotebookImageRequest) (response *CreateNotebookImageResponse, err error) {
    if request == nil {
        request = NewCreateNotebookImageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateNotebookImage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateNotebookImage require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateNotebookImageResponse()
    err = c.Send(request, response)
    return
}

func NewCreateObjectiveEvaluationRequest() (request *CreateObjectiveEvaluationRequest) {
    request = &CreateObjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateObjectiveEvaluation")
    
    
    return
}

func NewCreateObjectiveEvaluationResponse() (response *CreateObjectiveEvaluationResponse) {
    response = &CreateObjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateObjectiveEvaluation
// 创建客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateObjectiveEvaluation(request *CreateObjectiveEvaluationRequest) (response *CreateObjectiveEvaluationResponse, err error) {
    return c.CreateObjectiveEvaluationWithContext(context.Background(), request)
}

// CreateObjectiveEvaluation
// 创建客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateObjectiveEvaluationWithContext(ctx context.Context, request *CreateObjectiveEvaluationRequest) (response *CreateObjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewCreateObjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateObjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateObjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateObjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewCreateObjectiveEvaluationDraftRequest() (request *CreateObjectiveEvaluationDraftRequest) {
    request = &CreateObjectiveEvaluationDraftRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateObjectiveEvaluationDraft")
    
    
    return
}

func NewCreateObjectiveEvaluationDraftResponse() (response *CreateObjectiveEvaluationDraftResponse) {
    response = &CreateObjectiveEvaluationDraftResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateObjectiveEvaluationDraft
// 创建客观评测草稿
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateObjectiveEvaluationDraft(request *CreateObjectiveEvaluationDraftRequest) (response *CreateObjectiveEvaluationDraftResponse, err error) {
    return c.CreateObjectiveEvaluationDraftWithContext(context.Background(), request)
}

// CreateObjectiveEvaluationDraft
// 创建客观评测草稿
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateObjectiveEvaluationDraftWithContext(ctx context.Context, request *CreateObjectiveEvaluationDraftRequest) (response *CreateObjectiveEvaluationDraftResponse, err error) {
    if request == nil {
        request = NewCreateObjectiveEvaluationDraftRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateObjectiveEvaluationDraft")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateObjectiveEvaluationDraft require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateObjectiveEvaluationDraftResponse()
    err = c.Send(request, response)
    return
}

func NewCreatePerformanceEvaluationRequest() (request *CreatePerformanceEvaluationRequest) {
    request = &CreatePerformanceEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreatePerformanceEvaluation")
    
    
    return
}

func NewCreatePerformanceEvaluationResponse() (response *CreatePerformanceEvaluationResponse) {
    response = &CreatePerformanceEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreatePerformanceEvaluation
// 创建性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreatePerformanceEvaluation(request *CreatePerformanceEvaluationRequest) (response *CreatePerformanceEvaluationResponse, err error) {
    return c.CreatePerformanceEvaluationWithContext(context.Background(), request)
}

// CreatePerformanceEvaluation
// 创建性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreatePerformanceEvaluationWithContext(ctx context.Context, request *CreatePerformanceEvaluationRequest) (response *CreatePerformanceEvaluationResponse, err error) {
    if request == nil {
        request = NewCreatePerformanceEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreatePerformanceEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreatePerformanceEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreatePerformanceEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewCreatePresignedNotebookUrlRequest() (request *CreatePresignedNotebookUrlRequest) {
    request = &CreatePresignedNotebookUrlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreatePresignedNotebookUrl")
    
    
    return
}

func NewCreatePresignedNotebookUrlResponse() (response *CreatePresignedNotebookUrlResponse) {
    response = &CreatePresignedNotebookUrlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreatePresignedNotebookUrl
// 生成Notebook访问链接
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PODIPNOTFOUND = "FailedOperation.PodIpNotFound"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) CreatePresignedNotebookUrl(request *CreatePresignedNotebookUrlRequest) (response *CreatePresignedNotebookUrlResponse, err error) {
    return c.CreatePresignedNotebookUrlWithContext(context.Background(), request)
}

// CreatePresignedNotebookUrl
// 生成Notebook访问链接
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PODIPNOTFOUND = "FailedOperation.PodIpNotFound"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) CreatePresignedNotebookUrlWithContext(ctx context.Context, request *CreatePresignedNotebookUrlRequest) (response *CreatePresignedNotebookUrlResponse, err error) {
    if request == nil {
        request = NewCreatePresignedNotebookUrlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreatePresignedNotebookUrl")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreatePresignedNotebookUrl require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreatePresignedNotebookUrlResponse()
    err = c.Send(request, response)
    return
}

func NewCreateRoleRequest() (request *CreateRoleRequest) {
    request = &CreateRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateRole")
    
    
    return
}

func NewCreateRoleResponse() (response *CreateRoleResponse) {
    response = &CreateRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateRole
// 创建自定义角色
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PODIPNOTFOUND = "FailedOperation.PodIpNotFound"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) CreateRole(request *CreateRoleRequest) (response *CreateRoleResponse, err error) {
    return c.CreateRoleWithContext(context.Background(), request)
}

// CreateRole
// 创建自定义角色
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PODIPNOTFOUND = "FailedOperation.PodIpNotFound"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) CreateRoleWithContext(ctx context.Context, request *CreateRoleRequest) (response *CreateRoleResponse, err error) {
    if request == nil {
        request = NewCreateRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateRoleResponse()
    err = c.Send(request, response)
    return
}

func NewCreateSubjectiveEvaluationRequest() (request *CreateSubjectiveEvaluationRequest) {
    request = &CreateSubjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateSubjectiveEvaluation")
    
    
    return
}

func NewCreateSubjectiveEvaluationResponse() (response *CreateSubjectiveEvaluationResponse) {
    response = &CreateSubjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateSubjectiveEvaluation
// 创建主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateSubjectiveEvaluation(request *CreateSubjectiveEvaluationRequest) (response *CreateSubjectiveEvaluationResponse, err error) {
    return c.CreateSubjectiveEvaluationWithContext(context.Background(), request)
}

// CreateSubjectiveEvaluation
// 创建主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateSubjectiveEvaluationWithContext(ctx context.Context, request *CreateSubjectiveEvaluationRequest) (response *CreateSubjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewCreateSubjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateSubjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateSubjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateSubjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTrainingModelRequest() (request *CreateTrainingModelRequest) {
    request = &CreateTrainingModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateTrainingModel")
    
    
    return
}

func NewCreateTrainingModelResponse() (response *CreateTrainingModelResponse) {
    response = &CreateTrainingModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTrainingModel
// 导入模型
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_MOVEMODELDIRFAILED = "FailedOperation.MoveModelDirFailed"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateTrainingModel(request *CreateTrainingModelRequest) (response *CreateTrainingModelResponse, err error) {
    return c.CreateTrainingModelWithContext(context.Background(), request)
}

// CreateTrainingModel
// 导入模型
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_MOVEMODELDIRFAILED = "FailedOperation.MoveModelDirFailed"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateTrainingModelWithContext(ctx context.Context, request *CreateTrainingModelRequest) (response *CreateTrainingModelResponse, err error) {
    if request == nil {
        request = NewCreateTrainingModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateTrainingModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTrainingModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTrainingModelResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTrainingTaskRequest() (request *CreateTrainingTaskRequest) {
    request = &CreateTrainingTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "CreateTrainingTask")
    
    
    return
}

func NewCreateTrainingTaskResponse() (response *CreateTrainingTaskResponse) {
    response = &CreateTrainingTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTrainingTask
// 创建模型训练任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATENAMETASKISCREATING = "FailedOperation.DuplicateNameTaskIsCreating"
//  FAILEDOPERATION_FREEZEBILLFAILED = "FailedOperation.FreezeBillFailed"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  INTERNALERROR_CFSNOTFOUND = "InternalError.CFSNotFound"
//  INTERNALERROR_CHECKFSPATHACCESSIBILITYFAILED = "InternalError.CheckFSPathAccessibilityFailed"
//  INTERNALERROR_CREATETCRINSTANCETOKENFAILED = "InternalError.CreateTcrInstanceTokenFailed"
//  INTERNALERROR_GETCFSFILESYSTEMSFAILED = "InternalError.GetCFSFileSystemsFailed"
//  INTERNALERROR_GETCFSMOUNTINFOFAILED = "InternalError.GetCFSMountInfoFailed"
//  INTERNALERROR_QUERYHDFSINFOFAILED = "InternalError.QueryHDFSInfoFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYVPCINFOFAILED = "InternalError.QueryVPCInfoFailed"
//  INTERNALERROR_VALIDATECREATETASKFAILED = "InternalError.ValidateCreateTaskFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_AIMARKETOUTPUTCONFIGEMPTY = "InvalidParameterValue.AIMarketOutputConfigEmpty"
//  INVALIDPARAMETERVALUE_AIMARKETPUBLICALGOVERSIONNOTEXIST = "InvalidParameterValue.AIMarketPublicAlgoVersionNotExist"
//  INVALIDPARAMETERVALUE_BACKOFFLIMITILLEGAL = "InvalidParameterValue.BackOffLimitIllegal"
//  INVALIDPARAMETERVALUE_BACKOFFLIMITNOTSUPPORT = "InvalidParameterValue.BackOffLimitNotSupport"
//  INVALIDPARAMETERVALUE_COSPATHNOTEXIST = "InvalidParameterValue.CosPathNotExist"
//  INVALIDPARAMETERVALUE_DATASETNUMLIMITEXCEEDED = "InvalidParameterValue.DatasetNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_FSPATHINACCESSIBLE = "InvalidParameterValue.FSPathInaccessible"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_GETGOOSEFSFAILED = "InvalidParameterValue.GetGooseFSFailed"
//  INVALIDPARAMETERVALUE_GOOSEFSNOTEXIST = "InvalidParameterValue.GooseFSNotExist"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  INVALIDPARAMETERVALUE_IMAGENOTFOUND = "InvalidParameterValue.ImageNotFound"
//  INVALIDPARAMETERVALUE_NOTALLOW = "InvalidParameterValue.NotAllow"
//  INVALIDPARAMETERVALUE_PARAMLENGTHEXCEEDLIMIT = "InvalidParameterValue.ParamLengthExceedLimit"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_QUERYVPCINFOFAILED = "InvalidParameterValue.QueryVPCInfoFailed"
//  INVALIDPARAMETERVALUE_RDMACONFIGILLEGAL = "InvalidParameterValue.RDMAConfigIllegal"
//  INVALIDPARAMETERVALUE_RESOURCECONFIGILLEGAL = "InvalidParameterValue.ResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_TAIJIRESOURCECONFIGILLEGAL = "InvalidParameterValue.TAIJIResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDDATACONFIG = "InvalidParameterValue.UnsupportedDataConfig"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGEXCEPTION = "OperationDenied.BillingException"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NETWORKCIDRILLEGAL = "OperationDenied.NetworkCidrIllegal"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_SUBNETILLEGAL = "OperationDenied.SubnetIllegal"
//  OPERATIONDENIED_TAIJIAPPLICATIONGROUPINSUFFICIENT = "OperationDenied.TAIJIApplicationGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND_CFSNOTFOUND = "ResourceNotFound.CfsNotFound"
//  RESOURCENOTFOUND_VPCNOTFOUND = "ResourceNotFound.VPCNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateTrainingTask(request *CreateTrainingTaskRequest) (response *CreateTrainingTaskResponse, err error) {
    return c.CreateTrainingTaskWithContext(context.Background(), request)
}

// CreateTrainingTask
// 创建模型训练任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATENAMETASKISCREATING = "FailedOperation.DuplicateNameTaskIsCreating"
//  FAILEDOPERATION_FREEZEBILLFAILED = "FailedOperation.FreezeBillFailed"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  INTERNALERROR_CFSNOTFOUND = "InternalError.CFSNotFound"
//  INTERNALERROR_CHECKFSPATHACCESSIBILITYFAILED = "InternalError.CheckFSPathAccessibilityFailed"
//  INTERNALERROR_CREATETCRINSTANCETOKENFAILED = "InternalError.CreateTcrInstanceTokenFailed"
//  INTERNALERROR_GETCFSFILESYSTEMSFAILED = "InternalError.GetCFSFileSystemsFailed"
//  INTERNALERROR_GETCFSMOUNTINFOFAILED = "InternalError.GetCFSMountInfoFailed"
//  INTERNALERROR_QUERYHDFSINFOFAILED = "InternalError.QueryHDFSInfoFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYVPCINFOFAILED = "InternalError.QueryVPCInfoFailed"
//  INTERNALERROR_VALIDATECREATETASKFAILED = "InternalError.ValidateCreateTaskFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_AIMARKETOUTPUTCONFIGEMPTY = "InvalidParameterValue.AIMarketOutputConfigEmpty"
//  INVALIDPARAMETERVALUE_AIMARKETPUBLICALGOVERSIONNOTEXIST = "InvalidParameterValue.AIMarketPublicAlgoVersionNotExist"
//  INVALIDPARAMETERVALUE_BACKOFFLIMITILLEGAL = "InvalidParameterValue.BackOffLimitIllegal"
//  INVALIDPARAMETERVALUE_BACKOFFLIMITNOTSUPPORT = "InvalidParameterValue.BackOffLimitNotSupport"
//  INVALIDPARAMETERVALUE_COSPATHNOTEXIST = "InvalidParameterValue.CosPathNotExist"
//  INVALIDPARAMETERVALUE_DATASETNUMLIMITEXCEEDED = "InvalidParameterValue.DatasetNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_FSPATHINACCESSIBLE = "InvalidParameterValue.FSPathInaccessible"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_GETGOOSEFSFAILED = "InvalidParameterValue.GetGooseFSFailed"
//  INVALIDPARAMETERVALUE_GOOSEFSNOTEXIST = "InvalidParameterValue.GooseFSNotExist"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  INVALIDPARAMETERVALUE_IMAGENOTFOUND = "InvalidParameterValue.ImageNotFound"
//  INVALIDPARAMETERVALUE_NOTALLOW = "InvalidParameterValue.NotAllow"
//  INVALIDPARAMETERVALUE_PARAMLENGTHEXCEEDLIMIT = "InvalidParameterValue.ParamLengthExceedLimit"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_QUERYVPCINFOFAILED = "InvalidParameterValue.QueryVPCInfoFailed"
//  INVALIDPARAMETERVALUE_RDMACONFIGILLEGAL = "InvalidParameterValue.RDMAConfigIllegal"
//  INVALIDPARAMETERVALUE_RESOURCECONFIGILLEGAL = "InvalidParameterValue.ResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_TAIJIRESOURCECONFIGILLEGAL = "InvalidParameterValue.TAIJIResourceConfigIllegal"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDDATACONFIG = "InvalidParameterValue.UnsupportedDataConfig"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGEXCEPTION = "OperationDenied.BillingException"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NETWORKCIDRILLEGAL = "OperationDenied.NetworkCidrIllegal"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_SUBNETILLEGAL = "OperationDenied.SubnetIllegal"
//  OPERATIONDENIED_TAIJIAPPLICATIONGROUPINSUFFICIENT = "OperationDenied.TAIJIApplicationGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND_CFSNOTFOUND = "ResourceNotFound.CfsNotFound"
//  RESOURCENOTFOUND_VPCNOTFOUND = "ResourceNotFound.VPCNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateTrainingTaskWithContext(ctx context.Context, request *CreateTrainingTaskRequest) (response *CreateTrainingTaskResponse, err error) {
    if request == nil {
        request = NewCreateTrainingTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "CreateTrainingTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTrainingTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTrainingTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAggregatedMetricConfigRequest() (request *DeleteAggregatedMetricConfigRequest) {
    request = &DeleteAggregatedMetricConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteAggregatedMetricConfig")
    
    
    return
}

func NewDeleteAggregatedMetricConfigResponse() (response *DeleteAggregatedMetricConfigResponse) {
    response = &DeleteAggregatedMetricConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAggregatedMetricConfig
// 删除聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteAggregatedMetricConfig(request *DeleteAggregatedMetricConfigRequest) (response *DeleteAggregatedMetricConfigResponse, err error) {
    return c.DeleteAggregatedMetricConfigWithContext(context.Background(), request)
}

// DeleteAggregatedMetricConfig
// 删除聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteAggregatedMetricConfigWithContext(ctx context.Context, request *DeleteAggregatedMetricConfigRequest) (response *DeleteAggregatedMetricConfigResponse, err error) {
    if request == nil {
        request = NewDeleteAggregatedMetricConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteAggregatedMetricConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAggregatedMetricConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAggregatedMetricConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteBaselineRequest() (request *DeleteBaselineRequest) {
    request = &DeleteBaselineRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteBaseline")
    
    
    return
}

func NewDeleteBaselineResponse() (response *DeleteBaselineResponse) {
    response = &DeleteBaselineResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteBaseline
// 删除基线标准
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteBaseline(request *DeleteBaselineRequest) (response *DeleteBaselineResponse, err error) {
    return c.DeleteBaselineWithContext(context.Background(), request)
}

// DeleteBaseline
// 删除基线标准
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteBaselineWithContext(ctx context.Context, request *DeleteBaselineRequest) (response *DeleteBaselineResponse, err error) {
    if request == nil {
        request = NewDeleteBaselineRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteBaseline")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteBaseline require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteBaselineResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteBillingResourceGroupRequest() (request *DeleteBillingResourceGroupRequest) {
    request = &DeleteBillingResourceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteBillingResourceGroup")
    
    
    return
}

func NewDeleteBillingResourceGroupResponse() (response *DeleteBillingResourceGroupResponse) {
    response = &DeleteBillingResourceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteBillingResourceGroup
// 删除资源组，支持场景：资源组下节点不存在部署中，运行中，释放中状态
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_RESOURCEINUSING = "FailedOperation.ResourceInUsing"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteBillingResourceGroup(request *DeleteBillingResourceGroupRequest) (response *DeleteBillingResourceGroupResponse, err error) {
    return c.DeleteBillingResourceGroupWithContext(context.Background(), request)
}

// DeleteBillingResourceGroup
// 删除资源组，支持场景：资源组下节点不存在部署中，运行中，释放中状态
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_RESOURCEINUSING = "FailedOperation.ResourceInUsing"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteBillingResourceGroupWithContext(ctx context.Context, request *DeleteBillingResourceGroupRequest) (response *DeleteBillingResourceGroupResponse, err error) {
    if request == nil {
        request = NewDeleteBillingResourceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteBillingResourceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteBillingResourceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteBillingResourceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDataSourceRequest() (request *DeleteDataSourceRequest) {
    request = &DeleteDataSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteDataSource")
    
    
    return
}

func NewDeleteDataSourceResponse() (response *DeleteDataSourceResponse) {
    response = &DeleteDataSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDataSource
// 删除数据源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_RESOURCEINUSING = "FailedOperation.ResourceInUsing"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteDataSource(request *DeleteDataSourceRequest) (response *DeleteDataSourceResponse, err error) {
    return c.DeleteDataSourceWithContext(context.Background(), request)
}

// DeleteDataSource
// 删除数据源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_RESOURCEINUSING = "FailedOperation.ResourceInUsing"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteDataSourceWithContext(ctx context.Context, request *DeleteDataSourceRequest) (response *DeleteDataSourceResponse, err error) {
    if request == nil {
        request = NewDeleteDataSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteDataSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDataSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDataSourceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDatasetRequest() (request *DeleteDatasetRequest) {
    request = &DeleteDatasetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteDataset")
    
    
    return
}

func NewDeleteDatasetResponse() (response *DeleteDatasetResponse) {
    response = &DeleteDatasetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDataset
// 删除数据集
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteDataset(request *DeleteDatasetRequest) (response *DeleteDatasetResponse, err error) {
    return c.DeleteDatasetWithContext(context.Background(), request)
}

// DeleteDataset
// 删除数据集
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteDatasetWithContext(ctx context.Context, request *DeleteDatasetRequest) (response *DeleteDatasetResponse, err error) {
    if request == nil {
        request = NewDeleteDatasetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteDataset")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDataset require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDatasetResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEvaluationCustomSpecRequest() (request *DeleteEvaluationCustomSpecRequest) {
    request = &DeleteEvaluationCustomSpecRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteEvaluationCustomSpec")
    
    
    return
}

func NewDeleteEvaluationCustomSpecResponse() (response *DeleteEvaluationCustomSpecResponse) {
    response = &DeleteEvaluationCustomSpecResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEvaluationCustomSpec
// 删除评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteEvaluationCustomSpec(request *DeleteEvaluationCustomSpecRequest) (response *DeleteEvaluationCustomSpecResponse, err error) {
    return c.DeleteEvaluationCustomSpecWithContext(context.Background(), request)
}

// DeleteEvaluationCustomSpec
// 删除评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DeleteEvaluationCustomSpecWithContext(ctx context.Context, request *DeleteEvaluationCustomSpecRequest) (response *DeleteEvaluationCustomSpecResponse, err error) {
    if request == nil {
        request = NewDeleteEvaluationCustomSpecRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteEvaluationCustomSpec")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEvaluationCustomSpec require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEvaluationCustomSpecResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEvaluationJudgeTemplateRequest() (request *DeleteEvaluationJudgeTemplateRequest) {
    request = &DeleteEvaluationJudgeTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteEvaluationJudgeTemplate")
    
    
    return
}

func NewDeleteEvaluationJudgeTemplateResponse() (response *DeleteEvaluationJudgeTemplateResponse) {
    response = &DeleteEvaluationJudgeTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEvaluationJudgeTemplate
// 删除评测打分模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationJudgeTemplate(request *DeleteEvaluationJudgeTemplateRequest) (response *DeleteEvaluationJudgeTemplateResponse, err error) {
    return c.DeleteEvaluationJudgeTemplateWithContext(context.Background(), request)
}

// DeleteEvaluationJudgeTemplate
// 删除评测打分模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationJudgeTemplateWithContext(ctx context.Context, request *DeleteEvaluationJudgeTemplateRequest) (response *DeleteEvaluationJudgeTemplateResponse, err error) {
    if request == nil {
        request = NewDeleteEvaluationJudgeTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteEvaluationJudgeTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEvaluationJudgeTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEvaluationJudgeTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEvaluationModelInfoRequest() (request *DeleteEvaluationModelInfoRequest) {
    request = &DeleteEvaluationModelInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteEvaluationModelInfo")
    
    
    return
}

func NewDeleteEvaluationModelInfoResponse() (response *DeleteEvaluationModelInfoResponse) {
    response = &DeleteEvaluationModelInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEvaluationModelInfo
// 按供应商删除待评测模型服务配置，并同步删除其下所属模型
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationModelInfo(request *DeleteEvaluationModelInfoRequest) (response *DeleteEvaluationModelInfoResponse, err error) {
    return c.DeleteEvaluationModelInfoWithContext(context.Background(), request)
}

// DeleteEvaluationModelInfo
// 按供应商删除待评测模型服务配置，并同步删除其下所属模型
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationModelInfoWithContext(ctx context.Context, request *DeleteEvaluationModelInfoRequest) (response *DeleteEvaluationModelInfoResponse, err error) {
    if request == nil {
        request = NewDeleteEvaluationModelInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteEvaluationModelInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEvaluationModelInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEvaluationModelInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEvaluationSetRequest() (request *DeleteEvaluationSetRequest) {
    request = &DeleteEvaluationSetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteEvaluationSet")
    
    
    return
}

func NewDeleteEvaluationSetResponse() (response *DeleteEvaluationSetResponse) {
    response = &DeleteEvaluationSetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEvaluationSet
// 删除评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationSet(request *DeleteEvaluationSetRequest) (response *DeleteEvaluationSetResponse, err error) {
    return c.DeleteEvaluationSetWithContext(context.Background(), request)
}

// DeleteEvaluationSet
// 删除评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationSetWithContext(ctx context.Context, request *DeleteEvaluationSetRequest) (response *DeleteEvaluationSetResponse, err error) {
    if request == nil {
        request = NewDeleteEvaluationSetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteEvaluationSet")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEvaluationSet require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEvaluationSetResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEvaluationTemplateRequest() (request *DeleteEvaluationTemplateRequest) {
    request = &DeleteEvaluationTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteEvaluationTemplate")
    
    
    return
}

func NewDeleteEvaluationTemplateResponse() (response *DeleteEvaluationTemplateResponse) {
    response = &DeleteEvaluationTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEvaluationTemplate
// 删除评测模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationTemplate(request *DeleteEvaluationTemplateRequest) (response *DeleteEvaluationTemplateResponse, err error) {
    return c.DeleteEvaluationTemplateWithContext(context.Background(), request)
}

// DeleteEvaluationTemplate
// 删除评测模板
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteEvaluationTemplateWithContext(ctx context.Context, request *DeleteEvaluationTemplateRequest) (response *DeleteEvaluationTemplateResponse, err error) {
    if request == nil {
        request = NewDeleteEvaluationTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteEvaluationTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEvaluationTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEvaluationTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteExportRequest() (request *DeleteExportRequest) {
    request = &DeleteExportRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteExport")
    
    
    return
}

func NewDeleteExportResponse() (response *DeleteExportResponse) {
    response = &DeleteExportResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteExport
// 删除任务式建模训练任务，Notebook，在线服务和批量预测任务日志导出任务API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteExport(request *DeleteExportRequest) (response *DeleteExportResponse, err error) {
    return c.DeleteExportWithContext(context.Background(), request)
}

// DeleteExport
// 删除任务式建模训练任务，Notebook，在线服务和批量预测任务日志导出任务API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteExportWithContext(ctx context.Context, request *DeleteExportRequest) (response *DeleteExportResponse, err error) {
    if request == nil {
        request = NewDeleteExportRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteExport")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteExport require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteExportResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteModelServiceRequest() (request *DeleteModelServiceRequest) {
    request = &DeleteModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteModelService")
    
    
    return
}

func NewDeleteModelServiceResponse() (response *DeleteModelServiceResponse) {
    response = &DeleteModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteModelService
// 根据服务id删除模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteModelService(request *DeleteModelServiceRequest) (response *DeleteModelServiceResponse, err error) {
    return c.DeleteModelServiceWithContext(context.Background(), request)
}

// DeleteModelService
// 根据服务id删除模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteModelServiceWithContext(ctx context.Context, request *DeleteModelServiceRequest) (response *DeleteModelServiceResponse, err error) {
    if request == nil {
        request = NewDeleteModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteModelServiceAuthTokenRequest() (request *DeleteModelServiceAuthTokenRequest) {
    request = &DeleteModelServiceAuthTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteModelServiceAuthToken")
    
    
    return
}

func NewDeleteModelServiceAuthTokenResponse() (response *DeleteModelServiceAuthTokenResponse) {
    response = &DeleteModelServiceAuthTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteModelServiceAuthToken
// 删除一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteModelServiceAuthToken(request *DeleteModelServiceAuthTokenRequest) (response *DeleteModelServiceAuthTokenResponse, err error) {
    return c.DeleteModelServiceAuthTokenWithContext(context.Background(), request)
}

// DeleteModelServiceAuthToken
// 删除一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteModelServiceAuthTokenWithContext(ctx context.Context, request *DeleteModelServiceAuthTokenRequest) (response *DeleteModelServiceAuthTokenResponse, err error) {
    if request == nil {
        request = NewDeleteModelServiceAuthTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteModelServiceAuthToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteModelServiceAuthToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteModelServiceAuthTokenResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteModelServiceGroupRequest() (request *DeleteModelServiceGroupRequest) {
    request = &DeleteModelServiceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteModelServiceGroup")
    
    
    return
}

func NewDeleteModelServiceGroupResponse() (response *DeleteModelServiceGroupResponse) {
    response = &DeleteModelServiceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteModelServiceGroup
// 根据服务组id删除服务组下所有模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteModelServiceGroup(request *DeleteModelServiceGroupRequest) (response *DeleteModelServiceGroupResponse, err error) {
    return c.DeleteModelServiceGroupWithContext(context.Background(), request)
}

// DeleteModelServiceGroup
// 根据服务组id删除服务组下所有模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteModelServiceGroupWithContext(ctx context.Context, request *DeleteModelServiceGroupRequest) (response *DeleteModelServiceGroupResponse, err error) {
    if request == nil {
        request = NewDeleteModelServiceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteModelServiceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteModelServiceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteModelServiceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteMountLimitRequest() (request *DeleteMountLimitRequest) {
    request = &DeleteMountLimitRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteMountLimit")
    
    
    return
}

func NewDeleteMountLimitResponse() (response *DeleteMountLimitResponse) {
    response = &DeleteMountLimitResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteMountLimit
// 删除挂载限制。注意：删除挂载限制后，该存储对应的所有数据源也会被删除
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteMountLimit(request *DeleteMountLimitRequest) (response *DeleteMountLimitResponse, err error) {
    return c.DeleteMountLimitWithContext(context.Background(), request)
}

// DeleteMountLimit
// 删除挂载限制。注意：删除挂载限制后，该存储对应的所有数据源也会被删除
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteMountLimitWithContext(ctx context.Context, request *DeleteMountLimitRequest) (response *DeleteMountLimitResponse, err error) {
    if request == nil {
        request = NewDeleteMountLimitRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteMountLimit")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteMountLimit require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteMountLimitResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteNotebookRequest() (request *DeleteNotebookRequest) {
    request = &DeleteNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteNotebook")
    
    
    return
}

func NewDeleteNotebookResponse() (response *DeleteNotebookResponse) {
    response = &DeleteNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteNotebook
// 删除Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DELETENOTEBOOKSTORAGEFAILED = "FailedOperation.DeleteNotebookStorageFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_RELEASESSHPORTFAILED = "FailedOperation.ReleaseSSHPortFailed"
//  FAILEDOPERATION_UNBINDINGTAGSFAILED = "FailedOperation.UnBindingTagsFailed"
//  FAILEDOPERATION_UNSUBMITNOTALLOWTOSTOP = "FailedOperation.UnSubmitNotAllowToStop"
//  FAILEDOPERATION_UNFREEZEBILLFAILED = "FailedOperation.UnfreezeBillFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteNotebook(request *DeleteNotebookRequest) (response *DeleteNotebookResponse, err error) {
    return c.DeleteNotebookWithContext(context.Background(), request)
}

// DeleteNotebook
// 删除Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DELETENOTEBOOKSTORAGEFAILED = "FailedOperation.DeleteNotebookStorageFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_RELEASESSHPORTFAILED = "FailedOperation.ReleaseSSHPortFailed"
//  FAILEDOPERATION_UNBINDINGTAGSFAILED = "FailedOperation.UnBindingTagsFailed"
//  FAILEDOPERATION_UNSUBMITNOTALLOWTOSTOP = "FailedOperation.UnSubmitNotAllowToStop"
//  FAILEDOPERATION_UNFREEZEBILLFAILED = "FailedOperation.UnfreezeBillFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteNotebookWithContext(ctx context.Context, request *DeleteNotebookRequest) (response *DeleteNotebookResponse, err error) {
    if request == nil {
        request = NewDeleteNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteObjectiveEvaluationRequest() (request *DeleteObjectiveEvaluationRequest) {
    request = &DeleteObjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteObjectiveEvaluation")
    
    
    return
}

func NewDeleteObjectiveEvaluationResponse() (response *DeleteObjectiveEvaluationResponse) {
    response = &DeleteObjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteObjectiveEvaluation
// 删除客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteObjectiveEvaluation(request *DeleteObjectiveEvaluationRequest) (response *DeleteObjectiveEvaluationResponse, err error) {
    return c.DeleteObjectiveEvaluationWithContext(context.Background(), request)
}

// DeleteObjectiveEvaluation
// 删除客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteObjectiveEvaluationWithContext(ctx context.Context, request *DeleteObjectiveEvaluationRequest) (response *DeleteObjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewDeleteObjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteObjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteObjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteObjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDeletePerformanceEvaluationRequest() (request *DeletePerformanceEvaluationRequest) {
    request = &DeletePerformanceEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeletePerformanceEvaluation")
    
    
    return
}

func NewDeletePerformanceEvaluationResponse() (response *DeletePerformanceEvaluationResponse) {
    response = &DeletePerformanceEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeletePerformanceEvaluation
// 删除性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeletePerformanceEvaluation(request *DeletePerformanceEvaluationRequest) (response *DeletePerformanceEvaluationResponse, err error) {
    return c.DeletePerformanceEvaluationWithContext(context.Background(), request)
}

// DeletePerformanceEvaluation
// 删除性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeletePerformanceEvaluationWithContext(ctx context.Context, request *DeletePerformanceEvaluationRequest) (response *DeletePerformanceEvaluationResponse, err error) {
    if request == nil {
        request = NewDeletePerformanceEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeletePerformanceEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeletePerformanceEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeletePerformanceEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteRoleRequest() (request *DeleteRoleRequest) {
    request = &DeleteRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteRole")
    
    
    return
}

func NewDeleteRoleResponse() (response *DeleteRoleResponse) {
    response = &DeleteRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteRole
// 删除权限角色
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteRole(request *DeleteRoleRequest) (response *DeleteRoleResponse, err error) {
    return c.DeleteRoleWithContext(context.Background(), request)
}

// DeleteRole
// 删除权限角色
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteRoleWithContext(ctx context.Context, request *DeleteRoleRequest) (response *DeleteRoleResponse, err error) {
    if request == nil {
        request = NewDeleteRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteRoleResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteSubjectiveEvaluationRequest() (request *DeleteSubjectiveEvaluationRequest) {
    request = &DeleteSubjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteSubjectiveEvaluation")
    
    
    return
}

func NewDeleteSubjectiveEvaluationResponse() (response *DeleteSubjectiveEvaluationResponse) {
    response = &DeleteSubjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteSubjectiveEvaluation
// 删除主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteSubjectiveEvaluation(request *DeleteSubjectiveEvaluationRequest) (response *DeleteSubjectiveEvaluationResponse, err error) {
    return c.DeleteSubjectiveEvaluationWithContext(context.Background(), request)
}

// DeleteSubjectiveEvaluation
// 删除主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteSubjectiveEvaluationWithContext(ctx context.Context, request *DeleteSubjectiveEvaluationRequest) (response *DeleteSubjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewDeleteSubjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteSubjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteSubjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteSubjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTrainingModelRequest() (request *DeleteTrainingModelRequest) {
    request = &DeleteTrainingModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteTrainingModel")
    
    
    return
}

func NewDeleteTrainingModelResponse() (response *DeleteTrainingModelResponse) {
    response = &DeleteTrainingModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTrainingModel
// 删除模型
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NOMODEL = "ResourceNotFound.NoModel"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingModel(request *DeleteTrainingModelRequest) (response *DeleteTrainingModelResponse, err error) {
    return c.DeleteTrainingModelWithContext(context.Background(), request)
}

// DeleteTrainingModel
// 删除模型
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NOMODEL = "ResourceNotFound.NoModel"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingModelWithContext(ctx context.Context, request *DeleteTrainingModelRequest) (response *DeleteTrainingModelResponse, err error) {
    if request == nil {
        request = NewDeleteTrainingModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteTrainingModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTrainingModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTrainingModelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTrainingModelVersionRequest() (request *DeleteTrainingModelVersionRequest) {
    request = &DeleteTrainingModelVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteTrainingModelVersion")
    
    
    return
}

func NewDeleteTrainingModelVersionResponse() (response *DeleteTrainingModelVersionResponse) {
    response = &DeleteTrainingModelVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTrainingModelVersion
// 删除模型版本
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingModelVersion(request *DeleteTrainingModelVersionRequest) (response *DeleteTrainingModelVersionResponse, err error) {
    return c.DeleteTrainingModelVersionWithContext(context.Background(), request)
}

// DeleteTrainingModelVersion
// 删除模型版本
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingModelVersionWithContext(ctx context.Context, request *DeleteTrainingModelVersionRequest) (response *DeleteTrainingModelVersionResponse, err error) {
    if request == nil {
        request = NewDeleteTrainingModelVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteTrainingModelVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTrainingModelVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTrainingModelVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTrainingTaskRequest() (request *DeleteTrainingTaskRequest) {
    request = &DeleteTrainingTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteTrainingTask")
    
    
    return
}

func NewDeleteTrainingTaskResponse() (response *DeleteTrainingTaskResponse) {
    response = &DeleteTrainingTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTrainingTask
// 删除训练任务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingTask(request *DeleteTrainingTaskRequest) (response *DeleteTrainingTaskResponse, err error) {
    return c.DeleteTrainingTaskWithContext(context.Background(), request)
}

// DeleteTrainingTask
// 删除训练任务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DeleteTrainingTaskWithContext(ctx context.Context, request *DeleteTrainingTaskRequest) (response *DeleteTrainingTaskResponse, err error) {
    if request == nil {
        request = NewDeleteTrainingTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteTrainingTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTrainingTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTrainingTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteUploadedAggregatedMetricsFileRequest() (request *DeleteUploadedAggregatedMetricsFileRequest) {
    request = &DeleteUploadedAggregatedMetricsFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteUploadedAggregatedMetricsFile")
    
    
    return
}

func NewDeleteUploadedAggregatedMetricsFileResponse() (response *DeleteUploadedAggregatedMetricsFileResponse) {
    response = &DeleteUploadedAggregatedMetricsFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteUploadedAggregatedMetricsFile
// 删除已上传的聚合指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteUploadedAggregatedMetricsFile(request *DeleteUploadedAggregatedMetricsFileRequest) (response *DeleteUploadedAggregatedMetricsFileResponse, err error) {
    return c.DeleteUploadedAggregatedMetricsFileWithContext(context.Background(), request)
}

// DeleteUploadedAggregatedMetricsFile
// 删除已上传的聚合指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteUploadedAggregatedMetricsFileWithContext(ctx context.Context, request *DeleteUploadedAggregatedMetricsFileRequest) (response *DeleteUploadedAggregatedMetricsFileResponse, err error) {
    if request == nil {
        request = NewDeleteUploadedAggregatedMetricsFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteUploadedAggregatedMetricsFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteUploadedAggregatedMetricsFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteUploadedAggregatedMetricsFileResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteUploadedDatasetMetricsFileRequest() (request *DeleteUploadedDatasetMetricsFileRequest) {
    request = &DeleteUploadedDatasetMetricsFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DeleteUploadedDatasetMetricsFile")
    
    
    return
}

func NewDeleteUploadedDatasetMetricsFileResponse() (response *DeleteUploadedDatasetMetricsFileResponse) {
    response = &DeleteUploadedDatasetMetricsFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteUploadedDatasetMetricsFile
// 删除已上传的指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteUploadedDatasetMetricsFile(request *DeleteUploadedDatasetMetricsFileRequest) (response *DeleteUploadedDatasetMetricsFileResponse, err error) {
    return c.DeleteUploadedDatasetMetricsFileWithContext(context.Background(), request)
}

// DeleteUploadedDatasetMetricsFile
// 删除已上传的指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteUploadedDatasetMetricsFileWithContext(ctx context.Context, request *DeleteUploadedDatasetMetricsFileRequest) (response *DeleteUploadedDatasetMetricsFileResponse, err error) {
    if request == nil {
        request = NewDeleteUploadedDatasetMetricsFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DeleteUploadedDatasetMetricsFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteUploadedDatasetMetricsFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteUploadedDatasetMetricsFileResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAccessRulesRequest() (request *DescribeAccessRulesRequest) {
    request = &DescribeAccessRulesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAccessRules")
    
    
    return
}

func NewDescribeAccessRulesResponse() (response *DescribeAccessRulesResponse) {
    response = &DescribeAccessRulesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAccessRules
// 列取访问权限规则列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAccessRules(request *DescribeAccessRulesRequest) (response *DescribeAccessRulesResponse, err error) {
    return c.DescribeAccessRulesWithContext(context.Background(), request)
}

// DescribeAccessRules
// 列取访问权限规则列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAccessRulesWithContext(ctx context.Context, request *DescribeAccessRulesRequest) (response *DescribeAccessRulesResponse, err error) {
    if request == nil {
        request = NewDescribeAccessRulesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAccessRules")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAccessRules require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAccessRulesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggregatedMetricConfigsRequest() (request *DescribeAggregatedMetricConfigsRequest) {
    request = &DescribeAggregatedMetricConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAggregatedMetricConfigs")
    
    
    return
}

func NewDescribeAggregatedMetricConfigsResponse() (response *DescribeAggregatedMetricConfigsResponse) {
    response = &DescribeAggregatedMetricConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggregatedMetricConfigs
// 获取聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricConfigs(request *DescribeAggregatedMetricConfigsRequest) (response *DescribeAggregatedMetricConfigsResponse, err error) {
    return c.DescribeAggregatedMetricConfigsWithContext(context.Background(), request)
}

// DescribeAggregatedMetricConfigs
// 获取聚合指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricConfigsWithContext(ctx context.Context, request *DescribeAggregatedMetricConfigsRequest) (response *DescribeAggregatedMetricConfigsResponse, err error) {
    if request == nil {
        request = NewDescribeAggregatedMetricConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAggregatedMetricConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggregatedMetricConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggregatedMetricConfigsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggregatedMetricsFilesCredentialRequest() (request *DescribeAggregatedMetricsFilesCredentialRequest) {
    request = &DescribeAggregatedMetricsFilesCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAggregatedMetricsFilesCredential")
    
    
    return
}

func NewDescribeAggregatedMetricsFilesCredentialResponse() (response *DescribeAggregatedMetricsFilesCredentialResponse) {
    response = &DescribeAggregatedMetricsFilesCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggregatedMetricsFilesCredential
// 获取聚合指标配置文件上传密钥
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricsFilesCredential(request *DescribeAggregatedMetricsFilesCredentialRequest) (response *DescribeAggregatedMetricsFilesCredentialResponse, err error) {
    return c.DescribeAggregatedMetricsFilesCredentialWithContext(context.Background(), request)
}

// DescribeAggregatedMetricsFilesCredential
// 获取聚合指标配置文件上传密钥
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricsFilesCredentialWithContext(ctx context.Context, request *DescribeAggregatedMetricsFilesCredentialRequest) (response *DescribeAggregatedMetricsFilesCredentialResponse, err error) {
    if request == nil {
        request = NewDescribeAggregatedMetricsFilesCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAggregatedMetricsFilesCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggregatedMetricsFilesCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggregatedMetricsFilesCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggregatedMetricsOutputFileRequest() (request *DescribeAggregatedMetricsOutputFileRequest) {
    request = &DescribeAggregatedMetricsOutputFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAggregatedMetricsOutputFile")
    
    
    return
}

func NewDescribeAggregatedMetricsOutputFileResponse() (response *DescribeAggregatedMetricsOutputFileResponse) {
    response = &DescribeAggregatedMetricsOutputFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggregatedMetricsOutputFile
// 获取聚合指标对比结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricsOutputFile(request *DescribeAggregatedMetricsOutputFileRequest) (response *DescribeAggregatedMetricsOutputFileResponse, err error) {
    return c.DescribeAggregatedMetricsOutputFileWithContext(context.Background(), request)
}

// DescribeAggregatedMetricsOutputFile
// 获取聚合指标对比结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeAggregatedMetricsOutputFileWithContext(ctx context.Context, request *DescribeAggregatedMetricsOutputFileRequest) (response *DescribeAggregatedMetricsOutputFileResponse, err error) {
    if request == nil {
        request = NewDescribeAggregatedMetricsOutputFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAggregatedMetricsOutputFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggregatedMetricsOutputFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggregatedMetricsOutputFileResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAnnotatedTaskListRequest() (request *DescribeAnnotatedTaskListRequest) {
    request = &DescribeAnnotatedTaskListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAnnotatedTaskList")
    
    
    return
}

func NewDescribeAnnotatedTaskListResponse() (response *DescribeAnnotatedTaskListResponse) {
    response = &DescribeAnnotatedTaskListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAnnotatedTaskList
// 本接口（DescribeAnnotatedTaskList）用于查询用户标注任务详细信息列表；支持各种过滤条件；
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeAnnotatedTaskList(request *DescribeAnnotatedTaskListRequest) (response *DescribeAnnotatedTaskListResponse, err error) {
    return c.DescribeAnnotatedTaskListWithContext(context.Background(), request)
}

// DescribeAnnotatedTaskList
// 本接口（DescribeAnnotatedTaskList）用于查询用户标注任务详细信息列表；支持各种过滤条件；
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeAnnotatedTaskListWithContext(ctx context.Context, request *DescribeAnnotatedTaskListRequest) (response *DescribeAnnotatedTaskListResponse, err error) {
    if request == nil {
        request = NewDescribeAnnotatedTaskListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAnnotatedTaskList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAnnotatedTaskList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAnnotatedTaskListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAvailableSWInstancesRequest() (request *DescribeAvailableSWInstancesRequest) {
    request = &DescribeAvailableSWInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeAvailableSWInstances")
    
    
    return
}

func NewDescribeAvailableSWInstancesResponse() (response *DescribeAvailableSWInstancesResponse) {
    response = &DescribeAvailableSWInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAvailableSWInstances
// 获取可纳管实例
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeAvailableSWInstances(request *DescribeAvailableSWInstancesRequest) (response *DescribeAvailableSWInstancesResponse, err error) {
    return c.DescribeAvailableSWInstancesWithContext(context.Background(), request)
}

// DescribeAvailableSWInstances
// 获取可纳管实例
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeAvailableSWInstancesWithContext(ctx context.Context, request *DescribeAvailableSWInstancesRequest) (response *DescribeAvailableSWInstancesResponse, err error) {
    if request == nil {
        request = NewDescribeAvailableSWInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeAvailableSWInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAvailableSWInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAvailableSWInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBaselineComparisonDataRequest() (request *DescribeBaselineComparisonDataRequest) {
    request = &DescribeBaselineComparisonDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBaselineComparisonData")
    
    
    return
}

func NewDescribeBaselineComparisonDataResponse() (response *DescribeBaselineComparisonDataResponse) {
    response = &DescribeBaselineComparisonDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBaselineComparisonData
// 按已选基线查询可对比的评测项、指标选项和基线指标值；任一基线不存在、无权限或类别为 CAPABILITY 时整体失败，不返回部分结果
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineComparisonData(request *DescribeBaselineComparisonDataRequest) (response *DescribeBaselineComparisonDataResponse, err error) {
    return c.DescribeBaselineComparisonDataWithContext(context.Background(), request)
}

// DescribeBaselineComparisonData
// 按已选基线查询可对比的评测项、指标选项和基线指标值；任一基线不存在、无权限或类别为 CAPABILITY 时整体失败，不返回部分结果
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineComparisonDataWithContext(ctx context.Context, request *DescribeBaselineComparisonDataRequest) (response *DescribeBaselineComparisonDataResponse, err error) {
    if request == nil {
        request = NewDescribeBaselineComparisonDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBaselineComparisonData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBaselineComparisonData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBaselineComparisonDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBaselineComparisonOverviewRequest() (request *DescribeBaselineComparisonOverviewRequest) {
    request = &DescribeBaselineComparisonOverviewRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBaselineComparisonOverview")
    
    
    return
}

func NewDescribeBaselineComparisonOverviewResponse() (response *DescribeBaselineComparisonOverviewResponse) {
    response = &DescribeBaselineComparisonOverviewResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBaselineComparisonOverview
// 查询基线标准模型能力对比的入口概览；不分页，统计和模型摘要覆盖调用方有读取权限的全部可对比基线，只统计类别为 QUALITY 或 EFFICIENCY 的基线
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineComparisonOverview(request *DescribeBaselineComparisonOverviewRequest) (response *DescribeBaselineComparisonOverviewResponse, err error) {
    return c.DescribeBaselineComparisonOverviewWithContext(context.Background(), request)
}

// DescribeBaselineComparisonOverview
// 查询基线标准模型能力对比的入口概览；不分页，统计和模型摘要覆盖调用方有读取权限的全部可对比基线，只统计类别为 QUALITY 或 EFFICIENCY 的基线
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineComparisonOverviewWithContext(ctx context.Context, request *DescribeBaselineComparisonOverviewRequest) (response *DescribeBaselineComparisonOverviewResponse, err error) {
    if request == nil {
        request = NewDescribeBaselineComparisonOverviewRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBaselineComparisonOverview")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBaselineComparisonOverview require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBaselineComparisonOverviewResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBaselineListRequest() (request *DescribeBaselineListRequest) {
    request = &DescribeBaselineListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBaselineList")
    
    
    return
}

func NewDescribeBaselineListResponse() (response *DescribeBaselineListResponse) {
    response = &DescribeBaselineListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBaselineList
// 获取基线标准列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineList(request *DescribeBaselineListRequest) (response *DescribeBaselineListResponse, err error) {
    return c.DescribeBaselineListWithContext(context.Background(), request)
}

// DescribeBaselineList
// 获取基线标准列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBaselineListWithContext(ctx context.Context, request *DescribeBaselineListRequest) (response *DescribeBaselineListResponse, err error) {
    if request == nil {
        request = NewDescribeBaselineListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBaselineList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBaselineList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBaselineListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingPermissionResourceGroupsRequest() (request *DescribeBillingPermissionResourceGroupsRequest) {
    request = &DescribeBillingPermissionResourceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingPermissionResourceGroups")
    
    
    return
}

func NewDescribeBillingPermissionResourceGroupsResponse() (response *DescribeBillingPermissionResourceGroupsResponse) {
    response = &DescribeBillingPermissionResourceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingPermissionResourceGroups
// 获取有权限的资源组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingPermissionResourceGroups(request *DescribeBillingPermissionResourceGroupsRequest) (response *DescribeBillingPermissionResourceGroupsResponse, err error) {
    return c.DescribeBillingPermissionResourceGroupsWithContext(context.Background(), request)
}

// DescribeBillingPermissionResourceGroups
// 获取有权限的资源组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingPermissionResourceGroupsWithContext(ctx context.Context, request *DescribeBillingPermissionResourceGroupsRequest) (response *DescribeBillingPermissionResourceGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeBillingPermissionResourceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingPermissionResourceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingPermissionResourceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingPermissionResourceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceGroupRequest() (request *DescribeBillingResourceGroupRequest) {
    request = &DescribeBillingResourceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceGroup")
    
    
    return
}

func NewDescribeBillingResourceGroupResponse() (response *DescribeBillingResourceGroupResponse) {
    response = &DescribeBillingResourceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceGroup
// 查询资源组节点列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_SERVERROOMQUERYFAILED = "FailedOperation.ServerRoomQueryFailed"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) DescribeBillingResourceGroup(request *DescribeBillingResourceGroupRequest) (response *DescribeBillingResourceGroupResponse, err error) {
    return c.DescribeBillingResourceGroupWithContext(context.Background(), request)
}

// DescribeBillingResourceGroup
// 查询资源组节点列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_SERVERROOMQUERYFAILED = "FailedOperation.ServerRoomQueryFailed"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) DescribeBillingResourceGroupWithContext(ctx context.Context, request *DescribeBillingResourceGroupRequest) (response *DescribeBillingResourceGroupResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceGroupAttachedWorkspacesRequest() (request *DescribeBillingResourceGroupAttachedWorkspacesRequest) {
    request = &DescribeBillingResourceGroupAttachedWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceGroupAttachedWorkspaces")
    
    
    return
}

func NewDescribeBillingResourceGroupAttachedWorkspacesResponse() (response *DescribeBillingResourceGroupAttachedWorkspacesResponse) {
    response = &DescribeBillingResourceGroupAttachedWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceGroupAttachedWorkspaces
// 查询资源组关联的工作空间列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_SERVERROOMQUERYFAILED = "FailedOperation.ServerRoomQueryFailed"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) DescribeBillingResourceGroupAttachedWorkspaces(request *DescribeBillingResourceGroupAttachedWorkspacesRequest) (response *DescribeBillingResourceGroupAttachedWorkspacesResponse, err error) {
    return c.DescribeBillingResourceGroupAttachedWorkspacesWithContext(context.Background(), request)
}

// DescribeBillingResourceGroupAttachedWorkspaces
// 查询资源组关联的工作空间列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_SERVERROOMQUERYFAILED = "FailedOperation.ServerRoomQueryFailed"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) DescribeBillingResourceGroupAttachedWorkspacesWithContext(ctx context.Context, request *DescribeBillingResourceGroupAttachedWorkspacesRequest) (response *DescribeBillingResourceGroupAttachedWorkspacesResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceGroupAttachedWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceGroupAttachedWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceGroupAttachedWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceGroupAttachedWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceGroupRunningJobsRequest() (request *DescribeBillingResourceGroupRunningJobsRequest) {
    request = &DescribeBillingResourceGroupRunningJobsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceGroupRunningJobs")
    
    
    return
}

func NewDescribeBillingResourceGroupRunningJobsResponse() (response *DescribeBillingResourceGroupRunningJobsResponse) {
    response = &DescribeBillingResourceGroupRunningJobsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceGroupRunningJobs
// 查询资源组运行中的任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceGroupRunningJobs(request *DescribeBillingResourceGroupRunningJobsRequest) (response *DescribeBillingResourceGroupRunningJobsResponse, err error) {
    return c.DescribeBillingResourceGroupRunningJobsWithContext(context.Background(), request)
}

// DescribeBillingResourceGroupRunningJobs
// 查询资源组运行中的任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceGroupRunningJobsWithContext(ctx context.Context, request *DescribeBillingResourceGroupRunningJobsRequest) (response *DescribeBillingResourceGroupRunningJobsResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceGroupRunningJobsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceGroupRunningJobs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceGroupRunningJobs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceGroupRunningJobsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceGroupsRequest() (request *DescribeBillingResourceGroupsRequest) {
    request = &DescribeBillingResourceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceGroups")
    
    
    return
}

func NewDescribeBillingResourceGroupsResponse() (response *DescribeBillingResourceGroupsResponse) {
    response = &DescribeBillingResourceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceGroups
// 查询资源组列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceGroups(request *DescribeBillingResourceGroupsRequest) (response *DescribeBillingResourceGroupsResponse, err error) {
    return c.DescribeBillingResourceGroupsWithContext(context.Background(), request)
}

// DescribeBillingResourceGroups
// 查询资源组列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_INVALIDFILTER = "InvalidParameterValue.InvalidFilter"
//  INVALIDPARAMETERVALUE_LIMITEXCEEDED = "InvalidParameterValue.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceGroupsWithContext(ctx context.Context, request *DescribeBillingResourceGroupsRequest) (response *DescribeBillingResourceGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceInstanceRunningJobsRequest() (request *DescribeBillingResourceInstanceRunningJobsRequest) {
    request = &DescribeBillingResourceInstanceRunningJobsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceInstanceRunningJobs")
    
    
    return
}

func NewDescribeBillingResourceInstanceRunningJobsResponse() (response *DescribeBillingResourceInstanceRunningJobsResponse) {
    response = &DescribeBillingResourceInstanceRunningJobsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceInstanceRunningJobs
// 查询资源组节点运行中的任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceInstanceRunningJobs(request *DescribeBillingResourceInstanceRunningJobsRequest) (response *DescribeBillingResourceInstanceRunningJobsResponse, err error) {
    return c.DescribeBillingResourceInstanceRunningJobsWithContext(context.Background(), request)
}

// DescribeBillingResourceInstanceRunningJobs
// 查询资源组节点运行中的任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLCLUSTERFAIL = "FailedOperation.CallClusterFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_TGWINVALIDINTERFACE = "InvalidParameter.TgwInvalidInterface"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceInstanceRunningJobsWithContext(ctx context.Context, request *DescribeBillingResourceInstanceRunningJobsRequest) (response *DescribeBillingResourceInstanceRunningJobsResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceInstanceRunningJobsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceInstanceRunningJobs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceInstanceRunningJobs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceInstanceRunningJobsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingResourceInstanceStatusStatisticRequest() (request *DescribeBillingResourceInstanceStatusStatisticRequest) {
    request = &DescribeBillingResourceInstanceStatusStatisticRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingResourceInstanceStatusStatistic")
    
    
    return
}

func NewDescribeBillingResourceInstanceStatusStatisticResponse() (response *DescribeBillingResourceInstanceStatusStatisticResponse) {
    response = &DescribeBillingResourceInstanceStatusStatisticResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingResourceInstanceStatusStatistic
// 查询资源组节点状态统计
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceInstanceStatusStatistic(request *DescribeBillingResourceInstanceStatusStatisticRequest) (response *DescribeBillingResourceInstanceStatusStatisticResponse, err error) {
    return c.DescribeBillingResourceInstanceStatusStatisticWithContext(context.Background(), request)
}

// DescribeBillingResourceInstanceStatusStatistic
// 查询资源组节点状态统计
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingResourceInstanceStatusStatisticWithContext(ctx context.Context, request *DescribeBillingResourceInstanceStatusStatisticRequest) (response *DescribeBillingResourceInstanceStatusStatisticResponse, err error) {
    if request == nil {
        request = NewDescribeBillingResourceInstanceStatusStatisticRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingResourceInstanceStatusStatistic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingResourceInstanceStatusStatistic require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingResourceInstanceStatusStatisticResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingSpecsRequest() (request *DescribeBillingSpecsRequest) {
    request = &DescribeBillingSpecsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingSpecs")
    
    
    return
}

func NewDescribeBillingSpecsResponse() (response *DescribeBillingSpecsResponse) {
    response = &DescribeBillingSpecsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingSpecs
// 本接口(DescribeBillingSpecs) 提供查询计费项列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingSpecs(request *DescribeBillingSpecsRequest) (response *DescribeBillingSpecsResponse, err error) {
    return c.DescribeBillingSpecsWithContext(context.Background(), request)
}

// DescribeBillingSpecs
// 本接口(DescribeBillingSpecs) 提供查询计费项列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYSPECSFAILED = "FailedOperation.QuerySpecsFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeBillingSpecsWithContext(ctx context.Context, request *DescribeBillingSpecsRequest) (response *DescribeBillingSpecsResponse, err error) {
    if request == nil {
        request = NewDescribeBillingSpecsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingSpecs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingSpecs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingSpecsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingSpecsPriceRequest() (request *DescribeBillingSpecsPriceRequest) {
    request = &DescribeBillingSpecsPriceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBillingSpecsPrice")
    
    
    return
}

func NewDescribeBillingSpecsPriceResponse() (response *DescribeBillingSpecsPriceResponse) {
    response = &DescribeBillingSpecsPriceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingSpecsPrice
// 本接口(DescribeBillingSpecsPrice)用于查询按量计费计费项价格。
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DescribeBillingSpecsPrice(request *DescribeBillingSpecsPriceRequest) (response *DescribeBillingSpecsPriceResponse, err error) {
    return c.DescribeBillingSpecsPriceWithContext(context.Background(), request)
}

// DescribeBillingSpecsPrice
// 本接口(DescribeBillingSpecsPrice)用于查询按量计费计费项价格。
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DescribeBillingSpecsPriceWithContext(ctx context.Context, request *DescribeBillingSpecsPriceRequest) (response *DescribeBillingSpecsPriceResponse, err error) {
    if request == nil {
        request = NewDescribeBillingSpecsPriceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBillingSpecsPrice")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingSpecsPrice require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingSpecsPriceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBuildInImagesRequest() (request *DescribeBuildInImagesRequest) {
    request = &DescribeBuildInImagesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeBuildInImages")
    
    
    return
}

func NewDescribeBuildInImagesResponse() (response *DescribeBuildInImagesResponse) {
    response = &DescribeBuildInImagesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBuildInImages
// 获取内置镜像列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_QUERYBINDINGTAGSFAILED = "FailedOperation.QueryBindingTagsFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeBuildInImages(request *DescribeBuildInImagesRequest) (response *DescribeBuildInImagesResponse, err error) {
    return c.DescribeBuildInImagesWithContext(context.Background(), request)
}

// DescribeBuildInImages
// 获取内置镜像列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_QUERYBINDINGTAGSFAILED = "FailedOperation.QueryBindingTagsFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeBuildInImagesWithContext(ctx context.Context, request *DescribeBuildInImagesRequest) (response *DescribeBuildInImagesResponse, err error) {
    if request == nil {
        request = NewDescribeBuildInImagesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeBuildInImages")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBuildInImages require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBuildInImagesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCVMSemiPrecheckRequest() (request *DescribeCVMSemiPrecheckRequest) {
    request = &DescribeCVMSemiPrecheckRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeCVMSemiPrecheck")
    
    
    return
}

func NewDescribeCVMSemiPrecheckResponse() (response *DescribeCVMSemiPrecheckResponse) {
    response = &DescribeCVMSemiPrecheckResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCVMSemiPrecheck
// 在纳管CVM节点前，检查CVM节点的配置是否符合纳管要求
//
// 可能返回的错误码:
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
func (c *Client) DescribeCVMSemiPrecheck(request *DescribeCVMSemiPrecheckRequest) (response *DescribeCVMSemiPrecheckResponse, err error) {
    return c.DescribeCVMSemiPrecheckWithContext(context.Background(), request)
}

// DescribeCVMSemiPrecheck
// 在纳管CVM节点前，检查CVM节点的配置是否符合纳管要求
//
// 可能返回的错误码:
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
func (c *Client) DescribeCVMSemiPrecheckWithContext(ctx context.Context, request *DescribeCVMSemiPrecheckRequest) (response *DescribeCVMSemiPrecheckResponse, err error) {
    if request == nil {
        request = NewDescribeCVMSemiPrecheckRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeCVMSemiPrecheck")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCVMSemiPrecheck require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCVMSemiPrecheckResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeComparisonResultsRequest() (request *DescribeComparisonResultsRequest) {
    request = &DescribeComparisonResultsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeComparisonResults")
    
    
    return
}

func NewDescribeComparisonResultsResponse() (response *DescribeComparisonResultsResponse) {
    response = &DescribeComparisonResultsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeComparisonResults
// 对比大模型评测
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeComparisonResults(request *DescribeComparisonResultsRequest) (response *DescribeComparisonResultsResponse, err error) {
    return c.DescribeComparisonResultsWithContext(context.Background(), request)
}

// DescribeComparisonResults
// 对比大模型评测
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeComparisonResultsWithContext(ctx context.Context, request *DescribeComparisonResultsRequest) (response *DescribeComparisonResultsResponse, err error) {
    if request == nil {
        request = NewDescribeComparisonResultsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeComparisonResults")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeComparisonResults require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeComparisonResultsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeComparisonsOutputsRequest() (request *DescribeComparisonsOutputsRequest) {
    request = &DescribeComparisonsOutputsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeComparisonsOutputs")
    
    
    return
}

func NewDescribeComparisonsOutputsResponse() (response *DescribeComparisonsOutputsResponse) {
    response = &DescribeComparisonsOutputsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeComparisonsOutputs
// 下载对比结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_UNAUTHORIZEDOPERATION = "OperationDenied.UnauthorizedOperation"
func (c *Client) DescribeComparisonsOutputs(request *DescribeComparisonsOutputsRequest) (response *DescribeComparisonsOutputsResponse, err error) {
    return c.DescribeComparisonsOutputsWithContext(context.Background(), request)
}

// DescribeComparisonsOutputs
// 下载对比结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_UNAUTHORIZEDOPERATION = "OperationDenied.UnauthorizedOperation"
func (c *Client) DescribeComparisonsOutputsWithContext(ctx context.Context, request *DescribeComparisonsOutputsRequest) (response *DescribeComparisonsOutputsResponse, err error) {
    if request == nil {
        request = NewDescribeComparisonsOutputsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeComparisonsOutputs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeComparisonsOutputs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeComparisonsOutputsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCrossAccountLogHistogramRequest() (request *DescribeCrossAccountLogHistogramRequest) {
    request = &DescribeCrossAccountLogHistogramRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeCrossAccountLogHistogram")
    
    
    return
}

func NewDescribeCrossAccountLogHistogramResponse() (response *DescribeCrossAccountLogHistogramResponse) {
    response = &DescribeCrossAccountLogHistogramResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCrossAccountLogHistogram
// 获取跨账号日志数量直方图
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogHistogram(request *DescribeCrossAccountLogHistogramRequest) (response *DescribeCrossAccountLogHistogramResponse, err error) {
    return c.DescribeCrossAccountLogHistogramWithContext(context.Background(), request)
}

// DescribeCrossAccountLogHistogram
// 获取跨账号日志数量直方图
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogHistogramWithContext(ctx context.Context, request *DescribeCrossAccountLogHistogramRequest) (response *DescribeCrossAccountLogHistogramResponse, err error) {
    if request == nil {
        request = NewDescribeCrossAccountLogHistogramRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeCrossAccountLogHistogram")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCrossAccountLogHistogram require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCrossAccountLogHistogramResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCrossAccountLogsRequest() (request *DescribeCrossAccountLogsRequest) {
    request = &DescribeCrossAccountLogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeCrossAccountLogs")
    
    
    return
}

func NewDescribeCrossAccountLogsResponse() (response *DescribeCrossAccountLogsResponse) {
    response = &DescribeCrossAccountLogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCrossAccountLogs
// 跨账号检索分析日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogs(request *DescribeCrossAccountLogsRequest) (response *DescribeCrossAccountLogsResponse, err error) {
    return c.DescribeCrossAccountLogsWithContext(context.Background(), request)
}

// DescribeCrossAccountLogs
// 跨账号检索分析日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogsWithContext(ctx context.Context, request *DescribeCrossAccountLogsRequest) (response *DescribeCrossAccountLogsResponse, err error) {
    if request == nil {
        request = NewDescribeCrossAccountLogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeCrossAccountLogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCrossAccountLogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCrossAccountLogsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCrossAccountLogsetsRequest() (request *DescribeCrossAccountLogsetsRequest) {
    request = &DescribeCrossAccountLogsetsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeCrossAccountLogsets")
    
    
    return
}

func NewDescribeCrossAccountLogsetsResponse() (response *DescribeCrossAccountLogsetsResponse) {
    response = &DescribeCrossAccountLogsetsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCrossAccountLogsets
// 获取跨账号日志集列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogsets(request *DescribeCrossAccountLogsetsRequest) (response *DescribeCrossAccountLogsetsResponse, err error) {
    return c.DescribeCrossAccountLogsetsWithContext(context.Background(), request)
}

// DescribeCrossAccountLogsets
// 获取跨账号日志集列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountLogsetsWithContext(ctx context.Context, request *DescribeCrossAccountLogsetsRequest) (response *DescribeCrossAccountLogsetsResponse, err error) {
    if request == nil {
        request = NewDescribeCrossAccountLogsetsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeCrossAccountLogsets")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCrossAccountLogsets require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCrossAccountLogsetsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCrossAccountTopicsRequest() (request *DescribeCrossAccountTopicsRequest) {
    request = &DescribeCrossAccountTopicsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeCrossAccountTopics")
    
    
    return
}

func NewDescribeCrossAccountTopicsResponse() (response *DescribeCrossAccountTopicsResponse) {
    response = &DescribeCrossAccountTopicsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCrossAccountTopics
// 获取跨账号日志主题列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountTopics(request *DescribeCrossAccountTopicsRequest) (response *DescribeCrossAccountTopicsResponse, err error) {
    return c.DescribeCrossAccountTopicsWithContext(context.Background(), request)
}

// DescribeCrossAccountTopics
// 获取跨账号日志主题列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeCrossAccountTopicsWithContext(ctx context.Context, request *DescribeCrossAccountTopicsRequest) (response *DescribeCrossAccountTopicsResponse, err error) {
    if request == nil {
        request = NewDescribeCrossAccountTopicsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeCrossAccountTopics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCrossAccountTopics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCrossAccountTopicsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDataSourceRequest() (request *DescribeDataSourceRequest) {
    request = &DescribeDataSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeDataSource")
    
    
    return
}

func NewDescribeDataSourceResponse() (response *DescribeDataSourceResponse) {
    response = &DescribeDataSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDataSource
// 获取数据源详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeDataSource(request *DescribeDataSourceRequest) (response *DescribeDataSourceResponse, err error) {
    return c.DescribeDataSourceWithContext(context.Background(), request)
}

// DescribeDataSource
// 获取数据源详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeDataSourceWithContext(ctx context.Context, request *DescribeDataSourceRequest) (response *DescribeDataSourceResponse, err error) {
    if request == nil {
        request = NewDescribeDataSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeDataSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDataSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDataSourceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDataSourcesRequest() (request *DescribeDataSourcesRequest) {
    request = &DescribeDataSourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeDataSources")
    
    
    return
}

func NewDescribeDataSourcesResponse() (response *DescribeDataSourcesResponse) {
    response = &DescribeDataSourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDataSources
// 获取数据源列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeDataSources(request *DescribeDataSourcesRequest) (response *DescribeDataSourcesResponse, err error) {
    return c.DescribeDataSourcesWithContext(context.Background(), request)
}

// DescribeDataSources
// 获取数据源列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeDataSourcesWithContext(ctx context.Context, request *DescribeDataSourcesRequest) (response *DescribeDataSourcesResponse, err error) {
    if request == nil {
        request = NewDescribeDataSourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeDataSources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDataSources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDataSourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatasetMetricsFilesCredentialRequest() (request *DescribeDatasetMetricsFilesCredentialRequest) {
    request = &DescribeDatasetMetricsFilesCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeDatasetMetricsFilesCredential")
    
    
    return
}

func NewDescribeDatasetMetricsFilesCredentialResponse() (response *DescribeDatasetMetricsFilesCredentialResponse) {
    response = &DescribeDatasetMetricsFilesCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatasetMetricsFilesCredential
// 获取上传指标配置COS临时目录凭证
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeDatasetMetricsFilesCredential(request *DescribeDatasetMetricsFilesCredentialRequest) (response *DescribeDatasetMetricsFilesCredentialResponse, err error) {
    return c.DescribeDatasetMetricsFilesCredentialWithContext(context.Background(), request)
}

// DescribeDatasetMetricsFilesCredential
// 获取上传指标配置COS临时目录凭证
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeDatasetMetricsFilesCredentialWithContext(ctx context.Context, request *DescribeDatasetMetricsFilesCredentialRequest) (response *DescribeDatasetMetricsFilesCredentialResponse, err error) {
    if request == nil {
        request = NewDescribeDatasetMetricsFilesCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeDatasetMetricsFilesCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatasetMetricsFilesCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatasetMetricsFilesCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatasetsRequest() (request *DescribeDatasetsRequest) {
    request = &DescribeDatasetsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeDatasets")
    
    
    return
}

func NewDescribeDatasetsResponse() (response *DescribeDatasetsResponse) {
    response = &DescribeDatasetsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatasets
// 查询数据集列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeDatasets(request *DescribeDatasetsRequest) (response *DescribeDatasetsResponse, err error) {
    return c.DescribeDatasetsWithContext(context.Background(), request)
}

// DescribeDatasets
// 查询数据集列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_DCCOSCLIENTERR = "FailedOperation.DCCosClientErr"
//  FAILEDOPERATION_DCCREATEASYNCTASKERROR = "FailedOperation.DCCreateAsyncTaskError"
//  FAILEDOPERATION_DCCREATEUSERCOSCLIENTERR = "FailedOperation.DCCreateUserCosClientErr"
//  FAILEDOPERATION_DCDATAANNOTATIONRPCERR = "FailedOperation.DCDataAnnotationRpcErr"
//  FAILEDOPERATION_DCDATAREPORPCERR = "FailedOperation.DCDatarepoRpcErr"
//  FAILEDOPERATION_DCDATASETEXCEEDLIMIT = "FailedOperation.DCDatasetExceedLimit"
//  FAILEDOPERATION_DCDATASETSTATUSNOTREADY = "FailedOperation.DCDatasetStatusNotReady"
//  FAILEDOPERATION_DCGETUSERTEMPORARYSECRETERR = "FailedOperation.DCGetUserTemporarySecretErr"
//  FAILEDOPERATION_DCMARSHALDATAERR = "FailedOperation.DCMarshalDataErr"
//  FAILEDOPERATION_DCQUERYDATASETCONTENTERR = "FailedOperation.DCQueryDatasetContentErr"
//  FAILEDOPERATION_DCUNMARSHALDATAERR = "FailedOperation.DCUnmarshalDataErr"
//  FAILEDOPERATION_DCUNSUPPORTEDOPERATION = "FailedOperation.DCUnsupportedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DCANNOTATIONTYPE = "InvalidParameterValue.DCAnnotationType"
//  INVALIDPARAMETERVALUE_DCCOSPATHINFO = "InvalidParameterValue.DCCosPathInfo"
//  INVALIDPARAMETERVALUE_DCDATASETANNOTATIONNOTMATCH = "InvalidParameterValue.DCDatasetAnnotationNotMatch"
//  INVALIDPARAMETERVALUE_DCDATASETIDNOTEXIST = "InvalidParameterValue.DCDatasetIdNotExist"
//  INVALIDPARAMETERVALUE_DCDATASETNAMEEXIST = "InvalidParameterValue.DCDatasetNameExist"
//  INVALIDPARAMETERVALUE_DCDATASETTYPE = "InvalidParameterValue.DCDatasetType"
//  INVALIDPARAMETERVALUE_DCFILTERVALUES = "InvalidParameterValue.DCFilterValues"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeDatasetsWithContext(ctx context.Context, request *DescribeDatasetsRequest) (response *DescribeDatasetsResponse, err error) {
    if request == nil {
        request = NewDescribeDatasetsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeDatasets")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatasets require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatasetsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationBuiltInDatasetsRequest() (request *DescribeEvaluationBuiltInDatasetsRequest) {
    request = &DescribeEvaluationBuiltInDatasetsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationBuiltInDatasets")
    
    
    return
}

func NewDescribeEvaluationBuiltInDatasetsResponse() (response *DescribeEvaluationBuiltInDatasetsResponse) {
    response = &DescribeEvaluationBuiltInDatasetsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationBuiltInDatasets
// 获取内置评测集
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationBuiltInDatasets(request *DescribeEvaluationBuiltInDatasetsRequest) (response *DescribeEvaluationBuiltInDatasetsResponse, err error) {
    return c.DescribeEvaluationBuiltInDatasetsWithContext(context.Background(), request)
}

// DescribeEvaluationBuiltInDatasets
// 获取内置评测集
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationBuiltInDatasetsWithContext(ctx context.Context, request *DescribeEvaluationBuiltInDatasetsRequest) (response *DescribeEvaluationBuiltInDatasetsResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationBuiltInDatasetsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationBuiltInDatasets")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationBuiltInDatasets require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationBuiltInDatasetsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationComparisonContextRequest() (request *DescribeEvaluationComparisonContextRequest) {
    request = &DescribeEvaluationComparisonContextRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationComparisonContext")
    
    
    return
}

func NewDescribeEvaluationComparisonContextResponse() (response *DescribeEvaluationComparisonContextResponse) {
    response = &DescribeEvaluationComparisonContextResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationComparisonContext
// 按已选模型返回模板清单、对比分组的执行记录候选与评测项指标选项；Models 与 ModelTemplateSelections 必须且只能填写一个
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonContext(request *DescribeEvaluationComparisonContextRequest) (response *DescribeEvaluationComparisonContextResponse, err error) {
    return c.DescribeEvaluationComparisonContextWithContext(context.Background(), request)
}

// DescribeEvaluationComparisonContext
// 按已选模型返回模板清单、对比分组的执行记录候选与评测项指标选项；Models 与 ModelTemplateSelections 必须且只能填写一个
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonContextWithContext(ctx context.Context, request *DescribeEvaluationComparisonContextRequest) (response *DescribeEvaluationComparisonContextResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationComparisonContextRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationComparisonContext")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationComparisonContext require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationComparisonContextResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationComparisonModelListRequest() (request *DescribeEvaluationComparisonModelListRequest) {
    request = &DescribeEvaluationComparisonModelListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationComparisonModelList")
    
    
    return
}

func NewDescribeEvaluationComparisonModelListResponse() (response *DescribeEvaluationComparisonModelListResponse) {
    response = &DescribeEvaluationComparisonModelListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationComparisonModelList
// 按模型身份聚合评测模板任务，返回可参与任务报告对比的模型列表；筛选在服务端聚合与分页之前生效
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonModelList(request *DescribeEvaluationComparisonModelListRequest) (response *DescribeEvaluationComparisonModelListResponse, err error) {
    return c.DescribeEvaluationComparisonModelListWithContext(context.Background(), request)
}

// DescribeEvaluationComparisonModelList
// 按模型身份聚合评测模板任务，返回可参与任务报告对比的模型列表；筛选在服务端聚合与分页之前生效
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonModelListWithContext(ctx context.Context, request *DescribeEvaluationComparisonModelListRequest) (response *DescribeEvaluationComparisonModelListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationComparisonModelListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationComparisonModelList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationComparisonModelList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationComparisonModelListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationComparisonResultsRequest() (request *DescribeEvaluationComparisonResultsRequest) {
    request = &DescribeEvaluationComparisonResultsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationComparisonResults")
    
    
    return
}

func NewDescribeEvaluationComparisonResultsResponse() (response *DescribeEvaluationComparisonResultsResponse) {
    response = &DescribeEvaluationComparisonResultsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationComparisonResults
// 按执行记录、模型下标和评测项指标范围查询对比取值；任一执行记录不存在、无权限或模型下标越界时整体失败，不返回部分结果
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonResults(request *DescribeEvaluationComparisonResultsRequest) (response *DescribeEvaluationComparisonResultsResponse, err error) {
    return c.DescribeEvaluationComparisonResultsWithContext(context.Background(), request)
}

// DescribeEvaluationComparisonResults
// 按执行记录、模型下标和评测项指标范围查询对比取值；任一执行记录不存在、无权限或模型下标越界时整体失败，不返回部分结果
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationComparisonResultsWithContext(ctx context.Context, request *DescribeEvaluationComparisonResultsRequest) (response *DescribeEvaluationComparisonResultsResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationComparisonResultsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationComparisonResults")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationComparisonResults require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationComparisonResultsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationCustomSpecListRequest() (request *DescribeEvaluationCustomSpecListRequest) {
    request = &DescribeEvaluationCustomSpecListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationCustomSpecList")
    
    
    return
}

func NewDescribeEvaluationCustomSpecListResponse() (response *DescribeEvaluationCustomSpecListResponse) {
    response = &DescribeEvaluationCustomSpecListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationCustomSpecList
// 获取评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationCustomSpecList(request *DescribeEvaluationCustomSpecListRequest) (response *DescribeEvaluationCustomSpecListResponse, err error) {
    return c.DescribeEvaluationCustomSpecListWithContext(context.Background(), request)
}

// DescribeEvaluationCustomSpecList
// 获取评测任务配置
//
// 可能返回的错误码:
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
func (c *Client) DescribeEvaluationCustomSpecListWithContext(ctx context.Context, request *DescribeEvaluationCustomSpecListRequest) (response *DescribeEvaluationCustomSpecListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationCustomSpecListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationCustomSpecList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationCustomSpecList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationCustomSpecListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationDatasetMetricsRequest() (request *DescribeEvaluationDatasetMetricsRequest) {
    request = &DescribeEvaluationDatasetMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationDatasetMetrics")
    
    
    return
}

func NewDescribeEvaluationDatasetMetricsResponse() (response *DescribeEvaluationDatasetMetricsResponse) {
    response = &DescribeEvaluationDatasetMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationDatasetMetrics
// 获取指标配置详情（根据指标配置ID）
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationDatasetMetrics(request *DescribeEvaluationDatasetMetricsRequest) (response *DescribeEvaluationDatasetMetricsResponse, err error) {
    return c.DescribeEvaluationDatasetMetricsWithContext(context.Background(), request)
}

// DescribeEvaluationDatasetMetrics
// 获取指标配置详情（根据指标配置ID）
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationDatasetMetricsWithContext(ctx context.Context, request *DescribeEvaluationDatasetMetricsRequest) (response *DescribeEvaluationDatasetMetricsResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationDatasetMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationDatasetMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationDatasetMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationDatasetMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeAdjustmentAsyncResponseRequest() (request *DescribeEvaluationJudgeAdjustmentAsyncResponseRequest) {
    request = &DescribeEvaluationJudgeAdjustmentAsyncResponseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeAdjustmentAsyncResponse")
    
    
    return
}

func NewDescribeEvaluationJudgeAdjustmentAsyncResponseResponse() (response *DescribeEvaluationJudgeAdjustmentAsyncResponseResponse) {
    response = &DescribeEvaluationJudgeAdjustmentAsyncResponseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeAdjustmentAsyncResponse
// 获取指标调试待评测服务响应：获取异步结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentAsyncResponse(request *DescribeEvaluationJudgeAdjustmentAsyncResponseRequest) (response *DescribeEvaluationJudgeAdjustmentAsyncResponseResponse, err error) {
    return c.DescribeEvaluationJudgeAdjustmentAsyncResponseWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeAdjustmentAsyncResponse
// 获取指标调试待评测服务响应：获取异步结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentAsyncResponseWithContext(ctx context.Context, request *DescribeEvaluationJudgeAdjustmentAsyncResponseRequest) (response *DescribeEvaluationJudgeAdjustmentAsyncResponseResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeAdjustmentAsyncResponseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeAdjustmentAsyncResponse")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeAdjustmentAsyncResponse require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeAdjustmentAsyncResponseResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeAdjustmentAsyncScoreRequest() (request *DescribeEvaluationJudgeAdjustmentAsyncScoreRequest) {
    request = &DescribeEvaluationJudgeAdjustmentAsyncScoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeAdjustmentAsyncScore")
    
    
    return
}

func NewDescribeEvaluationJudgeAdjustmentAsyncScoreResponse() (response *DescribeEvaluationJudgeAdjustmentAsyncScoreResponse) {
    response = &DescribeEvaluationJudgeAdjustmentAsyncScoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeAdjustmentAsyncScore
// 获取指标调试的异步打分：获取异步结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentAsyncScore(request *DescribeEvaluationJudgeAdjustmentAsyncScoreRequest) (response *DescribeEvaluationJudgeAdjustmentAsyncScoreResponse, err error) {
    return c.DescribeEvaluationJudgeAdjustmentAsyncScoreWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeAdjustmentAsyncScore
// 获取指标调试的异步打分：获取异步结果
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentAsyncScoreWithContext(ctx context.Context, request *DescribeEvaluationJudgeAdjustmentAsyncScoreRequest) (response *DescribeEvaluationJudgeAdjustmentAsyncScoreResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeAdjustmentAsyncScoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeAdjustmentAsyncScore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeAdjustmentAsyncScore require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeAdjustmentAsyncScoreResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeAdjustmentResponseRequest() (request *DescribeEvaluationJudgeAdjustmentResponseRequest) {
    request = &DescribeEvaluationJudgeAdjustmentResponseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeAdjustmentResponse")
    
    
    return
}

func NewDescribeEvaluationJudgeAdjustmentResponseResponse() (response *DescribeEvaluationJudgeAdjustmentResponseResponse) {
    response = &DescribeEvaluationJudgeAdjustmentResponseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeAdjustmentResponse
// 获取指标调试待评测服务响应：创建异步请求
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentResponse(request *DescribeEvaluationJudgeAdjustmentResponseRequest) (response *DescribeEvaluationJudgeAdjustmentResponseResponse, err error) {
    return c.DescribeEvaluationJudgeAdjustmentResponseWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeAdjustmentResponse
// 获取指标调试待评测服务响应：创建异步请求
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentResponseWithContext(ctx context.Context, request *DescribeEvaluationJudgeAdjustmentResponseRequest) (response *DescribeEvaluationJudgeAdjustmentResponseResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeAdjustmentResponseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeAdjustmentResponse")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeAdjustmentResponse require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeAdjustmentResponseResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeAdjustmentScoreRequest() (request *DescribeEvaluationJudgeAdjustmentScoreRequest) {
    request = &DescribeEvaluationJudgeAdjustmentScoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeAdjustmentScore")
    
    
    return
}

func NewDescribeEvaluationJudgeAdjustmentScoreResponse() (response *DescribeEvaluationJudgeAdjustmentScoreResponse) {
    response = &DescribeEvaluationJudgeAdjustmentScoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeAdjustmentScore
// 获取指标调试的异步打分：创建异步请求
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentScore(request *DescribeEvaluationJudgeAdjustmentScoreRequest) (response *DescribeEvaluationJudgeAdjustmentScoreResponse, err error) {
    return c.DescribeEvaluationJudgeAdjustmentScoreWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeAdjustmentScore
// 获取指标调试的异步打分：创建异步请求
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeAdjustmentScoreWithContext(ctx context.Context, request *DescribeEvaluationJudgeAdjustmentScoreRequest) (response *DescribeEvaluationJudgeAdjustmentScoreResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeAdjustmentScoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeAdjustmentScore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeAdjustmentScore require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeAdjustmentScoreResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeTemplateContentRequest() (request *DescribeEvaluationJudgeTemplateContentRequest) {
    request = &DescribeEvaluationJudgeTemplateContentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeTemplateContent")
    
    
    return
}

func NewDescribeEvaluationJudgeTemplateContentResponse() (response *DescribeEvaluationJudgeTemplateContentResponse) {
    response = &DescribeEvaluationJudgeTemplateContentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeTemplateContent
// 获取评测打分模板内容
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeTemplateContent(request *DescribeEvaluationJudgeTemplateContentRequest) (response *DescribeEvaluationJudgeTemplateContentResponse, err error) {
    return c.DescribeEvaluationJudgeTemplateContentWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeTemplateContent
// 获取评测打分模板内容
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeTemplateContentWithContext(ctx context.Context, request *DescribeEvaluationJudgeTemplateContentRequest) (response *DescribeEvaluationJudgeTemplateContentResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeTemplateContentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeTemplateContent")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeTemplateContent require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeTemplateContentResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationJudgeTemplateListRequest() (request *DescribeEvaluationJudgeTemplateListRequest) {
    request = &DescribeEvaluationJudgeTemplateListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationJudgeTemplateList")
    
    
    return
}

func NewDescribeEvaluationJudgeTemplateListResponse() (response *DescribeEvaluationJudgeTemplateListResponse) {
    response = &DescribeEvaluationJudgeTemplateListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationJudgeTemplateList
// 获取评测打分模板名称列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeTemplateList(request *DescribeEvaluationJudgeTemplateListRequest) (response *DescribeEvaluationJudgeTemplateListResponse, err error) {
    return c.DescribeEvaluationJudgeTemplateListWithContext(context.Background(), request)
}

// DescribeEvaluationJudgeTemplateList
// 获取评测打分模板名称列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationJudgeTemplateListWithContext(ctx context.Context, request *DescribeEvaluationJudgeTemplateListRequest) (response *DescribeEvaluationJudgeTemplateListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationJudgeTemplateListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationJudgeTemplateList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationJudgeTemplateList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationJudgeTemplateListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationModelInfoListRequest() (request *DescribeEvaluationModelInfoListRequest) {
    request = &DescribeEvaluationModelInfoListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationModelInfoList")
    
    
    return
}

func NewDescribeEvaluationModelInfoListResponse() (response *DescribeEvaluationModelInfoListResponse) {
    response = &DescribeEvaluationModelInfoListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationModelInfoList
// 按 BY_SUPPLIER 或 BY_MODEL 查询待评测模型服务配置；响应不返回鉴权值
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationModelInfoList(request *DescribeEvaluationModelInfoListRequest) (response *DescribeEvaluationModelInfoListResponse, err error) {
    return c.DescribeEvaluationModelInfoListWithContext(context.Background(), request)
}

// DescribeEvaluationModelInfoList
// 按 BY_SUPPLIER 或 BY_MODEL 查询待评测模型服务配置；响应不返回鉴权值
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvaluationModelInfoListWithContext(ctx context.Context, request *DescribeEvaluationModelInfoListRequest) (response *DescribeEvaluationModelInfoListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationModelInfoListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationModelInfoList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationModelInfoList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationModelInfoListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationPathNameRequest() (request *DescribeEvaluationPathNameRequest) {
    request = &DescribeEvaluationPathNameRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationPathName")
    
    
    return
}

func NewDescribeEvaluationPathNameResponse() (response *DescribeEvaluationPathNameResponse) {
    response = &DescribeEvaluationPathNameResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationPathName
// 查询评测路径名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeEvaluationPathName(request *DescribeEvaluationPathNameRequest) (response *DescribeEvaluationPathNameResponse, err error) {
    return c.DescribeEvaluationPathNameWithContext(context.Background(), request)
}

// DescribeEvaluationPathName
// 查询评测路径名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeEvaluationPathNameWithContext(ctx context.Context, request *DescribeEvaluationPathNameRequest) (response *DescribeEvaluationPathNameResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationPathNameRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationPathName")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationPathName require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationPathNameResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationSetListRequest() (request *DescribeEvaluationSetListRequest) {
    request = &DescribeEvaluationSetListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationSetList")
    
    
    return
}

func NewDescribeEvaluationSetListResponse() (response *DescribeEvaluationSetListResponse) {
    response = &DescribeEvaluationSetListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationSetList
// 获取评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeEvaluationSetList(request *DescribeEvaluationSetListRequest) (response *DescribeEvaluationSetListResponse, err error) {
    return c.DescribeEvaluationSetListWithContext(context.Background(), request)
}

// DescribeEvaluationSetList
// 获取评测项
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeEvaluationSetListWithContext(ctx context.Context, request *DescribeEvaluationSetListRequest) (response *DescribeEvaluationSetListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationSetListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationSetList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationSetList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationSetListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationSummariesRequest() (request *DescribeEvaluationSummariesRequest) {
    request = &DescribeEvaluationSummariesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationSummaries")
    
    
    return
}

func NewDescribeEvaluationSummariesResponse() (response *DescribeEvaluationSummariesResponse) {
    response = &DescribeEvaluationSummariesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationSummaries
// 获取评测结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeEvaluationSummaries(request *DescribeEvaluationSummariesRequest) (response *DescribeEvaluationSummariesResponse, err error) {
    return c.DescribeEvaluationSummariesWithContext(context.Background(), request)
}

// DescribeEvaluationSummaries
// 获取评测结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeEvaluationSummariesWithContext(ctx context.Context, request *DescribeEvaluationSummariesRequest) (response *DescribeEvaluationSummariesResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationSummariesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationSummaries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationSummaries require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationSummariesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationTemplateListRequest() (request *DescribeEvaluationTemplateListRequest) {
    request = &DescribeEvaluationTemplateListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationTemplateList")
    
    
    return
}

func NewDescribeEvaluationTemplateListResponse() (response *DescribeEvaluationTemplateListResponse) {
    response = &DescribeEvaluationTemplateListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationTemplateList
// 获取评测模板
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeEvaluationTemplateList(request *DescribeEvaluationTemplateListRequest) (response *DescribeEvaluationTemplateListResponse, err error) {
    return c.DescribeEvaluationTemplateListWithContext(context.Background(), request)
}

// DescribeEvaluationTemplateList
// 获取评测模板
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeEvaluationTemplateListWithContext(ctx context.Context, request *DescribeEvaluationTemplateListRequest) (response *DescribeEvaluationTemplateListResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationTemplateListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationTemplateList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationTemplateList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationTemplateListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEvaluationsMetricsRequest() (request *DescribeEvaluationsMetricsRequest) {
    request = &DescribeEvaluationsMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvaluationsMetrics")
    
    
    return
}

func NewDescribeEvaluationsMetricsResponse() (response *DescribeEvaluationsMetricsResponse) {
    response = &DescribeEvaluationsMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvaluationsMetrics
// 获取评测任务对应的所有评测指标
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeEvaluationsMetrics(request *DescribeEvaluationsMetricsRequest) (response *DescribeEvaluationsMetricsResponse, err error) {
    return c.DescribeEvaluationsMetricsWithContext(context.Background(), request)
}

// DescribeEvaluationsMetrics
// 获取评测任务对应的所有评测指标
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeEvaluationsMetricsWithContext(ctx context.Context, request *DescribeEvaluationsMetricsRequest) (response *DescribeEvaluationsMetricsResponse, err error) {
    if request == nil {
        request = NewDescribeEvaluationsMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvaluationsMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvaluationsMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEvaluationsMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEventsRequest() (request *DescribeEventsRequest) {
    request = &DescribeEventsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeEvents")
    
    
    return
}

func NewDescribeEventsResponse() (response *DescribeEventsResponse) {
    response = &DescribeEventsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEvents
// 获取任务式建模训练任务，Notebook，在线服务和批量预测任务的事件API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEvents(request *DescribeEventsRequest) (response *DescribeEventsResponse, err error) {
    return c.DescribeEventsWithContext(context.Background(), request)
}

// DescribeEvents
// 获取任务式建模训练任务，Notebook，在线服务和批量预测任务的事件API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeEventsWithContext(ctx context.Context, request *DescribeEventsRequest) (response *DescribeEventsResponse, err error) {
    if request == nil {
        request = NewDescribeEventsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeEvents")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEvents require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEventsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeExportRequest() (request *DescribeExportRequest) {
    request = &DescribeExportRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeExport")
    
    
    return
}

func NewDescribeExportResponse() (response *DescribeExportResponse) {
    response = &DescribeExportResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeExport
// 查看任务式建模训练任务，Notebook，在线服务和批量预测任务日志下载任务状态API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeExport(request *DescribeExportRequest) (response *DescribeExportResponse, err error) {
    return c.DescribeExportWithContext(context.Background(), request)
}

// DescribeExport
// 查看任务式建模训练任务，Notebook，在线服务和批量预测任务日志下载任务状态API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeExportWithContext(ctx context.Context, request *DescribeExportRequest) (response *DescribeExportResponse, err error) {
    if request == nil {
        request = NewDescribeExportRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeExport")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeExport require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeExportResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInferTemplatesRequest() (request *DescribeInferTemplatesRequest) {
    request = &DescribeInferTemplatesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeInferTemplates")
    
    
    return
}

func NewDescribeInferTemplatesResponse() (response *DescribeInferTemplatesResponse) {
    response = &DescribeInferTemplatesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInferTemplates
// 已废弃，收敛到统一接口
//
// 
//
// 查询推理镜像模板
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeInferTemplates(request *DescribeInferTemplatesRequest) (response *DescribeInferTemplatesResponse, err error) {
    return c.DescribeInferTemplatesWithContext(context.Background(), request)
}

// DescribeInferTemplates
// 已废弃，收敛到统一接口
//
// 
//
// 查询推理镜像模板
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeInferTemplatesWithContext(ctx context.Context, request *DescribeInferTemplatesRequest) (response *DescribeInferTemplatesResponse, err error) {
    if request == nil {
        request = NewDescribeInferTemplatesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeInferTemplates")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInferTemplates require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInferTemplatesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeJudgeTemplateHintsRequest() (request *DescribeJudgeTemplateHintsRequest) {
    request = &DescribeJudgeTemplateHintsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeJudgeTemplateHints")
    
    
    return
}

func NewDescribeJudgeTemplateHintsResponse() (response *DescribeJudgeTemplateHintsResponse) {
    response = &DescribeJudgeTemplateHintsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeJudgeTemplateHints
// 获取打分模板输入提示
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeJudgeTemplateHints(request *DescribeJudgeTemplateHintsRequest) (response *DescribeJudgeTemplateHintsResponse, err error) {
    return c.DescribeJudgeTemplateHintsWithContext(context.Background(), request)
}

// DescribeJudgeTemplateHints
// 获取打分模板输入提示
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeJudgeTemplateHintsWithContext(ctx context.Context, request *DescribeJudgeTemplateHintsRequest) (response *DescribeJudgeTemplateHintsResponse, err error) {
    if request == nil {
        request = NewDescribeJudgeTemplateHintsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeJudgeTemplateHints")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeJudgeTemplateHints require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeJudgeTemplateHintsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeJudgedDatumRequest() (request *DescribeJudgedDatumRequest) {
    request = &DescribeJudgedDatumRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeJudgedDatum")
    
    
    return
}

func NewDescribeJudgedDatumResponse() (response *DescribeJudgedDatumResponse) {
    response = &DescribeJudgedDatumResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeJudgedDatum
// 获取评测后单条评测数据集内容
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeJudgedDatum(request *DescribeJudgedDatumRequest) (response *DescribeJudgedDatumResponse, err error) {
    return c.DescribeJudgedDatumWithContext(context.Background(), request)
}

// DescribeJudgedDatum
// 获取评测后单条评测数据集内容
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeJudgedDatumWithContext(ctx context.Context, request *DescribeJudgedDatumRequest) (response *DescribeJudgedDatumResponse, err error) {
    if request == nil {
        request = NewDescribeJudgedDatumRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeJudgedDatum")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeJudgedDatum require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeJudgedDatumResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeJudgedDatumScoringDetailRequest() (request *DescribeJudgedDatumScoringDetailRequest) {
    request = &DescribeJudgedDatumScoringDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeJudgedDatumScoringDetail")
    
    
    return
}

func NewDescribeJudgedDatumScoringDetailResponse() (response *DescribeJudgedDatumScoringDetailResponse) {
    response = &DescribeJudgedDatumScoringDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeJudgedDatumScoringDetail
// 获取单条评测结果详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeJudgedDatumScoringDetail(request *DescribeJudgedDatumScoringDetailRequest) (response *DescribeJudgedDatumScoringDetailResponse, err error) {
    return c.DescribeJudgedDatumScoringDetailWithContext(context.Background(), request)
}

// DescribeJudgedDatumScoringDetail
// 获取单条评测结果详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeJudgedDatumScoringDetailWithContext(ctx context.Context, request *DescribeJudgedDatumScoringDetailRequest) (response *DescribeJudgedDatumScoringDetailResponse, err error) {
    if request == nil {
        request = NewDescribeJudgedDatumScoringDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeJudgedDatumScoringDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeJudgedDatumScoringDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeJudgedDatumScoringDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeLLMAPIConnectivityRequest() (request *DescribeLLMAPIConnectivityRequest) {
    request = &DescribeLLMAPIConnectivityRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeLLMAPIConnectivity")
    
    
    return
}

func NewDescribeLLMAPIConnectivityResponse() (response *DescribeLLMAPIConnectivityResponse) {
    response = &DescribeLLMAPIConnectivityResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeLLMAPIConnectivity
// 模型评测第三方API连通性测试
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeLLMAPIConnectivity(request *DescribeLLMAPIConnectivityRequest) (response *DescribeLLMAPIConnectivityResponse, err error) {
    return c.DescribeLLMAPIConnectivityWithContext(context.Background(), request)
}

// DescribeLLMAPIConnectivity
// 模型评测第三方API连通性测试
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeLLMAPIConnectivityWithContext(ctx context.Context, request *DescribeLLMAPIConnectivityRequest) (response *DescribeLLMAPIConnectivityResponse, err error) {
    if request == nil {
        request = NewDescribeLLMAPIConnectivityRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeLLMAPIConnectivity")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeLLMAPIConnectivity require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeLLMAPIConnectivityResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeLatestComparisonEvaluationsRequest() (request *DescribeLatestComparisonEvaluationsRequest) {
    request = &DescribeLatestComparisonEvaluationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeLatestComparisonEvaluations")
    
    
    return
}

func NewDescribeLatestComparisonEvaluationsResponse() (response *DescribeLatestComparisonEvaluationsResponse) {
    response = &DescribeLatestComparisonEvaluationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeLatestComparisonEvaluations
// 获取该子用户上一次的模型对比情况，包括所选的任务，以及对应任务包含的模型、CFS评测集/开源数据集
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeLatestComparisonEvaluations(request *DescribeLatestComparisonEvaluationsRequest) (response *DescribeLatestComparisonEvaluationsResponse, err error) {
    return c.DescribeLatestComparisonEvaluationsWithContext(context.Background(), request)
}

// DescribeLatestComparisonEvaluations
// 获取该子用户上一次的模型对比情况，包括所选的任务，以及对应任务包含的模型、CFS评测集/开源数据集
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeLatestComparisonEvaluationsWithContext(ctx context.Context, request *DescribeLatestComparisonEvaluationsRequest) (response *DescribeLatestComparisonEvaluationsResponse, err error) {
    if request == nil {
        request = NewDescribeLatestComparisonEvaluationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeLatestComparisonEvaluations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeLatestComparisonEvaluations require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeLatestComparisonEvaluationsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeLogsRequest() (request *DescribeLogsRequest) {
    request = &DescribeLogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeLogs")
    
    
    return
}

func NewDescribeLogsResponse() (response *DescribeLogsResponse) {
    response = &DescribeLogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeLogs
// 获取任务式建模训练任务，Notebook，在线服务和批量预测任务的日志API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSIZEEXCEED = "FailedOperation.CLSSizeExceed"
//  FAILEDOPERATION_CONTEXTLIMITERROR = "FailedOperation.ContextLimitError"
func (c *Client) DescribeLogs(request *DescribeLogsRequest) (response *DescribeLogsResponse, err error) {
    return c.DescribeLogsWithContext(context.Background(), request)
}

// DescribeLogs
// 获取任务式建模训练任务，Notebook，在线服务和批量预测任务的日志API
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSIZEEXCEED = "FailedOperation.CLSSizeExceed"
//  FAILEDOPERATION_CONTEXTLIMITERROR = "FailedOperation.ContextLimitError"
func (c *Client) DescribeLogsWithContext(ctx context.Context, request *DescribeLogsRequest) (response *DescribeLogsResponse, err error) {
    if request == nil {
        request = NewDescribeLogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeLogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeLogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeLogsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelAccelerateTaskRequest() (request *DescribeModelAccelerateTaskRequest) {
    request = &DescribeModelAccelerateTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelAccelerateTask")
    
    
    return
}

func NewDescribeModelAccelerateTaskResponse() (response *DescribeModelAccelerateTaskResponse) {
    response = &DescribeModelAccelerateTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelAccelerateTask
// 查询模型优化任务详情
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeModelAccelerateTask(request *DescribeModelAccelerateTaskRequest) (response *DescribeModelAccelerateTaskResponse, err error) {
    return c.DescribeModelAccelerateTaskWithContext(context.Background(), request)
}

// DescribeModelAccelerateTask
// 查询模型优化任务详情
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeModelAccelerateTaskWithContext(ctx context.Context, request *DescribeModelAccelerateTaskRequest) (response *DescribeModelAccelerateTaskResponse, err error) {
    if request == nil {
        request = NewDescribeModelAccelerateTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelAccelerateTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelAccelerateTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelAccelerateTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelAccelerateVersionsRequest() (request *DescribeModelAccelerateVersionsRequest) {
    request = &DescribeModelAccelerateVersionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelAccelerateVersions")
    
    
    return
}

func NewDescribeModelAccelerateVersionsResponse() (response *DescribeModelAccelerateVersionsResponse) {
    response = &DescribeModelAccelerateVersionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelAccelerateVersions
// 模型加速之后的模型版本列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CAMFAILURE = "FailedOperation.CAMFailure"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelAccelerateVersions(request *DescribeModelAccelerateVersionsRequest) (response *DescribeModelAccelerateVersionsResponse, err error) {
    return c.DescribeModelAccelerateVersionsWithContext(context.Background(), request)
}

// DescribeModelAccelerateVersions
// 模型加速之后的模型版本列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_NOPERMISSION = "AuthFailure.NoPermission"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CAMFAILURE = "FailedOperation.CAMFailure"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelAccelerateVersionsWithContext(ctx context.Context, request *DescribeModelAccelerateVersionsRequest) (response *DescribeModelAccelerateVersionsResponse, err error) {
    if request == nil {
        request = NewDescribeModelAccelerateVersionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelAccelerateVersions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelAccelerateVersions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelAccelerateVersionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelServiceRequest() (request *DescribeModelServiceRequest) {
    request = &DescribeModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelService")
    
    
    return
}

func NewDescribeModelServiceResponse() (response *DescribeModelServiceResponse) {
    response = &DescribeModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelService
// 查询单个服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
//  INVALIDPARAMETERVALUE_CLSCONFIGREQUIRED = "InvalidParameterValue.ClsConfigRequired"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelService(request *DescribeModelServiceRequest) (response *DescribeModelServiceResponse, err error) {
    return c.DescribeModelServiceWithContext(context.Background(), request)
}

// DescribeModelService
// 查询单个服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
//  INVALIDPARAMETERVALUE_CLSCONFIGREQUIRED = "InvalidParameterValue.ClsConfigRequired"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceWithContext(ctx context.Context, request *DescribeModelServiceRequest) (response *DescribeModelServiceResponse, err error) {
    if request == nil {
        request = NewDescribeModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelServiceCallInfoRequest() (request *DescribeModelServiceCallInfoRequest) {
    request = &DescribeModelServiceCallInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelServiceCallInfo")
    
    
    return
}

func NewDescribeModelServiceCallInfoResponse() (response *DescribeModelServiceCallInfoResponse) {
    response = &DescribeModelServiceCallInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelServiceCallInfo
// 展示服务的调用信息
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceCallInfo(request *DescribeModelServiceCallInfoRequest) (response *DescribeModelServiceCallInfoResponse, err error) {
    return c.DescribeModelServiceCallInfoWithContext(context.Background(), request)
}

// DescribeModelServiceCallInfo
// 展示服务的调用信息
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceCallInfoWithContext(ctx context.Context, request *DescribeModelServiceCallInfoRequest) (response *DescribeModelServiceCallInfoResponse, err error) {
    if request == nil {
        request = NewDescribeModelServiceCallInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelServiceCallInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelServiceCallInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelServiceCallInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelServiceGroupRequest() (request *DescribeModelServiceGroupRequest) {
    request = &DescribeModelServiceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelServiceGroup")
    
    
    return
}

func NewDescribeModelServiceGroupResponse() (response *DescribeModelServiceGroupResponse) {
    response = &DescribeModelServiceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelServiceGroup
// 查询单个服务组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceGroup(request *DescribeModelServiceGroupRequest) (response *DescribeModelServiceGroupResponse, err error) {
    return c.DescribeModelServiceGroupWithContext(context.Background(), request)
}

// DescribeModelServiceGroup
// 查询单个服务组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceGroupWithContext(ctx context.Context, request *DescribeModelServiceGroupRequest) (response *DescribeModelServiceGroupResponse, err error) {
    if request == nil {
        request = NewDescribeModelServiceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelServiceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelServiceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelServiceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelServiceGroupsRequest() (request *DescribeModelServiceGroupsRequest) {
    request = &DescribeModelServiceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelServiceGroups")
    
    
    return
}

func NewDescribeModelServiceGroupsResponse() (response *DescribeModelServiceGroupsResponse) {
    response = &DescribeModelServiceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelServiceGroups
// 列举在线推理服务组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceGroups(request *DescribeModelServiceGroupsRequest) (response *DescribeModelServiceGroupsResponse, err error) {
    return c.DescribeModelServiceGroupsWithContext(context.Background(), request)
}

// DescribeModelServiceGroups
// 列举在线推理服务组
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeModelServiceGroupsWithContext(ctx context.Context, request *DescribeModelServiceGroupsRequest) (response *DescribeModelServiceGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeModelServiceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelServiceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelServiceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelServiceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelServiceHotUpdatedRequest() (request *DescribeModelServiceHotUpdatedRequest) {
    request = &DescribeModelServiceHotUpdatedRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeModelServiceHotUpdated")
    
    
    return
}

func NewDescribeModelServiceHotUpdatedResponse() (response *DescribeModelServiceHotUpdatedResponse) {
    response = &DescribeModelServiceHotUpdatedResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelServiceHotUpdated
// 用于查询模型服务能否开启热更新
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeModelServiceHotUpdated(request *DescribeModelServiceHotUpdatedRequest) (response *DescribeModelServiceHotUpdatedResponse, err error) {
    return c.DescribeModelServiceHotUpdatedWithContext(context.Background(), request)
}

// DescribeModelServiceHotUpdated
// 用于查询模型服务能否开启热更新
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeModelServiceHotUpdatedWithContext(ctx context.Context, request *DescribeModelServiceHotUpdatedRequest) (response *DescribeModelServiceHotUpdatedResponse, err error) {
    if request == nil {
        request = NewDescribeModelServiceHotUpdatedRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeModelServiceHotUpdated")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelServiceHotUpdated require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelServiceHotUpdatedResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMountInstanceRequest() (request *DescribeMountInstanceRequest) {
    request = &DescribeMountInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeMountInstance")
    
    
    return
}

func NewDescribeMountInstanceResponse() (response *DescribeMountInstanceResponse) {
    response = &DescribeMountInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMountInstance
// DescribeMountInstance
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountInstance(request *DescribeMountInstanceRequest) (response *DescribeMountInstanceResponse, err error) {
    return c.DescribeMountInstanceWithContext(context.Background(), request)
}

// DescribeMountInstance
// DescribeMountInstance
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountInstanceWithContext(ctx context.Context, request *DescribeMountInstanceRequest) (response *DescribeMountInstanceResponse, err error) {
    if request == nil {
        request = NewDescribeMountInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeMountInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMountInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMountInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMountInstancesRequest() (request *DescribeMountInstancesRequest) {
    request = &DescribeMountInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeMountInstances")
    
    
    return
}

func NewDescribeMountInstancesResponse() (response *DescribeMountInstancesResponse) {
    response = &DescribeMountInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMountInstances
// 非数据源挂载时获取实例列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountInstances(request *DescribeMountInstancesRequest) (response *DescribeMountInstancesResponse, err error) {
    return c.DescribeMountInstancesWithContext(context.Background(), request)
}

// DescribeMountInstances
// 非数据源挂载时获取实例列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountInstancesWithContext(ctx context.Context, request *DescribeMountInstancesRequest) (response *DescribeMountInstancesResponse, err error) {
    if request == nil {
        request = NewDescribeMountInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeMountInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMountInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMountInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMountLimitsRequest() (request *DescribeMountLimitsRequest) {
    request = &DescribeMountLimitsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeMountLimits")
    
    
    return
}

func NewDescribeMountLimitsResponse() (response *DescribeMountLimitsResponse) {
    response = &DescribeMountLimitsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMountLimits
// 获取挂载限制列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountLimits(request *DescribeMountLimitsRequest) (response *DescribeMountLimitsResponse, err error) {
    return c.DescribeMountLimitsWithContext(context.Background(), request)
}

// DescribeMountLimits
// 获取挂载限制列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeMountLimitsWithContext(ctx context.Context, request *DescribeMountLimitsRequest) (response *DescribeMountLimitsResponse, err error) {
    if request == nil {
        request = NewDescribeMountLimitsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeMountLimits")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMountLimits require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMountLimitsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeNotebookRequest() (request *DescribeNotebookRequest) {
    request = &DescribeNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeNotebook")
    
    
    return
}

func NewDescribeNotebookResponse() (response *DescribeNotebookResponse) {
    response = &DescribeNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeNotebook
// Notebook详情
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYBINDINGTAGSFAILED = "FailedOperation.QueryBindingTagsFailed"
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeNotebook(request *DescribeNotebookRequest) (response *DescribeNotebookResponse, err error) {
    return c.DescribeNotebookWithContext(context.Background(), request)
}

// DescribeNotebook
// Notebook详情
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_QUERYBINDINGTAGSFAILED = "FailedOperation.QueryBindingTagsFailed"
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeNotebookWithContext(ctx context.Context, request *DescribeNotebookRequest) (response *DescribeNotebookResponse, err error) {
    if request == nil {
        request = NewDescribeNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeNotebooksRequest() (request *DescribeNotebooksRequest) {
    request = &DescribeNotebooksRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeNotebooks")
    
    
    return
}

func NewDescribeNotebooksResponse() (response *DescribeNotebooksResponse) {
    response = &DescribeNotebooksResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeNotebooks
// Notebook列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_CHECKBILLINGWHITELISTFAILED = "FailedOperation.CheckBillingWhiteListFailed"
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_FILTERKEYSTATUSCONFLICTWITHCHARGESTATUS = "InvalidParameter.FilterKeyStatusConflictWithChargeStatus"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeNotebooks(request *DescribeNotebooksRequest) (response *DescribeNotebooksResponse, err error) {
    return c.DescribeNotebooksWithContext(context.Background(), request)
}

// DescribeNotebooks
// Notebook列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_CHECKBILLINGWHITELISTFAILED = "FailedOperation.CheckBillingWhiteListFailed"
//  FAILEDOPERATION_QUERYPRICEFAILED = "FailedOperation.QueryPriceFailed"
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_FILTERKEYSTATUSCONFLICTWITHCHARGESTATUS = "InvalidParameter.FilterKeyStatusConflictWithChargeStatus"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeNotebooksWithContext(ctx context.Context, request *DescribeNotebooksRequest) (response *DescribeNotebooksResponse, err error) {
    if request == nil {
        request = NewDescribeNotebooksRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeNotebooks")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeNotebooks require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeNotebooksResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationRequest() (request *DescribeObjectiveEvaluationRequest) {
    request = &DescribeObjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluation")
    
    
    return
}

func NewDescribeObjectiveEvaluationResponse() (response *DescribeObjectiveEvaluationResponse) {
    response = &DescribeObjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluation
// 获取客观评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluation(request *DescribeObjectiveEvaluationRequest) (response *DescribeObjectiveEvaluationResponse, err error) {
    return c.DescribeObjectiveEvaluationWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluation
// 获取客观评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationWithContext(ctx context.Context, request *DescribeObjectiveEvaluationRequest) (response *DescribeObjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationDraftRequest() (request *DescribeObjectiveEvaluationDraftRequest) {
    request = &DescribeObjectiveEvaluationDraftRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluationDraft")
    
    
    return
}

func NewDescribeObjectiveEvaluationDraftResponse() (response *DescribeObjectiveEvaluationDraftResponse) {
    response = &DescribeObjectiveEvaluationDraftResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluationDraft
// 获取客观评测草稿
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeObjectiveEvaluationDraft(request *DescribeObjectiveEvaluationDraftRequest) (response *DescribeObjectiveEvaluationDraftResponse, err error) {
    return c.DescribeObjectiveEvaluationDraftWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluationDraft
// 获取客观评测草稿
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeObjectiveEvaluationDraftWithContext(ctx context.Context, request *DescribeObjectiveEvaluationDraftRequest) (response *DescribeObjectiveEvaluationDraftResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationDraftRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluationDraft")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluationDraft require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationDraftResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationMetricsRequest() (request *DescribeObjectiveEvaluationMetricsRequest) {
    request = &DescribeObjectiveEvaluationMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluationMetrics")
    
    
    return
}

func NewDescribeObjectiveEvaluationMetricsResponse() (response *DescribeObjectiveEvaluationMetricsResponse) {
    response = &DescribeObjectiveEvaluationMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluationMetrics
// 获取自动评测整体指标
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeObjectiveEvaluationMetrics(request *DescribeObjectiveEvaluationMetricsRequest) (response *DescribeObjectiveEvaluationMetricsResponse, err error) {
    return c.DescribeObjectiveEvaluationMetricsWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluationMetrics
// 获取自动评测整体指标
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeObjectiveEvaluationMetricsWithContext(ctx context.Context, request *DescribeObjectiveEvaluationMetricsRequest) (response *DescribeObjectiveEvaluationMetricsResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluationMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluationMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationOutputsRequest() (request *DescribeObjectiveEvaluationOutputsRequest) {
    request = &DescribeObjectiveEvaluationOutputsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluationOutputs")
    
    
    return
}

func NewDescribeObjectiveEvaluationOutputsResponse() (response *DescribeObjectiveEvaluationOutputsResponse) {
    response = &DescribeObjectiveEvaluationOutputsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluationOutputs
// 获取客观评测模型推理输出
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationOutputs(request *DescribeObjectiveEvaluationOutputsRequest) (response *DescribeObjectiveEvaluationOutputsResponse, err error) {
    return c.DescribeObjectiveEvaluationOutputsWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluationOutputs
// 获取客观评测模型推理输出
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationOutputsWithContext(ctx context.Context, request *DescribeObjectiveEvaluationOutputsRequest) (response *DescribeObjectiveEvaluationOutputsResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationOutputsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluationOutputs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluationOutputs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationOutputsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationProgressRequest() (request *DescribeObjectiveEvaluationProgressRequest) {
    request = &DescribeObjectiveEvaluationProgressRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluationProgress")
    
    
    return
}

func NewDescribeObjectiveEvaluationProgressResponse() (response *DescribeObjectiveEvaluationProgressResponse) {
    response = &DescribeObjectiveEvaluationProgressResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluationProgress
// 获取客观评测推理进度
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationProgress(request *DescribeObjectiveEvaluationProgressRequest) (response *DescribeObjectiveEvaluationProgressResponse, err error) {
    return c.DescribeObjectiveEvaluationProgressWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluationProgress
// 获取客观评测推理进度
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationProgressWithContext(ctx context.Context, request *DescribeObjectiveEvaluationProgressRequest) (response *DescribeObjectiveEvaluationProgressResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationProgressRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluationProgress")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluationProgress require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationProgressResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationReuseCandidatesRequest() (request *DescribeObjectiveEvaluationReuseCandidatesRequest) {
    request = &DescribeObjectiveEvaluationReuseCandidatesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluationReuseCandidates")
    
    
    return
}

func NewDescribeObjectiveEvaluationReuseCandidatesResponse() (response *DescribeObjectiveEvaluationReuseCandidatesResponse) {
    response = &DescribeObjectiveEvaluationReuseCandidatesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluationReuseCandidates
// 获取自动评测复用已有结果的 execution 候选
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationReuseCandidates(request *DescribeObjectiveEvaluationReuseCandidatesRequest) (response *DescribeObjectiveEvaluationReuseCandidatesResponse, err error) {
    return c.DescribeObjectiveEvaluationReuseCandidatesWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluationReuseCandidates
// 获取自动评测复用已有结果的 execution 候选
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationReuseCandidatesWithContext(ctx context.Context, request *DescribeObjectiveEvaluationReuseCandidatesRequest) (response *DescribeObjectiveEvaluationReuseCandidatesResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationReuseCandidatesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluationReuseCandidates")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluationReuseCandidates require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationReuseCandidatesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeObjectiveEvaluationsRequest() (request *DescribeObjectiveEvaluationsRequest) {
    request = &DescribeObjectiveEvaluationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeObjectiveEvaluations")
    
    
    return
}

func NewDescribeObjectiveEvaluationsResponse() (response *DescribeObjectiveEvaluationsResponse) {
    response = &DescribeObjectiveEvaluationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeObjectiveEvaluations
// 获取客观评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluations(request *DescribeObjectiveEvaluationsRequest) (response *DescribeObjectiveEvaluationsResponse, err error) {
    return c.DescribeObjectiveEvaluationsWithContext(context.Background(), request)
}

// DescribeObjectiveEvaluations
// 获取客观评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeObjectiveEvaluationsWithContext(ctx context.Context, request *DescribeObjectiveEvaluationsRequest) (response *DescribeObjectiveEvaluationsResponse, err error) {
    if request == nil {
        request = NewDescribeObjectiveEvaluationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeObjectiveEvaluations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeObjectiveEvaluations require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeObjectiveEvaluationsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePerformanceEvaluationRequest() (request *DescribePerformanceEvaluationRequest) {
    request = &DescribePerformanceEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePerformanceEvaluation")
    
    
    return
}

func NewDescribePerformanceEvaluationResponse() (response *DescribePerformanceEvaluationResponse) {
    response = &DescribePerformanceEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePerformanceEvaluation
// 获取性能评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluation(request *DescribePerformanceEvaluationRequest) (response *DescribePerformanceEvaluationResponse, err error) {
    return c.DescribePerformanceEvaluationWithContext(context.Background(), request)
}

// DescribePerformanceEvaluation
// 获取性能评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationWithContext(ctx context.Context, request *DescribePerformanceEvaluationRequest) (response *DescribePerformanceEvaluationResponse, err error) {
    if request == nil {
        request = NewDescribePerformanceEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePerformanceEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePerformanceEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePerformanceEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePerformanceEvaluationListRequest() (request *DescribePerformanceEvaluationListRequest) {
    request = &DescribePerformanceEvaluationListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePerformanceEvaluationList")
    
    
    return
}

func NewDescribePerformanceEvaluationListResponse() (response *DescribePerformanceEvaluationListResponse) {
    response = &DescribePerformanceEvaluationListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePerformanceEvaluationList
// 获取性能评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationList(request *DescribePerformanceEvaluationListRequest) (response *DescribePerformanceEvaluationListResponse, err error) {
    return c.DescribePerformanceEvaluationListWithContext(context.Background(), request)
}

// DescribePerformanceEvaluationList
// 获取性能评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationListWithContext(ctx context.Context, request *DescribePerformanceEvaluationListRequest) (response *DescribePerformanceEvaluationListResponse, err error) {
    if request == nil {
        request = NewDescribePerformanceEvaluationListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePerformanceEvaluationList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePerformanceEvaluationList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePerformanceEvaluationListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePerformanceEvaluationMetricsRequest() (request *DescribePerformanceEvaluationMetricsRequest) {
    request = &DescribePerformanceEvaluationMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePerformanceEvaluationMetrics")
    
    
    return
}

func NewDescribePerformanceEvaluationMetricsResponse() (response *DescribePerformanceEvaluationMetricsResponse) {
    response = &DescribePerformanceEvaluationMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePerformanceEvaluationMetrics
// 获取性能评测整体结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationMetrics(request *DescribePerformanceEvaluationMetricsRequest) (response *DescribePerformanceEvaluationMetricsResponse, err error) {
    return c.DescribePerformanceEvaluationMetricsWithContext(context.Background(), request)
}

// DescribePerformanceEvaluationMetrics
// 获取性能评测整体结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationMetricsWithContext(ctx context.Context, request *DescribePerformanceEvaluationMetricsRequest) (response *DescribePerformanceEvaluationMetricsResponse, err error) {
    if request == nil {
        request = NewDescribePerformanceEvaluationMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePerformanceEvaluationMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePerformanceEvaluationMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePerformanceEvaluationMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePerformanceEvaluationOutputsRequest() (request *DescribePerformanceEvaluationOutputsRequest) {
    request = &DescribePerformanceEvaluationOutputsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePerformanceEvaluationOutputs")
    
    
    return
}

func NewDescribePerformanceEvaluationOutputsResponse() (response *DescribePerformanceEvaluationOutputsResponse) {
    response = &DescribePerformanceEvaluationOutputsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePerformanceEvaluationOutputs
// 获取性能评测结果下载链接
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationOutputs(request *DescribePerformanceEvaluationOutputsRequest) (response *DescribePerformanceEvaluationOutputsResponse, err error) {
    return c.DescribePerformanceEvaluationOutputsWithContext(context.Background(), request)
}

// DescribePerformanceEvaluationOutputs
// 获取性能评测结果下载链接
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationOutputsWithContext(ctx context.Context, request *DescribePerformanceEvaluationOutputsRequest) (response *DescribePerformanceEvaluationOutputsResponse, err error) {
    if request == nil {
        request = NewDescribePerformanceEvaluationOutputsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePerformanceEvaluationOutputs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePerformanceEvaluationOutputs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePerformanceEvaluationOutputsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePerformanceEvaluationReuseCandidatesRequest() (request *DescribePerformanceEvaluationReuseCandidatesRequest) {
    request = &DescribePerformanceEvaluationReuseCandidatesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePerformanceEvaluationReuseCandidates")
    
    
    return
}

func NewDescribePerformanceEvaluationReuseCandidatesResponse() (response *DescribePerformanceEvaluationReuseCandidatesResponse) {
    response = &DescribePerformanceEvaluationReuseCandidatesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePerformanceEvaluationReuseCandidates
// 获取性能评测复用已有结果的执行记录候选结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationReuseCandidates(request *DescribePerformanceEvaluationReuseCandidatesRequest) (response *DescribePerformanceEvaluationReuseCandidatesResponse, err error) {
    return c.DescribePerformanceEvaluationReuseCandidatesWithContext(context.Background(), request)
}

// DescribePerformanceEvaluationReuseCandidates
// 获取性能评测复用已有结果的执行记录候选结果
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePerformanceEvaluationReuseCandidatesWithContext(ctx context.Context, request *DescribePerformanceEvaluationReuseCandidatesRequest) (response *DescribePerformanceEvaluationReuseCandidatesResponse, err error) {
    if request == nil {
        request = NewDescribePerformanceEvaluationReuseCandidatesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePerformanceEvaluationReuseCandidates")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePerformanceEvaluationReuseCandidates require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePerformanceEvaluationReuseCandidatesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformImagesRequest() (request *DescribePlatformImagesRequest) {
    request = &DescribePlatformImagesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePlatformImages")
    
    
    return
}

func NewDescribePlatformImagesResponse() (response *DescribePlatformImagesResponse) {
    response = &DescribePlatformImagesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformImages
// 查询平台镜像信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
func (c *Client) DescribePlatformImages(request *DescribePlatformImagesRequest) (response *DescribePlatformImagesResponse, err error) {
    return c.DescribePlatformImagesWithContext(context.Background(), request)
}

// DescribePlatformImages
// 查询平台镜像信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
func (c *Client) DescribePlatformImagesWithContext(ctx context.Context, request *DescribePlatformImagesRequest) (response *DescribePlatformImagesResponse, err error) {
    if request == nil {
        request = NewDescribePlatformImagesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePlatformImages")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformImages require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformImagesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePresetImageListRequest() (request *DescribePresetImageListRequest) {
    request = &DescribePresetImageListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePresetImageList")
    
    
    return
}

func NewDescribePresetImageListResponse() (response *DescribePresetImageListResponse) {
    response = &DescribePresetImageListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePresetImageList
// 该接口用于查询内置镜像列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
func (c *Client) DescribePresetImageList(request *DescribePresetImageListRequest) (response *DescribePresetImageListResponse, err error) {
    return c.DescribePresetImageListWithContext(context.Background(), request)
}

// DescribePresetImageList
// 该接口用于查询内置镜像列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_BADNAME = "InvalidParameterValue.BadName"
func (c *Client) DescribePresetImageListWithContext(ctx context.Context, request *DescribePresetImageListRequest) (response *DescribePresetImageListResponse, err error) {
    if request == nil {
        request = NewDescribePresetImageListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePresetImageList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePresetImageList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePresetImageListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePublicAlgoVersionListRequest() (request *DescribePublicAlgoVersionListRequest) {
    request = &DescribePublicAlgoVersionListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribePublicAlgoVersionList")
    
    
    return
}

func NewDescribePublicAlgoVersionListResponse() (response *DescribePublicAlgoVersionListResponse) {
    response = &DescribePublicAlgoVersionListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePublicAlgoVersionList
// 公共算法版本列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribePublicAlgoVersionList(request *DescribePublicAlgoVersionListRequest) (response *DescribePublicAlgoVersionListResponse, err error) {
    return c.DescribePublicAlgoVersionListWithContext(context.Background(), request)
}

// DescribePublicAlgoVersionList
// 公共算法版本列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribePublicAlgoVersionListWithContext(ctx context.Context, request *DescribePublicAlgoVersionListRequest) (response *DescribePublicAlgoVersionListResponse, err error) {
    if request == nil {
        request = NewDescribePublicAlgoVersionListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribePublicAlgoVersionList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePublicAlgoVersionList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePublicAlgoVersionListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRoleRequest() (request *DescribeRoleRequest) {
    request = &DescribeRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeRole")
    
    
    return
}

func NewDescribeRoleResponse() (response *DescribeRoleResponse) {
    response = &DescribeRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRole
// 获取角色详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRole(request *DescribeRoleRequest) (response *DescribeRoleResponse, err error) {
    return c.DescribeRoleWithContext(context.Background(), request)
}

// DescribeRole
// 获取角色详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRoleWithContext(ctx context.Context, request *DescribeRoleRequest) (response *DescribeRoleResponse, err error) {
    if request == nil {
        request = NewDescribeRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRoleResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRoleUsersRequest() (request *DescribeRoleUsersRequest) {
    request = &DescribeRoleUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeRoleUsers")
    
    
    return
}

func NewDescribeRoleUsersResponse() (response *DescribeRoleUsersResponse) {
    response = &DescribeRoleUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRoleUsers
// 获取角色下已授权的用户列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRoleUsers(request *DescribeRoleUsersRequest) (response *DescribeRoleUsersResponse, err error) {
    return c.DescribeRoleUsersWithContext(context.Background(), request)
}

// DescribeRoleUsers
// 获取角色下已授权的用户列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRoleUsersWithContext(ctx context.Context, request *DescribeRoleUsersRequest) (response *DescribeRoleUsersResponse, err error) {
    if request == nil {
        request = NewDescribeRoleUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeRoleUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRoleUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRoleUsersResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRolesRequest() (request *DescribeRolesRequest) {
    request = &DescribeRolesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeRoles")
    
    
    return
}

func NewDescribeRolesResponse() (response *DescribeRolesResponse) {
    response = &DescribeRolesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRoles
// 获取角色列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRoles(request *DescribeRolesRequest) (response *DescribeRolesResponse, err error) {
    return c.DescribeRolesWithContext(context.Background(), request)
}

// DescribeRoles
// 获取角色列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeRolesWithContext(ctx context.Context, request *DescribeRolesRequest) (response *DescribeRolesResponse, err error) {
    if request == nil {
        request = NewDescribeRolesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeRoles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRoles require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRolesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeScoringDetailRequest() (request *DescribeScoringDetailRequest) {
    request = &DescribeScoringDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeScoringDetail")
    
    
    return
}

func NewDescribeScoringDetailResponse() (response *DescribeScoringDetailResponse) {
    response = &DescribeScoringDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeScoringDetail
// 获取打分页面的信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeScoringDetail(request *DescribeScoringDetailRequest) (response *DescribeScoringDetailResponse, err error) {
    return c.DescribeScoringDetailWithContext(context.Background(), request)
}

// DescribeScoringDetail
// 获取打分页面的信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeScoringDetailWithContext(ctx context.Context, request *DescribeScoringDetailRequest) (response *DescribeScoringDetailResponse, err error) {
    if request == nil {
        request = NewDescribeScoringDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeScoringDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeScoringDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeScoringDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSubAccountLinuxUserInfosRequest() (request *DescribeSubAccountLinuxUserInfosRequest) {
    request = &DescribeSubAccountLinuxUserInfosRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeSubAccountLinuxUserInfos")
    
    
    return
}

func NewDescribeSubAccountLinuxUserInfosResponse() (response *DescribeSubAccountLinuxUserInfosResponse) {
    response = &DescribeSubAccountLinuxUserInfosResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSubAccountLinuxUserInfos
// 批量查询子账号Linux用户信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
func (c *Client) DescribeSubAccountLinuxUserInfos(request *DescribeSubAccountLinuxUserInfosRequest) (response *DescribeSubAccountLinuxUserInfosResponse, err error) {
    return c.DescribeSubAccountLinuxUserInfosWithContext(context.Background(), request)
}

// DescribeSubAccountLinuxUserInfos
// 批量查询子账号Linux用户信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
func (c *Client) DescribeSubAccountLinuxUserInfosWithContext(ctx context.Context, request *DescribeSubAccountLinuxUserInfosRequest) (response *DescribeSubAccountLinuxUserInfosResponse, err error) {
    if request == nil {
        request = NewDescribeSubAccountLinuxUserInfosRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeSubAccountLinuxUserInfos")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSubAccountLinuxUserInfos require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSubAccountLinuxUserInfosResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSubjectiveEvaluationRequest() (request *DescribeSubjectiveEvaluationRequest) {
    request = &DescribeSubjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeSubjectiveEvaluation")
    
    
    return
}

func NewDescribeSubjectiveEvaluationResponse() (response *DescribeSubjectiveEvaluationResponse) {
    response = &DescribeSubjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSubjectiveEvaluation
// 获取主观评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluation(request *DescribeSubjectiveEvaluationRequest) (response *DescribeSubjectiveEvaluationResponse, err error) {
    return c.DescribeSubjectiveEvaluationWithContext(context.Background(), request)
}

// DescribeSubjectiveEvaluation
// 获取主观评测详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationWithContext(ctx context.Context, request *DescribeSubjectiveEvaluationRequest) (response *DescribeSubjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewDescribeSubjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeSubjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSubjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSubjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSubjectiveEvaluationOutputsRequest() (request *DescribeSubjectiveEvaluationOutputsRequest) {
    request = &DescribeSubjectiveEvaluationOutputsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeSubjectiveEvaluationOutputs")
    
    
    return
}

func NewDescribeSubjectiveEvaluationOutputsResponse() (response *DescribeSubjectiveEvaluationOutputsResponse) {
    response = &DescribeSubjectiveEvaluationOutputsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSubjectiveEvaluationOutputs
// 获取主观评测模型推理输出
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationOutputs(request *DescribeSubjectiveEvaluationOutputsRequest) (response *DescribeSubjectiveEvaluationOutputsResponse, err error) {
    return c.DescribeSubjectiveEvaluationOutputsWithContext(context.Background(), request)
}

// DescribeSubjectiveEvaluationOutputs
// 获取主观评测模型推理输出
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationOutputsWithContext(ctx context.Context, request *DescribeSubjectiveEvaluationOutputsRequest) (response *DescribeSubjectiveEvaluationOutputsResponse, err error) {
    if request == nil {
        request = NewDescribeSubjectiveEvaluationOutputsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeSubjectiveEvaluationOutputs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSubjectiveEvaluationOutputs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSubjectiveEvaluationOutputsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSubjectiveEvaluationProgressRequest() (request *DescribeSubjectiveEvaluationProgressRequest) {
    request = &DescribeSubjectiveEvaluationProgressRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeSubjectiveEvaluationProgress")
    
    
    return
}

func NewDescribeSubjectiveEvaluationProgressResponse() (response *DescribeSubjectiveEvaluationProgressResponse) {
    response = &DescribeSubjectiveEvaluationProgressResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSubjectiveEvaluationProgress
// 获取主观评测推理进度接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationProgress(request *DescribeSubjectiveEvaluationProgressRequest) (response *DescribeSubjectiveEvaluationProgressResponse, err error) {
    return c.DescribeSubjectiveEvaluationProgressWithContext(context.Background(), request)
}

// DescribeSubjectiveEvaluationProgress
// 获取主观评测推理进度接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationProgressWithContext(ctx context.Context, request *DescribeSubjectiveEvaluationProgressRequest) (response *DescribeSubjectiveEvaluationProgressResponse, err error) {
    if request == nil {
        request = NewDescribeSubjectiveEvaluationProgressRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeSubjectiveEvaluationProgress")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSubjectiveEvaluationProgress require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSubjectiveEvaluationProgressResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSubjectiveEvaluationsRequest() (request *DescribeSubjectiveEvaluationsRequest) {
    request = &DescribeSubjectiveEvaluationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeSubjectiveEvaluations")
    
    
    return
}

func NewDescribeSubjectiveEvaluationsResponse() (response *DescribeSubjectiveEvaluationsResponse) {
    response = &DescribeSubjectiveEvaluationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSubjectiveEvaluations
// 获取主观评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluations(request *DescribeSubjectiveEvaluationsRequest) (response *DescribeSubjectiveEvaluationsResponse, err error) {
    return c.DescribeSubjectiveEvaluationsWithContext(context.Background(), request)
}

// DescribeSubjectiveEvaluations
// 获取主观评测任务列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeSubjectiveEvaluationsWithContext(ctx context.Context, request *DescribeSubjectiveEvaluationsRequest) (response *DescribeSubjectiveEvaluationsResponse, err error) {
    if request == nil {
        request = NewDescribeSubjectiveEvaluationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeSubjectiveEvaluations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSubjectiveEvaluations require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSubjectiveEvaluationsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingModelVersionRequest() (request *DescribeTrainingModelVersionRequest) {
    request = &DescribeTrainingModelVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingModelVersion")
    
    
    return
}

func NewDescribeTrainingModelVersionResponse() (response *DescribeTrainingModelVersionResponse) {
    response = &DescribeTrainingModelVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingModelVersion
// 查询模型版本
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingModelVersion(request *DescribeTrainingModelVersionRequest) (response *DescribeTrainingModelVersionResponse, err error) {
    return c.DescribeTrainingModelVersionWithContext(context.Background(), request)
}

// DescribeTrainingModelVersion
// 查询模型版本
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingModelVersionWithContext(ctx context.Context, request *DescribeTrainingModelVersionRequest) (response *DescribeTrainingModelVersionResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingModelVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingModelVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingModelVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingModelVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingModelVersionsRequest() (request *DescribeTrainingModelVersionsRequest) {
    request = &DescribeTrainingModelVersionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingModelVersions")
    
    
    return
}

func NewDescribeTrainingModelVersionsResponse() (response *DescribeTrainingModelVersionsResponse) {
    response = &DescribeTrainingModelVersionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingModelVersions
// 模型版本列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NOMODEL = "ResourceNotFound.NoModel"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingModelVersions(request *DescribeTrainingModelVersionsRequest) (response *DescribeTrainingModelVersionsResponse, err error) {
    return c.DescribeTrainingModelVersionsWithContext(context.Background(), request)
}

// DescribeTrainingModelVersions
// 模型版本列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NOMODEL = "ResourceNotFound.NoModel"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingModelVersionsWithContext(ctx context.Context, request *DescribeTrainingModelVersionsRequest) (response *DescribeTrainingModelVersionsResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingModelVersionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingModelVersions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingModelVersions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingModelVersionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingTaskRequest() (request *DescribeTrainingTaskRequest) {
    request = &DescribeTrainingTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingTask")
    
    
    return
}

func NewDescribeTrainingTaskResponse() (response *DescribeTrainingTaskResponse) {
    response = &DescribeTrainingTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingTask
// 训练任务详情
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeTrainingTask(request *DescribeTrainingTaskRequest) (response *DescribeTrainingTaskResponse, err error) {
    return c.DescribeTrainingTaskWithContext(context.Background(), request)
}

// DescribeTrainingTask
// 训练任务详情
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeTrainingTaskWithContext(ctx context.Context, request *DescribeTrainingTaskRequest) (response *DescribeTrainingTaskResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingTaskPodUrlRequest() (request *DescribeTrainingTaskPodUrlRequest) {
    request = &DescribeTrainingTaskPodUrlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingTaskPodUrl")
    
    
    return
}

func NewDescribeTrainingTaskPodUrlResponse() (response *DescribeTrainingTaskPodUrlResponse) {
    response = &DescribeTrainingTaskPodUrlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingTaskPodUrl
// 获取单个训练任务实例的登录链接
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingTaskPodUrl(request *DescribeTrainingTaskPodUrlRequest) (response *DescribeTrainingTaskPodUrlResponse, err error) {
    return c.DescribeTrainingTaskPodUrlWithContext(context.Background(), request)
}

// DescribeTrainingTaskPodUrl
// 获取单个训练任务实例的登录链接
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingTaskPodUrlWithContext(ctx context.Context, request *DescribeTrainingTaskPodUrlRequest) (response *DescribeTrainingTaskPodUrlResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingTaskPodUrlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingTaskPodUrl")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingTaskPodUrl require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingTaskPodUrlResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingTaskPodsRequest() (request *DescribeTrainingTaskPodsRequest) {
    request = &DescribeTrainingTaskPodsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingTaskPods")
    
    
    return
}

func NewDescribeTrainingTaskPodsResponse() (response *DescribeTrainingTaskPodsResponse) {
    response = &DescribeTrainingTaskPodsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingTaskPods
// 训练任务pod列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingTaskPods(request *DescribeTrainingTaskPodsRequest) (response *DescribeTrainingTaskPodsResponse, err error) {
    return c.DescribeTrainingTaskPodsWithContext(context.Background(), request)
}

// DescribeTrainingTaskPods
// 训练任务pod列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCEGROUPNAMESFAILED = "FailedOperation.QueryResourceGroupNamesFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeTrainingTaskPodsWithContext(ctx context.Context, request *DescribeTrainingTaskPodsRequest) (response *DescribeTrainingTaskPodsResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingTaskPodsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingTaskPods")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingTaskPods require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingTaskPodsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTrainingTasksRequest() (request *DescribeTrainingTasksRequest) {
    request = &DescribeTrainingTasksRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeTrainingTasks")
    
    
    return
}

func NewDescribeTrainingTasksResponse() (response *DescribeTrainingTasksResponse) {
    response = &DescribeTrainingTasksResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTrainingTasks
// 训练任务列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INTERNALERROR_QUERYPRICEFAILED = "InternalError.QueryPriceFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_PAGELIMITEXCEEDED = "InvalidParameterValue.PageLimitExceeded"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeTrainingTasks(request *DescribeTrainingTasksRequest) (response *DescribeTrainingTasksResponse, err error) {
    return c.DescribeTrainingTasksWithContext(context.Background(), request)
}

// DescribeTrainingTasks
// 训练任务列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYBINDINGTAGSFAILED = "InternalError.QueryBindingTagsFailed"
//  INTERNALERROR_QUERYPRICEFAILED = "InternalError.QueryPriceFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPNAMESFAILED = "InternalError.QueryResourceGroupNamesFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_PAGELIMITEXCEEDED = "InvalidParameterValue.PageLimitExceeded"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeTrainingTasksWithContext(ctx context.Context, request *DescribeTrainingTasksRequest) (response *DescribeTrainingTasksResponse, err error) {
    if request == nil {
        request = NewDescribeTrainingTasksRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeTrainingTasks")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTrainingTasks require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTrainingTasksResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUploadedAggregatedMetricsConfigRequest() (request *DescribeUploadedAggregatedMetricsConfigRequest) {
    request = &DescribeUploadedAggregatedMetricsConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeUploadedAggregatedMetricsConfig")
    
    
    return
}

func NewDescribeUploadedAggregatedMetricsConfigResponse() (response *DescribeUploadedAggregatedMetricsConfigResponse) {
    response = &DescribeUploadedAggregatedMetricsConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUploadedAggregatedMetricsConfig
// 获取已上传文件解析后的指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedAggregatedMetricsConfig(request *DescribeUploadedAggregatedMetricsConfigRequest) (response *DescribeUploadedAggregatedMetricsConfigResponse, err error) {
    return c.DescribeUploadedAggregatedMetricsConfigWithContext(context.Background(), request)
}

// DescribeUploadedAggregatedMetricsConfig
// 获取已上传文件解析后的指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedAggregatedMetricsConfigWithContext(ctx context.Context, request *DescribeUploadedAggregatedMetricsConfigRequest) (response *DescribeUploadedAggregatedMetricsConfigResponse, err error) {
    if request == nil {
        request = NewDescribeUploadedAggregatedMetricsConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeUploadedAggregatedMetricsConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUploadedAggregatedMetricsConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUploadedAggregatedMetricsConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUploadedAggregatedMetricsFilesRequest() (request *DescribeUploadedAggregatedMetricsFilesRequest) {
    request = &DescribeUploadedAggregatedMetricsFilesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeUploadedAggregatedMetricsFiles")
    
    
    return
}

func NewDescribeUploadedAggregatedMetricsFilesResponse() (response *DescribeUploadedAggregatedMetricsFilesResponse) {
    response = &DescribeUploadedAggregatedMetricsFilesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUploadedAggregatedMetricsFiles
// 获取已上传的聚合指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedAggregatedMetricsFiles(request *DescribeUploadedAggregatedMetricsFilesRequest) (response *DescribeUploadedAggregatedMetricsFilesResponse, err error) {
    return c.DescribeUploadedAggregatedMetricsFilesWithContext(context.Background(), request)
}

// DescribeUploadedAggregatedMetricsFiles
// 获取已上传的聚合指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedAggregatedMetricsFilesWithContext(ctx context.Context, request *DescribeUploadedAggregatedMetricsFilesRequest) (response *DescribeUploadedAggregatedMetricsFilesResponse, err error) {
    if request == nil {
        request = NewDescribeUploadedAggregatedMetricsFilesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeUploadedAggregatedMetricsFiles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUploadedAggregatedMetricsFiles require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUploadedAggregatedMetricsFilesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUploadedDatasetMetricsConfigRequest() (request *DescribeUploadedDatasetMetricsConfigRequest) {
    request = &DescribeUploadedDatasetMetricsConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeUploadedDatasetMetricsConfig")
    
    
    return
}

func NewDescribeUploadedDatasetMetricsConfigResponse() (response *DescribeUploadedDatasetMetricsConfigResponse) {
    response = &DescribeUploadedDatasetMetricsConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUploadedDatasetMetricsConfig
// 获取已上传文件解析后的指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedDatasetMetricsConfig(request *DescribeUploadedDatasetMetricsConfigRequest) (response *DescribeUploadedDatasetMetricsConfigResponse, err error) {
    return c.DescribeUploadedDatasetMetricsConfigWithContext(context.Background(), request)
}

// DescribeUploadedDatasetMetricsConfig
// 获取已上传文件解析后的指标配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedDatasetMetricsConfigWithContext(ctx context.Context, request *DescribeUploadedDatasetMetricsConfigRequest) (response *DescribeUploadedDatasetMetricsConfigResponse, err error) {
    if request == nil {
        request = NewDescribeUploadedDatasetMetricsConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeUploadedDatasetMetricsConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUploadedDatasetMetricsConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUploadedDatasetMetricsConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUploadedDatasetMetricsFilesRequest() (request *DescribeUploadedDatasetMetricsFilesRequest) {
    request = &DescribeUploadedDatasetMetricsFilesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeUploadedDatasetMetricsFiles")
    
    
    return
}

func NewDescribeUploadedDatasetMetricsFilesResponse() (response *DescribeUploadedDatasetMetricsFilesResponse) {
    response = &DescribeUploadedDatasetMetricsFilesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUploadedDatasetMetricsFiles
// 获取已上传的指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedDatasetMetricsFiles(request *DescribeUploadedDatasetMetricsFilesRequest) (response *DescribeUploadedDatasetMetricsFilesResponse, err error) {
    return c.DescribeUploadedDatasetMetricsFilesWithContext(context.Background(), request)
}

// DescribeUploadedDatasetMetricsFiles
// 获取已上传的指标配置文件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeUploadedDatasetMetricsFilesWithContext(ctx context.Context, request *DescribeUploadedDatasetMetricsFilesRequest) (response *DescribeUploadedDatasetMetricsFilesResponse, err error) {
    if request == nil {
        request = NewDescribeUploadedDatasetMetricsFilesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeUploadedDatasetMetricsFiles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUploadedDatasetMetricsFiles require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUploadedDatasetMetricsFilesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspaceRequest() (request *DescribeWorkspaceRequest) {
    request = &DescribeWorkspaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeWorkspace")
    
    
    return
}

func NewDescribeWorkspaceResponse() (response *DescribeWorkspaceResponse) {
    response = &DescribeWorkspaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspace
// 查询工作空间详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeWorkspace(request *DescribeWorkspaceRequest) (response *DescribeWorkspaceResponse, err error) {
    return c.DescribeWorkspaceWithContext(context.Background(), request)
}

// DescribeWorkspace
// 查询工作空间详情
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeWorkspaceWithContext(ctx context.Context, request *DescribeWorkspaceRequest) (response *DescribeWorkspaceResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeWorkspace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspaceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspaceMembersRequest() (request *DescribeWorkspaceMembersRequest) {
    request = &DescribeWorkspaceMembersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeWorkspaceMembers")
    
    
    return
}

func NewDescribeWorkspaceMembersResponse() (response *DescribeWorkspaceMembersResponse) {
    response = &DescribeWorkspaceMembersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspaceMembers
// 查询空间成员列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeWorkspaceMembers(request *DescribeWorkspaceMembersRequest) (response *DescribeWorkspaceMembersResponse, err error) {
    return c.DescribeWorkspaceMembersWithContext(context.Background(), request)
}

// DescribeWorkspaceMembers
// 查询空间成员列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeWorkspaceMembersWithContext(ctx context.Context, request *DescribeWorkspaceMembersRequest) (response *DescribeWorkspaceMembersResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspaceMembersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeWorkspaceMembers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspaceMembers require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspaceMembersResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspaceQuotaUsageRequest() (request *DescribeWorkspaceQuotaUsageRequest) {
    request = &DescribeWorkspaceQuotaUsageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeWorkspaceQuotaUsage")
    
    
    return
}

func NewDescribeWorkspaceQuotaUsageResponse() (response *DescribeWorkspaceQuotaUsageResponse) {
    response = &DescribeWorkspaceQuotaUsageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspaceQuotaUsage
// ## DescribeWorkspaceQuotaUsage 接口文档
//
// 
//
// ### 接口描述
//
// 查询工作空间配额用量信息。该接口用于查询指定工作空间下某个子账号的配额使用情况，支持多种配额类型（CBS存储配额、Notebook开发机数量配额、托管按量资源规格限制）。
//
// 
//
// ### 错误码
//
// 
//
// | 错误码 | 说明 |
//
// |--------|------|
//
// | InvalidParameterValue | 参数值无效（如必填参数为空、QuotaType不在枚举范围内） |
//
// | FailedOperation.QueryDatabaseFail | 数据库查询失败 |
//
// 
//
// ### 示例
//
// 
//
// **请求示例**：
//
// ```json
//
// {
//
//   "QuotaType": "Notebook",
//
//   "SupervisorUin": "100012345678",
//
//   "SupervisorSubUin": "100012345679",
//
//   "TiProjectId": "ti-proj-123456"
//
// }
//
// ```
//
// 
//
// **响应示例**：
//
// ```json
//
// {
//
//   "QuotaType": "Notebook",
//
//   "QuotaEnabled": true,
//
//   "TotalQuota": 10,
//
//   "UsedQuota": 3,
//
// }
//
// ```
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspaceQuotaUsage(request *DescribeWorkspaceQuotaUsageRequest) (response *DescribeWorkspaceQuotaUsageResponse, err error) {
    return c.DescribeWorkspaceQuotaUsageWithContext(context.Background(), request)
}

// DescribeWorkspaceQuotaUsage
// ## DescribeWorkspaceQuotaUsage 接口文档
//
// 
//
// ### 接口描述
//
// 查询工作空间配额用量信息。该接口用于查询指定工作空间下某个子账号的配额使用情况，支持多种配额类型（CBS存储配额、Notebook开发机数量配额、托管按量资源规格限制）。
//
// 
//
// ### 错误码
//
// 
//
// | 错误码 | 说明 |
//
// |--------|------|
//
// | InvalidParameterValue | 参数值无效（如必填参数为空、QuotaType不在枚举范围内） |
//
// | FailedOperation.QueryDatabaseFail | 数据库查询失败 |
//
// 
//
// ### 示例
//
// 
//
// **请求示例**：
//
// ```json
//
// {
//
//   "QuotaType": "Notebook",
//
//   "SupervisorUin": "100012345678",
//
//   "SupervisorSubUin": "100012345679",
//
//   "TiProjectId": "ti-proj-123456"
//
// }
//
// ```
//
// 
//
// **响应示例**：
//
// ```json
//
// {
//
//   "QuotaType": "Notebook",
//
//   "QuotaEnabled": true,
//
//   "TotalQuota": 10,
//
//   "UsedQuota": 3,
//
// }
//
// ```
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspaceQuotaUsageWithContext(ctx context.Context, request *DescribeWorkspaceQuotaUsageRequest) (response *DescribeWorkspaceQuotaUsageResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspaceQuotaUsageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeWorkspaceQuotaUsage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspaceQuotaUsage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspaceQuotaUsageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspaceQuotasRequest() (request *DescribeWorkspaceQuotasRequest) {
    request = &DescribeWorkspaceQuotasRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeWorkspaceQuotas")
    
    
    return
}

func NewDescribeWorkspaceQuotasResponse() (response *DescribeWorkspaceQuotasResponse) {
    response = &DescribeWorkspaceQuotasResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspaceQuotas
// # DescribeWorkspaceQuotas 接口文档
//
// 
//
// ## 接口描述
//
// 
//
// 查询指定工作空间下的配额配置和配额列表。该接口用于获取主账号在某个工作空间下的配额管理配置，包括是否启用配额管理、默认配额值以及针对子账号或用户组的具体配额分配情况。
//
// 
//
// 支持三种配额类型：
//
// - **CBS**：CBS存储配额管理
//
// - **Notebook**：开发机数量配额管理
//
// - **PostPaySpec**：托管按量资源规格限制
//
// 
//
// 
//
// 
//
// ## 请求参数
//
// 
//
// ### 公共参数（HTTP Header）
//
// | 参数名 | 类型 | 必填 | 描述 |
//
// |--------|------|------|------|
//
// | X-TC-Uin | string | 是 | 主账号Uin |
//
// | X-TC-ProjectId | uint32 | 是 | 工作空间ID |
//
// 
//
// ### 请求体参数
//
// | 参数名 | 类型 | 必填 | 描述 |
//
// |--------|------|------|------|
//
// | QuotaType | string | 是 | 配额类型，可选值：<br>- `CBS`：CBS存储配额<br>- `Notebook`：开发机数量配额<br>- `PostPaySpec`：托管按量资源规格限制 |
//
// 
//
// ## 响应参数
//
// 
//
// | 参数名 | 类型 | 描述 |
//
// |--------|------|------|
//
// | QuotaType | string | 配额类型 |
//
// | QuotaEnabled | bool | 是否启用配额管理功能 |
//
// | DefaultQuota | WorkspaceQuota | 默认配额配置（当QuotaEnabled为false时为空对象） |
//
// | Quotas | ][WorkspaceQuota | 配额列表，包含所有子账号或用户组的配额配置（仅当QuotaEnabled为true时返回） |
//
// 
//
// ### WorkspaceQuota
//
// 
//
// | 参数名 | 类型 | 描述 |
//
// |--------|------|------|
//
// | Id | string | 配额ID，格式：<br>- 用户配额：`{quota_type}-{uin}-{subuin}-{TiProjectId}`<br>- 用户组配额：`{quota_type}-{uin}-{groupid}-{TiProjectId}`<br>- 默认配额：`{quota_type}-{uin}-default-{TiProjectId}` |
//
// | QuotaType | string | 配额类型 |
//
// | Uin | string | 主账号Uin |
//
// | SubUin | string | 子账号Uin（当TargetType为USER时有值） |
//
// | SubUinName | string | 子账号名称（当TargetType为USER时有值） |
//
// | QuotaValue | uint32 | 配额值：<br>- CBS：容量（GiB），默认100，范围10-10000<br>- Notebook：数量（个），默认1，范围1-999<br>- PostPaySpec：无意义，关注QuotaData字段 |
//
// | QuotaData | []string | 配额数据（JSON数组格式）：<br>- 当QuotaType为PostPaySpec时，存储允许使用的规格ID列表 |
//
// | TargetType | string | 配额目标类型：<br>- `USER`：用户配额<br>- `USER_GROUP`：用户组配额 |
//
// | GroupId | string | 用户组ID（当TargetType为USER_GROUP时有值） |
//
// | GroupName | string | 用户组名称（当TargetType为USER_GROUP时有值） |
//
// | TiProjectId | string | 工作空间ID |
//
// 
//
// ## 业务逻辑
//
// 
//
// 1. **参数校验**：验证QuotaType参数是否合法
//
// 2. **查询配额配置**：根据主账号Uin、工作空间ID和配额类型查询配额配置
//
// 3. **配置不存在**：
//
//    - 返回系统默认的配额启用状态和默认配额值
//
//    - CBS默认启用，默认值100GiB
//
//    - Notebook默认启用，默认值1个
//
//    - PostPaySpec默认不启用
//
// 4. **配置存在但未启用**：
//
//    - QuotaEnabled返回false
//
//    - DefaultQuota返回空对象
//
//    - Quotas不返回
//
// 5. **配置存在且已启用**：
//
//    - QuotaEnabled返回true
//
//    - DefaultQuota返回配置的默认配额值
//
//    - Quotas返回所有子账号或用户组的配额列表
//
//    - 自动反序列化QuotaData字段（JSON数组）
//
// 
//
// ## 使用场景
//
// 
//
// 1. **配额管理页面初始化**：获取当前工作空间的配额配置状态
//
// 2. **配额列表展示**：展示所有子账号或用户组的配额分配情况
//
// 3. **配额编辑前查询**：在修改配额前获取当前配置
//
// 4. **权限控制判断**：判断是否启用了配额管理功能
//
// 
//
// ## 错误码
//
// 
//
// | 错误码 | 描述 | 解决方案 |
//
// |--------|------|----------|
//
// | InvalidParameterValue | 参数值错误 | 检查QuotaType参数是否为合法值（CBS/Notebook/PostPaySpec） |
//
// | FailedOperation.QueryDatabaseFail | 数据库查询失败 | 稍后重试或联系管理员 |
//
// 
//
// ## 请求示例
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "CBS"
//
// }
//
// ```
//
// 
//
// **HTTP Header:**
//
// ```
//
// X-TC-Uin: 100012345678
//
// X-TC-ProjectId: 123456
//
// ```
//
// 
//
// ## 响应示例
//
// 
//
// ### 示例1：配额已启用且有配额列表
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "CBS",
//
//   "QuotaEnabled": true,
//
//   "DefaultQuota": {
//
//     "Id": "CBS-100012345678-default-123456",
//
//     "QuotaType": "CBS",
//
//     "Uin": "100012345678",
//
//     "SubUin": "",
//
//     "SubUinName": "",
//
//     "QuotaValue": 100,
//
//     "QuotaData": [],
//
//     "TargetType": "",
//
//     "GroupId": "",
//
//     "GroupName": "",
//
//     "TiProjectId": "123456"
//
//   },
//
//   "Quotas": [
//
//     {
//
//       "Id": "CBS-100012345678-100012345679-123456",
//
//       "QuotaType": "CBS",
//
//       "Uin": "100012345678",
//
//       "SubUin": "100012345679",
//
//       "SubUinName": "张三",
//
//       "QuotaValue": 200,
//
//       "QuotaData": [],
//
//       "TargetType": "USER",
//
//       "GroupId": "",
//
//       "GroupName": "",
//
//       "TiProjectId": "123456"
//
//     },
//
//     {
//
//       "Id": "CBS-100012345678-group001-123456",
//
//       "QuotaType": "CBS",
//
//       "Uin": "100012345678",
//
//       "SubUin": "",
//
//       "SubUinName": "",
//
//       "QuotaValue": 500,
//
//       "QuotaData": [],
//
//       "TargetType": "USER_GROUP",
//
//       "GroupId": "group001",
//
//       "GroupName": "开发组",
//
//       "TiProjectId": "123456"
//
//     }
//
//   ]
//
// }
//
// ```
//
// 
//
// ### 示例2：配额未启用
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "PostPaySpec",
//
//   "QuotaEnabled": false,
//
//   "DefaultQuota": {},
//
//   "Quotas": []
//
// }
//
// ```
//
// 
//
// ### 示例3：PostPaySpec类型配额（带QuotaData）
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "PostPaySpec",
//
//   "QuotaEnabled": true,
//
//   "DefaultQuota": {
//
//     "Id": "PostPaySpec-100012345678-default-123456",
//
//     "QuotaType": "PostPaySpec",
//
//     "Uin": "100012345678",
//
//     "SubUin": "",
//
//     "SubUinName": "",
//
//     "QuotaValue": 0,
//
//     "QuotaData": ["spec-001", "spec-002", "spec-003"],
//
//     "TargetType": "",
//
//     "GroupId": "",
//
//     "GroupName": "",
//
//     "TiProjectId": "123456"
//
//   },
//
//   "Quotas": [
//
//     {
//
//       "Id": "PostPaySpec-100012345678-100012345679-123456",
//
//       "QuotaType": "PostPaySpec",
//
//       "Uin": "100012345678",
//
//       "SubUin": "100012345679",
//
//       "SubUinName": "李四",
//
//       "QuotaValue": 0,
//
//       "QuotaData": ["spec-001", "spec-002"],
//
//       "TargetType": "USER",
//
//       "GroupId": "",
//
//       "GroupName": "",
//
//       "TiProjectId": "123456"
//
//     }
//
//   ]
//
// }
//
// ```
//
// 
//
// ## 注意事项
//
// 
//
// 1. **配额继承规则**：
//
//    - 如果子账号或用户组没有单独配置配额，则使用DefaultQuota的值
//
//    - 用户组配额优先级高于默认配额，用户配额优先级最高
//
// 
//
// 2. **QuotaData字段**：
//
//    - 仅在QuotaType为PostPaySpec时有实际意义
//
//    - 存储的是允许使用的规格ID列表
//
//    - 其他类型的配额该字段为空数组
//
// 
//
// 3. **TargetType字段**：
//
//    - DefaultQuota的TargetType为空字符串
//
//    - Quotas列表中的每个配额都有明确的TargetType
//
// 
//
// 4. **配额值单位**：
//
//    - CBS配额：GiB（1 GiB = 1024 MiB）
//
//    - Notebook配额：个数
//
// 
//
// 5. **性能优化**：
//
//    - 接口会一次性返回所有配额列表，避免多次查询
//
//    - 建议前端做好缓存，减少重复请求
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspaceQuotas(request *DescribeWorkspaceQuotasRequest) (response *DescribeWorkspaceQuotasResponse, err error) {
    return c.DescribeWorkspaceQuotasWithContext(context.Background(), request)
}

// DescribeWorkspaceQuotas
// # DescribeWorkspaceQuotas 接口文档
//
// 
//
// ## 接口描述
//
// 
//
// 查询指定工作空间下的配额配置和配额列表。该接口用于获取主账号在某个工作空间下的配额管理配置，包括是否启用配额管理、默认配额值以及针对子账号或用户组的具体配额分配情况。
//
// 
//
// 支持三种配额类型：
//
// - **CBS**：CBS存储配额管理
//
// - **Notebook**：开发机数量配额管理
//
// - **PostPaySpec**：托管按量资源规格限制
//
// 
//
// 
//
// 
//
// ## 请求参数
//
// 
//
// ### 公共参数（HTTP Header）
//
// | 参数名 | 类型 | 必填 | 描述 |
//
// |--------|------|------|------|
//
// | X-TC-Uin | string | 是 | 主账号Uin |
//
// | X-TC-ProjectId | uint32 | 是 | 工作空间ID |
//
// 
//
// ### 请求体参数
//
// | 参数名 | 类型 | 必填 | 描述 |
//
// |--------|------|------|------|
//
// | QuotaType | string | 是 | 配额类型，可选值：<br>- `CBS`：CBS存储配额<br>- `Notebook`：开发机数量配额<br>- `PostPaySpec`：托管按量资源规格限制 |
//
// 
//
// ## 响应参数
//
// 
//
// | 参数名 | 类型 | 描述 |
//
// |--------|------|------|
//
// | QuotaType | string | 配额类型 |
//
// | QuotaEnabled | bool | 是否启用配额管理功能 |
//
// | DefaultQuota | WorkspaceQuota | 默认配额配置（当QuotaEnabled为false时为空对象） |
//
// | Quotas | ][WorkspaceQuota | 配额列表，包含所有子账号或用户组的配额配置（仅当QuotaEnabled为true时返回） |
//
// 
//
// ### WorkspaceQuota
//
// 
//
// | 参数名 | 类型 | 描述 |
//
// |--------|------|------|
//
// | Id | string | 配额ID，格式：<br>- 用户配额：`{quota_type}-{uin}-{subuin}-{TiProjectId}`<br>- 用户组配额：`{quota_type}-{uin}-{groupid}-{TiProjectId}`<br>- 默认配额：`{quota_type}-{uin}-default-{TiProjectId}` |
//
// | QuotaType | string | 配额类型 |
//
// | Uin | string | 主账号Uin |
//
// | SubUin | string | 子账号Uin（当TargetType为USER时有值） |
//
// | SubUinName | string | 子账号名称（当TargetType为USER时有值） |
//
// | QuotaValue | uint32 | 配额值：<br>- CBS：容量（GiB），默认100，范围10-10000<br>- Notebook：数量（个），默认1，范围1-999<br>- PostPaySpec：无意义，关注QuotaData字段 |
//
// | QuotaData | []string | 配额数据（JSON数组格式）：<br>- 当QuotaType为PostPaySpec时，存储允许使用的规格ID列表 |
//
// | TargetType | string | 配额目标类型：<br>- `USER`：用户配额<br>- `USER_GROUP`：用户组配额 |
//
// | GroupId | string | 用户组ID（当TargetType为USER_GROUP时有值） |
//
// | GroupName | string | 用户组名称（当TargetType为USER_GROUP时有值） |
//
// | TiProjectId | string | 工作空间ID |
//
// 
//
// ## 业务逻辑
//
// 
//
// 1. **参数校验**：验证QuotaType参数是否合法
//
// 2. **查询配额配置**：根据主账号Uin、工作空间ID和配额类型查询配额配置
//
// 3. **配置不存在**：
//
//    - 返回系统默认的配额启用状态和默认配额值
//
//    - CBS默认启用，默认值100GiB
//
//    - Notebook默认启用，默认值1个
//
//    - PostPaySpec默认不启用
//
// 4. **配置存在但未启用**：
//
//    - QuotaEnabled返回false
//
//    - DefaultQuota返回空对象
//
//    - Quotas不返回
//
// 5. **配置存在且已启用**：
//
//    - QuotaEnabled返回true
//
//    - DefaultQuota返回配置的默认配额值
//
//    - Quotas返回所有子账号或用户组的配额列表
//
//    - 自动反序列化QuotaData字段（JSON数组）
//
// 
//
// ## 使用场景
//
// 
//
// 1. **配额管理页面初始化**：获取当前工作空间的配额配置状态
//
// 2. **配额列表展示**：展示所有子账号或用户组的配额分配情况
//
// 3. **配额编辑前查询**：在修改配额前获取当前配置
//
// 4. **权限控制判断**：判断是否启用了配额管理功能
//
// 
//
// ## 错误码
//
// 
//
// | 错误码 | 描述 | 解决方案 |
//
// |--------|------|----------|
//
// | InvalidParameterValue | 参数值错误 | 检查QuotaType参数是否为合法值（CBS/Notebook/PostPaySpec） |
//
// | FailedOperation.QueryDatabaseFail | 数据库查询失败 | 稍后重试或联系管理员 |
//
// 
//
// ## 请求示例
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "CBS"
//
// }
//
// ```
//
// 
//
// **HTTP Header:**
//
// ```
//
// X-TC-Uin: 100012345678
//
// X-TC-ProjectId: 123456
//
// ```
//
// 
//
// ## 响应示例
//
// 
//
// ### 示例1：配额已启用且有配额列表
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "CBS",
//
//   "QuotaEnabled": true,
//
//   "DefaultQuota": {
//
//     "Id": "CBS-100012345678-default-123456",
//
//     "QuotaType": "CBS",
//
//     "Uin": "100012345678",
//
//     "SubUin": "",
//
//     "SubUinName": "",
//
//     "QuotaValue": 100,
//
//     "QuotaData": [],
//
//     "TargetType": "",
//
//     "GroupId": "",
//
//     "GroupName": "",
//
//     "TiProjectId": "123456"
//
//   },
//
//   "Quotas": [
//
//     {
//
//       "Id": "CBS-100012345678-100012345679-123456",
//
//       "QuotaType": "CBS",
//
//       "Uin": "100012345678",
//
//       "SubUin": "100012345679",
//
//       "SubUinName": "张三",
//
//       "QuotaValue": 200,
//
//       "QuotaData": [],
//
//       "TargetType": "USER",
//
//       "GroupId": "",
//
//       "GroupName": "",
//
//       "TiProjectId": "123456"
//
//     },
//
//     {
//
//       "Id": "CBS-100012345678-group001-123456",
//
//       "QuotaType": "CBS",
//
//       "Uin": "100012345678",
//
//       "SubUin": "",
//
//       "SubUinName": "",
//
//       "QuotaValue": 500,
//
//       "QuotaData": [],
//
//       "TargetType": "USER_GROUP",
//
//       "GroupId": "group001",
//
//       "GroupName": "开发组",
//
//       "TiProjectId": "123456"
//
//     }
//
//   ]
//
// }
//
// ```
//
// 
//
// ### 示例2：配额未启用
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "PostPaySpec",
//
//   "QuotaEnabled": false,
//
//   "DefaultQuota": {},
//
//   "Quotas": []
//
// }
//
// ```
//
// 
//
// ### 示例3：PostPaySpec类型配额（带QuotaData）
//
// 
//
// ```json
//
// {
//
//   "QuotaType": "PostPaySpec",
//
//   "QuotaEnabled": true,
//
//   "DefaultQuota": {
//
//     "Id": "PostPaySpec-100012345678-default-123456",
//
//     "QuotaType": "PostPaySpec",
//
//     "Uin": "100012345678",
//
//     "SubUin": "",
//
//     "SubUinName": "",
//
//     "QuotaValue": 0,
//
//     "QuotaData": ["spec-001", "spec-002", "spec-003"],
//
//     "TargetType": "",
//
//     "GroupId": "",
//
//     "GroupName": "",
//
//     "TiProjectId": "123456"
//
//   },
//
//   "Quotas": [
//
//     {
//
//       "Id": "PostPaySpec-100012345678-100012345679-123456",
//
//       "QuotaType": "PostPaySpec",
//
//       "Uin": "100012345678",
//
//       "SubUin": "100012345679",
//
//       "SubUinName": "李四",
//
//       "QuotaValue": 0,
//
//       "QuotaData": ["spec-001", "spec-002"],
//
//       "TargetType": "USER",
//
//       "GroupId": "",
//
//       "GroupName": "",
//
//       "TiProjectId": "123456"
//
//     }
//
//   ]
//
// }
//
// ```
//
// 
//
// ## 注意事项
//
// 
//
// 1. **配额继承规则**：
//
//    - 如果子账号或用户组没有单独配置配额，则使用DefaultQuota的值
//
//    - 用户组配额优先级高于默认配额，用户配额优先级最高
//
// 
//
// 2. **QuotaData字段**：
//
//    - 仅在QuotaType为PostPaySpec时有实际意义
//
//    - 存储的是允许使用的规格ID列表
//
//    - 其他类型的配额该字段为空数组
//
// 
//
// 3. **TargetType字段**：
//
//    - DefaultQuota的TargetType为空字符串
//
//    - Quotas列表中的每个配额都有明确的TargetType
//
// 
//
// 4. **配额值单位**：
//
//    - CBS配额：GiB（1 GiB = 1024 MiB）
//
//    - Notebook配额：个数
//
// 
//
// 5. **性能优化**：
//
//    - 接口会一次性返回所有配额列表，避免多次查询
//
//    - 建议前端做好缓存，减少重复请求
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspaceQuotasWithContext(ctx context.Context, request *DescribeWorkspaceQuotasRequest) (response *DescribeWorkspaceQuotasResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspaceQuotasRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeWorkspaceQuotas")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspaceQuotas require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspaceQuotasResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspacesRequest() (request *DescribeWorkspacesRequest) {
    request = &DescribeWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DescribeWorkspaces")
    
    
    return
}

func NewDescribeWorkspacesResponse() (response *DescribeWorkspacesResponse) {
    response = &DescribeWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspaces
// 查询工作空间列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspaces(request *DescribeWorkspacesRequest) (response *DescribeWorkspacesResponse, err error) {
    return c.DescribeWorkspacesWithContext(context.Background(), request)
}

// DescribeWorkspaces
// 查询工作空间列表
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribeWorkspacesWithContext(ctx context.Context, request *DescribeWorkspacesRequest) (response *DescribeWorkspacesResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DescribeWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyBillingResourceRequest() (request *DestroyBillingResourceRequest) {
    request = &DestroyBillingResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "DestroyBillingResource")
    
    
    return
}

func NewDestroyBillingResourceResponse() (response *DestroyBillingResourceResponse) {
    response = &DestroyBillingResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyBillingResource
// 释放资源组节点; 适用场景：运行中和异常状态的节点
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DestroyBillingResource(request *DestroyBillingResourceRequest) (response *DestroyBillingResourceResponse, err error) {
    return c.DestroyBillingResourceWithContext(context.Background(), request)
}

// DestroyBillingResource
// 释放资源组节点; 适用场景：运行中和异常状态的节点
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DestroyBillingResourceWithContext(ctx context.Context, request *DestroyBillingResourceRequest) (response *DestroyBillingResourceResponse, err error) {
    if request == nil {
        request = NewDestroyBillingResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "DestroyBillingResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyBillingResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyBillingResourceResponse()
    err = c.Send(request, response)
    return
}

func NewEnableTrainingTaskClsConfigRequest() (request *EnableTrainingTaskClsConfigRequest) {
    request = &EnableTrainingTaskClsConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "EnableTrainingTaskClsConfig")
    
    
    return
}

func NewEnableTrainingTaskClsConfigResponse() (response *EnableTrainingTaskClsConfigResponse) {
    response = &EnableTrainingTaskClsConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// EnableTrainingTaskClsConfig
// 开启CLS日志投递
//
// 可能返回的错误码:
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) EnableTrainingTaskClsConfig(request *EnableTrainingTaskClsConfigRequest) (response *EnableTrainingTaskClsConfigResponse, err error) {
    return c.EnableTrainingTaskClsConfigWithContext(context.Background(), request)
}

// EnableTrainingTaskClsConfig
// 开启CLS日志投递
//
// 可能返回的错误码:
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) EnableTrainingTaskClsConfigWithContext(ctx context.Context, request *EnableTrainingTaskClsConfigRequest) (response *EnableTrainingTaskClsConfigResponse, err error) {
    if request == nil {
        request = NewEnableTrainingTaskClsConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "EnableTrainingTaskClsConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("EnableTrainingTaskClsConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewEnableTrainingTaskClsConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBaselineRequest() (request *ModifyBaselineRequest) {
    request = &ModifyBaselineRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBaseline")
    
    
    return
}

func NewModifyBaselineResponse() (response *ModifyBaselineResponse) {
    response = &ModifyBaselineResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBaseline
// 编辑基线标准
//
// 可能返回的错误码:
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyBaseline(request *ModifyBaselineRequest) (response *ModifyBaselineResponse, err error) {
    return c.ModifyBaselineWithContext(context.Background(), request)
}

// ModifyBaseline
// 编辑基线标准
//
// 可能返回的错误码:
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyBaselineWithContext(ctx context.Context, request *ModifyBaselineRequest) (response *ModifyBaselineResponse, err error) {
    if request == nil {
        request = NewModifyBaselineRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBaseline")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBaseline require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBaselineResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupRequest() (request *ModifyBillingResourceGroupRequest) {
    request = &ModifyBillingResourceGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroup")
    
    
    return
}

func NewModifyBillingResourceGroupResponse() (response *ModifyBillingResourceGroupResponse) {
    response = &ModifyBillingResourceGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroup
// 更新资源组名称以及标签绑定
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroup(request *ModifyBillingResourceGroupRequest) (response *ModifyBillingResourceGroupResponse, err error) {
    return c.ModifyBillingResourceGroupWithContext(context.Background(), request)
}

// ModifyBillingResourceGroup
// 更新资源组名称以及标签绑定
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupWithContext(ctx context.Context, request *ModifyBillingResourceGroupRequest) (response *ModifyBillingResourceGroupResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupAttachedWorkspacesRequest() (request *ModifyBillingResourceGroupAttachedWorkspacesRequest) {
    request = &ModifyBillingResourceGroupAttachedWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupAttachedWorkspaces")
    
    
    return
}

func NewModifyBillingResourceGroupAttachedWorkspacesResponse() (response *ModifyBillingResourceGroupAttachedWorkspacesResponse) {
    response = &ModifyBillingResourceGroupAttachedWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupAttachedWorkspaces
// 修改资源组关联的工作空间列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupAttachedWorkspaces(request *ModifyBillingResourceGroupAttachedWorkspacesRequest) (response *ModifyBillingResourceGroupAttachedWorkspacesResponse, err error) {
    return c.ModifyBillingResourceGroupAttachedWorkspacesWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupAttachedWorkspaces
// 修改资源组关联的工作空间列表
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupAttachedWorkspacesWithContext(ctx context.Context, request *ModifyBillingResourceGroupAttachedWorkspacesRequest) (response *ModifyBillingResourceGroupAttachedWorkspacesResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupAttachedWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupAttachedWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupAttachedWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupAttachedWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupContainerNetworkRequest() (request *ModifyBillingResourceGroupContainerNetworkRequest) {
    request = &ModifyBillingResourceGroupContainerNetworkRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupContainerNetwork")
    
    
    return
}

func NewModifyBillingResourceGroupContainerNetworkResponse() (response *ModifyBillingResourceGroupContainerNetworkResponse) {
    response = &ModifyBillingResourceGroupContainerNetworkResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupContainerNetwork
// 更新第三方资源组独立容器网络配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupContainerNetwork(request *ModifyBillingResourceGroupContainerNetworkRequest) (response *ModifyBillingResourceGroupContainerNetworkResponse, err error) {
    return c.ModifyBillingResourceGroupContainerNetworkWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupContainerNetwork
// 更新第三方资源组独立容器网络配置
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupContainerNetworkWithContext(ctx context.Context, request *ModifyBillingResourceGroupContainerNetworkRequest) (response *ModifyBillingResourceGroupContainerNetworkResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupContainerNetworkRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupContainerNetwork")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupContainerNetwork require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupContainerNetworkResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupEnableModelsRequest() (request *ModifyBillingResourceGroupEnableModelsRequest) {
    request = &ModifyBillingResourceGroupEnableModelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupEnableModels")
    
    
    return
}

func NewModifyBillingResourceGroupEnableModelsResponse() (response *ModifyBillingResourceGroupEnableModelsResponse) {
    response = &ModifyBillingResourceGroupEnableModelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupEnableModels
// 更新资源组可用模块
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupEnableModels(request *ModifyBillingResourceGroupEnableModelsRequest) (response *ModifyBillingResourceGroupEnableModelsResponse, err error) {
    return c.ModifyBillingResourceGroupEnableModelsWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupEnableModels
// 更新资源组可用模块
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupEnableModelsWithContext(ctx context.Context, request *ModifyBillingResourceGroupEnableModelsRequest) (response *ModifyBillingResourceGroupEnableModelsResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupEnableModelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupEnableModels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupEnableModels require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupEnableModelsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupHotBackupRequest() (request *ModifyBillingResourceGroupHotBackupRequest) {
    request = &ModifyBillingResourceGroupHotBackupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupHotBackup")
    
    
    return
}

func NewModifyBillingResourceGroupHotBackupResponse() (response *ModifyBillingResourceGroupHotBackupResponse) {
    response = &ModifyBillingResourceGroupHotBackupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupHotBackup
// 更新是否热备资源组
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupHotBackup(request *ModifyBillingResourceGroupHotBackupRequest) (response *ModifyBillingResourceGroupHotBackupResponse, err error) {
    return c.ModifyBillingResourceGroupHotBackupWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupHotBackup
// 更新是否热备资源组
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupHotBackupWithContext(ctx context.Context, request *ModifyBillingResourceGroupHotBackupRequest) (response *ModifyBillingResourceGroupHotBackupResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupHotBackupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupHotBackup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupHotBackup require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupHotBackupResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupPresetResourceRequest() (request *ModifyBillingResourceGroupPresetResourceRequest) {
    request = &ModifyBillingResourceGroupPresetResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupPresetResource")
    
    
    return
}

func NewModifyBillingResourceGroupPresetResourceResponse() (response *ModifyBillingResourceGroupPresetResourceResponse) {
    response = &ModifyBillingResourceGroupPresetResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupPresetResource
// 更新资源组预设资源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupPresetResource(request *ModifyBillingResourceGroupPresetResourceRequest) (response *ModifyBillingResourceGroupPresetResourceResponse, err error) {
    return c.ModifyBillingResourceGroupPresetResourceWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupPresetResource
// 更新资源组预设资源
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupPresetResourceWithContext(ctx context.Context, request *ModifyBillingResourceGroupPresetResourceRequest) (response *ModifyBillingResourceGroupPresetResourceResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupPresetResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupPresetResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupPresetResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupPresetResourceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupQuotaRequest() (request *ModifyBillingResourceGroupQuotaRequest) {
    request = &ModifyBillingResourceGroupQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupQuota")
    
    
    return
}

func NewModifyBillingResourceGroupQuotaResponse() (response *ModifyBillingResourceGroupQuotaResponse) {
    response = &ModifyBillingResourceGroupQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupQuota
// 修改资源组配额
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupQuota(request *ModifyBillingResourceGroupQuotaRequest) (response *ModifyBillingResourceGroupQuotaResponse, err error) {
    return c.ModifyBillingResourceGroupQuotaWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupQuota
// 修改资源组配额
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupQuotaWithContext(ctx context.Context, request *ModifyBillingResourceGroupQuotaRequest) (response *ModifyBillingResourceGroupQuotaResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupScheduleStrategyRequest() (request *ModifyBillingResourceGroupScheduleStrategyRequest) {
    request = &ModifyBillingResourceGroupScheduleStrategyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupScheduleStrategy")
    
    
    return
}

func NewModifyBillingResourceGroupScheduleStrategyResponse() (response *ModifyBillingResourceGroupScheduleStrategyResponse) {
    response = &ModifyBillingResourceGroupScheduleStrategyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupScheduleStrategy
// 更新资源组资源出借范围、调度策略、回收策略
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupScheduleStrategy(request *ModifyBillingResourceGroupScheduleStrategyRequest) (response *ModifyBillingResourceGroupScheduleStrategyResponse, err error) {
    return c.ModifyBillingResourceGroupScheduleStrategyWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupScheduleStrategy
// 更新资源组资源出借范围、调度策略、回收策略
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupScheduleStrategyWithContext(ctx context.Context, request *ModifyBillingResourceGroupScheduleStrategyRequest) (response *ModifyBillingResourceGroupScheduleStrategyResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupScheduleStrategyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupScheduleStrategy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupScheduleStrategy require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupScheduleStrategyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBillingResourceGroupSpaceEditEnabledRequest() (request *ModifyBillingResourceGroupSpaceEditEnabledRequest) {
    request = &ModifyBillingResourceGroupSpaceEditEnabledRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyBillingResourceGroupSpaceEditEnabled")
    
    
    return
}

func NewModifyBillingResourceGroupSpaceEditEnabledResponse() (response *ModifyBillingResourceGroupSpaceEditEnabledResponse) {
    response = &ModifyBillingResourceGroupSpaceEditEnabledResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBillingResourceGroupSpaceEditEnabled
// 修改资源组空间内编辑开关
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupSpaceEditEnabled(request *ModifyBillingResourceGroupSpaceEditEnabledRequest) (response *ModifyBillingResourceGroupSpaceEditEnabledResponse, err error) {
    return c.ModifyBillingResourceGroupSpaceEditEnabledWithContext(context.Background(), request)
}

// ModifyBillingResourceGroupSpaceEditEnabled
// 修改资源组空间内编辑开关
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyBillingResourceGroupSpaceEditEnabledWithContext(ctx context.Context, request *ModifyBillingResourceGroupSpaceEditEnabledRequest) (response *ModifyBillingResourceGroupSpaceEditEnabledResponse, err error) {
    if request == nil {
        request = NewModifyBillingResourceGroupSpaceEditEnabledRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyBillingResourceGroupSpaceEditEnabled")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBillingResourceGroupSpaceEditEnabled require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBillingResourceGroupSpaceEditEnabledResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEvaluationModelInfoRequest() (request *ModifyEvaluationModelInfoRequest) {
    request = &ModifyEvaluationModelInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyEvaluationModelInfo")
    
    
    return
}

func NewModifyEvaluationModelInfoResponse() (response *ModifyEvaluationModelInfoResponse) {
    response = &ModifyEvaluationModelInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEvaluationModelInfo
// 编辑待评测模型服务配置；按供应商编辑与单独编辑模型互斥，Supplier 与 ModelInfo 必须且只能填写一个
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationModelInfo(request *ModifyEvaluationModelInfoRequest) (response *ModifyEvaluationModelInfoResponse, err error) {
    return c.ModifyEvaluationModelInfoWithContext(context.Background(), request)
}

// ModifyEvaluationModelInfo
// 编辑待评测模型服务配置；按供应商编辑与单独编辑模型互斥，Supplier 与 ModelInfo 必须且只能填写一个
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationModelInfoWithContext(ctx context.Context, request *ModifyEvaluationModelInfoRequest) (response *ModifyEvaluationModelInfoResponse, err error) {
    if request == nil {
        request = NewModifyEvaluationModelInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyEvaluationModelInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEvaluationModelInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEvaluationModelInfoResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEvaluationSetRequest() (request *ModifyEvaluationSetRequest) {
    request = &ModifyEvaluationSetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyEvaluationSet")
    
    
    return
}

func NewModifyEvaluationSetResponse() (response *ModifyEvaluationSetResponse) {
    response = &ModifyEvaluationSetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEvaluationSet
// 编辑评测项
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationSet(request *ModifyEvaluationSetRequest) (response *ModifyEvaluationSetResponse, err error) {
    return c.ModifyEvaluationSetWithContext(context.Background(), request)
}

// ModifyEvaluationSet
// 编辑评测项
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationSetWithContext(ctx context.Context, request *ModifyEvaluationSetRequest) (response *ModifyEvaluationSetResponse, err error) {
    if request == nil {
        request = NewModifyEvaluationSetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyEvaluationSet")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEvaluationSet require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEvaluationSetResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEvaluationTemplateRequest() (request *ModifyEvaluationTemplateRequest) {
    request = &ModifyEvaluationTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyEvaluationTemplate")
    
    
    return
}

func NewModifyEvaluationTemplateResponse() (response *ModifyEvaluationTemplateResponse) {
    response = &ModifyEvaluationTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEvaluationTemplate
// 编辑评测模板
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationTemplate(request *ModifyEvaluationTemplateRequest) (response *ModifyEvaluationTemplateResponse, err error) {
    return c.ModifyEvaluationTemplateWithContext(context.Background(), request)
}

// ModifyEvaluationTemplate
// 编辑评测模板
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_RECORDNOTFOUND = "FailedOperation.RecordNotFound"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_VALIDATEERROR = "InvalidParameter.ValidateError"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
func (c *Client) ModifyEvaluationTemplateWithContext(ctx context.Context, request *ModifyEvaluationTemplateRequest) (response *ModifyEvaluationTemplateResponse, err error) {
    if request == nil {
        request = NewModifyEvaluationTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyEvaluationTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEvaluationTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEvaluationTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewModifyModelServiceRequest() (request *ModifyModelServiceRequest) {
    request = &ModifyModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyModelService")
    
    
    return
}

func NewModifyModelServiceResponse() (response *ModifyModelServiceResponse) {
    response = &ModifyModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyModelService
// 用于更新模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELFILEINVALID = "InvalidParameter.ModelFileInvalid"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCEINSUFFICIENT_QUOTAINSUFFICIENT = "ResourceInsufficient.QuotaInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyModelService(request *ModifyModelServiceRequest) (response *ModifyModelServiceResponse, err error) {
    return c.ModifyModelServiceWithContext(context.Background(), request)
}

// ModifyModelService
// 用于更新模型服务
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_EXECTAGFAIL = "FailedOperation.ExecTagFail"
//  FAILEDOPERATION_INSUFFICIENTWHITELISTQUOTA = "FailedOperation.InsufficientWhitelistQuota"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_QUERYTAGFAIL = "FailedOperation.QueryTagFail"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_MODELFILEINVALID = "InvalidParameter.ModelFileInvalid"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCEINSUFFICIENT_QUOTAINSUFFICIENT = "ResourceInsufficient.QuotaInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyModelServiceWithContext(ctx context.Context, request *ModifyModelServiceRequest) (response *ModifyModelServiceResponse, err error) {
    if request == nil {
        request = NewModifyModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyModelServiceAuthTokenRequest() (request *ModifyModelServiceAuthTokenRequest) {
    request = &ModifyModelServiceAuthTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyModelServiceAuthToken")
    
    
    return
}

func NewModifyModelServiceAuthTokenResponse() (response *ModifyModelServiceAuthTokenResponse) {
    response = &ModifyModelServiceAuthTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyModelServiceAuthToken
// 修改一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyModelServiceAuthToken(request *ModifyModelServiceAuthTokenRequest) (response *ModifyModelServiceAuthTokenResponse, err error) {
    return c.ModifyModelServiceAuthTokenWithContext(context.Background(), request)
}

// ModifyModelServiceAuthToken
// 修改一个 AuthToken
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyModelServiceAuthTokenWithContext(ctx context.Context, request *ModifyModelServiceAuthTokenRequest) (response *ModifyModelServiceAuthTokenResponse, err error) {
    if request == nil {
        request = NewModifyModelServiceAuthTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyModelServiceAuthToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyModelServiceAuthToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyModelServiceAuthTokenResponse()
    err = c.Send(request, response)
    return
}

func NewModifyModelServiceAuthorizationRequest() (request *ModifyModelServiceAuthorizationRequest) {
    request = &ModifyModelServiceAuthorizationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyModelServiceAuthorization")
    
    
    return
}

func NewModifyModelServiceAuthorizationResponse() (response *ModifyModelServiceAuthorizationResponse) {
    response = &ModifyModelServiceAuthorizationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyModelServiceAuthorization
// 修改服务鉴权配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyModelServiceAuthorization(request *ModifyModelServiceAuthorizationRequest) (response *ModifyModelServiceAuthorizationResponse, err error) {
    return c.ModifyModelServiceAuthorizationWithContext(context.Background(), request)
}

// ModifyModelServiceAuthorization
// 修改服务鉴权配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyModelServiceAuthorizationWithContext(ctx context.Context, request *ModifyModelServiceAuthorizationRequest) (response *ModifyModelServiceAuthorizationResponse, err error) {
    if request == nil {
        request = NewModifyModelServiceAuthorizationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyModelServiceAuthorization")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyModelServiceAuthorization require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyModelServiceAuthorizationResponse()
    err = c.Send(request, response)
    return
}

func NewModifyNotebookRequest() (request *ModifyNotebookRequest) {
    request = &ModifyNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyNotebook")
    
    
    return
}

func NewModifyNotebookResponse() (response *ModifyNotebookResponse) {
    response = &ModifyNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyNotebook
// 修改Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_MODIFYRESOURCEBILLINGTAGSFAILED = "FailedOperation.ModifyResourceBillingTagsFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_UNBINDINGTAGSFAILED = "FailedOperation.UnBindingTagsFailed"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  INTERNALERROR_CREATECUSTOMSECRETFAILED = "InternalError.CreateCustomSecretFailed"
//  INTERNALERROR_DELETECUSTOMSECRETFAILED = "InternalError.DeleteCustomSecretFailed"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  INVALIDPARAMETERVALUE_INVALIDIMAGENAME = "InvalidParameterValue.InvalidImageName"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_LIFECYCLENOTFOUND = "InvalidParameterValue.LifecycleNotFound"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_TOPICNOTFOUND = "InvalidParameterValue.TopicNotFound"
//  INVALIDPARAMETERVALUE_VOLUMESHRINKNOTALLOW = "InvalidParameterValue.VolumeShrinkNotAllow"
//  OPERATIONDENIED_FORBIDMODIFYVPCANDSUBNET = "OperationDenied.ForbidModifyVpcAndSubnet"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyNotebook(request *ModifyNotebookRequest) (response *ModifyNotebookResponse, err error) {
    return c.ModifyNotebookWithContext(context.Background(), request)
}

// ModifyNotebook
// 修改Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  FAILEDOPERATION_MODIFYRESOURCEBILLINGTAGSFAILED = "FailedOperation.ModifyResourceBillingTagsFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_UNBINDINGTAGSFAILED = "FailedOperation.UnBindingTagsFailed"
//  FAILEDOPERATION_UNAUTHORIZEDOPERATION = "FailedOperation.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  INTERNALERROR_CREATECUSTOMSECRETFAILED = "InternalError.CreateCustomSecretFailed"
//  INTERNALERROR_DELETECUSTOMSECRETFAILED = "InternalError.DeleteCustomSecretFailed"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_CODEREPONOTFOUND = "InvalidParameterValue.CodeRepoNotFound"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_DUPLICATENAME = "InvalidParameterValue.DuplicateName"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  INVALIDPARAMETERVALUE_INVALIDIMAGENAME = "InvalidParameterValue.InvalidImageName"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_LIFECYCLENOTFOUND = "InvalidParameterValue.LifecycleNotFound"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_TOPICNOTFOUND = "InvalidParameterValue.TopicNotFound"
//  INVALIDPARAMETERVALUE_VOLUMESHRINKNOTALLOW = "InvalidParameterValue.VolumeShrinkNotAllow"
//  OPERATIONDENIED_FORBIDMODIFYVPCANDSUBNET = "OperationDenied.ForbidModifyVpcAndSubnet"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyNotebookWithContext(ctx context.Context, request *ModifyNotebookRequest) (response *ModifyNotebookResponse, err error) {
    if request == nil {
        request = NewModifyNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewModifyNotebookTagsRequest() (request *ModifyNotebookTagsRequest) {
    request = &ModifyNotebookTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyNotebookTags")
    
    
    return
}

func NewModifyNotebookTagsResponse() (response *ModifyNotebookTagsResponse) {
    response = &ModifyNotebookTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyNotebookTags
// 修改Notebook标签
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) ModifyNotebookTags(request *ModifyNotebookTagsRequest) (response *ModifyNotebookTagsResponse, err error) {
    return c.ModifyNotebookTagsWithContext(context.Background(), request)
}

// ModifyNotebookTags
// 修改Notebook标签
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION_BINDINGTAGSFAILED = "FailedOperation.BindingTagsFailed"
//  INTERNALERROR_BINDINGTAGSFAILED = "InternalError.BindingTagsFailed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
func (c *Client) ModifyNotebookTagsWithContext(ctx context.Context, request *ModifyNotebookTagsRequest) (response *ModifyNotebookTagsResponse, err error) {
    if request == nil {
        request = NewModifyNotebookTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyNotebookTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyNotebookTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyNotebookTagsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyObjectiveEvaluationRequest() (request *ModifyObjectiveEvaluationRequest) {
    request = &ModifyObjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyObjectiveEvaluation")
    
    
    return
}

func NewModifyObjectiveEvaluationResponse() (response *ModifyObjectiveEvaluationResponse) {
    response = &ModifyObjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyObjectiveEvaluation
// 编辑客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyObjectiveEvaluation(request *ModifyObjectiveEvaluationRequest) (response *ModifyObjectiveEvaluationResponse, err error) {
    return c.ModifyObjectiveEvaluationWithContext(context.Background(), request)
}

// ModifyObjectiveEvaluation
// 编辑客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyObjectiveEvaluationWithContext(ctx context.Context, request *ModifyObjectiveEvaluationRequest) (response *ModifyObjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewModifyObjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyObjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyObjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyObjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewModifyObjectiveEvaluationMetricsWeightsRequest() (request *ModifyObjectiveEvaluationMetricsWeightsRequest) {
    request = &ModifyObjectiveEvaluationMetricsWeightsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyObjectiveEvaluationMetricsWeights")
    
    
    return
}

func NewModifyObjectiveEvaluationMetricsWeightsResponse() (response *ModifyObjectiveEvaluationMetricsWeightsResponse) {
    response = &ModifyObjectiveEvaluationMetricsWeightsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyObjectiveEvaluationMetricsWeights
// 修改评测整体指标权重
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyObjectiveEvaluationMetricsWeights(request *ModifyObjectiveEvaluationMetricsWeightsRequest) (response *ModifyObjectiveEvaluationMetricsWeightsResponse, err error) {
    return c.ModifyObjectiveEvaluationMetricsWeightsWithContext(context.Background(), request)
}

// ModifyObjectiveEvaluationMetricsWeights
// 修改评测整体指标权重
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyObjectiveEvaluationMetricsWeightsWithContext(ctx context.Context, request *ModifyObjectiveEvaluationMetricsWeightsRequest) (response *ModifyObjectiveEvaluationMetricsWeightsResponse, err error) {
    if request == nil {
        request = NewModifyObjectiveEvaluationMetricsWeightsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyObjectiveEvaluationMetricsWeights")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyObjectiveEvaluationMetricsWeights require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyObjectiveEvaluationMetricsWeightsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyObjectiveEvaluationNameRequest() (request *ModifyObjectiveEvaluationNameRequest) {
    request = &ModifyObjectiveEvaluationNameRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyObjectiveEvaluationName")
    
    
    return
}

func NewModifyObjectiveEvaluationNameResponse() (response *ModifyObjectiveEvaluationNameResponse) {
    response = &ModifyObjectiveEvaluationNameResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyObjectiveEvaluationName
// 修改客观评测名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyObjectiveEvaluationName(request *ModifyObjectiveEvaluationNameRequest) (response *ModifyObjectiveEvaluationNameResponse, err error) {
    return c.ModifyObjectiveEvaluationNameWithContext(context.Background(), request)
}

// ModifyObjectiveEvaluationName
// 修改客观评测名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyObjectiveEvaluationNameWithContext(ctx context.Context, request *ModifyObjectiveEvaluationNameRequest) (response *ModifyObjectiveEvaluationNameResponse, err error) {
    if request == nil {
        request = NewModifyObjectiveEvaluationNameRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyObjectiveEvaluationName")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyObjectiveEvaluationName require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyObjectiveEvaluationNameResponse()
    err = c.Send(request, response)
    return
}

func NewModifyObjevalTagsRequest() (request *ModifyObjevalTagsRequest) {
    request = &ModifyObjevalTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyObjevalTags")
    
    
    return
}

func NewModifyObjevalTagsResponse() (response *ModifyObjevalTagsResponse) {
    response = &ModifyObjevalTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyObjevalTags
// 修改客观评测任务标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyObjevalTags(request *ModifyObjevalTagsRequest) (response *ModifyObjevalTagsResponse, err error) {
    return c.ModifyObjevalTagsWithContext(context.Background(), request)
}

// ModifyObjevalTags
// 修改客观评测任务标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyObjevalTagsWithContext(ctx context.Context, request *ModifyObjevalTagsRequest) (response *ModifyObjevalTagsResponse, err error) {
    if request == nil {
        request = NewModifyObjevalTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyObjevalTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyObjevalTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyObjevalTagsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPerformanceEvaluationRequest() (request *ModifyPerformanceEvaluationRequest) {
    request = &ModifyPerformanceEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyPerformanceEvaluation")
    
    
    return
}

func NewModifyPerformanceEvaluationResponse() (response *ModifyPerformanceEvaluationResponse) {
    response = &ModifyPerformanceEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPerformanceEvaluation
// 修改性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyPerformanceEvaluation(request *ModifyPerformanceEvaluationRequest) (response *ModifyPerformanceEvaluationResponse, err error) {
    return c.ModifyPerformanceEvaluationWithContext(context.Background(), request)
}

// ModifyPerformanceEvaluation
// 修改性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyPerformanceEvaluationWithContext(ctx context.Context, request *ModifyPerformanceEvaluationRequest) (response *ModifyPerformanceEvaluationResponse, err error) {
    if request == nil {
        request = NewModifyPerformanceEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyPerformanceEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPerformanceEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPerformanceEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPerformanceEvaluationConclusionConfigRequest() (request *ModifyPerformanceEvaluationConclusionConfigRequest) {
    request = &ModifyPerformanceEvaluationConclusionConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyPerformanceEvaluationConclusionConfig")
    
    
    return
}

func NewModifyPerformanceEvaluationConclusionConfigResponse() (response *ModifyPerformanceEvaluationConclusionConfigResponse) {
    response = &ModifyPerformanceEvaluationConclusionConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPerformanceEvaluationConclusionConfig
// 编辑性能评测任务最终指标配置
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyPerformanceEvaluationConclusionConfig(request *ModifyPerformanceEvaluationConclusionConfigRequest) (response *ModifyPerformanceEvaluationConclusionConfigResponse, err error) {
    return c.ModifyPerformanceEvaluationConclusionConfigWithContext(context.Background(), request)
}

// ModifyPerformanceEvaluationConclusionConfig
// 编辑性能评测任务最终指标配置
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyPerformanceEvaluationConclusionConfigWithContext(ctx context.Context, request *ModifyPerformanceEvaluationConclusionConfigRequest) (response *ModifyPerformanceEvaluationConclusionConfigResponse, err error) {
    if request == nil {
        request = NewModifyPerformanceEvaluationConclusionConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyPerformanceEvaluationConclusionConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPerformanceEvaluationConclusionConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPerformanceEvaluationConclusionConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyRoleRequest() (request *ModifyRoleRequest) {
    request = &ModifyRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyRole")
    
    
    return
}

func NewModifyRoleResponse() (response *ModifyRoleResponse) {
    response = &ModifyRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyRole
// 修改自定义角色
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRole(request *ModifyRoleRequest) (response *ModifyRoleResponse, err error) {
    return c.ModifyRoleWithContext(context.Background(), request)
}

// ModifyRole
// 修改自定义角色
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRoleWithContext(ctx context.Context, request *ModifyRoleRequest) (response *ModifyRoleResponse, err error) {
    if request == nil {
        request = NewModifyRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyRoleResponse()
    err = c.Send(request, response)
    return
}

func NewModifyRoleAccessRulesRequest() (request *ModifyRoleAccessRulesRequest) {
    request = &ModifyRoleAccessRulesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyRoleAccessRules")
    
    
    return
}

func NewModifyRoleAccessRulesResponse() (response *ModifyRoleAccessRulesResponse) {
    response = &ModifyRoleAccessRulesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyRoleAccessRules
// 修改自定义角色的权限规则
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRoleAccessRules(request *ModifyRoleAccessRulesRequest) (response *ModifyRoleAccessRulesResponse, err error) {
    return c.ModifyRoleAccessRulesWithContext(context.Background(), request)
}

// ModifyRoleAccessRules
// 修改自定义角色的权限规则
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRoleAccessRulesWithContext(ctx context.Context, request *ModifyRoleAccessRulesRequest) (response *ModifyRoleAccessRulesResponse, err error) {
    if request == nil {
        request = NewModifyRoleAccessRulesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyRoleAccessRules")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyRoleAccessRules require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyRoleAccessRulesResponse()
    err = c.Send(request, response)
    return
}

func NewModifyRoleUserGrantRequest() (request *ModifyRoleUserGrantRequest) {
    request = &ModifyRoleUserGrantRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyRoleUserGrant")
    
    
    return
}

func NewModifyRoleUserGrantResponse() (response *ModifyRoleUserGrantResponse) {
    response = &ModifyRoleUserGrantResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyRoleUserGrant
// 修改角色下用户的授权状态
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRoleUserGrant(request *ModifyRoleUserGrantRequest) (response *ModifyRoleUserGrantResponse, err error) {
    return c.ModifyRoleUserGrantWithContext(context.Background(), request)
}

// ModifyRoleUserGrant
// 修改角色下用户的授权状态
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyRoleUserGrantWithContext(ctx context.Context, request *ModifyRoleUserGrantRequest) (response *ModifyRoleUserGrantResponse, err error) {
    if request == nil {
        request = NewModifyRoleUserGrantRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyRoleUserGrant")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyRoleUserGrant require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyRoleUserGrantResponse()
    err = c.Send(request, response)
    return
}

func NewModifyServiceGroupWeightsRequest() (request *ModifyServiceGroupWeightsRequest) {
    request = &ModifyServiceGroupWeightsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyServiceGroupWeights")
    
    
    return
}

func NewModifyServiceGroupWeightsResponse() (response *ModifyServiceGroupWeightsResponse) {
    response = &ModifyServiceGroupWeightsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyServiceGroupWeights
// 更新推理服务组流量分配
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyServiceGroupWeights(request *ModifyServiceGroupWeightsRequest) (response *ModifyServiceGroupWeightsResponse, err error) {
    return c.ModifyServiceGroupWeightsWithContext(context.Background(), request)
}

// ModifyServiceGroupWeights
// 更新推理服务组流量分配
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_APIGATEWAYQUERYFAILED = "FailedOperation.ApiGatewayQueryFailed"
//  FAILEDOPERATION_BILLINGQUERYFAILED = "FailedOperation.BillingQueryFailed"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_CLUSTERQUERYFAILED = "FailedOperation.ClusterQueryFailed"
//  FAILEDOPERATION_DUPLICATENAME = "FailedOperation.DuplicateName"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_INVALIDUSERTYPE = "FailedOperation.InvalidUserType"
//  FAILEDOPERATION_KMSKEYNOTOPEN = "FailedOperation.KmsKeyNotOpen"
//  FAILEDOPERATION_NOFREEBUCKET = "FailedOperation.NoFreeBucket"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_PROCESSING = "FailedOperation.Processing"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_REPOBINDBYINSTANCE = "FailedOperation.RepoBindByInstance"
//  FAILEDOPERATION_STSQUERYFAILED = "FailedOperation.StsQueryFailed"
//  FAILEDOPERATION_TIMEDOUT = "FailedOperation.Timedout"
//  FAILEDOPERATION_UNKNOWNINSTANCETYPE = "FailedOperation.UnknownInstanceType"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyServiceGroupWeightsWithContext(ctx context.Context, request *ModifyServiceGroupWeightsRequest) (response *ModifyServiceGroupWeightsResponse, err error) {
    if request == nil {
        request = NewModifyServiceGroupWeightsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyServiceGroupWeights")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyServiceGroupWeights require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyServiceGroupWeightsResponse()
    err = c.Send(request, response)
    return
}

func NewModifySubevalTagsRequest() (request *ModifySubevalTagsRequest) {
    request = &ModifySubevalTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifySubevalTags")
    
    
    return
}

func NewModifySubevalTagsResponse() (response *ModifySubevalTagsResponse) {
    response = &ModifySubevalTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifySubevalTags
// 修改主观评测任务标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifySubevalTags(request *ModifySubevalTagsRequest) (response *ModifySubevalTagsResponse, err error) {
    return c.ModifySubevalTagsWithContext(context.Background(), request)
}

// ModifySubevalTags
// 修改主观评测任务标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifySubevalTagsWithContext(ctx context.Context, request *ModifySubevalTagsRequest) (response *ModifySubevalTagsResponse, err error) {
    if request == nil {
        request = NewModifySubevalTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifySubevalTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifySubevalTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifySubevalTagsResponse()
    err = c.Send(request, response)
    return
}

func NewModifySubjectiveEvaluationRequest() (request *ModifySubjectiveEvaluationRequest) {
    request = &ModifySubjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifySubjectiveEvaluation")
    
    
    return
}

func NewModifySubjectiveEvaluationResponse() (response *ModifySubjectiveEvaluationResponse) {
    response = &ModifySubjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifySubjectiveEvaluation
// 编辑主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifySubjectiveEvaluation(request *ModifySubjectiveEvaluationRequest) (response *ModifySubjectiveEvaluationResponse, err error) {
    return c.ModifySubjectiveEvaluationWithContext(context.Background(), request)
}

// ModifySubjectiveEvaluation
// 编辑主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifySubjectiveEvaluationWithContext(ctx context.Context, request *ModifySubjectiveEvaluationRequest) (response *ModifySubjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewModifySubjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifySubjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifySubjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifySubjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewModifySubjectiveEvaluationNameRequest() (request *ModifySubjectiveEvaluationNameRequest) {
    request = &ModifySubjectiveEvaluationNameRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifySubjectiveEvaluationName")
    
    
    return
}

func NewModifySubjectiveEvaluationNameResponse() (response *ModifySubjectiveEvaluationNameResponse) {
    response = &ModifySubjectiveEvaluationNameResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifySubjectiveEvaluationName
// 修改主观评测名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifySubjectiveEvaluationName(request *ModifySubjectiveEvaluationNameRequest) (response *ModifySubjectiveEvaluationNameResponse, err error) {
    return c.ModifySubjectiveEvaluationNameWithContext(context.Background(), request)
}

// ModifySubjectiveEvaluationName
// 修改主观评测名称
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifySubjectiveEvaluationNameWithContext(ctx context.Context, request *ModifySubjectiveEvaluationNameRequest) (response *ModifySubjectiveEvaluationNameResponse, err error) {
    if request == nil {
        request = NewModifySubjectiveEvaluationNameRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifySubjectiveEvaluationName")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifySubjectiveEvaluationName require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifySubjectiveEvaluationNameResponse()
    err = c.Send(request, response)
    return
}

func NewModifyTrainingTaskSchedulingPolicyRequest() (request *ModifyTrainingTaskSchedulingPolicyRequest) {
    request = &ModifyTrainingTaskSchedulingPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyTrainingTaskSchedulingPolicy")
    
    
    return
}

func NewModifyTrainingTaskSchedulingPolicyResponse() (response *ModifyTrainingTaskSchedulingPolicyResponse) {
    response = &ModifyTrainingTaskSchedulingPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyTrainingTaskSchedulingPolicy
// 更新训练任务的调度策略
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyTrainingTaskSchedulingPolicy(request *ModifyTrainingTaskSchedulingPolicyRequest) (response *ModifyTrainingTaskSchedulingPolicyResponse, err error) {
    return c.ModifyTrainingTaskSchedulingPolicyWithContext(context.Background(), request)
}

// ModifyTrainingTaskSchedulingPolicy
// 更新训练任务的调度策略
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyTrainingTaskSchedulingPolicyWithContext(ctx context.Context, request *ModifyTrainingTaskSchedulingPolicyRequest) (response *ModifyTrainingTaskSchedulingPolicyResponse, err error) {
    if request == nil {
        request = NewModifyTrainingTaskSchedulingPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyTrainingTaskSchedulingPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyTrainingTaskSchedulingPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyTrainingTaskSchedulingPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyUserGrantRequest() (request *ModifyUserGrantRequest) {
    request = &ModifyUserGrantRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyUserGrant")
    
    
    return
}

func NewModifyUserGrantResponse() (response *ModifyUserGrantResponse) {
    response = &ModifyUserGrantResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyUserGrant
// 更新用户授权
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyUserGrant(request *ModifyUserGrantRequest) (response *ModifyUserGrantResponse, err error) {
    return c.ModifyUserGrantWithContext(context.Background(), request)
}

// ModifyUserGrant
// 更新用户授权
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyUserGrantWithContext(ctx context.Context, request *ModifyUserGrantRequest) (response *ModifyUserGrantResponse, err error) {
    if request == nil {
        request = NewModifyUserGrantRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyUserGrant")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyUserGrant require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyUserGrantResponse()
    err = c.Send(request, response)
    return
}

func NewModifyWorkspaceMembersRequest() (request *ModifyWorkspaceMembersRequest) {
    request = &ModifyWorkspaceMembersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ModifyWorkspaceMembers")
    
    
    return
}

func NewModifyWorkspaceMembersResponse() (response *ModifyWorkspaceMembersResponse) {
    response = &ModifyWorkspaceMembersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyWorkspaceMembers
// 更新空间用户列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyWorkspaceMembers(request *ModifyWorkspaceMembersRequest) (response *ModifyWorkspaceMembersResponse, err error) {
    return c.ModifyWorkspaceMembersWithContext(context.Background(), request)
}

// ModifyWorkspaceMembers
// 更新空间用户列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyWorkspaceMembersWithContext(ctx context.Context, request *ModifyWorkspaceMembersRequest) (response *ModifyWorkspaceMembersResponse, err error) {
    if request == nil {
        request = NewModifyWorkspaceMembersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ModifyWorkspaceMembers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyWorkspaceMembers require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyWorkspaceMembersResponse()
    err = c.Send(request, response)
    return
}

func NewPushTrainingMetricsRequest() (request *PushTrainingMetricsRequest) {
    request = &PushTrainingMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "PushTrainingMetrics")
    
    
    return
}

func NewPushTrainingMetricsResponse() (response *PushTrainingMetricsResponse) {
    response = &PushTrainingMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PushTrainingMetrics
// 上报训练自定义指标
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) PushTrainingMetrics(request *PushTrainingMetricsRequest) (response *PushTrainingMetricsResponse, err error) {
    return c.PushTrainingMetricsWithContext(context.Background(), request)
}

// PushTrainingMetrics
// 上报训练自定义指标
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) PushTrainingMetricsWithContext(ctx context.Context, request *PushTrainingMetricsRequest) (response *PushTrainingMetricsResponse, err error) {
    if request == nil {
        request = NewPushTrainingMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "PushTrainingMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PushTrainingMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewPushTrainingMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewReleaseBillingPostpaidSWInstancesRequest() (request *ReleaseBillingPostpaidSWInstancesRequest) {
    request = &ReleaseBillingPostpaidSWInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "ReleaseBillingPostpaidSWInstances")
    
    
    return
}

func NewReleaseBillingPostpaidSWInstancesResponse() (response *ReleaseBillingPostpaidSWInstancesResponse) {
    response = &ReleaseBillingPostpaidSWInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ReleaseBillingPostpaidSWInstances
// 释放按量计费的纳管节点
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) ReleaseBillingPostpaidSWInstances(request *ReleaseBillingPostpaidSWInstancesRequest) (response *ReleaseBillingPostpaidSWInstancesResponse, err error) {
    return c.ReleaseBillingPostpaidSWInstancesWithContext(context.Background(), request)
}

// ReleaseBillingPostpaidSWInstances
// 释放按量计费的纳管节点
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLSSERVICENOTACTIVED = "FailedOperation.ClsServiceNotActived"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) ReleaseBillingPostpaidSWInstancesWithContext(ctx context.Context, request *ReleaseBillingPostpaidSWInstancesRequest) (response *ReleaseBillingPostpaidSWInstancesResponse, err error) {
    if request == nil {
        request = NewReleaseBillingPostpaidSWInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "ReleaseBillingPostpaidSWInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ReleaseBillingPostpaidSWInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewReleaseBillingPostpaidSWInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewStartNotebookRequest() (request *StartNotebookRequest) {
    request = &StartNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StartNotebook")
    
    
    return
}

func NewStartNotebookResponse() (response *StartNotebookResponse) {
    response = &StartNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StartNotebook
// 启动Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_MODIFYBILLINGINSTANCEBATCHFAILED = "FailedOperation.ModifyBillingInstanceBatchFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHSWRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithSWResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDMULTICBSSTORAGE = "InvalidParameterValue.UnsupportedMultiCBSStorage"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGSTATUSNOTSUPPORTWHITELISTGPUTYPE = "OperationDenied.BillingStatusNotSupportWhitelistGPUType"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_NOTSUPPORTCUSTOMRESOURCE = "OperationDenied.NotSupportCustomResource"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCEINSUFFICIENT_SSHPORTISCONSUMEDUP = "ResourceInsufficient.SSHPortIsConsumedUp"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StartNotebook(request *StartNotebookRequest) (response *StartNotebookResponse, err error) {
    return c.StartNotebookWithContext(context.Background(), request)
}

// StartNotebook
// 启动Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_MODIFYBILLINGINSTANCEBATCHFAILED = "FailedOperation.ModifyBillingInstanceBatchFailed"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DESCRIBECUSTOMSECRETFAILED = "InternalError.DescribeCustomSecretFailed"
//  INTERNALERROR_DESCRIBESUBUINDEPENDENCYACCESSIBILITYFAILED = "InternalError.DescribeSubuinDependencyAccessibilityFailed"
//  INTERNALERROR_MODIFYCUSTOMSECRETFAILED = "InternalError.ModifyCustomSecretFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_QUERYUSERTMPCREDENTIALFAILED = "InternalError.QueryUserTMPCredentialFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_UNSUPPORTEDMULTILOCALDISK = "InvalidParameter.UnsupportedMultiLocalDisk"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_CCNHASNOATTACHEDVPC = "InvalidParameterValue.CcnHasNoAttachedVpc"
//  INVALIDPARAMETERVALUE_DATACONFIGNUMLIMITEXCEEDED = "InvalidParameterValue.DataConfigNumLimitExceeded"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_INVALIDRESOURCESPEC = "InvalidParameterValue.InvalidResourceSpec"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATEFREEVOLUMENOTEBOOKWITHSWRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateFreeVolumeNotebookWithSWResourceGroup"
//  INVALIDPARAMETERVALUE_NOTALLOWEDTOCREATENOTEBOOKWITHBAREMETALRESOURCEGROUP = "InvalidParameterValue.NotAllowedToCreateNotebookWithBareMetalResourceGroup"
//  INVALIDPARAMETERVALUE_PATHILLEGAL = "InvalidParameterValue.PathIllegal"
//  INVALIDPARAMETERVALUE_UNSUPPORTEDMULTICBSSTORAGE = "InvalidParameterValue.UnsupportedMultiCBSStorage"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGSTATUSNOTSUPPORTWHITELISTGPUTYPE = "OperationDenied.BillingStatusNotSupportWhitelistGPUType"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_IPILLEGAL = "OperationDenied.IpIllegal"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_NOTSUPPORTCUSTOMRESOURCE = "OperationDenied.NotSupportCustomResource"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCEINSUFFICIENT_SSHPORTISCONSUMEDUP = "ResourceInsufficient.SSHPortIsConsumedUp"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCEGROUPNOTFOUND = "ResourceNotFound.ResourceGroupNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StartNotebookWithContext(ctx context.Context, request *StartNotebookRequest) (response *StartNotebookResponse, err error) {
    if request == nil {
        request = NewStartNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StartNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StartNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewStartNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewStartTrainingTaskRequest() (request *StartTrainingTaskRequest) {
    request = &StartTrainingTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StartTrainingTask")
    
    
    return
}

func NewStartTrainingTaskResponse() (response *StartTrainingTaskResponse) {
    response = &StartTrainingTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StartTrainingTask
// 启动模型训练任务
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CFSNOTFOUND = "InternalError.CFSNotFound"
//  INTERNALERROR_CREATEJOBINSTANCEFAILED = "InternalError.CreateJobInstanceFailed"
//  INTERNALERROR_CREATETCRINSTANCETOKENFAILED = "InternalError.CreateTcrInstanceTokenFailed"
//  INTERNALERROR_GETCFSFILESYSTEMSFAILED = "InternalError.GetCFSFileSystemsFailed"
//  INTERNALERROR_GETCFSMOUNTINFOFAILED = "InternalError.GetCFSMountInfoFailed"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INTERNALERROR_QUERYHDFSINFOFAILED = "InternalError.QueryHDFSInfoFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_VALIDATECREATETASKFAILED = "InternalError.ValidateCreateTaskFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_COSPATHNOTEXIST = "InvalidParameterValue.CosPathNotExist"
//  INVALIDPARAMETERVALUE_DATASETNOTEXIST = "InvalidParameterValue.DatasetNotExist"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGEXCEPTION = "OperationDenied.BillingException"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_TAIJIAPPLICATIONGROUPINSUFFICIENT = "OperationDenied.TAIJIApplicationGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CFSNOTFOUND = "ResourceNotFound.CfsNotFound"
//  RESOURCENOTFOUND_VPCNOTFOUND = "ResourceNotFound.VPCNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StartTrainingTask(request *StartTrainingTaskRequest) (response *StartTrainingTaskResponse, err error) {
    return c.StartTrainingTaskWithContext(context.Background(), request)
}

// StartTrainingTask
// 启动模型训练任务
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYRESOURCESPECFAILED = "FailedOperation.QueryResourceSpecFailed"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CFSNOTFOUND = "InternalError.CFSNotFound"
//  INTERNALERROR_CREATEJOBINSTANCEFAILED = "InternalError.CreateJobInstanceFailed"
//  INTERNALERROR_CREATETCRINSTANCETOKENFAILED = "InternalError.CreateTcrInstanceTokenFailed"
//  INTERNALERROR_GETCFSFILESYSTEMSFAILED = "InternalError.GetCFSFileSystemsFailed"
//  INTERNALERROR_GETCFSMOUNTINFOFAILED = "InternalError.GetCFSMountInfoFailed"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INTERNALERROR_QUERYHDFSINFOFAILED = "InternalError.QueryHDFSInfoFailed"
//  INTERNALERROR_QUERYRESOURCEGROUPFAILED = "InternalError.QueryResourceGroupFailed"
//  INTERNALERROR_QUERYRESOURCESPECFAILED = "InternalError.QueryResourceSpecFailed"
//  INTERNALERROR_QUERYSUBNETINFOFAILED = "InternalError.QuerySubnetInfoFailed"
//  INTERNALERROR_VALIDATECREATETASKFAILED = "InternalError.ValidateCreateTaskFailed"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_COSPATHNOTEXIST = "InvalidParameterValue.CosPathNotExist"
//  INVALIDPARAMETERVALUE_DATASETNOTEXIST = "InvalidParameterValue.DatasetNotExist"
//  INVALIDPARAMETERVALUE_FRAMEWORKVERSIONNOTSUPPORT = "InvalidParameterValue.FrameworkVersionNotSupport"
//  INVALIDPARAMETERVALUE_GETCFSMOUNTIPFAILED = "InvalidParameterValue.GetCFSMountIPFailed"
//  INVALIDPARAMETERVALUE_IMAGEADDRESSILLEGAL = "InvalidParameterValue.ImageAddressIllegal"
//  INVALIDPARAMETERVALUE_IMAGEILLEGAL = "InvalidParameterValue.ImageIllegal"
//  OPERATIONDENIED_BALANCEINSUFFICIENT = "OperationDenied.BalanceInsufficient"
//  OPERATIONDENIED_BILLINGEXCEPTION = "OperationDenied.BillingException"
//  OPERATIONDENIED_BILLINGSTATUSRESOURCEINSUFFICIENT = "OperationDenied.BillingStatusResourceInsufficient"
//  OPERATIONDENIED_MIYINGBALANCEINSUFFICIENT = "OperationDenied.MIYINGBalanceInsufficient"
//  OPERATIONDENIED_NOTALLOW = "OperationDenied.NotAllow"
//  OPERATIONDENIED_RESOURCEGROUPINSUFFICIENT = "OperationDenied.ResourceGroupInsufficient"
//  OPERATIONDENIED_TAIJIAPPLICATIONGROUPINSUFFICIENT = "OperationDenied.TAIJIApplicationGroupInsufficient"
//  OPERATIONDENIED_WHITELISTQUOTAEXCEED = "OperationDenied.WhitelistQuotaExceed"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CFSNOTFOUND = "ResourceNotFound.CfsNotFound"
//  RESOURCENOTFOUND_VPCNOTFOUND = "ResourceNotFound.VPCNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StartTrainingTaskWithContext(ctx context.Context, request *StartTrainingTaskRequest) (response *StartTrainingTaskResponse, err error) {
    if request == nil {
        request = NewStartTrainingTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StartTrainingTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StartTrainingTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewStartTrainingTaskResponse()
    err = c.Send(request, response)
    return
}

func NewStopModelAccelerateTaskRequest() (request *StopModelAccelerateTaskRequest) {
    request = &StopModelAccelerateTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopModelAccelerateTask")
    
    
    return
}

func NewStopModelAccelerateTaskResponse() (response *StopModelAccelerateTaskResponse) {
    response = &StopModelAccelerateTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopModelAccelerateTask
// 停止模型加速任务
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) StopModelAccelerateTask(request *StopModelAccelerateTaskRequest) (response *StopModelAccelerateTaskResponse, err error) {
    return c.StopModelAccelerateTaskWithContext(context.Background(), request)
}

// StopModelAccelerateTask
// 停止模型加速任务
//
// 可能返回的错误码:
//  AUTHFAILURE_CAMEXCEPTION = "AuthFailure.CamException"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) StopModelAccelerateTaskWithContext(ctx context.Context, request *StopModelAccelerateTaskRequest) (response *StopModelAccelerateTaskResponse, err error) {
    if request == nil {
        request = NewStopModelAccelerateTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopModelAccelerateTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopModelAccelerateTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopModelAccelerateTaskResponse()
    err = c.Send(request, response)
    return
}

func NewStopNotebookRequest() (request *StopNotebookRequest) {
    request = &StopNotebookRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopNotebook")
    
    
    return
}

func NewStopNotebookResponse() (response *StopNotebookResponse) {
    response = &StopNotebookResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopNotebook
// 停止Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_STOPJOBINSTANCEFAILED = "FailedOperation.StopJobInstanceFailed"
//  FAILEDOPERATION_UNSUBMITNOTALLOWTOSTOP = "FailedOperation.UnSubmitNotAllowToStop"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopNotebook(request *StopNotebookRequest) (response *StopNotebookResponse, err error) {
    return c.StopNotebookWithContext(context.Background(), request)
}

// StopNotebook
// 停止Notebook
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_STOPJOBINSTANCEFAILED = "FailedOperation.StopJobInstanceFailed"
//  FAILEDOPERATION_UNSUBMITNOTALLOWTOSTOP = "FailedOperation.UnSubmitNotAllowToStop"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_NOPERMISSION = "UnauthorizedOperation.NoPermission"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopNotebookWithContext(ctx context.Context, request *StopNotebookRequest) (response *StopNotebookResponse, err error) {
    if request == nil {
        request = NewStopNotebookRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopNotebook")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopNotebook require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopNotebookResponse()
    err = c.Send(request, response)
    return
}

func NewStopObjectiveEvaluationRequest() (request *StopObjectiveEvaluationRequest) {
    request = &StopObjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopObjectiveEvaluation")
    
    
    return
}

func NewStopObjectiveEvaluationResponse() (response *StopObjectiveEvaluationResponse) {
    response = &StopObjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopObjectiveEvaluation
// 停止客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopObjectiveEvaluation(request *StopObjectiveEvaluationRequest) (response *StopObjectiveEvaluationResponse, err error) {
    return c.StopObjectiveEvaluationWithContext(context.Background(), request)
}

// StopObjectiveEvaluation
// 停止客观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopObjectiveEvaluationWithContext(ctx context.Context, request *StopObjectiveEvaluationRequest) (response *StopObjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewStopObjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopObjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopObjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopObjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewStopPerformanceEvaluationRequest() (request *StopPerformanceEvaluationRequest) {
    request = &StopPerformanceEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopPerformanceEvaluation")
    
    
    return
}

func NewStopPerformanceEvaluationResponse() (response *StopPerformanceEvaluationResponse) {
    response = &StopPerformanceEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopPerformanceEvaluation
// 停止性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopPerformanceEvaluation(request *StopPerformanceEvaluationRequest) (response *StopPerformanceEvaluationResponse, err error) {
    return c.StopPerformanceEvaluationWithContext(context.Background(), request)
}

// StopPerformanceEvaluation
// 停止性能评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopPerformanceEvaluationWithContext(ctx context.Context, request *StopPerformanceEvaluationRequest) (response *StopPerformanceEvaluationResponse, err error) {
    if request == nil {
        request = NewStopPerformanceEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopPerformanceEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopPerformanceEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopPerformanceEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewStopSubjectiveEvaluationRequest() (request *StopSubjectiveEvaluationRequest) {
    request = &StopSubjectiveEvaluationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopSubjectiveEvaluation")
    
    
    return
}

func NewStopSubjectiveEvaluationResponse() (response *StopSubjectiveEvaluationResponse) {
    response = &StopSubjectiveEvaluationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopSubjectiveEvaluation
// 停止主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopSubjectiveEvaluation(request *StopSubjectiveEvaluationRequest) (response *StopSubjectiveEvaluationResponse, err error) {
    return c.StopSubjectiveEvaluationWithContext(context.Background(), request)
}

// StopSubjectiveEvaluation
// 停止主观评测接口
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopSubjectiveEvaluationWithContext(ctx context.Context, request *StopSubjectiveEvaluationRequest) (response *StopSubjectiveEvaluationResponse, err error) {
    if request == nil {
        request = NewStopSubjectiveEvaluationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopSubjectiveEvaluation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopSubjectiveEvaluation require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopSubjectiveEvaluationResponse()
    err = c.Send(request, response)
    return
}

func NewStopTrainingTaskRequest() (request *StopTrainingTaskRequest) {
    request = &StopTrainingTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "StopTrainingTask")
    
    
    return
}

func NewStopTrainingTaskResponse() (response *StopTrainingTaskResponse) {
    response = &StopTrainingTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopTrainingTask
// 停止模型训练任务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INTERNALERROR_STOPJOBINSTANCEFAILED = "InternalError.StopJobInstanceFailed"
//  INTERNALERROR_UNSUBMITTEDSTATUSNOTALLOWSTOP = "InternalError.UnSubmittedStatusNotAllowStop"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopTrainingTask(request *StopTrainingTaskRequest) (response *StopTrainingTaskResponse, err error) {
    return c.StopTrainingTaskWithContext(context.Background(), request)
}

// StopTrainingTask
// 停止模型训练任务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_NOPERMISSION = "InternalError.NoPermission"
//  INTERNALERROR_NOTALLOW = "InternalError.NotAllow"
//  INTERNALERROR_STOPJOBINSTANCEFAILED = "InternalError.StopJobInstanceFailed"
//  INTERNALERROR_UNSUBMITTEDSTATUSNOTALLOWSTOP = "InternalError.UnSubmittedStatusNotAllowStop"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) StopTrainingTaskWithContext(ctx context.Context, request *StopTrainingTaskRequest) (response *StopTrainingTaskResponse, err error) {
    if request == nil {
        request = NewStopTrainingTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "StopTrainingTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopTrainingTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopTrainingTaskResponse()
    err = c.Send(request, response)
    return
}

func NewSubmitEvaluationScoreRequest() (request *SubmitEvaluationScoreRequest) {
    request = &SubmitEvaluationScoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "SubmitEvaluationScore")
    
    
    return
}

func NewSubmitEvaluationScoreResponse() (response *SubmitEvaluationScoreResponse) {
    response = &SubmitEvaluationScoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// SubmitEvaluationScore
// 对在线服务的回复进行打分
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) SubmitEvaluationScore(request *SubmitEvaluationScoreRequest) (response *SubmitEvaluationScoreResponse, err error) {
    return c.SubmitEvaluationScoreWithContext(context.Background(), request)
}

// SubmitEvaluationScore
// 对在线服务的回复进行打分
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) SubmitEvaluationScoreWithContext(ctx context.Context, request *SubmitEvaluationScoreRequest) (response *SubmitEvaluationScoreResponse, err error) {
    if request == nil {
        request = NewSubmitEvaluationScoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "SubmitEvaluationScore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("SubmitEvaluationScore require credential")
    }

    request.SetContext(ctx)
    
    response = NewSubmitEvaluationScoreResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateDataSourceRequest() (request *UpdateDataSourceRequest) {
    request = &UpdateDataSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "UpdateDataSource")
    
    
    return
}

func NewUpdateDataSourceResponse() (response *UpdateDataSourceResponse) {
    response = &UpdateDataSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateDataSource
// 更新数据源
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) UpdateDataSource(request *UpdateDataSourceRequest) (response *UpdateDataSourceResponse, err error) {
    return c.UpdateDataSourceWithContext(context.Background(), request)
}

// UpdateDataSource
// 更新数据源
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) UpdateDataSourceWithContext(ctx context.Context, request *UpdateDataSourceRequest) (response *UpdateDataSourceResponse, err error) {
    if request == nil {
        request = NewUpdateDataSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "UpdateDataSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateDataSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateDataSourceResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateMountLimitRequest() (request *UpdateMountLimitRequest) {
    request = &UpdateMountLimitRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "UpdateMountLimit")
    
    
    return
}

func NewUpdateMountLimitResponse() (response *UpdateMountLimitResponse) {
    response = &UpdateMountLimitResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateMountLimit
// 创建挂载限制
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) UpdateMountLimit(request *UpdateMountLimitRequest) (response *UpdateMountLimitResponse, err error) {
    return c.UpdateMountLimitWithContext(context.Background(), request)
}

// UpdateMountLimit
// 创建挂载限制
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) UpdateMountLimitWithContext(ctx context.Context, request *UpdateMountLimitRequest) (response *UpdateMountLimitResponse, err error) {
    if request == nil {
        request = NewUpdateMountLimitRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "UpdateMountLimit")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateMountLimit require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateMountLimitResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateSubAccountLinuxUserInfoRequest() (request *UpdateSubAccountLinuxUserInfoRequest) {
    request = &UpdateSubAccountLinuxUserInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tione", APIVersion, "UpdateSubAccountLinuxUserInfo")
    
    
    return
}

func NewUpdateSubAccountLinuxUserInfoResponse() (response *UpdateSubAccountLinuxUserInfoResponse) {
    response = &UpdateSubAccountLinuxUserInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateSubAccountLinuxUserInfo
// 更新子账号Linux用户信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
func (c *Client) UpdateSubAccountLinuxUserInfo(request *UpdateSubAccountLinuxUserInfoRequest) (response *UpdateSubAccountLinuxUserInfoResponse, err error) {
    return c.UpdateSubAccountLinuxUserInfoWithContext(context.Background(), request)
}

// UpdateSubAccountLinuxUserInfo
// 更新子账号Linux用户信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXECDATABASEFAIL = "FailedOperation.ExecDatabaseFail"
//  FAILEDOPERATION_NOPERMISSION = "FailedOperation.NoPermission"
//  FAILEDOPERATION_NOTALLOW = "FailedOperation.NotAllow"
//  FAILEDOPERATION_QUERYDATABASEFAIL = "FailedOperation.QueryDatabaseFail"
//  FAILEDOPERATION_UNMARSHALDATA = "FailedOperation.UnmarshalData"
func (c *Client) UpdateSubAccountLinuxUserInfoWithContext(ctx context.Context, request *UpdateSubAccountLinuxUserInfoRequest) (response *UpdateSubAccountLinuxUserInfoResponse, err error) {
    if request == nil {
        request = NewUpdateSubAccountLinuxUserInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tione", APIVersion, "UpdateSubAccountLinuxUserInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateSubAccountLinuxUserInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateSubAccountLinuxUserInfoResponse()
    err = c.Send(request, response)
    return
}
