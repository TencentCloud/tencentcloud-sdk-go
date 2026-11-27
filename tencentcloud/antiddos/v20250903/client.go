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

package v20250903

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2025-09-03"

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


func NewCreateProtectionRequest() (request *CreateProtectionRequest) {
    request = &CreateProtectionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "CreateProtection")
    
    
    return
}

func NewCreateProtectionResponse() (response *CreateProtectionResponse) {
    response = &CreateProtectionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateProtection
// <p>创建 DDoS 高防服务防护实例。</p>
//
// <p>防护实例是高防服务下承载防护策略与防护资源的基本单元。创建后，您可以在实例中配置防护策略，并绑定需要防护的云资源。</p>
//
// <p><strong>前提条件：</strong>当前腾讯云主账号已订阅 DDoS 高防套餐，具体操作请参见 <a href="https://cloud.tencent.com/document/product/297/137989">购买指引</a>。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) CreateProtection(request *CreateProtectionRequest) (response *CreateProtectionResponse, err error) {
    return c.CreateProtectionWithContext(context.Background(), request)
}

// CreateProtection
// <p>创建 DDoS 高防服务防护实例。</p>
//
// <p>防护实例是高防服务下承载防护策略与防护资源的基本单元。创建后，您可以在实例中配置防护策略，并绑定需要防护的云资源。</p>
//
// <p><strong>前提条件：</strong>当前腾讯云主账号已订阅 DDoS 高防套餐，具体操作请参见 <a href="https://cloud.tencent.com/document/product/297/137989">购买指引</a>。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) CreateProtectionWithContext(ctx context.Context, request *CreateProtectionRequest) (response *CreateProtectionResponse, err error) {
    if request == nil {
        request = NewCreateProtectionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "CreateProtection")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateProtection require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateProtectionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProtectionRequest() (request *DeleteProtectionRequest) {
    request = &DeleteProtectionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DeleteProtection")
    
    
    return
}

func NewDeleteProtectionResponse() (response *DeleteProtectionResponse) {
    response = &DeleteProtectionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProtection
// <p>删除防护实例。</p>
//
// <p>删除后，该实例及其绑定的防护策略将不再生效。请确保实例中没有正在使用的防护资源，或已提前将防护资源换绑至其他实例。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteProtection(request *DeleteProtectionRequest) (response *DeleteProtectionResponse, err error) {
    return c.DeleteProtectionWithContext(context.Background(), request)
}

// DeleteProtection
// <p>删除防护实例。</p>
//
// <p>删除后，该实例及其绑定的防护策略将不再生效。请确保实例中没有正在使用的防护资源，或已提前将防护资源换绑至其他实例。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteProtectionWithContext(ctx context.Context, request *DeleteProtectionRequest) (response *DeleteProtectionResponse, err error) {
    if request == nil {
        request = NewDeleteProtectionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DeleteProtection")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProtection require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProtectionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDDoSBlockRecordsRequest() (request *DescribeDDoSBlockRecordsRequest) {
    request = &DescribeDDoSBlockRecordsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DescribeDDoSBlockRecords")
    
    
    return
}

func NewDescribeDDoSBlockRecordsResponse() (response *DescribeDDoSBlockRecordsResponse) {
    response = &DescribeDDoSBlockRecordsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDDoSBlockRecords
// 查询封堵解封记录和解封配额信息。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeDDoSBlockRecords(request *DescribeDDoSBlockRecordsRequest) (response *DescribeDDoSBlockRecordsResponse, err error) {
    return c.DescribeDDoSBlockRecordsWithContext(context.Background(), request)
}

// DescribeDDoSBlockRecords
// 查询封堵解封记录和解封配额信息。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeDDoSBlockRecordsWithContext(ctx context.Context, request *DescribeDDoSBlockRecordsRequest) (response *DescribeDDoSBlockRecordsResponse, err error) {
    if request == nil {
        request = NewDescribeDDoSBlockRecordsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DescribeDDoSBlockRecords")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDDoSBlockRecords require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDDoSBlockRecordsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDDoSProtectionPolicyRequest() (request *DescribeDDoSProtectionPolicyRequest) {
    request = &DescribeDDoSProtectionPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DescribeDDoSProtectionPolicy")
    
    
    return
}

