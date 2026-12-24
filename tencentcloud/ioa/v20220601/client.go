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

package v20220601

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2022-06-01"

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


func NewBindBusinessResourceConnectorGroupRequest() (request *BindBusinessResourceConnectorGroupRequest) {
    request = &BindBusinessResourceConnectorGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "BindBusinessResourceConnectorGroup")
    
    
    return
}

func NewBindBusinessResourceConnectorGroupResponse() (response *BindBusinessResourceConnectorGroupResponse) {
    response = &BindBusinessResourceConnectorGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindBusinessResourceConnectorGroup
// saas版本，创建/修改业务资源后，调用绑定连接器接口，私有化调用path为：capi/GatewayResource/BindBusinessResourceConnectorGroup
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_SERVICETYPEERROR = "InternalError.ServiceTypeError"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  RESOURCENOTFOUND_NOTCONNECTORGROUPINFO = "ResourceNotFound.NotConnectorGroupInfo"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) BindBusinessResourceConnectorGroup(request *BindBusinessResourceConnectorGroupRequest) (response *BindBusinessResourceConnectorGroupResponse, err error) {
    return c.BindBusinessResourceConnectorGroupWithContext(context.Background(), request)
}

// BindBusinessResourceConnectorGroup
// saas版本，创建/修改业务资源后，调用绑定连接器接口，私有化调用path为：capi/GatewayResource/BindBusinessResourceConnectorGroup
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_SERVICETYPEERROR = "InternalError.ServiceTypeError"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  RESOURCENOTFOUND_NOTCONNECTORGROUPINFO = "ResourceNotFound.NotConnectorGroupInfo"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) BindBusinessResourceConnectorGroupWithContext(ctx context.Context, request *BindBusinessResourceConnectorGroupRequest) (response *BindBusinessResourceConnectorGroupResponse, err error) {
    if request == nil {
        request = NewBindBusinessResourceConnectorGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "BindBusinessResourceConnectorGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindBusinessResourceConnectorGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindBusinessResourceConnectorGroupResponse()
    err = c.Send(request, response)
    return
}

func NewBindVirtualAccountsRequest() (request *BindVirtualAccountsRequest) {
    request = &BindVirtualAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "BindVirtualAccounts")
    
    
    return
}

func NewBindVirtualAccountsResponse() (response *BindVirtualAccountsResponse) {
    response = &BindVirtualAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindVirtualAccounts
// 关联账户到虚拟组上，支持批量，私有化调用path为：capi/Assets/BindVirtualAccount，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) BindVirtualAccounts(request *BindVirtualAccountsRequest) (response *BindVirtualAccountsResponse, err error) {
    return c.BindVirtualAccountsWithContext(context.Background(), request)
}

// BindVirtualAccounts
// 关联账户到虚拟组上，支持批量，私有化调用path为：capi/Assets/BindVirtualAccount，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) BindVirtualAccountsWithContext(ctx context.Context, request *BindVirtualAccountsRequest) (response *BindVirtualAccountsResponse, err error) {
    if request == nil {
        request = NewBindVirtualAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "BindVirtualAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindVirtualAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindVirtualAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateBusinessResourceRequest() (request *CreateBusinessResourceRequest) {
    request = &CreateBusinessResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateBusinessResource")
    
    
    return
}

