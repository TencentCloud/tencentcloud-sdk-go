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

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2026-11-13"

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


func NewBindDatabaseRequest() (request *BindDatabaseRequest) {
    request = &BindDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BindDatabase")
    
    
    return
}

func NewBindDatabaseResponse() (response *BindDatabaseResponse) {
    response = &BindDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindDatabase
// 把 READY 的库绑到同站点项目。下次部署按别名注入 {Alias}_URL、{Alias}_PUBLISHABLE_KEY、{Alias}_SECRET_KEY。别名缺省 MY_PG。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) BindDatabase(request *BindDatabaseRequest) (response *BindDatabaseResponse, err error) {
    return c.BindDatabaseWithContext(context.Background(), request)
}

// BindDatabase
// 把 READY 的库绑到同站点项目。下次部署按别名注入 {Alias}_URL、{Alias}_PUBLISHABLE_KEY、{Alias}_SECRET_KEY。别名缺省 MY_PG。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) BindDatabaseWithContext(ctx context.Context, request *BindDatabaseRequest) (response *BindDatabaseResponse, err error) {
    if request == nil {
        request = NewBindDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BindDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewBindKVNamespaceToProjectRequest() (request *BindKVNamespaceToProjectRequest) {
    request = &BindKVNamespaceToProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BindKVNamespaceToProject")
    
    
    return
}

func NewBindKVNamespaceToProjectResponse() (response *BindKVNamespaceToProjectResponse) {
    response = &BindKVNamespaceToProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindKVNamespaceToProject
// 将当前账号和站点下的新 KV 命名空间按变量名绑定到同站点的存活项目；不接受旧 KV 命名空间。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) BindKVNamespaceToProject(request *BindKVNamespaceToProjectRequest) (response *BindKVNamespaceToProjectResponse, err error) {
    return c.BindKVNamespaceToProjectWithContext(context.Background(), request)
}

// BindKVNamespaceToProject
// 将当前账号和站点下的新 KV 命名空间按变量名绑定到同站点的存活项目；不接受旧 KV 命名空间。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) BindKVNamespaceToProjectWithContext(ctx context.Context, request *BindKVNamespaceToProjectRequest) (response *BindKVNamespaceToProjectResponse, err error) {
    if request == nil {
        request = NewBindKVNamespaceToProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BindKVNamespaceToProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindKVNamespaceToProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindKVNamespaceToProjectResponse()
    err = c.Send(request, response)
    return
}

func NewBlockProjectRequest() (request *BlockProjectRequest) {
    request = &BlockProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BlockProject")
    
    
    return
}

func NewBlockProjectResponse() (response *BlockProjectResponse) {
    response = &BlockProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BlockProject
// 封禁或解封当前账号指定站点下的项目及域名。Status 支持 Ban或Normal。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BlockProject(request *BlockProjectRequest) (response *BlockProjectResponse, err error) {
    return c.BlockProjectWithContext(context.Background(), request)
}

// BlockProject
// 封禁或解封当前账号指定站点下的项目及域名。Status 支持 Ban或Normal。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BlockProjectWithContext(ctx context.Context, request *BlockProjectRequest) (response *BlockProjectResponse, err error) {
    if request == nil {
        request = NewBlockProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BlockProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BlockProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewBlockProjectResponse()
    err = c.Send(request, response)
    return
}

func NewCancelDeploymentRequest() (request *CancelDeploymentRequest) {
    request = &CancelDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CancelDeployment")
    
    
    return
}

func NewCancelDeploymentResponse() (response *CancelDeploymentResponse) {
    response = &CancelDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CancelDeployment
// 取消 Pending 或 Process 状态的部署。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CancelDeployment(request *CancelDeploymentRequest) (response *CancelDeploymentResponse, err error) {
    return c.CancelDeploymentWithContext(context.Background(), request)
}

// CancelDeployment
// 取消 Pending 或 Process 状态的部署。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CancelDeploymentWithContext(ctx context.Context, request *CancelDeploymentRequest) (response *CancelDeploymentResponse, err error) {
    if request == nil {
        request = NewCancelDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CancelDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CancelDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCancelDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDatabaseRequest() (request *CreateDatabaseRequest) {
    request = &CreateDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateDatabase")
    
    
    return
}

func NewCreateDatabaseResponse() (response *CreateDatabaseResponse) {
    response = &CreateDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDatabase
// 创建平台托管 PostgreSQL。同步完成，成功时 Status 为 READY。库地域用 DatabaseRegion，不能用公共参数 Region。可选在就绪后绑定到项目。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASECREATING = "FailedOperation.DatabaseCreating"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  FAILEDOPERATION_ZONENOTREADY = "FailedOperation.ZoneNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  OPERATIONDENIED_DATABASEACCESSNOTAPPROVED = "OperationDenied.DatabaseAccessNotApproved"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCEINUSE_DATABASENAME = "ResourceInUse.DatabaseName"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDatabase(request *CreateDatabaseRequest) (response *CreateDatabaseResponse, err error) {
    return c.CreateDatabaseWithContext(context.Background(), request)
}

// CreateDatabase
// 创建平台托管 PostgreSQL。同步完成，成功时 Status 为 READY。库地域用 DatabaseRegion，不能用公共参数 Region。可选在就绪后绑定到项目。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASECREATING = "FailedOperation.DatabaseCreating"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  FAILEDOPERATION_ZONENOTREADY = "FailedOperation.ZoneNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  OPERATIONDENIED_DATABASEACCESSNOTAPPROVED = "OperationDenied.DatabaseAccessNotApproved"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCEINUSE_DATABASENAME = "ResourceInUse.DatabaseName"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDatabaseWithContext(ctx context.Context, request *CreateDatabaseRequest) (response *CreateDatabaseResponse, err error) {
    if request == nil {
        request = NewCreateDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDeploymentRequest() (request *CreateDeploymentRequest) {
    request = &CreateDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateDeployment")
    
    
    return
}

func NewCreateDeploymentResponse() (response *CreateDeploymentResponse) {
    response = &CreateDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDeployment
// 创建部署。上传制品时 ViaMeta 和 Provider 传 Upload，TempBucketPath 传已上传对象的路径。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_GITAUTHEXPIRED = "FailedOperation.GitAuthExpired"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDeployment(request *CreateDeploymentRequest) (response *CreateDeploymentResponse, err error) {
    return c.CreateDeploymentWithContext(context.Background(), request)
}

// CreateDeployment
// 创建部署。上传制品时 ViaMeta 和 Provider 传 Upload，TempBucketPath 传已上传对象的路径。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_GITAUTHEXPIRED = "FailedOperation.GitAuthExpired"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDeploymentWithContext(ctx context.Context, request *CreateDeploymentRequest) (response *CreateDeploymentResponse, err error) {
    if request == nil {
        request = NewCreateDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEnvironmentRequest() (request *CreateEnvironmentRequest) {
    request = &CreateEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateEnvironment")
    
    
    return
}

func NewCreateEnvironmentResponse() (response *CreateEnvironmentResponse) {
    response = &CreateEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEnvironment
// 为项目创建自定义环境（Custom 类型）。可指定环境标识 Slug、关联 Git 分支、自动部署开关及环境专属环境变量。自定义环境数量受站点套餐限制，免费版不支持；分支规则不能与项目内其他环境重叠。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvironment(request *CreateEnvironmentRequest) (response *CreateEnvironmentResponse, err error) {
    return c.CreateEnvironmentWithContext(context.Background(), request)
}

// CreateEnvironment
// 为项目创建自定义环境（Custom 类型）。可指定环境标识 Slug、关联 Git 分支、自动部署开关及环境专属环境变量。自定义环境数量受站点套餐限制，免费版不支持；分支规则不能与项目内其他环境重叠。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvironmentWithContext(ctx context.Context, request *CreateEnvironmentRequest) (response *CreateEnvironmentResponse, err error) {
    if request == nil {
        request = NewCreateEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEventSubscriptionsRequest() (request *CreateEventSubscriptionsRequest) {
    request = &CreateEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateEventSubscriptions")
    
    
    return
}

func NewCreateEventSubscriptionsResponse() (response *CreateEventSubscriptionsResponse) {
    response = &CreateEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEventSubscriptions
// 在站点下创建事件订阅，项目部署、项目变更、域名变更等事件发生时按通知方式推送。每个站点每种通知方式只能创建一个订阅。Webhook 方式需提供推送地址，推送时通过 WebhookToken 供接收方校验来源，未指定时自动生成。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) CreateEventSubscriptions(request *CreateEventSubscriptionsRequest) (response *CreateEventSubscriptionsResponse, err error) {
    return c.CreateEventSubscriptionsWithContext(context.Background(), request)
}

// CreateEventSubscriptions
// 在站点下创建事件订阅，项目部署、项目变更、域名变更等事件发生时按通知方式推送。每个站点每种通知方式只能创建一个订阅。Webhook 方式需提供推送地址，推送时通过 WebhookToken 供接收方校验来源，未指定时自动生成。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) CreateEventSubscriptionsWithContext(ctx context.Context, request *CreateEventSubscriptionsRequest) (response *CreateEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewCreateEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateKVNamespaceRequest() (request *CreateKVNamespaceRequest) {
    request = &CreateKVNamespaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateKVNamespace")
    
    
    return
}

func NewCreateKVNamespaceResponse() (response *CreateKVNamespaceResponse) {
    response = &CreateKVNamespaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateKVNamespace
// 在显式指定的站点创建新 KV 命名空间，返回其 NamespaceId；创建时不可传入 NamespaceId。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateKVNamespace(request *CreateKVNamespaceRequest) (response *CreateKVNamespaceResponse, err error) {
    return c.CreateKVNamespaceWithContext(context.Background(), request)
}

// CreateKVNamespace
// 在显式指定的站点创建新 KV 命名空间，返回其 NamespaceId；创建时不可传入 NamespaceId。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateKVNamespaceWithContext(ctx context.Context, request *CreateKVNamespaceRequest) (response *CreateKVNamespaceResponse, err error) {
    if request == nil {
        request = NewCreateKVNamespaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateKVNamespace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateKVNamespace require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateKVNamespaceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateProjectRequest() (request *CreateProjectRequest) {
    request = &CreateProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateProject")
    
    
    return
}

func NewCreateProjectResponse() (response *CreateProjectResponse) {
    response = &CreateProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateProject
// 创建项目。上传制品时 Provider 传 Upload，Channel 传 Custom。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateProject(request *CreateProjectRequest) (response *CreateProjectResponse, err error) {
    return c.CreateProjectWithContext(context.Background(), request)
}

// CreateProject
// 创建项目。上传制品时 Provider 传 Upload，Channel 传 Custom。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateProjectWithContext(ctx context.Context, request *CreateProjectRequest) (response *CreateProjectResponse, err error) {
    if request == nil {
        request = NewCreateProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateProjectResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTenantTokenRequest() (request *CreateTenantTokenRequest) {
    request = &CreateTenantTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateTenantToken")
    
    
    return
}

func NewCreateTenantTokenResponse() (response *CreateTenantTokenResponse) {
    response = &CreateTenantTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTenantToken
// 为租户签发子 API Token（Type 为 tenant）。子 Token 只能访问 TenantId 相同的项目。同一租户只有一个子 Token，再次签发会按新的 Expired 续期并返回同一个 Token。可用 DeleteTokens 接口按 TenantId 删除。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTenantToken(request *CreateTenantTokenRequest) (response *CreateTenantTokenResponse, err error) {
    return c.CreateTenantTokenWithContext(context.Background(), request)
}

// CreateTenantToken
// 为租户签发子 API Token（Type 为 tenant）。子 Token 只能访问 TenantId 相同的项目。同一租户只有一个子 Token，再次签发会按新的 Expired 续期并返回同一个 Token。可用 DeleteTokens 接口按 TenantId 删除。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTenantTokenWithContext(ctx context.Context, request *CreateTenantTokenRequest) (response *CreateTenantTokenResponse, err error) {
    if request == nil {
        request = NewCreateTenantTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateTenantToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTenantToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTenantTokenResponse()
    err = c.Send(request, response)
    return
}

func NewCreateZoneCustomDomainRequest() (request *CreateZoneCustomDomainRequest) {
    request = &CreateZoneCustomDomainRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateZoneCustomDomain")
    
    
    return
}

func NewCreateZoneCustomDomainResponse() (response *CreateZoneCustomDomainResponse) {
    response = &CreateZoneCustomDomainResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateZoneCustomDomain
// 把一个自定义域名绑到项目的指定环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateZoneCustomDomain(request *CreateZoneCustomDomainRequest) (response *CreateZoneCustomDomainResponse, err error) {
    return c.CreateZoneCustomDomainWithContext(context.Background(), request)
}

// CreateZoneCustomDomain
// 把一个自定义域名绑到项目的指定环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateZoneCustomDomainWithContext(ctx context.Context, request *CreateZoneCustomDomainRequest) (response *CreateZoneCustomDomainResponse, err error) {
    if request == nil {
        request = NewCreateZoneCustomDomainRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateZoneCustomDomain")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateZoneCustomDomain require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateZoneCustomDomainResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDatabaseRequest() (request *DeleteDatabaseRequest) {
    request = &DeleteDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteDatabase")
    
    
    return
}

func NewDeleteDatabaseResponse() (response *DeleteDatabaseResponse) {
    response = &DeleteDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDatabase
// 删除平台托管 PostgreSQL。已经是 DELETED 时直接成功。MIGRATING 时拒绝。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteDatabase(request *DeleteDatabaseRequest) (response *DeleteDatabaseResponse, err error) {
    return c.DeleteDatabaseWithContext(context.Background(), request)
}

// DeleteDatabase
// 删除平台托管 PostgreSQL。已经是 DELETED 时直接成功。MIGRATING 时拒绝。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteDatabaseWithContext(ctx context.Context, request *DeleteDatabaseRequest) (response *DeleteDatabaseResponse, err error) {
    if request == nil {
        request = NewDeleteDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEnvironmentRequest() (request *DeleteEnvironmentRequest) {
    request = &DeleteEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteEnvironment")
    
    
    return
}

func NewDeleteEnvironmentResponse() (response *DeleteEnvironmentResponse) {
    response = &DeleteEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEnvironment
// 删除项目的自定义环境，内置环境（Production、Preview）不可删除。删除后该环境下的部署记录归入 Preview 环境；仅作用于该环境的环境变量被删除，多环境共享的变量仅移除该环境作用域。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteEnvironment(request *DeleteEnvironmentRequest) (response *DeleteEnvironmentResponse, err error) {
    return c.DeleteEnvironmentWithContext(context.Background(), request)
}

// DeleteEnvironment
// 删除项目的自定义环境，内置环境（Production、Preview）不可删除。删除后该环境下的部署记录归入 Preview 环境；仅作用于该环境的环境变量被删除，多环境共享的变量仅移除该环境作用域。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteEnvironmentWithContext(ctx context.Context, request *DeleteEnvironmentRequest) (response *DeleteEnvironmentResponse, err error) {
    if request == nil {
        request = NewDeleteEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEventSubscriptionsRequest() (request *DeleteEventSubscriptionsRequest) {
    request = &DeleteEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteEventSubscriptions")
    
    
    return
}

func NewDeleteEventSubscriptionsResponse() (response *DeleteEventSubscriptionsResponse) {
    response = &DeleteEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEventSubscriptions
// 批量删除站点下的事件订阅，单次最多 100 个，重复 ID 自动去重。任一订阅不存在或不属于该站点时整批不删除并返回错误。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteEventSubscriptions(request *DeleteEventSubscriptionsRequest) (response *DeleteEventSubscriptionsResponse, err error) {
    return c.DeleteEventSubscriptionsWithContext(context.Background(), request)
}

// DeleteEventSubscriptions
// 批量删除站点下的事件订阅，单次最多 100 个，重复 ID 自动去重。任一订阅不存在或不属于该站点时整批不删除并返回错误。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteEventSubscriptionsWithContext(ctx context.Context, request *DeleteEventSubscriptionsRequest) (response *DeleteEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewDeleteEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteKVNamespaceRequest() (request *DeleteKVNamespaceRequest) {
    request = &DeleteKVNamespaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteKVNamespace")
    
    
    return
}

func NewDeleteKVNamespaceResponse() (response *DeleteKVNamespaceResponse) {
    response = &DeleteKVNamespaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteKVNamespace
// 删除指定站点内已无项目绑定的新 KV 命名空间。仍被任何项目绑定时返回 ResourceInUse.KVNamespaceBound，须先解除全部绑定；不支持 Force 参数，不级联解绑。命名空间不存在时返回错误，不按删除成功处理。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE_KVNAMESPACEBOUND = "ResourceInUse.KVNamespaceBound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVNamespace(request *DeleteKVNamespaceRequest) (response *DeleteKVNamespaceResponse, err error) {
    return c.DeleteKVNamespaceWithContext(context.Background(), request)
}

// DeleteKVNamespace
// 删除指定站点内已无项目绑定的新 KV 命名空间。仍被任何项目绑定时返回 ResourceInUse.KVNamespaceBound，须先解除全部绑定；不支持 Force 参数，不级联解绑。命名空间不存在时返回错误，不按删除成功处理。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE_KVNAMESPACEBOUND = "ResourceInUse.KVNamespaceBound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVNamespaceWithContext(ctx context.Context, request *DeleteKVNamespaceRequest) (response *DeleteKVNamespaceResponse, err error) {
    if request == nil {
        request = NewDeleteKVNamespaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteKVNamespace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteKVNamespace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteKVNamespaceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteKVRecordRequest() (request *DeleteKVRecordRequest) {
    request = &DeleteKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteKVRecord")
    
    
    return
}

func NewDeleteKVRecordResponse() (response *DeleteKVRecordResponse) {
    response = &DeleteKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteKVRecord
// 按完整键名删除单条记录，成功时无业务返回字段。已确认键不存在也视为成功；命名空间不存在、无权限或服务出错不视为成功。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVRecord(request *DeleteKVRecordRequest) (response *DeleteKVRecordResponse, err error) {
    return c.DeleteKVRecordWithContext(context.Background(), request)
}

// DeleteKVRecord
// 按完整键名删除单条记录，成功时无业务返回字段。已确认键不存在也视为成功；命名空间不存在、无权限或服务出错不视为成功。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVRecordWithContext(ctx context.Context, request *DeleteKVRecordRequest) (response *DeleteKVRecordResponse, err error) {
    if request == nil {
        request = NewDeleteKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewDeletePlatformMiddlewareRequest() (request *DeletePlatformMiddlewareRequest) {
    request = &DeletePlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeletePlatformMiddleware")
    
    
    return
}

func NewDeletePlatformMiddlewareResponse() (response *DeletePlatformMiddlewareResponse) {
    response = &DeletePlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeletePlatformMiddleware
// 删除平台请求中间件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeletePlatformMiddleware(request *DeletePlatformMiddlewareRequest) (response *DeletePlatformMiddlewareResponse, err error) {
    return c.DeletePlatformMiddlewareWithContext(context.Background(), request)
}

// DeletePlatformMiddleware
// 删除平台请求中间件
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeletePlatformMiddlewareWithContext(ctx context.Context, request *DeletePlatformMiddlewareRequest) (response *DeletePlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewDeletePlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeletePlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeletePlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeletePlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectRequest() (request *DeleteProjectRequest) {
    request = &DeleteProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProject")
    
    
    return
}

func NewDeleteProjectResponse() (response *DeleteProjectResponse) {
    response = &DeleteProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProject
// 删除项目。进行中的构建会阻止删除。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProject(request *DeleteProjectRequest) (response *DeleteProjectResponse, err error) {
    return c.DeleteProjectWithContext(context.Background(), request)
}

// DeleteProject
// 删除项目。进行中的构建会阻止删除。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectWithContext(ctx context.Context, request *DeleteProjectRequest) (response *DeleteProjectResponse, err error) {
    if request == nil {
        request = NewDeleteProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectCustomDomainsRequest() (request *DeleteProjectCustomDomainsRequest) {
    request = &DeleteProjectCustomDomainsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProjectCustomDomains")
    
    
    return
}

func NewDeleteProjectCustomDomainsResponse() (response *DeleteProjectCustomDomainsResponse) {
    response = &DeleteProjectCustomDomainsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProjectCustomDomains
// 按域名解绑项目的自定义域名。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectCustomDomains(request *DeleteProjectCustomDomainsRequest) (response *DeleteProjectCustomDomainsResponse, err error) {
    return c.DeleteProjectCustomDomainsWithContext(context.Background(), request)
}

// DeleteProjectCustomDomains
// 按域名解绑项目的自定义域名。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectCustomDomainsWithContext(ctx context.Context, request *DeleteProjectCustomDomainsRequest) (response *DeleteProjectCustomDomainsResponse, err error) {
    if request == nil {
        request = NewDeleteProjectCustomDomainsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProjectCustomDomains")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProjectCustomDomains require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectCustomDomainsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectEnvsRequest() (request *DeleteProjectEnvsRequest) {
    request = &DeleteProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProjectEnvs")
    
    
    return
}

func NewDeleteProjectEnvsResponse() (response *DeleteProjectEnvsResponse) {
    response = &DeleteProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProjectEnvs
// 按 EnvVars 删除环境变量。按 Id 或 Key 匹配。Value 必填但不参与匹配，可传任意值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectEnvs(request *DeleteProjectEnvsRequest) (response *DeleteProjectEnvsResponse, err error) {
    return c.DeleteProjectEnvsWithContext(context.Background(), request)
}

// DeleteProjectEnvs
// 按 EnvVars 删除环境变量。按 Id 或 Key 匹配。Value 必填但不参与匹配，可传任意值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectEnvsWithContext(ctx context.Context, request *DeleteProjectEnvsRequest) (response *DeleteProjectEnvsResponse, err error) {
    if request == nil {
        request = NewDeleteProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTokensRequest() (request *DeleteTokensRequest) {
    request = &DeleteTokensRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteTokens")
    
    
    return
}

func NewDeleteTokensResponse() (response *DeleteTokensResponse) {
    response = &DeleteTokensResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTokens
// 按 TokenId 删除 API Token，或按 TenantId 作废该租户下的全部子 Token。TokenIds、TenantId 至少传一个。没有匹配的 Token 时返回 FailedOperation。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteTokens(request *DeleteTokensRequest) (response *DeleteTokensResponse, err error) {
    return c.DeleteTokensWithContext(context.Background(), request)
}

// DeleteTokens
// 按 TokenId 删除 API Token，或按 TenantId 作废该租户下的全部子 Token。TokenIds、TenantId 至少传一个。没有匹配的 Token 时返回 FailedOperation。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteTokensWithContext(ctx context.Context, request *DeleteTokensRequest) (response *DeleteTokensResponse, err error) {
    if request == nil {
        request = NewDeleteTokensRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteTokens")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTokens require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTokensResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAgentMetricsByZoneRequest() (request *DescribeAgentMetricsByZoneRequest) {
    request = &DescribeAgentMetricsByZoneRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeAgentMetricsByZone")
    
    
    return
}

func NewDescribeAgentMetricsByZoneResponse() (response *DescribeAgentMetricsByZoneResponse) {
    response = &DescribeAgentMetricsByZoneResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAgentMetricsByZone
// 查询站点维度 Agent 调用、模型调用、错误率、平均耗时、Token 消耗 KPI 概览、时序图表及按项目分页明细。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeAgentMetricsByZone(request *DescribeAgentMetricsByZoneRequest) (response *DescribeAgentMetricsByZoneResponse, err error) {
    return c.DescribeAgentMetricsByZoneWithContext(context.Background(), request)
}

// DescribeAgentMetricsByZone
// 查询站点维度 Agent 调用、模型调用、错误率、平均耗时、Token 消耗 KPI 概览、时序图表及按项目分页明细。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeAgentMetricsByZoneWithContext(ctx context.Context, request *DescribeAgentMetricsByZoneRequest) (response *DescribeAgentMetricsByZoneResponse, err error) {
    if request == nil {
        request = NewDescribeAgentMetricsByZoneRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeAgentMetricsByZone")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAgentMetricsByZone require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAgentMetricsByZoneResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBlobStatsRequest() (request *DescribeBlobStatsRequest) {
    request = &DescribeBlobStatsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeBlobStats")
    
    
    return
}

func NewDescribeBlobStatsResponse() (response *DescribeBlobStatsResponse) {
    response = &DescribeBlobStatsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBlobStats
// 查询站点或指定项目下 Blob 的读写请求次数、上下行流量时序以及存储容量快照曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBlobStats(request *DescribeBlobStatsRequest) (response *DescribeBlobStatsResponse, err error) {
    return c.DescribeBlobStatsWithContext(context.Background(), request)
}

// DescribeBlobStats
// 查询站点或指定项目下 Blob 的读写请求次数、上下行流量时序以及存储容量快照曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBlobStatsWithContext(ctx context.Context, request *DescribeBlobStatsRequest) (response *DescribeBlobStatsResponse, err error) {
    if request == nil {
        request = NewDescribeBlobStatsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeBlobStats")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBlobStats require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBlobStatsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudFunctionMetricsRequest() (request *DescribeCloudFunctionMetricsRequest) {
    request = &DescribeCloudFunctionMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCloudFunctionMetrics")
    
    
    return
}

func NewDescribeCloudFunctionMetricsResponse() (response *DescribeCloudFunctionMetricsResponse) {
    response = &DescribeCloudFunctionMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudFunctionMetrics
// 查询云函数或 Agent 的调用次数、执行时长、内存占用、资源使用量、状态码分布、错误率与路径 Top 时序数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionMetrics(request *DescribeCloudFunctionMetricsRequest) (response *DescribeCloudFunctionMetricsResponse, err error) {
    return c.DescribeCloudFunctionMetricsWithContext(context.Background(), request)
}

// DescribeCloudFunctionMetrics
// 查询云函数或 Agent 的调用次数、执行时长、内存占用、资源使用量、状态码分布、错误率与路径 Top 时序数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionMetricsWithContext(ctx context.Context, request *DescribeCloudFunctionMetricsRequest) (response *DescribeCloudFunctionMetricsResponse, err error) {
    if request == nil {
        request = NewDescribeCloudFunctionMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCloudFunctionMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudFunctionMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudFunctionMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudFunctionProjectRequestCountRequest() (request *DescribeCloudFunctionProjectRequestCountRequest) {
    request = &DescribeCloudFunctionProjectRequestCountRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCloudFunctionProjectRequestCount")
    
    
    return
}

func NewDescribeCloudFunctionProjectRequestCountResponse() (response *DescribeCloudFunctionProjectRequestCountResponse) {
    response = &DescribeCloudFunctionProjectRequestCountResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudFunctionProjectRequestCount
// 查询指定时间范围内站点下各项目的云函数或 Agent 请求总数，按请求数倒序返回最多 1000 个项目。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionProjectRequestCount(request *DescribeCloudFunctionProjectRequestCountRequest) (response *DescribeCloudFunctionProjectRequestCountResponse, err error) {
    return c.DescribeCloudFunctionProjectRequestCountWithContext(context.Background(), request)
}

// DescribeCloudFunctionProjectRequestCount
// 查询指定时间范围内站点下各项目的云函数或 Agent 请求总数，按请求数倒序返回最多 1000 个项目。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionProjectRequestCountWithContext(ctx context.Context, request *DescribeCloudFunctionProjectRequestCountRequest) (response *DescribeCloudFunctionProjectRequestCountResponse, err error) {
    if request == nil {
        request = NewDescribeCloudFunctionProjectRequestCountRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCloudFunctionProjectRequestCount")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudFunctionProjectRequestCount require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudFunctionProjectRequestCountResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCosTempTokenRequest() (request *DescribeCosTempTokenRequest) {
    request = &DescribeCosTempTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCosTempToken")
    
    
    return
}

func NewDescribeCosTempTokenResponse() (response *DescribeCosTempTokenResponse) {
    response = &DescribeCosTempTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCosTempToken
// 获取上传制品用的 COS 桶、地域、目标路径和临时密钥。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCosTempToken(request *DescribeCosTempTokenRequest) (response *DescribeCosTempTokenResponse, err error) {
    return c.DescribeCosTempTokenWithContext(context.Background(), request)
}

// DescribeCosTempToken
// 获取上传制品用的 COS 桶、地域、目标路径和临时密钥。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCosTempTokenWithContext(ctx context.Context, request *DescribeCosTempTokenRequest) (response *DescribeCosTempTokenResponse, err error) {
    if request == nil {
        request = NewDescribeCosTempTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCosTempToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCosTempToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCosTempTokenResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseBindingsRequest() (request *DescribeDatabaseBindingsRequest) {
    request = &DescribeDatabaseBindingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseBindings")
    
    
    return
}

func NewDescribeDatabaseBindingsResponse() (response *DescribeDatabaseBindingsResponse) {
    response = &DescribeDatabaseBindingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseBindings
// 列出某库已绑定的项目，按绑定时间降序。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseBindings(request *DescribeDatabaseBindingsRequest) (response *DescribeDatabaseBindingsResponse, err error) {
    return c.DescribeDatabaseBindingsWithContext(context.Background(), request)
}

// DescribeDatabaseBindings
// 列出某库已绑定的项目，按绑定时间降序。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseBindingsWithContext(ctx context.Context, request *DescribeDatabaseBindingsRequest) (response *DescribeDatabaseBindingsResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseBindingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseBindings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseBindings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseBindingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseDetailRequest() (request *DescribeDatabaseDetailRequest) {
    request = &DescribeDatabaseDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseDetail")
    
    
    return
}

func NewDescribeDatabaseDetailResponse() (response *DescribeDatabaseDetailResponse) {
    response = &DescribeDatabaseDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseDetail
// 查询单个平台托管 PostgreSQL。不存在或不属于当前账号时返回 InvalidParameter。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseDetail(request *DescribeDatabaseDetailRequest) (response *DescribeDatabaseDetailResponse, err error) {
    return c.DescribeDatabaseDetailWithContext(context.Background(), request)
}

// DescribeDatabaseDetail
// 查询单个平台托管 PostgreSQL。不存在或不属于当前账号时返回 InvalidParameter。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseDetailWithContext(ctx context.Context, request *DescribeDatabaseDetailRequest) (response *DescribeDatabaseDetailResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseObjectsRequest() (request *DescribeDatabaseObjectsRequest) {
    request = &DescribeDatabaseObjectsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseObjects")
    
    
    return
}

func NewDescribeDatabaseObjectsResponse() (response *DescribeDatabaseObjectsResponse) {
    response = &DescribeDatabaseObjectsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseObjects
// 列出 public 下的表和视图。库必须 READY。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseObjects(request *DescribeDatabaseObjectsRequest) (response *DescribeDatabaseObjectsResponse, err error) {
    return c.DescribeDatabaseObjectsWithContext(context.Background(), request)
}

// DescribeDatabaseObjects
// 列出 public 下的表和视图。库必须 READY。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseObjectsWithContext(ctx context.Context, request *DescribeDatabaseObjectsRequest) (response *DescribeDatabaseObjectsResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseObjectsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseObjects")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseObjects require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseObjectsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseQuotaRequest() (request *DescribeDatabaseQuotaRequest) {
    request = &DescribeDatabaseQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseQuota")
    
    
    return
}

func NewDescribeDatabaseQuotaResponse() (response *DescribeDatabaseQuotaResponse) {
    response = &DescribeDatabaseQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseQuota
// 查询账号库数配额。Used 按 AppId 统计未删除的库。Limit 由入参 Plan 决定，缺省 plan-free。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseQuota(request *DescribeDatabaseQuotaRequest) (response *DescribeDatabaseQuotaResponse, err error) {
    return c.DescribeDatabaseQuotaWithContext(context.Background(), request)
}

// DescribeDatabaseQuota
// 查询账号库数配额。Used 按 AppId 统计未删除的库。Limit 由入参 Plan 决定，缺省 plan-free。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseQuotaWithContext(ctx context.Context, request *DescribeDatabaseQuotaRequest) (response *DescribeDatabaseQuotaResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabasesRequest() (request *DescribeDatabasesRequest) {
    request = &DescribeDatabasesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabases")
    
    
    return
}

func NewDescribeDatabasesResponse() (response *DescribeDatabasesResponse) {
    response = &DescribeDatabasesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabases
// 列出该 AppId 下未删除的库，按创建时间降序。不传 PageSize 时返回全部。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabases(request *DescribeDatabasesRequest) (response *DescribeDatabasesResponse, err error) {
    return c.DescribeDatabasesWithContext(context.Background(), request)
}

// DescribeDatabases
// 列出该 AppId 下未删除的库，按创建时间降序。不传 PageSize 时返回全部。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabasesWithContext(ctx context.Context, request *DescribeDatabasesRequest) (response *DescribeDatabasesResponse, err error) {
    if request == nil {
        request = NewDescribeDatabasesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabases")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabases require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabasesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeploymentLogRequest() (request *DescribeDeploymentLogRequest) {
    request = &DescribeDeploymentLogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDeploymentLog")
    
    
    return
}

func NewDescribeDeploymentLogResponse() (response *DescribeDeploymentLogResponse) {
    response = &DescribeDeploymentLogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeploymentLog
// 返回构建日志的访问地址。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentLog(request *DescribeDeploymentLogRequest) (response *DescribeDeploymentLogResponse, err error) {
    return c.DescribeDeploymentLogWithContext(context.Background(), request)
}

// DescribeDeploymentLog
// 返回构建日志的访问地址。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentLogWithContext(ctx context.Context, request *DescribeDeploymentLogRequest) (response *DescribeDeploymentLogResponse, err error) {
    if request == nil {
        request = NewDescribeDeploymentLogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDeploymentLog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeploymentLog require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeploymentLogResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeploymentsRequest() (request *DescribeDeploymentsRequest) {
    request = &DescribeDeploymentsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDeployments")
    
    
    return
}

func NewDescribeDeploymentsResponse() (response *DescribeDeploymentsResponse) {
    response = &DescribeDeploymentsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeployments
// 查询项目的部署记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeployments(request *DescribeDeploymentsRequest) (response *DescribeDeploymentsResponse, err error) {
    return c.DescribeDeploymentsWithContext(context.Background(), request)
}

// DescribeDeployments
// 查询项目的部署记录。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentsWithContext(ctx context.Context, request *DescribeDeploymentsRequest) (response *DescribeDeploymentsResponse, err error) {
    if request == nil {
        request = NewDescribeDeploymentsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDeployments")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeployments require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeploymentsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvironmentsRequest() (request *DescribeEnvironmentsRequest) {
    request = &DescribeEnvironmentsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeEnvironments")
    
    
    return
}

func NewDescribeEnvironmentsResponse() (response *DescribeEnvironmentsResponse) {
    response = &DescribeEnvironmentsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvironments
// 查询项目下的环境，含内置 Production、Preview 和自定义环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeEnvironments(request *DescribeEnvironmentsRequest) (response *DescribeEnvironmentsResponse, err error) {
    return c.DescribeEnvironmentsWithContext(context.Background(), request)
}

// DescribeEnvironments
// 查询项目下的环境，含内置 Production、Preview 和自定义环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeEnvironmentsWithContext(ctx context.Context, request *DescribeEnvironmentsRequest) (response *DescribeEnvironmentsResponse, err error) {
    if request == nil {
        request = NewDescribeEnvironmentsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeEnvironments")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvironments require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvironmentsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEventSubscriptionsRequest() (request *DescribeEventSubscriptionsRequest) {
    request = &DescribeEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeEventSubscriptions")
    
    
    return
}

func NewDescribeEventSubscriptionsResponse() (response *DescribeEventSubscriptionsResponse) {
    response = &DescribeEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEventSubscriptions
// 分页查询站点下的事件订阅，支持按项目、事件类型、通知方式和启用状态筛选，按订阅 ID 升序返回。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) DescribeEventSubscriptions(request *DescribeEventSubscriptionsRequest) (response *DescribeEventSubscriptionsResponse, err error) {
    return c.DescribeEventSubscriptionsWithContext(context.Background(), request)
}

// DescribeEventSubscriptions
// 分页查询站点下的事件订阅，支持按项目、事件类型、通知方式和启用状态筛选，按订阅 ID 升序返回。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) DescribeEventSubscriptionsWithContext(ctx context.Context, request *DescribeEventSubscriptionsRequest) (response *DescribeEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewDescribeEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVBindingsRequest() (request *DescribeKVBindingsRequest) {
    request = &DescribeKVBindingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVBindings")
    
    
    return
}

func NewDescribeKVBindingsResponse() (response *DescribeKVBindingsResponse) {
    response = &DescribeKVBindingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVBindings
// 查询当前账号在指定站点的新 KV 项目绑定。省略所有过滤条件时列出本站新 KV 的绑定；同时传入 NamespaceId 和 ProjectId 时取交集。按 ProjectId 查询时，项目校验可能返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVBindings(request *DescribeKVBindingsRequest) (response *DescribeKVBindingsResponse, err error) {
    return c.DescribeKVBindingsWithContext(context.Background(), request)
}

// DescribeKVBindings
// 查询当前账号在指定站点的新 KV 项目绑定。省略所有过滤条件时列出本站新 KV 的绑定；同时传入 NamespaceId 和 ProjectId 时取交集。按 ProjectId 查询时，项目校验可能返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVBindingsWithContext(ctx context.Context, request *DescribeKVBindingsRequest) (response *DescribeKVBindingsResponse, err error) {
    if request == nil {
        request = NewDescribeKVBindingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVBindings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVBindings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVBindingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVKeysRequest() (request *DescribeKVKeysRequest) {
    request = &DescribeKVKeysRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVKeys")
    
    
    return
}

func NewDescribeKVKeysResponse() (response *DescribeKVKeysResponse) {
    response = &DescribeKVKeysResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVKeys
// 在指定命名空间内分页列出键名，可按前缀过滤；不返回值。NextCursor 为空字符串时停止翻页。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVKeys(request *DescribeKVKeysRequest) (response *DescribeKVKeysResponse, err error) {
    return c.DescribeKVKeysWithContext(context.Background(), request)
}

// DescribeKVKeys
// 在指定命名空间内分页列出键名，可按前缀过滤；不返回值。NextCursor 为空字符串时停止翻页。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVKeysWithContext(ctx context.Context, request *DescribeKVKeysRequest) (response *DescribeKVKeysResponse, err error) {
    if request == nil {
        request = NewDescribeKVKeysRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVKeys")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVKeys require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVKeysResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVNamespacesRequest() (request *DescribeKVNamespacesRequest) {
    request = &DescribeKVNamespacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVNamespaces")
    
    
    return
}

func NewDescribeKVNamespacesResponse() (response *DescribeKVNamespacesResponse) {
    response = &DescribeKVNamespacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVNamespaces
// 查询当前账号在指定站点的新 KV 命名空间。省略所有过滤条件时列出本站新 KV；同时传入 NamespaceId 和 Name 时取交集，Name 精确相等，不支持 LIKE 模糊匹配。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVNamespaces(request *DescribeKVNamespacesRequest) (response *DescribeKVNamespacesResponse, err error) {
    return c.DescribeKVNamespacesWithContext(context.Background(), request)
}

// DescribeKVNamespaces
// 查询当前账号在指定站点的新 KV 命名空间。省略所有过滤条件时列出本站新 KV；同时传入 NamespaceId 和 Name 时取交集，Name 精确相等，不支持 LIKE 模糊匹配。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVNamespacesWithContext(ctx context.Context, request *DescribeKVNamespacesRequest) (response *DescribeKVNamespacesResponse, err error) {
    if request == nil {
        request = NewDescribeKVNamespacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVNamespaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVNamespaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVNamespacesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVRecordRequest() (request *DescribeKVRecordRequest) {
    request = &DescribeKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVRecord")
    
    
    return
}

func NewDescribeKVRecordResponse() (response *DescribeKVRecordResponse) {
    response = &DescribeKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVRecord
// 按完整键名读取单条记录。仅确认键不存在时返回 Found=false、Value=null；无权限、命名空间不存在或服务出错均不算缺键。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVRecord(request *DescribeKVRecordRequest) (response *DescribeKVRecordResponse, err error) {
    return c.DescribeKVRecordWithContext(context.Background(), request)
}

// DescribeKVRecord
// 按完整键名读取单条记录。仅确认键不存在时返回 Found=false、Value=null；无权限、命名空间不存在或服务出错均不算缺键。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVRecordWithContext(ctx context.Context, request *DescribeKVRecordRequest) (response *DescribeKVRecordResponse, err error) {
    if request == nil {
        request = NewDescribeKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareRequest() (request *DescribePlatformMiddlewareRequest) {
    request = &DescribePlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddleware")
    
    
    return
}

func NewDescribePlatformMiddlewareResponse() (response *DescribePlatformMiddlewareResponse) {
    response = &DescribePlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddleware
// 查询平台请求中间件。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribePlatformMiddleware(request *DescribePlatformMiddlewareRequest) (response *DescribePlatformMiddlewareResponse, err error) {
    return c.DescribePlatformMiddlewareWithContext(context.Background(), request)
}

// DescribePlatformMiddleware
// 查询平台请求中间件。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribePlatformMiddlewareWithContext(ctx context.Context, request *DescribePlatformMiddlewareRequest) (response *DescribePlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareEnvsRequest() (request *DescribePlatformMiddlewareEnvsRequest) {
    request = &DescribePlatformMiddlewareEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareEnvs")
    
    
    return
}

func NewDescribePlatformMiddlewareEnvsResponse() (response *DescribePlatformMiddlewareEnvsResponse) {
    response = &DescribePlatformMiddlewareEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareEnvs
// 查询指定工作空间（站点）下平台请求中间件的环境变量列表，按创建时间倒序。加密变量的 Value 固定返回空字符串；环境变量注入到 fetch(request, env, ctx) 的 env 上，最多 64 个。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareEnvs(request *DescribePlatformMiddlewareEnvsRequest) (response *DescribePlatformMiddlewareEnvsResponse, err error) {
    return c.DescribePlatformMiddlewareEnvsWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareEnvs
// 查询指定工作空间（站点）下平台请求中间件的环境变量列表，按创建时间倒序。加密变量的 Value 固定返回空字符串；环境变量注入到 fetch(request, env, ctx) 的 env 上，最多 64 个。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareEnvsWithContext(ctx context.Context, request *DescribePlatformMiddlewareEnvsRequest) (response *DescribePlatformMiddlewareEnvsResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareKvBindsRequest() (request *DescribePlatformMiddlewareKvBindsRequest) {
    request = &DescribePlatformMiddlewareKvBindsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareKvBinds")
    
    
    return
}

func NewDescribePlatformMiddlewareKvBindsResponse() (response *DescribePlatformMiddlewareKvBindsResponse) {
    response = &DescribePlatformMiddlewareKvBindsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareKvBinds
// 查询指定工作空间（站点）下平台请求中间件的 KV 命名空间绑定列表。绑定变量名会以 js_binding 注入运行时成为全局变量，供中间件脚本调用 KV 方法；NamespaceId 即其它 KV 接口里的 OeKvNsId。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareKvBinds(request *DescribePlatformMiddlewareKvBindsRequest) (response *DescribePlatformMiddlewareKvBindsResponse, err error) {
    return c.DescribePlatformMiddlewareKvBindsWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareKvBinds
// 查询指定工作空间（站点）下平台请求中间件的 KV 命名空间绑定列表。绑定变量名会以 js_binding 注入运行时成为全局变量，供中间件脚本调用 KV 方法；NamespaceId 即其它 KV 接口里的 OeKvNsId。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareKvBindsWithContext(ctx context.Context, request *DescribePlatformMiddlewareKvBindsRequest) (response *DescribePlatformMiddlewareKvBindsResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareKvBindsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareKvBinds")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareKvBinds require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareKvBindsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareTokenRequest() (request *DescribePlatformMiddlewareTokenRequest) {
    request = &DescribePlatformMiddlewareTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareToken")
    
    
    return
}

func NewDescribePlatformMiddlewareTokenResponse() (response *DescribePlatformMiddlewareTokenResponse) {
    response = &DescribePlatformMiddlewareTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareToken
// 查询平台中间件上传Token。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePlatformMiddlewareToken(request *DescribePlatformMiddlewareTokenRequest) (response *DescribePlatformMiddlewareTokenResponse, err error) {
    return c.DescribePlatformMiddlewareTokenWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareToken
// 查询平台中间件上传Token。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePlatformMiddlewareTokenWithContext(ctx context.Context, request *DescribePlatformMiddlewareTokenRequest) (response *DescribePlatformMiddlewareTokenResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareTokenResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectDatabasesRequest() (request *DescribeProjectDatabasesRequest) {
    request = &DescribeProjectDatabasesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjectDatabases")
    
    
    return
}

func NewDescribeProjectDatabasesResponse() (response *DescribeProjectDatabasesResponse) {
    response = &DescribeProjectDatabasesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjectDatabases
// 列出某项目已绑定的库，按绑定时间降序。已删除的库不出现。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectDatabases(request *DescribeProjectDatabasesRequest) (response *DescribeProjectDatabasesResponse, err error) {
    return c.DescribeProjectDatabasesWithContext(context.Background(), request)
}

// DescribeProjectDatabases
// 列出某项目已绑定的库，按绑定时间降序。已删除的库不出现。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectDatabasesWithContext(ctx context.Context, request *DescribeProjectDatabasesRequest) (response *DescribeProjectDatabasesResponse, err error) {
    if request == nil {
        request = NewDescribeProjectDatabasesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjectDatabases")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjectDatabases require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectDatabasesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectEnvsRequest() (request *DescribeProjectEnvsRequest) {
    request = &DescribeProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjectEnvs")
    
    
    return
}

func NewDescribeProjectEnvsResponse() (response *DescribeProjectEnvsResponse) {
    response = &DescribeProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjectEnvs
// 查询项目环境变量。不传 Env 时返回全部作用域。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectEnvs(request *DescribeProjectEnvsRequest) (response *DescribeProjectEnvsResponse, err error) {
    return c.DescribeProjectEnvsWithContext(context.Background(), request)
}

// DescribeProjectEnvs
// 查询项目环境变量。不传 Env 时返回全部作用域。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectEnvsWithContext(ctx context.Context, request *DescribeProjectEnvsRequest) (response *DescribeProjectEnvsResponse, err error) {
    if request == nil {
        request = NewDescribeProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectsRequest() (request *DescribeProjectsRequest) {
    request = &DescribeProjectsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjects")
    
    
    return
}

func NewDescribeProjectsResponse() (response *DescribeProjectsResponse) {
    response = &DescribeProjectsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjects
// 分页查询站点下的项目。Offset 是页码偏移，后端按 Offset * Limit 跳过。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjects(request *DescribeProjectsRequest) (response *DescribeProjectsResponse, err error) {
    return c.DescribeProjectsWithContext(context.Background(), request)
}

// DescribeProjects
// 分页查询站点下的项目。Offset 是页码偏移，后端按 Offset * Limit 跳过。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectsWithContext(ctx context.Context, request *DescribeProjectsRequest) (response *DescribeProjectsResponse, err error) {
    if request == nil {
        request = NewDescribeProjectsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjects")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjects require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingFunctionAnalysisDataRequest() (request *DescribeTimingFunctionAnalysisDataRequest) {
    request = &DescribeTimingFunctionAnalysisDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingFunctionAnalysisData")
    
    
    return
}

func NewDescribeTimingFunctionAnalysisDataResponse() (response *DescribeTimingFunctionAnalysisDataResponse) {
    response = &DescribeTimingFunctionAnalysisDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingFunctionAnalysisData
// 查询站点或项目下边缘函数的执行次数、CPU 耗时、挂钟耗时及分位时序数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionAnalysisData(request *DescribeTimingFunctionAnalysisDataRequest) (response *DescribeTimingFunctionAnalysisDataResponse, err error) {
    return c.DescribeTimingFunctionAnalysisDataWithContext(context.Background(), request)
}

// DescribeTimingFunctionAnalysisData
// 查询站点或项目下边缘函数的执行次数、CPU 耗时、挂钟耗时及分位时序数据。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionAnalysisDataWithContext(ctx context.Context, request *DescribeTimingFunctionAnalysisDataRequest) (response *DescribeTimingFunctionAnalysisDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingFunctionAnalysisDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingFunctionAnalysisData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingFunctionAnalysisData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingFunctionAnalysisDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingFunctionRequestCountDataRequest() (request *DescribeTimingFunctionRequestCountDataRequest) {
    request = &DescribeTimingFunctionRequestCountDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingFunctionRequestCountData")
    
    
    return
}

func NewDescribeTimingFunctionRequestCountDataResponse() (response *DescribeTimingFunctionRequestCountDataResponse) {
    response = &DescribeTimingFunctionRequestCountDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingFunctionRequestCountData
// 查询站点或项目下边缘函数总请求数、执行成功数与执行异常数三条时序曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionRequestCountData(request *DescribeTimingFunctionRequestCountDataRequest) (response *DescribeTimingFunctionRequestCountDataResponse, err error) {
    return c.DescribeTimingFunctionRequestCountDataWithContext(context.Background(), request)
}

// DescribeTimingFunctionRequestCountData
// 查询站点或项目下边缘函数总请求数、执行成功数与执行异常数三条时序曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionRequestCountDataWithContext(ctx context.Context, request *DescribeTimingFunctionRequestCountDataRequest) (response *DescribeTimingFunctionRequestCountDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingFunctionRequestCountDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingFunctionRequestCountData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingFunctionRequestCountData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingFunctionRequestCountDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingL7StatusCategoryDataRequest() (request *DescribeTimingL7StatusCategoryDataRequest) {
    request = &DescribeTimingL7StatusCategoryDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingL7StatusCategoryData")
    
    
    return
}

func NewDescribeTimingL7StatusCategoryDataResponse() (response *DescribeTimingL7StatusCategoryDataResponse) {
    response = &DescribeTimingL7StatusCategoryDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingL7StatusCategoryData
// 查询站点或指定项目下 1XX、2XX、3XX、4XX、5XX 五类 L7 状态码请求数时序曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingL7StatusCategoryData(request *DescribeTimingL7StatusCategoryDataRequest) (response *DescribeTimingL7StatusCategoryDataResponse, err error) {
    return c.DescribeTimingL7StatusCategoryDataWithContext(context.Background(), request)
}

// DescribeTimingL7StatusCategoryData
// 查询站点或指定项目下 1XX、2XX、3XX、4XX、5XX 五类 L7 状态码请求数时序曲线。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingL7StatusCategoryDataWithContext(ctx context.Context, request *DescribeTimingL7StatusCategoryDataRequest) (response *DescribeTimingL7StatusCategoryDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingL7StatusCategoryDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingL7StatusCategoryData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingL7StatusCategoryData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingL7StatusCategoryDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeZoneCustomDomainsRequest() (request *DescribeZoneCustomDomainsRequest) {
    request = &DescribeZoneCustomDomainsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeZoneCustomDomains")
    
    
    return
}

func NewDescribeZoneCustomDomainsResponse() (response *DescribeZoneCustomDomainsResponse) {
    response = &DescribeZoneCustomDomainsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeZoneCustomDomains
// 查询项目在站点下的自定义域名和预设域名。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneCustomDomains(request *DescribeZoneCustomDomainsRequest) (response *DescribeZoneCustomDomainsResponse, err error) {
    return c.DescribeZoneCustomDomainsWithContext(context.Background(), request)
}

// DescribeZoneCustomDomains
// 查询项目在站点下的自定义域名和预设域名。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneCustomDomainsWithContext(ctx context.Context, request *DescribeZoneCustomDomainsRequest) (response *DescribeZoneCustomDomainsResponse, err error) {
    if request == nil {
        request = NewDescribeZoneCustomDomainsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeZoneCustomDomains")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeZoneCustomDomains require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeZoneCustomDomainsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeZoneL7AnalysisDataRequest() (request *DescribeZoneL7AnalysisDataRequest) {
    request = &DescribeZoneL7AnalysisDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeZoneL7AnalysisData")
    
    
    return
}

func NewDescribeZoneL7AnalysisDataResponse() (response *DescribeZoneL7AnalysisDataResponse) {
    response = &DescribeZoneL7AnalysisDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeZoneL7AnalysisData
// 查询 Makers 站点级 L7 访问时序数据（流量、请求数、带宽），后台自动合并泛域名与非泛域名用量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneL7AnalysisData(request *DescribeZoneL7AnalysisDataRequest) (response *DescribeZoneL7AnalysisDataResponse, err error) {
    return c.DescribeZoneL7AnalysisDataWithContext(context.Background(), request)
}

// DescribeZoneL7AnalysisData
// 查询 Makers 站点级 L7 访问时序数据（流量、请求数、带宽），后台自动合并泛域名与非泛域名用量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneL7AnalysisDataWithContext(ctx context.Context, request *DescribeZoneL7AnalysisDataRequest) (response *DescribeZoneL7AnalysisDataResponse, err error) {
    if request == nil {
        request = NewDescribeZoneL7AnalysisDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeZoneL7AnalysisData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeZoneL7AnalysisData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeZoneL7AnalysisDataResponse()
    err = c.Send(request, response)
    return
}

func NewExecuteDatabaseStatementRequest() (request *ExecuteDatabaseStatementRequest) {
    request = &ExecuteDatabaseStatementRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ExecuteDatabaseStatement")
    
    
    return
}

func NewExecuteDatabaseStatementResponse() (response *ExecuteDatabaseStatementResponse) {
    response = &ExecuteDatabaseStatementResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExecuteDatabaseStatement
// 通过客户本身的 admin 账号来执行 PostgreSQL 数据库的管理操作。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ExecuteDatabaseStatement(request *ExecuteDatabaseStatementRequest) (response *ExecuteDatabaseStatementResponse, err error) {
    return c.ExecuteDatabaseStatementWithContext(context.Background(), request)
}

// ExecuteDatabaseStatement
// 通过客户本身的 admin 账号来执行 PostgreSQL 数据库的管理操作。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ExecuteDatabaseStatementWithContext(ctx context.Context, request *ExecuteDatabaseStatementRequest) (response *ExecuteDatabaseStatementResponse, err error) {
    if request == nil {
        request = NewExecuteDatabaseStatementRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ExecuteDatabaseStatement")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExecuteDatabaseStatement require credential")
    }

    request.SetContext(ctx)
    
    response = NewExecuteDatabaseStatementResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDatabaseBindingRequest() (request *ModifyDatabaseBindingRequest) {
    request = &ModifyDatabaseBindingRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyDatabaseBinding")
    
    
    return
}

func NewModifyDatabaseBindingResponse() (response *ModifyDatabaseBindingResponse) {
    response = &ModifyDatabaseBindingResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDatabaseBinding
// 修改已有绑定的别名。别名不变时直接成功。没有这条绑定返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDatabaseBinding(request *ModifyDatabaseBindingRequest) (response *ModifyDatabaseBindingResponse, err error) {
    return c.ModifyDatabaseBindingWithContext(context.Background(), request)
}

// ModifyDatabaseBinding
// 修改已有绑定的别名。别名不变时直接成功。没有这条绑定返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDatabaseBindingWithContext(ctx context.Context, request *ModifyDatabaseBindingRequest) (response *ModifyDatabaseBindingResponse, err error) {
    if request == nil {
        request = NewModifyDatabaseBindingRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyDatabaseBinding")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDatabaseBinding require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDatabaseBindingResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDomainHttpConfigRequest() (request *ModifyDomainHttpConfigRequest) {
    request = &ModifyDomainHttpConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyDomainHttpConfig")
    
    
    return
}

func NewModifyDomainHttpConfigResponse() (response *ModifyDomainHttpConfigResponse) {
    response = &ModifyDomainHttpConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDomainHttpConfig
// 修改域名的 HTTP 配置，包括 IPv6、HTTP/2、OCSP 装订、强制 HTTPS 跳转与 HSTS。未传的配置项保持原值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDomainHttpConfig(request *ModifyDomainHttpConfigRequest) (response *ModifyDomainHttpConfigResponse, err error) {
    return c.ModifyDomainHttpConfigWithContext(context.Background(), request)
}

// ModifyDomainHttpConfig
// 修改域名的 HTTP 配置，包括 IPv6、HTTP/2、OCSP 装订、强制 HTTPS 跳转与 HSTS。未传的配置项保持原值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDomainHttpConfigWithContext(ctx context.Context, request *ModifyDomainHttpConfigRequest) (response *ModifyDomainHttpConfigResponse, err error) {
    if request == nil {
        request = NewModifyDomainHttpConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyDomainHttpConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDomainHttpConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDomainHttpConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvironmentRequest() (request *ModifyEnvironmentRequest) {
    request = &ModifyEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyEnvironment")
    
    
    return
}

func NewModifyEnvironmentResponse() (response *ModifyEnvironmentResponse) {
    response = &ModifyEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnvironment
// 修改项目环境的名称、关联分支、自动部署开关或环境专属环境变量，通过 ProjectId + Slug 定位环境，Slug 不可修改。内置环境（Production、Preview）不允许修改名称；Production 始终自动部署，AutoDeploy 对其不生效。传入 EnvVars 时全量替换该环境下可见的环境变量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyEnvironment(request *ModifyEnvironmentRequest) (response *ModifyEnvironmentResponse, err error) {
    return c.ModifyEnvironmentWithContext(context.Background(), request)
}

// ModifyEnvironment
// 修改项目环境的名称、关联分支、自动部署开关或环境专属环境变量，通过 ProjectId + Slug 定位环境，Slug 不可修改。内置环境（Production、Preview）不允许修改名称；Production 始终自动部署，AutoDeploy 对其不生效。传入 EnvVars 时全量替换该环境下可见的环境变量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyEnvironmentWithContext(ctx context.Context, request *ModifyEnvironmentRequest) (response *ModifyEnvironmentResponse, err error) {
    if request == nil {
        request = NewModifyEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEventSubscriptionsRequest() (request *ModifyEventSubscriptionsRequest) {
    request = &ModifyEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyEventSubscriptions")
    
    
    return
}

func NewModifyEventSubscriptionsResponse() (response *ModifyEventSubscriptionsResponse) {
    response = &ModifyEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEventSubscriptions
// 修改站点下已有事件订阅的项目范围、事件类型、推送地址、鉴权 Token 或启用状态，通过 SubscriptionId 定位订阅，通知方式不可修改。未传入的字段保持不变，ProjectIds、EventTypes 传入即整体替换；至少需要传入一个可修改字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyEventSubscriptions(request *ModifyEventSubscriptionsRequest) (response *ModifyEventSubscriptionsResponse, err error) {
    return c.ModifyEventSubscriptionsWithContext(context.Background(), request)
}

// ModifyEventSubscriptions
// 修改站点下已有事件订阅的项目范围、事件类型、推送地址、鉴权 Token 或启用状态，通过 SubscriptionId 定位订阅，通知方式不可修改。未传入的字段保持不变，ProjectIds、EventTypes 传入即整体替换；至少需要传入一个可修改字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyEventSubscriptionsWithContext(ctx context.Context, request *ModifyEventSubscriptionsRequest) (response *ModifyEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewModifyEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareRequest() (request *ModifyPlatformMiddlewareRequest) {
    request = &ModifyPlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddleware")
    
    
    return
}

func NewModifyPlatformMiddlewareResponse() (response *ModifyPlatformMiddlewareResponse) {
    response = &ModifyPlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddleware
// 修改平台请求中间件。
//
// 此接口无法直接上传文件或上传代码内容，正确步骤如下：
//
// 
//
// 1. 先使用DescribePlatformMiddlewareToken查询腾讯云COS临时秘钥
//
// 2. 使用第一步的临时秘钥将中间件内容传至平台COS桶。
//
// 3. 调用此接口传入DescribePlatformMiddlewareToken返回的SourceKey和FileName。
//
// 
//
// 否则此接口会报错。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyPlatformMiddleware(request *ModifyPlatformMiddlewareRequest) (response *ModifyPlatformMiddlewareResponse, err error) {
    return c.ModifyPlatformMiddlewareWithContext(context.Background(), request)
}

// ModifyPlatformMiddleware
// 修改平台请求中间件。
//
// 此接口无法直接上传文件或上传代码内容，正确步骤如下：
//
// 
//
// 1. 先使用DescribePlatformMiddlewareToken查询腾讯云COS临时秘钥
//
// 2. 使用第一步的临时秘钥将中间件内容传至平台COS桶。
//
// 3. 调用此接口传入DescribePlatformMiddlewareToken返回的SourceKey和FileName。
//
// 
//
// 否则此接口会报错。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyPlatformMiddlewareWithContext(ctx context.Context, request *ModifyPlatformMiddlewareRequest) (response *ModifyPlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareEnvsRequest() (request *ModifyPlatformMiddlewareEnvsRequest) {
    request = &ModifyPlatformMiddlewareEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddlewareEnvs")
    
    
    return
}

func NewModifyPlatformMiddlewareEnvsResponse() (response *ModifyPlatformMiddlewareEnvsResponse) {
    response = &ModifyPlatformMiddlewareEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddlewareEnvs
// 按完整目标列表全量覆盖本站点平台请求中间件的环境变量，最多 64 项；漏传的变量会被删除。保存成功后若中间件已发布，会从 COS 重读原文并重新编译下发 js_mod，不刷新泛域名。成功时返回与查询接口相同的 Envs 结构。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareEnvs(request *ModifyPlatformMiddlewareEnvsRequest) (response *ModifyPlatformMiddlewareEnvsResponse, err error) {
    return c.ModifyPlatformMiddlewareEnvsWithContext(context.Background(), request)
}

// ModifyPlatformMiddlewareEnvs
// 按完整目标列表全量覆盖本站点平台请求中间件的环境变量，最多 64 项；漏传的变量会被删除。保存成功后若中间件已发布，会从 COS 重读原文并重新编译下发 js_mod，不刷新泛域名。成功时返回与查询接口相同的 Envs 结构。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareEnvsWithContext(ctx context.Context, request *ModifyPlatformMiddlewareEnvsRequest) (response *ModifyPlatformMiddlewareEnvsResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddlewareEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddlewareEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareKvBindsRequest() (request *ModifyPlatformMiddlewareKvBindsRequest) {
    request = &ModifyPlatformMiddlewareKvBindsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddlewareKvBinds")
    
    
    return
}

func NewModifyPlatformMiddlewareKvBindsResponse() (response *ModifyPlatformMiddlewareKvBindsResponse) {
    response = &ModifyPlatformMiddlewareKvBindsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddlewareKvBinds
// 按完整目标列表全量覆盖本站点平台请求中间件的 KV 绑定，并刷新本站点全部平台泛域名；传空数组清空全部绑定。一个命名空间在同一站点只能绑定一次，变量名也不能重复。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareKvBinds(request *ModifyPlatformMiddlewareKvBindsRequest) (response *ModifyPlatformMiddlewareKvBindsResponse, err error) {
    return c.ModifyPlatformMiddlewareKvBindsWithContext(context.Background(), request)
}

// ModifyPlatformMiddlewareKvBinds
// 按完整目标列表全量覆盖本站点平台请求中间件的 KV 绑定，并刷新本站点全部平台泛域名；传空数组清空全部绑定。一个命名空间在同一站点只能绑定一次，变量名也不能重复。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareKvBindsWithContext(ctx context.Context, request *ModifyPlatformMiddlewareKvBindsRequest) (response *ModifyPlatformMiddlewareKvBindsResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareKvBindsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddlewareKvBinds")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddlewareKvBinds require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareKvBindsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProjectRequest() (request *ModifyProjectRequest) {
    request = &ModifyProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyProject")
    
    
    return
}

func NewModifyProjectResponse() (response *ModifyProjectResponse) {
    response = &ModifyProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProject
// 修改项目名称和构建配置。未传的字段保持原值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProject(request *ModifyProjectRequest) (response *ModifyProjectResponse, err error) {
    return c.ModifyProjectWithContext(context.Background(), request)
}

// ModifyProject
// 修改项目名称和构建配置。未传的字段保持原值。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectWithContext(ctx context.Context, request *ModifyProjectRequest) (response *ModifyProjectResponse, err error) {
    if request == nil {
        request = NewModifyProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProjectResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProjectEnvsRequest() (request *ModifyProjectEnvsRequest) {
    request = &ModifyProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyProjectEnvs")
    
    
    return
}

func NewModifyProjectEnvsResponse() (response *ModifyProjectEnvsResponse) {
    response = &ModifyProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProjectEnvs
// 按传入的 EnvVars 写入环境变量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectEnvs(request *ModifyProjectEnvsRequest) (response *ModifyProjectEnvsResponse, err error) {
    return c.ModifyProjectEnvsWithContext(context.Background(), request)
}

// ModifyProjectEnvs
// 按传入的 EnvVars 写入环境变量。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectEnvsWithContext(ctx context.Context, request *ModifyProjectEnvsRequest) (response *ModifyProjectEnvsResponse, err error) {
    if request == nil {
        request = NewModifyProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyZoneCustomDomainEnvRequest() (request *ModifyZoneCustomDomainEnvRequest) {
    request = &ModifyZoneCustomDomainEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyZoneCustomDomainEnv")
    
    
    return
}

func NewModifyZoneCustomDomainEnvResponse() (response *ModifyZoneCustomDomainEnvResponse) {
    response = &ModifyZoneCustomDomainEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyZoneCustomDomainEnv
// 把已绑定的自定义域名切到另一个环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyZoneCustomDomainEnv(request *ModifyZoneCustomDomainEnvRequest) (response *ModifyZoneCustomDomainEnvResponse, err error) {
    return c.ModifyZoneCustomDomainEnvWithContext(context.Background(), request)
}

// ModifyZoneCustomDomainEnv
// 把已绑定的自定义域名切到另一个环境。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyZoneCustomDomainEnvWithContext(ctx context.Context, request *ModifyZoneCustomDomainEnvRequest) (response *ModifyZoneCustomDomainEnvResponse, err error) {
    if request == nil {
        request = NewModifyZoneCustomDomainEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyZoneCustomDomainEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyZoneCustomDomainEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyZoneCustomDomainEnvResponse()
    err = c.Send(request, response)
    return
}

func NewPutKVRecordRequest() (request *PutKVRecordRequest) {
    request = &PutKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "PutKVRecord")
    
    
    return
}

func NewPutKVRecordResponse() (response *PutKVRecordResponse) {
    response = &PutKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PutKVRecord
// 写入单条文本记录；键已存在时覆盖其值。不支持设置过期时间。存储容量限制只阻止写入；同时达到写操作配额时优先返回 LimitExceeded.CreateKvStorageQuotaExceeded。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CREATEKVSTORAGEQUOTAEXCEEDED = "LimitExceeded.CreateKvStorageQuotaExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) PutKVRecord(request *PutKVRecordRequest) (response *PutKVRecordResponse, err error) {
    return c.PutKVRecordWithContext(context.Background(), request)
}

// PutKVRecord
// 写入单条文本记录；键已存在时覆盖其值。不支持设置过期时间。存储容量限制只阻止写入；同时达到写操作配额时优先返回 LimitExceeded.CreateKvStorageQuotaExceeded。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CREATEKVSTORAGEQUOTAEXCEEDED = "LimitExceeded.CreateKvStorageQuotaExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) PutKVRecordWithContext(ctx context.Context, request *PutKVRecordRequest) (response *PutKVRecordResponse, err error) {
    if request == nil {
        request = NewPutKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "PutKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PutKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewPutKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewRevealDatabaseCredentialRequest() (request *RevealDatabaseCredentialRequest) {
    request = &RevealDatabaseCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RevealDatabaseCredential")
    
    
    return
}

func NewRevealDatabaseCredentialResponse() (response *RevealDatabaseCredentialResponse) {
    response = &RevealDatabaseCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RevealDatabaseCredential
// 下发 Data API 的 pk_、sk_ 和地址。库必须 READY。Scope 只接受 authenticator。不返回数据库密码。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevealDatabaseCredential(request *RevealDatabaseCredentialRequest) (response *RevealDatabaseCredentialResponse, err error) {
    return c.RevealDatabaseCredentialWithContext(context.Background(), request)
}

// RevealDatabaseCredential
// 下发 Data API 的 pk_、sk_ 和地址。库必须 READY。Scope 只接受 authenticator。不返回数据库密码。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevealDatabaseCredentialWithContext(ctx context.Context, request *RevealDatabaseCredentialRequest) (response *RevealDatabaseCredentialResponse, err error) {
    if request == nil {
        request = NewRevealDatabaseCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RevealDatabaseCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RevealDatabaseCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewRevealDatabaseCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewRevertDeploymentRequest() (request *RevertDeploymentRequest) {
    request = &RevertDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RevertDeployment")
    
    
    return
}

func NewRevertDeploymentResponse() (response *RevertDeploymentResponse) {
    response = &RevertDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RevertDeployment
// 把生产环境切到指定的历史部署：预设域名和 Production 自定义域名指向它，并设为当前生产版本。只能切到 Env 为 Production 且 Status 为 Success 的部署，否则返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevertDeployment(request *RevertDeploymentRequest) (response *RevertDeploymentResponse, err error) {
    return c.RevertDeploymentWithContext(context.Background(), request)
}

// RevertDeployment
// 把生产环境切到指定的历史部署：预设域名和 Production 自定义域名指向它，并设为当前生产版本。只能切到 Env 为 Production 且 Status 为 Success 的部署，否则返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevertDeploymentWithContext(ctx context.Context, request *RevertDeploymentRequest) (response *RevertDeploymentResponse, err error) {
    if request == nil {
        request = NewRevertDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RevertDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RevertDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewRevertDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewRotateDatabaseCredentialRequest() (request *RotateDatabaseCredentialRequest) {
    request = &RotateDatabaseCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RotateDatabaseCredential")
    
    
    return
}

func NewRotateDatabaseCredentialResponse() (response *RotateDatabaseCredentialResponse) {
    response = &RotateDatabaseCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RotateDatabaseCredential
// 更新密钥信息 PUBLISHABLE_KEY ，SECRET_KEY，更新后旧密钥立即失效。项目需要重新部署才能更新到新的密钥，过程中访问会中断。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RotateDatabaseCredential(request *RotateDatabaseCredentialRequest) (response *RotateDatabaseCredentialResponse, err error) {
    return c.RotateDatabaseCredentialWithContext(context.Background(), request)
}

// RotateDatabaseCredential
// 更新密钥信息 PUBLISHABLE_KEY ，SECRET_KEY，更新后旧密钥立即失效。项目需要重新部署才能更新到新的密钥，过程中访问会中断。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RotateDatabaseCredentialWithContext(ctx context.Context, request *RotateDatabaseCredentialRequest) (response *RotateDatabaseCredentialResponse, err error) {
    if request == nil {
        request = NewRotateDatabaseCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RotateDatabaseCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RotateDatabaseCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewRotateDatabaseCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindDatabaseRequest() (request *UnbindDatabaseRequest) {
    request = &UnbindDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "UnbindDatabase")
    
    
    return
}

func NewUnbindDatabaseResponse() (response *UnbindDatabaseResponse) {
    response = &UnbindDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindDatabase
// 删除一条数据库和项目的绑定。不删库、不删项目。没有这条绑定返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) UnbindDatabase(request *UnbindDatabaseRequest) (response *UnbindDatabaseResponse, err error) {
    return c.UnbindDatabaseWithContext(context.Background(), request)
}

// UnbindDatabase
// 删除一条数据库和项目的绑定。不删库、不删项目。没有这条绑定返回 ResourceNotFound。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) UnbindDatabaseWithContext(ctx context.Context, request *UnbindDatabaseRequest) (response *UnbindDatabaseResponse, err error) {
    if request == nil {
        request = NewUnbindDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "UnbindDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindKVNamespaceFromProjectRequest() (request *UnbindKVNamespaceFromProjectRequest) {
    request = &UnbindKVNamespaceFromProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "UnbindKVNamespaceFromProject")
    
    
    return
}

func NewUnbindKVNamespaceFromProjectResponse() (response *UnbindKVNamespaceFromProjectResponse) {
    response = &UnbindKVNamespaceFromProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindKVNamespaceFromProject
// 解除指定站点内新 KV 命名空间与项目的绑定。两者均仍有效时，即使绑定已不存在，重复解绑也成功；项目校验可能返回 ResourceNotFound。解绑只修改管理面配置，不会实时撤销已部署版本的访问权；原部署需重新部署或刷新相关配置后才生效。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UnbindKVNamespaceFromProject(request *UnbindKVNamespaceFromProjectRequest) (response *UnbindKVNamespaceFromProjectResponse, err error) {
    return c.UnbindKVNamespaceFromProjectWithContext(context.Background(), request)
}

// UnbindKVNamespaceFromProject
// 解除指定站点内新 KV 命名空间与项目的绑定。两者均仍有效时，即使绑定已不存在，重复解绑也成功；项目校验可能返回 ResourceNotFound。解绑只修改管理面配置，不会实时撤销已部署版本的访问权；原部署需重新部署或刷新相关配置后才生效。成功时无业务返回字段。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UnbindKVNamespaceFromProjectWithContext(ctx context.Context, request *UnbindKVNamespaceFromProjectRequest) (response *UnbindKVNamespaceFromProjectResponse, err error) {
    if request == nil {
        request = NewUnbindKVNamespaceFromProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "UnbindKVNamespaceFromProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindKVNamespaceFromProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindKVNamespaceFromProjectResponse()
    err = c.Send(request, response)
    return
}
