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

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2026-07-13"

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


func NewCreateInstanceAccountRequest() (request *CreateInstanceAccountRequest) {
    request = &CreateInstanceAccountRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "CreateInstanceAccount")
    
    
    return
}

func NewCreateInstanceAccountResponse() (response *CreateInstanceAccountResponse) {
    response = &CreateInstanceAccountResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateInstanceAccount
// <p>在指定实例上创建数据库账号。账号在实例当前运行的数据面节点上执行创建，创建成功后自动授予全局全部权限（GRANT ALL PRIVILEGES ON *.*.*）；实例未运行到可连接状态或节点不可达时创建失败；同名同可登录主机（Host）的账号已存在时返回 InvalidParameterValue.AccountExists</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACCOUNTEXISTS = "InvalidParameterValue.AccountExists"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
func (c *Client) CreateInstanceAccount(request *CreateInstanceAccountRequest) (response *CreateInstanceAccountResponse, err error) {
    return c.CreateInstanceAccountWithContext(context.Background(), request)
}

// CreateInstanceAccount
// <p>在指定实例上创建数据库账号。账号在实例当前运行的数据面节点上执行创建，创建成功后自动授予全局全部权限（GRANT ALL PRIVILEGES ON *.*.*）；实例未运行到可连接状态或节点不可达时创建失败；同名同可登录主机（Host）的账号已存在时返回 InvalidParameterValue.AccountExists</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACCOUNTEXISTS = "InvalidParameterValue.AccountExists"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
func (c *Client) CreateInstanceAccountWithContext(ctx context.Context, request *CreateInstanceAccountRequest) (response *CreateInstanceAccountResponse, err error) {
    if request == nil {
        request = NewCreateInstanceAccountRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "CreateInstanceAccount")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateInstanceAccount require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateInstanceAccountResponse()
    err = c.Send(request, response)
    return
}

func NewCreateInstancesRequest() (request *CreateInstancesRequest) {
    request = &CreateInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "CreateInstances")
    
    
    return
}

