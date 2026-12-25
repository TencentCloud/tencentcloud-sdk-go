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

package v20180608

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2018-06-08"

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


func NewAddProviderRequest() (request *AddProviderRequest) {
    request = &AddProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "AddProvider")
    
    
    return
}

func NewAddProviderResponse() (response *AddProviderResponse) {
    response = &AddProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddProvider
// 添加身份认证源。在指定云开发环境下创建一个新的身份认证源，支持 OAuth 2.0、OIDC、SAML 2.0 等标准协议，以及自定义登录和邮箱登录等多种认证方式。
//
// 创建时需指定身份源协议类型（ProviderType）并配置对应的协议连接参数（Config）。若身份源 ID 已存在将返回错误。
//
// 限制：一个环境最大可允许加入20个认证源。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) AddProvider(request *AddProviderRequest) (response *AddProviderResponse, err error) {
    return c.AddProviderWithContext(context.Background(), request)
}

// AddProvider
// 添加身份认证源。在指定云开发环境下创建一个新的身份认证源，支持 OAuth 2.0、OIDC、SAML 2.0 等标准协议，以及自定义登录和邮箱登录等多种认证方式。
//
// 创建时需指定身份源协议类型（ProviderType）并配置对应的协议连接参数（Config）。若身份源 ID 已存在将返回错误。
//
// 限制：一个环境最大可允许加入20个认证源。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) AddProviderWithContext(ctx context.Context, request *AddProviderRequest) (response *AddProviderResponse, err error) {
    if request == nil {
        request = NewAddProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "AddProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddProviderResponse()
    err = c.Send(request, response)
    return
}

func NewAllocateEnvRequest() (request *AllocateEnvRequest) {
    request = &AllocateEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "AllocateEnv")
    
    
    return
}