func NewDescribeDDoSProtectionPolicyResponse() (response *DescribeDDoSProtectionPolicyResponse) {
    response = &DescribeDDoSProtectionPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDDoSProtectionPolicy
// <p>按防护实例 ID 查询该实例下的 L3/4 DDoS 防护策略详情。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeDDoSProtectionPolicy(request *DescribeDDoSProtectionPolicyRequest) (response *DescribeDDoSProtectionPolicyResponse, err error) {
    return c.DescribeDDoSProtectionPolicyWithContext(context.Background(), request)
}

// DescribeDDoSProtectionPolicy
// <p>按防护实例 ID 查询该实例下的 L3/4 DDoS 防护策略详情。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeDDoSProtectionPolicyWithContext(ctx context.Context, request *DescribeDDoSProtectionPolicyRequest) (response *DescribeDDoSProtectionPolicyResponse, err error) {
    if request == nil {
        request = NewDescribeDDoSProtectionPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DescribeDDoSProtectionPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDDoSProtectionPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDDoSProtectionPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProtectionResourcesRequest() (request *DescribeProtectionResourcesRequest) {
    request = &DescribeProtectionResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DescribeProtectionResources")
    
    
    return
}

func NewDescribeProtectionResourcesResponse() (response *DescribeProtectionResourcesResponse) {
    response = &DescribeProtectionResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProtectionResources
// <p>按防护实例 ID 查询该实例下绑定的防护资源，支持分页与按资源类型过滤。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeProtectionResources(request *DescribeProtectionResourcesRequest) (response *DescribeProtectionResourcesResponse, err error) {
    return c.DescribeProtectionResourcesWithContext(context.Background(), request)
}

// DescribeProtectionResources
// <p>按防护实例 ID 查询该实例下绑定的防护资源，支持分页与按资源类型过滤。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeProtectionResourcesWithContext(ctx context.Context, request *DescribeProtectionResourcesRequest) (response *DescribeProtectionResourcesResponse, err error) {
    if request == nil {
        request = NewDescribeProtectionResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DescribeProtectionResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProtectionResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProtectionResourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProtectionsRequest() (request *DescribeProtectionsRequest) {
    request = &DescribeProtectionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DescribeProtections")
    
    
    return
}

func NewDescribeProtectionsResponse() (response *DescribeProtectionsResponse) {
    response = &DescribeProtectionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProtections
// <p>按过滤条件查询当前账号下有权限访问的 DDoS 高防服务防护实例，支持分页返回。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeProtections(request *DescribeProtectionsRequest) (response *DescribeProtectionsResponse, err error) {
    return c.DescribeProtectionsWithContext(context.Background(), request)
}

// DescribeProtections
// <p>按过滤条件查询当前账号下有权限访问的 DDoS 高防服务防护实例，支持分页返回。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeProtectionsWithContext(ctx context.Context, request *DescribeProtectionsRequest) (response *DescribeProtectionsResponse, err error) {
    if request == nil {
        request = NewDescribeProtectionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DescribeProtections")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProtections require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProtectionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeResourceProtectionsRequest() (request *DescribeResourceProtectionsRequest) {
    request = &DescribeResourceProtectionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "DescribeResourceProtections")
    
    
    return
}

func NewDescribeResourceProtectionsResponse() (response *DescribeResourceProtectionsResponse) {
    response = &DescribeResourceProtectionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeResourceProtections
// <p>按资源六段式查询云资源当前绑定的 DDoS 高防服务防护实例。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeResourceProtections(request *DescribeResourceProtectionsRequest) (response *DescribeResourceProtectionsResponse, err error) {
    return c.DescribeResourceProtectionsWithContext(context.Background(), request)
}

// DescribeResourceProtections
// <p>按资源六段式查询云资源当前绑定的 DDoS 高防服务防护实例。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeResourceProtectionsWithContext(ctx context.Context, request *DescribeResourceProtectionsRequest) (response *DescribeResourceProtectionsResponse, err error) {
    if request == nil {
        request = NewDescribeResourceProtectionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "DescribeResourceProtections")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeResourceProtections require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeResourceProtectionsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDDoSProtectionPolicyRequest() (request *ModifyDDoSProtectionPolicyRequest) {
    request = &ModifyDDoSProtectionPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "ModifyDDoSProtectionPolicy")
    
    
    return
}