func NewCreateInstancesResponse() (response *CreateInstancesResponse) {
    response = &CreateInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateInstances
// <p>在指定地域与可用区下新开一套 Nexa 实例，异步执行：调用成功后立即返回实例ID列表与流程ID，实例状态置为 creating，资源创建、组件部署与初始化由后台流程完成，可调用 DescribeInstances 或 DescribeInstanceDetail 按 InstanceId 轮询直至 running。支持在创建时一并开通搜索引擎、分析引擎、宽表引擎、NTS 传输服务与 AI 计算引擎，并可启用 GooseFS 缓存加速。地域与可用区需为已开放售卖的组合（见 DescribeSaleInfo），Cpu 与 Memory 需命中 DescribeSpecs 返回的售卖档位。当前版本一次请求只创建一个实例。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE_TDEKMSROLE = "AuthFailure.TDEKmsRole"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  FAILEDOPERATION_TDECREATEKEY = "FailedOperation.TDECreateKey"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ADMINPASSWORD = "InvalidParameterValue.AdminPassword"
//  INVALIDPARAMETERVALUE_KERNELVERSION = "InvalidParameterValue.KernelVersion"
//  INVALIDPARAMETERVALUE_SECURITYGROUPIDS = "InvalidParameterValue.SecurityGroupIds"
//  INVALIDPARAMETERVALUE_SPEC = "InvalidParameterValue.Spec"
//  INVALIDPARAMETERVALUE_ZONE = "InvalidParameterValue.Zone"
//  MISSINGPARAMETER_APPID = "MissingParameter.AppId"
//  MISSINGPARAMETER_UIN = "MissingParameter.Uin"
//  MISSINGPARAMETER_ZONE = "MissingParameter.Zone"
//  UNAUTHORIZEDOPERATION_CREATEWHITELIST = "UnauthorizedOperation.CreateWhitelist"
//  UNSUPPORTEDOPERATION_TDEVERSION = "UnsupportedOperation.TDEVersion"
func (c *Client) CreateInstances(request *CreateInstancesRequest) (response *CreateInstancesResponse, err error) {
    return c.CreateInstancesWithContext(context.Background(), request)
}

// CreateInstances
// <p>在指定地域与可用区下新开一套 Nexa 实例，异步执行：调用成功后立即返回实例ID列表与流程ID，实例状态置为 creating，资源创建、组件部署与初始化由后台流程完成，可调用 DescribeInstances 或 DescribeInstanceDetail 按 InstanceId 轮询直至 running。支持在创建时一并开通搜索引擎、分析引擎、宽表引擎、NTS 传输服务与 AI 计算引擎，并可启用 GooseFS 缓存加速。地域与可用区需为已开放售卖的组合（见 DescribeSaleInfo），Cpu 与 Memory 需命中 DescribeSpecs 返回的售卖档位。当前版本一次请求只创建一个实例。</p>
//
// 可能返回的错误码:
//  AUTHFAILURE_TDEKMSROLE = "AuthFailure.TDEKmsRole"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  FAILEDOPERATION_TDECREATEKEY = "FailedOperation.TDECreateKey"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ADMINPASSWORD = "InvalidParameterValue.AdminPassword"
//  INVALIDPARAMETERVALUE_KERNELVERSION = "InvalidParameterValue.KernelVersion"
//  INVALIDPARAMETERVALUE_SECURITYGROUPIDS = "InvalidParameterValue.SecurityGroupIds"
//  INVALIDPARAMETERVALUE_SPEC = "InvalidParameterValue.Spec"
//  INVALIDPARAMETERVALUE_ZONE = "InvalidParameterValue.Zone"
//  MISSINGPARAMETER_APPID = "MissingParameter.AppId"
//  MISSINGPARAMETER_UIN = "MissingParameter.Uin"
//  MISSINGPARAMETER_ZONE = "MissingParameter.Zone"
//  UNAUTHORIZEDOPERATION_CREATEWHITELIST = "UnauthorizedOperation.CreateWhitelist"
//  UNSUPPORTEDOPERATION_TDEVERSION = "UnsupportedOperation.TDEVersion"
func (c *Client) CreateInstancesWithContext(ctx context.Context, request *CreateInstancesRequest) (response *CreateInstancesResponse, err error) {
    if request == nil {
        request = NewCreateInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "CreateInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceAccountsRequest() (request *DescribeInstanceAccountsRequest) {
    request = &DescribeInstanceAccountsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstanceAccounts")
    
    
    return
}

func NewDescribeInstanceAccountsResponse() (response *DescribeInstanceAccountsResponse) {
    response = &DescribeInstanceAccountsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceAccounts
// <p>查询指定实例下的数据库账号列表。不返回引擎内置账号（root、nexa）；支持按账号名精确筛选与分页，账号信息实时来自引擎</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
func (c *Client) DescribeInstanceAccounts(request *DescribeInstanceAccountsRequest) (response *DescribeInstanceAccountsResponse, err error) {
    return c.DescribeInstanceAccountsWithContext(context.Background(), request)
}

// DescribeInstanceAccounts
// <p>查询指定实例下的数据库账号列表。不返回引擎内置账号（root、nexa）；支持按账号名精确筛选与分页，账号信息实时来自引擎</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
func (c *Client) DescribeInstanceAccountsWithContext(ctx context.Context, request *DescribeInstanceAccountsRequest) (response *DescribeInstanceAccountsResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceAccountsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstanceAccounts")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceAccounts require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceAccountsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceConnectionRequest() (request *DescribeInstanceConnectionRequest) {
    request = &DescribeInstanceConnectionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstanceConnection")
    
    
    return
}

func NewDescribeInstanceConnectionResponse() (response *DescribeInstanceConnectionResponse) {
    response = &DescribeInstanceConnectionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceConnection
// <p>查询实例各引擎的接入地址和开通状态，结果按 Nexa、Search、Analysis 和 WideTable 四个引擎分别返回。</p>
//
// <ul>
//
//   <li>Nexa 引擎固定返回 4 种连接方式。默认连接方式随实例创建开通，其余连接方式需调用 EnableInstanceConnection 接口开启。</li>
//
//   <li>Search、Analysis 和 WideTable 引擎未启用或尚未建成时，对应的连接列表为空数组。</li>
//
// </ul>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceConnection(request *DescribeInstanceConnectionRequest) (response *DescribeInstanceConnectionResponse, err error) {
    return c.DescribeInstanceConnectionWithContext(context.Background(), request)
}

// DescribeInstanceConnection
// <p>查询实例各引擎的接入地址和开通状态，结果按 Nexa、Search、Analysis 和 WideTable 四个引擎分别返回。</p>
//
// <ul>
//
//   <li>Nexa 引擎固定返回 4 种连接方式。默认连接方式随实例创建开通，其余连接方式需调用 EnableInstanceConnection 接口开启。</li>
//
//   <li>Search、Analysis 和 WideTable 引擎未启用或尚未建成时，对应的连接列表为空数组。</li>
//
// </ul>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceConnectionWithContext(ctx context.Context, request *DescribeInstanceConnectionRequest) (response *DescribeInstanceConnectionResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceConnectionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstanceConnection")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceConnection require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceConnectionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceDetailRequest() (request *DescribeInstanceDetailRequest) {
    request = &DescribeInstanceDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstanceDetail")
    
    
    return
}

func NewDescribeInstanceDetailResponse() (response *DescribeInstanceDetailResponse) {
    response = &DescribeInstanceDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceDetail
// <p>查询单个实例的详细信息，包括基础信息、规格、网络、各引擎配置、TDE 与 GooseFS 开关、当前状态可执行的操作，以及创建/更新/到期/隔离时间</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceDetail(request *DescribeInstanceDetailRequest) (response *DescribeInstanceDetailResponse, err error) {
    return c.DescribeInstanceDetailWithContext(context.Background(), request)
}

// DescribeInstanceDetail
// <p>查询单个实例的详细信息，包括基础信息、规格、网络、各引擎配置、TDE 与 GooseFS 开关、当前状态可执行的操作，以及创建/更新/到期/隔离时间</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceDetailWithContext(ctx context.Context, request *DescribeInstanceDetailRequest) (response *DescribeInstanceDetailResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstanceDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceEnginesRequest() (request *DescribeInstanceEnginesRequest) {
    request = &DescribeInstanceEnginesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstanceEngines")
    
    
    return
}

func NewDescribeInstanceEnginesResponse() (response *DescribeInstanceEnginesResponse) {
    response = &DescribeInstanceEnginesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceEngines
// <p>查询指定实例已启用的引擎配置，包括规格、节点数、内核版本、访问地址和创建时间。未启用的引擎不返回；宽表引擎未建成（creating 等中间态）时不返回</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceEngines(request *DescribeInstanceEnginesRequest) (response *DescribeInstanceEnginesResponse, err error) {
    return c.DescribeInstanceEnginesWithContext(context.Background(), request)
}

// DescribeInstanceEngines
// <p>查询指定实例已启用的引擎配置，包括规格、节点数、内核版本、访问地址和创建时间。未启用的引擎不返回；宽表引擎未建成（creating 等中间态）时不返回</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceEnginesWithContext(ctx context.Context, request *DescribeInstanceEnginesRequest) (response *DescribeInstanceEnginesResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceEnginesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstanceEngines")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceEngines require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceEnginesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceNTSRequest() (request *DescribeInstanceNTSRequest) {
    request = &DescribeInstanceNTSRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstanceNTS")
    
    
    return
}