func NewAllocateEnvResponse() (response *AllocateEnvResponse) {
    response = &AllocateEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AllocateEnv
// 从环境池里立即取出1个环境
//
// 可能返回的错误码:
//  FAILEDOPERATION_ALLOCATEIDRELEASED = "FailedOperation.AllocateIdReleased"
//  INVALIDPARAMETER_CUSTOMERNOTCONFIGURED = "InvalidParameter.CustomerNotConfigured"
//  INVALIDPARAMETER_MISSINGPARAMETER = "InvalidParameter.MissingParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINSUFFICIENT_ENVPOOLEMPTY = "ResourceInsufficient.EnvPoolEmpty"
func (c *Client) AllocateEnv(request *AllocateEnvRequest) (response *AllocateEnvResponse, err error) {
    return c.AllocateEnvWithContext(context.Background(), request)
}

// AllocateEnv
// 从环境池里立即取出1个环境
//
// 可能返回的错误码:
//  FAILEDOPERATION_ALLOCATEIDRELEASED = "FailedOperation.AllocateIdReleased"
//  INVALIDPARAMETER_CUSTOMERNOTCONFIGURED = "InvalidParameter.CustomerNotConfigured"
//  INVALIDPARAMETER_MISSINGPARAMETER = "InvalidParameter.MissingParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINSUFFICIENT_ENVPOOLEMPTY = "ResourceInsufficient.EnvPoolEmpty"
func (c *Client) AllocateEnvWithContext(ctx context.Context, request *AllocateEnvRequest) (response *AllocateEnvResponse, err error) {
    if request == nil {
        request = NewAllocateEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "AllocateEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AllocateEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewAllocateEnvResponse()
    err = c.Send(request, response)
    return
}

func NewAssumeRoleForAllocatedEnvRequest() (request *AssumeRoleForAllocatedEnvRequest) {
    request = &AssumeRoleForAllocatedEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "AssumeRoleForAllocatedEnv")
    
    
    return
}

func NewAssumeRoleForAllocatedEnvResponse() (response *AssumeRoleForAllocatedEnvResponse) {
    response = &AssumeRoleForAllocatedEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AssumeRoleForAllocatedEnv
// 白名单接口，申请Tcb角色临时凭证
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AssumeRoleForAllocatedEnv(request *AssumeRoleForAllocatedEnvRequest) (response *AssumeRoleForAllocatedEnvResponse, err error) {
    return c.AssumeRoleForAllocatedEnvWithContext(context.Background(), request)
}

// AssumeRoleForAllocatedEnv
// 白名单接口，申请Tcb角色临时凭证
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AssumeRoleForAllocatedEnvWithContext(ctx context.Context, request *AssumeRoleForAllocatedEnvRequest) (response *AssumeRoleForAllocatedEnvResponse, err error) {
    if request == nil {
        request = NewAssumeRoleForAllocatedEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "AssumeRoleForAllocatedEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AssumeRoleForAllocatedEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewAssumeRoleForAllocatedEnvResponse()
    err = c.Send(request, response)
    return
}

func NewBindClsRequest() (request *BindClsRequest) {
    request = &BindClsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "BindCls")
    
    
    return
}

func NewBindClsResponse() (response *BindClsResponse) {
    response = &BindClsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindCls
// 绑定自定义CLS日志主题
//
// 
//
// **绑定自定义 CLS 日志主题需调用腾讯云 CLS「[DescribeTopics](https://cloud.tencent.com/document/api/614/56454)」接口，按传入的 `Region` 拉取用户日志主题列表，仅筛选 `AssumerName` 为空的自有主题，并将其 `LogsetId`、`TopicId` 分别回填为绑定参数 `ClsLogsetId`、`ClsTopicId`（地域取请求参数 `Region` 作为 `ClsRegion`）。**
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  LIMITEXCEEDED_REQUEST = "LimitExceeded.Request"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BindCls(request *BindClsRequest) (response *BindClsResponse, err error) {
    return c.BindClsWithContext(context.Background(), request)
}

// BindCls
// 绑定自定义CLS日志主题
//
// 
//
// **绑定自定义 CLS 日志主题需调用腾讯云 CLS「[DescribeTopics](https://cloud.tencent.com/document/api/614/56454)」接口，按传入的 `Region` 拉取用户日志主题列表，仅筛选 `AssumerName` 为空的自有主题，并将其 `LogsetId`、`TopicId` 分别回填为绑定参数 `ClsLogsetId`、`ClsTopicId`（地域取请求参数 `Region` 作为 `ClsRegion`）。**
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  LIMITEXCEEDED_REQUEST = "LimitExceeded.Request"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BindClsWithContext(ctx context.Context, request *BindClsRequest) (response *BindClsResponse, err error) {
    if request == nil {
        request = NewBindClsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "BindCls")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindCls require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindClsResponse()
    err = c.Send(request, response)
    return
}

func NewBindStorageSourceRequest() (request *BindStorageSourceRequest) {
    request = &BindStorageSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "BindStorageSource")
    
    
    return
}

func NewBindStorageSourceResponse() (response *BindStorageSourceResponse) {
    response = &BindStorageSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindStorageSource
// 为云存储绑定外部云存储源。
//
// 将一个用户自有的 COS桶 作为外部存储源绑定到指定云开发环境的云存储。绑定后，该环境的云存储文件操作将指向此桶，通过 BasePath 路径前缀实现与其他环境的数据隔离。
//
// 每个环境仅允许绑定 1 个外部云存储源。
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) BindStorageSource(request *BindStorageSourceRequest) (response *BindStorageSourceResponse, err error) {
    return c.BindStorageSourceWithContext(context.Background(), request)
}

// BindStorageSource
// 为云存储绑定外部云存储源。
//
// 将一个用户自有的 COS桶 作为外部存储源绑定到指定云开发环境的云存储。绑定后，该环境的云存储文件操作将指向此桶，通过 BasePath 路径前缀实现与其他环境的数据隔离。
//
// 每个环境仅允许绑定 1 个外部云存储源。
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) BindStorageSourceWithContext(ctx context.Context, request *BindStorageSourceRequest) (response *BindStorageSourceResponse, err error) {
    if request == nil {
        request = NewBindStorageSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "BindStorageSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindStorageSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindStorageSourceResponse()
    err = c.Send(request, response)
    return
}

func NewCheckTcbServiceRequest() (request *CheckTcbServiceRequest) {
    request = &CheckTcbServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CheckTcbService")
    
    
    return
}

func NewCheckTcbServiceResponse() (response *CheckTcbServiceResponse) {
    response = &CheckTcbServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CheckTcbService
// 检查是否开通Tcb服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) CheckTcbService(request *CheckTcbServiceRequest) (response *CheckTcbServiceResponse, err error) {
    return c.CheckTcbServiceWithContext(context.Background(), request)
}

// CheckTcbService
// 检查是否开通Tcb服务
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) CheckTcbServiceWithContext(ctx context.Context, request *CheckTcbServiceRequest) (response *CheckTcbServiceResponse, err error) {
    if request == nil {
        request = NewCheckTcbServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CheckTcbService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CheckTcbService require credential")
    }

    request.SetContext(ctx)
    
    response = NewCheckTcbServiceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAIModelRequest() (request *CreateAIModelRequest) {
    request = &CreateAIModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateAIModel")
    
    
    return
}

func NewCreateAIModelResponse() (response *CreateAIModelResponse) {
    response = &CreateAIModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAIModel
// 创建 AI 模型配置分组。云开发标准版及以上套餐才可使用
//
// 
//
// 支持自定义类型（custom）：用户自行提供模型服务地址（baseUrl）和访问密钥，分组名可自由命名，适用于接入第三方或自建模型服务。
//
// 
//
// 注意：内置类型（builtin）分组由云开发平台统一创建和管理，不支持通过此接口创建。如需修改内置分组的模型列表或启用状态，请使用 [UpdateAIModel](https://cloud.tencent.com/document/product/876/131316) 接口。
//
// 
//
// 创建成功后，可通过 [DescribeAIModels](https://cloud.tencent.com/document/product/876/131318) 接口查询分组信息，并在云开发 AI+ 功能中使用所配置的模型。
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) CreateAIModel(request *CreateAIModelRequest) (response *CreateAIModelResponse, err error) {
    return c.CreateAIModelWithContext(context.Background(), request)
}

// CreateAIModel
// 创建 AI 模型配置分组。云开发标准版及以上套餐才可使用
//
// 
//
// 支持自定义类型（custom）：用户自行提供模型服务地址（baseUrl）和访问密钥，分组名可自由命名，适用于接入第三方或自建模型服务。
//
// 
//
// 注意：内置类型（builtin）分组由云开发平台统一创建和管理，不支持通过此接口创建。如需修改内置分组的模型列表或启用状态，请使用 [UpdateAIModel](https://cloud.tencent.com/document/product/876/131316) 接口。
//
// 
//
// 创建成功后，可通过 [DescribeAIModels](https://cloud.tencent.com/document/product/876/131318) 接口查询分组信息，并在云开发 AI+ 功能中使用所配置的模型。
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) CreateAIModelWithContext(ctx context.Context, request *CreateAIModelRequest) (response *CreateAIModelResponse, err error) {
    if request == nil {
        request = NewCreateAIModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateAIModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAIModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAIModelResponse()
    err = c.Send(request, response)
    return
}

func NewCreateApiKeyRequest() (request *CreateApiKeyRequest) {
    request = &CreateApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateApiKey")
    
    
    return
}

func NewCreateApiKeyResponse() (response *CreateApiKeyResponse) {
    response = &CreateApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateApiKey
// 创建云开发平台的API Key。在指定云开发环境下创建一个 API Key 访问凭证。支持两种类型：api_key（服务端管理员访问凭证，以管理员身份签发，可设置有效期，不设置有效期则永不过期，单个环境最多创建 5 个）和 publish_key（前端匿名访问凭证，固定有效期，每个环境仅保留一个）。创建成功后将返回 API Key 明文 Token，该值仅在创建时返回一次，请妥善保存。需要管理员权限。
//
// 权限范围与注意事项：
//
//  - api_key 是以"管理员身份"签发的访问凭证，持有该 Token 即拥有腾讯云云开发数据流（含数据库、云函数、云存储、托管等）资源的完整访问与操作权限。该凭证不区分子资源粒度，一旦泄露等同于环境管理员权限被泄露，请按"高敏感凭证"管理： 仅用于服务端调用、严禁下发到前端/客户端、严禁写入代码仓库或日志、定期轮换并回收闲置凭证。
//
//  - 在为子账号 / 协作者 / RAM 子用户授权该接口权限时，须先评估该子账号是否有资格获得该环境的管理员级数据流权限，能创建 api_key ≈ 能拥有环境管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateApiKey(request *CreateApiKeyRequest) (response *CreateApiKeyResponse, err error) {
    return c.CreateApiKeyWithContext(context.Background(), request)
}

// CreateApiKey
// 创建云开发平台的API Key。在指定云开发环境下创建一个 API Key 访问凭证。支持两种类型：api_key（服务端管理员访问凭证，以管理员身份签发，可设置有效期，不设置有效期则永不过期，单个环境最多创建 5 个）和 publish_key（前端匿名访问凭证，固定有效期，每个环境仅保留一个）。创建成功后将返回 API Key 明文 Token，该值仅在创建时返回一次，请妥善保存。需要管理员权限。
//
// 权限范围与注意事项：
//
//  - api_key 是以"管理员身份"签发的访问凭证，持有该 Token 即拥有腾讯云云开发数据流（含数据库、云函数、云存储、托管等）资源的完整访问与操作权限。该凭证不区分子资源粒度，一旦泄露等同于环境管理员权限被泄露，请按"高敏感凭证"管理： 仅用于服务端调用、严禁下发到前端/客户端、严禁写入代码仓库或日志、定期轮换并回收闲置凭证。
//
//  - 在为子账号 / 协作者 / RAM 子用户授权该接口权限时，须先评估该子账号是否有资格获得该环境的管理员级数据流权限，能创建 api_key ≈ 能拥有环境管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) CreateApiKeyWithContext(ctx context.Context, request *CreateApiKeyRequest) (response *CreateApiKeyResponse, err error) {
    if request == nil {
        request = NewCreateApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAuthDomainRequest() (request *CreateAuthDomainRequest) {
    request = &CreateAuthDomainRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateAuthDomain")
    
    
    return
}

func NewCreateAuthDomainResponse() (response *CreateAuthDomainResponse) {
    response = &CreateAuthDomainResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAuthDomain
// 增加安全域名。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [DescribeAuthDomains](https://cloud.tencent.com/document/product/876/42151) 获取当前已绑定生效的安全域名。
//
// 
//
// 注意⚠️
//
//   安全域名绑定成功之后，需要几分钟时间逐步生效。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateAuthDomain(request *CreateAuthDomainRequest) (response *CreateAuthDomainResponse, err error) {
    return c.CreateAuthDomainWithContext(context.Background(), request)
}

// CreateAuthDomain
// 增加安全域名。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [DescribeAuthDomains](https://cloud.tencent.com/document/product/876/42151) 获取当前已绑定生效的安全域名。
//
// 
//
// 注意⚠️
//
//   安全域名绑定成功之后，需要几分钟时间逐步生效。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateAuthDomainWithContext(ctx context.Context, request *CreateAuthDomainRequest) (response *CreateAuthDomainResponse, err error) {
    if request == nil {
        request = NewCreateAuthDomainRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateAuthDomain")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAuthDomain require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAuthDomainResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAuthUserRequest() (request *CreateAuthUserRequest) {
    request = &CreateAuthUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateAuthUser")
    
    
    return
}

func NewCreateAuthUserResponse() (response *CreateAuthUserResponse) {
    response = &CreateAuthUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-创建认证用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER_EMAILORPHONEINVALID = "InvalidParameter.EmailOrPhoneInvalid"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_SIGNUPDISABLED = "OperationDenied.SignupDisabled"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateAuthUser(request *CreateAuthUserRequest) (response *CreateAuthUserResponse, err error) {
    return c.CreateAuthUserWithContext(context.Background(), request)
}

// CreateAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-创建认证用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER_EMAILORPHONEINVALID = "InvalidParameter.EmailOrPhoneInvalid"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_SIGNUPDISABLED = "OperationDenied.SignupDisabled"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateAuthUserWithContext(ctx context.Context, request *CreateAuthUserRequest) (response *CreateAuthUserResponse, err error) {
    if request == nil {
        request = NewCreateAuthUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateAuthUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAuthUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAuthUserResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBillDealRequest() (request *CreateBillDealRequest) {
    request = &CreateBillDealRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateBillDeal")
    
    
    return
}

func NewCreateBillDealResponse() (response *CreateBillDealResponse) {
    response = &CreateBillDealResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBillDeal
// 创建云开发产品计费订单，用于以下几种场景：
//
// 1. 购买云开发环境
//
// 2. 续费云开发环境
//
// 3. 变更云开发环境套餐
//
// 4. 购买云开发资源包
//
// 5. 购买云开发大促包
//
// 
//
// 该接口支持下单并支付(CreateAndPay=true时)，此时会自动在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER_EMAILORPHONEINVALID = "InvalidParameter.EmailOrPhoneInvalid"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_SIGNUPDISABLED = "OperationDenied.SignupDisabled"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateBillDeal(request *CreateBillDealRequest) (response *CreateBillDealResponse, err error) {
    return c.CreateBillDealWithContext(context.Background(), request)
}

// CreateBillDeal
// 创建云开发产品计费订单，用于以下几种场景：
//
// 1. 购买云开发环境
//
// 2. 续费云开发环境
//
// 3. 变更云开发环境套餐
//
// 4. 购买云开发资源包
//
// 5. 购买云开发大促包
//
// 
//
// 该接口支持下单并支付(CreateAndPay=true时)，此时会自动在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER_EMAILORPHONEINVALID = "InvalidParameter.EmailOrPhoneInvalid"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_SIGNUPDISABLED = "OperationDenied.SignupDisabled"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateBillDealWithContext(ctx context.Context, request *CreateBillDealRequest) (response *CreateBillDealResponse, err error) {
    if request == nil {
        request = NewCreateBillDealRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateBillDeal")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBillDeal require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBillDealResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudAppRequest() (request *CreateCloudAppRequest) {
    request = &CreateCloudAppRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateCloudApp")
    
    
    return
}

func NewCreateCloudAppResponse() (response *CreateCloudAppResponse) {
    response = &CreateCloudAppResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudApp
// 创建云应用
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateCloudApp(request *CreateCloudAppRequest) (response *CreateCloudAppResponse, err error) {
    return c.CreateCloudAppWithContext(context.Background(), request)
}

// CreateCloudApp
// 创建云应用
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateCloudAppWithContext(ctx context.Context, request *CreateCloudAppRequest) (response *CreateCloudAppResponse, err error) {
    if request == nil {
        request = NewCreateCloudAppRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateCloudApp")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudApp require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudAppResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCustomAuthProviderRequest() (request *CreateCustomAuthProviderRequest) {
    request = &CreateCustomAuthProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateCustomAuthProvider")
    
    
    return
}

func NewCreateCustomAuthProviderResponse() (response *CreateCustomAuthProviderResponse) {
    response = &CreateCustomAuthProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-创建自定义OAuth2/OIDC Provider(需先打开CustomOauthEnabled)。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[添加第三方身份源](https://cloud.tencent.com/document/api/876/129357)接口来创建。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_CUSTOMPROVIDERQUOTAEXCEEDED = "OperationDenied.CustomProviderQuotaExceeded"
func (c *Client) CreateCustomAuthProvider(request *CreateCustomAuthProviderRequest) (response *CreateCustomAuthProviderResponse, err error) {
    return c.CreateCustomAuthProviderWithContext(context.Background(), request)
}

// CreateCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-创建自定义OAuth2/OIDC Provider(需先打开CustomOauthEnabled)。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[添加第三方身份源](https://cloud.tencent.com/document/api/876/129357)接口来创建。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_CUSTOMPROVIDERQUOTAEXCEEDED = "OperationDenied.CustomProviderQuotaExceeded"
func (c *Client) CreateCustomAuthProviderWithContext(ctx context.Context, request *CreateCustomAuthProviderRequest) (response *CreateCustomAuthProviderResponse, err error) {
    if request == nil {
        request = NewCreateCustomAuthProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateCustomAuthProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCustomAuthProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCustomAuthProviderResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCustomLoginKeyRequest() (request *CreateCustomLoginKeyRequest) {
    request = &CreateCustomLoginKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateCustomLoginKey")
    
    
    return
}

func NewCreateCustomLoginKeyResponse() (response *CreateCustomLoginKeyResponse) {
    response = &CreateCustomLoginKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCustomLoginKey
// 创建自定义登录密钥。在指定云开发环境下生成一对 RSA 1024 位非对称密钥对，系统仅存储公钥，私钥仅在创建时返回一次且不可恢复，请妥善保存。创建新密钥后，该环境下原有未设置过期时间的旧密钥将被自动标记为 2 小时后过期，请确保客户端及时更新密钥配置。
//
// 返回的 KeyID 和 PrivateKey 需与环境 ID 一起组装为 JSON 配置文件，供客户端 Admin SDK 初始化时使用，文件格式如下：
//
// {
//
//   "private_key_id": "<返回的 KeyID>",
//
//   "private_key": "<返回的 PrivateKey>",
//
//   "env_id": "<请求时传入的 EnvId>"
//
// }
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateCustomLoginKey(request *CreateCustomLoginKeyRequest) (response *CreateCustomLoginKeyResponse, err error) {
    return c.CreateCustomLoginKeyWithContext(context.Background(), request)
}

// CreateCustomLoginKey
// 创建自定义登录密钥。在指定云开发环境下生成一对 RSA 1024 位非对称密钥对，系统仅存储公钥，私钥仅在创建时返回一次且不可恢复，请妥善保存。创建新密钥后，该环境下原有未设置过期时间的旧密钥将被自动标记为 2 小时后过期，请确保客户端及时更新密钥配置。
//
// 返回的 KeyID 和 PrivateKey 需与环境 ID 一起组装为 JSON 配置文件，供客户端 Admin SDK 初始化时使用，文件格式如下：
//
// {
//
//   "private_key_id": "<返回的 KeyID>",
//
//   "private_key": "<返回的 PrivateKey>",
//
//   "env_id": "<请求时传入的 EnvId>"
//
// }
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateCustomLoginKeyWithContext(ctx context.Context, request *CreateCustomLoginKeyRequest) (response *CreateCustomLoginKeyResponse, err error) {
    if request == nil {
        request = NewCreateCustomLoginKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateCustomLoginKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCustomLoginKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCustomLoginKeyResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEnvRequest() (request *CreateEnvRequest) {
    request = &CreateEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateEnv")
    
    
    return
}

func NewCreateEnvResponse() (response *CreateEnvResponse) {
    response = &CreateEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEnv
// 本接口用于购买云开发环境。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 环境下单成功之后会返回EnvId。EnvId是全局唯一表示。
//
// 环境发货是异步行为，后续可以通过接口 [DescribeEnvs ](https://cloud.tencent.com/document/product/876/34820) 查询环境状态和各项资源信息；通过 [DescribeBillingInfo](https://cloud.tencent.com/document/product/876/94390) 查询环境套餐信息，包括 到期时间、当前套餐等。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
func (c *Client) CreateEnv(request *CreateEnvRequest) (response *CreateEnvResponse, err error) {
    return c.CreateEnvWithContext(context.Background(), request)
}

// CreateEnv
// 本接口用于购买云开发环境。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 环境下单成功之后会返回EnvId。EnvId是全局唯一表示。
//
// 环境发货是异步行为，后续可以通过接口 [DescribeEnvs ](https://cloud.tencent.com/document/product/876/34820) 查询环境状态和各项资源信息；通过 [DescribeBillingInfo](https://cloud.tencent.com/document/product/876/94390) 查询环境套餐信息，包括 到期时间、当前套餐等。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
func (c *Client) CreateEnvWithContext(ctx context.Context, request *CreateEnvRequest) (response *CreateEnvResponse, err error) {
    if request == nil {
        request = NewCreateEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEnvResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEnvResourceRequest() (request *CreateEnvResourceRequest) {
    request = &CreateEnvResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateEnvResource")
    
    
    return
}

func NewCreateEnvResourceResponse() (response *CreateEnvResourceResponse) {
    response = &CreateEnvResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEnvResource
// **创建环境日志资源**
//
// 
//
// 环境开通后，若用户需要开启检索日志功能，需调用此接口进行日志资源的开通。
//
// 
//
// > **注意**：日志资源的开通为**异步操作**，接口调用成功后并不代表日志资源已立即可用。
//
// 
//
// **如何确认日志开通状态：**
//
// 
//
// 可通过 [DescribeEnvs](https://cloud.tencent.com/document/product/876/34820) 接口轮询查询日志开通结果，建议每 5 秒轮询一次，最长等待 5 分钟。在返回的数据结构 [EnvInfo](https://cloud.tencent.com/document/api/876/34822#EnvInfo) 中，检查 `LogServices` 字段下 `LogServiceInfo` 是否包含有效的日志主题（Topic）等相关信息，以此判断日志资源是否已成功开通：
//
// 
//
// - **已开通**：`LogServiceInfo` 中存在日志主题 ID 等有效信息
//
// - **未开通 / 开通中**：`LogServiceInfo` 为空或相关字段缺失
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE_LOGEXIST = "ResourceInUse.LogExist"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvResource(request *CreateEnvResourceRequest) (response *CreateEnvResourceResponse, err error) {
    return c.CreateEnvResourceWithContext(context.Background(), request)
}

// CreateEnvResource
// **创建环境日志资源**
//
// 
//
// 环境开通后，若用户需要开启检索日志功能，需调用此接口进行日志资源的开通。
//
// 
//
// > **注意**：日志资源的开通为**异步操作**，接口调用成功后并不代表日志资源已立即可用。
//
// 
//
// **如何确认日志开通状态：**
//
// 
//
// 可通过 [DescribeEnvs](https://cloud.tencent.com/document/product/876/34820) 接口轮询查询日志开通结果，建议每 5 秒轮询一次，最长等待 5 分钟。在返回的数据结构 [EnvInfo](https://cloud.tencent.com/document/api/876/34822#EnvInfo) 中，检查 `LogServices` 字段下 `LogServiceInfo` 是否包含有效的日志主题（Topic）等相关信息，以此判断日志资源是否已成功开通：
//
// 
//
// - **已开通**：`LogServiceInfo` 中存在日志主题 ID 等有效信息
//
// - **未开通 / 开通中**：`LogServiceInfo` 为空或相关字段缺失
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE_LOGEXIST = "ResourceInUse.LogExist"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvResourceWithContext(ctx context.Context, request *CreateEnvResourceRequest) (response *CreateEnvResourceResponse, err error) {
    if request == nil {
        request = NewCreateEnvResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateEnvResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEnvResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEnvResourceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateFunctionRequest() (request *CreateFunctionRequest) {
    request = &CreateFunctionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateFunction")
    
    
    return
}

func NewCreateFunctionResponse() (response *CreateFunctionResponse) {
    response = &CreateFunctionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateFunction
// 创建云函数
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_ACCOUNTINSUFFICIENT = "FailedOperation.AccountInsufficient"
//  FAILEDOPERATION_NAMESPACE = "FailedOperation.Namespace"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_ENVIRONMENTEXCEEDEDLIMIT = "InvalidParameterValue.EnvironmentExceededLimit"
//  INVALIDPARAMETERVALUE_ENVIRONMENTSYSTEMPROTECT = "InvalidParameterValue.EnvironmentSystemProtect"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_FUNCTION = "LimitExceeded.Function"
//  LIMITEXCEEDED_INITTIMEOUT = "LimitExceeded.InitTimeout"
//  LIMITEXCEEDED_TIMEOUT = "LimitExceeded.Timeout"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_FUNCTION = "ResourceInUse.Function"
//  RESOURCEINUSE_FUNCTIONNAME = "ResourceInUse.FunctionName"
//  RESOURCEINSUFFICIENT_HAVIPQUOTA = "ResourceInsufficient.HAVIPQuota"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateFunction(request *CreateFunctionRequest) (response *CreateFunctionResponse, err error) {
    return c.CreateFunctionWithContext(context.Background(), request)
}

// CreateFunction
// 创建云函数
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_ACCOUNTINSUFFICIENT = "FailedOperation.AccountInsufficient"
//  FAILEDOPERATION_NAMESPACE = "FailedOperation.Namespace"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_ENVIRONMENTEXCEEDEDLIMIT = "InvalidParameterValue.EnvironmentExceededLimit"
//  INVALIDPARAMETERVALUE_ENVIRONMENTSYSTEMPROTECT = "InvalidParameterValue.EnvironmentSystemProtect"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_FUNCTION = "LimitExceeded.Function"
//  LIMITEXCEEDED_INITTIMEOUT = "LimitExceeded.InitTimeout"
//  LIMITEXCEEDED_TIMEOUT = "LimitExceeded.Timeout"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_FUNCTION = "ResourceInUse.Function"
//  RESOURCEINUSE_FUNCTIONNAME = "ResourceInUse.FunctionName"
//  RESOURCEINSUFFICIENT_HAVIPQUOTA = "ResourceInsufficient.HAVIPQuota"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateFunctionWithContext(ctx context.Context, request *CreateFunctionRequest) (response *CreateFunctionResponse, err error) {
    if request == nil {
        request = NewCreateFunctionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateFunction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateFunction require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateFunctionResponse()
    err = c.Send(request, response)
    return
}

func NewCreateHTTPServiceRouteRequest() (request *CreateHTTPServiceRouteRequest) {
    request = &CreateHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateHTTPServiceRoute")
    
    
    return
}

func NewCreateHTTPServiceRouteResponse() (response *CreateHTTPServiceRouteResponse) {
    response = &CreateHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateHTTPServiceRoute
// 本接口CreateHTTPServiceRoute用于创建HTTP访问服务路由。如果不传Domain.Routes，仅创建域名信息。首次创建域名后需要调用DescribeHTTPServiceRoute查询域名状态，如果状态是PROCESSING，需要轮询查询域名状态直到SUCCESS或者FAIL。如果状态是FAIL，可以删除后重新创建。创建成功后域名可能无法访问，原因是异步下发的路由，可通过http或者https探测路由是否下发，如果http访问返回404或者https访问握手失败，可等待一会再试，直到访问正常。此外HTTP访问服务提供了默认域名，通过DescribeHTTPServiceRoute接口可直接获取默认域名。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINNOTICP = "InvalidParameter.HTTPServiceDomainNotICP"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINVERIFYFAILED = "InvalidParameter.HTTPServiceDomainVerifyFailed"
//  LIMITEXCEEDED_HTTPSERVICEDOMAIN = "LimitExceeded.HTTPServiceDomain"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAININBLACKLIST = "OperationDenied.HTTPServiceDomainInBlacklist"
//  OPERATIONDENIED_NONINTERNALACCOUNT = "OperationDenied.NonInternalAccount"
//  RESOURCEINUSE_HTTPSERVICEDOMAIN = "ResourceInUse.HTTPServiceDomain"
//  RESOURCEINUSE_HTTPSERVICEROUTE = "ResourceInUse.HTTPServiceRoute"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) CreateHTTPServiceRoute(request *CreateHTTPServiceRouteRequest) (response *CreateHTTPServiceRouteResponse, err error) {
    return c.CreateHTTPServiceRouteWithContext(context.Background(), request)
}

// CreateHTTPServiceRoute
// 本接口CreateHTTPServiceRoute用于创建HTTP访问服务路由。如果不传Domain.Routes，仅创建域名信息。首次创建域名后需要调用DescribeHTTPServiceRoute查询域名状态，如果状态是PROCESSING，需要轮询查询域名状态直到SUCCESS或者FAIL。如果状态是FAIL，可以删除后重新创建。创建成功后域名可能无法访问，原因是异步下发的路由，可通过http或者https探测路由是否下发，如果http访问返回404或者https访问握手失败，可等待一会再试，直到访问正常。此外HTTP访问服务提供了默认域名，通过DescribeHTTPServiceRoute接口可直接获取默认域名。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINNOTICP = "InvalidParameter.HTTPServiceDomainNotICP"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINVERIFYFAILED = "InvalidParameter.HTTPServiceDomainVerifyFailed"
//  LIMITEXCEEDED_HTTPSERVICEDOMAIN = "LimitExceeded.HTTPServiceDomain"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAININBLACKLIST = "OperationDenied.HTTPServiceDomainInBlacklist"
//  OPERATIONDENIED_NONINTERNALACCOUNT = "OperationDenied.NonInternalAccount"
//  RESOURCEINUSE_HTTPSERVICEDOMAIN = "ResourceInUse.HTTPServiceDomain"
//  RESOURCEINUSE_HTTPSERVICEROUTE = "ResourceInUse.HTTPServiceRoute"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) CreateHTTPServiceRouteWithContext(ctx context.Context, request *CreateHTTPServiceRouteRequest) (response *CreateHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewCreateHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewCreateHostingDomainRequest() (request *CreateHostingDomainRequest) {
    request = &CreateHostingDomainRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateHostingDomain")
    
    
    return
}

func NewCreateHostingDomainResponse() (response *CreateHostingDomainResponse) {
    response = &CreateHostingDomainResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateHostingDomain
// 创建托管域名
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateHostingDomain(request *CreateHostingDomainRequest) (response *CreateHostingDomainResponse, err error) {
    return c.CreateHostingDomainWithContext(context.Background(), request)
}

// CreateHostingDomain
// 创建托管域名
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateHostingDomainWithContext(ctx context.Context, request *CreateHostingDomainRequest) (response *CreateHostingDomainResponse, err error) {
    if request == nil {
        request = NewCreateHostingDomainRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateHostingDomain")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateHostingDomain require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateHostingDomainResponse()
    err = c.Send(request, response)
    return
}

func NewCreateMySQLRequest() (request *CreateMySQLRequest) {
    request = &CreateMySQLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateMySQL")
    
    
    return
}

func NewCreateMySQLResponse() (response *CreateMySQLResponse) {
    response = &CreateMySQLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateMySQL
// 本接口（CreateMySQL）用于开通Mysql型数据库。
//
// 
//
// 开通后，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询开通结果，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 sql 命令，比如创建表格、插入数据、删除表格等 sql 命令。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) CreateMySQL(request *CreateMySQLRequest) (response *CreateMySQLResponse, err error) {
    return c.CreateMySQLWithContext(context.Background(), request)
}

// CreateMySQL
// 本接口（CreateMySQL）用于开通Mysql型数据库。
//
// 
//
// 开通后，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询开通结果，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 sql 命令，比如创建表格、插入数据、删除表格等 sql 命令。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) CreateMySQLWithContext(ctx context.Context, request *CreateMySQLRequest) (response *CreateMySQLResponse, err error) {
    if request == nil {
        request = NewCreateMySQLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateMySQL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateMySQL require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateMySQLResponse()
    err = c.Send(request, response)
    return
}

func NewCreatePlatformEnvRequest() (request *CreatePlatformEnvRequest) {
    request = &CreatePlatformEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreatePlatformEnv")
    
    
    return
}

func NewCreatePlatformEnvResponse() (response *CreatePlatformEnvResponse) {
    response = &CreatePlatformEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreatePlatformEnv
// 用户在购买平台版套餐后，可调用此接口创建平台版套餐环境，将产生一个平台版套餐环境。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) CreatePlatformEnv(request *CreatePlatformEnvRequest) (response *CreatePlatformEnvResponse, err error) {
    return c.CreatePlatformEnvWithContext(context.Background(), request)
}

// CreatePlatformEnv
// 用户在购买平台版套餐后，可调用此接口创建平台版套餐环境，将产生一个平台版套餐环境。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) CreatePlatformEnvWithContext(ctx context.Context, request *CreatePlatformEnvRequest) (response *CreatePlatformEnvResponse, err error) {
    if request == nil {
        request = NewCreatePlatformEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreatePlatformEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreatePlatformEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreatePlatformEnvResponse()
    err = c.Send(request, response)
    return
}

func NewCreatePlatformHTTPServiceRouteRequest() (request *CreatePlatformHTTPServiceRouteRequest) {
    request = &CreatePlatformHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreatePlatformHTTPServiceRoute")
    
    
    return
}

func NewCreatePlatformHTTPServiceRouteResponse() (response *CreatePlatformHTTPServiceRouteResponse) {
    response = &CreatePlatformHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreatePlatformHTTPServiceRoute
// 本接口CreateHTTPServiceRoute用于创建平台版HTTP访问服务路由。如果不传Domain.Routes，仅创建域名信息。首次创建域名后需要调用DescribeHTTPServiceRoute查询域名状态，如果状态是PROCESSING，需要轮询查询域名状态直到SUCCESS或者FAIL。如果状态是FAIL，可以删除后重新创建。创建成功后域名可能无法访问，原因是异步下发的路由，可通过http或者https探测路由是否下发，如果http访问返回404或者https访问握手失败，可等待一会再试，直到访问正常。此外HTTP访问服务提供了默认域名，通过DescribeHTTPServiceRoute接口可直接获取默认域名。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINNOTICP = "InvalidParameter.HTTPServiceDomainNotICP"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINVERIFYFAILED = "InvalidParameter.HTTPServiceDomainVerifyFailed"
//  LIMITEXCEEDED_HTTPSERVICEDOMAIN = "LimitExceeded.HTTPServiceDomain"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAININBLACKLIST = "OperationDenied.HTTPServiceDomainInBlacklist"
//  OPERATIONDENIED_NONINTERNALACCOUNT = "OperationDenied.NonInternalAccount"
//  RESOURCEINUSE_HTTPSERVICEDOMAIN = "ResourceInUse.HTTPServiceDomain"
//  RESOURCEINUSE_HTTPSERVICEROUTE = "ResourceInUse.HTTPServiceRoute"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) CreatePlatformHTTPServiceRoute(request *CreatePlatformHTTPServiceRouteRequest) (response *CreatePlatformHTTPServiceRouteResponse, err error) {
    return c.CreatePlatformHTTPServiceRouteWithContext(context.Background(), request)
}

// CreatePlatformHTTPServiceRoute
// 本接口CreateHTTPServiceRoute用于创建平台版HTTP访问服务路由。如果不传Domain.Routes，仅创建域名信息。首次创建域名后需要调用DescribeHTTPServiceRoute查询域名状态，如果状态是PROCESSING，需要轮询查询域名状态直到SUCCESS或者FAIL。如果状态是FAIL，可以删除后重新创建。创建成功后域名可能无法访问，原因是异步下发的路由，可通过http或者https探测路由是否下发，如果http访问返回404或者https访问握手失败，可等待一会再试，直到访问正常。此外HTTP访问服务提供了默认域名，通过DescribeHTTPServiceRoute接口可直接获取默认域名。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINNOTICP = "InvalidParameter.HTTPServiceDomainNotICP"
//  INVALIDPARAMETER_HTTPSERVICEDOMAINVERIFYFAILED = "InvalidParameter.HTTPServiceDomainVerifyFailed"
//  LIMITEXCEEDED_HTTPSERVICEDOMAIN = "LimitExceeded.HTTPServiceDomain"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAININBLACKLIST = "OperationDenied.HTTPServiceDomainInBlacklist"
//  OPERATIONDENIED_NONINTERNALACCOUNT = "OperationDenied.NonInternalAccount"
//  RESOURCEINUSE_HTTPSERVICEDOMAIN = "ResourceInUse.HTTPServiceDomain"
//  RESOURCEINUSE_HTTPSERVICEROUTE = "ResourceInUse.HTTPServiceRoute"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) CreatePlatformHTTPServiceRouteWithContext(ctx context.Context, request *CreatePlatformHTTPServiceRouteRequest) (response *CreatePlatformHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewCreatePlatformHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreatePlatformHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreatePlatformHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreatePlatformHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewCreateStaticStoreRequest() (request *CreateStaticStoreRequest) {
    request = &CreateStaticStoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateStaticStore")
    
    
    return
}

func NewCreateStaticStoreResponse() (response *CreateStaticStoreResponse) {
    response = &CreateStaticStoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateStaticStore
// 创建静态托管资源，包括COS和CDN，异步任务创建，查看创建结果需要根据DescribeStaticStore接口来查看
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCEINUSE_STATICSTORE = "ResourceInUse.StaticStore"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateStaticStore(request *CreateStaticStoreRequest) (response *CreateStaticStoreResponse, err error) {
    return c.CreateStaticStoreWithContext(context.Background(), request)
}

// CreateStaticStore
// 创建静态托管资源，包括COS和CDN，异步任务创建，查看创建结果需要根据DescribeStaticStore接口来查看
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCEINUSE_STATICSTORE = "ResourceInUse.StaticStore"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateStaticStoreWithContext(ctx context.Context, request *CreateStaticStoreRequest) (response *CreateStaticStoreResponse, err error) {
    if request == nil {
        request = NewCreateStaticStoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateStaticStore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateStaticStore require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateStaticStoreResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTableRequest() (request *CreateTableRequest) {
    request = &CreateTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateTable")
    
    
    return
}

func NewCreateTableResponse() (response *CreateTableResponse) {
    response = &CreateTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTable
// 本接口(CreateTable)用于创建文档型数据库表，支持创建capped类型集合，暂时不支持分片表。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CREATETABLE = "FailedOperation.CreateTable"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFTABLEQUOTA = "LimitExceeded.OutOfTableQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEEXIST = "ResourceUnavailable.ResourceExist"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTable(request *CreateTableRequest) (response *CreateTableResponse, err error) {
    return c.CreateTableWithContext(context.Background(), request)
}

// CreateTable
// 本接口(CreateTable)用于创建文档型数据库表，支持创建capped类型集合，暂时不支持分片表。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CREATETABLE = "FailedOperation.CreateTable"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFTABLEQUOTA = "LimitExceeded.OutOfTableQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEEXIST = "ResourceUnavailable.ResourceExist"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTableWithContext(ctx context.Context, request *CreateTableRequest) (response *CreateTableResponse, err error) {
    if request == nil {
        request = NewCreateTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTableResponse()
    err = c.Send(request, response)
    return
}

func NewCreateUserRequest() (request *CreateUserRequest) {
    request = &CreateUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "CreateUser")
    
    
    return
}

func NewCreateUserResponse() (response *CreateUserResponse) {
    response = &CreateUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateUser
// 创建tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATEDDATA = "FailedOperation.DuplicatedData"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  INTERNALERROR = "InternalError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateUser(request *CreateUserRequest) (response *CreateUserResponse, err error) {
    return c.CreateUserWithContext(context.Background(), request)
}

// CreateUser
// 创建tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATEDDATA = "FailedOperation.DuplicatedData"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  INTERNALERROR = "InternalError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) CreateUserWithContext(ctx context.Context, request *CreateUserRequest) (response *CreateUserResponse, err error) {
    if request == nil {
        request = NewCreateUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "CreateUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateUserResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAIModelRequest() (request *DeleteAIModelRequest) {
    request = &DeleteAIModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteAIModel")
    
    
    return
}

func NewDeleteAIModelResponse() (response *DeleteAIModelResponse) {
    response = &DeleteAIModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAIModel
// 删除 AI 模型配置分组，支持批量删除。内置分组无法删除。分组删除后，该分组下的所有模型配置将同步移除，针对该分组模型的请求将会失败，请在删除前确认业务侧已停止对该分组的调用。
//
// 
//
// 注意：
//
// 此操作不可逆，删除后数据无法恢复，请谨慎操作。
//
// 
//
// 删除前建议通过 [DescribeAIModelList]() 接口确认分组当前状态。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteAIModel(request *DeleteAIModelRequest) (response *DeleteAIModelResponse, err error) {
    return c.DeleteAIModelWithContext(context.Background(), request)
}

// DeleteAIModel
// 删除 AI 模型配置分组，支持批量删除。内置分组无法删除。分组删除后，该分组下的所有模型配置将同步移除，针对该分组模型的请求将会失败，请在删除前确认业务侧已停止对该分组的调用。
//
// 
//
// 注意：
//
// 此操作不可逆，删除后数据无法恢复，请谨慎操作。
//
// 
//
// 删除前建议通过 [DescribeAIModelList]() 接口确认分组当前状态。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteAIModelWithContext(ctx context.Context, request *DeleteAIModelRequest) (response *DeleteAIModelResponse, err error) {
    if request == nil {
        request = NewDeleteAIModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteAIModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAIModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAIModelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteApiKeyRequest() (request *DeleteApiKeyRequest) {
    request = &DeleteApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteApiKey")
    
    
    return
}

func NewDeleteApiKeyResponse() (response *DeleteApiKeyResponse) {
    response = &DeleteApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteApiKey
// 删除指定云开发环境下的某个 API Key 服务端访问凭证。删除后，该 API Key 对应的 Token 将被吊销，已使用该 Key 发起的请求将失败。该操作具有幂等性，若指定的 API Key 不存在则直接返回成功。需要管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteApiKey(request *DeleteApiKeyRequest) (response *DeleteApiKeyResponse, err error) {
    return c.DeleteApiKeyWithContext(context.Background(), request)
}

// DeleteApiKey
// 删除指定云开发环境下的某个 API Key 服务端访问凭证。删除后，该 API Key 对应的 Token 将被吊销，已使用该 Key 发起的请求将失败。该操作具有幂等性，若指定的 API Key 不存在则直接返回成功。需要管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteApiKeyWithContext(ctx context.Context, request *DeleteApiKeyRequest) (response *DeleteApiKeyResponse, err error) {
    if request == nil {
        request = NewDeleteApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAuthDomainRequest() (request *DeleteAuthDomainRequest) {
    request = &DeleteAuthDomainRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteAuthDomain")
    
    
    return
}

func NewDeleteAuthDomainResponse() (response *DeleteAuthDomainResponse) {
    response = &DeleteAuthDomainResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAuthDomain
// 删除合法域名。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [DescribeAuthDomains](https://cloud.tencent.com/document/product/876/42151) 获取当前已绑定生效的安全域名，将对应安全域名的id填入Domainlds中
//
// 
//
// 注意⚠️
//
// 安全域名被删除之后，可能会引起跨域问题，请谨慎操作。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteAuthDomain(request *DeleteAuthDomainRequest) (response *DeleteAuthDomainResponse, err error) {
    return c.DeleteAuthDomainWithContext(context.Background(), request)
}

// DeleteAuthDomain
// 删除合法域名。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [DescribeAuthDomains](https://cloud.tencent.com/document/product/876/42151) 获取当前已绑定生效的安全域名，将对应安全域名的id填入Domainlds中
//
// 
//
// 注意⚠️
//
// 安全域名被删除之后，可能会引起跨域问题，请谨慎操作。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_RESOURCEFROZEN = "OperationDenied.ResourceFrozen"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteAuthDomainWithContext(ctx context.Context, request *DeleteAuthDomainRequest) (response *DeleteAuthDomainResponse, err error) {
    if request == nil {
        request = NewDeleteAuthDomainRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteAuthDomain")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAuthDomain require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAuthDomainResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAuthUserRequest() (request *DeleteAuthUserRequest) {
    request = &DeleteAuthUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteAuthUser")
    
    
    return
}

func NewDeleteAuthUserResponse() (response *DeleteAuthUserResponse) {
    response = &DeleteAuthUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-删除认证用户，支持批量Id及软删除
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DeleteAuthUser(request *DeleteAuthUserRequest) (response *DeleteAuthUserResponse, err error) {
    return c.DeleteAuthUserWithContext(context.Background(), request)
}

// DeleteAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-删除认证用户，支持批量Id及软删除
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DeleteAuthUserWithContext(ctx context.Context, request *DeleteAuthUserRequest) (response *DeleteAuthUserResponse, err error) {
    if request == nil {
        request = NewDeleteAuthUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteAuthUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAuthUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAuthUserResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudAppRequest() (request *DeleteCloudAppRequest) {
    request = &DeleteCloudAppRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteCloudApp")
    
    
    return
}

func NewDeleteCloudAppResponse() (response *DeleteCloudAppResponse) {
    response = &DeleteCloudAppResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudApp
// 删除云应用服务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteCloudApp(request *DeleteCloudAppRequest) (response *DeleteCloudAppResponse, err error) {
    return c.DeleteCloudAppWithContext(context.Background(), request)
}

// DeleteCloudApp
// 删除云应用服务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteCloudAppWithContext(ctx context.Context, request *DeleteCloudAppRequest) (response *DeleteCloudAppResponse, err error) {
    if request == nil {
        request = NewDeleteCloudAppRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteCloudApp")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudApp require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudAppResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudAppVersionRequest() (request *DeleteCloudAppVersionRequest) {
    request = &DeleteCloudAppVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteCloudAppVersion")
    
    
    return
}

func NewDeleteCloudAppVersionResponse() (response *DeleteCloudAppVersionResponse) {
    response = &DeleteCloudAppVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudAppVersion
// 删除云应用服务版本
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteCloudAppVersion(request *DeleteCloudAppVersionRequest) (response *DeleteCloudAppVersionResponse, err error) {
    return c.DeleteCloudAppVersionWithContext(context.Background(), request)
}

// DeleteCloudAppVersion
// 删除云应用服务版本
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteCloudAppVersionWithContext(ctx context.Context, request *DeleteCloudAppVersionRequest) (response *DeleteCloudAppVersionResponse, err error) {
    if request == nil {
        request = NewDeleteCloudAppVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteCloudAppVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudAppVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudAppVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCustomAuthProviderRequest() (request *DeleteCustomAuthProviderRequest) {
    request = &DeleteCustomAuthProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteCustomAuthProvider")
    
    
    return
}

func NewDeleteCustomAuthProviderResponse() (response *DeleteCustomAuthProviderResponse) {
    response = &DeleteCustomAuthProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-删除指定自定义OAuth Provider。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[删除第三方身份源](https://cloud.tencent.com/document/api/876/129356)接口来删除。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_CUSTOMPROVIDERNOTEXISTS = "ResourceNotFound.CustomProviderNotExists"
func (c *Client) DeleteCustomAuthProvider(request *DeleteCustomAuthProviderRequest) (response *DeleteCustomAuthProviderResponse, err error) {
    return c.DeleteCustomAuthProviderWithContext(context.Background(), request)
}

// DeleteCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-删除指定自定义OAuth Provider。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[删除第三方身份源](https://cloud.tencent.com/document/api/876/129356)接口来删除。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_CUSTOMPROVIDERNOTEXISTS = "ResourceNotFound.CustomProviderNotExists"
func (c *Client) DeleteCustomAuthProviderWithContext(ctx context.Context, request *DeleteCustomAuthProviderRequest) (response *DeleteCustomAuthProviderResponse, err error) {
    if request == nil {
        request = NewDeleteCustomAuthProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteCustomAuthProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCustomAuthProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCustomAuthProviderResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteFunctionRequest() (request *DeleteFunctionRequest) {
    request = &DeleteFunctionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteFunction")
    
    
    return
}

func NewDeleteFunctionResponse() (response *DeleteFunctionResponse) {
    response = &DeleteFunctionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteFunction
// 删除云函数。
//
// 
//
// 删除指定环境下的云函数。调用接口后，若通过 GetFunction 接口查询不到该函数，则表示删除成功。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DELETEFUNCTION = "FailedOperation.DeleteFunction"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteFunction(request *DeleteFunctionRequest) (response *DeleteFunctionResponse, err error) {
    return c.DeleteFunctionWithContext(context.Background(), request)
}

// DeleteFunction
// 删除云函数。
//
// 
//
// 删除指定环境下的云函数。调用接口后，若通过 GetFunction 接口查询不到该函数，则表示删除成功。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DELETEFUNCTION = "FailedOperation.DeleteFunction"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteFunctionWithContext(ctx context.Context, request *DeleteFunctionRequest) (response *DeleteFunctionResponse, err error) {
    if request == nil {
        request = NewDeleteFunctionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteFunction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteFunction require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteFunctionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteHTTPServiceRouteRequest() (request *DeleteHTTPServiceRouteRequest) {
    request = &DeleteHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteHTTPServiceRoute")
    
    
    return
}

func NewDeleteHTTPServiceRouteResponse() (response *DeleteHTTPServiceRouteResponse) {
    response = &DeleteHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteHTTPServiceRoute
// 本接口DeleteHTTPServiceRoute用于删除HTTP访问服务域名或者路由。可批量删除多条path路由、删除域名及所有path路由，如果Paths字段为空则删除域名及所有path路由，如果Paths不为空则仅删除path路由。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteHTTPServiceRoute(request *DeleteHTTPServiceRouteRequest) (response *DeleteHTTPServiceRouteResponse, err error) {
    return c.DeleteHTTPServiceRouteWithContext(context.Background(), request)
}

// DeleteHTTPServiceRoute
// 本接口DeleteHTTPServiceRoute用于删除HTTP访问服务域名或者路由。可批量删除多条path路由、删除域名及所有path路由，如果Paths字段为空则删除域名及所有path路由，如果Paths不为空则仅删除path路由。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteHTTPServiceRouteWithContext(ctx context.Context, request *DeleteHTTPServiceRouteRequest) (response *DeleteHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewDeleteHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewDeletePlatformHTTPServiceRouteRequest() (request *DeletePlatformHTTPServiceRouteRequest) {
    request = &DeletePlatformHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeletePlatformHTTPServiceRoute")
    
    
    return
}

func NewDeletePlatformHTTPServiceRouteResponse() (response *DeletePlatformHTTPServiceRouteResponse) {
    response = &DeletePlatformHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeletePlatformHTTPServiceRoute
// 本接口DeleteHTTPServiceRoute用于删除平台版HTTP访问服务域名或者路由。可批量删除多条path路由、删除域名及所有path路由，如果Paths字段为空则删除域名及所有path路由，如果Paths不为空则仅删除path路由。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeletePlatformHTTPServiceRoute(request *DeletePlatformHTTPServiceRouteRequest) (response *DeletePlatformHTTPServiceRouteResponse, err error) {
    return c.DeletePlatformHTTPServiceRouteWithContext(context.Background(), request)
}

// DeletePlatformHTTPServiceRoute
// 本接口DeleteHTTPServiceRoute用于删除平台版HTTP访问服务域名或者路由。可批量删除多条path路由、删除域名及所有path路由，如果Paths字段为空则删除域名及所有path路由，如果Paths不为空则仅删除path路由。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeletePlatformHTTPServiceRouteWithContext(ctx context.Context, request *DeletePlatformHTTPServiceRouteRequest) (response *DeletePlatformHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewDeletePlatformHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeletePlatformHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeletePlatformHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeletePlatformHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProviderRequest() (request *DeleteProviderRequest) {
    request = &DeleteProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteProvider")
    
    
    return
}

func NewDeleteProviderResponse() (response *DeleteProviderResponse) {
    response = &DeleteProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProvider
// 删除认证源
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteProvider(request *DeleteProviderRequest) (response *DeleteProviderResponse, err error) {
    return c.DeleteProviderWithContext(context.Background(), request)
}

// DeleteProvider
// 删除认证源
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DeleteProviderWithContext(ctx context.Context, request *DeleteProviderRequest) (response *DeleteProviderResponse, err error) {
    if request == nil {
        request = NewDeleteProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProviderResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTableRequest() (request *DeleteTableRequest) {
    request = &DeleteTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteTable")
    
    
    return
}

func NewDeleteTableResponse() (response *DeleteTableResponse) {
    response = &DeleteTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTable
// 本接口(DeleteTable)用于删除文档型数据库表，删除表后表中数据将会被删除且无法恢复，请谨慎操作。
//
// 
//
// 接口入参中的 Tag 为文档型数据库的实例 Id，可以通过 [DescribeEnvs](https://cloud.tencent.com/document/api/876/34820) 接口返回的 EnvList[0].Databases[0].InstanceId 获取。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteTable(request *DeleteTableRequest) (response *DeleteTableResponse, err error) {
    return c.DeleteTableWithContext(context.Background(), request)
}

// DeleteTable
// 本接口(DeleteTable)用于删除文档型数据库表，删除表后表中数据将会被删除且无法恢复，请谨慎操作。
//
// 
//
// 接口入参中的 Tag 为文档型数据库的实例 Id，可以通过 [DescribeEnvs](https://cloud.tencent.com/document/api/876/34820) 接口返回的 EnvList[0].Databases[0].InstanceId 获取。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DeleteTableWithContext(ctx context.Context, request *DeleteTableRequest) (response *DeleteTableResponse, err error) {
    if request == nil {
        request = NewDeleteTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTableResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteUsersRequest() (request *DeleteUsersRequest) {
    request = &DeleteUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DeleteUsers")
    
    
    return
}

func NewDeleteUsersResponse() (response *DeleteUsersResponse) {
    response = &DeleteUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteUsers
// 删除tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteUsers(request *DeleteUsersRequest) (response *DeleteUsersResponse, err error) {
    return c.DeleteUsersWithContext(context.Background(), request)
}

// DeleteUsers
// 删除tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteUsersWithContext(ctx context.Context, request *DeleteUsersRequest) (response *DeleteUsersResponse, err error) {
    if request == nil {
        request = NewDeleteUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DeleteUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteUsersResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIModelsRequest() (request *DescribeAIModelsRequest) {
    request = &DescribeAIModelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeAIModels")
    
    
    return
}

func NewDescribeAIModelsResponse() (response *DescribeAIModelsResponse) {
    response = &DescribeAIModelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIModels
// 查询指定云开发环境下已配置的 AI 模型分组列表。返回结果包含该环境下所有类型的模型分组（自定义类型 custom、内置类型 builtin），以及各分组下的模型列表、服务地址、启用状态等配置信息。
//
// 
//
// 通常在以下场景中使用：
//
// 
//
// 控制台展示：在云开发控制台 AI+ 功能 → 模型管理页面，展示当前环境已配置的模型分组列表。
//
// 
//
// 模型管理：在调用 [UpdateAIModel]() 或 [DeleteAIModel]() 接口前，通过本接口查询当前分组配置。
//
// 
//
// 业务集成：开发者查询可用模型列表，用于选择合适的模型接入 AI+ 功能。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeAIModels(request *DescribeAIModelsRequest) (response *DescribeAIModelsResponse, err error) {
    return c.DescribeAIModelsWithContext(context.Background(), request)
}

// DescribeAIModels
// 查询指定云开发环境下已配置的 AI 模型分组列表。返回结果包含该环境下所有类型的模型分组（自定义类型 custom、内置类型 builtin），以及各分组下的模型列表、服务地址、启用状态等配置信息。
//
// 
//
// 通常在以下场景中使用：
//
// 
//
// 控制台展示：在云开发控制台 AI+ 功能 → 模型管理页面，展示当前环境已配置的模型分组列表。
//
// 
//
// 模型管理：在调用 [UpdateAIModel]() 或 [DeleteAIModel]() 接口前，通过本接口查询当前分组配置。
//
// 
//
// 业务集成：开发者查询可用模型列表，用于选择合适的模型接入 AI+ 功能。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeAIModelsWithContext(ctx context.Context, request *DescribeAIModelsRequest) (response *DescribeAIModelsResponse, err error) {
    if request == nil {
        request = NewDescribeAIModelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeAIModels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIModels require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIModelsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeApiKeyListRequest() (request *DescribeApiKeyListRequest) {
    request = &DescribeApiKeyListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeApiKeyList")
    
    
    return
}

func NewDescribeApiKeyListResponse() (response *DescribeApiKeyListResponse) {
    response = &DescribeApiKeyListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeApiKeyList
// 查询 API Key 列表。分页查询指定云开发环境下的 API Key 访问凭证列表。支持按类型过滤（api_key 或 publish_key）。未指定类型时，默认仅返回 api_key 类型的记录。列表查询中 api_key 类型的令牌值将进行脱敏处理（仅保留前后各 6 位字符）；publish_key 类型始终返回完整明文。接口需要管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeApiKeyList(request *DescribeApiKeyListRequest) (response *DescribeApiKeyListResponse, err error) {
    return c.DescribeApiKeyListWithContext(context.Background(), request)
}

// DescribeApiKeyList
// 查询 API Key 列表。分页查询指定云开发环境下的 API Key 访问凭证列表。支持按类型过滤（api_key 或 publish_key）。未指定类型时，默认仅返回 api_key 类型的记录。列表查询中 api_key 类型的令牌值将进行脱敏处理（仅保留前后各 6 位字符）；publish_key 类型始终返回完整明文。接口需要管理员权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeApiKeyListWithContext(ctx context.Context, request *DescribeApiKeyListRequest) (response *DescribeApiKeyListResponse, err error) {
    if request == nil {
        request = NewDescribeApiKeyListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeApiKeyList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeApiKeyList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeApiKeyListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAuthConfigRequest() (request *DescribeAuthConfigRequest) {
    request = &DescribeAuthConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeAuthConfig")
    
    
    return
}

func NewDescribeAuthConfigResponse() (response *DescribeAuthConfigResponse) {
    response = &DescribeAuthConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAuthConfig
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询当前环境Auth服务配置(敏感字段掩码)
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ENVNOTEXIST = "ResourceNotFound.EnvNotExist"
func (c *Client) DescribeAuthConfig(request *DescribeAuthConfigRequest) (response *DescribeAuthConfigResponse, err error) {
    return c.DescribeAuthConfigWithContext(context.Background(), request)
}

// DescribeAuthConfig
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询当前环境Auth服务配置(敏感字段掩码)
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ENVNOTEXIST = "ResourceNotFound.EnvNotExist"
func (c *Client) DescribeAuthConfigWithContext(ctx context.Context, request *DescribeAuthConfigRequest) (response *DescribeAuthConfigResponse, err error) {
    if request == nil {
        request = NewDescribeAuthConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeAuthConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAuthConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAuthConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAuthDomainsRequest() (request *DescribeAuthDomainsRequest) {
    request = &DescribeAuthDomainsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeAuthDomains")
    
    
    return
}

func NewDescribeAuthDomainsResponse() (response *DescribeAuthDomainsResponse) {
    response = &DescribeAuthDomainsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAuthDomains
// 本接口用于获取当前环境的安全域名列表。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [CreateAuthDomain](https://cloud.tencent.com/document/product/876/42764) 增加安全域名。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeAuthDomains(request *DescribeAuthDomainsRequest) (response *DescribeAuthDomainsResponse, err error) {
    return c.DescribeAuthDomainsWithContext(context.Background(), request)
}

// DescribeAuthDomains
// 本接口用于获取当前环境的安全域名列表。
//
// 云开发会校验网页应用请求的来源域名，您需要将来源域名加入到WEB安全域名列表中。
//
// 可以通过接口 [CreateAuthDomain](https://cloud.tencent.com/document/product/876/42764) 增加安全域名。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeAuthDomainsWithContext(ctx context.Context, request *DescribeAuthDomainsRequest) (response *DescribeAuthDomainsResponse, err error) {
    if request == nil {
        request = NewDescribeAuthDomainsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeAuthDomains")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAuthDomains require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAuthDomainsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAuthUserRequest() (request *DescribeAuthUserRequest) {
    request = &DescribeAuthUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeAuthUser")
    
    
    return
}

func NewDescribeAuthUserResponse() (response *DescribeAuthUserResponse) {
    response = &DescribeAuthUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询认证用户详情，返回包含Factors/Identities的完整用户对象
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeAuthUser(request *DescribeAuthUserRequest) (response *DescribeAuthUserResponse, err error) {
    return c.DescribeAuthUserWithContext(context.Background(), request)
}

// DescribeAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询认证用户详情，返回包含Factors/Identities的完整用户对象
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeAuthUserWithContext(ctx context.Context, request *DescribeAuthUserRequest) (response *DescribeAuthUserResponse, err error) {
    if request == nil {
        request = NewDescribeAuthUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeAuthUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAuthUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAuthUserResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAuthUsersRequest() (request *DescribeAuthUsersRequest) {
    request = &DescribeAuthUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeAuthUsers")
    
    
    return
}

func NewDescribeAuthUsersResponse() (response *DescribeAuthUsersResponse) {
    response = &DescribeAuthUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAuthUsers
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-用于查询某环境下的认证用户，常出现在用户管理列表场景
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeAuthUsers(request *DescribeAuthUsersRequest) (response *DescribeAuthUsersResponse, err error) {
    return c.DescribeAuthUsersWithContext(context.Background(), request)
}

// DescribeAuthUsers
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-用于查询某环境下的认证用户，常出现在用户管理列表场景
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeAuthUsersWithContext(ctx context.Context, request *DescribeAuthUsersRequest) (response *DescribeAuthUsersResponse, err error) {
    if request == nil {
        request = NewDescribeAuthUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeAuthUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAuthUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAuthUsersResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBaasPackageListRequest() (request *DescribeBaasPackageListRequest) {
    request = &DescribeBaasPackageListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeBaasPackageList")
    
    
    return
}

func NewDescribeBaasPackageListResponse() (response *DescribeBaasPackageListResponse) {
    response = &DescribeBaasPackageListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBaasPackageList
// 获取新套餐列表，含详情，如果传了PackageId，则只获取指定套餐详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeBaasPackageList(request *DescribeBaasPackageListRequest) (response *DescribeBaasPackageListResponse, err error) {
    return c.DescribeBaasPackageListWithContext(context.Background(), request)
}

// DescribeBaasPackageList
// 获取新套餐列表，含详情，如果传了PackageId，则只获取指定套餐详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeBaasPackageListWithContext(ctx context.Context, request *DescribeBaasPackageListRequest) (response *DescribeBaasPackageListResponse, err error) {
    if request == nil {
        request = NewDescribeBaasPackageListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeBaasPackageList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBaasPackageList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBaasPackageListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBillingInfoRequest() (request *DescribeBillingInfoRequest) {
    request = &DescribeBillingInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeBillingInfo")
    
    
    return
}

func NewDescribeBillingInfoResponse() (response *DescribeBillingInfoResponse) {
    response = &DescribeBillingInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBillingInfo
// 获取云开发环境的计费相关信息。
//
// 包括环境的 状态、当前套餐、购买时间、到期时间 等。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBillingInfo(request *DescribeBillingInfoRequest) (response *DescribeBillingInfoResponse, err error) {
    return c.DescribeBillingInfoWithContext(context.Background(), request)
}

// DescribeBillingInfo
// 获取云开发环境的计费相关信息。
//
// 包括环境的 状态、当前套餐、购买时间、到期时间 等。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBillingInfoWithContext(ctx context.Context, request *DescribeBillingInfoRequest) (response *DescribeBillingInfoResponse, err error) {
    if request == nil {
        request = NewDescribeBillingInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeBillingInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBillingInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBillingInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeClientRequest() (request *DescribeClientRequest) {
    request = &DescribeClientRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeClient")
    
    
    return
}

func NewDescribeClientResponse() (response *DescribeClientResponse) {
    response = &DescribeClientResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeClient
// 查询客户端详情。获取指定云开发环境下某个客户端的配置信息，包括客户端基本信息（名称、图标、描述）、OAuth 凭证（ClientId、ClientSecret）、安全域名、允许的 Scope 列表、Token 有效期、会话控制策略等。当客户端 ID 等于环境 ID 时，返回该环境的默认客户端配置。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeClient(request *DescribeClientRequest) (response *DescribeClientResponse, err error) {
    return c.DescribeClientWithContext(context.Background(), request)
}

// DescribeClient
// 查询客户端详情。获取指定云开发环境下某个客户端的配置信息，包括客户端基本信息（名称、图标、描述）、OAuth 凭证（ClientId、ClientSecret）、安全域名、允许的 Scope 列表、Token 有效期、会话控制策略等。当客户端 ID 等于环境 ID 时，返回该环境的默认客户端配置。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeClientWithContext(ctx context.Context, request *DescribeClientRequest) (response *DescribeClientResponse, err error) {
    if request == nil {
        request = NewDescribeClientRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeClient")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeClient require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeClientResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudAppCosInfoRequest() (request *DescribeCloudAppCosInfoRequest) {
    request = &DescribeCloudAppCosInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudAppCosInfo")
    
    
    return
}

func NewDescribeCloudAppCosInfoResponse() (response *DescribeCloudAppCosInfoResponse) {
    response = &DescribeCloudAppCosInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudAppCosInfo
// 获取云应用cos信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppCosInfo(request *DescribeCloudAppCosInfoRequest) (response *DescribeCloudAppCosInfoResponse, err error) {
    return c.DescribeCloudAppCosInfoWithContext(context.Background(), request)
}

// DescribeCloudAppCosInfo
// 获取云应用cos信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppCosInfoWithContext(ctx context.Context, request *DescribeCloudAppCosInfoRequest) (response *DescribeCloudAppCosInfoResponse, err error) {
    if request == nil {
        request = NewDescribeCloudAppCosInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudAppCosInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudAppCosInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudAppCosInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudAppInfoRequest() (request *DescribeCloudAppInfoRequest) {
    request = &DescribeCloudAppInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudAppInfo")
    
    
    return
}

func NewDescribeCloudAppInfoResponse() (response *DescribeCloudAppInfoResponse) {
    response = &DescribeCloudAppInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudAppInfo
// 查询应用服务信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppInfo(request *DescribeCloudAppInfoRequest) (response *DescribeCloudAppInfoResponse, err error) {
    return c.DescribeCloudAppInfoWithContext(context.Background(), request)
}

// DescribeCloudAppInfo
// 查询应用服务信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppInfoWithContext(ctx context.Context, request *DescribeCloudAppInfoRequest) (response *DescribeCloudAppInfoResponse, err error) {
    if request == nil {
        request = NewDescribeCloudAppInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudAppInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudAppInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudAppInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudAppListRequest() (request *DescribeCloudAppListRequest) {
    request = &DescribeCloudAppListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudAppList")
    
    
    return
}

func NewDescribeCloudAppListResponse() (response *DescribeCloudAppListResponse) {
    response = &DescribeCloudAppListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudAppList
// 查询云应用服务列表信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppList(request *DescribeCloudAppListRequest) (response *DescribeCloudAppListResponse, err error) {
    return c.DescribeCloudAppListWithContext(context.Background(), request)
}

// DescribeCloudAppList
// 查询云应用服务列表信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppListWithContext(ctx context.Context, request *DescribeCloudAppListRequest) (response *DescribeCloudAppListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudAppListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudAppList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudAppList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudAppListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudAppVersionRequest() (request *DescribeCloudAppVersionRequest) {
    request = &DescribeCloudAppVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudAppVersion")
    
    
    return
}

func NewDescribeCloudAppVersionResponse() (response *DescribeCloudAppVersionResponse) {
    response = &DescribeCloudAppVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudAppVersion
// 查询云应用服务版本信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppVersion(request *DescribeCloudAppVersionRequest) (response *DescribeCloudAppVersionResponse, err error) {
    return c.DescribeCloudAppVersionWithContext(context.Background(), request)
}

// DescribeCloudAppVersion
// 查询云应用服务版本信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppVersionWithContext(ctx context.Context, request *DescribeCloudAppVersionRequest) (response *DescribeCloudAppVersionResponse, err error) {
    if request == nil {
        request = NewDescribeCloudAppVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudAppVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudAppVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudAppVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudAppVersionListRequest() (request *DescribeCloudAppVersionListRequest) {
    request = &DescribeCloudAppVersionListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudAppVersionList")
    
    
    return
}

func NewDescribeCloudAppVersionListResponse() (response *DescribeCloudAppVersionListResponse) {
    response = &DescribeCloudAppVersionListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudAppVersionList
// 查询云应用服务版本列表信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppVersionList(request *DescribeCloudAppVersionListRequest) (response *DescribeCloudAppVersionListResponse, err error) {
    return c.DescribeCloudAppVersionListWithContext(context.Background(), request)
}

// DescribeCloudAppVersionList
// 查询云应用服务版本列表信息
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudAppVersionListWithContext(ctx context.Context, request *DescribeCloudAppVersionListRequest) (response *DescribeCloudAppVersionListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudAppVersionListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudAppVersionList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudAppVersionList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudAppVersionListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudBaseBuildServiceRequest() (request *DescribeCloudBaseBuildServiceRequest) {
    request = &DescribeCloudBaseBuildServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudBaseBuildService")
    
    
    return
}

func NewDescribeCloudBaseBuildServiceResponse() (response *DescribeCloudBaseBuildServiceResponse) {
    response = &DescribeCloudBaseBuildServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudBaseBuildService
// 获取云托管代码上传url
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCloudBaseBuildService(request *DescribeCloudBaseBuildServiceRequest) (response *DescribeCloudBaseBuildServiceResponse, err error) {
    return c.DescribeCloudBaseBuildServiceWithContext(context.Background(), request)
}

// DescribeCloudBaseBuildService
// 获取云托管代码上传url
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCloudBaseBuildServiceWithContext(ctx context.Context, request *DescribeCloudBaseBuildServiceRequest) (response *DescribeCloudBaseBuildServiceResponse, err error) {
    if request == nil {
        request = NewDescribeCloudBaseBuildServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudBaseBuildService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudBaseBuildService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudBaseBuildServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudBaseRunBuildLogRequest() (request *DescribeCloudBaseRunBuildLogRequest) {
    request = &DescribeCloudBaseRunBuildLogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudBaseRunBuildLog")
    
    
    return
}

func NewDescribeCloudBaseRunBuildLogResponse() (response *DescribeCloudBaseRunBuildLogResponse) {
    response = &DescribeCloudBaseRunBuildLogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudBaseRunBuildLog
// 查询构建日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudBaseRunBuildLog(request *DescribeCloudBaseRunBuildLogRequest) (response *DescribeCloudBaseRunBuildLogResponse, err error) {
    return c.DescribeCloudBaseRunBuildLogWithContext(context.Background(), request)
}

// DescribeCloudBaseRunBuildLog
// 查询构建日志
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeCloudBaseRunBuildLogWithContext(ctx context.Context, request *DescribeCloudBaseRunBuildLogRequest) (response *DescribeCloudBaseRunBuildLogResponse, err error) {
    if request == nil {
        request = NewDescribeCloudBaseRunBuildLogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudBaseRunBuildLog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudBaseRunBuildLog require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudBaseRunBuildLogResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudBaseRunServerVersionRequest() (request *DescribeCloudBaseRunServerVersionRequest) {
    request = &DescribeCloudBaseRunServerVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCloudBaseRunServerVersion")
    
    
    return
}

func NewDescribeCloudBaseRunServerVersionResponse() (response *DescribeCloudBaseRunServerVersionResponse) {
    response = &DescribeCloudBaseRunServerVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudBaseRunServerVersion
// 查询服务版本的详情，CPU和MEM  请使用CPUSize和MemSize
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCloudBaseRunServerVersion(request *DescribeCloudBaseRunServerVersionRequest) (response *DescribeCloudBaseRunServerVersionResponse, err error) {
    return c.DescribeCloudBaseRunServerVersionWithContext(context.Background(), request)
}

// DescribeCloudBaseRunServerVersion
// 查询服务版本的详情，CPU和MEM  请使用CPUSize和MemSize
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCloudBaseRunServerVersionWithContext(ctx context.Context, request *DescribeCloudBaseRunServerVersionRequest) (response *DescribeCloudBaseRunServerVersionResponse, err error) {
    if request == nil {
        request = NewDescribeCloudBaseRunServerVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCloudBaseRunServerVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudBaseRunServerVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudBaseRunServerVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCreateMySQLResultRequest() (request *DescribeCreateMySQLResultRequest) {
    request = &DescribeCreateMySQLResultRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCreateMySQLResult")
    
    
    return
}

func NewDescribeCreateMySQLResultResponse() (response *DescribeCreateMySQLResultResponse) {
    response = &DescribeCreateMySQLResultResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCreateMySQLResult
// 本接口（DescribeCreateMySQLResult）用于查询开通Mysql结果。
//
// 
//
// `Response.Data.Status = "notexist"` 表示未开通，如果未开通，可以调用 [CreateMySQL](https://cloud.tencent.com/document/api/876/128186) 来开通
//
//  `Response.Data. Status = "success"` 表示开通成功，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 sql 命令，比如创建表格、插入数据、删除表格等 MySql 命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreateMySQLResult(request *DescribeCreateMySQLResultRequest) (response *DescribeCreateMySQLResultResponse, err error) {
    return c.DescribeCreateMySQLResultWithContext(context.Background(), request)
}

// DescribeCreateMySQLResult
// 本接口（DescribeCreateMySQLResult）用于查询开通Mysql结果。
//
// 
//
// `Response.Data.Status = "notexist"` 表示未开通，如果未开通，可以调用 [CreateMySQL](https://cloud.tencent.com/document/api/876/128186) 来开通
//
//  `Response.Data. Status = "success"` 表示开通成功，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 sql 命令，比如创建表格、插入数据、删除表格等 MySql 命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreateMySQLResultWithContext(ctx context.Context, request *DescribeCreateMySQLResultRequest) (response *DescribeCreateMySQLResultResponse, err error) {
    if request == nil {
        request = NewDescribeCreateMySQLResultRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCreateMySQLResult")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCreateMySQLResult require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCreateMySQLResultResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCreditsUsageRequest() (request *DescribeCreditsUsageRequest) {
    request = &DescribeCreditsUsageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCreditsUsage")
    
    
    return
}

func NewDescribeCreditsUsageResponse() (response *DescribeCreditsUsageResponse) {
    response = &DescribeCreditsUsageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCreditsUsage
// 查询资源点模式下的资源点用量
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreditsUsage(request *DescribeCreditsUsageRequest) (response *DescribeCreditsUsageResponse, err error) {
    return c.DescribeCreditsUsageWithContext(context.Background(), request)
}

// DescribeCreditsUsage
// 查询资源点模式下的资源点用量
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreditsUsageWithContext(ctx context.Context, request *DescribeCreditsUsageRequest) (response *DescribeCreditsUsageResponse, err error) {
    if request == nil {
        request = NewDescribeCreditsUsageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCreditsUsage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCreditsUsage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCreditsUsageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCreditsUsageDetailRequest() (request *DescribeCreditsUsageDetailRequest) {
    request = &DescribeCreditsUsageDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCreditsUsageDetail")
    
    
    return
}

func NewDescribeCreditsUsageDetailResponse() (response *DescribeCreditsUsageDetailResponse) {
    response = &DescribeCreditsUsageDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCreditsUsageDetail
// 查询资源点模式下的资源点用量及原始用量明细
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreditsUsageDetail(request *DescribeCreditsUsageDetailRequest) (response *DescribeCreditsUsageDetailResponse, err error) {
    return c.DescribeCreditsUsageDetailWithContext(context.Background(), request)
}

// DescribeCreditsUsageDetail
// 查询资源点模式下的资源点用量及原始用量明细
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SERVICENOTEXIST = "InvalidParameter.ServiceNotExist"
//  LIMITEXCEEDED_ERRNAMESPACEMAXLIMIT = "LimitExceeded.ErrNamespaceMaxLimit"
//  LIMITEXCEEDED_ERRREPOMAXLIMIT = "LimitExceeded.ErrRepoMaxLimit"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_SERVERNOTFOUND = "ResourceNotFound.ServerNotFound"
//  RESOURCENOTFOUND_VERSIONNOTFOUND = "ResourceNotFound.VersionNotFound"
//  RESOURCEUNAVAILABLE_RESOURCEBANNED = "ResourceUnavailable.ResourceBanned"
//  RESOURCEUNAVAILABLE_RESOURCEFROZEN = "ResourceUnavailable.ResourceFrozen"
//  RESOURCEUNAVAILABLE_RESOURCEISOLATED = "ResourceUnavailable.ResourceIsolated"
func (c *Client) DescribeCreditsUsageDetailWithContext(ctx context.Context, request *DescribeCreditsUsageDetailRequest) (response *DescribeCreditsUsageDetailResponse, err error) {
    if request == nil {
        request = NewDescribeCreditsUsageDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCreditsUsageDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCreditsUsageDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCreditsUsageDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCurveDataRequest() (request *DescribeCurveDataRequest) {
    request = &DescribeCurveDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCurveData")
    
    
    return
}

func NewDescribeCurveDataResponse() (response *DescribeCurveDataResponse) {
    response = &DescribeCurveDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCurveData
// 根据指定指标名称，查询某环境在指定时间范围内的监控数据，返回按统计粒度聚合后的时序数据。
//
// 指标时效性说明：
//
// 本接口返回的指标均为基于采集上报的准实时监控数据，最小统计粒度 5 分钟，单点上报延迟一般为分钟级，并非按天或按小时结算的用量账单，二者口径不可混用。
//
// 请求数、调用次数、流量、QPS、响应时间、错误数、并发与资源用量等运行类指标（如数据库读写、云函数调用、云托管服务、身份认证与网关调用、大模型 Token 消耗、环境总 QPS 等），均为运行时实时计数或采样，按 5 分钟粒度聚合上报，延迟通常为分钟级。
//
// 容量类指标（如数据库容量、关系型数据库容量、内存使用量、存储容量、知识库容量等）为当前占用的准实时快照，反映的是周期内的资源占用情况。
//
// 用户登录日活（DayActive* 系列）为按天聚合指标，当天数值随登录行为持续累积，跨天后趋于稳定，不以 5 分钟粒度细分为瞬时值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCurveData(request *DescribeCurveDataRequest) (response *DescribeCurveDataResponse, err error) {
    return c.DescribeCurveDataWithContext(context.Background(), request)
}

// DescribeCurveData
// 根据指定指标名称，查询某环境在指定时间范围内的监控数据，返回按统计粒度聚合后的时序数据。
//
// 指标时效性说明：
//
// 本接口返回的指标均为基于采集上报的准实时监控数据，最小统计粒度 5 分钟，单点上报延迟一般为分钟级，并非按天或按小时结算的用量账单，二者口径不可混用。
//
// 请求数、调用次数、流量、QPS、响应时间、错误数、并发与资源用量等运行类指标（如数据库读写、云函数调用、云托管服务、身份认证与网关调用、大模型 Token 消耗、环境总 QPS 等），均为运行时实时计数或采样，按 5 分钟粒度聚合上报，延迟通常为分钟级。
//
// 容量类指标（如数据库容量、关系型数据库容量、内存使用量、存储容量、知识库容量等）为当前占用的准实时快照，反映的是周期内的资源占用情况。
//
// 用户登录日活（DayActive* 系列）为按天聚合指标，当天数值随登录行为持续累积，跨天后趋于稳定，不以 5 分钟粒度细分为瞬时值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCurveDataWithContext(ctx context.Context, request *DescribeCurveDataRequest) (response *DescribeCurveDataResponse, err error) {
    if request == nil {
        request = NewDescribeCurveDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCurveData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCurveData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCurveDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCustomAuthProviderRequest() (request *DescribeCustomAuthProviderRequest) {
    request = &DescribeCustomAuthProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCustomAuthProvider")
    
    
    return
}

func NewDescribeCustomAuthProviderResponse() (response *DescribeCustomAuthProviderResponse) {
    response = &DescribeCustomAuthProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询指定自定义OAuth Provider详情
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeCustomAuthProvider(request *DescribeCustomAuthProviderRequest) (response *DescribeCustomAuthProviderResponse, err error) {
    return c.DescribeCustomAuthProviderWithContext(context.Background(), request)
}

// DescribeCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询指定自定义OAuth Provider详情
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeCustomAuthProviderWithContext(ctx context.Context, request *DescribeCustomAuthProviderRequest) (response *DescribeCustomAuthProviderResponse, err error) {
    if request == nil {
        request = NewDescribeCustomAuthProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCustomAuthProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCustomAuthProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCustomAuthProviderResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCustomAuthProvidersRequest() (request *DescribeCustomAuthProvidersRequest) {
    request = &DescribeCustomAuthProvidersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeCustomAuthProviders")
    
    
    return
}

func NewDescribeCustomAuthProvidersResponse() (response *DescribeCustomAuthProvidersResponse) {
    response = &DescribeCustomAuthProvidersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCustomAuthProviders
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询当前环境已配置的自定义OAuth Provider，可按Type过滤。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[获取第三方身份源列表](https://cloud.tencent.com/document/api/876/129353)接口查询。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeCustomAuthProviders(request *DescribeCustomAuthProvidersRequest) (response *DescribeCustomAuthProvidersResponse, err error) {
    return c.DescribeCustomAuthProvidersWithContext(context.Background(), request)
}

// DescribeCustomAuthProviders
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-查询当前环境已配置的自定义OAuth Provider，可按Type过滤。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源使用AuthV3版本的[获取第三方身份源列表](https://cloud.tencent.com/document/api/876/129353)接口查询。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
func (c *Client) DescribeCustomAuthProvidersWithContext(ctx context.Context, request *DescribeCustomAuthProvidersRequest) (response *DescribeCustomAuthProvidersResponse, err error) {
    if request == nil {
        request = NewDescribeCustomAuthProvidersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeCustomAuthProviders")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCustomAuthProviders require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCustomAuthProvidersResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseACLRequest() (request *DescribeDatabaseACLRequest) {
    request = &DescribeDatabaseACLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeDatabaseACL")
    
    
    return
}

func NewDescribeDatabaseACLResponse() (response *DescribeDatabaseACLResponse) {
    response = &DescribeDatabaseACLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseACL
// 本接口（DescribeDatabaseACL）获取文档型数据库权限。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeDatabaseACL(request *DescribeDatabaseACLRequest) (response *DescribeDatabaseACLResponse, err error) {
    return c.DescribeDatabaseACLWithContext(context.Background(), request)
}

// DescribeDatabaseACL
// 本接口（DescribeDatabaseACL）获取文档型数据库权限。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeDatabaseACLWithContext(ctx context.Context, request *DescribeDatabaseACLRequest) (response *DescribeDatabaseACLResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseACLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeDatabaseACL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseACL require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseACLResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvAccessControlRequest() (request *DescribeEnvAccessControlRequest) {
    request = &DescribeEnvAccessControlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvAccessControl")
    
    
    return
}

func NewDescribeEnvAccessControlResponse() (response *DescribeEnvAccessControlResponse) {
    response = &DescribeEnvAccessControlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvAccessControl
// 查询云开发域名访问限制配置，返回指定环境下公网、VPC 两种来源的当前访问策略
//
// （1）可以通过控制台调用查询域名访问控制。响应  Current 返回各来源（PUBLIC/VPC）当前生效的配置
//
// （2）不产生写副作用
//
// 可能返回的错误码:
//  FAILEDOPERATION_DECRYPTAUTHTOKEN = "FailedOperation.DecryptAuthToken"
//  FAILEDOPERATION_QUERYACCESSCONTROL = "FailedOperation.QueryAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeEnvAccessControl(request *DescribeEnvAccessControlRequest) (response *DescribeEnvAccessControlResponse, err error) {
    return c.DescribeEnvAccessControlWithContext(context.Background(), request)
}

// DescribeEnvAccessControl
// 查询云开发域名访问限制配置，返回指定环境下公网、VPC 两种来源的当前访问策略
//
// （1）可以通过控制台调用查询域名访问控制。响应  Current 返回各来源（PUBLIC/VPC）当前生效的配置
//
// （2）不产生写副作用
//
// 可能返回的错误码:
//  FAILEDOPERATION_DECRYPTAUTHTOKEN = "FailedOperation.DecryptAuthToken"
//  FAILEDOPERATION_QUERYACCESSCONTROL = "FailedOperation.QueryAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeEnvAccessControlWithContext(ctx context.Context, request *DescribeEnvAccessControlRequest) (response *DescribeEnvAccessControlResponse, err error) {
    if request == nil {
        request = NewDescribeEnvAccessControlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvAccessControl")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvAccessControl require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvAccessControlResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvAccountCircleRequest() (request *DescribeEnvAccountCircleRequest) {
    request = &DescribeEnvAccountCircleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvAccountCircle")
    
    
    return
}

func NewDescribeEnvAccountCircleResponse() (response *DescribeEnvAccountCircleResponse) {
    response = &DescribeEnvAccountCircleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvAccountCircle
// 查询环境计费周期。
//
// 云开发环境的资源点都是按月结算的，每个月都有一定的抵扣额度。
//
// 
//
// 例如：
//
//   某个环境在 2026-01-05 购买了3个月个人版(到期时间: 2026-04-05)，则他可以在以下3个周期内，分别享有40000资源点的额度：
//
//   1. 2026-01-05 ~ 2026-02-05 23:59:59
//
//   2. 2026-02-06 ~ 2026-03-05 23:59:59
//
//   3. 2026-03-06 ~ 2026-04-05 23:59:59
//
// 
//
// 本接口，用于获取环境当前属于哪个计费周期内。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribeEnvAccountCircle(request *DescribeEnvAccountCircleRequest) (response *DescribeEnvAccountCircleResponse, err error) {
    return c.DescribeEnvAccountCircleWithContext(context.Background(), request)
}

// DescribeEnvAccountCircle
// 查询环境计费周期。
//
// 云开发环境的资源点都是按月结算的，每个月都有一定的抵扣额度。
//
// 
//
// 例如：
//
//   某个环境在 2026-01-05 购买了3个月个人版(到期时间: 2026-04-05)，则他可以在以下3个周期内，分别享有40000资源点的额度：
//
//   1. 2026-01-05 ~ 2026-02-05 23:59:59
//
//   2. 2026-02-06 ~ 2026-03-05 23:59:59
//
//   3. 2026-03-06 ~ 2026-04-05 23:59:59
//
// 
//
// 本接口，用于获取环境当前属于哪个计费周期内。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribeEnvAccountCircleWithContext(ctx context.Context, request *DescribeEnvAccountCircleRequest) (response *DescribeEnvAccountCircleResponse, err error) {
    if request == nil {
        request = NewDescribeEnvAccountCircleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvAccountCircle")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvAccountCircle require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvAccountCircleResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvInfoRequest() (request *DescribeEnvInfoRequest) {
    request = &DescribeEnvInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvInfo")
    
    
    return
}

func NewDescribeEnvInfoResponse() (response *DescribeEnvInfoResponse) {
    response = &DescribeEnvInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvInfo
// 查询环境详细信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribeEnvInfo(request *DescribeEnvInfoRequest) (response *DescribeEnvInfoResponse, err error) {
    return c.DescribeEnvInfoWithContext(context.Background(), request)
}

// DescribeEnvInfo
// 查询环境详细信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribeEnvInfoWithContext(ctx context.Context, request *DescribeEnvInfoRequest) (response *DescribeEnvInfoResponse, err error) {
    if request == nil {
        request = NewDescribeEnvInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvLimitRequest() (request *DescribeEnvLimitRequest) {
    request = &DescribeEnvLimitRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvLimit")
    
    
    return
}

func NewDescribeEnvLimitResponse() (response *DescribeEnvLimitResponse) {
    response = &DescribeEnvLimitResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvLimit
// 查询环境个数上限
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeEnvLimit(request *DescribeEnvLimitRequest) (response *DescribeEnvLimitResponse, err error) {
    return c.DescribeEnvLimitWithContext(context.Background(), request)
}

// DescribeEnvLimit
// 查询环境个数上限
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeEnvLimitWithContext(ctx context.Context, request *DescribeEnvLimitRequest) (response *DescribeEnvLimitResponse, err error) {
    if request == nil {
        request = NewDescribeEnvLimitRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvLimit")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvLimit require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvLimitResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvPlansRequest() (request *DescribeEnvPlansRequest) {
    request = &DescribeEnvPlansRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvPlans")
    
    
    return
}

func NewDescribeEnvPlansResponse() (response *DescribeEnvPlansResponse) {
    response = &DescribeEnvPlansResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvPlans
// 获取可售卖的新套餐列表，含详情，如果传了PackageId，则只获取指定套餐详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeEnvPlans(request *DescribeEnvPlansRequest) (response *DescribeEnvPlansResponse, err error) {
    return c.DescribeEnvPlansWithContext(context.Background(), request)
}

// DescribeEnvPlans
// 获取可售卖的新套餐列表，含详情，如果传了PackageId，则只获取指定套餐详情
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeEnvPlansWithContext(ctx context.Context, request *DescribeEnvPlansRequest) (response *DescribeEnvPlansResponse, err error) {
    if request == nil {
        request = NewDescribeEnvPlansRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvPlans")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvPlans require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvPlansResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvsRequest() (request *DescribeEnvsRequest) {
    request = &DescribeEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeEnvs")
    
    
    return
}

func NewDescribeEnvsResponse() (response *DescribeEnvsResponse) {
    response = &DescribeEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvs
// 获取环境列表，含环境下的各个资源信息。尤其是各资源的唯一标识，是请求各资源的关键参数
//
// 可能返回的错误码:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACTION = "InvalidParameter.Action"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeEnvs(request *DescribeEnvsRequest) (response *DescribeEnvsResponse, err error) {
    return c.DescribeEnvsWithContext(context.Background(), request)
}

// DescribeEnvs
// 获取环境列表，含环境下的各个资源信息。尤其是各资源的唯一标识，是请求各资源的关键参数
//
// 可能返回的错误码:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACTION = "InvalidParameter.Action"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) DescribeEnvsWithContext(ctx context.Context, request *DescribeEnvsRequest) (response *DescribeEnvsResponse, err error) {
    if request == nil {
        request = NewDescribeEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeGatewayVersionsRequest() (request *DescribeGatewayVersionsRequest) {
    request = &DescribeGatewayVersionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeGatewayVersions")
    
    
    return
}

func NewDescribeGatewayVersionsResponse() (response *DescribeGatewayVersionsResponse) {
    response = &DescribeGatewayVersionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeGatewayVersions
// 查询网关版本信息
//
// 暂不鉴权
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeGatewayVersions(request *DescribeGatewayVersionsRequest) (response *DescribeGatewayVersionsResponse, err error) {
    return c.DescribeGatewayVersionsWithContext(context.Background(), request)
}

// DescribeGatewayVersions
// 查询网关版本信息
//
// 暂不鉴权
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) DescribeGatewayVersionsWithContext(ctx context.Context, request *DescribeGatewayVersionsRequest) (response *DescribeGatewayVersionsResponse, err error) {
    if request == nil {
        request = NewDescribeGatewayVersionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeGatewayVersions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeGatewayVersions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeGatewayVersionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeHTTPServiceCachePurgeTaskRequest() (request *DescribeHTTPServiceCachePurgeTaskRequest) {
    request = &DescribeHTTPServiceCachePurgeTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeHTTPServiceCachePurgeTask")
    
    
    return
}

func NewDescribeHTTPServiceCachePurgeTaskResponse() (response *DescribeHTTPServiceCachePurgeTaskResponse) {
    response = &DescribeHTTPServiceCachePurgeTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeHTTPServiceCachePurgeTask
// 本接口DescribeHTTPServiceCachePurgeTask为只读查询，不修改任何缓存或环境资源，仅返回指定环境下域名缓存刷新任务的状态与时间等信息。通过PurgeHTTPServiceCache清除域名缓存后，可通过此接口传入任务id可查询清除任务状态、时间、缓存类型等信息。也可通过此接口查询历史任务记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) DescribeHTTPServiceCachePurgeTask(request *DescribeHTTPServiceCachePurgeTaskRequest) (response *DescribeHTTPServiceCachePurgeTaskResponse, err error) {
    return c.DescribeHTTPServiceCachePurgeTaskWithContext(context.Background(), request)
}

// DescribeHTTPServiceCachePurgeTask
// 本接口DescribeHTTPServiceCachePurgeTask为只读查询，不修改任何缓存或环境资源，仅返回指定环境下域名缓存刷新任务的状态与时间等信息。通过PurgeHTTPServiceCache清除域名缓存后，可通过此接口传入任务id可查询清除任务状态、时间、缓存类型等信息。也可通过此接口查询历史任务记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) DescribeHTTPServiceCachePurgeTaskWithContext(ctx context.Context, request *DescribeHTTPServiceCachePurgeTaskRequest) (response *DescribeHTTPServiceCachePurgeTaskResponse, err error) {
    if request == nil {
        request = NewDescribeHTTPServiceCachePurgeTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeHTTPServiceCachePurgeTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeHTTPServiceCachePurgeTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeHTTPServiceCachePurgeTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeHTTPServiceRouteRequest() (request *DescribeHTTPServiceRouteRequest) {
    request = &DescribeHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeHTTPServiceRoute")
    
    
    return
}

func NewDescribeHTTPServiceRouteResponse() (response *DescribeHTTPServiceRouteResponse) {
    response = &DescribeHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeHTTPServiceRoute
// 本接口DescribeHTTPServiceRoute用于查询环境下HTTP访问服务路由信息。可通过Filters过滤。如果不存在不会返回错误。HTTP访问服务提供了默认域名，通过本接口可直接获取默认域名。前置需已开通 HTTP 访问服务；调用CreateHTTPServiceRoute或者ModifyHTTPServiceRoute后可使用本接口查询创建或者修改结果
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeHTTPServiceRoute(request *DescribeHTTPServiceRouteRequest) (response *DescribeHTTPServiceRouteResponse, err error) {
    return c.DescribeHTTPServiceRouteWithContext(context.Background(), request)
}

// DescribeHTTPServiceRoute
// 本接口DescribeHTTPServiceRoute用于查询环境下HTTP访问服务路由信息。可通过Filters过滤。如果不存在不会返回错误。HTTP访问服务提供了默认域名，通过本接口可直接获取默认域名。前置需已开通 HTTP 访问服务；调用CreateHTTPServiceRoute或者ModifyHTTPServiceRoute后可使用本接口查询创建或者修改结果
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeHTTPServiceRouteWithContext(ctx context.Context, request *DescribeHTTPServiceRouteRequest) (response *DescribeHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewDescribeHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeHostingDomainTaskRequest() (request *DescribeHostingDomainTaskRequest) {
    request = &DescribeHostingDomainTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeHostingDomainTask")
    
    
    return
}

func NewDescribeHostingDomainTaskResponse() (response *DescribeHostingDomainTaskResponse) {
    response = &DescribeHostingDomainTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeHostingDomainTask
// 查询静态托管域名任务状态
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeHostingDomainTask(request *DescribeHostingDomainTaskRequest) (response *DescribeHostingDomainTaskResponse, err error) {
    return c.DescribeHostingDomainTaskWithContext(context.Background(), request)
}

// DescribeHostingDomainTask
// 查询静态托管域名任务状态
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeHostingDomainTaskWithContext(ctx context.Context, request *DescribeHostingDomainTaskRequest) (response *DescribeHostingDomainTaskResponse, err error) {
    if request == nil {
        request = NewDescribeHostingDomainTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeHostingDomainTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeHostingDomainTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeHostingDomainTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeLoginConfigRequest() (request *DescribeLoginConfigRequest) {
    request = &DescribeLoginConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeLoginConfig")
    
    
    return
}

func NewDescribeLoginConfigResponse() (response *DescribeLoginConfigResponse) {
    response = &DescribeLoginConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeLoginConfig
// 查询指定云开发环境的登录策略配置。包括手机号短信登录、邮箱登录、用户名密码登录和匿名登录方式的开启状态，同时包含短信验证码发送通道、MFA 多因子认证和密码的更新策略。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeLoginConfig(request *DescribeLoginConfigRequest) (response *DescribeLoginConfigResponse, err error) {
    return c.DescribeLoginConfigWithContext(context.Background(), request)
}

// DescribeLoginConfig
// 查询指定云开发环境的登录策略配置。包括手机号短信登录、邮箱登录、用户名密码登录和匿名登录方式的开启状态，同时包含短信验证码发送通道、MFA 多因子认证和密码的更新策略。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeLoginConfigWithContext(ctx context.Context, request *DescribeLoginConfigRequest) (response *DescribeLoginConfigResponse, err error) {
    if request == nil {
        request = NewDescribeLoginConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeLoginConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeLoginConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeLoginConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeManagedAIModelListRequest() (request *DescribeManagedAIModelListRequest) {
    request = &DescribeManagedAIModelListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeManagedAIModelList")
    
    
    return
}

func NewDescribeManagedAIModelListResponse() (response *DescribeManagedAIModelListResponse) {
    response = &DescribeManagedAIModelListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeManagedAIModelList
// 查询云开发平台支持的托管类型 AI 模型列表。
//
// 
//
// 托管类型模型由云开发平台统一接入和管理，用户无需自行配置模型服务地址和访问密钥，开通后即可直接使用。返回结果按模型分组（Group）组织，包含各模型的规格参数（ModelSpec）和计费信息（ModelChargingInfo）。
//
// 
//
// 通常在以下场景中使用：
//
// 
//
// 开通托管模型前：通过本接口查询平台支持的托管模型及其规格，结合 [UpdateAIModel](https://cloud.tencent.com/document/product/876/131316) 接口完成模型配置。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeManagedAIModelList(request *DescribeManagedAIModelListRequest) (response *DescribeManagedAIModelListResponse, err error) {
    return c.DescribeManagedAIModelListWithContext(context.Background(), request)
}

// DescribeManagedAIModelList
// 查询云开发平台支持的托管类型 AI 模型列表。
//
// 
//
// 托管类型模型由云开发平台统一接入和管理，用户无需自行配置模型服务地址和访问密钥，开通后即可直接使用。返回结果按模型分组（Group）组织，包含各模型的规格参数（ModelSpec）和计费信息（ModelChargingInfo）。
//
// 
//
// 通常在以下场景中使用：
//
// 
//
// 开通托管模型前：通过本接口查询平台支持的托管模型及其规格，结合 [UpdateAIModel](https://cloud.tencent.com/document/product/876/131316) 接口完成模型配置。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribeManagedAIModelListWithContext(ctx context.Context, request *DescribeManagedAIModelListRequest) (response *DescribeManagedAIModelListResponse, err error) {
    if request == nil {
        request = NewDescribeManagedAIModelListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeManagedAIModelList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeManagedAIModelList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeManagedAIModelListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMySQLClusterDetailRequest() (request *DescribeMySQLClusterDetailRequest) {
    request = &DescribeMySQLClusterDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeMySQLClusterDetail")
    
    
    return
}

func NewDescribeMySQLClusterDetailResponse() (response *DescribeMySQLClusterDetailResponse) {
    response = &DescribeMySQLClusterDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMySQLClusterDetail
// 本接口（DescribeMySQLClusterDetail）查询Mysql集群信息。
//
// 
//
// 调用该接口前需要先查询Mysql是否开通，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询，只有已开通的才能查到集群信息，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 MySql 命令，比如创建表格、插入数据、删除表格等 MySql 命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DescribeMySQLClusterDetail(request *DescribeMySQLClusterDetailRequest) (response *DescribeMySQLClusterDetailResponse, err error) {
    return c.DescribeMySQLClusterDetailWithContext(context.Background(), request)
}

// DescribeMySQLClusterDetail
// 本接口（DescribeMySQLClusterDetail）查询Mysql集群信息。
//
// 
//
// 调用该接口前需要先查询Mysql是否开通，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询，只有已开通的才能查到集群信息，Mysql开通成功后，可通过接口设置数据库账号相关功能包括但不限于【创建账号、删除账号、查询可授权权限列表、查询账号已有权限、修改主机、修改配置、修改账号库表权限】、集群操作相关【查询集群参数、修改集群参数】，连接设置相关【关闭外网、开通外网、查询集群信息】，备份回档相关【创建手动回档、删除手动回档、修改自动备份配置信息、查询备份文件列表、集群回档、查询任务列表、获取table列表、获取集群数据库列表、查询备份下载地址】，相关功能接口文档：[TDSQL-C MySQL API文档](https://cloud.tencent.com/document/product/1003/48106)，可以通过 [RunSql](https://cloud.tencent.com/document/api/876/127880) 接口来执行 MySql 命令，比如创建表格、插入数据、删除表格等 MySql 命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DescribeMySQLClusterDetailWithContext(ctx context.Context, request *DescribeMySQLClusterDetailRequest) (response *DescribeMySQLClusterDetailResponse, err error) {
    if request == nil {
        request = NewDescribeMySQLClusterDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeMySQLClusterDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMySQLClusterDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMySQLClusterDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMySQLTaskStatusRequest() (request *DescribeMySQLTaskStatusRequest) {
    request = &DescribeMySQLTaskStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeMySQLTaskStatus")
    
    
    return
}

func NewDescribeMySQLTaskStatusResponse() (response *DescribeMySQLTaskStatusResponse) {
    response = &DescribeMySQLTaskStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMySQLTaskStatus
// 本接口（DescribeMySQLTaskStatus）用于查询Mysql任务状态。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DescribeMySQLTaskStatus(request *DescribeMySQLTaskStatusRequest) (response *DescribeMySQLTaskStatusResponse, err error) {
    return c.DescribeMySQLTaskStatusWithContext(context.Background(), request)
}

// DescribeMySQLTaskStatus
// 本接口（DescribeMySQLTaskStatus）用于查询Mysql任务状态。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DescribeMySQLTaskStatusWithContext(ctx context.Context, request *DescribeMySQLTaskStatusRequest) (response *DescribeMySQLTaskStatusResponse, err error) {
    if request == nil {
        request = NewDescribeMySQLTaskStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeMySQLTaskStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMySQLTaskStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMySQLTaskStatusResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePGRealtimeSettingsRequest() (request *DescribePGRealtimeSettingsRequest) {
    request = &DescribePGRealtimeSettingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePGRealtimeSettings")
    
    
    return
}

func NewDescribePGRealtimeSettingsResponse() (response *DescribePGRealtimeSettingsResponse) {
    response = &DescribePGRealtimeSettingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePGRealtimeSettings
// 查询 Realtime 配置信息，包括冻结状态，连接数量、消息频率、消息大小等设置
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
func (c *Client) DescribePGRealtimeSettings(request *DescribePGRealtimeSettingsRequest) (response *DescribePGRealtimeSettingsResponse, err error) {
    return c.DescribePGRealtimeSettingsWithContext(context.Background(), request)
}

// DescribePGRealtimeSettings
// 查询 Realtime 配置信息，包括冻结状态，连接数量、消息频率、消息大小等设置
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
func (c *Client) DescribePGRealtimeSettingsWithContext(ctx context.Context, request *DescribePGRealtimeSettingsRequest) (response *DescribePGRealtimeSettingsResponse, err error) {
    if request == nil {
        request = NewDescribePGRealtimeSettingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePGRealtimeSettings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePGRealtimeSettings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePGRealtimeSettingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePGUserMigrationRequest() (request *DescribePGUserMigrationRequest) {
    request = &DescribePGUserMigrationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePGUserMigration")
    
    
    return
}

func NewDescribePGUserMigrationResponse() (response *DescribePGUserMigrationResponse) {
    response = &DescribePGUserMigrationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePGUserMigration
// 本接口（DescribePGUserMigration）用于查询目标环境指定 migration 详情。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) DescribePGUserMigration(request *DescribePGUserMigrationRequest) (response *DescribePGUserMigrationResponse, err error) {
    return c.DescribePGUserMigrationWithContext(context.Background(), request)
}

// DescribePGUserMigration
// 本接口（DescribePGUserMigration）用于查询目标环境指定 migration 详情。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) DescribePGUserMigrationWithContext(ctx context.Context, request *DescribePGUserMigrationRequest) (response *DescribePGUserMigrationResponse, err error) {
    if request == nil {
        request = NewDescribePGUserMigrationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePGUserMigration")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePGUserMigration require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePGUserMigrationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformAccountCircleRequest() (request *DescribePlatformAccountCircleRequest) {
    request = &DescribePlatformAccountCircleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformAccountCircle")
    
    
    return
}

func NewDescribePlatformAccountCircleResponse() (response *DescribePlatformAccountCircleResponse) {
    response = &DescribePlatformAccountCircleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformAccountCircle
// 查询平台版资源计费周期。
//
// 云开发平台版资源点都是按月结算的，每个月都有一定的抵扣额度。
//
// 
//
// 例如：
//
//   某个平台版在 2026-01-05 购买了3个月(到期时间: 2026-04-05)，则他可以在以下3个周期内，分别享有40000资源点的额度：
//
//   1. 2026-01-05 ~ 2026-02-05 23:59:59
//
//   2. 2026-02-06 ~ 2026-03-05 23:59:59
//
//   3. 2026-03-06 ~ 2026-04-05 23:59:59
//
// 
//
// 本接口，用于获取平台版当前属于哪个计费周期内。
//
// 
//
// 影响范围：只读查询，不影响平台版资源
//
// 使用场景：控制台资源用量页面/API 主动查询当前计费周期等
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformAccountCircle(request *DescribePlatformAccountCircleRequest) (response *DescribePlatformAccountCircleResponse, err error) {
    return c.DescribePlatformAccountCircleWithContext(context.Background(), request)
}

// DescribePlatformAccountCircle
// 查询平台版资源计费周期。
//
// 云开发平台版资源点都是按月结算的，每个月都有一定的抵扣额度。
//
// 
//
// 例如：
//
//   某个平台版在 2026-01-05 购买了3个月(到期时间: 2026-04-05)，则他可以在以下3个周期内，分别享有40000资源点的额度：
//
//   1. 2026-01-05 ~ 2026-02-05 23:59:59
//
//   2. 2026-02-06 ~ 2026-03-05 23:59:59
//
//   3. 2026-03-06 ~ 2026-04-05 23:59:59
//
// 
//
// 本接口，用于获取平台版当前属于哪个计费周期内。
//
// 
//
// 影响范围：只读查询，不影响平台版资源
//
// 使用场景：控制台资源用量页面/API 主动查询当前计费周期等
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformAccountCircleWithContext(ctx context.Context, request *DescribePlatformAccountCircleRequest) (response *DescribePlatformAccountCircleResponse, err error) {
    if request == nil {
        request = NewDescribePlatformAccountCircleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformAccountCircle")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformAccountCircle require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformAccountCircleResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformCreditsUsageRequest() (request *DescribePlatformCreditsUsageRequest) {
    request = &DescribePlatformCreditsUsageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformCreditsUsage")
    
    
    return
}

func NewDescribePlatformCreditsUsageResponse() (response *DescribePlatformCreditsUsageResponse) {
    response = &DescribePlatformCreditsUsageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformCreditsUsage
// 查询平台版本资源点模式下的资源点用量
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformCreditsUsage(request *DescribePlatformCreditsUsageRequest) (response *DescribePlatformCreditsUsageResponse, err error) {
    return c.DescribePlatformCreditsUsageWithContext(context.Background(), request)
}

// DescribePlatformCreditsUsage
// 查询平台版本资源点模式下的资源点用量
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformCreditsUsageWithContext(ctx context.Context, request *DescribePlatformCreditsUsageRequest) (response *DescribePlatformCreditsUsageResponse, err error) {
    if request == nil {
        request = NewDescribePlatformCreditsUsageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformCreditsUsage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformCreditsUsage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformCreditsUsageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformCreditsUsageDetailRequest() (request *DescribePlatformCreditsUsageDetailRequest) {
    request = &DescribePlatformCreditsUsageDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformCreditsUsageDetail")
    
    
    return
}

func NewDescribePlatformCreditsUsageDetailResponse() (response *DescribePlatformCreditsUsageDetailResponse) {
    response = &DescribePlatformCreditsUsageDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformCreditsUsageDetail
// 查询平台版资源点模式下的资源点用量及原始用量明细
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformCreditsUsageDetail(request *DescribePlatformCreditsUsageDetailRequest) (response *DescribePlatformCreditsUsageDetailResponse, err error) {
    return c.DescribePlatformCreditsUsageDetailWithContext(context.Background(), request)
}

// DescribePlatformCreditsUsageDetail
// 查询平台版资源点模式下的资源点用量及原始用量明细
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformCreditsUsageDetailWithContext(ctx context.Context, request *DescribePlatformCreditsUsageDetailRequest) (response *DescribePlatformCreditsUsageDetailResponse, err error) {
    if request == nil {
        request = NewDescribePlatformCreditsUsageDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformCreditsUsageDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformCreditsUsageDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformCreditsUsageDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformEnvUsageRequest() (request *DescribePlatformEnvUsageRequest) {
    request = &DescribePlatformEnvUsageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformEnvUsage")
    
    
    return
}

func NewDescribePlatformEnvUsageResponse() (response *DescribePlatformEnvUsageResponse) {
    response = &DescribePlatformEnvUsageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformEnvUsage
// 查询指定平台版（云开发）环境的资源使用情况。支持指定查询时间范围（起始/结束日期），按资源类型返回各资源指标的用量及用量明细（按天）。
//
// 用量信息包含：
//
// 资源点用量（Credits）：该指标/资源折算后的计费资源点数；
//
// 原始用量值（UsageValue）：如流量、调用次数、容量等实际用量；
//
// 原始用量单位（UsageUnit）：如次、Byte、MB、GBs、核秒、QPS 等；
//
// 按天用量明细（DailyUsageList）：包含每天日期、当日用量值及当日资源点。
//
// 影响范围 只读查询，不改变任何资源状态。
//
// 使用场景 控制台「用量」页面 / 开放 API 查询平台版环境用量。
//
// **数据实时性说明** 本接口返回的是已结算用量，并非秒级实时监控数据，各指标的更新粒度与数据延迟如下：
//
// 存储容量类指标（如 Capacity、EnvAllocatedCapacity、Storage）按"自然日"统计，通常在次日凌晨完成前一日核算后才刷新；查询当日的值往往还未最终结算或显示为预估/0，需次日才能查询到完整数据。
//
// 计算与调用类指标（如 Invocation、ReadRequests、WriteRequests、MemoryUse、Ccu、CPU、Mem 等）按小时聚合，隔天进行计算落库；查询范围的汇总值可能包含当日实时累计，而按天明细只包含已结算的历史完整日。
//
// 流量类指标（如 Flux、Outflow、CDN/CI 流量等）中，云存储、CDN 流量多按天结算，云函数外网出流量按小时，均存在最多约 1 天的对账延迟。
//
// 资源点（Credits）不是独立实时计数，而是由原始用量按 CreditsScale 换算而来，折算随底层原始指标一起更新；免费额度内的消耗通常显示为 0。
//
// 按天用量明细（DailyUsageList）只返回已结算的完整日数据，当前进行中的当日一般不会完整出现在列表中；而指标层级的汇总字段 UsageValue 可能已包含当日实时累计，二者统计口径不同，不能简单相加比对。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformEnvUsage(request *DescribePlatformEnvUsageRequest) (response *DescribePlatformEnvUsageResponse, err error) {
    return c.DescribePlatformEnvUsageWithContext(context.Background(), request)
}

// DescribePlatformEnvUsage
// 查询指定平台版（云开发）环境的资源使用情况。支持指定查询时间范围（起始/结束日期），按资源类型返回各资源指标的用量及用量明细（按天）。
//
// 用量信息包含：
//
// 资源点用量（Credits）：该指标/资源折算后的计费资源点数；
//
// 原始用量值（UsageValue）：如流量、调用次数、容量等实际用量；
//
// 原始用量单位（UsageUnit）：如次、Byte、MB、GBs、核秒、QPS 等；
//
// 按天用量明细（DailyUsageList）：包含每天日期、当日用量值及当日资源点。
//
// 影响范围 只读查询，不改变任何资源状态。
//
// 使用场景 控制台「用量」页面 / 开放 API 查询平台版环境用量。
//
// **数据实时性说明** 本接口返回的是已结算用量，并非秒级实时监控数据，各指标的更新粒度与数据延迟如下：
//
// 存储容量类指标（如 Capacity、EnvAllocatedCapacity、Storage）按"自然日"统计，通常在次日凌晨完成前一日核算后才刷新；查询当日的值往往还未最终结算或显示为预估/0，需次日才能查询到完整数据。
//
// 计算与调用类指标（如 Invocation、ReadRequests、WriteRequests、MemoryUse、Ccu、CPU、Mem 等）按小时聚合，隔天进行计算落库；查询范围的汇总值可能包含当日实时累计，而按天明细只包含已结算的历史完整日。
//
// 流量类指标（如 Flux、Outflow、CDN/CI 流量等）中，云存储、CDN 流量多按天结算，云函数外网出流量按小时，均存在最多约 1 天的对账延迟。
//
// 资源点（Credits）不是独立实时计数，而是由原始用量按 CreditsScale 换算而来，折算随底层原始指标一起更新；免费额度内的消耗通常显示为 0。
//
// 按天用量明细（DailyUsageList）只返回已结算的完整日数据，当前进行中的当日一般不会完整出现在列表中；而指标层级的汇总字段 UsageValue 可能已包含当日实时累计，二者统计口径不同，不能简单相加比对。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE_RESOURCEEXPIRED = "ResourceUnavailable.ResourceExpired"
func (c *Client) DescribePlatformEnvUsageWithContext(ctx context.Context, request *DescribePlatformEnvUsageRequest) (response *DescribePlatformEnvUsageResponse, err error) {
    if request == nil {
        request = NewDescribePlatformEnvUsageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformEnvUsage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformEnvUsage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformEnvUsageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformHTTPServiceCachePurgeTaskRequest() (request *DescribePlatformHTTPServiceCachePurgeTaskRequest) {
    request = &DescribePlatformHTTPServiceCachePurgeTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformHTTPServiceCachePurgeTask")
    
    
    return
}

func NewDescribePlatformHTTPServiceCachePurgeTaskResponse() (response *DescribePlatformHTTPServiceCachePurgeTaskResponse) {
    response = &DescribePlatformHTTPServiceCachePurgeTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformHTTPServiceCachePurgeTask
// 本接口DescribePlatformHTTPServiceCachePurgeTask为只读查询，不修改任何缓存或平台资源，仅返回指定平台下域名缓存刷新任务的状态与时间等信息。通过PurgePlatformHTTPServiceCache清除域名缓存后，可通过此接口传入任务id可查询清除任务状态、时间、缓存类型等信息。也可通过此接口查询历史任务记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) DescribePlatformHTTPServiceCachePurgeTask(request *DescribePlatformHTTPServiceCachePurgeTaskRequest) (response *DescribePlatformHTTPServiceCachePurgeTaskResponse, err error) {
    return c.DescribePlatformHTTPServiceCachePurgeTaskWithContext(context.Background(), request)
}

// DescribePlatformHTTPServiceCachePurgeTask
// 本接口DescribePlatformHTTPServiceCachePurgeTask为只读查询，不修改任何缓存或平台资源，仅返回指定平台下域名缓存刷新任务的状态与时间等信息。通过PurgePlatformHTTPServiceCache清除域名缓存后，可通过此接口传入任务id可查询清除任务状态、时间、缓存类型等信息。也可通过此接口查询历史任务记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) DescribePlatformHTTPServiceCachePurgeTaskWithContext(ctx context.Context, request *DescribePlatformHTTPServiceCachePurgeTaskRequest) (response *DescribePlatformHTTPServiceCachePurgeTaskResponse, err error) {
    if request == nil {
        request = NewDescribePlatformHTTPServiceCachePurgeTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformHTTPServiceCachePurgeTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformHTTPServiceCachePurgeTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformHTTPServiceCachePurgeTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformHTTPServiceRouteRequest() (request *DescribePlatformHTTPServiceRouteRequest) {
    request = &DescribePlatformHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatformHTTPServiceRoute")
    
    
    return
}

func NewDescribePlatformHTTPServiceRouteResponse() (response *DescribePlatformHTTPServiceRouteResponse) {
    response = &DescribePlatformHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformHTTPServiceRoute
// 本接口DescribeHTTPServiceRoute用于查询平台版下HTTP访问服务路由信息。可通过Filters过滤。如果不存在不会返回错误。HTTP访问服务提供了默认域名，通过本接口可直接获取默认域名。前置需已开通 HTTP 访问服务；调用CreateHTTPServiceRoute或者ModifyHTTPServiceRoute后可使用本接口查询创建或者修改结果
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribePlatformHTTPServiceRoute(request *DescribePlatformHTTPServiceRouteRequest) (response *DescribePlatformHTTPServiceRouteResponse, err error) {
    return c.DescribePlatformHTTPServiceRouteWithContext(context.Background(), request)
}

// DescribePlatformHTTPServiceRoute
// 本接口DescribeHTTPServiceRoute用于查询平台版下HTTP访问服务路由信息。可通过Filters过滤。如果不存在不会返回错误。HTTP访问服务提供了默认域名，通过本接口可直接获取默认域名。前置需已开通 HTTP 访问服务；调用CreateHTTPServiceRoute或者ModifyHTTPServiceRoute后可使用本接口查询创建或者修改结果
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribePlatformHTTPServiceRouteWithContext(ctx context.Context, request *DescribePlatformHTTPServiceRouteRequest) (response *DescribePlatformHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewDescribePlatformHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatformHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformsRequest() (request *DescribePlatformsRequest) {
    request = &DescribePlatformsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribePlatforms")
    
    
    return
}

func NewDescribePlatformsResponse() (response *DescribePlatformsResponse) {
    response = &DescribePlatformsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatforms
// 查询平台版资源信息列表，返回信息包括
//
// 
//
// 1.平台版基础信息如资源id，所属地域等;
//
// 2.计费相关信息如：购买/过期时间，资源规格，计费状态等; 
//
// 3.底层资源信息如：存储，日志，静态托管等资源信息等;
//
// 
//
// 入参支持platformIds，可查询指定平台版套餐信息
//
// 
//
// 影响范围：查询接口，返回当前用户账号下平台版资源信息
//
// 使用场景：控制台展示平台版套餐信息/查平台版资源详情/资源状态
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribePlatforms(request *DescribePlatformsRequest) (response *DescribePlatformsResponse, err error) {
    return c.DescribePlatformsWithContext(context.Background(), request)
}

// DescribePlatforms
// 查询平台版资源信息列表，返回信息包括
//
// 
//
// 1.平台版基础信息如资源id，所属地域等;
//
// 2.计费相关信息如：购买/过期时间，资源规格，计费状态等; 
//
// 3.底层资源信息如：存储，日志，静态托管等资源信息等;
//
// 
//
// 入参支持platformIds，可查询指定平台版套餐信息
//
// 
//
// 影响范围：查询接口，返回当前用户账号下平台版资源信息
//
// 使用场景：控制台展示平台版套餐信息/查平台版资源详情/资源状态
//
// 可能返回的错误码:
//  FAILEDOPERATION_THIRDSERVICEERROR = "FailedOperation.ThirdServiceError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASE = "InternalError.Database"
//  INTERNALERROR_TIMEOUT = "InternalError.Timeout"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) DescribePlatformsWithContext(ctx context.Context, request *DescribePlatformsRequest) (response *DescribePlatformsResponse, err error) {
    if request == nil {
        request = NewDescribePlatformsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribePlatforms")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatforms require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeQuotaDataRequest() (request *DescribeQuotaDataRequest) {
    request = &DescribeQuotaDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeQuotaData")
    
    
    return
}

func NewDescribeQuotaDataResponse() (response *DescribeQuotaDataResponse) {
    response = &DescribeQuotaDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeQuotaData
// 查询指定指标的配额使用量
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeQuotaData(request *DescribeQuotaDataRequest) (response *DescribeQuotaDataResponse, err error) {
    return c.DescribeQuotaDataWithContext(context.Background(), request)
}

// DescribeQuotaData
// 查询指定指标的配额使用量
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeQuotaDataWithContext(ctx context.Context, request *DescribeQuotaDataRequest) (response *DescribeQuotaDataResponse, err error) {
    if request == nil {
        request = NewDescribeQuotaDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeQuotaData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeQuotaData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeQuotaDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeResourcePermissionRequest() (request *DescribeResourcePermissionRequest) {
    request = &DescribeResourcePermissionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeResourcePermission")
    
    
    return
}

func NewDescribeResourcePermissionResponse() (response *DescribeResourcePermissionResponse) {
    response = &DescribeResourcePermissionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeResourcePermission
// 查询资源基础权限。
//
// 
//
// 查询云函数、云存储和数据库表的基础权限配置。支持单个资源查询和批量查询。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTEXIST = "ResourceNotFound.ResourceNotExist"
func (c *Client) DescribeResourcePermission(request *DescribeResourcePermissionRequest) (response *DescribeResourcePermissionResponse, err error) {
    return c.DescribeResourcePermissionWithContext(context.Background(), request)
}

// DescribeResourcePermission
// 查询资源基础权限。
//
// 
//
// 查询云函数、云存储和数据库表的基础权限配置。支持单个资源查询和批量查询。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTEXIST = "ResourceNotFound.ResourceNotExist"
func (c *Client) DescribeResourcePermissionWithContext(ctx context.Context, request *DescribeResourcePermissionRequest) (response *DescribeResourcePermissionResponse, err error) {
    if request == nil {
        request = NewDescribeResourcePermissionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeResourcePermission")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeResourcePermission require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeResourcePermissionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSafeRuleRequest() (request *DescribeSafeRuleRequest) {
    request = &DescribeSafeRuleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeSafeRule")
    
    
    return
}

func NewDescribeSafeRuleResponse() (response *DescribeSafeRuleResponse) {
    response = &DescribeSafeRuleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSafeRule
// 查询数据库安全规则。
//
// 安全规则，用于控制C端用户的访问权限。详见 [安全规则介绍](https://cloud.tencent.com/document/product/876/123478) 。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeSafeRule(request *DescribeSafeRuleRequest) (response *DescribeSafeRuleResponse, err error) {
    return c.DescribeSafeRuleWithContext(context.Background(), request)
}

// DescribeSafeRule
// 查询数据库安全规则。
//
// 安全规则，用于控制C端用户的访问权限。详见 [安全规则介绍](https://cloud.tencent.com/document/product/876/123478) 。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) DescribeSafeRuleWithContext(ctx context.Context, request *DescribeSafeRuleRequest) (response *DescribeSafeRuleResponse, err error) {
    if request == nil {
        request = NewDescribeSafeRuleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeSafeRule")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSafeRule require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSafeRuleResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeStaticStoreRequest() (request *DescribeStaticStoreRequest) {
    request = &DescribeStaticStoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeStaticStore")
    
    
    return
}

func NewDescribeStaticStoreResponse() (response *DescribeStaticStoreResponse) {
    response = &DescribeStaticStoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeStaticStore
// 查看当前环境下静态托管资源信息，根据返回结果判断静态资源的状态
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeStaticStore(request *DescribeStaticStoreRequest) (response *DescribeStaticStoreResponse, err error) {
    return c.DescribeStaticStoreWithContext(context.Background(), request)
}

// DescribeStaticStore
// 查看当前环境下静态托管资源信息，根据返回结果判断静态资源的状态
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DescribeStaticStoreWithContext(ctx context.Context, request *DescribeStaticStoreRequest) (response *DescribeStaticStoreResponse, err error) {
    if request == nil {
        request = NewDescribeStaticStoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeStaticStore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeStaticStore require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeStaticStoreResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTableRequest() (request *DescribeTableRequest) {
    request = &DescribeTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeTable")
    
    
    return
}

func NewDescribeTableResponse() (response *DescribeTableResponse) {
    response = &DescribeTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTable
// 本接口（DescribeTable）用于查询文档型数据库表的相关信息，包括索引等信息。
//
// 
//
// 接口入参中的 Tag 为文档型数据库的实例 Id，可以通过 [DescribeEnvs](https://cloud.tencent.com/document/api/876/34820) 接口返回的 EnvList[0].Databases[0].InstanceId 获取。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeTable(request *DescribeTableRequest) (response *DescribeTableResponse, err error) {
    return c.DescribeTableWithContext(context.Background(), request)
}

// DescribeTable
// 本接口（DescribeTable）用于查询文档型数据库表的相关信息，包括索引等信息。
//
// 
//
// 接口入参中的 Tag 为文档型数据库的实例 Id，可以通过 [DescribeEnvs](https://cloud.tencent.com/document/api/876/34820) 接口返回的 EnvList[0].Databases[0].InstanceId 获取。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeTableWithContext(ctx context.Context, request *DescribeTableRequest) (response *DescribeTableResponse, err error) {
    if request == nil {
        request = NewDescribeTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTableResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTablesRequest() (request *DescribeTablesRequest) {
    request = &DescribeTablesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeTables")
    
    
    return
}

func NewDescribeTablesResponse() (response *DescribeTablesResponse) {
    response = &DescribeTablesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTables
// 本接口(DescribeTables)用于查询文档型数据库所有表信息，包括表名、表中数据条数、表中数据量、索引个数及索引的大小等。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeTables(request *DescribeTablesRequest) (response *DescribeTablesResponse, err error) {
    return c.DescribeTablesWithContext(context.Background(), request)
}

// DescribeTables
// 本接口(DescribeTables)用于查询文档型数据库所有表信息，包括表名、表中数据条数、表中数据量、索引个数及索引的大小等。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeTablesWithContext(ctx context.Context, request *DescribeTablesRequest) (response *DescribeTablesResponse, err error) {
    if request == nil {
        request = NewDescribeTablesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeTables")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTables require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTablesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTaskResultRequest() (request *DescribeTaskResultRequest) {
    request = &DescribeTaskResultRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeTaskResult")
    
    
    return
}

func NewDescribeTaskResultResponse() (response *DescribeTaskResultResponse) {
    response = &DescribeTaskResultResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTaskResult
// 本接口（DescribeTaskResult）用于查询任务结果。
//
// 可能返回的错误码:
//  AUTHFAILURE_DATASOURCEOPERATIONAUTHFAILURE = "AuthFailure.DataSourceOperationAuthFailure"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_TASKNOTFOUND = "ResourceNotFound.TaskNotFound"
func (c *Client) DescribeTaskResult(request *DescribeTaskResultRequest) (response *DescribeTaskResultResponse, err error) {
    return c.DescribeTaskResultWithContext(context.Background(), request)
}

// DescribeTaskResult
// 本接口（DescribeTaskResult）用于查询任务结果。
//
// 可能返回的错误码:
//  AUTHFAILURE_DATASOURCEOPERATIONAUTHFAILURE = "AuthFailure.DataSourceOperationAuthFailure"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_TASKNOTFOUND = "ResourceNotFound.TaskNotFound"
func (c *Client) DescribeTaskResultWithContext(ctx context.Context, request *DescribeTaskResultRequest) (response *DescribeTaskResultResponse, err error) {
    if request == nil {
        request = NewDescribeTaskResultRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeTaskResult")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTaskResult require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTaskResultResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUserListRequest() (request *DescribeUserListRequest) {
    request = &DescribeUserListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DescribeUserList")
    
    
    return
}

func NewDescribeUserListResponse() (response *DescribeUserListResponse) {
    response = &DescribeUserListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUserList
// 查询tcb用户列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeUserList(request *DescribeUserListRequest) (response *DescribeUserListResponse, err error) {
    return c.DescribeUserListWithContext(context.Background(), request)
}

// DescribeUserList
// 查询tcb用户列表
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DescribeUserListWithContext(ctx context.Context, request *DescribeUserListRequest) (response *DescribeUserListResponse, err error) {
    if request == nil {
        request = NewDescribeUserListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DescribeUserList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUserList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUserListResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyEnvRequest() (request *DestroyEnvRequest) {
    request = &DestroyEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DestroyEnv")
    
    
    return
}

func NewDestroyEnvResponse() (response *DestroyEnvResponse) {
    response = &DestroyEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyEnv
// 本接口用于销毁云开发环境。
//
// 云开发环境遵循腾讯云包年包月预付费产品生命周期，因此环境销毁需要分两步：
//
// 1. 资源退费。此时会根据当前环境剩余有效期，自动退还相关费用(代金券不退)。退款后，环境进入隔离期。
//
// 2. 环境删除。环境在进入隔离期后15天会自动删除。也可以通过本接口，指定 IsForce=true 来强制删除隔离期环境。
//
// 
//
// **注意**⚠️
//
//   1. 环境退费后进入隔离期，则所有资源均无法访问，控制台无法操作和管理。
//
//   2. 环境被彻底删除后，所有数据均无法找回。请谨慎操作。
//
// 
//
// 可以通过接口 [tcb:DescribeBillingInfo](https://cloud.tencent.com/document/product/876/94390) 查询环境计费状态。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCEUNAVAILABLE_INVOICEAMOUNTLACK = "ResourceUnavailable.InvoiceAmountLack"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DestroyEnv(request *DestroyEnvRequest) (response *DestroyEnvResponse, err error) {
    return c.DestroyEnvWithContext(context.Background(), request)
}

// DestroyEnv
// 本接口用于销毁云开发环境。
//
// 云开发环境遵循腾讯云包年包月预付费产品生命周期，因此环境销毁需要分两步：
//
// 1. 资源退费。此时会根据当前环境剩余有效期，自动退还相关费用(代金券不退)。退款后，环境进入隔离期。
//
// 2. 环境删除。环境在进入隔离期后15天会自动删除。也可以通过本接口，指定 IsForce=true 来强制删除隔离期环境。
//
// 
//
// **注意**⚠️
//
//   1. 环境退费后进入隔离期，则所有资源均无法访问，控制台无法操作和管理。
//
//   2. 环境被彻底删除后，所有数据均无法找回。请谨慎操作。
//
// 
//
// 可以通过接口 [tcb:DescribeBillingInfo](https://cloud.tencent.com/document/product/876/94390) 查询环境计费状态。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCEUNAVAILABLE_INVOICEAMOUNTLACK = "ResourceUnavailable.InvoiceAmountLack"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DestroyEnvWithContext(ctx context.Context, request *DestroyEnvRequest) (response *DestroyEnvResponse, err error) {
    if request == nil {
        request = NewDestroyEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DestroyEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyEnvResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyMySQLRequest() (request *DestroyMySQLRequest) {
    request = &DestroyMySQLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DestroyMySQL")
    
    
    return
}

func NewDestroyMySQLResponse() (response *DestroyMySQLResponse) {
    response = &DestroyMySQLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyMySQL
// 本接口（DestroyMySQL）用于销毁Mysql。
//
// 
//
// 销毁后可以通过 [DescribeMySQLTaskStatus](https://cloud.tencent.com/document/api/876/128183) 接口查询销毁结果，如果 `Response.Data. Status = FAILED ` 表示销毁失败，可以重新调用销毁接口重试。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DestroyMySQL(request *DestroyMySQLRequest) (response *DestroyMySQLResponse, err error) {
    return c.DestroyMySQLWithContext(context.Background(), request)
}

// DestroyMySQL
// 本接口（DestroyMySQL）用于销毁Mysql。
//
// 
//
// 销毁后可以通过 [DescribeMySQLTaskStatus](https://cloud.tencent.com/document/api/876/128183) 接口查询销毁结果，如果 `Response.Data. Status = FAILED ` 表示销毁失败，可以重新调用销毁接口重试。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DestroyMySQLWithContext(ctx context.Context, request *DestroyMySQLRequest) (response *DestroyMySQLResponse, err error) {
    if request == nil {
        request = NewDestroyMySQLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DestroyMySQL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyMySQL require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyMySQLResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyPlatformEnvRequest() (request *DestroyPlatformEnvRequest) {
    request = &DestroyPlatformEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DestroyPlatformEnv")
    
    
    return
}

func NewDestroyPlatformEnvResponse() (response *DestroyPlatformEnvResponse) {
    response = &DestroyPlatformEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyPlatformEnv
// 用户可以调用本接口，删除平台版套餐下的指定平台版环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DestroyPlatformEnv(request *DestroyPlatformEnvRequest) (response *DestroyPlatformEnvResponse, err error) {
    return c.DestroyPlatformEnvWithContext(context.Background(), request)
}

// DestroyPlatformEnv
// 用户可以调用本接口，删除平台版套餐下的指定平台版环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATASOURCENOTEXIST = "FailedOperation.DataSourceNotExist"
func (c *Client) DestroyPlatformEnvWithContext(ctx context.Context, request *DestroyPlatformEnvRequest) (response *DestroyPlatformEnvResponse, err error) {
    if request == nil {
        request = NewDestroyPlatformEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DestroyPlatformEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyPlatformEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyPlatformEnvResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyStaticStoreRequest() (request *DestroyStaticStoreRequest) {
    request = &DestroyStaticStoreRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DestroyStaticStore")
    
    
    return
}

func NewDestroyStaticStoreResponse() (response *DestroyStaticStoreResponse) {
    response = &DestroyStaticStoreResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyStaticStore
// 销毁静态托管资源，该接口创建异步销毁任务，资源最终状态可从DestroyStaticStore接口查看
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DestroyStaticStore(request *DestroyStaticStoreRequest) (response *DestroyStaticStoreResponse, err error) {
    return c.DestroyStaticStoreWithContext(context.Background(), request)
}

// DestroyStaticStore
// 销毁静态托管资源，该接口创建异步销毁任务，资源最终状态可从DestroyStaticStore接口查看
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DestroyStaticStoreWithContext(ctx context.Context, request *DestroyStaticStoreRequest) (response *DestroyStaticStoreResponse, err error) {
    if request == nil {
        request = NewDestroyStaticStoreRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DestroyStaticStore")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyStaticStore require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyStaticStoreResponse()
    err = c.Send(request, response)
    return
}

func NewDownloadFunctionRequest() (request *DownloadFunctionRequest) {
    request = &DownloadFunctionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "DownloadFunction")
    
    
    return
}

func NewDownloadFunctionResponse() (response *DownloadFunctionResponse) {
    response = &DownloadFunctionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DownloadFunction
// 获取云函数地址并下载zip包
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DownloadFunction(request *DownloadFunctionRequest) (response *DownloadFunctionResponse, err error) {
    return c.DownloadFunctionWithContext(context.Background(), request)
}

// DownloadFunction
// 获取云函数地址并下载zip包
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) DownloadFunctionWithContext(ctx context.Context, request *DownloadFunctionRequest) (response *DownloadFunctionResponse, err error) {
    if request == nil {
        request = NewDownloadFunctionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "DownloadFunction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DownloadFunction require credential")
    }

    request.SetContext(ctx)
    
    response = NewDownloadFunctionResponse()
    err = c.Send(request, response)
    return
}

func NewEnablePGDocumentExtRequest() (request *EnablePGDocumentExtRequest) {
    request = &EnablePGDocumentExtRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "EnablePGDocumentExt")
    
    
    return
}

func NewEnablePGDocumentExtResponse() (response *EnablePGDocumentExtResponse) {
    response = &EnablePGDocumentExtResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// EnablePGDocumentExt
// 当前环境下开启 Postgresql 数据库文档插件能力，开启后会在指定  EnvId 的 PostgreSQL 实例下自动生成  pgdoc schema 以提供文档能力，不会额外产生费用，可以云开发控制或云 API 开启使用。
//
// 当前支持地域已环境开通时所在地域为准。
//
// 可能返回的错误码:
//  AUTHFAILURE_DATASOURCEOPERATIONAUTHFAILURE = "AuthFailure.DataSourceOperationAuthFailure"
//  FAILEDOPERATION_DOCUMENTDEPENDENCYFILESMISSING = "FailedOperation.DocumentDependencyFilesMissing"
//  FAILEDOPERATION_DOCUMENTEXTENSIONFILESMISSING = "FailedOperation.DocumentExtensionFilesMissing"
//  FAILEDOPERATION_DOCUMENTEXTENSIONUNAVAILABLE = "FailedOperation.DocumentExtensionUnavailable"
//  FAILEDOPERATION_DOCUMENTFLEXDBCOEXISTENCE = "FailedOperation.DocumentFlexdbCoexistence"
//  FAILEDOPERATION_DOCUMENTLIBRARYUNAVAILABLE = "FailedOperation.DocumentLibraryUnavailable"
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  FAILEDOPERATION_PGCONNECTERROR = "FailedOperation.PGConnectError"
//  FAILEDOPERATION_PGEXECUTESQLERROR = "FailedOperation.PGExecuteSqlError"
//  FAILEDOPERATION_PLATFORMERROR = "FailedOperation.PlatformError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_RESOURCEALREADYEXISTS = "OperationDenied.ResourceAlreadyExists"
//  OPERATIONDENIED_RESOURCEDEPENDED = "OperationDenied.ResourceDepended"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_ROLENOTFOUND = "ResourceNotFound.RoleNotFound"
func (c *Client) EnablePGDocumentExt(request *EnablePGDocumentExtRequest) (response *EnablePGDocumentExtResponse, err error) {
    return c.EnablePGDocumentExtWithContext(context.Background(), request)
}

// EnablePGDocumentExt
// 当前环境下开启 Postgresql 数据库文档插件能力，开启后会在指定  EnvId 的 PostgreSQL 实例下自动生成  pgdoc schema 以提供文档能力，不会额外产生费用，可以云开发控制或云 API 开启使用。
//
// 当前支持地域已环境开通时所在地域为准。
//
// 可能返回的错误码:
//  AUTHFAILURE_DATASOURCEOPERATIONAUTHFAILURE = "AuthFailure.DataSourceOperationAuthFailure"
//  FAILEDOPERATION_DOCUMENTDEPENDENCYFILESMISSING = "FailedOperation.DocumentDependencyFilesMissing"
//  FAILEDOPERATION_DOCUMENTEXTENSIONFILESMISSING = "FailedOperation.DocumentExtensionFilesMissing"
//  FAILEDOPERATION_DOCUMENTEXTENSIONUNAVAILABLE = "FailedOperation.DocumentExtensionUnavailable"
//  FAILEDOPERATION_DOCUMENTFLEXDBCOEXISTENCE = "FailedOperation.DocumentFlexdbCoexistence"
//  FAILEDOPERATION_DOCUMENTLIBRARYUNAVAILABLE = "FailedOperation.DocumentLibraryUnavailable"
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  FAILEDOPERATION_PGCONNECTERROR = "FailedOperation.PGConnectError"
//  FAILEDOPERATION_PGEXECUTESQLERROR = "FailedOperation.PGExecuteSqlError"
//  FAILEDOPERATION_PLATFORMERROR = "FailedOperation.PlatformError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_RESOURCEALREADYEXISTS = "OperationDenied.ResourceAlreadyExists"
//  OPERATIONDENIED_RESOURCEDEPENDED = "OperationDenied.ResourceDepended"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_ROLENOTFOUND = "ResourceNotFound.RoleNotFound"
func (c *Client) EnablePGDocumentExtWithContext(ctx context.Context, request *EnablePGDocumentExtRequest) (response *EnablePGDocumentExtResponse, err error) {
    if request == nil {
        request = NewEnablePGDocumentExtRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "EnablePGDocumentExt")
    
    if c.GetCredential() == nil {
        return nil, errors.New("EnablePGDocumentExt require credential")
    }

    request.SetContext(ctx)
    
    response = NewEnablePGDocumentExtResponse()
    err = c.Send(request, response)
    return
}

func NewExecutePGSqlRequest() (request *ExecutePGSqlRequest) {
    request = &ExecutePGSqlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ExecutePGSql")
    
    
    return
}

func NewExecutePGSqlResponse() (response *ExecutePGSqlResponse) {
    response = &ExecutePGSqlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExecutePGSql
// 在Postgres数据库上执行SQL
//
// 可能返回的错误码:
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  FAILEDOPERATION_PGCONNECTERROR = "FailedOperation.PGConnectError"
//  FAILEDOPERATION_PGEXECUTESQLERROR = "FailedOperation.PGExecuteSqlError"
//  FAILEDOPERATION_PGRESULTTOOLARGE = "FailedOperation.PGResultTooLarge"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_ROLENOTFOUND = "ResourceNotFound.RoleNotFound"
func (c *Client) ExecutePGSql(request *ExecutePGSqlRequest) (response *ExecutePGSqlResponse, err error) {
    return c.ExecutePGSqlWithContext(context.Background(), request)
}

// ExecutePGSql
// 在Postgres数据库上执行SQL
//
// 可能返回的错误码:
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  FAILEDOPERATION_PGCONNECTERROR = "FailedOperation.PGConnectError"
//  FAILEDOPERATION_PGEXECUTESQLERROR = "FailedOperation.PGExecuteSqlError"
//  FAILEDOPERATION_PGRESULTTOOLARGE = "FailedOperation.PGResultTooLarge"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_ROLENOTFOUND = "ResourceNotFound.RoleNotFound"
func (c *Client) ExecutePGSqlWithContext(ctx context.Context, request *ExecutePGSqlRequest) (response *ExecutePGSqlResponse, err error) {
    if request == nil {
        request = NewExecutePGSqlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ExecutePGSql")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExecutePGSql require credential")
    }

    request.SetContext(ctx)
    
    response = NewExecutePGSqlResponse()
    err = c.Send(request, response)
    return
}

func NewGetFunctionRequest() (request *GetFunctionRequest) {
    request = &GetFunctionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "GetFunction")
    
    
    return
}

func NewGetFunctionResponse() (response *GetFunctionResponse) {
    response = &GetFunctionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetFunction
// 获取云函数详情
//
// 可能返回的错误码:
//  INTERNALERROR_SYSTEMFAIL = "InternalError.SystemFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) GetFunction(request *GetFunctionRequest) (response *GetFunctionResponse, err error) {
    return c.GetFunctionWithContext(context.Background(), request)
}

// GetFunction
// 获取云函数详情
//
// 可能返回的错误码:
//  INTERNALERROR_SYSTEMFAIL = "InternalError.SystemFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) GetFunctionWithContext(ctx context.Context, request *GetFunctionRequest) (response *GetFunctionResponse, err error) {
    if request == nil {
        request = NewGetFunctionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "GetFunction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetFunction require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetFunctionResponse()
    err = c.Send(request, response)
    return
}

func NewGetProvidersRequest() (request *GetProvidersRequest) {
    request = &GetProvidersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "GetProviders")
    
    
    return
}

func NewGetProvidersResponse() (response *GetProvidersResponse) {
    response = &GetProvidersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetProviders
// 查询指定云开发环境下的身份认证源列表。返回该环境已配置的所有身份认证源信息，包括第三方登录（OAuth、OIDC、SAML）、微信小程序登录、自定义登录和邮箱登录等。返回结果包含认证源基本信息、关联应用、配置状态及启用情况。若自定义登录或邮箱登录的身份源尚未创建，接口会自动追加一个默认关闭状态的身份源记录。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) GetProviders(request *GetProvidersRequest) (response *GetProvidersResponse, err error) {
    return c.GetProvidersWithContext(context.Background(), request)
}

// GetProviders
// 查询指定云开发环境下的身份认证源列表。返回该环境已配置的所有身份认证源信息，包括第三方登录（OAuth、OIDC、SAML）、微信小程序登录、自定义登录和邮箱登录等。返回结果包含认证源基本信息、关联应用、配置状态及启用情况。若自定义登录或邮箱登录的身份源尚未创建，接口会自动追加一个默认关闭状态的身份源记录。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) GetProvidersWithContext(ctx context.Context, request *GetProvidersRequest) (response *GetProvidersResponse, err error) {
    if request == nil {
        request = NewGetProvidersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "GetProviders")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetProviders require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetProvidersResponse()
    err = c.Send(request, response)
    return
}

func NewListFunctionsRequest() (request *ListFunctionsRequest) {
    request = &ListFunctionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ListFunctions")
    
    
    return
}

func NewListFunctionsResponse() (response *ListFunctionsResponse) {
    response = &ListFunctionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListFunctions
// 该接口根据传入的查询参数返回相关函数信息。
//
// 可能返回的错误码:
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_FUNCTION = "InternalError.Function"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INTERNALERROR_SYSTEMFAIL = "InternalError.SystemFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ListFunctions(request *ListFunctionsRequest) (response *ListFunctionsResponse, err error) {
    return c.ListFunctionsWithContext(context.Background(), request)
}

// ListFunctions
// 该接口根据传入的查询参数返回相关函数信息。
//
// 可能返回的错误码:
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_FUNCTION = "InternalError.Function"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INTERNALERROR_SYSTEMFAIL = "InternalError.SystemFail"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ListFunctionsWithContext(ctx context.Context, request *ListFunctionsRequest) (response *ListFunctionsResponse, err error) {
    if request == nil {
        request = NewListFunctionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ListFunctions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListFunctions require credential")
    }

    request.SetContext(ctx)
    
    response = NewListFunctionsResponse()
    err = c.Send(request, response)
    return
}

func NewListPGUserMigrationsRequest() (request *ListPGUserMigrationsRequest) {
    request = &ListPGUserMigrationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ListPGUserMigrations")
    
    
    return
}

func NewListPGUserMigrationsResponse() (response *ListPGUserMigrationsResponse) {
    response = &ListPGUserMigrationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListPGUserMigrations
// 本接口（ListPGUserMigrations）用于查询目标环境已应用的用户 migration 列表。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) ListPGUserMigrations(request *ListPGUserMigrationsRequest) (response *ListPGUserMigrationsResponse, err error) {
    return c.ListPGUserMigrationsWithContext(context.Background(), request)
}

// ListPGUserMigrations
// 本接口（ListPGUserMigrations）用于查询目标环境已应用的用户 migration 列表。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) ListPGUserMigrationsWithContext(ctx context.Context, request *ListPGUserMigrationsRequest) (response *ListPGUserMigrationsResponse, err error) {
    if request == nil {
        request = NewListPGUserMigrationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ListPGUserMigrations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListPGUserMigrations require credential")
    }

    request.SetContext(ctx)
    
    response = NewListPGUserMigrationsResponse()
    err = c.Send(request, response)
    return
}

func NewListTablesRequest() (request *ListTablesRequest) {
    request = &ListTablesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ListTables")
    
    
    return
}

func NewListTablesResponse() (response *ListTablesResponse) {
    response = &ListTablesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListTables
// 本接口(ListTables)用于查询文档型数据库所有表信息，包括表名、表中数据条数、表中数据量、索引个数及索引的大小等。
//
// 
//
// 该接口跟 [DescribeTables](https://cloud.tencent.com/document/api/876/127962) 接口功能一致，后续该接口可能会下线，请使用 [DescribeTable](https://cloud.tencent.com/document/api/876/127962)接口。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ListTables(request *ListTablesRequest) (response *ListTablesResponse, err error) {
    return c.ListTablesWithContext(context.Background(), request)
}

// ListTables
// 本接口(ListTables)用于查询文档型数据库所有表信息，包括表名、表中数据条数、表中数据量、索引个数及索引的大小等。
//
// 
//
// 该接口跟 [DescribeTables](https://cloud.tencent.com/document/api/876/127962) 接口功能一致，后续该接口可能会下线，请使用 [DescribeTable](https://cloud.tencent.com/document/api/876/127962)接口。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFREADREQUESTQUOTA = "LimitExceeded.OutOfReadRequestQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ListTablesWithContext(ctx context.Context, request *ListTablesRequest) (response *ListTablesResponse, err error) {
    if request == nil {
        request = NewListTablesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ListTables")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListTables require credential")
    }

    request.SetContext(ctx)
    
    response = NewListTablesResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAIModelStatusRequest() (request *ModifyAIModelStatusRequest) {
    request = &ModifyAIModelStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyAIModelStatus")
    
    
    return
}

func NewModifyAIModelStatusResponse() (response *ModifyAIModelStatusResponse) {
    response = &ModifyAIModelStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAIModelStatus
// 启停AI模型，只支持内置分组 cloudbase 和 hunyuan-image
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) ModifyAIModelStatus(request *ModifyAIModelStatusRequest) (response *ModifyAIModelStatusResponse, err error) {
    return c.ModifyAIModelStatusWithContext(context.Background(), request)
}

// ModifyAIModelStatus
// 启停AI模型，只支持内置分组 cloudbase 和 hunyuan-image
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) ModifyAIModelStatusWithContext(ctx context.Context, request *ModifyAIModelStatusRequest) (response *ModifyAIModelStatusResponse, err error) {
    if request == nil {
        request = NewModifyAIModelStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyAIModelStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAIModelStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAIModelStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAuthConfigRequest() (request *ModifyAuthConfigRequest) {
    request = &ModifyAuthConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyAuthConfig")
    
    
    return
}

func NewModifyAuthConfigResponse() (response *ModifyAuthConfigResponse) {
    response = &ModifyAuthConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAuthConfig
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-增量修改当前环境Auth服务配置(PATCH语义，未传字段保持不变)
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ModifyAuthConfig(request *ModifyAuthConfigRequest) (response *ModifyAuthConfigResponse, err error) {
    return c.ModifyAuthConfigWithContext(context.Background(), request)
}

// ModifyAuthConfig
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-增量修改当前环境Auth服务配置(PATCH语义，未传字段保持不变)
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ModifyAuthConfigWithContext(ctx context.Context, request *ModifyAuthConfigRequest) (response *ModifyAuthConfigResponse, err error) {
    if request == nil {
        request = NewModifyAuthConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyAuthConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAuthConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAuthConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAuthEmailTemplateRequest() (request *ModifyAuthEmailTemplateRequest) {
    request = &ModifyAuthEmailTemplateRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyAuthEmailTemplate")
    
    
    return
}

func NewModifyAuthEmailTemplateResponse() (response *ModifyAuthEmailTemplateResponse) {
    response = &ModifyAuthEmailTemplateResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAuthEmailTemplate
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-把指定Auth邮件模板正文置空以恢复内置默认模板
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ModifyAuthEmailTemplate(request *ModifyAuthEmailTemplateRequest) (response *ModifyAuthEmailTemplateResponse, err error) {
    return c.ModifyAuthEmailTemplateWithContext(context.Background(), request)
}

// ModifyAuthEmailTemplate
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-把指定Auth邮件模板正文置空以恢复内置默认模板
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ModifyAuthEmailTemplateWithContext(ctx context.Context, request *ModifyAuthEmailTemplateRequest) (response *ModifyAuthEmailTemplateResponse, err error) {
    if request == nil {
        request = NewModifyAuthEmailTemplateRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyAuthEmailTemplate")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAuthEmailTemplate require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAuthEmailTemplateResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAuthUserRequest() (request *ModifyAuthUserRequest) {
    request = &ModifyAuthUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyAuthUser")
    
    
    return
}

func NewModifyAuthUserResponse() (response *ModifyAuthUserResponse) {
    response = &ModifyAuthUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-更新认证用户，支持增量PATCH语义、封禁/解封
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) ModifyAuthUser(request *ModifyAuthUserRequest) (response *ModifyAuthUserResponse, err error) {
    return c.ModifyAuthUserWithContext(context.Background(), request)
}

// ModifyAuthUser
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-更新认证用户，支持增量PATCH语义、封禁/解封
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PASSWORDNOTVALID = "InvalidParameter.PasswordNotValid"
//  INVALIDPARAMETER_USERALREADYEXISTS = "InvalidParameter.UserAlreadyExists"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) ModifyAuthUserWithContext(ctx context.Context, request *ModifyAuthUserRequest) (response *ModifyAuthUserResponse, err error) {
    if request == nil {
        request = NewModifyAuthUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyAuthUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAuthUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAuthUserResponse()
    err = c.Send(request, response)
    return
}

func NewModifyClientRequest() (request *ModifyClientRequest) {
    request = &ModifyClientRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyClient")
    
    
    return
}

func NewModifyClientResponse() (response *ModifyClientResponse) {
    response = &ModifyClientResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyClient
// 修改客户端配置。采用增量更新策略，仅更新请求中传入的非空字段，未传入的字段保持原值不变。支持修改客户端基本信息（名称、图标、描述、主页地址）、安全域名、允许的 Scope 列表、Token 有效期、会话控制策略及启用状态等配置。
//
// Id、Secret、CreatedAt、Meta 等字段在该接口中不可修改，当客户端 ID 等于环境 ID 且客户端尚未创建时，将自动创建默认客户端配置。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyClient(request *ModifyClientRequest) (response *ModifyClientResponse, err error) {
    return c.ModifyClientWithContext(context.Background(), request)
}

// ModifyClient
// 修改客户端配置。采用增量更新策略，仅更新请求中传入的非空字段，未传入的字段保持原值不变。支持修改客户端基本信息（名称、图标、描述、主页地址）、安全域名、允许的 Scope 列表、Token 有效期、会话控制策略及启用状态等配置。
//
// Id、Secret、CreatedAt、Meta 等字段在该接口中不可修改，当客户端 ID 等于环境 ID 且客户端尚未创建时，将自动创建默认客户端配置。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyClientWithContext(ctx context.Context, request *ModifyClientRequest) (response *ModifyClientResponse, err error) {
    if request == nil {
        request = NewModifyClientRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyClient")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyClient require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyClientResponse()
    err = c.Send(request, response)
    return
}

func NewModifyClsTopicRequest() (request *ModifyClsTopicRequest) {
    request = &ModifyClsTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyClsTopic")
    
    
    return
}

func NewModifyClsTopicResponse() (response *ModifyClsTopicResponse) {
    response = &ModifyClsTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyClsTopic
// 修改日志主题
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  LIMITEXCEEDED_REQUEST = "LimitExceeded.Request"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyClsTopic(request *ModifyClsTopicRequest) (response *ModifyClsTopicResponse, err error) {
    return c.ModifyClsTopicWithContext(context.Background(), request)
}

// ModifyClsTopic
// 修改日志主题
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CONCURRENT = "LimitExceeded.Concurrent"
//  LIMITEXCEEDED_REQUEST = "LimitExceeded.Request"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyClsTopicWithContext(ctx context.Context, request *ModifyClsTopicRequest) (response *ModifyClsTopicResponse, err error) {
    if request == nil {
        request = NewModifyClsTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyClsTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyClsTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyClsTopicResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCustomAuthProviderRequest() (request *ModifyCustomAuthProviderRequest) {
    request = &ModifyCustomAuthProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyCustomAuthProvider")
    
    
    return
}

func NewModifyCustomAuthProviderResponse() (response *ModifyCustomAuthProviderResponse) {
    response = &ModifyCustomAuthProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-增量修改自定义OAuth Provider(PATCH语义)。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源可使用AuthV3版本的[修改第三方身份源](https://cloud.tencent.com/document/api/876/129350)接口来修改。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_CUSTOMPROVIDERNOTEXISTS = "ResourceNotFound.CustomProviderNotExists"
func (c *Client) ModifyCustomAuthProvider(request *ModifyCustomAuthProviderRequest) (response *ModifyCustomAuthProviderResponse, err error) {
    return c.ModifyCustomAuthProviderWithContext(context.Background(), request)
}

// ModifyCustomAuthProvider
// [身份认证v4](https://docs.cloudbase.net/authentication-v4/introduce)-增量修改自定义OAuth Provider(PATCH语义)。
//
// 注：微信小程序、微信公众号、微信开放平台、钉钉和飞书的身份源可使用AuthV3版本的[修改第三方身份源](https://cloud.tencent.com/document/api/876/129350)接口来修改。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_CUSTOMPROVIDERNOTEXISTS = "ResourceNotFound.CustomProviderNotExists"
func (c *Client) ModifyCustomAuthProviderWithContext(ctx context.Context, request *ModifyCustomAuthProviderRequest) (response *ModifyCustomAuthProviderResponse, err error) {
    if request == nil {
        request = NewModifyCustomAuthProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyCustomAuthProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCustomAuthProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCustomAuthProviderResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDatabaseACLRequest() (request *ModifyDatabaseACLRequest) {
    request = &ModifyDatabaseACLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyDatabaseACL")
    
    
    return
}

func NewModifyDatabaseACLResponse() (response *ModifyDatabaseACLResponse) {
    response = &ModifyDatabaseACLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDatabaseACL
// 本接口（ModifyDatabaseACL）用于修改文档型数据库权限。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE_FSACLJOBUNDONE = "ResourceInUse.FsACLJobUnDone"
func (c *Client) ModifyDatabaseACL(request *ModifyDatabaseACLRequest) (response *ModifyDatabaseACLResponse, err error) {
    return c.ModifyDatabaseACLWithContext(context.Background(), request)
}

// ModifyDatabaseACL
// 本接口（ModifyDatabaseACL）用于修改文档型数据库权限。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  RESOURCEINUSE_FSACLJOBUNDONE = "ResourceInUse.FsACLJobUnDone"
func (c *Client) ModifyDatabaseACLWithContext(ctx context.Context, request *ModifyDatabaseACLRequest) (response *ModifyDatabaseACLResponse, err error) {
    if request == nil {
        request = NewModifyDatabaseACLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyDatabaseACL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDatabaseACL require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDatabaseACLResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvRequest() (request *ModifyEnvRequest) {
    request = &ModifyEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyEnv")
    
    
    return
}

func NewModifyEnvResponse() (response *ModifyEnvResponse) {
    response = &ModifyEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnv
// 更新环境信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) ModifyEnv(request *ModifyEnvRequest) (response *ModifyEnvResponse, err error) {
    return c.ModifyEnvWithContext(context.Background(), request)
}

// ModifyEnv
// 更新环境信息
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) ModifyEnvWithContext(ctx context.Context, request *ModifyEnvRequest) (response *ModifyEnvResponse, err error) {
    if request == nil {
        request = NewModifyEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvAccessControlRequest() (request *ModifyEnvAccessControlRequest) {
    request = &ModifyEnvAccessControlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyEnvAccessControl")
    
    
    return
}

func NewModifyEnvAccessControlResponse() (response *ModifyEnvAccessControlResponse) {
    response = &ModifyEnvAccessControlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnvAccessControl
// 云开发域名访问限制配置
//
// （1）影响指定环境下域名来源访问策略，包含公网与 VPC 白名单
//
// （2）可以通过配置 VPC 白名单指定放通特定 VPC 来源的请求
//
// （3）可以通过云开发控制台调用修改访问配置，修改后可通过查询接口核对生效配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_CHECKFEATUREPERMISSION = "FailedOperation.CheckFeaturePermission"
//  FAILEDOPERATION_QUERYVPC = "FailedOperation.QueryVPC"
//  FAILEDOPERATION_SAVEAUTHTOKEN = "FailedOperation.SaveAuthToken"
//  FAILEDOPERATION_SAVEVPCWHITELIST = "FailedOperation.SaveVPCWhiteList"
//  FAILEDOPERATION_UPDATEACCESSCONTROL = "FailedOperation.UpdateAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACCESSSOURCE = "InvalidParameter.AccessSource"
//  INVALIDPARAMETER_AUTHTOKEN = "InvalidParameter.AuthToken"
//  INVALIDPARAMETER_VPCWHITELIST = "InvalidParameter.VPCWhiteList"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
//  RESOURCENOTFOUND_VPC = "ResourceNotFound.VPC"
//  UNAUTHORIZEDOPERATION_VPCNOTOWNED = "UnauthorizedOperation.VPCNotOwned"
func (c *Client) ModifyEnvAccessControl(request *ModifyEnvAccessControlRequest) (response *ModifyEnvAccessControlResponse, err error) {
    return c.ModifyEnvAccessControlWithContext(context.Background(), request)
}

// ModifyEnvAccessControl
// 云开发域名访问限制配置
//
// （1）影响指定环境下域名来源访问策略，包含公网与 VPC 白名单
//
// （2）可以通过配置 VPC 白名单指定放通特定 VPC 来源的请求
//
// （3）可以通过云开发控制台调用修改访问配置，修改后可通过查询接口核对生效配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_CHECKFEATUREPERMISSION = "FailedOperation.CheckFeaturePermission"
//  FAILEDOPERATION_QUERYVPC = "FailedOperation.QueryVPC"
//  FAILEDOPERATION_SAVEAUTHTOKEN = "FailedOperation.SaveAuthToken"
//  FAILEDOPERATION_SAVEVPCWHITELIST = "FailedOperation.SaveVPCWhiteList"
//  FAILEDOPERATION_UPDATEACCESSCONTROL = "FailedOperation.UpdateAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACCESSSOURCE = "InvalidParameter.AccessSource"
//  INVALIDPARAMETER_AUTHTOKEN = "InvalidParameter.AuthToken"
//  INVALIDPARAMETER_VPCWHITELIST = "InvalidParameter.VPCWhiteList"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
//  RESOURCENOTFOUND_VPC = "ResourceNotFound.VPC"
//  UNAUTHORIZEDOPERATION_VPCNOTOWNED = "UnauthorizedOperation.VPCNotOwned"
func (c *Client) ModifyEnvAccessControlWithContext(ctx context.Context, request *ModifyEnvAccessControlRequest) (response *ModifyEnvAccessControlResponse, err error) {
    if request == nil {
        request = NewModifyEnvAccessControlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyEnvAccessControl")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnvAccessControl require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvAccessControlResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvExtraRequest() (request *ModifyEnvExtraRequest) {
    request = &ModifyEnvExtraRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyEnvExtra")
    
    
    return
}

func NewModifyEnvExtraResponse() (response *ModifyEnvExtraResponse) {
    response = &ModifyEnvExtraResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnvExtra
// 修改环境额外配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_CHECKFEATUREPERMISSION = "FailedOperation.CheckFeaturePermission"
//  FAILEDOPERATION_QUERYVPC = "FailedOperation.QueryVPC"
//  FAILEDOPERATION_SAVEAUTHTOKEN = "FailedOperation.SaveAuthToken"
//  FAILEDOPERATION_SAVEVPCWHITELIST = "FailedOperation.SaveVPCWhiteList"
//  FAILEDOPERATION_UPDATEACCESSCONTROL = "FailedOperation.UpdateAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACCESSSOURCE = "InvalidParameter.AccessSource"
//  INVALIDPARAMETER_AUTHTOKEN = "InvalidParameter.AuthToken"
//  INVALIDPARAMETER_VPCWHITELIST = "InvalidParameter.VPCWhiteList"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
//  RESOURCENOTFOUND_VPC = "ResourceNotFound.VPC"
//  UNAUTHORIZEDOPERATION_VPCNOTOWNED = "UnauthorizedOperation.VPCNotOwned"
func (c *Client) ModifyEnvExtra(request *ModifyEnvExtraRequest) (response *ModifyEnvExtraResponse, err error) {
    return c.ModifyEnvExtraWithContext(context.Background(), request)
}

// ModifyEnvExtra
// 修改环境额外配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_CHECKFEATUREPERMISSION = "FailedOperation.CheckFeaturePermission"
//  FAILEDOPERATION_QUERYVPC = "FailedOperation.QueryVPC"
//  FAILEDOPERATION_SAVEAUTHTOKEN = "FailedOperation.SaveAuthToken"
//  FAILEDOPERATION_SAVEVPCWHITELIST = "FailedOperation.SaveVPCWhiteList"
//  FAILEDOPERATION_UPDATEACCESSCONTROL = "FailedOperation.UpdateAccessControl"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ACCESSSOURCE = "InvalidParameter.AccessSource"
//  INVALIDPARAMETER_AUTHTOKEN = "InvalidParameter.AuthToken"
//  INVALIDPARAMETER_VPCWHITELIST = "InvalidParameter.VPCWhiteList"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
//  OPERATIONDENIED_FREEPACKAGEDENIED = "OperationDenied.FreePackageDenied"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
//  RESOURCENOTFOUND_VPC = "ResourceNotFound.VPC"
//  UNAUTHORIZEDOPERATION_VPCNOTOWNED = "UnauthorizedOperation.VPCNotOwned"
func (c *Client) ModifyEnvExtraWithContext(ctx context.Context, request *ModifyEnvExtraRequest) (response *ModifyEnvExtraResponse, err error) {
    if request == nil {
        request = NewModifyEnvExtraRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyEnvExtra")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnvExtra require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvExtraResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvPlanRequest() (request *ModifyEnvPlanRequest) {
    request = &ModifyEnvPlanRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyEnvPlan")
    
    
    return
}

func NewModifyEnvPlanResponse() (response *ModifyEnvPlanResponse) {
    response = &ModifyEnvPlanResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnvPlan
// 本接口用于变更云开发环境套餐。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) ModifyEnvPlan(request *ModifyEnvPlanRequest) (response *ModifyEnvPlanResponse, err error) {
    return c.ModifyEnvPlanWithContext(context.Background(), request)
}

// ModifyEnvPlan
// 本接口用于变更云开发环境套餐。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) ModifyEnvPlanWithContext(ctx context.Context, request *ModifyEnvPlanRequest) (response *ModifyEnvPlanResponse, err error) {
    if request == nil {
        request = NewModifyEnvPlanRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyEnvPlan")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnvPlan require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvPlanResponse()
    err = c.Send(request, response)
    return
}

func NewModifyHTTPServiceRouteRequest() (request *ModifyHTTPServiceRouteRequest) {
    request = &ModifyHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyHTTPServiceRoute")
    
    
    return
}

func NewModifyHTTPServiceRouteResponse() (response *ModifyHTTPServiceRouteResponse) {
    response = &ModifyHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyHTTPServiceRoute
// 本接口ModifyHTTPServiceRoute用于修改HTTP访问服务路由。支持增量修改，对应字段不传参数则不修改
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAINPROCESSING = "OperationDenied.HTTPServiceDomainProcessing"
//  RESOURCENOTFOUND_HTTPSERVICERESOURCE = "ResourceNotFound.HTTPServiceResource"
func (c *Client) ModifyHTTPServiceRoute(request *ModifyHTTPServiceRouteRequest) (response *ModifyHTTPServiceRouteResponse, err error) {
    return c.ModifyHTTPServiceRouteWithContext(context.Background(), request)
}

// ModifyHTTPServiceRoute
// 本接口ModifyHTTPServiceRoute用于修改HTTP访问服务路由。支持增量修改，对应字段不传参数则不修改
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAINPROCESSING = "OperationDenied.HTTPServiceDomainProcessing"
//  RESOURCENOTFOUND_HTTPSERVICERESOURCE = "ResourceNotFound.HTTPServiceResource"
func (c *Client) ModifyHTTPServiceRouteWithContext(ctx context.Context, request *ModifyHTTPServiceRouteRequest) (response *ModifyHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewModifyHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewModifyLoginConfigRequest() (request *ModifyLoginConfigRequest) {
    request = &ModifyLoginConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyLoginConfig")
    
    
    return
}

func NewModifyLoginConfigResponse() (response *ModifyLoginConfigResponse) {
    response = &ModifyLoginConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyLoginConfig
// 修改指定云开发环境的登录策略配置。支持开启或关闭手机号短信登录、邮箱登录、用户名密码登录和匿名登录，同时可配置短信验证码发送通道、MFA 多因子认证和密码更新策略。
//
// 修改后立即生效，影响该环境下所有终端用户的登录行为。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyLoginConfig(request *ModifyLoginConfigRequest) (response *ModifyLoginConfigResponse, err error) {
    return c.ModifyLoginConfigWithContext(context.Background(), request)
}

// ModifyLoginConfig
// 修改指定云开发环境的登录策略配置。支持开启或关闭手机号短信登录、邮箱登录、用户名密码登录和匿名登录，同时可配置短信验证码发送通道、MFA 多因子认证和密码更新策略。
//
// 修改后立即生效，影响该环境下所有终端用户的登录行为。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyLoginConfigWithContext(ctx context.Context, request *ModifyLoginConfigRequest) (response *ModifyLoginConfigResponse, err error) {
    if request == nil {
        request = NewModifyLoginConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyLoginConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyLoginConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyLoginConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPGInstanceSpecRequest() (request *ModifyPGInstanceSpecRequest) {
    request = &ModifyPGInstanceSpecRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyPGInstanceSpec")
    
    
    return
}

func NewModifyPGInstanceSpecResponse() (response *ModifyPGInstanceSpecResponse) {
    response = &ModifyPGInstanceSpecResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPGInstanceSpec
// 对 PG 独享实例变配
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
func (c *Client) ModifyPGInstanceSpec(request *ModifyPGInstanceSpecRequest) (response *ModifyPGInstanceSpecResponse, err error) {
    return c.ModifyPGInstanceSpecWithContext(context.Background(), request)
}

// ModifyPGInstanceSpec
// 对 PG 独享实例变配
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCESTATUSCONFLICT = "FailedOperation.InstanceStatusConflict"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
func (c *Client) ModifyPGInstanceSpecWithContext(ctx context.Context, request *ModifyPGInstanceSpecRequest) (response *ModifyPGInstanceSpecResponse, err error) {
    if request == nil {
        request = NewModifyPGInstanceSpecRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyPGInstanceSpec")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPGInstanceSpec require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPGInstanceSpecResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPGRealtimeSettingsRequest() (request *ModifyPGRealtimeSettingsRequest) {
    request = &ModifyPGRealtimeSettingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyPGRealtimeSettings")
    
    
    return
}

func NewModifyPGRealtimeSettingsResponse() (response *ModifyPGRealtimeSettingsResponse) {
    response = &ModifyPGRealtimeSettingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPGRealtimeSettings
// 修改 Realtime 配置信息，可开启/关闭 Realtime 能力，关闭后断开所有已有连接。可更改 连接数、消息频率、消息体积等限制。
//
// 
//
// 使用时可配合 DescribePGRealtimeSettings 获取目前配置，基于当前配置可按需增量调整。
//
// 
//
// 资源描述六段式为 `qcs::tcb:${Region}:uin/:env/${EnvId}`
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
func (c *Client) ModifyPGRealtimeSettings(request *ModifyPGRealtimeSettingsRequest) (response *ModifyPGRealtimeSettingsResponse, err error) {
    return c.ModifyPGRealtimeSettingsWithContext(context.Background(), request)
}

// ModifyPGRealtimeSettings
// 修改 Realtime 配置信息，可开启/关闭 Realtime 能力，关闭后断开所有已有连接。可更改 连接数、消息频率、消息体积等限制。
//
// 
//
// 使用时可配合 DescribePGRealtimeSettings 获取目前配置，基于当前配置可按需增量调整。
//
// 
//
// 资源描述六段式为 `qcs::tcb:${Region}:uin/:env/${EnvId}`
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONTIMEOUT = "FailedOperation.OperationTimeout"
//  INVALIDPARAMETER_RESOURCENOTFOUND = "InvalidParameter.ResourceNotFound"
func (c *Client) ModifyPGRealtimeSettingsWithContext(ctx context.Context, request *ModifyPGRealtimeSettingsRequest) (response *ModifyPGRealtimeSettingsResponse, err error) {
    if request == nil {
        request = NewModifyPGRealtimeSettingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyPGRealtimeSettings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPGRealtimeSettings require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPGRealtimeSettingsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformEnvRequest() (request *ModifyPlatformEnvRequest) {
    request = &ModifyPlatformEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyPlatformEnv")
    
    
    return
}

func NewModifyPlatformEnvResponse() (response *ModifyPlatformEnvResponse) {
    response = &ModifyPlatformEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformEnv
// 修改平台版环境信息
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) ModifyPlatformEnv(request *ModifyPlatformEnvRequest) (response *ModifyPlatformEnvResponse, err error) {
    return c.ModifyPlatformEnvWithContext(context.Background(), request)
}

// ModifyPlatformEnv
// 修改平台版环境信息
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) ModifyPlatformEnvWithContext(ctx context.Context, request *ModifyPlatformEnvRequest) (response *ModifyPlatformEnvResponse, err error) {
    if request == nil {
        request = NewModifyPlatformEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyPlatformEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformEnvResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformHTTPServiceRouteRequest() (request *ModifyPlatformHTTPServiceRouteRequest) {
    request = &ModifyPlatformHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyPlatformHTTPServiceRoute")
    
    
    return
}

func NewModifyPlatformHTTPServiceRouteResponse() (response *ModifyPlatformHTTPServiceRouteResponse) {
    response = &ModifyPlatformHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformHTTPServiceRoute
// 本接口ModifyHTTPServiceRoute用于修改平台版HTTP访问服务路由。支持增量修改，对应字段不传参数则不修改
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAINPROCESSING = "OperationDenied.HTTPServiceDomainProcessing"
func (c *Client) ModifyPlatformHTTPServiceRoute(request *ModifyPlatformHTTPServiceRouteRequest) (response *ModifyPlatformHTTPServiceRouteResponse, err error) {
    return c.ModifyPlatformHTTPServiceRouteWithContext(context.Background(), request)
}

// ModifyPlatformHTTPServiceRoute
// 本接口ModifyHTTPServiceRoute用于修改平台版HTTP访问服务路由。支持增量修改，对应字段不传参数则不修改
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_CERTVERIFYFAILED = "InvalidParameter.CertVerifyFailed"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  LIMITEXCEEDED_HTTPSERVICEROUTE = "LimitExceeded.HTTPServiceRoute"
//  OPERATIONDENIED_HTTPSERVICEDOMAINEOFROZEN = "OperationDenied.HTTPServiceDomainEOFrozen"
//  OPERATIONDENIED_HTTPSERVICEDOMAINPROCESSING = "OperationDenied.HTTPServiceDomainProcessing"
func (c *Client) ModifyPlatformHTTPServiceRouteWithContext(ctx context.Context, request *ModifyPlatformHTTPServiceRouteRequest) (response *ModifyPlatformHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewModifyPlatformHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyPlatformHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProviderRequest() (request *ModifyProviderRequest) {
    request = &ModifyProviderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyProvider")
    
    
    return
}

func NewModifyProviderResponse() (response *ModifyProviderResponse) {
    response = &ModifyProviderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProvider
// 修改身份认证源。更新指定云开发环境下已有身份认证源的配置信息，支持修改基本信息（名称、图标、描述）、协议连接配置（ClientId、ClientSecret、端点地址等）、登录行为控制（透传模式、自动注册、邮箱/手机号自动关联）以及启用状态。
//
// 对于 OIDC 类型身份源，修改 Issuer 后将自动通过 OpenID Connect Discovery 重新获取端点配置。
//
// 若自定义登录（CUSTOM）或邮箱登录（EMAIL）身份源尚不存在，调用该接口时将自动创建。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyProvider(request *ModifyProviderRequest) (response *ModifyProviderResponse, err error) {
    return c.ModifyProviderWithContext(context.Background(), request)
}

// ModifyProvider
// 修改身份认证源。更新指定云开发环境下已有身份认证源的配置信息，支持修改基本信息（名称、图标、描述）、协议连接配置（ClientId、ClientSecret、端点地址等）、登录行为控制（透传模式、自动注册、邮箱/手机号自动关联）以及启用状态。
//
// 对于 OIDC 类型身份源，修改 Issuer 后将自动通过 OpenID Connect Discovery 重新获取端点配置。
//
// 若自定义登录（CUSTOM）或邮箱登录（EMAIL）身份源尚不存在，调用该接口时将自动创建。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyProviderWithContext(ctx context.Context, request *ModifyProviderRequest) (response *ModifyProviderResponse, err error) {
    if request == nil {
        request = NewModifyProviderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyProvider")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProvider require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProviderResponse()
    err = c.Send(request, response)
    return
}

func NewModifyResourcePermissionRequest() (request *ModifyResourcePermissionRequest) {
    request = &ModifyResourcePermissionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyResourcePermission")
    
    
    return
}

func NewModifyResourcePermissionResponse() (response *ModifyResourcePermissionResponse) {
    response = &ModifyResourcePermissionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyResourcePermission
// 修改资源基础权限。
//
// 
//
// 修改云函数、云存储和数据库表的基础权限配置。支持预定义权限级别和自定义安全规则两种方式配置资源访问权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyResourcePermission(request *ModifyResourcePermissionRequest) (response *ModifyResourcePermissionResponse, err error) {
    return c.ModifyResourcePermissionWithContext(context.Background(), request)
}

// ModifyResourcePermission
// 修改资源基础权限。
//
// 
//
// 修改云函数、云存储和数据库表的基础权限配置。支持预定义权限级别和自定义安全规则两种方式配置资源访问权限。
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyResourcePermissionWithContext(ctx context.Context, request *ModifyResourcePermissionRequest) (response *ModifyResourcePermissionResponse, err error) {
    if request == nil {
        request = NewModifyResourcePermissionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyResourcePermission")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyResourcePermission require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyResourcePermissionResponse()
    err = c.Send(request, response)
    return
}

func NewModifySafeRuleRequest() (request *ModifySafeRuleRequest) {
    request = &ModifySafeRuleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifySafeRule")
    
    
    return
}

func NewModifySafeRuleResponse() (response *ModifySafeRuleResponse) {
    response = &ModifySafeRuleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifySafeRule
// 设置数据库安全规则。
//
// 安全规则，用于控制C端用户的访问权限。详见 [安全规则介绍 ](https://cloud.tencent.com/document/product/876/123478)。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) ModifySafeRule(request *ModifySafeRuleRequest) (response *ModifySafeRuleResponse, err error) {
    return c.ModifySafeRuleWithContext(context.Background(), request)
}

// ModifySafeRule
// 设置数据库安全规则。
//
// 安全规则，用于控制C端用户的访问权限。详见 [安全规则介绍 ](https://cloud.tencent.com/document/product/876/123478)。
//
// 可能返回的错误码:
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_PARAM = "MissingParameter.Param"
func (c *Client) ModifySafeRuleWithContext(ctx context.Context, request *ModifySafeRuleRequest) (response *ModifySafeRuleResponse, err error) {
    if request == nil {
        request = NewModifySafeRuleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifySafeRule")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifySafeRule require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifySafeRuleResponse()
    err = c.Send(request, response)
    return
}

func NewModifyStorageSourceRequest() (request *ModifyStorageSourceRequest) {
    request = &ModifyStorageSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyStorageSource")
    
    
    return
}

func NewModifyStorageSourceResponse() (response *ModifyStorageSourceResponse) {
    response = &ModifyStorageSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyStorageSource
// 修改指定云开发环境已绑定的外部云存储源配置。
//
// 修改之后，大约3~5分钟生效。
//
// 
//
// 注意⚠️
//
// 本接口仅更新存储源绑定关系，不会迁移您的数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) ModifyStorageSource(request *ModifyStorageSourceRequest) (response *ModifyStorageSourceResponse, err error) {
    return c.ModifyStorageSourceWithContext(context.Background(), request)
}

// ModifyStorageSource
// 修改指定云开发环境已绑定的外部云存储源配置。
//
// 修改之后，大约3~5分钟生效。
//
// 
//
// 注意⚠️
//
// 本接口仅更新存储源绑定关系，不会迁移您的数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) ModifyStorageSourceWithContext(ctx context.Context, request *ModifyStorageSourceRequest) (response *ModifyStorageSourceResponse, err error) {
    if request == nil {
        request = NewModifyStorageSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyStorageSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyStorageSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyStorageSourceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyUserRequest() (request *ModifyUserRequest) {
    request = &ModifyUserRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ModifyUser")
    
    
    return
}

func NewModifyUserResponse() (response *ModifyUserResponse) {
    response = &ModifyUserResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyUser
// 修改tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATEDDATA = "FailedOperation.DuplicatedData"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_USERNOTEXIST = "ResourceNotFound.UserNotExist"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) ModifyUser(request *ModifyUserRequest) (response *ModifyUserResponse, err error) {
    return c.ModifyUserWithContext(context.Background(), request)
}

// ModifyUser
// 修改tcb用户
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DUPLICATEDDATA = "FailedOperation.DuplicatedData"
//  FAILEDOPERATION_FLEXDBRESOURCEOVERDUE = "FailedOperation.FlexdbResourceOverdue"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_USERNOTEXIST = "ResourceNotFound.UserNotExist"
//  RESOURCENOTFOUND_USERNOTEXISTS = "ResourceNotFound.UserNotExists"
func (c *Client) ModifyUserWithContext(ctx context.Context, request *ModifyUserRequest) (response *ModifyUserResponse, err error) {
    if request == nil {
        request = NewModifyUserRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ModifyUser")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyUser require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyUserResponse()
    err = c.Send(request, response)
    return
}

func NewPreviewPGUserMigrationsRequest() (request *PreviewPGUserMigrationsRequest) {
    request = &PreviewPGUserMigrationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "PreviewPGUserMigrations")
    
    
    return
}

func NewPreviewPGUserMigrationsResponse() (response *PreviewPGUserMigrationsResponse) {
    response = &PreviewPGUserMigrationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PreviewPGUserMigrations
// 本接口（PreviewPGUserMigrations）用于预览SQL migrations 在远端的执行计划，不实际执行SQL。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) PreviewPGUserMigrations(request *PreviewPGUserMigrationsRequest) (response *PreviewPGUserMigrationsResponse, err error) {
    return c.PreviewPGUserMigrationsWithContext(context.Background(), request)
}

// PreviewPGUserMigrations
// 本接口（PreviewPGUserMigrations）用于预览SQL migrations 在远端的执行计划，不实际执行SQL。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) PreviewPGUserMigrationsWithContext(ctx context.Context, request *PreviewPGUserMigrationsRequest) (response *PreviewPGUserMigrationsResponse, err error) {
    if request == nil {
        request = NewPreviewPGUserMigrationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "PreviewPGUserMigrations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PreviewPGUserMigrations require credential")
    }

    request.SetContext(ctx)
    
    response = NewPreviewPGUserMigrationsResponse()
    err = c.Send(request, response)
    return
}

func NewPurgeHTTPServiceCacheRequest() (request *PurgeHTTPServiceCacheRequest) {
    request = &PurgeHTTPServiceCacheRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "PurgeHTTPServiceCache")
    
    
    return
}

func NewPurgeHTTPServiceCacheResponse() (response *PurgeHTTPServiceCacheResponse) {
    response = &PurgeHTTPServiceCacheResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PurgeHTTPServiceCache
// 本接口PurgeHTTPServiceCache为异步操作，清除指定环境下 HTTPService 域名的缓存，操作不可逆，仅影响指定 Domain 的缓存命中，不影响源站数据。用于清除HTTP访问服务域名缓存。支持刷新CDN和EO两种类型。清除缓存后会生成任务id，通过DescribeHTTPServiceCachePurgeTask传入任务id可查询任务进度和详细信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) PurgeHTTPServiceCache(request *PurgeHTTPServiceCacheRequest) (response *PurgeHTTPServiceCacheResponse, err error) {
    return c.PurgeHTTPServiceCacheWithContext(context.Background(), request)
}

// PurgeHTTPServiceCache
// 本接口PurgeHTTPServiceCache为异步操作，清除指定环境下 HTTPService 域名的缓存，操作不可逆，仅影响指定 Domain 的缓存命中，不影响源站数据。用于清除HTTP访问服务域名缓存。支持刷新CDN和EO两种类型。清除缓存后会生成任务id，通过DescribeHTTPServiceCachePurgeTask传入任务id可查询任务进度和详细信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) PurgeHTTPServiceCacheWithContext(ctx context.Context, request *PurgeHTTPServiceCacheRequest) (response *PurgeHTTPServiceCacheResponse, err error) {
    if request == nil {
        request = NewPurgeHTTPServiceCacheRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "PurgeHTTPServiceCache")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PurgeHTTPServiceCache require credential")
    }

    request.SetContext(ctx)
    
    response = NewPurgeHTTPServiceCacheResponse()
    err = c.Send(request, response)
    return
}

func NewPurgePlatformHTTPServiceCacheRequest() (request *PurgePlatformHTTPServiceCacheRequest) {
    request = &PurgePlatformHTTPServiceCacheRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "PurgePlatformHTTPServiceCache")
    
    
    return
}

func NewPurgePlatformHTTPServiceCacheResponse() (response *PurgePlatformHTTPServiceCacheResponse) {
    response = &PurgePlatformHTTPServiceCacheResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PurgePlatformHTTPServiceCache
// 本接口PurgePlatformHTTPServiceCache为异步操作，清除指定平台下 HTTPService 域名的缓存，操作不可逆，仅影响指定 Domain 的缓存命中，不影响源站数据。用于清除HTTP访问服务域名缓存。支持刷新CDN和EO两种类型。清除缓存后会生成任务id，通过DescribePlatformHTTPServiceCachePurgeTask传入任务id可查询任务进度和详细信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) PurgePlatformHTTPServiceCache(request *PurgePlatformHTTPServiceCacheRequest) (response *PurgePlatformHTTPServiceCacheResponse, err error) {
    return c.PurgePlatformHTTPServiceCacheWithContext(context.Background(), request)
}

// PurgePlatformHTTPServiceCache
// 本接口PurgePlatformHTTPServiceCache为异步操作，清除指定平台下 HTTPService 域名的缓存，操作不可逆，仅影响指定 Domain 的缓存命中，不影响源站数据。用于清除HTTP访问服务域名缓存。支持刷新CDN和EO两种类型。清除缓存后会生成任务id，通过DescribePlatformHTTPServiceCachePurgeTask传入任务id可查询任务进度和详细信息。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_HTTPSERVICEDOMAIN = "ResourceNotFound.HTTPServiceDomain"
func (c *Client) PurgePlatformHTTPServiceCacheWithContext(ctx context.Context, request *PurgePlatformHTTPServiceCacheRequest) (response *PurgePlatformHTTPServiceCacheResponse, err error) {
    if request == nil {
        request = NewPurgePlatformHTTPServiceCacheRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "PurgePlatformHTTPServiceCache")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PurgePlatformHTTPServiceCache require credential")
    }

    request.SetContext(ctx)
    
    response = NewPurgePlatformHTTPServiceCacheResponse()
    err = c.Send(request, response)
    return
}

func NewPushPGUserMigrationsRequest() (request *PushPGUserMigrationsRequest) {
    request = &PushPGUserMigrationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "PushPGUserMigrations")
    
    
    return
}

func NewPushPGUserMigrationsResponse() (response *PushPGUserMigrationsResponse) {
    response = &PushPGUserMigrationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PushPGUserMigrations
// 本接口（PushPGUserMigrations）用于批量应用Migrations。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) PushPGUserMigrations(request *PushPGUserMigrationsRequest) (response *PushPGUserMigrationsResponse, err error) {
    return c.PushPGUserMigrationsWithContext(context.Background(), request)
}

// PushPGUserMigrations
// 本接口（PushPGUserMigrations）用于批量应用Migrations。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) PushPGUserMigrationsWithContext(ctx context.Context, request *PushPGUserMigrationsRequest) (response *PushPGUserMigrationsResponse, err error) {
    if request == nil {
        request = NewPushPGUserMigrationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "PushPGUserMigrations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PushPGUserMigrations require credential")
    }

    request.SetContext(ctx)
    
    response = NewPushPGUserMigrationsResponse()
    err = c.Send(request, response)
    return
}

func NewReleaseEnvRequest() (request *ReleaseEnvRequest) {
    request = &ReleaseEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ReleaseEnv")
    
    
    return
}

func NewReleaseEnvResponse() (response *ReleaseEnvResponse) {
    response = &ReleaseEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ReleaseEnv
// 从环境池里立即取出1个环境
//
// 可能返回的错误码:
//  INVALIDPARAMETER_MISSINGIDENTIFIER = "InvalidParameter.MissingIdentifier"
//  RESOURCENOTFOUND_ENVNOTEXIST = "ResourceNotFound.EnvNotExist"
func (c *Client) ReleaseEnv(request *ReleaseEnvRequest) (response *ReleaseEnvResponse, err error) {
    return c.ReleaseEnvWithContext(context.Background(), request)
}

// ReleaseEnv
// 从环境池里立即取出1个环境
//
// 可能返回的错误码:
//  INVALIDPARAMETER_MISSINGIDENTIFIER = "InvalidParameter.MissingIdentifier"
//  RESOURCENOTFOUND_ENVNOTEXIST = "ResourceNotFound.EnvNotExist"
func (c *Client) ReleaseEnvWithContext(ctx context.Context, request *ReleaseEnvRequest) (response *ReleaseEnvResponse, err error) {
    if request == nil {
        request = NewReleaseEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ReleaseEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ReleaseEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewReleaseEnvResponse()
    err = c.Send(request, response)
    return
}

func NewRenewEnvRequest() (request *RenewEnvRequest) {
    request = &RenewEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "RenewEnv")
    
    
    return
}

func NewRenewEnvResponse() (response *RenewEnvResponse) {
    response = &RenewEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RenewEnv
// 本接口用于云开发环境套餐续费。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) RenewEnv(request *RenewEnvRequest) (response *RenewEnvResponse, err error) {
    return c.RenewEnvWithContext(context.Background(), request)
}

// RenewEnv
// 本接口用于云开发环境套餐续费。
//
// 该接口会自动下单并支付，会在腾讯云账户中扣除余额（余额不足会下单失败）。
//
// 该接口支持自动扣除代金券（AutoVoucher=true时），符合条件的代金券会被自动扣除。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
func (c *Client) RenewEnvWithContext(ctx context.Context, request *RenewEnvRequest) (response *RenewEnvResponse, err error) {
    if request == nil {
        request = NewRenewEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "RenewEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RenewEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewRenewEnvResponse()
    err = c.Send(request, response)
    return
}

func NewRepairPGUserMigrationHistoryRequest() (request *RepairPGUserMigrationHistoryRequest) {
    request = &RepairPGUserMigrationHistoryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "RepairPGUserMigrationHistory")
    
    
    return
}

func NewRepairPGUserMigrationHistoryResponse() (response *RepairPGUserMigrationHistoryResponse) {
    response = &RepairPGUserMigrationHistoryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RepairPGUserMigrationHistory
// 本接口（RepairPGUserMigrationHistory）用于受控修复 history，只修改 user_schema_migrations，不执行 SQL。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) RepairPGUserMigrationHistory(request *RepairPGUserMigrationHistoryRequest) (response *RepairPGUserMigrationHistoryResponse, err error) {
    return c.RepairPGUserMigrationHistoryWithContext(context.Background(), request)
}

// RepairPGUserMigrationHistory
// 本接口（RepairPGUserMigrationHistory）用于受控修复 history，只修改 user_schema_migrations，不执行 SQL。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) RepairPGUserMigrationHistoryWithContext(ctx context.Context, request *RepairPGUserMigrationHistoryRequest) (response *RepairPGUserMigrationHistoryResponse, err error) {
    if request == nil {
        request = NewRepairPGUserMigrationHistoryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "RepairPGUserMigrationHistory")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RepairPGUserMigrationHistory require credential")
    }

    request.SetContext(ctx)
    
    response = NewRepairPGUserMigrationHistoryResponse()
    err = c.Send(request, response)
    return
}

func NewResetPGAccountPasswordRequest() (request *ResetPGAccountPasswordRequest) {
    request = &ResetPGAccountPasswordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "ResetPGAccountPassword")
    
    
    return
}

func NewResetPGAccountPasswordResponse() (response *ResetPGAccountPasswordResponse) {
    response = &ResetPGAccountPasswordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ResetPGAccountPassword
// 修改 PG 实例用户角色密码。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
func (c *Client) ResetPGAccountPassword(request *ResetPGAccountPasswordRequest) (response *ResetPGAccountPasswordResponse, err error) {
    return c.ResetPGAccountPasswordWithContext(context.Background(), request)
}

// ResetPGAccountPassword
// 修改 PG 实例用户角色密码。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
func (c *Client) ResetPGAccountPasswordWithContext(ctx context.Context, request *ResetPGAccountPasswordRequest) (response *ResetPGAccountPasswordResponse, err error) {
    if request == nil {
        request = NewResetPGAccountPasswordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "ResetPGAccountPassword")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ResetPGAccountPassword require credential")
    }

    request.SetContext(ctx)
    
    response = NewResetPGAccountPasswordResponse()
    err = c.Send(request, response)
    return
}

func NewRunCommandsRequest() (request *RunCommandsRequest) {
    request = &RunCommandsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "RunCommands")
    
    
    return
}

func NewRunCommandsResponse() (response *RunCommandsResponse) {
    response = &RunCommandsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RunCommands
// 本接口（RunCommands）用于执行文档型数据库命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  FAILEDOPERATION_UPDATE = "FailedOperation.Update"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDDOC = "InvalidParameterValue.InvalidDoc"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFRESULTSIZELIMIT = "LimitExceeded.OutOfResultSizeLimit"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
func (c *Client) RunCommands(request *RunCommandsRequest) (response *RunCommandsResponse, err error) {
    return c.RunCommandsWithContext(context.Background(), request)
}

// RunCommands
// 本接口（RunCommands）用于执行文档型数据库命令。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  FAILEDOPERATION_UPDATE = "FailedOperation.Update"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDDOC = "InvalidParameterValue.InvalidDoc"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFRESULTSIZELIMIT = "LimitExceeded.OutOfResultSizeLimit"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
func (c *Client) RunCommandsWithContext(ctx context.Context, request *RunCommandsRequest) (response *RunCommandsResponse, err error) {
    if request == nil {
        request = NewRunCommandsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "RunCommands")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RunCommands require credential")
    }

    request.SetContext(ctx)
    
    response = NewRunCommandsResponse()
    err = c.Send(request, response)
    return
}

func NewRunSqlRequest() (request *RunSqlRequest) {
    request = &RunSqlRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "RunSql")
    
    
    return
}

func NewRunSqlResponse() (response *RunSqlResponse) {
    response = &RunSqlResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RunSql
// 本接口（RunSql）用于执行MySQL语句。
//
// 
//
// 该接口用来执行 MySql 语句，比如创建表格、插入数据、修改数据、删除字段、添加索引等可以通过sql 语句实现的都可以使用该接口。
//
// 
//
// 调用该接口前需要先查询Mysql是否开通，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询，只有开通成功才能操作。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATABASECONNECTERROR = "FailedOperation.DatabaseConnectError"
//  FAILEDOPERATION_DATABASEEXECSQLERROR = "FailedOperation.DatabaseExecSqlError"
//  FAILEDOPERATION_DATABASESCHEMAERROR = "FailedOperation.DatabaseSchemaError"
//  FAILEDOPERATION_DATABASESQLSYNTAXERROR = "FailedOperation.DatabaseSqlSyntaxError"
//  FAILEDOPERATION_EMPTYDATABASEENDPOINT = "FailedOperation.EmptyDatabaseEndpoint"
//  FAILEDOPERATION_TDSQLPAUSED = "FailedOperation.TdsqlPaused"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
//  UNSUPPORTEDOPERATION_TOOMANYTABLES = "UnsupportedOperation.TooManyTables"
func (c *Client) RunSql(request *RunSqlRequest) (response *RunSqlResponse, err error) {
    return c.RunSqlWithContext(context.Background(), request)
}

// RunSql
// 本接口（RunSql）用于执行MySQL语句。
//
// 
//
// 该接口用来执行 MySql 语句，比如创建表格、插入数据、修改数据、删除字段、添加索引等可以通过sql 语句实现的都可以使用该接口。
//
// 
//
// 调用该接口前需要先查询Mysql是否开通，可通过 [DescribeCreateMySQLResult ](https://cloud.tencent.com/document/api/876/128185) 查询，只有开通成功才能操作。
//
// 可能返回的错误码:
//  FAILEDOPERATION_DATABASECONNECTERROR = "FailedOperation.DatabaseConnectError"
//  FAILEDOPERATION_DATABASEEXECSQLERROR = "FailedOperation.DatabaseExecSqlError"
//  FAILEDOPERATION_DATABASESCHEMAERROR = "FailedOperation.DatabaseSchemaError"
//  FAILEDOPERATION_DATABASESQLSYNTAXERROR = "FailedOperation.DatabaseSqlSyntaxError"
//  FAILEDOPERATION_EMPTYDATABASEENDPOINT = "FailedOperation.EmptyDatabaseEndpoint"
//  FAILEDOPERATION_TDSQLPAUSED = "FailedOperation.TdsqlPaused"
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
//  UNSUPPORTEDOPERATION_TOOMANYTABLES = "UnsupportedOperation.TooManyTables"
func (c *Client) RunSqlWithContext(ctx context.Context, request *RunSqlRequest) (response *RunSqlResponse, err error) {
    if request == nil {
        request = NewRunSqlRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "RunSql")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RunSql require credential")
    }

    request.SetContext(ctx)
    
    response = NewRunSqlResponse()
    err = c.Send(request, response)
    return
}

func NewSearchClsLogRequest() (request *SearchClsLogRequest) {
    request = &SearchClsLogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "SearchClsLog")
    
    
    return
}

func NewSearchClsLogResponse() (response *SearchClsLogResponse) {
    response = &SearchClsLogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// SearchClsLog
// 搜索用户调用日志
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INVALIDCONTEXT = "FailedOperation.InvalidContext"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  FAILEDOPERATION_QUERYERROR = "FailedOperation.QueryError"
//  FAILEDOPERATION_SYNTAXERROR = "FailedOperation.SyntaxError"
//  FAILEDOPERATION_TOPICISOLATED = "FailedOperation.TopicIsolated"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND_TOPICNOTEXIST = "ResourceNotFound.TopicNotExist"
func (c *Client) SearchClsLog(request *SearchClsLogRequest) (response *SearchClsLogResponse, err error) {
    return c.SearchClsLogWithContext(context.Background(), request)
}

// SearchClsLog
// 搜索用户调用日志
//
// 可能返回的错误码:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INVALIDCONTEXT = "FailedOperation.InvalidContext"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  FAILEDOPERATION_QUERYERROR = "FailedOperation.QueryError"
//  FAILEDOPERATION_SYNTAXERROR = "FailedOperation.SyntaxError"
//  FAILEDOPERATION_TOPICISOLATED = "FailedOperation.TopicIsolated"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND_TOPICNOTEXIST = "ResourceNotFound.TopicNotExist"
func (c *Client) SearchClsLogWithContext(ctx context.Context, request *SearchClsLogRequest) (response *SearchClsLogResponse, err error) {
    if request == nil {
        request = NewSearchClsLogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "SearchClsLog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("SearchClsLog require credential")
    }

    request.SetContext(ctx)
    
    response = NewSearchClsLogResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindStorageSourceRequest() (request *UnbindStorageSourceRequest) {
    request = &UnbindStorageSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UnbindStorageSource")
    
    
    return
}

func NewUnbindStorageSourceResponse() (response *UnbindStorageSourceResponse) {
    response = &UnbindStorageSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindStorageSource
// 从指定云开发环境中解绑已绑定的外部云存储源。解绑后，该环境将不再关联外部 存储源，云存储功能恢复为未绑定状态。
//
// 解绑操作仅移除 CloudBase 侧的绑定关系，不会删除桶本身及桶内数据，桶仍由用户自行管理。
//
// 
//
// 注意⚠️
//
// 解绑之后，会导致云存储不可用，请谨慎操作。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) UnbindStorageSource(request *UnbindStorageSourceRequest) (response *UnbindStorageSourceResponse, err error) {
    return c.UnbindStorageSourceWithContext(context.Background(), request)
}

// UnbindStorageSource
// 从指定云开发环境中解绑已绑定的外部云存储源。解绑后，该环境将不再关联外部 存储源，云存储功能恢复为未绑定状态。
//
// 解绑操作仅移除 CloudBase 侧的绑定关系，不会删除桶本身及桶内数据，桶仍由用户自行管理。
//
// 
//
// 注意⚠️
//
// 解绑之后，会导致云存储不可用，请谨慎操作。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) UnbindStorageSourceWithContext(ctx context.Context, request *UnbindStorageSourceRequest) (response *UnbindStorageSourceResponse, err error) {
    if request == nil {
        request = NewUnbindStorageSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UnbindStorageSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindStorageSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindStorageSourceResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateAIModelRequest() (request *UpdateAIModelRequest) {
    request = &UpdateAIModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UpdateAIModel")
    
    
    return
}

func NewUpdateAIModelResponse() (response *UpdateAIModelResponse) {
    response = &UpdateAIModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateAIModel
// 更新 AI 模型配置分组。支持修改分组的模型列表、服务地址、访问密钥、备注及启用状态。
//
// 
//
// 不同分组类型支持的更新操作如下：
//
// 自定义类型（custom）：可更新模型服务地址（BaseUrl）、访问密钥（Secret）、模型列表及分组备注。
//
// 内置类型（builtin）：默认由云开发平台统一管理服务地址和密钥。若同时传入自定义 BaseURL 和 Secret，该分组将自动转换为自定义类型（custom），后续使用用户自行提供的服务地址和访问密钥，平台不再托管其凭证。
//
// 
//
// 分组类型转换说明:
//
// 调用本接口时，可通过传入 BaseURL 与 Secret 参数触发分组类型的自动转换，规则如下：
//
// (1) builtin → custom（内置转自定义）
//
// 当分组当前类型（Type）为 builtin 时，若请求中同时传入有效的 BaseURL（非 http://default.tcb）和 Secret，系统将自动将该分组转换为自定义类型（Type = custom）。转换后，平台不再托管该分组的服务地址和访问密钥，后续将使用用户自行提供的 BaseUrl 与 Secret 对模型服务发起请求。
//
// 
//
// (2) custom → builtin（自定义恢复内置托管）
//
// 仅当分组的原始类型（OriginType）为 builtin 时，支持将分组恢复为内置托管类型。将 BaseUrl 传入固定值 http://default.tcb，且不传入 Secret，系统将自动将该分组转换回内置托管类型（Type = builtin），平台重新接管其服务地址和访问密钥。
//
// 若 OriginType 为 CUSTOM（即用户通过 [CreateAIModel](https://cloud.tencent.com/document/product/876/131320) 接口自行创建的自定义分组），不支持恢复为内置托管类型。
//
// 
//
// 更新成功后，可通过 [DescribeAIModels](https://cloud.tencent.com/document/product/876/131318) 接口查询最新分组配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) UpdateAIModel(request *UpdateAIModelRequest) (response *UpdateAIModelResponse, err error) {
    return c.UpdateAIModelWithContext(context.Background(), request)
}

// UpdateAIModel
// 更新 AI 模型配置分组。支持修改分组的模型列表、服务地址、访问密钥、备注及启用状态。
//
// 
//
// 不同分组类型支持的更新操作如下：
//
// 自定义类型（custom）：可更新模型服务地址（BaseUrl）、访问密钥（Secret）、模型列表及分组备注。
//
// 内置类型（builtin）：默认由云开发平台统一管理服务地址和密钥。若同时传入自定义 BaseURL 和 Secret，该分组将自动转换为自定义类型（custom），后续使用用户自行提供的服务地址和访问密钥，平台不再托管其凭证。
//
// 
//
// 分组类型转换说明:
//
// 调用本接口时，可通过传入 BaseURL 与 Secret 参数触发分组类型的自动转换，规则如下：
//
// (1) builtin → custom（内置转自定义）
//
// 当分组当前类型（Type）为 builtin 时，若请求中同时传入有效的 BaseURL（非 http://default.tcb）和 Secret，系统将自动将该分组转换为自定义类型（Type = custom）。转换后，平台不再托管该分组的服务地址和访问密钥，后续将使用用户自行提供的 BaseUrl 与 Secret 对模型服务发起请求。
//
// 
//
// (2) custom → builtin（自定义恢复内置托管）
//
// 仅当分组的原始类型（OriginType）为 builtin 时，支持将分组恢复为内置托管类型。将 BaseUrl 传入固定值 http://default.tcb，且不传入 Secret，系统将自动将该分组转换回内置托管类型（Type = builtin），平台重新接管其服务地址和访问密钥。
//
// 若 OriginType 为 CUSTOM（即用户通过 [CreateAIModel](https://cloud.tencent.com/document/product/876/131320) 接口自行创建的自定义分组），不支持恢复为内置托管类型。
//
// 
//
// 更新成功后，可通过 [DescribeAIModels](https://cloud.tencent.com/document/product/876/131318) 接口查询最新分组配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION_PACKAGEUNSUPPORTED = "FailedOperation.PackageUnsupported"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_ENVID = "InvalidParameter.EnvId"
//  INVALIDPARAMETER_RESOURCENOTEXISTS = "InvalidParameter.ResourceNotExists"
func (c *Client) UpdateAIModelWithContext(ctx context.Context, request *UpdateAIModelRequest) (response *UpdateAIModelResponse, err error) {
    if request == nil {
        request = NewUpdateAIModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UpdateAIModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateAIModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateAIModelResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateFunctionCodeRequest() (request *UpdateFunctionCodeRequest) {
    request = &UpdateFunctionCodeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UpdateFunctionCode")
    
    
    return
}

func NewUpdateFunctionCodeResponse() (response *UpdateFunctionCodeResponse) {
    response = &UpdateFunctionCodeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateFunctionCode
// 更新云函数代码
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FUNCTIONSTATUSERROR = "FailedOperation.FunctionStatusError"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  FAILEDOPERATION_UPDATEFUNCTIONCODE = "FailedOperation.UpdateFunctionCode"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION_UPDATEFUNCTIONCODE = "UnsupportedOperation.UpdateFunctionCode"
func (c *Client) UpdateFunctionCode(request *UpdateFunctionCodeRequest) (response *UpdateFunctionCodeResponse, err error) {
    return c.UpdateFunctionCodeWithContext(context.Background(), request)
}

// UpdateFunctionCode
// 更新云函数代码
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FUNCTIONSTATUSERROR = "FailedOperation.FunctionStatusError"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  FAILEDOPERATION_OPERATIONCONFLICT = "FailedOperation.OperationConflict"
//  FAILEDOPERATION_UPDATEFUNCTIONCODE = "FailedOperation.UpdateFunctionCode"
//  INVALIDPARAMETER = "InvalidParameter"
//  RESOURCENOTFOUND_FUNCTION = "ResourceNotFound.Function"
//  RESOURCENOTFOUND_NAMESPACE = "ResourceNotFound.Namespace"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNSUPPORTEDOPERATION_UPDATEFUNCTIONCODE = "UnsupportedOperation.UpdateFunctionCode"
func (c *Client) UpdateFunctionCodeWithContext(ctx context.Context, request *UpdateFunctionCodeRequest) (response *UpdateFunctionCodeResponse, err error) {
    if request == nil {
        request = NewUpdateFunctionCodeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UpdateFunctionCode")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateFunctionCode require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateFunctionCodeResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateFunctionConfigurationRequest() (request *UpdateFunctionConfigurationRequest) {
    request = &UpdateFunctionConfigurationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UpdateFunctionConfiguration")
    
    
    return
}

func NewUpdateFunctionConfigurationResponse() (response *UpdateFunctionConfigurationResponse) {
    response = &UpdateFunctionConfigurationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateFunctionConfiguration
// 该接口根据传入参数更新函数配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_ENVIRONMENTEXCEEDEDLIMIT = "InvalidParameterValue.EnvironmentExceededLimit"
//  INVALIDPARAMETERVALUE_ENVIRONMENTSYSTEMPROTECT = "InvalidParameterValue.EnvironmentSystemProtect"
//  RESOURCEINSUFFICIENT_HAVIPQUOTA = "ResourceInsufficient.HAVIPQuota"
func (c *Client) UpdateFunctionConfiguration(request *UpdateFunctionConfigurationRequest) (response *UpdateFunctionConfigurationResponse, err error) {
    return c.UpdateFunctionConfigurationWithContext(context.Background(), request)
}

// UpdateFunctionConfiguration
// 该接口根据传入参数更新函数配置。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_NETWORKERROR = "FailedOperation.NetworkError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE_ENVIRONMENTEXCEEDEDLIMIT = "InvalidParameterValue.EnvironmentExceededLimit"
//  INVALIDPARAMETERVALUE_ENVIRONMENTSYSTEMPROTECT = "InvalidParameterValue.EnvironmentSystemProtect"
//  RESOURCEINSUFFICIENT_HAVIPQUOTA = "ResourceInsufficient.HAVIPQuota"
func (c *Client) UpdateFunctionConfigurationWithContext(ctx context.Context, request *UpdateFunctionConfigurationRequest) (response *UpdateFunctionConfigurationResponse, err error) {
    if request == nil {
        request = NewUpdateFunctionConfigurationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UpdateFunctionConfiguration")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateFunctionConfiguration require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateFunctionConfigurationResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateTableRequest() (request *UpdateTableRequest) {
    request = &UpdateTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UpdateTable")
    
    
    return
}

func NewUpdateTableResponse() (response *UpdateTableResponse) {
    response = &UpdateTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateTable
// 本接口(UpdateTable)用于修改文档型数据库表信息，当前可以支持创建和删除索引。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFINDEXQUOTA = "LimitExceeded.OutOfIndexQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE_INDEXCREATING = "ResourceInUse.IndexCreating"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCEUNAVAILABLE_INDEXOPTIONSCONFLICT = "ResourceUnavailable.IndexOptionsConflict"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UpdateTable(request *UpdateTableRequest) (response *UpdateTableResponse, err error) {
    return c.UpdateTableWithContext(context.Background(), request)
}

// UpdateTable
// 本接口(UpdateTable)用于修改文档型数据库表信息，当前可以支持创建和删除索引。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_LISTTABLE = "FailedOperation.ListTable"
//  FAILEDOPERATION_TIMEOUT = "FailedOperation.Timeout"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_NOVALIDCONNECTION = "LimitExceeded.NoValidConnection"
//  LIMITEXCEEDED_OUTOFINDEXQUOTA = "LimitExceeded.OutOfIndexQuota"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEINUSE_INDEXCREATING = "ResourceInUse.IndexCreating"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONNECTOR = "ResourceNotFound.Connector"
//  RESOURCENOTFOUND_TABLE = "ResourceNotFound.Table"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCEUNAVAILABLE_INDEXOPTIONSCONFLICT = "ResourceUnavailable.IndexOptionsConflict"
//  RESOURCEUNAVAILABLE_MONGOISOLATED = "ResourceUnavailable.MongoIsolated"
//  RESOURCEUNAVAILABLE_RESOURCEOVERDUE = "ResourceUnavailable.ResourceOverdue"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UpdateTableWithContext(ctx context.Context, request *UpdateTableRequest) (response *UpdateTableResponse, err error) {
    if request == nil {
        request = NewUpdateTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UpdateTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateTableResponse()
    err = c.Send(request, response)
    return
}

func NewUpgradePGInstanceToDedicatedRequest() (request *UpgradePGInstanceToDedicatedRequest) {
    request = &UpgradePGInstanceToDedicatedRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "UpgradePGInstanceToDedicated")
    
    
    return
}

func NewUpgradePGInstanceToDedicatedResponse() (response *UpgradePGInstanceToDedicatedResponse) {
    response = &UpgradePGInstanceToDedicatedResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpgradePGInstanceToDedicated
// 本接口（UpgradePGInstanceToDedicated）用于共享PG升级独享PG。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) UpgradePGInstanceToDedicated(request *UpgradePGInstanceToDedicatedRequest) (response *UpgradePGInstanceToDedicatedResponse, err error) {
    return c.UpgradePGInstanceToDedicatedWithContext(context.Background(), request)
}

// UpgradePGInstanceToDedicated
// 本接口（UpgradePGInstanceToDedicated）用于共享PG升级独享PG。
//
// 可能返回的错误码:
//  INTERNALERROR_SYS_ERR = "InternalError.SYS_ERR"
//  INVALIDPARAMETER_INVALID_PARAM = "InvalidParameter.INVALID_PARAM"
func (c *Client) UpgradePGInstanceToDedicatedWithContext(ctx context.Context, request *UpgradePGInstanceToDedicatedRequest) (response *UpgradePGInstanceToDedicatedResponse, err error) {
    if request == nil {
        request = NewUpgradePGInstanceToDedicatedRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "UpgradePGInstanceToDedicated")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpgradePGInstanceToDedicated require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpgradePGInstanceToDedicatedResponse()
    err = c.Send(request, response)
    return
}

func NewVerifyHTTPServiceRouteRequest() (request *VerifyHTTPServiceRouteRequest) {
    request = &VerifyHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "VerifyHTTPServiceRoute")
    
    
    return
}

func NewVerifyHTTPServiceRouteResponse() (response *VerifyHTTPServiceRouteResponse) {
    response = &VerifyHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// VerifyHTTPServiceRoute
// 覆盖的校验项包括：
//
// 1. Ownership：域名所有权（TXT/CNAME 记录）；
//
// 2. Cert：证书与域名匹配（CertId 为空时跳过）；
//
// 3. Quota：环境下域名/路径数量配额；
//
// 4. RouteConflict：同域名下路由路径冲突；
//
// 5. DomainConflict：域名被其他环境占用；
//
// 6. InternalAccount：内部域名且非内部账号；
//
// 7. Blacklist：域名黑名单；
//
// 8. CDNResource：AccessType=CDN 时 CDN 资源存在性 / 状态（含 ICP 未备案提示）；
//
// 9. EO：AccessType=EO 时 EdgeOne 侧域名冲突 / 备案 / 归属权预检。
//
// 
//
// 使用方式：
//
// - 调用本接口前置校验，若 Passed=true 表示所有启用检查项均通过，可继续调用 CreateHTTPServiceRoute 正式创建；
//
// - 若 Passed=false，前端应根据各 CheckItem 的 Code 精确渲染对应的错误提示与用户操作指引（如 DNS 归属权配置、ICP 备案指引等），用户修正参数后可重复调用本接口，直到通过后再进行创建。
//
// 
//
// 注意：本接口为只读 dry-run 操作，不落库、不创建任何资源，仅返回各项检查的详细结果。本接口通过不代表 CreateHTTPServiceRoute 必然成功（例如证书运行时状态、并发抢占等仍需创建时最终判定），但本接口不通过则 CreateHTTPServiceRoute 必然不通过。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) VerifyHTTPServiceRoute(request *VerifyHTTPServiceRouteRequest) (response *VerifyHTTPServiceRouteResponse, err error) {
    return c.VerifyHTTPServiceRouteWithContext(context.Background(), request)
}

// VerifyHTTPServiceRoute
// 覆盖的校验项包括：
//
// 1. Ownership：域名所有权（TXT/CNAME 记录）；
//
// 2. Cert：证书与域名匹配（CertId 为空时跳过）；
//
// 3. Quota：环境下域名/路径数量配额；
//
// 4. RouteConflict：同域名下路由路径冲突；
//
// 5. DomainConflict：域名被其他环境占用；
//
// 6. InternalAccount：内部域名且非内部账号；
//
// 7. Blacklist：域名黑名单；
//
// 8. CDNResource：AccessType=CDN 时 CDN 资源存在性 / 状态（含 ICP 未备案提示）；
//
// 9. EO：AccessType=EO 时 EdgeOne 侧域名冲突 / 备案 / 归属权预检。
//
// 
//
// 使用方式：
//
// - 调用本接口前置校验，若 Passed=true 表示所有启用检查项均通过，可继续调用 CreateHTTPServiceRoute 正式创建；
//
// - 若 Passed=false，前端应根据各 CheckItem 的 Code 精确渲染对应的错误提示与用户操作指引（如 DNS 归属权配置、ICP 备案指引等），用户修正参数后可重复调用本接口，直到通过后再进行创建。
//
// 
//
// 注意：本接口为只读 dry-run 操作，不落库、不创建任何资源，仅返回各项检查的详细结果。本接口通过不代表 CreateHTTPServiceRoute 必然成功（例如证书运行时状态、并发抢占等仍需创建时最终判定），但本接口不通过则 CreateHTTPServiceRoute 必然不通过。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) VerifyHTTPServiceRouteWithContext(ctx context.Context, request *VerifyHTTPServiceRouteRequest) (response *VerifyHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewVerifyHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "VerifyHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("VerifyHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewVerifyHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}

func NewVerifyPlatformHTTPServiceRouteRequest() (request *VerifyPlatformHTTPServiceRouteRequest) {
    request = &VerifyPlatformHTTPServiceRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tcb", APIVersion, "VerifyPlatformHTTPServiceRoute")
    
    
    return
}

func NewVerifyPlatformHTTPServiceRouteResponse() (response *VerifyPlatformHTTPServiceRouteResponse) {
    response = &VerifyPlatformHTTPServiceRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// VerifyPlatformHTTPServiceRoute
// 本接口VerifyPlatformHTTPServiceRoute用于前置校验平台版HTTP访问服务域名或者路由。覆盖的校验项包括：
//
// 1. Ownership：域名所有权（TXT/CNAME 记录）；
//
// 2. Cert：证书与域名匹配（CertId 为空时跳过）；
//
// 3. Quota：环境下域名/路径数量配额；
//
// 4. RouteConflict：同域名下路由路径冲突；
//
// 5. DomainConflict：域名被其他环境占用；
//
// 6. InternalAccount：内部域名且非内部账号；
//
// 7. Blacklist：域名黑名单；
//
// 8. CDNResource：AccessType=CDN 时 CDN 资源存在性 / 状态（含 ICP 未备案提示）；
//
// 9. EO：AccessType=EO 时 EdgeOne 侧域名冲突 / 备案 / 归属权预检。
//
// 
//
// 使用方式：
//
// - 调用本接口前置校验，若 Passed=true 表示所有启用检查项均通过，可继续调用 CreateHTTPServiceRoute 正式创建；
//
// - 若 Passed=false，前端应根据各 CheckItem 的 Code 精确渲染对应的错误提示与用户操作指引（如 DNS 归属权配置、ICP 备案指引等），用户修正参数后可重复调用本接口，直到通过后再进行创建。
//
// 
//
// 注意：本接口为只读 dry-run 操作，不落库、不创建任何资源，仅返回各项检查的详细结果。本接口通过不代表 CreateHTTPServiceRoute 必然成功（例如证书运行时状态、并发抢占等仍需创建时最终判定），但本接口不通过则 CreateHTTPServiceRoute 必然不通过。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) VerifyPlatformHTTPServiceRoute(request *VerifyPlatformHTTPServiceRouteRequest) (response *VerifyPlatformHTTPServiceRouteResponse, err error) {
    return c.VerifyPlatformHTTPServiceRouteWithContext(context.Background(), request)
}

// VerifyPlatformHTTPServiceRoute
// 本接口VerifyPlatformHTTPServiceRoute用于前置校验平台版HTTP访问服务域名或者路由。覆盖的校验项包括：
//
// 1. Ownership：域名所有权（TXT/CNAME 记录）；
//
// 2. Cert：证书与域名匹配（CertId 为空时跳过）；
//
// 3. Quota：环境下域名/路径数量配额；
//
// 4. RouteConflict：同域名下路由路径冲突；
//
// 5. DomainConflict：域名被其他环境占用；
//
// 6. InternalAccount：内部域名且非内部账号；
//
// 7. Blacklist：域名黑名单；
//
// 8. CDNResource：AccessType=CDN 时 CDN 资源存在性 / 状态（含 ICP 未备案提示）；
//
// 9. EO：AccessType=EO 时 EdgeOne 侧域名冲突 / 备案 / 归属权预检。
//
// 
//
// 使用方式：
//
// - 调用本接口前置校验，若 Passed=true 表示所有启用检查项均通过，可继续调用 CreateHTTPServiceRoute 正式创建；
//
// - 若 Passed=false，前端应根据各 CheckItem 的 Code 精确渲染对应的错误提示与用户操作指引（如 DNS 归属权配置、ICP 备案指引等），用户修正参数后可重复调用本接口，直到通过后再进行创建。
//
// 
//
// 注意：本接口为只读 dry-run 操作，不落库、不创建任何资源，仅返回各项检查的详细结果。本接口通过不代表 CreateHTTPServiceRoute 必然成功（例如证书运行时状态、并发抢占等仍需创建时最终判定），但本接口不通过则 CreateHTTPServiceRoute 必然不通过。
//
// 可能返回的错误码:
//  INVALIDPARAMETER = "InvalidParameter"
func (c *Client) VerifyPlatformHTTPServiceRouteWithContext(ctx context.Context, request *VerifyPlatformHTTPServiceRouteRequest) (response *VerifyPlatformHTTPServiceRouteResponse, err error) {
    if request == nil {
        request = NewVerifyPlatformHTTPServiceRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tcb", APIVersion, "VerifyPlatformHTTPServiceRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("VerifyPlatformHTTPServiceRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewVerifyPlatformHTTPServiceRouteResponse()
    err = c.Send(request, response)
    return
}