func NewModifyDDoSProtectionPolicyResponse() (response *ModifyDDoSProtectionPolicyResponse) {
    response = &ModifyDDoSProtectionPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDDoSProtectionPolicy
// <p>按防护实例 ID 修改该实例下的 L3/4 DDoS 防护策略。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyDDoSProtectionPolicy(request *ModifyDDoSProtectionPolicyRequest) (response *ModifyDDoSProtectionPolicyResponse, err error) {
    return c.ModifyDDoSProtectionPolicyWithContext(context.Background(), request)
}

// ModifyDDoSProtectionPolicy
// <p>按防护实例 ID 修改该实例下的 L3/4 DDoS 防护策略。</p>
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) ModifyDDoSProtectionPolicyWithContext(ctx context.Context, request *ModifyDDoSProtectionPolicyRequest) (response *ModifyDDoSProtectionPolicyResponse, err error) {
    if request == nil {
        request = NewModifyDDoSProtectionPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "ModifyDDoSProtectionPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDDoSProtectionPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDDoSProtectionPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProtectionRequest() (request *ModifyProtectionRequest) {
    request = &ModifyProtectionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "ModifyProtection")
    
    
    return
}

func NewModifyProtectionResponse() (response *ModifyProtectionResponse) {
    response = &ModifyProtectionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProtection
// 修改防护实例。支持修改防护实例的名称。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyProtection(request *ModifyProtectionRequest) (response *ModifyProtectionResponse, err error) {
    return c.ModifyProtectionWithContext(context.Background(), request)
}

// ModifyProtection
// 修改防护实例。支持修改防护实例的名称。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyProtectionWithContext(ctx context.Context, request *ModifyProtectionRequest) (response *ModifyProtectionResponse, err error) {
    if request == nil {
        request = NewModifyProtectionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "ModifyProtection")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProtection require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProtectionResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProtectionResourceRequest() (request *ModifyProtectionResourceRequest) {
    request = &ModifyProtectionResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "ModifyProtectionResource")
    
    
    return
}

func NewModifyProtectionResourceResponse() (response *ModifyProtectionResourceResponse) {
    response = &ModifyProtectionResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProtectionResource
// <p>修改防护实例的防护资源。</p>
//
// <p>向防护实例中添加、替换或移除防护对象（即绑定到该实例进行防护的云资源）。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_SECURITYLACKOFRESOURCES = "OperationDenied.SecurityLackOfResources"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyProtectionResource(request *ModifyProtectionResourceRequest) (response *ModifyProtectionResourceResponse, err error) {
    return c.ModifyProtectionResourceWithContext(context.Background(), request)
}

// ModifyProtectionResource
// <p>修改防护实例的防护资源。</p>
//
// <p>向防护实例中添加、替换或移除防护对象（即绑定到该实例进行防护的云资源）。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_SECURITYLACKOFRESOURCES = "OperationDenied.SecurityLackOfResources"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyProtectionResourceWithContext(ctx context.Context, request *ModifyProtectionResourceRequest) (response *ModifyProtectionResourceResponse, err error) {
    if request == nil {
        request = NewModifyProtectionResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "ModifyProtectionResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProtectionResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProtectionResourceResponse()
    err = c.Send(request, response)
    return
}

func NewUnblockResourcesRequest() (request *UnblockResourcesRequest) {
    request = &UnblockResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("antiddos", APIVersion, "UnblockResources")
    
    
    return
}

func NewUnblockResourcesResponse() (response *UnblockResourcesResponse) {
    response = &UnblockResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnblockResources
// 申请解封资源，可通过 DescribeDDoSBlockRecords 接口获取资源的封堵解封状态。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  LIMITEXCEEDED = "LimitExceeded"
func (c *Client) UnblockResources(request *UnblockResourcesRequest) (response *UnblockResourcesResponse, err error) {
    return c.UnblockResourcesWithContext(context.Background(), request)
}

// UnblockResources
// 申请解封资源，可通过 DescribeDDoSBlockRecords 接口获取资源的封堵解封状态。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  LIMITEXCEEDED = "LimitExceeded"
func (c *Client) UnblockResourcesWithContext(ctx context.Context, request *UnblockResourcesRequest) (response *UnblockResourcesResponse, err error) {
    if request == nil {
        request = NewUnblockResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "antiddos", APIVersion, "UnblockResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnblockResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnblockResourcesResponse()
    err = c.Send(request, response)
    return
}
