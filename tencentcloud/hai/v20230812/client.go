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

package v20230812

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2023-08-12"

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


func NewCreateApplicationRequest() (request *CreateApplicationRequest) {
    request = &CreateApplicationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "CreateApplication")
    
    
    return
}

func NewCreateApplicationResponse() (response *CreateApplicationResponse) {
    response = &CreateApplicationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateApplication
// 本接口（CreateApplication）用于对HAI实例制作自定义应用。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONNAMEDUPLICATE = "InvalidParameterValue.InvalidApplicationNameDuplicate"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_INSTANCECREATEAPPLICATIONNOTSUPPORT = "UnsupportedOperation.InstanceCreateApplicationNotSupport"
func (c *Client) CreateApplication(request *CreateApplicationRequest) (response *CreateApplicationResponse, err error) {
    return c.CreateApplicationWithContext(context.Background(), request)
}

// CreateApplication
// 本接口（CreateApplication）用于对HAI实例制作自定义应用。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONNAMEDUPLICATE = "InvalidParameterValue.InvalidApplicationNameDuplicate"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_INSTANCECREATEAPPLICATIONNOTSUPPORT = "UnsupportedOperation.InstanceCreateApplicationNotSupport"
func (c *Client) CreateApplicationWithContext(ctx context.Context, request *CreateApplicationRequest) (response *CreateApplicationResponse, err error) {
    if request == nil {
        request = NewCreateApplicationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "CreateApplication")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateApplication require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateApplicationResponse()
    err = c.Send(request, response)
    return
}

func NewCreateInferServiceByTemplateRequest() (request *CreateInferServiceByTemplateRequest) {
    request = &CreateInferServiceByTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "CreateInferServiceByTemplate")
    
    
    return
}