func NewDescribeInstanceNTSResponse() (response *DescribeInstanceNTSResponse) {
    response = &DescribeInstanceNTSResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceNTS
// <p>查询实例的 NTS 数据同步传输服务状态与规格。NTS 由 ntsmaster（固定 2 节点）与 nts 两个组件组成，两者共用一份 CPU/内存规格；未开启时 Status 为 disabled，规格与节点数均为 0</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceNTS(request *DescribeInstanceNTSRequest) (response *DescribeInstanceNTSResponse, err error) {
    return c.DescribeInstanceNTSWithContext(context.Background(), request)
}

// DescribeInstanceNTS
// <p>查询实例的 NTS 数据同步传输服务状态与规格。NTS 由 ntsmaster（固定 2 节点）与 nts 两个组件组成，两者共用一份 CPU/内存规格；未开启时 Status 为 disabled，规格与节点数均为 0</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceNTSWithContext(ctx context.Context, request *DescribeInstanceNTSRequest) (response *DescribeInstanceNTSResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceNTSRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstanceNTS")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceNTS require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceNTSResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstancesRequest() (request *DescribeInstancesRequest) {
    request = &DescribeInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeInstances")
    
    
    return
}

func NewDescribeInstancesResponse() (response *DescribeInstancesResponse) {
    response = &DescribeInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstances
// <p>查询当前账号（按 AppId 隔离）下的实例列表，支持按实例ID、实例名称、状态筛选，并支持分页与排序；不传 Status 时默认排除已销毁（destroyed）的实例。</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ORDERBY = "InvalidParameterValue.OrderBy"
//  INVALIDPARAMETERVALUE_STATUS = "InvalidParameterValue.Status"
func (c *Client) DescribeInstances(request *DescribeInstancesRequest) (response *DescribeInstancesResponse, err error) {
    return c.DescribeInstancesWithContext(context.Background(), request)
}

// DescribeInstances
// <p>查询当前账号（按 AppId 隔离）下的实例列表，支持按实例ID、实例名称、状态筛选，并支持分页与排序；不传 Status 时默认排除已销毁（destroyed）的实例。</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ORDERBY = "InvalidParameterValue.OrderBy"
//  INVALIDPARAMETERVALUE_STATUS = "InvalidParameterValue.Status"
func (c *Client) DescribeInstancesWithContext(ctx context.Context, request *DescribeInstancesRequest) (response *DescribeInstancesResponse, err error) {
    if request == nil {
        request = NewDescribeInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSaleInfoRequest() (request *DescribeSaleInfoRequest) {
    request = &DescribeSaleInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeSaleInfo")
    
    
    return
}

func NewDescribeSaleInfoResponse() (response *DescribeSaleInfoResponse) {
    response = &DescribeSaleInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSaleInfo
// <p>查询当前支持售卖的地域和可用区信息，包括每个可用区支持的磁盘类型</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
func (c *Client) DescribeSaleInfo(request *DescribeSaleInfoRequest) (response *DescribeSaleInfoResponse, err error) {
    return c.DescribeSaleInfoWithContext(context.Background(), request)
}

// DescribeSaleInfo
// <p>查询当前支持售卖的地域和可用区信息，包括每个可用区支持的磁盘类型</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
func (c *Client) DescribeSaleInfoWithContext(ctx context.Context, request *DescribeSaleInfoRequest) (response *DescribeSaleInfoResponse, err error) {
    if request == nil {
        request = NewDescribeSaleInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeSaleInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSaleInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSaleInfoResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSpecsRequest() (request *DescribeSpecsRequest) {
    request = &DescribeSpecsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeSpecs")
    
    
    return
}

func NewDescribeSpecsResponse() (response *DescribeSpecsResponse) {
    response = &DescribeSpecsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSpecs
// <p>查询指定引擎在购买页可选的售卖规格，包括 CPU、内存、磁盘范围和节点数范围。宽表引擎（Engine=WideTable）的档位由上游 TDSQL-B 提供，查询依赖上游服务可用；其余引擎的档位由 Nexa 维护</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DescribeSpecs(request *DescribeSpecsRequest) (response *DescribeSpecsResponse, err error) {
    return c.DescribeSpecsWithContext(context.Background(), request)
}

// DescribeSpecs
// <p>查询指定引擎在购买页可选的售卖规格，包括 CPU、内存、磁盘范围和节点数范围。宽表引擎（Engine=WideTable）的档位由上游 TDSQL-B 提供，查询依赖上游服务可用；其余引擎的档位由 Nexa 维护</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DescribeSpecsWithContext(ctx context.Context, request *DescribeSpecsRequest) (response *DescribeSpecsResponse, err error) {
    if request == nil {
        request = NewDescribeSpecsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeSpecs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSpecs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSpecsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeVersionsRequest() (request *DescribeVersionsRequest) {
    request = &DescribeVersionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeVersions")
    
    
    return
}

func NewDescribeVersionsResponse() (response *DescribeVersionsResponse) {
    response = &DescribeVersionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeVersions
// <p>查询当前可供购买和使用的内核版本列表。仅返回已开放使用且属于本产品的版本，新录入的版本排在前面</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeVersions(request *DescribeVersionsRequest) (response *DescribeVersionsResponse, err error) {
    return c.DescribeVersionsWithContext(context.Background(), request)
}

// DescribeVersions
// <p>查询当前可供购买和使用的内核版本列表。仅返回已开放使用且属于本产品的版本，新录入的版本排在前面</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeVersionsWithContext(ctx context.Context, request *DescribeVersionsRequest) (response *DescribeVersionsResponse, err error) {
    if request == nil {
        request = NewDescribeVersionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeVersions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeVersions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeVersionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWideTableEngineRequest() (request *DescribeWideTableEngineRequest) {
    request = &DescribeWideTableEngineRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DescribeWideTableEngine")
    
    
    return
}

func NewDescribeWideTableEngineResponse() (response *DescribeWideTableEngineResponse) {
    response = &DescribeWideTableEngineResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWideTableEngine
// <p>查询实例所带宽表引擎的详情，包括集群实例ID、连接地址、状态、规格与逐节点磁盘明细。宽表引擎由 Nexa 代持创建外部 TDSQL-B 集群，未启用或未建成时返回 Enabled=false 且其余字段为空值；上游 TDSQL-B 不可达时不报错，返回 UpstreamUnreachable=true，上游来源的字段为零值，本地字段仍可用</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeWideTableEngine(request *DescribeWideTableEngineRequest) (response *DescribeWideTableEngineResponse, err error) {
    return c.DescribeWideTableEngineWithContext(context.Background(), request)
}

// DescribeWideTableEngine
// <p>查询实例所带宽表引擎的详情，包括集群实例ID、连接地址、状态、规格与逐节点磁盘明细。宽表引擎由 Nexa 代持创建外部 TDSQL-B 集群，未启用或未建成时返回 Enabled=false 且其余字段为空值；上游 TDSQL-B 不可达时不报错，返回 UpstreamUnreachable=true，上游来源的字段为零值，本地字段仍可用</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeWideTableEngineWithContext(ctx context.Context, request *DescribeWideTableEngineRequest) (response *DescribeWideTableEngineResponse, err error) {
    if request == nil {
        request = NewDescribeWideTableEngineRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DescribeWideTableEngine")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWideTableEngine require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWideTableEngineResponse()
    err = c.Send(request, response)
    return
}

func NewDestroyInstancesRequest() (request *DestroyInstancesRequest) {
    request = &DestroyInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "DestroyInstances")
    
    
    return
}

func NewDestroyInstancesResponse() (response *DestroyInstancesResponse) {
    response = &DestroyInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DestroyInstances
// <p>销毁实例（批量）。对每个实例启动一个独立的异步销毁流程，流程内部调用云巢执行真实删除；调用成功即返回，实例状态随后收敛为 destroying → destroyed。销毁不可逆，数据按产品规则保留。当前实现注意：不存在的实例会被静默跳过且不报错，若没有任何实例启动销毁流程则返回空 FlowId；不校验实例当前状态，creating 中的实例也可发起销毁；批量时对实例ID排序去重后逐个启动，FlowId 为第一个实际启动成功的销毁流程ID，各实例进度请按 InstanceId 查询</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DestroyInstances(request *DestroyInstancesRequest) (response *DestroyInstancesResponse, err error) {
    return c.DestroyInstancesWithContext(context.Background(), request)
}

// DestroyInstances
// <p>销毁实例（批量）。对每个实例启动一个独立的异步销毁流程，流程内部调用云巢执行真实删除；调用成功即返回，实例状态随后收敛为 destroying → destroyed。销毁不可逆，数据按产品规则保留。当前实现注意：不存在的实例会被静默跳过且不报错，若没有任何实例启动销毁流程则返回空 FlowId；不校验实例当前状态，creating 中的实例也可发起销毁；批量时对实例ID排序去重后逐个启动，FlowId 为第一个实际启动成功的销毁流程ID，各实例进度请按 InstanceId 查询</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) DestroyInstancesWithContext(ctx context.Context, request *DestroyInstancesRequest) (response *DestroyInstancesResponse, err error) {
    if request == nil {
        request = NewDestroyInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "DestroyInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DestroyInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewDestroyInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewIsolateInstancesRequest() (request *IsolateInstancesRequest) {
    request = &IsolateInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "IsolateInstances")
    
    
    return
}

func NewIsolateInstancesResponse() (response *IsolateInstancesResponse) {
    response = &IsolateInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// IsolateInstances
// <p>隔离实例（批量）。把运行中的实例置为 isolated，隔离后实例不可访问但资源保留，可调用 ReleaseIsolatedInstances 解隔离。按状态 running 做条件更新：更新成功计入 SuccessInstanceIds；实例不存在、状态不是 running 或数据库报错均计入 FailedInstanceIds</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) IsolateInstances(request *IsolateInstancesRequest) (response *IsolateInstancesResponse, err error) {
    return c.IsolateInstancesWithContext(context.Background(), request)
}

// IsolateInstances
// <p>隔离实例（批量）。把运行中的实例置为 isolated，隔离后实例不可访问但资源保留，可调用 ReleaseIsolatedInstances 解隔离。按状态 running 做条件更新：更新成功计入 SuccessInstanceIds；实例不存在、状态不是 running 或数据库报错均计入 FailedInstanceIds</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) IsolateInstancesWithContext(ctx context.Context, request *IsolateInstancesRequest) (response *IsolateInstancesResponse, err error) {
    if request == nil {
        request = NewIsolateInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "IsolateInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("IsolateInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewIsolateInstancesResponse()
    err = c.Send(request, response)
    return
}

func NewModifyInstanceAccountPasswordRequest() (request *ModifyInstanceAccountPasswordRequest) {
    request = &ModifyInstanceAccountPasswordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "ModifyInstanceAccountPassword")
    
    
    return
}

func NewModifyInstanceAccountPasswordResponse() (response *ModifyInstanceAccountPasswordResponse) {
    response = &ModifyInstanceAccountPasswordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyInstanceAccountPassword
// <p>修改指定实例下某个数据库账号的密码，修改后旧密码立即失效。内置 root 账号不允许通过本接口改密；账号不存在时返回 ResourceNotFound.Account</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_ACCOUNT = "ResourceNotFound.Account"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
//  UNSUPPORTEDOPERATION_SYSTEMACCOUNT = "UnsupportedOperation.SystemAccount"
func (c *Client) ModifyInstanceAccountPassword(request *ModifyInstanceAccountPasswordRequest) (response *ModifyInstanceAccountPasswordResponse, err error) {
    return c.ModifyInstanceAccountPasswordWithContext(context.Background(), request)
}

// ModifyInstanceAccountPassword
// <p>修改指定实例下某个数据库账号的密码，修改后旧密码立即失效。内置 root 账号不允许通过本接口改密；账号不存在时返回 ResourceNotFound.Account</p>
//
// 可能返回的错误码:
//  FAILEDOPERATION_DBERROR = "FailedOperation.DBError"
//  FAILEDOPERATION_DOWNSTREAMERROR = "FailedOperation.DownstreamError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  RESOURCENOTFOUND_ACCOUNT = "ResourceNotFound.Account"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCEUNAVAILABLE_INSTANCE = "ResourceUnavailable.Instance"
//  UNSUPPORTEDOPERATION_SYSTEMACCOUNT = "UnsupportedOperation.SystemAccount"
func (c *Client) ModifyInstanceAccountPasswordWithContext(ctx context.Context, request *ModifyInstanceAccountPasswordRequest) (response *ModifyInstanceAccountPasswordResponse, err error) {
    if request == nil {
        request = NewModifyInstanceAccountPasswordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "ModifyInstanceAccountPassword")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyInstanceAccountPassword require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyInstanceAccountPasswordResponse()
    err = c.Send(request, response)
    return
}

func NewReleaseIsolatedInstancesRequest() (request *ReleaseIsolatedInstancesRequest) {
    request = &ReleaseIsolatedInstancesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("nexa", APIVersion, "ReleaseIsolatedInstances")
    
    
    return
}

func NewReleaseIsolatedInstancesResponse() (response *ReleaseIsolatedInstancesResponse) {
    response = &ReleaseIsolatedInstancesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ReleaseIsolatedInstances
// <p>解隔离实例（批量）。把已隔离（isolated）的实例恢复为 running，恢复后实例重新可访问。按状态 isolated 做条件更新：更新成功计入 SuccessInstanceIds；实例不存在、状态不是 isolated 或数据库报错均计入 FailedInstanceIds</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) ReleaseIsolatedInstances(request *ReleaseIsolatedInstancesRequest) (response *ReleaseIsolatedInstancesResponse, err error) {
    return c.ReleaseIsolatedInstancesWithContext(context.Background(), request)
}

// ReleaseIsolatedInstances
// <p>解隔离实例（批量）。把已隔离（isolated）的实例恢复为 running，恢复后实例重新可访问。按状态 isolated 做条件更新：更新成功计入 SuccessInstanceIds；实例不存在、状态不是 isolated 或数据库报错均计入 FailedInstanceIds</p>
//
// 可能返回的错误码:
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
func (c *Client) ReleaseIsolatedInstancesWithContext(ctx context.Context, request *ReleaseIsolatedInstancesRequest) (response *ReleaseIsolatedInstancesResponse, err error) {
    if request == nil {
        request = NewReleaseIsolatedInstancesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "nexa", APIVersion, "ReleaseIsolatedInstances")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ReleaseIsolatedInstances require credential")
    }

    request.SetContext(ctx)
    
    response = NewReleaseIsolatedInstancesResponse()
    err = c.Send(request, response)
    return
}