func NewCreateBusinessResourceResponse() (response *CreateBusinessResourceResponse) {
    response = &CreateBusinessResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateBusinessResource
// 创建业务资源，会对一些必填参数进行校验和参数合法性校验，创建业务资源时，先调用下校验相同业务资源接口，看资源是不是有冲突。创建时也会做校验，但没有返回对应的异常信息
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_NOTZEROTRUSTGATEWAY = "InternalError.NotZeroTrustGateway"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_DUPLICATERESOURCESNAME = "InvalidParameter.DuplicateResourcesName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_RESOURCEACCESSMETHOD = "InvalidParameter.ResourceAccessMethod"
//  INVALIDPARAMETER_RESOURCEDOMAINERR = "InvalidParameter.ResourceDomainErr"
//  INVALIDPARAMETER_RESOURCEIPERROR = "InvalidParameter.ResourceIPError"
//  INVALIDPARAMETER_RESOURCEIPSEGMENTERR = "InvalidParameter.ResourceIPSegmentErr"
//  INVALIDPARAMETER_RESOURCELEVELSPARAMETER = "InvalidParameter.ResourceLevelsParameter"
//  INVALIDPARAMETER_RESOURCEPORTERR = "InvalidParameter.ResourcePortErr"
//  INVALIDPARAMETER_RESOURCEPROTOCOLTYPEERR = "InvalidParameter.ResourceProtocolTypeErr"
//  INVALIDPARAMETER_RESOURCETYPEPARAMETER = "InvalidParameter.ResourceTypeParameter"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
func (c *Client) CreateBusinessResource(request *CreateBusinessResourceRequest) (response *CreateBusinessResourceResponse, err error) {
    return c.CreateBusinessResourceWithContext(context.Background(), request)
}

// CreateBusinessResource
// 创建业务资源，会对一些必填参数进行校验和参数合法性校验，创建业务资源时，先调用下校验相同业务资源接口，看资源是不是有冲突。创建时也会做校验，但没有返回对应的异常信息
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_NOTZEROTRUSTGATEWAY = "InternalError.NotZeroTrustGateway"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_DUPLICATERESOURCESNAME = "InvalidParameter.DuplicateResourcesName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_RESOURCEACCESSMETHOD = "InvalidParameter.ResourceAccessMethod"
//  INVALIDPARAMETER_RESOURCEDOMAINERR = "InvalidParameter.ResourceDomainErr"
//  INVALIDPARAMETER_RESOURCEIPERROR = "InvalidParameter.ResourceIPError"
//  INVALIDPARAMETER_RESOURCEIPSEGMENTERR = "InvalidParameter.ResourceIPSegmentErr"
//  INVALIDPARAMETER_RESOURCELEVELSPARAMETER = "InvalidParameter.ResourceLevelsParameter"
//  INVALIDPARAMETER_RESOURCEPORTERR = "InvalidParameter.ResourcePortErr"
//  INVALIDPARAMETER_RESOURCEPROTOCOLTYPEERR = "InvalidParameter.ResourceProtocolTypeErr"
//  INVALIDPARAMETER_RESOURCETYPEPARAMETER = "InvalidParameter.ResourceTypeParameter"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
func (c *Client) CreateBusinessResourceWithContext(ctx context.Context, request *CreateBusinessResourceRequest) (response *CreateBusinessResourceResponse, err error) {
    if request == nil {
        request = NewCreateBusinessResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateBusinessResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateBusinessResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateBusinessResourceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCompanyDirectoryConfigRequest() (request *CreateCompanyDirectoryConfigRequest) {
    request = &CreateCompanyDirectoryConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateCompanyDirectoryConfig")
    
    
    return
}

func NewCreateCompanyDirectoryConfigResponse() (response *CreateCompanyDirectoryConfigResponse) {
    response = &CreateCompanyDirectoryConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCompanyDirectoryConfig
// 创建企业目录配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_UNEXPECTEDERROR = "FailedOperation.UnexpectedError"
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_DATABASEWRITEFAILED = "InternalError.DatabaseWriteFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
//  LIMITEXCEEDED_COMPANYDIRECTORYMAXLIMIT = "LimitExceeded.CompanyDirectoryMaxLimit"
//  OPERATIONDENIED_NOADMINISTRATORPRIVILEGE = "OperationDenied.NoAdministratorPrivilege"
func (c *Client) CreateCompanyDirectoryConfig(request *CreateCompanyDirectoryConfigRequest) (response *CreateCompanyDirectoryConfigResponse, err error) {
    return c.CreateCompanyDirectoryConfigWithContext(context.Background(), request)
}

// CreateCompanyDirectoryConfig
// 创建企业目录配置
//
// 可能返回的错误码:
//  FAILEDOPERATION_UNEXPECTEDERROR = "FailedOperation.UnexpectedError"
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_DATABASEWRITEFAILED = "InternalError.DatabaseWriteFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
//  LIMITEXCEEDED_COMPANYDIRECTORYMAXLIMIT = "LimitExceeded.CompanyDirectoryMaxLimit"
//  OPERATIONDENIED_NOADMINISTRATORPRIVILEGE = "OperationDenied.NoAdministratorPrivilege"
func (c *Client) CreateCompanyDirectoryConfigWithContext(ctx context.Context, request *CreateCompanyDirectoryConfigRequest) (response *CreateCompanyDirectoryConfigResponse, err error) {
    if request == nil {
        request = NewCreateCompanyDirectoryConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateCompanyDirectoryConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCompanyDirectoryConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCompanyDirectoryConfigResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDLPFileDetectTaskRequest() (request *CreateDLPFileDetectTaskRequest) {
    request = &CreateDLPFileDetectTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateDLPFileDetectTask")
    
    
    return
}

func NewCreateDLPFileDetectTaskResponse() (response *CreateDLPFileDetectTaskResponse) {
    response = &CreateDLPFileDetectTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDLPFileDetectTask
// 创建文件鉴定任务，私有化调用path为：capi/DlpOpenApi/CreateDLPFileDetectTask
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_IDENTICALNAME = "InvalidParameter.IdenticalName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) CreateDLPFileDetectTask(request *CreateDLPFileDetectTaskRequest) (response *CreateDLPFileDetectTaskResponse, err error) {
    return c.CreateDLPFileDetectTaskWithContext(context.Background(), request)
}

// CreateDLPFileDetectTask
// 创建文件鉴定任务，私有化调用path为：capi/DlpOpenApi/CreateDLPFileDetectTask
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_IDENTICALNAME = "InvalidParameter.IdenticalName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) CreateDLPFileDetectTaskWithContext(ctx context.Context, request *CreateDLPFileDetectTaskRequest) (response *CreateDLPFileDetectTaskResponse, err error) {
    if request == nil {
        request = NewCreateDLPFileDetectTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateDLPFileDetectTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDLPFileDetectTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDLPFileDetectTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDLPFileDetectionTaskRequest() (request *CreateDLPFileDetectionTaskRequest) {
    request = &CreateDLPFileDetectionTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateDLPFileDetectionTask")
    
    
    return
}

func NewCreateDLPFileDetectionTaskResponse() (response *CreateDLPFileDetectionTaskResponse) {
    response = &CreateDLPFileDetectionTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDLPFileDetectionTask
// 提交送检任务
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreateDLPFileDetectionTask(request *CreateDLPFileDetectionTaskRequest) (response *CreateDLPFileDetectionTaskResponse, err error) {
    return c.CreateDLPFileDetectionTaskWithContext(context.Background(), request)
}

// CreateDLPFileDetectionTask
// 提交送检任务
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreateDLPFileDetectionTaskWithContext(ctx context.Context, request *CreateDLPFileDetectionTaskRequest) (response *CreateDLPFileDetectionTaskResponse, err error) {
    if request == nil {
        request = NewCreateDLPFileDetectionTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateDLPFileDetectionTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDLPFileDetectionTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDLPFileDetectionTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDeviceTaskRequest() (request *CreateDeviceTaskRequest) {
    request = &CreateDeviceTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateDeviceTask")
    
    
    return
}

func NewCreateDeviceTaskResponse() (response *CreateDeviceTaskResponse) {
    response = &CreateDeviceTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDeviceTask
// 创建获取终端进程网络服务信息任务，私有化调用path为：capi/Assets/Device/DescribeDeviceInfo
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  FAILEDOPERATION_RPCSERVICECALLFAILED = "FailedOperation.RPCServiceCallFailed"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreateDeviceTask(request *CreateDeviceTaskRequest) (response *CreateDeviceTaskResponse, err error) {
    return c.CreateDeviceTaskWithContext(context.Background(), request)
}

// CreateDeviceTask
// 创建获取终端进程网络服务信息任务，私有化调用path为：capi/Assets/Device/DescribeDeviceInfo
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  FAILEDOPERATION_RPCSERVICECALLFAILED = "FailedOperation.RPCServiceCallFailed"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreateDeviceTaskWithContext(ctx context.Context, request *CreateDeviceTaskRequest) (response *CreateDeviceTaskResponse, err error) {
    if request == nil {
        request = NewCreateDeviceTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateDeviceTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDeviceTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDeviceTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDeviceVirtualGroupRequest() (request *CreateDeviceVirtualGroupRequest) {
    request = &CreateDeviceVirtualGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateDeviceVirtualGroup")
    
    
    return
}

func NewCreateDeviceVirtualGroupResponse() (response *CreateDeviceVirtualGroupResponse) {
    response = &CreateDeviceVirtualGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDeviceVirtualGroup
// 创建终端自定义分组，私有化调用path为：/capi/Assets/Device/CreateDeviceVirtualGroup
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_AUTORULEPARAMETERERROR = "InvalidParameter.AutoRuleParameterError"
//  INVALIDPARAMETER_DUPLICATEDEVICEVIRTUALGROUPNAME = "InvalidParameter.DuplicateDeviceVirtualGroupName"
//  INVALIDPARAMETER_DUPLICATEIDINBLACKWHITELIST = "InvalidParameter.DuplicateIdInBlackWhiteList"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) CreateDeviceVirtualGroup(request *CreateDeviceVirtualGroupRequest) (response *CreateDeviceVirtualGroupResponse, err error) {
    return c.CreateDeviceVirtualGroupWithContext(context.Background(), request)
}

// CreateDeviceVirtualGroup
// 创建终端自定义分组，私有化调用path为：/capi/Assets/Device/CreateDeviceVirtualGroup
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_AUTORULEPARAMETERERROR = "InvalidParameter.AutoRuleParameterError"
//  INVALIDPARAMETER_DUPLICATEDEVICEVIRTUALGROUPNAME = "InvalidParameter.DuplicateDeviceVirtualGroupName"
//  INVALIDPARAMETER_DUPLICATEIDINBLACKWHITELIST = "InvalidParameter.DuplicateIdInBlackWhiteList"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) CreateDeviceVirtualGroupWithContext(ctx context.Context, request *CreateDeviceVirtualGroupRequest) (response *CreateDeviceVirtualGroupResponse, err error) {
    if request == nil {
        request = NewCreateDeviceVirtualGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateDeviceVirtualGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDeviceVirtualGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDeviceVirtualGroupResponse()
    err = c.Send(request, response)
    return
}

func NewCreateINacNetDevRequest() (request *CreateINacNetDevRequest) {
    request = &CreateINacNetDevRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreateINacNetDev")
    
    
    return
}

func NewCreateINacNetDevResponse() (response *CreateINacNetDevResponse) {
    response = &CreateINacNetDevResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateINacNetDev
// 创建网络设备
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INACNETDEVIPORMACEXISTS = "InvalidParameter.INacNetDevIpOrMacExists"
//  INVALIDPARAMETER_MISSINGADDRESSIP = "InvalidParameter.MissingAddressIP"
//  INVALIDPARAMETER_MISSINGNETWORKDEVICENAME = "InvalidParameter.MissingNetworkDeviceName"
//  INVALIDPARAMETER_MISSINGUSETYPE = "InvalidParameter.MissingUseType"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) CreateINacNetDev(request *CreateINacNetDevRequest) (response *CreateINacNetDevResponse, err error) {
    return c.CreateINacNetDevWithContext(context.Background(), request)
}

// CreateINacNetDev
// 创建网络设备
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INACNETDEVIPORMACEXISTS = "InvalidParameter.INacNetDevIpOrMacExists"
//  INVALIDPARAMETER_MISSINGADDRESSIP = "InvalidParameter.MissingAddressIP"
//  INVALIDPARAMETER_MISSINGNETWORKDEVICENAME = "InvalidParameter.MissingNetworkDeviceName"
//  INVALIDPARAMETER_MISSINGUSETYPE = "InvalidParameter.MissingUseType"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) CreateINacNetDevWithContext(ctx context.Context, request *CreateINacNetDevRequest) (response *CreateINacNetDevResponse, err error) {
    if request == nil {
        request = NewCreateINacNetDevRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreateINacNetDev")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateINacNetDev require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateINacNetDevResponse()
    err = c.Send(request, response)
    return
}

func NewCreatePrivilegeCodeRequest() (request *CreatePrivilegeCodeRequest) {
    request = &CreatePrivilegeCodeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "CreatePrivilegeCode")
    
    
    return
}

func NewCreatePrivilegeCodeResponse() (response *CreatePrivilegeCodeResponse) {
    response = &CreatePrivilegeCodeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreatePrivilegeCode
// 生成特权码，私有化调用path为：capi/Assets/Device/CreatePrivilegeCode，生成的特权码、卸载码，仅对该设备当天有效
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreatePrivilegeCode(request *CreatePrivilegeCodeRequest) (response *CreatePrivilegeCodeResponse, err error) {
    return c.CreatePrivilegeCodeWithContext(context.Background(), request)
}

// CreatePrivilegeCode
// 生成特权码，私有化调用path为：capi/Assets/Device/CreatePrivilegeCode，生成的特权码、卸载码，仅对该设备当天有效
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) CreatePrivilegeCodeWithContext(ctx context.Context, request *CreatePrivilegeCodeRequest) (response *CreatePrivilegeCodeResponse, err error) {
    if request == nil {
        request = NewCreatePrivilegeCodeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "CreatePrivilegeCode")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreatePrivilegeCode require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreatePrivilegeCodeResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAccountGroupRequest() (request *DeleteAccountGroupRequest) {
    request = &DeleteAccountGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteAccountGroup")
    
    
    return
}

func NewDeleteAccountGroupResponse() (response *DeleteAccountGroupResponse) {
    response = &DeleteAccountGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAccountGroup
// 管理员在目录管理页面删除一个分组，私有化调用path为：capi/Assets/DeleteAccountGroup
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_CROSSEPARENTACCOUNTGROUP = "InvalidParameter.CrosseParentAccountGroup"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPID = "InvalidParameter.InvalidAccountGroupId"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPNAME = "InvalidParameter.InvalidAccountGroupName"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPTYPE = "InvalidParameter.InvalidAccountGroupType"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPINVALID = "InvalidParameter.ParentAccountGroupInvalid"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPISROOT = "InvalidParameter.ParentAccountGroupIsRoot"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPMAXLEVEL = "InvalidParameter.ParentAccountGroupMaxLevel"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPRECURSIVE = "InvalidParameter.ParentAccountGroupRecursive"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  OPERATIONDENIED_DIRECTORYDELETENOTALLOWED = "OperationDenied.DirectoryDeleteNotAllowed"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteAccountGroup(request *DeleteAccountGroupRequest) (response *DeleteAccountGroupResponse, err error) {
    return c.DeleteAccountGroupWithContext(context.Background(), request)
}

// DeleteAccountGroup
// 管理员在目录管理页面删除一个分组，私有化调用path为：capi/Assets/DeleteAccountGroup
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_CROSSEPARENTACCOUNTGROUP = "InvalidParameter.CrosseParentAccountGroup"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPID = "InvalidParameter.InvalidAccountGroupId"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPNAME = "InvalidParameter.InvalidAccountGroupName"
//  INVALIDPARAMETER_INVALIDACCOUNTGROUPTYPE = "InvalidParameter.InvalidAccountGroupType"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPINVALID = "InvalidParameter.ParentAccountGroupInvalid"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPISROOT = "InvalidParameter.ParentAccountGroupIsRoot"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPMAXLEVEL = "InvalidParameter.ParentAccountGroupMaxLevel"
//  INVALIDPARAMETER_PARENTACCOUNTGROUPRECURSIVE = "InvalidParameter.ParentAccountGroupRecursive"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  OPERATIONDENIED_DIRECTORYDELETENOTALLOWED = "OperationDenied.DirectoryDeleteNotAllowed"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteAccountGroupWithContext(ctx context.Context, request *DeleteAccountGroupRequest) (response *DeleteAccountGroupResponse, err error) {
    if request == nil {
        request = NewDeleteAccountGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteAccountGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAccountGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAccountGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAccountGroupResourcesRequest() (request *DeleteAccountGroupResourcesRequest) {
    request = &DeleteAccountGroupResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteAccountGroupResources")
    
    
    return
}

func NewDeleteAccountGroupResourcesResponse() (response *DeleteAccountGroupResourcesResponse) {
    response = &DeleteAccountGroupResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAccountGroupResources
// 删除账户组资源授权，私有化调用path为：capi/NGN/DeleteAccountGroupResources
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DeleteAccountGroupResources(request *DeleteAccountGroupResourcesRequest) (response *DeleteAccountGroupResourcesResponse, err error) {
    return c.DeleteAccountGroupResourcesWithContext(context.Background(), request)
}

// DeleteAccountGroupResources
// 删除账户组资源授权，私有化调用path为：capi/NGN/DeleteAccountGroupResources
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DeleteAccountGroupResourcesWithContext(ctx context.Context, request *DeleteAccountGroupResourcesRequest) (response *DeleteAccountGroupResourcesResponse, err error) {
    if request == nil {
        request = NewDeleteAccountGroupResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteAccountGroupResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAccountGroupResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAccountGroupResourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteBusinessResourceRequest() (request *DeleteBusinessResourceRequest) {
    request = &DeleteBusinessResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteBusinessResource")
    
    
    return
}

func NewDeleteBusinessResourceResponse() (response *DeleteBusinessResourceResponse) {
    response = &DeleteBusinessResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteBusinessResource
// 删除对应的业务资源，会进行权限校验,私有化调用path为：capi/GatewayResource/DeleteBusinessResource
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DeleteBusinessResource(request *DeleteBusinessResourceRequest) (response *DeleteBusinessResourceResponse, err error) {
    return c.DeleteBusinessResourceWithContext(context.Background(), request)
}

// DeleteBusinessResource
// 删除对应的业务资源，会进行权限校验,私有化调用path为：capi/GatewayResource/DeleteBusinessResource
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DeleteBusinessResourceWithContext(ctx context.Context, request *DeleteBusinessResourceRequest) (response *DeleteBusinessResourceResponse, err error) {
    if request == nil {
        request = NewDeleteBusinessResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteBusinessResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteBusinessResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteBusinessResourceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDeliveryServerRequest() (request *DeleteDeliveryServerRequest) {
    request = &DeleteDeliveryServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteDeliveryServer")
    
    
    return
}

func NewDeleteDeliveryServerResponse() (response *DeleteDeliveryServerResponse) {
    response = &DeleteDeliveryServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDeliveryServer
// 删除转发服务器，私有化调用path为：capi/LogCenter/DeliveryLog/DeleteDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteDeliveryServer(request *DeleteDeliveryServerRequest) (response *DeleteDeliveryServerResponse, err error) {
    return c.DeleteDeliveryServerWithContext(context.Background(), request)
}

// DeleteDeliveryServer
// 删除转发服务器，私有化调用path为：capi/LogCenter/DeliveryLog/DeleteDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteDeliveryServerWithContext(ctx context.Context, request *DeleteDeliveryServerRequest) (response *DeleteDeliveryServerResponse, err error) {
    if request == nil {
        request = NewDeleteDeliveryServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteDeliveryServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDeliveryServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDeliveryServerResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDeliveryStrategyRequest() (request *DeleteDeliveryStrategyRequest) {
    request = &DeleteDeliveryStrategyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteDeliveryStrategy")
    
    
    return
}

func NewDeleteDeliveryStrategyResponse() (response *DeleteDeliveryStrategyResponse) {
    response = &DeleteDeliveryStrategyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDeliveryStrategy
// 删除转发策略，私有化调用path为：capi/LogCenter/DeliveryLog/DeleteDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteDeliveryStrategy(request *DeleteDeliveryStrategyRequest) (response *DeleteDeliveryStrategyResponse, err error) {
    return c.DeleteDeliveryStrategyWithContext(context.Background(), request)
}

// DeleteDeliveryStrategy
// 删除转发策略，私有化调用path为：capi/LogCenter/DeliveryLog/DeleteDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DeleteDeliveryStrategyWithContext(ctx context.Context, request *DeleteDeliveryStrategyRequest) (response *DeleteDeliveryStrategyResponse, err error) {
    if request == nil {
        request = NewDeleteDeliveryStrategyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteDeliveryStrategy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDeliveryStrategy require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDeliveryStrategyResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDeviceVirtualGroupRequest() (request *DeleteDeviceVirtualGroupRequest) {
    request = &DeleteDeviceVirtualGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteDeviceVirtualGroup")
    
    
    return
}

func NewDeleteDeviceVirtualGroupResponse() (response *DeleteDeviceVirtualGroupResponse) {
    response = &DeleteDeviceVirtualGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDeviceVirtualGroup
// 删除终端自定义分组，私有化调用path为：/capi/Assets/Device/DeleteDeviceVirtualGroup
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DeleteDeviceVirtualGroup(request *DeleteDeviceVirtualGroupRequest) (response *DeleteDeviceVirtualGroupResponse, err error) {
    return c.DeleteDeviceVirtualGroupWithContext(context.Background(), request)
}

// DeleteDeviceVirtualGroup
// 删除终端自定义分组，私有化调用path为：/capi/Assets/Device/DeleteDeviceVirtualGroup
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DeleteDeviceVirtualGroupWithContext(ctx context.Context, request *DeleteDeviceVirtualGroupRequest) (response *DeleteDeviceVirtualGroupResponse, err error) {
    if request == nil {
        request = NewDeleteDeviceVirtualGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteDeviceVirtualGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDeviceVirtualGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDeviceVirtualGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteINacNetDevRequest() (request *DeleteINacNetDevRequest) {
    request = &DeleteINacNetDevRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DeleteINacNetDev")
    
    
    return
}

func NewDeleteINacNetDevResponse() (response *DeleteINacNetDevResponse) {
    response = &DeleteINacNetDevResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteINacNetDev
// 删除网络设备
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DeleteINacNetDev(request *DeleteINacNetDevRequest) (response *DeleteINacNetDevResponse, err error) {
    return c.DeleteINacNetDevWithContext(context.Background(), request)
}

// DeleteINacNetDev
// 删除网络设备
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DeleteINacNetDevWithContext(ctx context.Context, request *DeleteINacNetDevRequest) (response *DeleteINacNetDevResponse, err error) {
    if request == nil {
        request = NewDeleteINacNetDevRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DeleteINacNetDev")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteINacNetDev require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteINacNetDevResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAccountGroupsRequest() (request *DescribeAccountGroupsRequest) {
    request = &DescribeAccountGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeAccountGroups")
    
    
    return
}

func NewDescribeAccountGroupsResponse() (response *DescribeAccountGroupsResponse) {
    response = &DescribeAccountGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAccountGroups
// 以分页的方式查询账号分组列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_GATEWAY = "RequestLimitExceeded.Gateway"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  RESOURCEUNAVAILABLE_LICENSEINVALID = "ResourceUnavailable.LicenseInvalid"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeAccountGroups(request *DescribeAccountGroupsRequest) (response *DescribeAccountGroupsResponse, err error) {
    return c.DescribeAccountGroupsWithContext(context.Background(), request)
}

// DescribeAccountGroups
// 以分页的方式查询账号分组列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_GATEWAY = "RequestLimitExceeded.Gateway"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  RESOURCEUNAVAILABLE_LICENSEINVALID = "ResourceUnavailable.LicenseInvalid"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeAccountGroupsWithContext(ctx context.Context, request *DescribeAccountGroupsRequest) (response *DescribeAccountGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeAccountGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeAccountGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAccountGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAccountGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAccountVirtualGroupsRequest() (request *DescribeAccountVirtualGroupsRequest) {
    request = &DescribeAccountVirtualGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeAccountVirtualGroups")
    
    
    return
}

func NewDescribeAccountVirtualGroupsResponse() (response *DescribeAccountVirtualGroupsResponse) {
    response = &DescribeAccountVirtualGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAccountVirtualGroups
// 列表账户虚拟组，支持分页，名称搜索，私有化调用path为：capi/Assets/DescribeAccountVirtualGroups，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeAccountVirtualGroups(request *DescribeAccountVirtualGroupsRequest) (response *DescribeAccountVirtualGroupsResponse, err error) {
    return c.DescribeAccountVirtualGroupsWithContext(context.Background(), request)
}

// DescribeAccountVirtualGroups
// 列表账户虚拟组，支持分页，名称搜索，私有化调用path为：capi/Assets/DescribeAccountVirtualGroups，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeAccountVirtualGroupsWithContext(ctx context.Context, request *DescribeAccountVirtualGroupsRequest) (response *DescribeAccountVirtualGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeAccountVirtualGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeAccountVirtualGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAccountVirtualGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAccountVirtualGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggrSoftCategorySoftListRequest() (request *DescribeAggrSoftCategorySoftListRequest) {
    request = &DescribeAggrSoftCategorySoftListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeAggrSoftCategorySoftList")
    
    
    return
}

func NewDescribeAggrSoftCategorySoftListResponse() (response *DescribeAggrSoftCategorySoftListResponse) {
    response = &DescribeAggrSoftCategorySoftListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggrSoftCategorySoftList
// 聚合的分类软件列表
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftCategorySoftList(request *DescribeAggrSoftCategorySoftListRequest) (response *DescribeAggrSoftCategorySoftListResponse, err error) {
    return c.DescribeAggrSoftCategorySoftListWithContext(context.Background(), request)
}

// DescribeAggrSoftCategorySoftList
// 聚合的分类软件列表
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftCategorySoftListWithContext(ctx context.Context, request *DescribeAggrSoftCategorySoftListRequest) (response *DescribeAggrSoftCategorySoftListResponse, err error) {
    if request == nil {
        request = NewDescribeAggrSoftCategorySoftListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeAggrSoftCategorySoftList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggrSoftCategorySoftList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggrSoftCategorySoftListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggrSoftDetailRequest() (request *DescribeAggrSoftDetailRequest) {
    request = &DescribeAggrSoftDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeAggrSoftDetail")
    
    
    return
}

func NewDescribeAggrSoftDetailResponse() (response *DescribeAggrSoftDetailResponse) {
    response = &DescribeAggrSoftDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggrSoftDetail
// 聚合的软件详情
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftDetail(request *DescribeAggrSoftDetailRequest) (response *DescribeAggrSoftDetailResponse, err error) {
    return c.DescribeAggrSoftDetailWithContext(context.Background(), request)
}

// DescribeAggrSoftDetail
// 聚合的软件详情
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftDetailWithContext(ctx context.Context, request *DescribeAggrSoftDetailRequest) (response *DescribeAggrSoftDetailResponse, err error) {
    if request == nil {
        request = NewDescribeAggrSoftDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeAggrSoftDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggrSoftDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggrSoftDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAggrSoftDeviceListRequest() (request *DescribeAggrSoftDeviceListRequest) {
    request = &DescribeAggrSoftDeviceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeAggrSoftDeviceList")
    
    
    return
}

func NewDescribeAggrSoftDeviceListResponse() (response *DescribeAggrSoftDeviceListResponse) {
    response = &DescribeAggrSoftDeviceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAggrSoftDeviceList
// 聚合软件的已安装终端列表
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftDeviceList(request *DescribeAggrSoftDeviceListRequest) (response *DescribeAggrSoftDeviceListResponse, err error) {
    return c.DescribeAggrSoftDeviceListWithContext(context.Background(), request)
}

// DescribeAggrSoftDeviceList
// 聚合软件的已安装终端列表
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeAggrSoftDeviceListWithContext(ctx context.Context, request *DescribeAggrSoftDeviceListRequest) (response *DescribeAggrSoftDeviceListResponse, err error) {
    if request == nil {
        request = NewDescribeAggrSoftDeviceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeAggrSoftDeviceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAggrSoftDeviceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAggrSoftDeviceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBusinessResourcesRequest() (request *DescribeBusinessResourcesRequest) {
    request = &DescribeBusinessResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeBusinessResources")
    
    
    return
}

func NewDescribeBusinessResourcesResponse() (response *DescribeBusinessResourcesResponse) {
    response = &DescribeBusinessResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBusinessResources
// 获取业务资源列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeBusinessResources(request *DescribeBusinessResourcesRequest) (response *DescribeBusinessResourcesResponse, err error) {
    return c.DescribeBusinessResourcesWithContext(context.Background(), request)
}

// DescribeBusinessResources
// 获取业务资源列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeBusinessResourcesWithContext(ctx context.Context, request *DescribeBusinessResourcesRequest) (response *DescribeBusinessResourcesResponse, err error) {
    if request == nil {
        request = NewDescribeBusinessResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeBusinessResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBusinessResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBusinessResourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCompanyDirectoryConfigRequest() (request *DescribeCompanyDirectoryConfigRequest) {
    request = &DescribeCompanyDirectoryConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeCompanyDirectoryConfig")
    
    
    return
}

func NewDescribeCompanyDirectoryConfigResponse() (response *DescribeCompanyDirectoryConfigResponse) {
    response = &DescribeCompanyDirectoryConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCompanyDirectoryConfig
// 获取企业目录配置
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeCompanyDirectoryConfig(request *DescribeCompanyDirectoryConfigRequest) (response *DescribeCompanyDirectoryConfigResponse, err error) {
    return c.DescribeCompanyDirectoryConfigWithContext(context.Background(), request)
}

// DescribeCompanyDirectoryConfig
// 获取企业目录配置
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeCompanyDirectoryConfigWithContext(ctx context.Context, request *DescribeCompanyDirectoryConfigRequest) (response *DescribeCompanyDirectoryConfigResponse, err error) {
    if request == nil {
        request = NewDescribeCompanyDirectoryConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeCompanyDirectoryConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCompanyDirectoryConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCompanyDirectoryConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDLPEdgeNodeGroupsRequest() (request *DescribeDLPEdgeNodeGroupsRequest) {
    request = &DescribeDLPEdgeNodeGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDLPEdgeNodeGroups")
    
    
    return
}

func NewDescribeDLPEdgeNodeGroupsResponse() (response *DescribeDLPEdgeNodeGroupsResponse) {
    response = &DescribeDLPEdgeNodeGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDLPEdgeNodeGroups
// 查询边缘节点分组，私有化调用path为：capi/Connectors/DescribeDLPEdgeNodeGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DescribeDLPEdgeNodeGroups(request *DescribeDLPEdgeNodeGroupsRequest) (response *DescribeDLPEdgeNodeGroupsResponse, err error) {
    return c.DescribeDLPEdgeNodeGroupsWithContext(context.Background(), request)
}

// DescribeDLPEdgeNodeGroups
// 查询边缘节点分组，私有化调用path为：capi/Connectors/DescribeDLPEdgeNodeGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DescribeDLPEdgeNodeGroupsWithContext(ctx context.Context, request *DescribeDLPEdgeNodeGroupsRequest) (response *DescribeDLPEdgeNodeGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeDLPEdgeNodeGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDLPEdgeNodeGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDLPEdgeNodeGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDLPEdgeNodeGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDLPEdgeNodesRequest() (request *DescribeDLPEdgeNodesRequest) {
    request = &DescribeDLPEdgeNodesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDLPEdgeNodes")
    
    
    return
}

func NewDescribeDLPEdgeNodesResponse() (response *DescribeDLPEdgeNodesResponse) {
    response = &DescribeDLPEdgeNodesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDLPEdgeNodes
// 查询边缘节点列表，私有化调用path为：capi/DlpOpenApi/DescribeDLPEdgeNodes
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DescribeDLPEdgeNodes(request *DescribeDLPEdgeNodesRequest) (response *DescribeDLPEdgeNodesResponse, err error) {
    return c.DescribeDLPEdgeNodesWithContext(context.Background(), request)
}

// DescribeDLPEdgeNodes
// 查询边缘节点列表，私有化调用path为：capi/DlpOpenApi/DescribeDLPEdgeNodes
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) DescribeDLPEdgeNodesWithContext(ctx context.Context, request *DescribeDLPEdgeNodesRequest) (response *DescribeDLPEdgeNodesResponse, err error) {
    if request == nil {
        request = NewDescribeDLPEdgeNodesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDLPEdgeNodes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDLPEdgeNodes require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDLPEdgeNodesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDLPFileDetectResultRequest() (request *DescribeDLPFileDetectResultRequest) {
    request = &DescribeDLPFileDetectResultRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDLPFileDetectResult")
    
    
    return
}

func NewDescribeDLPFileDetectResultResponse() (response *DescribeDLPFileDetectResultResponse) {
    response = &DescribeDLPFileDetectResultResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDLPFileDetectResult
// webservice查询文件检测结果
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDLPFileDetectResult(request *DescribeDLPFileDetectResultRequest) (response *DescribeDLPFileDetectResultResponse, err error) {
    return c.DescribeDLPFileDetectResultWithContext(context.Background(), request)
}

// DescribeDLPFileDetectResult
// webservice查询文件检测结果
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDLPFileDetectResultWithContext(ctx context.Context, request *DescribeDLPFileDetectResultRequest) (response *DescribeDLPFileDetectResultResponse, err error) {
    if request == nil {
        request = NewDescribeDLPFileDetectResultRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDLPFileDetectResult")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDLPFileDetectResult require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDLPFileDetectResultResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDLPFileDetectTaskResultRequest() (request *DescribeDLPFileDetectTaskResultRequest) {
    request = &DescribeDLPFileDetectTaskResultRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDLPFileDetectTaskResult")
    
    
    return
}

func NewDescribeDLPFileDetectTaskResultResponse() (response *DescribeDLPFileDetectTaskResultResponse) {
    response = &DescribeDLPFileDetectTaskResultResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDLPFileDetectTaskResult
// 查询文件鉴定任务结果
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDLPFileDetectTaskResult(request *DescribeDLPFileDetectTaskResultRequest) (response *DescribeDLPFileDetectTaskResultResponse, err error) {
    return c.DescribeDLPFileDetectTaskResultWithContext(context.Background(), request)
}

// DescribeDLPFileDetectTaskResult
// 查询文件鉴定任务结果
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDLPFileDetectTaskResultWithContext(ctx context.Context, request *DescribeDLPFileDetectTaskResultRequest) (response *DescribeDLPFileDetectTaskResultResponse, err error) {
    if request == nil {
        request = NewDescribeDLPFileDetectTaskResultRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDLPFileDetectTaskResult")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDLPFileDetectTaskResult require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDLPFileDetectTaskResultResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeliveryServerRequest() (request *DescribeDeliveryServerRequest) {
    request = &DescribeDeliveryServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeliveryServer")
    
    
    return
}

func NewDescribeDeliveryServerResponse() (response *DescribeDeliveryServerResponse) {
    response = &DescribeDeliveryServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeliveryServer
// 转发服务器详情，私有化调用path为：capi/LogCenter/DescribeDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeliveryServer(request *DescribeDeliveryServerRequest) (response *DescribeDeliveryServerResponse, err error) {
    return c.DescribeDeliveryServerWithContext(context.Background(), request)
}

// DescribeDeliveryServer
// 转发服务器详情，私有化调用path为：capi/LogCenter/DescribeDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeliveryServerWithContext(ctx context.Context, request *DescribeDeliveryServerRequest) (response *DescribeDeliveryServerResponse, err error) {
    if request == nil {
        request = NewDescribeDeliveryServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeliveryServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeliveryServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeliveryServerResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeliveryStrategyRequest() (request *DescribeDeliveryStrategyRequest) {
    request = &DescribeDeliveryStrategyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeliveryStrategy")
    
    
    return
}

func NewDescribeDeliveryStrategyResponse() (response *DescribeDeliveryStrategyResponse) {
    response = &DescribeDeliveryStrategyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeliveryStrategy
// 转发策略详情，私有化调用path为：capi/LogCenter/DeliveryLog/DescribeDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeliveryStrategy(request *DescribeDeliveryStrategyRequest) (response *DescribeDeliveryStrategyResponse, err error) {
    return c.DescribeDeliveryStrategyWithContext(context.Background(), request)
}

// DescribeDeliveryStrategy
// 转发策略详情，私有化调用path为：capi/LogCenter/DeliveryLog/DescribeDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeliveryStrategyWithContext(ctx context.Context, request *DescribeDeliveryStrategyRequest) (response *DescribeDeliveryStrategyResponse, err error) {
    if request == nil {
        request = NewDescribeDeliveryStrategyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeliveryStrategy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeliveryStrategy require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeliveryStrategyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceChildGroupsRequest() (request *DescribeDeviceChildGroupsRequest) {
    request = &DescribeDeviceChildGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceChildGroups")
    
    
    return
}

func NewDescribeDeviceChildGroupsResponse() (response *DescribeDeviceChildGroupsResponse) {
    response = &DescribeDeviceChildGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceChildGroups
// 查询设备组子分组详情，私有化调用path为：capi/Assets/Device/DescribeDeviceChildGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceChildGroups(request *DescribeDeviceChildGroupsRequest) (response *DescribeDeviceChildGroupsResponse, err error) {
    return c.DescribeDeviceChildGroupsWithContext(context.Background(), request)
}

// DescribeDeviceChildGroups
// 查询设备组子分组详情，私有化调用path为：capi/Assets/Device/DescribeDeviceChildGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceChildGroupsWithContext(ctx context.Context, request *DescribeDeviceChildGroupsRequest) (response *DescribeDeviceChildGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceChildGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceChildGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceChildGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceChildGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceDetailListRequest() (request *DescribeDeviceDetailListRequest) {
    request = &DescribeDeviceDetailListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceDetailList")
    
    
    return
}

func NewDescribeDeviceDetailListResponse() (response *DescribeDeviceDetailListResponse) {
    response = &DescribeDeviceDetailListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceDetailList
// 不使用了
//
// 
//
// 基于软件查看终端详情列表,私有化调用path为：capi/Software/DescribeDeviceDetailList
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeDeviceDetailList(request *DescribeDeviceDetailListRequest) (response *DescribeDeviceDetailListResponse, err error) {
    return c.DescribeDeviceDetailListWithContext(context.Background(), request)
}

// DescribeDeviceDetailList
// 不使用了
//
// 
//
// 基于软件查看终端详情列表,私有化调用path为：capi/Software/DescribeDeviceDetailList
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeDeviceDetailListWithContext(ctx context.Context, request *DescribeDeviceDetailListRequest) (response *DescribeDeviceDetailListResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceDetailListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceDetailList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceDetailList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceDetailListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceHardwareInfoListRequest() (request *DescribeDeviceHardwareInfoListRequest) {
    request = &DescribeDeviceHardwareInfoListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceHardwareInfoList")
    
    
    return
}

func NewDescribeDeviceHardwareInfoListResponse() (response *DescribeDeviceHardwareInfoListResponse) {
    response = &DescribeDeviceHardwareInfoListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceHardwareInfoList
// 查询满足条件的查询终端硬件信息列表，私有化调用path为：/capi/Assets/Device/DescribeDeviceHardwareInfoList
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceHardwareInfoList(request *DescribeDeviceHardwareInfoListRequest) (response *DescribeDeviceHardwareInfoListResponse, err error) {
    return c.DescribeDeviceHardwareInfoListWithContext(context.Background(), request)
}

// DescribeDeviceHardwareInfoList
// 查询满足条件的查询终端硬件信息列表，私有化调用path为：/capi/Assets/Device/DescribeDeviceHardwareInfoList
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceHardwareInfoListWithContext(ctx context.Context, request *DescribeDeviceHardwareInfoListRequest) (response *DescribeDeviceHardwareInfoListResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceHardwareInfoListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceHardwareInfoList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceHardwareInfoList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceHardwareInfoListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceInfoRequest() (request *DescribeDeviceInfoRequest) {
    request = &DescribeDeviceInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceInfo")
    
    
    return
}

func NewDescribeDeviceInfoResponse() (response *DescribeDeviceInfoResponse) {
    response = &DescribeDeviceInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceInfo
// 获取终端进程网络服务信息，私有化调用path为：capi/Assets/Device/DescribeDeviceInfo
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceInfo(request *DescribeDeviceInfoRequest) (response *DescribeDeviceInfoResponse, err error) {
    return c.DescribeDeviceInfoWithContext(context.Background(), request)
}

// DescribeDeviceInfo
// 获取终端进程网络服务信息，私有化调用path为：capi/Assets/Device/DescribeDeviceInfo
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceInfoWithContext(ctx context.Context, request *DescribeDeviceInfoRequest) (response *DescribeDeviceInfoResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceSecurityInfoRequest() (request *DescribeDeviceSecurityInfoRequest) {
    request = &DescribeDeviceSecurityInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceSecurityInfo")
    
    
    return
}

func NewDescribeDeviceSecurityInfoResponse() (response *DescribeDeviceSecurityInfoResponse) {
    response = &DescribeDeviceSecurityInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceSecurityInfo
// 查询指定终端的病毒库版本、漏洞库版本、系统修复引擎版本、防火墙状态和实时防护状态
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceSecurityInfo(request *DescribeDeviceSecurityInfoRequest) (response *DescribeDeviceSecurityInfoResponse, err error) {
    return c.DescribeDeviceSecurityInfoWithContext(context.Background(), request)
}

// DescribeDeviceSecurityInfo
// 查询指定终端的病毒库版本、漏洞库版本、系统修复引擎版本、防火墙状态和实时防护状态
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDeviceSecurityInfoWithContext(ctx context.Context, request *DescribeDeviceSecurityInfoRequest) (response *DescribeDeviceSecurityInfoResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceSecurityInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceSecurityInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceSecurityInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceSecurityInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeviceVirtualGroupsRequest() (request *DescribeDeviceVirtualGroupsRequest) {
    request = &DescribeDeviceVirtualGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDeviceVirtualGroups")
    
    
    return
}

func NewDescribeDeviceVirtualGroupsResponse() (response *DescribeDeviceVirtualGroupsResponse) {
    response = &DescribeDeviceVirtualGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeviceVirtualGroups
// 查询终端自定义分组列表，私有化调用path为：/capi/Assets/Device/DescribeDeviceVirtualGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DescribeDeviceVirtualGroups(request *DescribeDeviceVirtualGroupsRequest) (response *DescribeDeviceVirtualGroupsResponse, err error) {
    return c.DescribeDeviceVirtualGroupsWithContext(context.Background(), request)
}

// DescribeDeviceVirtualGroups
// 查询终端自定义分组列表，私有化调用path为：/capi/Assets/Device/DescribeDeviceVirtualGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) DescribeDeviceVirtualGroupsWithContext(ctx context.Context, request *DescribeDeviceVirtualGroupsRequest) (response *DescribeDeviceVirtualGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeDeviceVirtualGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDeviceVirtualGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeviceVirtualGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeviceVirtualGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDevicesRequest() (request *DescribeDevicesRequest) {
    request = &DescribeDevicesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDevices")
    
    
    return
}

func NewDescribeDevicesResponse() (response *DescribeDevicesResponse) {
    response = &DescribeDevicesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDevices
// 查询满足条件的终端数据详情，私有化调用path为：/capi/Assets/Device/DescribeDevices
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_GATEWAY = "RequestLimitExceeded.Gateway"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  RESOURCEUNAVAILABLE_LICENSEINVALID = "ResourceUnavailable.LicenseInvalid"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDevices(request *DescribeDevicesRequest) (response *DescribeDevicesResponse, err error) {
    return c.DescribeDevicesWithContext(context.Background(), request)
}

// DescribeDevices
// 查询满足条件的终端数据详情，私有化调用path为：/capi/Assets/Device/DescribeDevices
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_GATEWAY = "RequestLimitExceeded.Gateway"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  RESOURCEUNAVAILABLE_LICENSEINVALID = "ResourceUnavailable.LicenseInvalid"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeDevicesWithContext(ctx context.Context, request *DescribeDevicesRequest) (response *DescribeDevicesResponse, err error) {
    if request == nil {
        request = NewDescribeDevicesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDevices")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDevices require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDevicesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDirectAccountGroupResourcesRequest() (request *DescribeDirectAccountGroupResourcesRequest) {
    request = &DescribeDirectAccountGroupResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeDirectAccountGroupResources")
    
    
    return
}

func NewDescribeDirectAccountGroupResourcesResponse() (response *DescribeDirectAccountGroupResourcesResponse) {
    response = &DescribeDirectAccountGroupResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDirectAccountGroupResources
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeDirectAccountGroupResources
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeDirectAccountGroupResources(request *DescribeDirectAccountGroupResourcesRequest) (response *DescribeDirectAccountGroupResourcesResponse, err error) {
    return c.DescribeDirectAccountGroupResourcesWithContext(context.Background(), request)
}

// DescribeDirectAccountGroupResources
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeDirectAccountGroupResources
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeDirectAccountGroupResourcesWithContext(ctx context.Context, request *DescribeDirectAccountGroupResourcesRequest) (response *DescribeDirectAccountGroupResourcesResponse, err error) {
    if request == nil {
        request = NewDescribeDirectAccountGroupResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeDirectAccountGroupResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDirectAccountGroupResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDirectAccountGroupResourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeINacNetDeviceListRequest() (request *DescribeINacNetDeviceListRequest) {
    request = &DescribeINacNetDeviceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeINacNetDeviceList")
    
    
    return
}

func NewDescribeINacNetDeviceListResponse() (response *DescribeINacNetDeviceListResponse) {
    response = &DescribeINacNetDeviceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeINacNetDeviceList
// 获取网络设备列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeINacNetDeviceList(request *DescribeINacNetDeviceListRequest) (response *DescribeINacNetDeviceListResponse, err error) {
    return c.DescribeINacNetDeviceListWithContext(context.Background(), request)
}

// DescribeINacNetDeviceList
// 获取网络设备列表
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeINacNetDeviceListWithContext(ctx context.Context, request *DescribeINacNetDeviceListRequest) (response *DescribeINacNetDeviceListResponse, err error) {
    if request == nil {
        request = NewDescribeINacNetDeviceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeINacNetDeviceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeINacNetDeviceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeINacNetDeviceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeLocalAccountsRequest() (request *DescribeLocalAccountsRequest) {
    request = &DescribeLocalAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeLocalAccounts")
    
    
    return
}

func NewDescribeLocalAccountsResponse() (response *DescribeLocalAccountsResponse) {
    response = &DescribeLocalAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeLocalAccounts
// 获取账号列表，支持分页，模糊搜索，私有化调用path为：/capi/Assets/Account/DescribeLocalAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeLocalAccounts(request *DescribeLocalAccountsRequest) (response *DescribeLocalAccountsResponse, err error) {
    return c.DescribeLocalAccountsWithContext(context.Background(), request)
}

// DescribeLocalAccounts
// 获取账号列表，支持分页，模糊搜索，私有化调用path为：/capi/Assets/Account/DescribeLocalAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeLocalAccountsWithContext(ctx context.Context, request *DescribeLocalAccountsRequest) (response *DescribeLocalAccountsResponse, err error) {
    if request == nil {
        request = NewDescribeLocalAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeLocalAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeLocalAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeLocalAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProfileFieldsMenuRequest() (request *DescribeProfileFieldsMenuRequest) {
    request = &DescribeProfileFieldsMenuRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeProfileFieldsMenu")
    
    
    return
}

func NewDescribeProfileFieldsMenuResponse() (response *DescribeProfileFieldsMenuResponse) {
    response = &DescribeProfileFieldsMenuResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProfileFieldsMenu
// 查询终端描述字段数据,私有化调用path为：capi/Assets/Device/DescribeProfileFieldsMenu
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONSD = "UnauthorizedOperation.NoResourcePermissionsd"
func (c *Client) DescribeProfileFieldsMenu(request *DescribeProfileFieldsMenuRequest) (response *DescribeProfileFieldsMenuResponse, err error) {
    return c.DescribeProfileFieldsMenuWithContext(context.Background(), request)
}

// DescribeProfileFieldsMenu
// 查询终端描述字段数据,私有化调用path为：capi/Assets/Device/DescribeProfileFieldsMenu
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONSD = "UnauthorizedOperation.NoResourcePermissionsd"
func (c *Client) DescribeProfileFieldsMenuWithContext(ctx context.Context, request *DescribeProfileFieldsMenuRequest) (response *DescribeProfileFieldsMenuResponse, err error) {
    if request == nil {
        request = NewDescribeProfileFieldsMenuRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeProfileFieldsMenu")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProfileFieldsMenu require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProfileFieldsMenuResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePublicEncryptKeyRequest() (request *DescribePublicEncryptKeyRequest) {
    request = &DescribePublicEncryptKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribePublicEncryptKey")
    
    
    return
}

func NewDescribePublicEncryptKeyResponse() (response *DescribePublicEncryptKeyResponse) {
    response = &DescribePublicEncryptKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePublicEncryptKey
// 获取用于RSA加密的公钥，对敏感数据进行加密传输。
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribePublicEncryptKey(request *DescribePublicEncryptKeyRequest) (response *DescribePublicEncryptKeyResponse, err error) {
    return c.DescribePublicEncryptKeyWithContext(context.Background(), request)
}

// DescribePublicEncryptKey
// 获取用于RSA加密的公钥，对敏感数据进行加密传输。
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribePublicEncryptKeyWithContext(ctx context.Context, request *DescribePublicEncryptKeyRequest) (response *DescribePublicEncryptKeyResponse, err error) {
    if request == nil {
        request = NewDescribePublicEncryptKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribePublicEncryptKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePublicEncryptKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePublicEncryptKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeResourceGrantedAccountGroupsRequest() (request *DescribeResourceGrantedAccountGroupsRequest) {
    request = &DescribeResourceGrantedAccountGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeResourceGrantedAccountGroups")
    
    
    return
}

func NewDescribeResourceGrantedAccountGroupsResponse() (response *DescribeResourceGrantedAccountGroupsResponse) {
    response = &DescribeResourceGrantedAccountGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeResourceGrantedAccountGroups
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedAccountGroups(request *DescribeResourceGrantedAccountGroupsRequest) (response *DescribeResourceGrantedAccountGroupsResponse, err error) {
    return c.DescribeResourceGrantedAccountGroupsWithContext(context.Background(), request)
}

// DescribeResourceGrantedAccountGroups
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedAccountGroupsWithContext(ctx context.Context, request *DescribeResourceGrantedAccountGroupsRequest) (response *DescribeResourceGrantedAccountGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeResourceGrantedAccountGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeResourceGrantedAccountGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeResourceGrantedAccountGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeResourceGrantedAccountGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeResourceGrantedAccountsRequest() (request *DescribeResourceGrantedAccountsRequest) {
    request = &DescribeResourceGrantedAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeResourceGrantedAccounts")
    
    
    return
}

func NewDescribeResourceGrantedAccountsResponse() (response *DescribeResourceGrantedAccountsResponse) {
    response = &DescribeResourceGrantedAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeResourceGrantedAccounts
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedAccounts(request *DescribeResourceGrantedAccountsRequest) (response *DescribeResourceGrantedAccountsResponse, err error) {
    return c.DescribeResourceGrantedAccountsWithContext(context.Background(), request)
}

// DescribeResourceGrantedAccounts
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedAccounts
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedAccountsWithContext(ctx context.Context, request *DescribeResourceGrantedAccountsRequest) (response *DescribeResourceGrantedAccountsResponse, err error) {
    if request == nil {
        request = NewDescribeResourceGrantedAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeResourceGrantedAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeResourceGrantedAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeResourceGrantedAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeResourceGrantedVirtualGroupsRequest() (request *DescribeResourceGrantedVirtualGroupsRequest) {
    request = &DescribeResourceGrantedVirtualGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeResourceGrantedVirtualGroups")
    
    
    return
}

func NewDescribeResourceGrantedVirtualGroupsResponse() (response *DescribeResourceGrantedVirtualGroupsResponse) {
    response = &DescribeResourceGrantedVirtualGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeResourceGrantedVirtualGroups
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedVirtualGroups
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedVirtualGroups(request *DescribeResourceGrantedVirtualGroupsRequest) (response *DescribeResourceGrantedVirtualGroupsResponse, err error) {
    return c.DescribeResourceGrantedVirtualGroupsWithContext(context.Background(), request)
}

// DescribeResourceGrantedVirtualGroups
// 列表账户组直接关联的资源，私有化调用path为：capi/NGN/DescribeResourceGrantedVirtualGroups
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeResourceGrantedVirtualGroupsWithContext(ctx context.Context, request *DescribeResourceGrantedVirtualGroupsRequest) (response *DescribeResourceGrantedVirtualGroupsResponse, err error) {
    if request == nil {
        request = NewDescribeResourceGrantedVirtualGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeResourceGrantedVirtualGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeResourceGrantedVirtualGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeResourceGrantedVirtualGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRootAccountGroupRequest() (request *DescribeRootAccountGroupRequest) {
    request = &DescribeRootAccountGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeRootAccountGroup")
    
    
    return
}

func NewDescribeRootAccountGroupResponse() (response *DescribeRootAccountGroupResponse) {
    response = &DescribeRootAccountGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRootAccountGroup
// 查询账号根分组详情。对应“用户与授权管理”里内置不可见的全网根账号组，所有新建的目录，都挂在该全网根账号组下。
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeRootAccountGroup(request *DescribeRootAccountGroupRequest) (response *DescribeRootAccountGroupResponse, err error) {
    return c.DescribeRootAccountGroupWithContext(context.Background(), request)
}

// DescribeRootAccountGroup
// 查询账号根分组详情。对应“用户与授权管理”里内置不可见的全网根账号组，所有新建的目录，都挂在该全网根账号组下。
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeRootAccountGroupWithContext(ctx context.Context, request *DescribeRootAccountGroupRequest) (response *DescribeRootAccountGroupResponse, err error) {
    if request == nil {
        request = NewDescribeRootAccountGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeRootAccountGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRootAccountGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRootAccountGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSoftCensusListByDeviceRequest() (request *DescribeSoftCensusListByDeviceRequest) {
    request = &DescribeSoftCensusListByDeviceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeSoftCensusListByDevice")
    
    
    return
}

func NewDescribeSoftCensusListByDeviceResponse() (response *DescribeSoftCensusListByDeviceResponse) {
    response = &DescribeSoftCensusListByDeviceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSoftCensusListByDevice
// 查看终端树下的软件列表,私有化调用path为：capi/Software/DescribeSoftCensusListByDevice
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeSoftCensusListByDevice(request *DescribeSoftCensusListByDeviceRequest) (response *DescribeSoftCensusListByDeviceResponse, err error) {
    return c.DescribeSoftCensusListByDeviceWithContext(context.Background(), request)
}

// DescribeSoftCensusListByDevice
// 查看终端树下的软件列表,私有化调用path为：capi/Software/DescribeSoftCensusListByDevice
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeSoftCensusListByDeviceWithContext(ctx context.Context, request *DescribeSoftCensusListByDeviceRequest) (response *DescribeSoftCensusListByDeviceResponse, err error) {
    if request == nil {
        request = NewDescribeSoftCensusListByDeviceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeSoftCensusListByDevice")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSoftCensusListByDevice require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSoftCensusListByDeviceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSoftwareInformationRequest() (request *DescribeSoftwareInformationRequest) {
    request = &DescribeSoftwareInformationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeSoftwareInformation")
    
    
    return
}

func NewDescribeSoftwareInformationResponse() (response *DescribeSoftwareInformationResponse) {
    response = &DescribeSoftwareInformationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSoftwareInformation
// 查看指定终端的软件详情列表,私有化调用path为：capi/Software/DescribeSoftwareInformation
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeSoftwareInformation(request *DescribeSoftwareInformationRequest) (response *DescribeSoftwareInformationResponse, err error) {
    return c.DescribeSoftwareInformationWithContext(context.Background(), request)
}

// DescribeSoftwareInformation
// 查看指定终端的软件详情列表,私有化调用path为：capi/Software/DescribeSoftwareInformation
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) DescribeSoftwareInformationWithContext(ctx context.Context, request *DescribeSoftwareInformationRequest) (response *DescribeSoftwareInformationResponse, err error) {
    if request == nil {
        request = NewDescribeSoftwareInformationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeSoftwareInformation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSoftwareInformation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSoftwareInformationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeVirtualAccountsRequest() (request *DescribeVirtualAccountsRequest) {
    request = &DescribeVirtualAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeVirtualAccounts")
    
    
    return
}

func NewDescribeVirtualAccountsResponse() (response *DescribeVirtualAccountsResponse) {
    response = &DescribeVirtualAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeVirtualAccounts
// 列表虚拟组的账户
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeVirtualAccounts(request *DescribeVirtualAccountsRequest) (response *DescribeVirtualAccountsResponse, err error) {
    return c.DescribeVirtualAccountsWithContext(context.Background(), request)
}

// DescribeVirtualAccounts
// 列表虚拟组的账户
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) DescribeVirtualAccountsWithContext(ctx context.Context, request *DescribeVirtualAccountsRequest) (response *DescribeVirtualAccountsResponse, err error) {
    if request == nil {
        request = NewDescribeVirtualAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeVirtualAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeVirtualAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeVirtualAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeVirtualDevicesRequest() (request *DescribeVirtualDevicesRequest) {
    request = &DescribeVirtualDevicesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "DescribeVirtualDevices")
    
    
    return
}

func NewDescribeVirtualDevicesResponse() (response *DescribeVirtualDevicesResponse) {
    response = &DescribeVirtualDevicesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeVirtualDevices
// 展示自定义分组终端列表，私有化调用path为：/capi/Assets/DescribeVirtualDevices
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeVirtualDevices(request *DescribeVirtualDevicesRequest) (response *DescribeVirtualDevicesResponse, err error) {
    return c.DescribeVirtualDevicesWithContext(context.Background(), request)
}

// DescribeVirtualDevices
// 展示自定义分组终端列表，私有化调用path为：/capi/Assets/DescribeVirtualDevices
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) DescribeVirtualDevicesWithContext(ctx context.Context, request *DescribeVirtualDevicesRequest) (response *DescribeVirtualDevicesResponse, err error) {
    if request == nil {
        request = NewDescribeVirtualDevicesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "DescribeVirtualDevices")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeVirtualDevices require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeVirtualDevicesResponse()
    err = c.Send(request, response)
    return
}

func NewExportDeviceDownloadTaskRequest() (request *ExportDeviceDownloadTaskRequest) {
    request = &ExportDeviceDownloadTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ExportDeviceDownloadTask")
    
    
    return
}

func NewExportDeviceDownloadTaskResponse() (response *ExportDeviceDownloadTaskResponse) {
    response = &ExportDeviceDownloadTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExportDeviceDownloadTask
// 创建终端导出任务，私有化调用path为：capi/Assets/Device/ExportDeviceDownloadTask
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_DEVICEDOWNLOADTASK = "RequestLimitExceeded.DeviceDownloadTask"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ExportDeviceDownloadTask(request *ExportDeviceDownloadTaskRequest) (response *ExportDeviceDownloadTaskResponse, err error) {
    return c.ExportDeviceDownloadTaskWithContext(context.Background(), request)
}

// ExportDeviceDownloadTask
// 创建终端导出任务，私有化调用path为：capi/Assets/Device/ExportDeviceDownloadTask
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_DEVICEDOWNLOADTASK = "RequestLimitExceeded.DeviceDownloadTask"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ExportDeviceDownloadTaskWithContext(ctx context.Context, request *ExportDeviceDownloadTaskRequest) (response *ExportDeviceDownloadTaskResponse, err error) {
    if request == nil {
        request = NewExportDeviceDownloadTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ExportDeviceDownloadTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExportDeviceDownloadTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewExportDeviceDownloadTaskResponse()
    err = c.Send(request, response)
    return
}

func NewExportSoftwareInformationListRequest() (request *ExportSoftwareInformationListRequest) {
    request = &ExportSoftwareInformationListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ExportSoftwareInformationList")
    
    
    return
}

func NewExportSoftwareInformationListResponse() (response *ExportSoftwareInformationListResponse) {
    response = &ExportSoftwareInformationListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExportSoftwareInformationList
// 导出基于指定终端查看软件信息详情列表查询,私有化调用path为：capi/Software/ExportSoftwareInformationList
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) ExportSoftwareInformationList(request *ExportSoftwareInformationListRequest) (response *ExportSoftwareInformationListResponse, err error) {
    return c.ExportSoftwareInformationListWithContext(context.Background(), request)
}

// ExportSoftwareInformationList
// 导出基于指定终端查看软件信息详情列表查询,私有化调用path为：capi/Software/ExportSoftwareInformationList
//
// 可能返回的错误码:
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
func (c *Client) ExportSoftwareInformationListWithContext(ctx context.Context, request *ExportSoftwareInformationListRequest) (response *ExportSoftwareInformationListResponse, err error) {
    if request == nil {
        request = NewExportSoftwareInformationListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ExportSoftwareInformationList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExportSoftwareInformationList require credential")
    }

    request.SetContext(ctx)
    
    response = NewExportSoftwareInformationListResponse()
    err = c.Send(request, response)
    return
}

func NewGrantResourcesByAccountGroupsRequest() (request *GrantResourcesByAccountGroupsRequest) {
    request = &GrantResourcesByAccountGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "GrantResourcesByAccountGroups")
    
    
    return
}

func NewGrantResourcesByAccountGroupsResponse() (response *GrantResourcesByAccountGroupsResponse) {
    response = &GrantResourcesByAccountGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GrantResourcesByAccountGroups
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByAccountGroups(request *GrantResourcesByAccountGroupsRequest) (response *GrantResourcesByAccountGroupsResponse, err error) {
    return c.GrantResourcesByAccountGroupsWithContext(context.Background(), request)
}

// GrantResourcesByAccountGroups
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByAccountGroupsWithContext(ctx context.Context, request *GrantResourcesByAccountGroupsRequest) (response *GrantResourcesByAccountGroupsResponse, err error) {
    if request == nil {
        request = NewGrantResourcesByAccountGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "GrantResourcesByAccountGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GrantResourcesByAccountGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewGrantResourcesByAccountGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewGrantResourcesByAccountsRequest() (request *GrantResourcesByAccountsRequest) {
    request = &GrantResourcesByAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "GrantResourcesByAccounts")
    
    
    return
}

func NewGrantResourcesByAccountsResponse() (response *GrantResourcesByAccountsResponse) {
    response = &GrantResourcesByAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GrantResourcesByAccounts
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByAccounts(request *GrantResourcesByAccountsRequest) (response *GrantResourcesByAccountsResponse, err error) {
    return c.GrantResourcesByAccountsWithContext(context.Background(), request)
}

// GrantResourcesByAccounts
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByAccountsWithContext(ctx context.Context, request *GrantResourcesByAccountsRequest) (response *GrantResourcesByAccountsResponse, err error) {
    if request == nil {
        request = NewGrantResourcesByAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "GrantResourcesByAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GrantResourcesByAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewGrantResourcesByAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewGrantResourcesByVirtualGroupsRequest() (request *GrantResourcesByVirtualGroupsRequest) {
    request = &GrantResourcesByVirtualGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "GrantResourcesByVirtualGroups")
    
    
    return
}

func NewGrantResourcesByVirtualGroupsResponse() (response *GrantResourcesByVirtualGroupsResponse) {
    response = &GrantResourcesByVirtualGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GrantResourcesByVirtualGroups
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByVirtualGroups(request *GrantResourcesByVirtualGroupsRequest) (response *GrantResourcesByVirtualGroupsResponse, err error) {
    return c.GrantResourcesByVirtualGroupsWithContext(context.Background(), request)
}

// GrantResourcesByVirtualGroups
// 添加资源授权到账号组
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) GrantResourcesByVirtualGroupsWithContext(ctx context.Context, request *GrantResourcesByVirtualGroupsRequest) (response *GrantResourcesByVirtualGroupsResponse, err error) {
    if request == nil {
        request = NewGrantResourcesByVirtualGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "GrantResourcesByVirtualGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GrantResourcesByVirtualGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewGrantResourcesByVirtualGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyBusinessResourceRequest() (request *ModifyBusinessResourceRequest) {
    request = &ModifyBusinessResourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyBusinessResource")
    
    
    return
}

func NewModifyBusinessResourceResponse() (response *ModifyBusinessResourceResponse) {
    response = &ModifyBusinessResourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyBusinessResource
// 修改业务资源，会对一些必填参数进行校验和参数合法性校验，修改业务资源时，先调用下校验相同业务资源接口，看资源是不是有冲突。修改时也会做校验，但没有返回对应的异常信息
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_NOTZEROTRUSTGATEWAY = "InternalError.NotZeroTrustGateway"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_DUPLICATERESOURCESNAME = "InvalidParameter.DuplicateResourcesName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_RESOURCEACCESSMETHOD = "InvalidParameter.ResourceAccessMethod"
//  INVALIDPARAMETER_RESOURCEDOMAINERR = "InvalidParameter.ResourceDomainErr"
//  INVALIDPARAMETER_RESOURCEIPERROR = "InvalidParameter.ResourceIPError"
//  INVALIDPARAMETER_RESOURCEIPSEGMENTERR = "InvalidParameter.ResourceIPSegmentErr"
//  INVALIDPARAMETER_RESOURCELEVELSPARAMETER = "InvalidParameter.ResourceLevelsParameter"
//  INVALIDPARAMETER_RESOURCEPORTERR = "InvalidParameter.ResourcePortErr"
//  INVALIDPARAMETER_RESOURCEPROTOCOLTYPEERR = "InvalidParameter.ResourceProtocolTypeErr"
//  INVALIDPARAMETER_RESOURCETYPEPARAMETER = "InvalidParameter.ResourceTypeParameter"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) ModifyBusinessResource(request *ModifyBusinessResourceRequest) (response *ModifyBusinessResourceResponse, err error) {
    return c.ModifyBusinessResourceWithContext(context.Background(), request)
}

// ModifyBusinessResource
// 修改业务资源，会对一些必填参数进行校验和参数合法性校验，修改业务资源时，先调用下校验相同业务资源接口，看资源是不是有冲突。修改时也会做校验，但没有返回对应的异常信息
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_NOTZEROTRUSTGATEWAY = "InternalError.NotZeroTrustGateway"
//  INVALIDPARAMETER_DUPLICATERESOURCESEXIST = "InvalidParameter.DuplicateResourcesExist"
//  INVALIDPARAMETER_DUPLICATERESOURCESNAME = "InvalidParameter.DuplicateResourcesName"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_RESOURCEACCESSMETHOD = "InvalidParameter.ResourceAccessMethod"
//  INVALIDPARAMETER_RESOURCEDOMAINERR = "InvalidParameter.ResourceDomainErr"
//  INVALIDPARAMETER_RESOURCEIPERROR = "InvalidParameter.ResourceIPError"
//  INVALIDPARAMETER_RESOURCEIPSEGMENTERR = "InvalidParameter.ResourceIPSegmentErr"
//  INVALIDPARAMETER_RESOURCELEVELSPARAMETER = "InvalidParameter.ResourceLevelsParameter"
//  INVALIDPARAMETER_RESOURCEPORTERR = "InvalidParameter.ResourcePortErr"
//  INVALIDPARAMETER_RESOURCEPROTOCOLTYPEERR = "InvalidParameter.ResourceProtocolTypeErr"
//  INVALIDPARAMETER_RESOURCETYPEPARAMETER = "InvalidParameter.ResourceTypeParameter"
//  RESOURCENOTFOUND_NOMODULEDATA = "ResourceNotFound.NoModuleData"
//  RESOURCENOTFOUND_NORESOURCEDATA = "ResourceNotFound.NoResourceData"
//  UNAUTHORIZEDOPERATION_NOMODULEPERMISSIONS = "UnauthorizedOperation.NoModulePermissions"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) ModifyBusinessResourceWithContext(ctx context.Context, request *ModifyBusinessResourceRequest) (response *ModifyBusinessResourceResponse, err error) {
    if request == nil {
        request = NewModifyBusinessResourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyBusinessResource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyBusinessResource require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyBusinessResourceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCompanyDirectoryConfigRequest() (request *ModifyCompanyDirectoryConfigRequest) {
    request = &ModifyCompanyDirectoryConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyCompanyDirectoryConfig")
    
    
    return
}

func NewModifyCompanyDirectoryConfigResponse() (response *ModifyCompanyDirectoryConfigResponse) {
    response = &ModifyCompanyDirectoryConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCompanyDirectoryConfig
// 编辑企业目录配置
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_DATABASEWRITEFAILED = "InternalError.DatabaseWriteFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
func (c *Client) ModifyCompanyDirectoryConfig(request *ModifyCompanyDirectoryConfigRequest) (response *ModifyCompanyDirectoryConfigResponse, err error) {
    return c.ModifyCompanyDirectoryConfigWithContext(context.Background(), request)
}

// ModifyCompanyDirectoryConfig
// 编辑企业目录配置
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_DATABASEWRITEFAILED = "InternalError.DatabaseWriteFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETER_SAMEACCOUNTGROUPNAME = "InvalidParameter.SameAccountGroupName"
func (c *Client) ModifyCompanyDirectoryConfigWithContext(ctx context.Context, request *ModifyCompanyDirectoryConfigRequest) (response *ModifyCompanyDirectoryConfigResponse, err error) {
    if request == nil {
        request = NewModifyCompanyDirectoryConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyCompanyDirectoryConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCompanyDirectoryConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCompanyDirectoryConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDeliveryServerRequest() (request *ModifyDeliveryServerRequest) {
    request = &ModifyDeliveryServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyDeliveryServer")
    
    
    return
}

func NewModifyDeliveryServerResponse() (response *ModifyDeliveryServerResponse) {
    response = &ModifyDeliveryServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDeliveryServer
// 创建或编辑日志转发服务器，私有化调用path为：capi/LogCenter/DeliveryLog/ModifyDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ModifyDeliveryServer(request *ModifyDeliveryServerRequest) (response *ModifyDeliveryServerResponse, err error) {
    return c.ModifyDeliveryServerWithContext(context.Background(), request)
}

// ModifyDeliveryServer
// 创建或编辑日志转发服务器，私有化调用path为：capi/LogCenter/DeliveryLog/ModifyDeliveryServer
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ModifyDeliveryServerWithContext(ctx context.Context, request *ModifyDeliveryServerRequest) (response *ModifyDeliveryServerResponse, err error) {
    if request == nil {
        request = NewModifyDeliveryServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyDeliveryServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDeliveryServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDeliveryServerResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDeliveryStrategyRequest() (request *ModifyDeliveryStrategyRequest) {
    request = &ModifyDeliveryStrategyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyDeliveryStrategy")
    
    
    return
}

func NewModifyDeliveryStrategyResponse() (response *ModifyDeliveryStrategyResponse) {
    response = &ModifyDeliveryStrategyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDeliveryStrategy
// 创建或编辑日志转发策略，私有化调用path为：capi/LogCenter/DeliveryLog/ModifyDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ModifyDeliveryStrategy(request *ModifyDeliveryStrategyRequest) (response *ModifyDeliveryStrategyResponse, err error) {
    return c.ModifyDeliveryStrategyWithContext(context.Background(), request)
}

// ModifyDeliveryStrategy
// 创建或编辑日志转发策略，私有化调用path为：capi/LogCenter/DeliveryLog/ModifyDeliveryStrategy
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PARAMETERVALIDATIONFAILED = "InvalidParameter.ParameterValidationFailed"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_PERMISSIONDENIED = "UnauthorizedOperation.PermissionDenied"
func (c *Client) ModifyDeliveryStrategyWithContext(ctx context.Context, request *ModifyDeliveryStrategyRequest) (response *ModifyDeliveryStrategyResponse, err error) {
    if request == nil {
        request = NewModifyDeliveryStrategyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyDeliveryStrategy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDeliveryStrategy require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDeliveryStrategyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDeviceTrustStatusRequest() (request *ModifyDeviceTrustStatusRequest) {
    request = &ModifyDeviceTrustStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyDeviceTrustStatus")
    
    
    return
}

func NewModifyDeviceTrustStatusResponse() (response *ModifyDeviceTrustStatusResponse) {
    response = &ModifyDeviceTrustStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDeviceTrustStatus
// 给接入设备加黑加白,私有化调用path为：capi/NGN/ModifyDeviceTrustStatus
//
// 可能返回的错误码:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNSUPPORTEDOPERATION_DATABASEEXCEPTION = "UnsupportedOperation.DatabaseException"
func (c *Client) ModifyDeviceTrustStatus(request *ModifyDeviceTrustStatusRequest) (response *ModifyDeviceTrustStatusResponse, err error) {
    return c.ModifyDeviceTrustStatusWithContext(context.Background(), request)
}

// ModifyDeviceTrustStatus
// 给接入设备加黑加白,私有化调用path为：capi/NGN/ModifyDeviceTrustStatus
//
// 可能返回的错误码:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  UNSUPPORTEDOPERATION_DATABASEEXCEPTION = "UnsupportedOperation.DatabaseException"
func (c *Client) ModifyDeviceTrustStatusWithContext(ctx context.Context, request *ModifyDeviceTrustStatusRequest) (response *ModifyDeviceTrustStatusResponse, err error) {
    if request == nil {
        request = NewModifyDeviceTrustStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyDeviceTrustStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDeviceTrustStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDeviceTrustStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyINacNetDevConfigRequest() (request *ModifyINacNetDevConfigRequest) {
    request = &ModifyINacNetDevConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyINacNetDevConfig")
    
    
    return
}

func NewModifyINacNetDevConfigResponse() (response *ModifyINacNetDevConfigResponse) {
    response = &ModifyINacNetDevConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyINacNetDevConfig
// 修改网络设备配置
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INACNETDEVIPORMACEXISTS = "InvalidParameter.INacNetDevIpOrMacExists"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) ModifyINacNetDevConfig(request *ModifyINacNetDevConfigRequest) (response *ModifyINacNetDevConfigResponse, err error) {
    return c.ModifyINacNetDevConfigWithContext(context.Background(), request)
}

// ModifyINacNetDevConfig
// 修改网络设备配置
//
// 可能返回的错误码:
//  INVALIDPARAMETER_DATABASEEXCEPTION = "InvalidParameter.DatabaseException"
//  INVALIDPARAMETER_INACNETDEVIPORMACEXISTS = "InvalidParameter.INacNetDevIpOrMacExists"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
func (c *Client) ModifyINacNetDevConfigWithContext(ctx context.Context, request *ModifyINacNetDevConfigRequest) (response *ModifyINacNetDevConfigResponse, err error) {
    if request == nil {
        request = NewModifyINacNetDevConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyINacNetDevConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyINacNetDevConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyINacNetDevConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyVirtualDeviceGroupsRequest() (request *ModifyVirtualDeviceGroupsRequest) {
    request = &ModifyVirtualDeviceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "ModifyVirtualDeviceGroups")
    
    
    return
}

func NewModifyVirtualDeviceGroupsResponse() (response *ModifyVirtualDeviceGroupsResponse) {
    response = &ModifyVirtualDeviceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyVirtualDeviceGroups
// 终端自定义分组批量增减终端，私有化调用path为：/capi/Assets/Device/ModifyVirtualDeviceGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETERVALUE_VIRTUALDEVICEGROUPNOTFOUND = "InvalidParameterValue.VirtualDeviceGroupNotFound"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_WAITFORTHELASTOPERATIONTOCOMPLETE = "RequestLimitExceeded.WaitForTheLastOperationToComplete"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) ModifyVirtualDeviceGroups(request *ModifyVirtualDeviceGroupsRequest) (response *ModifyVirtualDeviceGroupsResponse, err error) {
    return c.ModifyVirtualDeviceGroupsWithContext(context.Background(), request)
}

// ModifyVirtualDeviceGroups
// 终端自定义分组批量增减终端，私有化调用path为：/capi/Assets/Device/ModifyVirtualDeviceGroups
//
// 可能返回的错误码:
//  FAILEDOPERATION_QUERYDATA = "FailedOperation.QueryData"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INTERNALERROR_DATABASEQUERYFAILED = "InternalError.DatabaseQueryFailed"
//  INTERNALERROR_UNKNOWN = "InternalError.Unknown"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
//  INVALIDPARAMETERVALUE_VIRTUALDEVICEGROUPNOTFOUND = "InvalidParameterValue.VirtualDeviceGroupNotFound"
//  MISSINGPARAMETER_COMMONPARAM = "MissingParameter.CommonParam"
//  REQUESTLIMITEXCEEDED_WAITFORTHELASTOPERATIONTOCOMPLETE = "RequestLimitExceeded.WaitForTheLastOperationToComplete"
//  RESOURCENOTFOUND_NOTFOUND = "ResourceNotFound.NotFound"
//  UNAUTHORIZEDOPERATION_NORESOURCEPERMISSIONS = "UnauthorizedOperation.NoResourcePermissions"
func (c *Client) ModifyVirtualDeviceGroupsWithContext(ctx context.Context, request *ModifyVirtualDeviceGroupsRequest) (response *ModifyVirtualDeviceGroupsResponse, err error) {
    if request == nil {
        request = NewModifyVirtualDeviceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "ModifyVirtualDeviceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyVirtualDeviceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyVirtualDeviceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindVirtualAccountsRequest() (request *UnbindVirtualAccountsRequest) {
    request = &UnbindVirtualAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("ioa", APIVersion, "UnbindVirtualAccounts")
    
    
    return
}

func NewUnbindVirtualAccountsResponse() (response *UnbindVirtualAccountsResponse) {
    response = &UnbindVirtualAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindVirtualAccounts
// 取消关联账户到虚拟组上，支持批量，私有化调用path为：capi/Assets/UnbindVirtualAccount，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) UnbindVirtualAccounts(request *UnbindVirtualAccountsRequest) (response *UnbindVirtualAccountsResponse, err error) {
    return c.UnbindVirtualAccountsWithContext(context.Background(), request)
}

// UnbindVirtualAccounts
// 取消关联账户到虚拟组上，支持批量，私有化调用path为：capi/Assets/UnbindVirtualAccount，从7.x版本开始支持
//
// 可能返回的错误码:
//  INTERNALERROR_DATABASEEXCEPTION = "InternalError.DatabaseException"
//  INVALIDPARAMETER_REQUESTPARAM = "InvalidParameter.RequestParam"
func (c *Client) UnbindVirtualAccountsWithContext(ctx context.Context, request *UnbindVirtualAccountsRequest) (response *UnbindVirtualAccountsResponse, err error) {
    if request == nil {
        request = NewUnbindVirtualAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "ioa", APIVersion, "UnbindVirtualAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindVirtualAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindVirtualAccountsResponse()
    err = c.Send(request, response)
    return
}