func NewCreateInferServiceByTemplateResponse() (response *CreateInferServiceByTemplateResponse) {
    response = &CreateInferServiceByTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateInferServiceByTemplate
// 本接口(CreateInferServiceByTemplate)用于根据模板创建服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_COMPUTESETCANNOTBENONE = "InvalidParameterValue.ComputeSetCannotBeNone"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDSECURITYTYPE = "InvalidParameterValue.InvalidSecurityType"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDISNONE = "InvalidParameterValue.InvalidSubnetIdIsNone"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDMALFORMED = "InvalidParameterValue.InvalidSubnetIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDVPCIDISNONE = "InvalidParameterValue.InvalidVpcIdIsNone"
//  INVALIDPARAMETERVALUE_REGIONNOTSUPPORTPUBLICCALLINFO = "InvalidParameterValue.RegionNotSupportPublicCallInfo"
//  INVALIDPARAMETERVALUE_SERVICENAMETOOLONG = "InvalidParameterValue.ServiceNameTooLong"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  OPERATIONDENIED_SERVICENOTSUPPORTUPDATECALLINFO = "OperationDenied.ServiceNotSupportUpdateCallInfo"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_ALLOWCREATEONESERVICEOFTEMPLATE = "UnauthorizedOperation.AllowCreateOneServiceOfTemplate"
func (c *Client) CreateInferServiceByTemplate(request *CreateInferServiceByTemplateRequest) (response *CreateInferServiceByTemplateResponse, err error) {
    return c.CreateInferServiceByTemplateWithContext(context.Background(), request)
}

// CreateInferServiceByTemplate
// 本接口(CreateInferServiceByTemplate)用于根据模板创建服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_COMPUTESETCANNOTBENONE = "InvalidParameterValue.ComputeSetCannotBeNone"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDSECURITYTYPE = "InvalidParameterValue.InvalidSecurityType"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDISNONE = "InvalidParameterValue.InvalidSubnetIdIsNone"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDMALFORMED = "InvalidParameterValue.InvalidSubnetIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDVPCIDISNONE = "InvalidParameterValue.InvalidVpcIdIsNone"
//  INVALIDPARAMETERVALUE_REGIONNOTSUPPORTPUBLICCALLINFO = "InvalidParameterValue.RegionNotSupportPublicCallInfo"
//  INVALIDPARAMETERVALUE_SERVICENAMETOOLONG = "InvalidParameterValue.ServiceNameTooLong"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  OPERATIONDENIED_SERVICENOTSUPPORTUPDATECALLINFO = "OperationDenied.ServiceNotSupportUpdateCallInfo"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_ALLOWCREATEONESERVICEOFTEMPLATE = "UnauthorizedOperation.AllowCreateOneServiceOfTemplate"
func (c *Client) CreateInferServiceByTemplateWithContext(ctx context.Context, request *CreateInferServiceByTemplateRequest) (response *CreateInferServiceByTemplateResponse, err error) {
    if request == nil {
        request = NewCreateInferServiceByTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "CreateInferServiceByTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateInferServiceByTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateInferServiceByTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewCreateMuskPromptRequest() (request *CreateMuskPromptRequest) {
    request = &CreateMuskPromptRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "CreateMuskPrompt")
    
    
    return
}

func NewCreateMuskPromptResponse() (response *CreateMuskPromptResponse) {
    response = &CreateMuskPromptResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateMuskPrompt
// 创建musk prompt 任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) CreateMuskPrompt(request *CreateMuskPromptRequest) (response *CreateMuskPromptResponse, err error) {
    return c.CreateMuskPromptWithContext(context.Background(), request)
}

// CreateMuskPrompt
// 创建musk prompt 任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) CreateMuskPromptWithContext(ctx context.Context, request *CreateMuskPromptRequest) (response *CreateMuskPromptResponse, err error) {
    if request == nil {
        request = NewCreateMuskPromptRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "CreateMuskPrompt")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateMuskPrompt require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateMuskPromptResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteServiceRequest() (request *DeleteServiceRequest) {
    request = &DeleteServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DeleteService")
    
    
    return
}

func NewDeleteServiceResponse() (response *DeleteServiceResponse) {
    response = &DeleteServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteService
// 本接口 (DeleteService) 用于删除一个指定配置的实例。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteService(request *DeleteServiceRequest) (response *DeleteServiceResponse, err error) {
    return c.DeleteServiceWithContext(context.Background(), request)
}

// DeleteService
// 本接口 (DeleteService) 用于删除一个指定配置的实例。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteServiceWithContext(ctx context.Context, request *DeleteServiceRequest) (response *DeleteServiceResponse, err error) {
    if request == nil {
        request = NewDeleteServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DeleteService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDeployInferServiceRequest() (request *DeployInferServiceRequest) {
    request = &DeployInferServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DeployInferService")
    
    
    return
}

func NewDeployInferServiceResponse() (response *DeployInferServiceResponse) {
    response = &DeployInferServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeployInferService
// 本接口(DeployInferService)用于部署推理服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDSECURITYTYPE = "InvalidParameterValue.InvalidSecurityType"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDISNONE = "InvalidParameterValue.InvalidSubnetIdIsNone"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDMALFORMED = "InvalidParameterValue.InvalidSubnetIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDVPCIDISNONE = "InvalidParameterValue.InvalidVpcIdIsNone"
//  INVALIDPARAMETERVALUE_REGIONNOTSUPPORTPUBLICCALLINFO = "InvalidParameterValue.RegionNotSupportPublicCallInfo"
//  INVALIDPARAMETERVALUE_SERVICENAMETOOLONG = "InvalidParameterValue.ServiceNameTooLong"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
func (c *Client) DeployInferService(request *DeployInferServiceRequest) (response *DeployInferServiceResponse, err error) {
    return c.DeployInferServiceWithContext(context.Background(), request)
}

// DeployInferService
// 本接口(DeployInferService)用于部署推理服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDSECURITYTYPE = "InvalidParameterValue.InvalidSecurityType"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDISNONE = "InvalidParameterValue.InvalidSubnetIdIsNone"
//  INVALIDPARAMETERVALUE_INVALIDSUBNETIDMALFORMED = "InvalidParameterValue.InvalidSubnetIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDVPCIDISNONE = "InvalidParameterValue.InvalidVpcIdIsNone"
//  INVALIDPARAMETERVALUE_REGIONNOTSUPPORTPUBLICCALLINFO = "InvalidParameterValue.RegionNotSupportPublicCallInfo"
//  INVALIDPARAMETERVALUE_SERVICENAMETOOLONG = "InvalidParameterValue.ServiceNameTooLong"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
func (c *Client) DeployInferServiceWithContext(ctx context.Context, request *DeployInferServiceRequest) (response *DeployInferServiceResponse, err error) {
    if request == nil {
        request = NewDeployInferServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DeployInferService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeployInferService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeployInferServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeApplicationsRequest() (request *DescribeApplicationsRequest) {
    request = &DescribeApplicationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeApplications")
    
    
    return
}

func NewDescribeApplicationsResponse() (response *DescribeApplicationsResponse) {
    response = &DescribeApplicationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeApplications
// 本接口（DescribeApplications）用于查询应用
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONTYPE = "InvalidParameterValue.InvalidApplicationType"
//  INVALIDPARAMETERVALUE_INVALIDORDER = "InvalidParameterValue.InvalidOrder"
//  INVALIDPARAMETERVALUE_INVALIDORDERFIELD = "InvalidParameterValue.InvalidOrderField"
//  INVALIDPARAMETERVALUE_INVALIDSCENEIDMALFORMED = "InvalidParameterValue.InvalidSceneIdMalformed"
func (c *Client) DescribeApplications(request *DescribeApplicationsRequest) (response *DescribeApplicationsResponse, err error) {
    return c.DescribeApplicationsWithContext(context.Background(), request)
}

// DescribeApplications
// 本接口（DescribeApplications）用于查询应用
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONTYPE = "InvalidParameterValue.InvalidApplicationType"
//  INVALIDPARAMETERVALUE_INVALIDORDER = "InvalidParameterValue.InvalidOrder"
//  INVALIDPARAMETERVALUE_INVALIDORDERFIELD = "InvalidParameterValue.InvalidOrderField"
//  INVALIDPARAMETERVALUE_INVALIDSCENEIDMALFORMED = "InvalidParameterValue.InvalidSceneIdMalformed"
func (c *Client) DescribeApplicationsWithContext(ctx context.Context, request *DescribeApplicationsRequest) (response *DescribeApplicationsResponse, err error) {
    if request == nil {
        request = NewDescribeApplicationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeApplications")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeApplications require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeApplicationsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeployTemplatesRequest() (request *DescribeDeployTemplatesRequest) {
    request = &DescribeDeployTemplatesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeDeployTemplates")
    
    
    return
}

func NewDescribeDeployTemplatesResponse() (response *DescribeDeployTemplatesResponse) {
    response = &DescribeDeployTemplatesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeployTemplates
// 本接口(DescribeDeployTemplates)用于查询模型支持的部署模板。传入 ServiceId 时按当前服务占用过滤重装候选模板。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDMODELIDMALFORMED = "InvalidParameterValue.InvalidModelIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeDeployTemplates(request *DescribeDeployTemplatesRequest) (response *DescribeDeployTemplatesResponse, err error) {
    return c.DescribeDeployTemplatesWithContext(context.Background(), request)
}

// DescribeDeployTemplates
// 本接口(DescribeDeployTemplates)用于查询模型支持的部署模板。传入 ServiceId 时按当前服务占用过滤重装候选模板。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDMODELIDMALFORMED = "InvalidParameterValue.InvalidModelIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeDeployTemplatesWithContext(ctx context.Context, request *DescribeDeployTemplatesRequest) (response *DescribeDeployTemplatesResponse, err error) {
    if request == nil {
        request = NewDescribeDeployTemplatesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeDeployTemplates")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeployTemplates require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeployTemplatesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceNetworkStatusRequest() (request *DescribeInstanceNetworkStatusRequest) {
    request = &DescribeInstanceNetworkStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeInstanceNetworkStatus")
    
    
    return
}

func NewDescribeInstanceNetworkStatusResponse() (response *DescribeInstanceNetworkStatusResponse) {
    response = &DescribeInstanceNetworkStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceNetworkStatus
// 本接口（DescribeInstanceNetworkStatus）用于查询实例的网络配置及消耗情况
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
func (c *Client) DescribeInstanceNetworkStatus(request *DescribeInstanceNetworkStatusRequest) (response *DescribeInstanceNetworkStatusResponse, err error) {
    return c.DescribeInstanceNetworkStatusWithContext(context.Background(), request)
}

// DescribeInstanceNetworkStatus
// 本接口（DescribeInstanceNetworkStatus）用于查询实例的网络配置及消耗情况
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
func (c *Client) DescribeInstanceNetworkStatusWithContext(ctx context.Context, request *DescribeInstanceNetworkStatusRequest) (response *DescribeInstanceNetworkStatusResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceNetworkStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeInstanceNetworkStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceNetworkStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceNetworkStatusResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstancesRequest() (request *DescribeInstancesRequest) {
    request = &DescribeInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeInstances")
    
    
    return
}

func NewDescribeInstancesResponse() (response *DescribeInstancesResponse) {
    response = &DescribeInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstances
// 本接口（DescribeInstances）用户查询实例
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  UNAUTHORIZEDOPERATION_INVALIDTOKEN = "UnauthorizedOperation.InvalidToken"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) DescribeInstances(request *DescribeInstancesRequest) (response *DescribeInstancesResponse, err error) {
    return c.DescribeInstancesWithContext(context.Background(), request)
}

// DescribeInstances
// 本接口（DescribeInstances）用户查询实例
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  UNAUTHORIZEDOPERATION_INVALIDTOKEN = "UnauthorizedOperation.InvalidToken"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) DescribeInstancesWithContext(ctx context.Context, request *DescribeInstancesRequest) (response *DescribeInstancesResponse, err error) {
    if request == nil {
        request = NewDescribeInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelsRequest() (request *DescribeModelsRequest) {
    request = &DescribeModelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeModels")
    
    
    return
}

func NewDescribeModelsResponse() (response *DescribeModelsResponse) {
    response = &DescribeModelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModels
// 本接口(DescribeModels)用于查询模型。传入 ServiceId 时按当前服务占用过滤重装候选模型。
//
// 可能返回的错误码:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDMODELIDMALFORMED = "InvalidParameterValue.InvalidModelIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeModels(request *DescribeModelsRequest) (response *DescribeModelsResponse, err error) {
    return c.DescribeModelsWithContext(context.Background(), request)
}

// DescribeModels
// 本接口(DescribeModels)用于查询模型。传入 ServiceId 时按当前服务占用过滤重装候选模型。
//
// 可能返回的错误码:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDMODELIDMALFORMED = "InvalidParameterValue.InvalidModelIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeModelsWithContext(ctx context.Context, request *DescribeModelsRequest) (response *DescribeModelsResponse, err error) {
    if request == nil {
        request = NewDescribeModelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeModels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModels require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMuskPromptsRequest() (request *DescribeMuskPromptsRequest) {
    request = &DescribeMuskPromptsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeMuskPrompts")
    
    
    return
}

func NewDescribeMuskPromptsResponse() (response *DescribeMuskPromptsResponse) {
    response = &DescribeMuskPromptsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMuskPrompts
// 获取prompt任务列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeMuskPrompts(request *DescribeMuskPromptsRequest) (response *DescribeMuskPromptsResponse, err error) {
    return c.DescribeMuskPromptsWithContext(context.Background(), request)
}

// DescribeMuskPrompts
// 获取prompt任务列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeMuskPromptsWithContext(ctx context.Context, request *DescribeMuskPromptsRequest) (response *DescribeMuskPromptsResponse, err error) {
    if request == nil {
        request = NewDescribeMuskPromptsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeMuskPrompts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMuskPrompts require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMuskPromptsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRegionsRequest() (request *DescribeRegionsRequest) {
    request = &DescribeRegionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeRegions")
    
    
    return
}

func NewDescribeRegionsResponse() (response *DescribeRegionsResponse) {
    response = &DescribeRegionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRegions
// 本接口（DescribeRegions）用于查询地域列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_REGIONINVALID = "InvalidParameterValue.RegionInvalid"
func (c *Client) DescribeRegions(request *DescribeRegionsRequest) (response *DescribeRegionsResponse, err error) {
    return c.DescribeRegionsWithContext(context.Background(), request)
}

// DescribeRegions
// 本接口（DescribeRegions）用于查询地域列表
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_REGIONINVALID = "InvalidParameterValue.RegionInvalid"
func (c *Client) DescribeRegionsWithContext(ctx context.Context, request *DescribeRegionsRequest) (response *DescribeRegionsResponse, err error) {
    if request == nil {
        request = NewDescribeRegionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeRegions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRegions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRegionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeScenesRequest() (request *DescribeScenesRequest) {
    request = &DescribeScenesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeScenes")
    
    
    return
}

func NewDescribeScenesResponse() (response *DescribeScenesResponse) {
    response = &DescribeScenesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeScenes
// 本接口（DescribeScenes）用于查询场景
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDSCENEIDMALFORMED = "InvalidParameterValue.InvalidSceneIdMalformed"
//  INVALIDPARAMETERVALUE_REGIONINVALID = "InvalidParameterValue.RegionInvalid"
func (c *Client) DescribeScenes(request *DescribeScenesRequest) (response *DescribeScenesResponse, err error) {
    return c.DescribeScenesWithContext(context.Background(), request)
}

// DescribeScenes
// 本接口（DescribeScenes）用于查询场景
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INVALIDSCENEIDMALFORMED = "InvalidParameterValue.InvalidSceneIdMalformed"
//  INVALIDPARAMETERVALUE_REGIONINVALID = "InvalidParameterValue.RegionInvalid"
func (c *Client) DescribeScenesWithContext(ctx context.Context, request *DescribeScenesRequest) (response *DescribeScenesResponse, err error) {
    if request == nil {
        request = NewDescribeScenesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeScenes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeScenes require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeScenesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeServiceLoginSettingsRequest() (request *DescribeServiceLoginSettingsRequest) {
    request = &DescribeServiceLoginSettingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeServiceLoginSettings")
    
    
    return
}

func NewDescribeServiceLoginSettingsResponse() (response *DescribeServiceLoginSettingsResponse) {
    response = &DescribeServiceLoginSettingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeServiceLoginSettings
// 本接口（DescribeServiceLoginSettings）用于查询服务登录配置
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
func (c *Client) DescribeServiceLoginSettings(request *DescribeServiceLoginSettingsRequest) (response *DescribeServiceLoginSettingsResponse, err error) {
    return c.DescribeServiceLoginSettingsWithContext(context.Background(), request)
}

// DescribeServiceLoginSettings
// 本接口（DescribeServiceLoginSettings）用于查询服务登录配置
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
func (c *Client) DescribeServiceLoginSettingsWithContext(ctx context.Context, request *DescribeServiceLoginSettingsRequest) (response *DescribeServiceLoginSettingsResponse, err error) {
    if request == nil {
        request = NewDescribeServiceLoginSettingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeServiceLoginSettings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeServiceLoginSettings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeServiceLoginSettingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeServicesRequest() (request *DescribeServicesRequest) {
    request = &DescribeServicesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeServices")
    
    
    return
}

func NewDescribeServicesResponse() (response *DescribeServicesResponse) {
    response = &DescribeServicesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeServices
// 本接口 (DescribeServices) 用于查询一个或多个服务
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeServices(request *DescribeServicesRequest) (response *DescribeServicesResponse, err error) {
    return c.DescribeServicesWithContext(context.Background(), request)
}

// DescribeServices
// 本接口 (DescribeServices) 用于查询一个或多个服务
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
func (c *Client) DescribeServicesWithContext(ctx context.Context, request *DescribeServicesRequest) (response *DescribeServicesResponse, err error) {
    if request == nil {
        request = NewDescribeServicesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeServices")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeServices require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeServicesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeServicesCallInfoRequest() (request *DescribeServicesCallInfoRequest) {
    request = &DescribeServicesCallInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "DescribeServicesCallInfo")
    
    
    return
}

func NewDescribeServicesCallInfoResponse() (response *DescribeServicesCallInfoResponse) {
    response = &DescribeServicesCallInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeServicesCallInfo
// 本接口 (DescribeServciesCallInfo) 用于查询服务调用信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  UNAUTHORIZEDOPERATION_USERNOTBOUNDEMBODIEDINTELLIGENCEACCOUNT = "UnauthorizedOperation.UserNotBoundEmbodiedIntelligenceAccount"
func (c *Client) DescribeServicesCallInfo(request *DescribeServicesCallInfoRequest) (response *DescribeServicesCallInfoResponse, err error) {
    return c.DescribeServicesCallInfoWithContext(context.Background(), request)
}

// DescribeServicesCallInfo
// 本接口 (DescribeServciesCallInfo) 用于查询服务调用信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  UNAUTHORIZEDOPERATION_USERNOTBOUNDEMBODIEDINTELLIGENCEACCOUNT = "UnauthorizedOperation.UserNotBoundEmbodiedIntelligenceAccount"
func (c *Client) DescribeServicesCallInfoWithContext(ctx context.Context, request *DescribeServicesCallInfoRequest) (response *DescribeServicesCallInfoResponse, err error) {
    if request == nil {
        request = NewDescribeServicesCallInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "DescribeServicesCallInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeServicesCallInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeServicesCallInfoResponse()
    err = c.Send(request, response)
    return
}

func NewGetServicePodLogsRequest() (request *GetServicePodLogsRequest) {
    request = &GetServicePodLogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "GetServicePodLogs")
    
    
    return
}

func NewGetServicePodLogsResponse() (response *GetServicePodLogsResponse) {
    response = &GetServicePodLogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetServicePodLogs
// 本接口(GetServicePodLogs)用于查询推理服务Pod日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_LIMITBYTESINVALID = "InvalidParameterValue.LimitBytesInvalid"
//  INVALIDPARAMETERVALUE_PODNAMEINVALID = "InvalidParameterValue.PodNameInvalid"
//  INVALIDPARAMETERVALUE_PODNOTFOUND = "InvalidParameterValue.PodNotFound"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TAILLINESINVALID = "InvalidParameterValue.TailLinesInvalid"
//  UNSUPPORTEDOPERATION_MULTIDEPLOYMENTNOTSUPPORTED = "UnsupportedOperation.MultiDeploymentNotSupported"
func (c *Client) GetServicePodLogs(request *GetServicePodLogsRequest) (response *GetServicePodLogsResponse, err error) {
    return c.GetServicePodLogsWithContext(context.Background(), request)
}

// GetServicePodLogs
// 本接口(GetServicePodLogs)用于查询推理服务Pod日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_LIMITBYTESINVALID = "InvalidParameterValue.LimitBytesInvalid"
//  INVALIDPARAMETERVALUE_PODNAMEINVALID = "InvalidParameterValue.PodNameInvalid"
//  INVALIDPARAMETERVALUE_PODNOTFOUND = "InvalidParameterValue.PodNotFound"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TAILLINESINVALID = "InvalidParameterValue.TailLinesInvalid"
//  UNSUPPORTEDOPERATION_MULTIDEPLOYMENTNOTSUPPORTED = "UnsupportedOperation.MultiDeploymentNotSupported"
func (c *Client) GetServicePodLogsWithContext(ctx context.Context, request *GetServicePodLogsRequest) (response *GetServicePodLogsResponse, err error) {
    if request == nil {
        request = NewGetServicePodLogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "GetServicePodLogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetServicePodLogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetServicePodLogsResponse()
    err = c.Send(request, response)
    return
}

func NewInquirePriceDeleteServiceRequest() (request *InquirePriceDeleteServiceRequest) {
    request = &InquirePriceDeleteServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "InquirePriceDeleteService")
    
    
    return
}

func NewInquirePriceDeleteServiceResponse() (response *InquirePriceDeleteServiceResponse) {
    response = &InquirePriceDeleteServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// InquirePriceDeleteService
// 销毁包年包月推理服务-退款询价。POSTPAID服务不支持询价，返回UnsupportedOperation.NotSupportInquirePrice；PREPAID已隔离/欠费服务退款为0。
//
// 可能返回的错误码:
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  UNSUPPORTEDOPERATION_NOTSUPPORTINQUIREPRICE = "UnsupportedOperation.NotSupportInquirePrice"
func (c *Client) InquirePriceDeleteService(request *InquirePriceDeleteServiceRequest) (response *InquirePriceDeleteServiceResponse, err error) {
    return c.InquirePriceDeleteServiceWithContext(context.Background(), request)
}

// InquirePriceDeleteService
// 销毁包年包月推理服务-退款询价。POSTPAID服务不支持询价，返回UnsupportedOperation.NotSupportInquirePrice；PREPAID已隔离/欠费服务退款为0。
//
// 可能返回的错误码:
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  UNSUPPORTEDOPERATION_NOTSUPPORTINQUIREPRICE = "UnsupportedOperation.NotSupportInquirePrice"
func (c *Client) InquirePriceDeleteServiceWithContext(ctx context.Context, request *InquirePriceDeleteServiceRequest) (response *InquirePriceDeleteServiceResponse, err error) {
    if request == nil {
        request = NewInquirePriceDeleteServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "InquirePriceDeleteService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("InquirePriceDeleteService require credential")
    }

    request.SetContext(ctx)
    
    response = NewInquirePriceDeleteServiceResponse()
    err = c.Send(request, response)
    return
}

func NewInquirePriceRunInstancesRequest() (request *InquirePriceRunInstancesRequest) {
    request = &InquirePriceRunInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "InquirePriceRunInstances")
    
    
    return
}

func NewInquirePriceRunInstancesResponse() (response *InquirePriceRunInstancesResponse) {
    response = &InquirePriceRunInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// InquirePriceRunInstances
// 本接口 (InquirePriceRunInstances) 用于实例询价。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_APPLICATIONIDNOTFOUND = "InvalidParameterValue.ApplicationIdNotFound"
//  INVALIDPARAMETERVALUE_BUNDLETYPENOTFOUND = "InvalidParameterValue.BundleTypeNotFound"
//  INVALIDPARAMETERVALUE_INSTANCENAMETOOLONG = "InvalidParameterValue.InstanceNameTooLong"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPEANDTIMEUNIT = "InvalidParameterValue.InvalidChargeTypeAndTimeUnit"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCECOUNT = "InvalidParameterValue.InvalidInstanceCount"
//  INVALIDPARAMETERVALUE_SECURITYGROUPNOTFOUND = "InvalidParameterValue.SecurityGroupNotFound"
//  INVALIDPARAMETERVALUE_SUBNETMUSTCOEXISTWITHVPC = "InvalidParameterValue.SubnetMustCoexistWithVpc"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_VPCNOTFOUND = "InvalidParameterValue.VpcNotFound"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDSTSOPERATION = "UnauthorizedOperation.UnauthorizedSTSOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) InquirePriceRunInstances(request *InquirePriceRunInstancesRequest) (response *InquirePriceRunInstancesResponse, err error) {
    return c.InquirePriceRunInstancesWithContext(context.Background(), request)
}

// InquirePriceRunInstances
// 本接口 (InquirePriceRunInstances) 用于实例询价。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_APPLICATIONIDNOTFOUND = "InvalidParameterValue.ApplicationIdNotFound"
//  INVALIDPARAMETERVALUE_BUNDLETYPENOTFOUND = "InvalidParameterValue.BundleTypeNotFound"
//  INVALIDPARAMETERVALUE_INSTANCENAMETOOLONG = "InvalidParameterValue.InstanceNameTooLong"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPEANDTIMEUNIT = "InvalidParameterValue.InvalidChargeTypeAndTimeUnit"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCECOUNT = "InvalidParameterValue.InvalidInstanceCount"
//  INVALIDPARAMETERVALUE_SECURITYGROUPNOTFOUND = "InvalidParameterValue.SecurityGroupNotFound"
//  INVALIDPARAMETERVALUE_SUBNETMUSTCOEXISTWITHVPC = "InvalidParameterValue.SubnetMustCoexistWithVpc"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_VPCNOTFOUND = "InvalidParameterValue.VpcNotFound"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDSTSOPERATION = "UnauthorizedOperation.UnauthorizedSTSOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) InquirePriceRunInstancesWithContext(ctx context.Context, request *InquirePriceRunInstancesRequest) (response *InquirePriceRunInstancesResponse, err error) {
    if request == nil {
        request = NewInquirePriceRunInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "InquirePriceRunInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("InquirePriceRunInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewInquirePriceRunInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewInquirePriceUpdateServiceConfigsRequest() (request *InquirePriceUpdateServiceConfigsRequest) {
    request = &InquirePriceUpdateServiceConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "InquirePriceUpdateServiceConfigs")
    
    
    return
}

func NewInquirePriceUpdateServiceConfigsResponse() (response *InquirePriceUpdateServiceConfigsResponse) {
    response = &InquirePriceUpdateServiceConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// InquirePriceUpdateServiceConfigs
// 本接口(InquirePriceUpdateServiceConfigs)用于更新服务配置询价
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TARGETREPLICASMUSTDIFFERFROMRUNNINGREPLICAS = "InvalidParameterValue.TargetReplicasMustDifferFromRunningReplicas"
//  OPERATIONDENIED_SERVICEOPERATIONINPROGRESS = "OperationDenied.ServiceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNSUPPORTEDOPERATION_NOTSUPPORTTOINQUIRYPRICE = "UnsupportedOperation.NotSupportToInquiryPrice"
func (c *Client) InquirePriceUpdateServiceConfigs(request *InquirePriceUpdateServiceConfigsRequest) (response *InquirePriceUpdateServiceConfigsResponse, err error) {
    return c.InquirePriceUpdateServiceConfigsWithContext(context.Background(), request)
}

// InquirePriceUpdateServiceConfigs
// 本接口(InquirePriceUpdateServiceConfigs)用于更新服务配置询价
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TARGETREPLICASMUSTDIFFERFROMRUNNINGREPLICAS = "InvalidParameterValue.TargetReplicasMustDifferFromRunningReplicas"
//  OPERATIONDENIED_SERVICEOPERATIONINPROGRESS = "OperationDenied.ServiceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNSUPPORTEDOPERATION_NOTSUPPORTTOINQUIRYPRICE = "UnsupportedOperation.NotSupportToInquiryPrice"
func (c *Client) InquirePriceUpdateServiceConfigsWithContext(ctx context.Context, request *InquirePriceUpdateServiceConfigsRequest) (response *InquirePriceUpdateServiceConfigsResponse, err error) {
    if request == nil {
        request = NewInquirePriceUpdateServiceConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "InquirePriceUpdateServiceConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("InquirePriceUpdateServiceConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewInquirePriceUpdateServiceConfigsResponse()
    err = c.Send(request, response)
    return
}

func NewRenewInferServiceRequest() (request *RenewInferServiceRequest) {
    request = &RenewInferServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "RenewInferService")
    
    
    return
}

func NewRenewInferServiceResponse() (response *RenewInferServiceResponse) {
    response = &RenewInferServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RenewInferService
// 续费包年包月推理服务(PREPAID 专用)。POSTPAID 服务调用返回 PostpaidByHourNotSupportRenew。
//
// 可能返回的错误码:
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_POSTPAIDBYHOURNOTSUPPORTRENEW = "UnsupportedOperation.PostpaidByHourNotSupportRenew"
func (c *Client) RenewInferService(request *RenewInferServiceRequest) (response *RenewInferServiceResponse, err error) {
    return c.RenewInferServiceWithContext(context.Background(), request)
}

// RenewInferService
// 续费包年包月推理服务(PREPAID 专用)。POSTPAID 服务调用返回 PostpaidByHourNotSupportRenew。
//
// 可能返回的错误码:
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_POSTPAIDBYHOURNOTSUPPORTRENEW = "UnsupportedOperation.PostpaidByHourNotSupportRenew"
func (c *Client) RenewInferServiceWithContext(ctx context.Context, request *RenewInferServiceRequest) (response *RenewInferServiceResponse, err error) {
    if request == nil {
        request = NewRenewInferServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "RenewInferService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RenewInferService require credential")
    }

    request.SetContext(ctx)
    
    response = NewRenewInferServiceResponse()
    err = c.Send(request, response)
    return
}

func NewResetInstancesPasswordRequest() (request *ResetInstancesPasswordRequest) {
    request = &ResetInstancesPasswordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "ResetInstancesPassword")
    
    
    return
}

func NewResetInstancesPasswordResponse() (response *ResetInstancesPasswordResponse) {
    response = &ResetInstancesPasswordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ResetInstancesPassword
// 本接口 (ResetInstancesPassword) 用于重置实例的用户密码。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDPASSWORD = "InvalidParameterValue.InvalidPassword"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
func (c *Client) ResetInstancesPassword(request *ResetInstancesPasswordRequest) (response *ResetInstancesPasswordResponse, err error) {
    return c.ResetInstancesPasswordWithContext(context.Background(), request)
}

// ResetInstancesPassword
// 本接口 (ResetInstancesPassword) 用于重置实例的用户密码。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDPASSWORD = "InvalidParameterValue.InvalidPassword"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
func (c *Client) ResetInstancesPasswordWithContext(ctx context.Context, request *ResetInstancesPasswordRequest) (response *ResetInstancesPasswordResponse, err error) {
    if request == nil {
        request = NewResetInstancesPasswordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "ResetInstancesPassword")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ResetInstancesPassword require credential")
    }

    request.SetContext(ctx)
    
    response = NewResetInstancesPasswordResponse()
    err = c.Send(request, response)
    return
}

func NewResizeInstanceDiskRequest() (request *ResizeInstanceDiskRequest) {
    request = &ResizeInstanceDiskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "ResizeInstanceDisk")
    
    
    return
}

func NewResizeInstanceDiskResponse() (response *ResizeInstanceDiskResponse) {
    response = &ResizeInstanceDiskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ResizeInstanceDisk
// 本接口（ResizeInstanceDisk）用于对指定HAI实例进行扩容云硬盘操作。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DISKSIZEMUSTLARGETHANCURRENTDISKSIZE = "InvalidParameterValue.DiskSizeMustLargeThanCurrentDiskSize"
//  INVALIDPARAMETERVALUE_DISKSIZEREACHLIMIT = "InvalidParameterValue.DiskSizeReachLimit"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
func (c *Client) ResizeInstanceDisk(request *ResizeInstanceDiskRequest) (response *ResizeInstanceDiskResponse, err error) {
    return c.ResizeInstanceDiskWithContext(context.Background(), request)
}

// ResizeInstanceDisk
// 本接口（ResizeInstanceDisk）用于对指定HAI实例进行扩容云硬盘操作。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DISKSIZEMUSTLARGETHANCURRENTDISKSIZE = "InvalidParameterValue.DiskSizeMustLargeThanCurrentDiskSize"
//  INVALIDPARAMETERVALUE_DISKSIZEREACHLIMIT = "InvalidParameterValue.DiskSizeReachLimit"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
func (c *Client) ResizeInstanceDiskWithContext(ctx context.Context, request *ResizeInstanceDiskRequest) (response *ResizeInstanceDiskResponse, err error) {
    if request == nil {
        request = NewResizeInstanceDiskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "ResizeInstanceDisk")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ResizeInstanceDisk require credential")
    }

    request.SetContext(ctx)
    
    response = NewResizeInstanceDiskResponse()
    err = c.Send(request, response)
    return
}

func NewRunInstancesRequest() (request *RunInstancesRequest) {
    request = &RunInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "RunInstances")
    
    
    return
}

func NewRunInstancesResponse() (response *RunInstancesResponse) {
    response = &RunInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RunInstances
// 本接口 (RunInstances) 用于创建一个或多个指定配置的实例。
//
// 可能返回的错误码:
//  FAILEDOPERATION_ARREARSACCOUNTCANNOTRUNINSTANCES = "FailedOperation.ArrearsAccountCannotRunInstances"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_APPLICATIONIDNOTFOUND = "InvalidParameterValue.ApplicationIdNotFound"
//  INVALIDPARAMETERVALUE_BUNDLETYPENOTFOUND = "InvalidParameterValue.BundleTypeNotFound"
//  INVALIDPARAMETERVALUE_DISKSIZEMUSTLARGERTHANAPPLICATIONMINREQUIREDSIZE = "InvalidParameterValue.DiskSizeMustLargerThanApplicationMinRequiredSize"
//  INVALIDPARAMETERVALUE_INSTANCENAMETOOLONG = "InvalidParameterValue.InstanceNameTooLong"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPEANDTIMEUNIT = "InvalidParameterValue.InvalidChargeTypeAndTimeUnit"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCECOUNT = "InvalidParameterValue.InvalidInstanceCount"
//  INVALIDPARAMETERVALUE_SECURITYGROUPNOTFOUND = "InvalidParameterValue.SecurityGroupNotFound"
//  INVALIDPARAMETERVALUE_SUBNETMUSTCOEXISTWITHVPC = "InvalidParameterValue.SubnetMustCoexistWithVpc"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_VPCNOTFOUND = "InvalidParameterValue.VpcNotFound"
//  LIMITEXCEEDED_SECURITYGROUPLIMITEXCEEDED = "LimitExceeded.SecurityGroupLimitExceeded"
//  LIMITEXCEEDED_VPCLIMITEXCEEDED = "LimitExceeded.VpcLimitExceeded"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_GETROLEERROR = "UnauthorizedOperation.GetRoleError"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDNETWORKUSER = "UnauthorizedOperation.UnauthorizedNetworkUser"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDSTSOPERATION = "UnauthorizedOperation.UnauthorizedSTSOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) RunInstances(request *RunInstancesRequest) (response *RunInstancesResponse, err error) {
    return c.RunInstancesWithContext(context.Background(), request)
}

// RunInstances
// 本接口 (RunInstances) 用于创建一个或多个指定配置的实例。
//
// 可能返回的错误码:
//  FAILEDOPERATION_ARREARSACCOUNTCANNOTRUNINSTANCES = "FailedOperation.ArrearsAccountCannotRunInstances"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_TRADEERROR = "InternalError.TradeError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_APPLICATIONIDNOTFOUND = "InvalidParameterValue.ApplicationIdNotFound"
//  INVALIDPARAMETERVALUE_BUNDLETYPENOTFOUND = "InvalidParameterValue.BundleTypeNotFound"
//  INVALIDPARAMETERVALUE_DISKSIZEMUSTLARGERTHANAPPLICATIONMINREQUIREDSIZE = "InvalidParameterValue.DiskSizeMustLargerThanApplicationMinRequiredSize"
//  INVALIDPARAMETERVALUE_INSTANCENAMETOOLONG = "InvalidParameterValue.InstanceNameTooLong"
//  INVALIDPARAMETERVALUE_INVALIDAPPLICATIONIDMALFORMED = "InvalidParameterValue.InvalidApplicationIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPEANDTIMEUNIT = "InvalidParameterValue.InvalidChargeTypeAndTimeUnit"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCECOUNT = "InvalidParameterValue.InvalidInstanceCount"
//  INVALIDPARAMETERVALUE_SECURITYGROUPNOTFOUND = "InvalidParameterValue.SecurityGroupNotFound"
//  INVALIDPARAMETERVALUE_SUBNETMUSTCOEXISTWITHVPC = "InvalidParameterValue.SubnetMustCoexistWithVpc"
//  INVALIDPARAMETERVALUE_SUBNETNOTFOUND = "InvalidParameterValue.SubnetNotFound"
//  INVALIDPARAMETERVALUE_VPCNOTFOUND = "InvalidParameterValue.VpcNotFound"
//  LIMITEXCEEDED_SECURITYGROUPLIMITEXCEEDED = "LimitExceeded.SecurityGroupLimitExceeded"
//  LIMITEXCEEDED_VPCLIMITEXCEEDED = "LimitExceeded.VpcLimitExceeded"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNAUTHORIZEDOPERATION_GETROLEERROR = "UnauthorizedOperation.GetRoleError"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDNETWORKUSER = "UnauthorizedOperation.UnauthorizedNetworkUser"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDSTSOPERATION = "UnauthorizedOperation.UnauthorizedSTSOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDUSER = "UnauthorizedOperation.UnauthorizedUser"
func (c *Client) RunInstancesWithContext(ctx context.Context, request *RunInstancesRequest) (response *RunInstancesResponse, err error) {
    if request == nil {
        request = NewRunInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "RunInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RunInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewRunInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewStartInstanceRequest() (request *StartInstanceRequest) {
    request = &StartInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "StartInstance")
    
    
    return
}

func NewStartInstanceResponse() (response *StartInstanceResponse) {
    response = &StartInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StartInstance
// 本接口 (StartInstance) 用于主动启动实例。
//
// ‘运行中’、‘预付费’的实例不支持启动实例
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATEINSTANCEREPEATEDLY = "FailedOperation.OperateInstanceRepeatedly"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNSUPPORTEDOPERATION_INSTANCESTATEARREARS = "UnsupportedOperation.InstanceStateArrears"
//  UNSUPPORTEDOPERATION_INSTANCESTATELAUNCHFAILED = "UnsupportedOperation.InstanceStateLaunchFailed"
//  UNSUPPORTEDOPERATION_INSTANCESTATEPENDING = "UnsupportedOperation.InstanceStatePending"
//  UNSUPPORTEDOPERATION_INSTANCESTATERUNNING = "UnsupportedOperation.InstanceStateRunning"
//  UNSUPPORTEDOPERATION_INSTANCESTATETERMINATED = "UnsupportedOperation.InstanceStateTerminated"
func (c *Client) StartInstance(request *StartInstanceRequest) (response *StartInstanceResponse, err error) {
    return c.StartInstanceWithContext(context.Background(), request)
}

// StartInstance
// 本接口 (StartInstance) 用于主动启动实例。
//
// ‘运行中’、‘预付费’的实例不支持启动实例
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATEINSTANCEREPEATEDLY = "FailedOperation.OperateInstanceRepeatedly"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
//  UNSUPPORTEDOPERATION_INSTANCESTATEARREARS = "UnsupportedOperation.InstanceStateArrears"
//  UNSUPPORTEDOPERATION_INSTANCESTATELAUNCHFAILED = "UnsupportedOperation.InstanceStateLaunchFailed"
//  UNSUPPORTEDOPERATION_INSTANCESTATEPENDING = "UnsupportedOperation.InstanceStatePending"
//  UNSUPPORTEDOPERATION_INSTANCESTATERUNNING = "UnsupportedOperation.InstanceStateRunning"
//  UNSUPPORTEDOPERATION_INSTANCESTATETERMINATED = "UnsupportedOperation.InstanceStateTerminated"
func (c *Client) StartInstanceWithContext(ctx context.Context, request *StartInstanceRequest) (response *StartInstanceResponse, err error) {
    if request == nil {
        request = NewStartInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "StartInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StartInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewStartInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewStopInstanceRequest() (request *StopInstanceRequest) {
    request = &StopInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "StopInstance")
    
    
    return
}

func NewStopInstanceResponse() (response *StopInstanceResponse) {
    response = &StopInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopInstance
// 本接口 (StopInstance) 用于主动关闭实例。
//
// ‘已关机’、‘预付费’的实例不支持关机
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATEINSTANCEREPEATEDLY = "FailedOperation.OperateInstanceRepeatedly"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_INSTANCESTATEARREARS = "UnsupportedOperation.InstanceStateArrears"
//  UNSUPPORTEDOPERATION_INSTANCESTATELAUNCHFAILED = "UnsupportedOperation.InstanceStateLaunchFailed"
//  UNSUPPORTEDOPERATION_INSTANCESTATEPENDING = "UnsupportedOperation.InstanceStatePending"
//  UNSUPPORTEDOPERATION_INSTANCESTATESTOPPEDNOCHARGE = "UnsupportedOperation.InstanceStateStoppedNoCharge"
//  UNSUPPORTEDOPERATION_INSTANCESTATETERMINATED = "UnsupportedOperation.InstanceStateTerminated"
func (c *Client) StopInstance(request *StopInstanceRequest) (response *StopInstanceResponse, err error) {
    return c.StopInstanceWithContext(context.Background(), request)
}

// StopInstance
// 本接口 (StopInstance) 用于主动关闭实例。
//
// ‘已关机’、‘预付费’的实例不支持关机
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATEINSTANCEREPEATEDLY = "FailedOperation.OperateInstanceRepeatedly"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_INSTANCESTATEARREARS = "UnsupportedOperation.InstanceStateArrears"
//  UNSUPPORTEDOPERATION_INSTANCESTATELAUNCHFAILED = "UnsupportedOperation.InstanceStateLaunchFailed"
//  UNSUPPORTEDOPERATION_INSTANCESTATEPENDING = "UnsupportedOperation.InstanceStatePending"
//  UNSUPPORTEDOPERATION_INSTANCESTATESTOPPEDNOCHARGE = "UnsupportedOperation.InstanceStateStoppedNoCharge"
//  UNSUPPORTEDOPERATION_INSTANCESTATETERMINATED = "UnsupportedOperation.InstanceStateTerminated"
func (c *Client) StopInstanceWithContext(ctx context.Context, request *StopInstanceRequest) (response *StopInstanceResponse, err error) {
    if request == nil {
        request = NewStopInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "StopInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewTerminateInstancesRequest() (request *TerminateInstancesRequest) {
    request = &TerminateInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "TerminateInstances")
    
    
    return
}

func NewTerminateInstancesResponse() (response *TerminateInstancesResponse) {
    response = &TerminateInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// TerminateInstances
// 本接口 (TerminateInstances) 用于主动退还实例。
//
// 可能返回的错误码:
//  FAILEDOPERATION_CANNOTRETURN = "FailedOperation.CannotReturn"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_CANNOTTERMINATEEXPIREDANDNOTEXPIREDINSTANCES = "UnsupportedOperation.CannotTerminateExpiredAndNotExpiredInstances"
//  UNSUPPORTEDOPERATION_NOTSUPPORTTERMINATEPREPAIDANDPOSTPAID = "UnsupportedOperation.NotSupportTerminatePrePaidAndPostPaid"
func (c *Client) TerminateInstances(request *TerminateInstancesRequest) (response *TerminateInstancesResponse, err error) {
    return c.TerminateInstancesWithContext(context.Background(), request)
}

// TerminateInstances
// 本接口 (TerminateInstances) 用于主动退还实例。
//
// 可能返回的错误码:
//  FAILEDOPERATION_CANNOTRETURN = "FailedOperation.CannotReturn"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_DUPLICATED = "InvalidParameterValue.Duplicated"
//  INVALIDPARAMETERVALUE_INSTANCEIDNOTFOUND = "InvalidParameterValue.InstanceIdNotFound"
//  INVALIDPARAMETERVALUE_INVALIDCHARGETYPE = "InvalidParameterValue.InvalidChargeType"
//  INVALIDPARAMETERVALUE_INVALIDINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidInstanceIdMalformed"
//  OPERATIONDENIED_INSTANCEOPERATIONINPROGRESS = "OperationDenied.InstanceOperationInProgress"
//  UNSUPPORTEDOPERATION_CANNOTTERMINATEEXPIREDANDNOTEXPIREDINSTANCES = "UnsupportedOperation.CannotTerminateExpiredAndNotExpiredInstances"
//  UNSUPPORTEDOPERATION_NOTSUPPORTTERMINATEPREPAIDANDPOSTPAID = "UnsupportedOperation.NotSupportTerminatePrePaidAndPostPaid"
func (c *Client) TerminateInstancesWithContext(ctx context.Context, request *TerminateInstancesRequest) (response *TerminateInstancesResponse, err error) {
    if request == nil {
        request = NewTerminateInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "TerminateInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("TerminateInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewTerminateInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateInferServiceRenewFlagRequest() (request *UpdateInferServiceRenewFlagRequest) {
    request = &UpdateInferServiceRenewFlagRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "UpdateInferServiceRenewFlag")
    
    
    return
}

func NewUpdateInferServiceRenewFlagResponse() (response *UpdateInferServiceRenewFlagResponse) {
    response = &UpdateInferServiceRenewFlagResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateInferServiceRenewFlag
// 修改包年包月推理服务自动续费开关。POSTPAID 服务返回 ServiceNotPrepaid。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_PREPAIDBYDAYNOTSUPPORTAUTORENEW = "UnsupportedOperation.PrepaidByDayNotSupportAutoRenew"
//  UNSUPPORTEDOPERATION_SERVICENOTPREPAID = "UnsupportedOperation.ServiceNotPrepaid"
func (c *Client) UpdateInferServiceRenewFlag(request *UpdateInferServiceRenewFlagRequest) (response *UpdateInferServiceRenewFlagResponse, err error) {
    return c.UpdateInferServiceRenewFlagWithContext(context.Background(), request)
}

// UpdateInferServiceRenewFlag
// 修改包年包月推理服务自动续费开关。POSTPAID 服务返回 ServiceNotPrepaid。
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE_INVALIDCLUSTERIDMALFORMED = "InvalidParameterValue.InvalidClusterIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDTEMPLATEIDMALFORMED = "InvalidParameterValue.InvalidTemplateIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TEMPLATEIDNOTFOUND = "InvalidParameterValue.TemplateIdNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_PREPAIDBYDAYNOTSUPPORTAUTORENEW = "UnsupportedOperation.PrepaidByDayNotSupportAutoRenew"
//  UNSUPPORTEDOPERATION_SERVICENOTPREPAID = "UnsupportedOperation.ServiceNotPrepaid"
func (c *Client) UpdateInferServiceRenewFlagWithContext(ctx context.Context, request *UpdateInferServiceRenewFlagRequest) (response *UpdateInferServiceRenewFlagResponse, err error) {
    if request == nil {
        request = NewUpdateInferServiceRenewFlagRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "UpdateInferServiceRenewFlag")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateInferServiceRenewFlag require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateInferServiceRenewFlagResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateServiceConfigsRequest() (request *UpdateServiceConfigsRequest) {
    request = &UpdateServiceConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("hai", APIVersion, "UpdateServiceConfigs")
    
    
    return
}

func NewUpdateServiceConfigsResponse() (response *UpdateServiceConfigsResponse) {
    response = &UpdateServiceConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateServiceConfigs
// 本接口(UpdateServiceConfigs)用于更新服务配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION_AUTOSCALEMANUALCONFLICT = "FailedOperation.AutoscaleManualConflict"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TARGETREPLICASMUSTDIFFERFROMRUNNINGREPLICAS = "InvalidParameterValue.TargetReplicasMustDifferFromRunningReplicas"
//  OPERATIONDENIED_SERVICEOPERATIONINPROGRESS = "OperationDenied.ServiceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
func (c *Client) UpdateServiceConfigs(request *UpdateServiceConfigsRequest) (response *UpdateServiceConfigsResponse, err error) {
    return c.UpdateServiceConfigsWithContext(context.Background(), request)
}

// UpdateServiceConfigs
// 本接口(UpdateServiceConfigs)用于更新服务配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION_AUTOSCALEMANUALCONFLICT = "FailedOperation.AutoscaleManualConflict"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETERVALUE_INVALIDSERVICEIDMALFORMED = "InvalidParameterValue.InvalidServiceIdMalformed"
//  INVALIDPARAMETERVALUE_SERVICEIDNOTFOUND = "InvalidParameterValue.ServiceIdNotFound"
//  INVALIDPARAMETERVALUE_TARGETREPLICASMUSTDIFFERFROMRUNNINGREPLICAS = "InvalidParameterValue.TargetReplicasMustDifferFromRunningReplicas"
//  OPERATIONDENIED_SERVICEOPERATIONINPROGRESS = "OperationDenied.ServiceOperationInProgress"
//  RESOURCEINSUFFICIENT_BUNDLEINVENTORYSHORTAGE = "ResourceInsufficient.BundleInventoryShortage"
func (c *Client) UpdateServiceConfigsWithContext(ctx context.Context, request *UpdateServiceConfigsRequest) (response *UpdateServiceConfigsResponse, err error) {
    if request == nil {
        request = NewUpdateServiceConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "hai", APIVersion, "UpdateServiceConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateServiceConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateServiceConfigsResponse()
    err = c.Send(request, response)
    return
}
